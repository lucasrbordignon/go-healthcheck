package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Config struct {
	CheckInterval time.Duration
	AlertCooldown time.Duration
	Timeout       time.Duration
	MaxLatencyMs  int64
	MinUptimePct  float64
	MetricsWindow time.Duration
	DatabasePath  string
	Discord       DiscordConfig
	Services      []Service

	// campos raw do JSON para fazer parse de durations
	RawCheckInterval string        `json:"check_interval"`
	RawAlertCooldown string        `json:"alert_cooldown"`
	RawTimeout       string        `json:"timeout"`
	RawMetricsWindow string        `json:"metrics_window"`
	RawMaxLatency    int64         `json:"max_latency_ms"`
	RawMinUptime     float64       `json:"min_uptime_percent"`
	RawDatabasePath  string        `json:"database_path"`
	RawDiscord       DiscordConfig `json:"discord"`
	RawServices      []Service     `json:"services"`
}

// DiscordConfig contém as configurações do webhook.
type DiscordConfig struct {
	WebhookURL    string `json:"webhook_url"`
	Username      string `json:"username"`
	MentionRoleID string `json:"mention_role_id"`
}

// Service descreve um serviço a ser monitorado.
type Service struct {
	Name           string            `json:"name"`
	Type           string            `json:"type"`
	URL            string            `json:"url"`
	Method         string            `json:"method"`
	ExpectedStatus int               `json:"expected_status"`
	Headers        map[string]string `json:"headers"`
	BodyContains   string            `json:"body_contains"`
	MaxLatencyMs   int64             `json:"max_latency_ms"`
	Tags           []string          `json:"tags"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("não foi possível ler o config em %q: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("erro ao parsear o config JSON: %w", err)
	}

	// Copiar campos raw para os campos tipados
	cfg.MaxLatencyMs = cfg.RawMaxLatency
	cfg.MinUptimePct = cfg.RawMinUptime
	cfg.DatabasePath = cfg.RawDatabasePath
	cfg.Discord = cfg.RawDiscord
	cfg.Services = cfg.RawServices

	if err := cfg.parseDurations(); err != nil {
		return nil, err
	}
	cfg.applyDefaults()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config inválido: %w", err)
	}
	return &cfg, nil
}

func (c *Config) parseDurations() error {
	parse := func(raw, field string) (time.Duration, error) {
		if raw == "" {
			return 0, nil
		}
		d, err := time.ParseDuration(raw)
		if err != nil {
			return 0, fmt.Errorf("campo %q tem valor inválido %q", field, raw)
		}
		return d, nil
	}
	var err error
	if c.CheckInterval, err = parse(c.RawCheckInterval, "check_interval"); err != nil {
		return err
	}
	if c.AlertCooldown, err = parse(c.RawAlertCooldown, "alert_cooldown"); err != nil {
		return err
	}
	if c.Timeout, err = parse(c.RawTimeout, "timeout"); err != nil {
		return err
	}
	if c.MetricsWindow, err = parse(c.RawMetricsWindow, "metrics_window"); err != nil {
		return err
	}
	return nil
}

func (c *Config) applyDefaults() {
	if c.CheckInterval == 0 {
		c.CheckInterval = 30 * time.Second
	}
	if c.AlertCooldown == 0 {
		c.AlertCooldown = 10 * time.Minute
	}
	if c.Timeout == 0 {
		c.Timeout = 10 * time.Second
	}
	if c.MaxLatencyMs == 0 {
		c.MaxLatencyMs = 2000
	}
	if c.MinUptimePct == 0 {
		c.MinUptimePct = 95.0
	}
	if c.MetricsWindow == 0 {
		c.MetricsWindow = 60 * time.Minute
	}
	if c.DatabasePath == "" {
		c.DatabasePath = "./data/healthcheck.db"
	}
	if c.Discord.Username == "" {
		c.Discord.Username = "Health Checker"
	}

	for i := range c.Services {
		s := &c.Services[i]
		if s.Method == "" {
			s.Method = "GET"
		}
		if s.ExpectedStatus == 0 {
			s.ExpectedStatus = 200
		}
		if s.MaxLatencyMs == 0 {
			s.MaxLatencyMs = c.MaxLatencyMs
		}
		if s.Type == "" {
			s.Type = "backend"
		}
	}
}

func (c *Config) validate() error {
	if len(c.Services) == 0 {
		return fmt.Errorf("nenhum serviço definido em 'services'")
	}
	for i, s := range c.Services {
		if s.Name == "" {
			return fmt.Errorf("serviço #%d não tem 'name'", i+1)
		}
		if s.URL == "" {
			return fmt.Errorf("serviço %q não tem 'url'", s.Name)
		}
	}
	return nil
}
