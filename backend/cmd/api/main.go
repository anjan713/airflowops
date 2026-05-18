package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anjan713/airflowops/backend/internal/config"
	"github.com/anjan713/airflowops/backend/internal/db"
	"github.com/anjan713/airflowops/backend/internal/handlers"
	"github.com/anjan713/airflowops/backend/internal/helm"
	httpapi "github.com/anjan713/airflowops/backend/internal/http"
	"github.com/anjan713/airflowops/backend/internal/kube"
	"github.com/anjan713/airflowops/backend/internal/logging"
	"github.com/anjan713/airflowops/backend/internal/repositories"
	"github.com/anjan713/airflowops/backend/internal/services"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg.LogLevel)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(context.Background(), pool); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	envRepo := repositories.NewEnvironmentRepo(pool)

	var helmSvc helm.Service = helm.NewFake()
	var kubeSvc kube.Health = kube.NewFake()
	_ = cfg.HelmFake
	_ = cfg.KubeFake

	envSvc := services.NewEnvironmentService(envRepo, helmSvc, kubeSvc)
	envH := handlers.NewEnvironmentHandler(envSvc)

	router := httpapi.NewRouter(logger, envH)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("shutting down api")
	shutCtx, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	if err := srv.Shutdown(shutCtx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
}
