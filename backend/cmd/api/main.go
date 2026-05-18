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

	"github.com/anjan713/airflowops/backend/internal/airflow"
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
	dagRepo := repositories.NewDAGRepo(pool)
	runRepo := repositories.NewDAGRunRepo(pool)
	logRepo := repositories.NewLogRepo(pool)
	settingsRepo := repositories.NewSettingsRepo(pool)

	var helmSvc helm.Service
	if cfg.HelmFake {
		helmSvc = helm.NewFake()
	} else {
		log.Fatalf("real Helm backend is not yet implemented; set HELM_FAKE=true")
	}
	var kubeSvc kube.Health
	if cfg.KubeFake {
		kubeSvc = kube.NewFake()
	} else {
		log.Fatalf("real Kubernetes backend is not yet implemented; set KUBE_FAKE=true")
	}
	var airflowSvc airflow.Adapter
	if cfg.AirflowFake {
		airflowSvc = airflow.NewFake()
	} else {
		log.Fatalf("real Airflow adapter is not yet implemented; set AIRFLOW_FAKE=true")
	}

	envSvc := services.NewEnvironmentService(envRepo, helmSvc, kubeSvc)
	dagSvc := services.NewDAGService(dagRepo, envSvc, airflowSvc, cfg.UploadDir)
	runSvc := services.NewRunService(runRepo, dagRepo, envRepo, airflowSvc)
	logSvc := services.NewLogService(logRepo)
	dashSvc := services.NewDashboardService(envRepo, dagRepo, runRepo)

	envH := handlers.NewEnvironmentHandler(envSvc)
	dagH := handlers.NewDAGHandler(dagSvc)
	runH := handlers.NewRunHandler(runSvc)
	logH := handlers.NewLogHandler(logSvc)
	settingsH := handlers.NewSettingsHandler(settingsRepo)
	dashH := handlers.NewDashboardHandler(dashSvc)

	router := httpapi.NewRouter(logger, envH, dagH, runH, logH, settingsH, dashH)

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
