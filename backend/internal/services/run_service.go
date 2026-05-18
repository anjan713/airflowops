package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/anjan713/airflowops/backend/internal/airflow"
	"github.com/anjan713/airflowops/backend/internal/models"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

type RunService struct {
	repo    *repositories.DAGRunRepo
	dagRepo *repositories.DAGRepo
	envRepo *repositories.EnvironmentRepo
	airflow airflow.Adapter
}

func NewRunService(r *repositories.DAGRunRepo, d *repositories.DAGRepo, e *repositories.EnvironmentRepo, a airflow.Adapter) *RunService {
	return &RunService{repo: r, dagRepo: d, envRepo: e, airflow: a}
}

func (s *RunService) Trigger(ctx context.Context, dagID uuid.UUID, conf map[string]any) (*models.DAGRun, error) {
	dag, err := s.dagRepo.Get(ctx, dagID)
	if err != nil {
		return nil, err
	}
	if dag.DeployedStatus != models.DeployStatusDeployed {
		return nil, fmt.Errorf("%w: dag is not deployed", ErrInvalidInput)
	}
	env, err := s.envRepo.Get(ctx, dag.EnvironmentID)
	if err != nil {
		return nil, err
	}

	r, err := s.airflow.TriggerRun(ctx, env.Namespace, env.HelmReleaseName, dag.DAGID, conf)
	if err != nil {
		return nil, fmt.Errorf("trigger run: %w", err)
	}

	startedAt := r.StartedAt
	run := &models.DAGRun{
		ID:            uuid.New(),
		DAGID:         dag.ID,
		EnvironmentID: env.ID,
		AirflowRunID:  r.AirflowRunID,
		Status:        string(r.Status),
		StartedAt:     &startedAt,
		CompletedAt:   r.CompletedAt,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

func (s *RunService) List(ctx context.Context, f repositories.RunFilter) ([]models.DAGRun, error) {
	return s.repo.List(ctx, f)
}

func (s *RunService) Get(ctx context.Context, id uuid.UUID) (*models.DAGRun, error) {
	return s.repo.Get(ctx, id)
}

func (s *RunService) ListFailedByEnvironment(ctx context.Context, envID uuid.UUID, limit int) ([]models.DAGRun, error) {
	return s.repo.ListFailedByEnvironment(ctx, envID, limit)
}
