package metrics

import (
	"fmt"
	"log"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/lucasrbordignon/healthcheck/internal/database"
	"github.com/lucasrbordignon/healthcheck/internal/models"
)

type Engine struct {
	db              *database.DB
	services        []*models.Service
	window          time.Duration
	computeInterval time.Duration
	mu              sync.Mutex
	latestMetrics   map[int64]*models.Metric
}

func New(db *database.DB, services []*models.Service, window, computeInterval time.Duration) *Engine {
	return &Engine{
		db:              db,
		services:        services,
		window:          window,
		computeInterval: computeInterval,
		latestMetrics:   make(map[int64]*models.Metric),
	}
}

func (e *Engine) Start(stopChan <-chan struct{}) {
	log.Printf("[metrics] iniciando engine — janela %v, intervalo de cálculo %v",
		e.window, e.computeInterval)

	e.computeAll()

	ticker := time.NewTicker(e.computeInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			log.Println("[metrics] engine encerrado")
			return
		case <-ticker.C:
			e.computeAll()
		}
	}
}

func (e *Engine) computeAll() {
	for _, svc := range e.services {
		if err := e.computeService(svc); err != nil {
			log.Printf("[metrics] erro ao computar métricas de %q: %v", svc.Name, err)
		}
	}
}

func (e *Engine) computeService(svc *models.Service) error {
	latencies, err := e.db.LatenciesInWindow(svc.ID, e.window)
	if err != nil {
		return fmt.Errorf("erro ao coletar latências: %w", err)
	}

	uptime, err := e.db.UptimeInWindow(svc.ID, e.window)
	if err != nil {
		return fmt.Errorf("erro ao calcular uptime: %w", err)
	}

	errorRate := 100.0 - uptime

	p50, p95, p99 := calculatePercentiles(latencies)

	metric := &models.Metric{
		ServiceID:     svc.ID,
		P50Ms:         p50,
		P95Ms:         p95,
		P99Ms:         p99,
		UptimePct:     uptime,
		ErrorRate:     errorRate,
		WindowMinutes: int(e.window.Minutes()),
		ComputedAt:    time.Now().UTC(),
	}

	if err := e.db.InsertMetric(metric); err != nil {
		return fmt.Errorf("erro ao persistir métrica: %w", err)
	}

	e.mu.Lock()
	e.latestMetrics[svc.ID] = metric
	e.mu.Unlock()

	log.Printf("[metrics] %s | P50: %.0fms | P95: %.0fms | P99: %.0fms | Uptime: %.2f%% | Erro: %.2f%%",
		svc.Name, p50, p95, p99, uptime, errorRate)

	return nil
}

func (e *Engine) GetLatestMetric(serviceID int64) *models.Metric {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.latestMetrics[serviceID]
}

func (e *Engine) GetAllLatestMetrics() map[int64]*models.Metric {
	e.mu.Lock()
	defer e.mu.Unlock()

	result := make(map[int64]*models.Metric)
	for k, v := range e.latestMetrics {
		result[k] = v
	}
	return result
}

func calculatePercentiles(latencies []float64) (p50, p95, p99 float64) {
	if len(latencies) == 0 {
		return 0, 0, 0
	}

	if len(latencies) > 0 && !isSliceSorted(latencies) {
		sort.Float64s(latencies)
	}

	p50 = percentile(latencies, 50)
	p95 = percentile(latencies, 95)
	p99 = percentile(latencies, 99)

	return
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}

	idx := (p / 100.0) * float64(len(sorted)-1)

	lower := int(math.Floor(idx))
	upper := int(math.Ceil(idx))

	if lower == upper {
		return sorted[lower]
	}

	fraction := idx - float64(lower)
	return sorted[lower]*(1-fraction) + sorted[upper]*fraction
}

func isSliceSorted(slice []float64) bool {
	for i := 1; i < len(slice); i++ {
		if slice[i] < slice[i-1] {
			return false
		}
	}
	return true
}

type MetricsSummary struct {
	ServiceName string
	ServiceID   int64
	ServiceType models.ServiceType

	P50Ms float64 `json:"p50_ms"`
	P95Ms float64 `json:"p95_ms"`
	P99Ms float64 `json:"p99_ms"`

	UptimePct float64 `json:"uptime_pct"`
	ErrorRate float64 `json:"error_rate"`

	WindowMinutes int       `json:"window_minutes"`
	ComputedAt    time.Time `json:"computed_at"`
}

func (e *Engine) GetServiceSummary(serviceID int64) *MetricsSummary {
	metric := e.GetLatestMetric(serviceID)
	if metric == nil {
		return nil
	}

	var svc *models.Service
	for _, s := range e.services {
		if s.ID == serviceID {
			svc = s
			break
		}
	}

	summary := &MetricsSummary{
		ServiceID:     serviceID,
		ServiceType:   svc.Type,
		ServiceName:   svc.Name,
		P50Ms:         metric.P50Ms,
		P95Ms:         metric.P95Ms,
		P99Ms:         metric.P99Ms,
		UptimePct:     metric.UptimePct,
		ErrorRate:     metric.ErrorRate,
		WindowMinutes: metric.WindowMinutes,
		ComputedAt:    metric.ComputedAt,
	}

	return summary
}

func (e *Engine) GetAllServicesSummary() []*MetricsSummary {
	metrics := e.GetAllLatestMetrics()
	summaries := make([]*MetricsSummary, 0, len(metrics))

	for _, svc := range e.services {
		metric := metrics[svc.ID]
		if metric == nil {
			continue
		}

		summary := &MetricsSummary{
			ServiceID:     svc.ID,
			ServiceType:   svc.Type,
			ServiceName:   svc.Name,
			P50Ms:         metric.P50Ms,
			P95Ms:         metric.P95Ms,
			P99Ms:         metric.P99Ms,
			UptimePct:     metric.UptimePct,
			ErrorRate:     metric.ErrorRate,
			WindowMinutes: metric.WindowMinutes,
			ComputedAt:    metric.ComputedAt,
		}
		summaries = append(summaries, summary)
	}

	return summaries
}
