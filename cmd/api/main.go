package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mplan/escala-viagens/internal/config"
	"github.com/mplan/escala-viagens/internal/database"
	"github.com/mplan/escala-viagens/internal/handlers"
	"github.com/mplan/escala-viagens/internal/repositories"
	"github.com/mplan/escala-viagens/internal/services"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("falha ao carregar configuração", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL, cfg.DBLockTimeout, cfg.DBStatementTimeout)
	if err != nil {
		logger.Error("falha ao conectar ao PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if cfg.RunMigrations {
		if err := database.ApplyMigrations(ctx, pool, cfg.MigrationsDir); err != nil {
			logger.Error("falha ao aplicar migrations", "error", err)
			os.Exit(1)
		}
		logger.Info("migrations aplicadas com sucesso")
	}

	if cfg.RunSeeds {
		if err := database.ApplySeeds(ctx, pool, cfg.SeedsDir); err != nil {
			logger.Error("falha ao aplicar seeds", "error", err)
			os.Exit(1)
		}
		logger.Info("seeds aplicados com sucesso")
	}

	tripRepo := repositories.NewTripRepository(pool)
	syncSvc := services.NewSyncService(tripRepo, cfg.MinDriverRest)
	allocSvc := services.NewAllocationService(tripRepo, cfg.MinDriverRest)
	scheduleSvc := services.NewScheduleService(tripRepo)
	syncHandler := handlers.NewSyncHandler(syncSvc)
	tripHandler := handlers.NewTripHandler(allocSvc)
	garageHandler := handlers.NewGarageHandler(scheduleSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /sync/trips", syncHandler.SyncTrips)
	mux.HandleFunc("POST /trips/{id}/allocate", tripHandler.Allocate)
	mux.HandleFunc("POST /trips/{id}/cancel", tripHandler.Cancel)
	mux.HandleFunc("GET /garages/{code}/daily-schedule", garageHandler.DailySchedule)
	mux.HandleFunc("GET /garages/{code}/export", garageHandler.Export)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			http.Error(w, `{"status":"unhealthy"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("servidor HTTP iniciado", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("erro no servidor HTTP", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("encerrando servidor HTTP")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("erro ao encerrar servidor HTTP", "error", err)
	}
}
