package checker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lucasrbordignon/healthcheck/internal/config"
	"github.com/lucasrbordignon/healthcheck/internal/models"
)

type Result struct {
	ServiceID   int64
	ServiceName string
	ServiceType models.ServiceType
	StatusCode  int
	LatencyMs   int64
	Success     bool
	Error       string
	CheckedAt   time.Time
}
type Checker struct {
	client  *http.Client
	timeout time.Duration
}

func New(timeout time.Duration) *Checker {
	return &Checker{
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,

			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return fmt.Errorf("muitos redirecionamentos (%d)", len(via))
				}
				return nil
			},
		},
	}
}

func (c *Checker) Check(ctx context.Context, svc *models.Service, cfgSvc config.Service) Result {
	result := Result{
		ServiceID:   svc.ID,
		ServiceName: svc.Name,
		ServiceType: svc.Type,
		CheckedAt:   time.Now().UTC(),
	}

	req, err := http.NewRequestWithContext(ctx, svc.Method, svc.URL, nil)
	if err != nil {
		result.Error = fmt.Sprintf("erro ao montar requisição: %v", err)
		return result
	}

	for k, v := range cfgSvc.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("User-Agent", "HealthChecker/1.0")

	start := time.Now()
	resp, err := c.client.Do(req)
	result.LatencyMs = time.Since(start).Milliseconds()

	if err != nil {
		if ctx.Err() != nil {
			result.Error = "timeout: contexto cancelado"
		} else {
			result.Error = fmt.Sprintf("erro de rede: %v", err)
		}
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))

	if result.StatusCode != svc.ExpectedStatus {
		result.Error = fmt.Sprintf("status %d, esperado %d", result.StatusCode, svc.ExpectedStatus)
		return result
	}

	if cfgSvc.BodyContains != "" && !strings.Contains(string(body), cfgSvc.BodyContains) {
		result.Error = fmt.Sprintf("body não contém %q", cfgSvc.BodyContains)
		return result
	}

	if result.LatencyMs > svc.MaxLatencyMs {
		result.Error = fmt.Sprintf("latência %dms acima do limite %dms", result.LatencyMs, svc.MaxLatencyMs)
		return result
	}

	result.Success = true
	return result
}
