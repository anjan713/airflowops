package main

import (
	"context"
	"log"
	"os"

	"github.com/anjan713/airflowops/backend/internal/airflow"
	"github.com/anjan713/airflowops/backend/internal/config"
	"github.com/anjan713/airflowops/backend/internal/db"
	"github.com/anjan713/airflowops/backend/internal/helm"
	"github.com/anjan713/airflowops/backend/internal/kube"
	"github.com/anjan713/airflowops/backend/internal/logging"
	"github.com/anjan713/airflowops/backend/internal/mcp"
	"github.com/anjan713/airflowops/backend/internal/repositories"
	"github.com/anjan713/airflowops/backend/internal/services"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg.LogLevel)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	envRepo := repositories.NewEnvironmentRepo(pool)
	dagRepo := repositories.NewDAGRepo(pool)
	runRepo := repositories.NewDAGRunRepo(pool)
	logRepo := repositories.NewLogRepo(pool)

	var helmSvc helm.Service = helm.NewFake()
	var kubeSvc kube.Health = kube.NewFake()
	var airflowSvc airflow.Adapter = airflow.NewFake()

	envSvc := services.NewEnvironmentService(envRepo, helmSvc, kubeSvc)
	dagSvc := services.NewDAGService(dagRepo, envSvc, airflowSvc, cfg.UploadDir)
	runSvc := services.NewRunService(runRepo, dagRepo, envRepo, airflowSvc)
	logSvc := services.NewLogService(logRepo)

	audit := mcp.NewDBAudit(pool, logger)
	srv := mcp.NewServer(logger, audit)
	mcp.RegisterAll(srv, mcp.Deps{
		EnvSvc: envSvc,
		DAGSvc: dagSvc,
		RunSvc: runSvc,
		LogSvc: logSvc,
	})

	logger.Info("mcp server starting on stdio")
	if err := srv.Serve(ctx, os.Stdin, os.Stdout); err != nil {
		logger.Error("mcp serve error", "err", err)
		os.Exit(1)
	}
}
