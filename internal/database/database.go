package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/lucasrbordignon/healthcheck/internal/models"
)

// DB encapsula a conexão e todas as operações com o SQLite.
type DB struct {
	conn *sql.DB
}

// Open abre (ou cria) o banco SQLite e aplica as migrations.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("não foi possível criar diretório do banco: %w", err)
	}

	conn, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco: %w", err)
	}
	conn.SetMaxOpenConns(1)

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("erro na migration: %w", err)
	}
	return db, nil
}

func (db *DB) Close() error { return db.conn.Close() }

func (db *DB) migrate() error {
	_, err := db.conn.Exec(`
	PRAGMA foreign_keys = ON;

	CREATE TABLE IF NOT EXISTS services (
		id              INTEGER  PRIMARY KEY AUTOINCREMENT,
		name            TEXT     NOT NULL UNIQUE,
		url             TEXT     NOT NULL,
		type            TEXT     NOT NULL DEFAULT 'backend',
		method          TEXT     NOT NULL DEFAULT 'GET',
		expected_status INTEGER  NOT NULL DEFAULT 200,
		max_latency_ms  INTEGER  NOT NULL DEFAULT 2000,
		active          INTEGER  NOT NULL DEFAULT 1,
		created_at      DATETIME NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS checks (
		id          INTEGER  PRIMARY KEY AUTOINCREMENT,
		service_id  INTEGER  NOT NULL REFERENCES services(id) ON DELETE CASCADE,
		status_code INTEGER  NOT NULL DEFAULT 0,
		latency_ms  INTEGER  NOT NULL DEFAULT 0,
		success     INTEGER  NOT NULL DEFAULT 0,
		error       TEXT     NOT NULL DEFAULT '',
		checked_at  DATETIME NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_checks_service_time ON checks(service_id, checked_at DESC);

	CREATE TABLE IF NOT EXISTS metrics (
		id             INTEGER  PRIMARY KEY AUTOINCREMENT,
		service_id     INTEGER  NOT NULL REFERENCES services(id) ON DELETE CASCADE,
		p50_ms         REAL     NOT NULL DEFAULT 0,
		p95_ms         REAL     NOT NULL DEFAULT 0,
		p99_ms         REAL     NOT NULL DEFAULT 0,
		uptime_pct     REAL     NOT NULL DEFAULT 0,
		error_rate     REAL     NOT NULL DEFAULT 0,
		window_minutes INTEGER  NOT NULL DEFAULT 60,
		computed_at    DATETIME NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_metrics_service_time ON metrics(service_id, computed_at DESC);

	CREATE TABLE IF NOT EXISTS alerts (
		id          INTEGER  PRIMARY KEY AUTOINCREMENT,
		service_id  INTEGER  NOT NULL REFERENCES services(id) ON DELETE CASCADE,
		severity    TEXT     NOT NULL,
		reason      TEXT     NOT NULL,
		resolved    INTEGER  NOT NULL DEFAULT 0,
		fired_at    DATETIME NOT NULL DEFAULT (datetime('now')),
		resolved_at DATETIME
	);
	CREATE INDEX IF NOT EXISTS idx_alerts_service ON alerts(service_id, resolved, fired_at DESC);
	`)
	return err
}

func (db *DB) UpsertService(name, url, svcType, method string, expectedStatus int, maxLatencyMs int64) (*models.Service, error) {
	var svc models.Service
	var active int
	err := db.conn.QueryRow(`
		INSERT INTO services (name, url, type, method, expected_status, max_latency_ms)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			url             = excluded.url,
			type            = excluded.type,
			method          = excluded.method,
			expected_status = excluded.expected_status,
			max_latency_ms  = excluded.max_latency_ms,
			active          = 1
		RETURNING id, name, url, type, method, expected_status, max_latency_ms, active, created_at`,
		name, url, svcType, method, expectedStatus, maxLatencyMs,
	).Scan(&svc.ID, &svc.Name, &svc.URL, &svc.Type,
		&svc.Method, &svc.ExpectedStatus, &svc.MaxLatencyMs,
		&active, &svc.CreatedAt)
	if err != nil {
		return nil, err
	}
	svc.Active = active == 1
	return &svc, nil
}

