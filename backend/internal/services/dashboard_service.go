package services

import (
	"context"

	"github.com/anjan713/airflowops/backend/internal/models"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

type DashboardSummary struct {
	TotalEnvironments int    `json:"total_environments"`
	RunningDAGs       int    `json:"running_dags"`
	FailedDAGRuns     int    `json:"failed_dag_runs"`
	SchedulerHealth   string `json:"scheduler_health"`
	WorkerPodsRunning int    `json:"worker_pods_running"`
}

type DashboardService struct {
	envRepo *repositories.EnvironmentRepo
	dagRepo *repositories.DAGRepo
	runRepo *repositories.DAGRunRepo
}

func NewDashboardService(e *repositories.EnvironmentRepo, d *repositories.DAGRepo, r *repositories.DAGRunRepo) *DashboardService {
	return &DashboardService{envRepo: e, dagRepo: d, runRepo: r}
}

func (s *DashboardService) Summary(ctx context.Context) (*DashboardSummary, error) {
	envs, err := s.envRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	dags, err := s.dagRepo.List(ctx, nil, models.DeployStatusDeployed)
	if err != nil {
		return nil, err
	}
	failed, err := s.runRepo.CountByStatus(ctx, models.RunStatusFailed)
	if err != nil {
		return nil, err
	}

	scheduler := "Unknown"
	workerPods := 0
	healthyCount := 0
	for _, e := range envs {
		workerPods += e.WorkerPodsRunning
		if e.SchedulerStatus == models.ComponentStatusHealthy {
			healthyCount++
		}
	}
	switch {
	case len(envs) == 0:
		scheduler = "Unknown"
	case healthyCount == len(envs):
		scheduler = "Healthy"
	case healthyCount > 0:
		scheduler = "Degraded"
	default:
		scheduler = "Unhealthy"
	}

	return &DashboardSummary{
		TotalEnvironments: len(envs),
		RunningDAGs:       len(dags),
		FailedDAGRuns:     failed,
		SchedulerHealth:   scheduler,
		WorkerPodsRunning: workerPods,
	}, nil
}
