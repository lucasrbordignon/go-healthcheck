package models

import "time"

type ServiceType string

const (
	ServiceTypeFrontend ServiceType = "frontend"
	ServiceTypeBackend  ServiceType = "backend"
	ServiceTypeAPI      ServiceType = "api"
	ServiceTypeDatabase ServiceType = "database"
)

type Severity string

const (
	SeverityWarn     Severity = "warn"
	SeverityCritical Severity = "critical"
	SeverityDown     Severity = "down"
)

type Service struct {
	ID             int64
	Name           string
	URL            string
	Type           ServiceType
	Method         string
	ExpectedStatus int
	MaxLatencyMs   int64
	Active         bool
	CreatedAt      time.Time
}

type Check struct {
	ID         int64
	ServiceID  int64
	StatusCode int
	LatencyMs  int64
	Success    bool
	Error      string
	CheckedAt  time.Time
}

type Metric struct {
	ID            int64
	ServiceID     int64
	P50Ms         float64
	P95Ms         float64
	P99Ms         float64
	UptimePct     float64
	ErrorRate     float64
	WindowMinutes int
	ComputedAt    time.Time
}

type Alert struct {
	ID         int64
	ServiceID  int64
	Severity   Severity
	Reason     string
	Resolved   bool
	FiredAt    time.Time
	ResolvedAt *time.Time
}