func (db *DB) ListActiveServices() ([]*models.Service, error) {
	rows, err := db.conn.Query(`
		SELECT id, name, url, type, method, expected_status, max_latency_ms, active, created_at
		FROM services WHERE active = 1 ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.Service
	for rows.Next() {
		var s models.Service
		var active int
		if err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.Type,
			&s.Method, &s.ExpectedStatus, &s.MaxLatencyMs, &active, &s.CreatedAt); err != nil {
			return nil, err
		}
		s.Active = active == 1
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (db *DB) InsertCheck(serviceID int64, statusCode int, latencyMs int64, success bool, errMsg string) error {
	b := 0
	if success {
		b = 1
	}
	_, err := db.conn.Exec(`
		INSERT INTO checks (service_id, status_code, latency_ms, success, error, checked_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		serviceID, statusCode, latencyMs, b, errMsg, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (db *DB) LatenciesInWindow(serviceID int64, window time.Duration) ([]float64, error) {
	since := time.Now().UTC().Add(-window).Format(time.RFC3339)
	rows, err := db.conn.Query(`
		SELECT latency_ms FROM checks
		WHERE service_id = ? AND checked_at >= ? AND success = 1
		ORDER BY latency_ms ASC`, serviceID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []float64
	for rows.Next() {
		var v float64
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (db *DB) UptimeInWindow(serviceID int64, window time.Duration) (float64, error) {
	since := time.Now().UTC().Add(-window).Format(time.RFC3339)
	var total, ok int64
	err := db.conn.QueryRow(`
		SELECT COUNT(*), SUM(CASE WHEN success=1 THEN 1 ELSE 0 END)
		FROM checks WHERE service_id = ? AND checked_at >= ?`,
		serviceID, since,
	).Scan(&total, &ok)
	if err != nil || total == 0 {
		return 100.0, err
	}
	return float64(ok) / float64(total) * 100.0, nil
}

func (db *DB) ConsecutiveFailures(serviceID int64) (int, error) {
	rows, err := db.conn.Query(`
		SELECT success FROM checks WHERE service_id = ?
		ORDER BY checked_at DESC LIMIT 20`, serviceID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var s int
		if err := rows.Scan(&s); err != nil {
			return 0, err
		}
		if s == 1 {
			break
		}
		count++
	}
	return count, rows.Err()
}

func (db *DB) InsertMetric(m *models.Metric) error {
	_, err := db.conn.Exec(`
		INSERT INTO metrics (service_id, p50_ms, p95_ms, p99_ms, uptime_pct, error_rate, window_minutes, computed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ServiceID, m.P50Ms, m.P95Ms, m.P99Ms, m.UptimePct, m.ErrorRate,
		m.WindowMinutes, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (db *DB) LatestMetric(serviceID int64) (*models.Metric, error) {
	var m models.Metric
	err := db.conn.QueryRow(`
		SELECT id, service_id, p50_ms, p95_ms, p99_ms, uptime_pct, error_rate, window_minutes, computed_at
		FROM metrics WHERE service_id = ?
		ORDER BY computed_at DESC LIMIT 1`, serviceID,
	).Scan(&m.ID, &m.ServiceID, &m.P50Ms, &m.P95Ms, &m.P99Ms,
		&m.UptimePct, &m.ErrorRate, &m.WindowMinutes, &m.ComputedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &m, err
}

func (db *DB) InsertAlert(serviceID int64, severity, reason string) (*models.Alert, error) {
	res, err := db.conn.Exec(`
		INSERT INTO alerts (service_id, severity, reason, fired_at)
		VALUES (?, ?, ?, ?)`,
		serviceID, severity, reason, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return db.GetAlert(id)
}

func (db *DB) ResolveAlert(alertID int64) error {
	_, err := db.conn.Exec(`UPDATE alerts SET resolved=1, resolved_at=? WHERE id=?`,
		time.Now().UTC().Format(time.RFC3339), alertID)
	return err
}

func (db *DB) OpenAlertForService(serviceID int64) (*models.Alert, error) {
	var a models.Alert
	var resolved int
	err := db.conn.QueryRow(`
		SELECT id, service_id, severity, reason, resolved, fired_at, resolved_at
		FROM alerts WHERE service_id=? AND resolved=0
		ORDER BY fired_at DESC LIMIT 1`, serviceID,
	).Scan(&a.ID, &a.ServiceID, &a.Severity, &a.Reason,
		&resolved, &a.FiredAt, &a.ResolvedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.Resolved = resolved == 1
	return &a, nil
}

func (db *DB) LastAlertFiredAt(serviceID int64) (*time.Time, error) {
	var t time.Time
	err := db.conn.QueryRow(`
		SELECT fired_at FROM alerts WHERE service_id=?
		ORDER BY fired_at DESC LIMIT 1`, serviceID,
	).Scan(&t)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

func (db *DB) GetAlert(id int64) (*models.Alert, error) {
	var a models.Alert
	var resolved int
	err := db.conn.QueryRow(`
		SELECT id, service_id, severity, reason, resolved, fired_at, resolved_at
		FROM alerts WHERE id=?`, id,
	).Scan(&a.ID, &a.ServiceID, &a.Severity, &a.Reason,
		&resolved, &a.FiredAt, &a.ResolvedAt)
	if err != nil {
		return nil, err
	}
	a.Resolved = resolved == 1
	return &a, nil
}

func (db *DB) PruneOldChecks(retention time.Duration) (int64, error) {
	cutoff := time.Now().UTC().Add(-retention).Format(time.RFC3339)
	res, err := db.conn.Exec(`DELETE FROM checks WHERE checked_at < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
