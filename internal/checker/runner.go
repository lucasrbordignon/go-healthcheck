package checker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/lucasrbordignon/healthcheck/internal/config"
	"github.com/lucasrbordignon/healthcheck/internal/database"
	"github.com/lucasrbordignon/healthcheck/internal/models"
)

type OnResult func(result Result)

type Runner struct {
	cfg      *config.Config
	db       *database.DB
	checker  *Checker
	services []*models.Service        // serviços ativos vindos do banco
	cfgMap   map[int64]config.Service // config por service ID (para headers, body_contains etc.)
	onResult []OnResult
	mu       sync.Mutex
}

func NewRunner(cfg *config.Config, db *database.DB) (*Runner, error) {
	services, err := db.ListActiveServices()
	if err != nil {
		return nil, fmt.Errorf("erro ao listar serviços: %w", err)
	}

	cfgByName := make(map[string]config.Service, len(cfg.Services))
	for _, s := range cfg.Services {
		cfgByName[s.Name] = s
	}

	cfgMap := make(map[int64]config.Service, len(services))
	for _, svc := range services {
		if c, ok := cfgByName[svc.Name]; ok {
			cfgMap[svc.ID] = c
		}
	}

	return &Runner{
		cfg:      cfg,
		db:       db,
		checker:  New(cfg.Timeout),
		services: services,
		cfgMap:   cfgMap,
	}, nil
}

func (r *Runner) AddOnResult(fn OnResult) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onResult = append(r.onResult, fn)
}

func (r *Runner) Start(ctx context.Context) {
	log.Printf("[runner] iniciando — %d serviço(s), intervalo %s",
		len(r.services), r.cfg.CheckInterval)

	r.runAll(ctx)

	ticker := time.NewTicker(r.cfg.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[runner] encerrado")
			return
		case <-ticker.C:
			r.runAll(ctx)
		}
	}
}

func (r *Runner) RunOnce(ctx context.Context) []Result {
	return r.runAll(ctx)
}

func (r *Runner) runAll(ctx context.Context) []Result {
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		results = make([]Result, 0, len(r.services))
	)

	for _, svc := range r.services {
		wg.Add(1)
		go func() {
			defer wg.Done()

			cfgSvc := r.cfgMap[svc.ID]

			checkCtx, cancel := context.WithTimeout(ctx, r.cfg.Timeout)
			defer cancel()

			result := r.checker.Check(checkCtx, svc, cfgSvc)

			if err := r.db.InsertCheck(
				result.ServiceID,
				result.StatusCode,
				result.LatencyMs,
				result.Success,
				result.Error,
			); err != nil {
				log.Printf("[runner] erro ao persistir check de %q: %v", svc.Name, err)
			}

			r.mu.Lock()
			callbacks := r.onResult
			r.mu.Unlock()
			for _, fn := range callbacks {
				fn(result)
			}

			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}()
	}

	wg.Wait()
	return results
}
