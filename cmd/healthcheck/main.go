package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lucasrbordignon/healthcheck/internal/checker"
	"github.com/lucasrbordignon/healthcheck/internal/config"
	"github.com/lucasrbordignon/healthcheck/internal/database"
	"github.com/lucasrbordignon/healthcheck/internal/metrics"
)

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	gray   = "\033[90m"
	white  = "\033[97m"
)

func main() {
	cfgPath := flag.String("config", "configs/config.json", "caminho para o config.json")
	once := flag.Bool("once", false, "executar apenas uma rodada e sair")
	flag.Parse()

	printf(cyan+bold, `
  ██╗  ██╗███████╗ █████╗ ██╗  ████████╗██╗  ██╗
  ██║  ██║██╔════╝██╔══██╗██║  ╚══██╔══╝██║  ██║
  ███████║█████╗  ███████║██║     ██║   ███████║
  ██╔══██║██╔══╝  ██╔══██║██║     ██║   ██╔══██║
  ██║  ██║███████╗██║  ██║███████╗██║   ██║  ██║
  ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝   ╚═╝  ╚═╝
  C H E C K E R  — checker core
`)

	printf(yellow, "→ Carregando config de %q...\n", *cfgPath)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		printf(red, "✗ %v\n", err)
		os.Exit(1)
	}
	printf(green, "✓ %d serviço(s) configurado(s)  |  intervalo %s  |  timeout %s\n\n",
		len(cfg.Services), cfg.CheckInterval, cfg.Timeout)

	printf(yellow, "→ Abrindo banco em %q...\n", cfg.DatabasePath)
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		printf(red, "✗ %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	for _, s := range cfg.Services {
		if _, err := db.UpsertService(s.Name, s.URL, s.Type, s.Method, s.ExpectedStatus, s.MaxLatencyMs); err != nil {
			log.Printf("warn: upsert %q: %v", s.Name, err)
		}
	}
	printf(green, "✓ Banco pronto\n\n")

	runner, err := checker.NewRunner(cfg, db)
	if err != nil {
		printf(red, "✗ %v\n", err)
		os.Exit(1)
	}

	runner.AddOnResult(printResult)

	services, err := db.ListActiveServices()
	if err != nil {
		printf(red, "✗ Erro ao listar serviços para metrics: %v\n", err)
		os.Exit(1)
	}

	metricsEngine := metrics.New(db, services, cfg.MetricsWindow, 5*time.Minute)
	printf(green, "✓ Metrics engine pronto  |  janela %s  |  intervalo 5m\n\n", cfg.MetricsWindow)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if *once {
		// Modo: roda uma vez e sai (bom para CI/cron)
		printf(cyan, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		printf(yellow, "Modo --once: executando uma rodada...\n")
		printf(cyan, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")
		results := runner.RunOnce(ctx)
		printSummary(results)
		return
	}

	// Modo contínuo: roda até CTRL+C
	printf(cyan, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	printf(green, "  Monitoramento iniciado. CTRL+C para encerrar.\n")
	printf(cyan, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		printf(yellow, "\n→ Encerrando...\n")
		cancel()
	}()

	stopMetrics := make(chan struct{})
	go func() {
		<-ctx.Done()
		close(stopMetrics)
	}()
	go metricsEngine.Start(stopMetrics)

	runner.Start(ctx)
}

func printResult(r checker.Result) {
	ts := r.CheckedAt.Local().Format("15:04:05")

	if r.Success {
		icon := "✓"
		latColor := latencyColor(r.LatencyMs)
		fmt.Printf("  %s%s%s  %s%-30s%s  %s%s%s  %s%dms%s\n",
			green, icon, reset,
			white, r.ServiceName, reset,
			gray, ts, reset,
			latColor, r.LatencyMs, reset,
		)
	} else {
		icon := "✗"
		sc := ""
		if r.StatusCode > 0 {
			sc = fmt.Sprintf("  HTTP %d", r.StatusCode)
		}
		fmt.Printf("  %s%s%s  %s%-30s%s  %s%s%s  %s%dms%s  %s%s%s%s\n",
			red, icon, reset,
			white, r.ServiceName, reset,
			gray, ts, reset,
			red, r.LatencyMs, reset,
			red, r.Error, sc, reset,
		)
	}
}

func printSummary(results []checker.Result) {
	ok, fail := 0, 0
	for _, r := range results {
		if r.Success {
			ok++
		} else {
			fail++
		}
	}
	fmt.Println()
	printf(cyan, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("  %sOK: %d%s   %sFalha: %d%s   %sTotal: %d%s\n",
		green, ok, reset,
		red, fail, reset,
		white, len(results), reset,
	)
	printf(cyan, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
}

func latencyColor(ms int64) string {
	switch {
	case ms < 300:
		return green
	case ms < 1000:
		return yellow
	default:
		return red
	}
}

func printf(color, format string, args ...any) {
	fmt.Printf(color+format+reset, args...)
}

func typeIcon(t string) string {
	switch t {
	case "frontend":
		return "🌐"
	case "backend":
		return "⚙️ "
	case "api":
		return "🔌"
	default:
		return "📡"
	}
}

func printMetricsReport(engine *metrics.Engine) {
	summaries := engine.GetAllServicesSummary()
	if len(summaries) == 0 {
		return
	}

	fmt.Println()
	printf(cyan, "┌─ MÉTRICAS (últimos %d min) %s\n", summaries[0].WindowMinutes, "─")

	for _, s := range summaries {
		uptimeColor := green
		if s.UptimePct < 99 {
			uptimeColor = yellow
		}
		if s.UptimePct < 95 {
			uptimeColor = red
		}

		latencyColor := green
		if s.P95Ms > 1000 {
			latencyColor = yellow
		}
		if s.P95Ms > 2000 {
			latencyColor = red
		}

		fmt.Printf("  %s  %-35s  %s↔ P50:%5.0fms P95:%5.0fms P99:%5.0fms%s  %sUptime: %6.2f%%%s\n",
			typeIcon(string(s.ServiceType)),
			s.ServiceName,
			latencyColor, s.P50Ms, s.P95Ms, s.P99Ms, reset,
			uptimeColor, s.UptimePct, reset,
		)
	}

	printf(cyan, "└%s\n", "─")
}

// silencia warning de unused
var _ = time.Second
var _ = typeIcon
