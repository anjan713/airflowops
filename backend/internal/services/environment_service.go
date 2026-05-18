package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/anjan713/airflowops/backend/internal/helm"
	"github.com/anjan713/airflowops/backend/internal/kube"
	"github.com/anjan713/airflowops/backend/internal/models"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

type EnvironmentService struct {
	repo *repositories.EnvironmentRepo
	helm helm.Service
	kube kube.Health
}

func NewEnvironmentService(repo *repositories.EnvironmentRepo, h helm.Service, k kube.Health) *EnvironmentService {
	return &EnvironmentService{repo: repo, helm: h, kube: k}
}

type CreateEnvironmentInput struct {
	Name           string `json:"name"`
	Namespace      string `json:"namespace"`
	AirflowVersion string `json:"airflow_version"`
	WorkerReplicas int    `json:"worker_replicas"`
}

var ErrInvalidInput = errors.New("invalid input")

func (s *EnvironmentService) Create(ctx context.Context, in CreateEnvironmentInput) (*models.Environment, error) {
	name := strings.TrimSpace(in.Name)
	ns := strings.TrimSpace(in.Namespace)
	ver := strings.TrimSpace(in.AirflowVersion)
	if name == "" || ns == "" || ver == "" {
		return nil, fmt.Errorf("%w: name, namespace, airflow_version required", ErrInvalidInput)
	}
	if in.WorkerReplicas < 0 {
		return nil, fmt.Errorf("%w: worker_replicas must be >= 0", ErrInvalidInput)
	}
	if in.WorkerReplicas == 0 {
		in.WorkerReplicas = 1
	}

	now := time.Now().UTC()
	env := &models.Environment{
		ID:                uuid.New(),
		Name:              name,
		Namespace:         ns,
		AirflowVersion:    ver,
		HelmReleaseName:   name,
		Status:            models.EnvStatusDeploying,
		SchedulerStatus:   models.ComponentStatusUnknown,
		WorkerStatus:      models.ComponentStatusUnknown,
		WebserverStatus:   models.ComponentStatusUnknown,
		WorkerPodsRunning: 0,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.repo.Create(ctx, env); err != nil {
		return nil, err
	}

	go s.installAsync(env, in.WorkerReplicas)

	return env, nil
}

func (s *EnvironmentService) installAsync(env *models.Environment, workers int) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	err := s.helm.Install(ctx, helm.InstallParams{
		ReleaseName:    env.HelmReleaseName,
		Namespace:      env.Namespace,
		AirflowVersion: env.AirflowVersion,
		WorkerReplicas: workers,
	})
	if err != nil {
		_ = s.repo.UpdateStatus(ctx, env.ID, models.EnvStatusFailed)
		return
	}
	_ = s.repo.UpdateStatus(ctx, env.ID, models.EnvStatusRunning)
	_, _ = s.SyncHealth(ctx, env.ID)
}

func (s *EnvironmentService) List(ctx context.Context) ([]models.Environment, error) {
	return s.repo.List(ctx)
}

func (s *EnvironmentService) Get(ctx context.Context, id uuid.UUID) (*models.Environment, error) {
	return s.repo.Get(ctx, id)
}

func (s *EnvironmentService) GetByName(ctx context.Context, name string) (*models.Environment, error) {
	return s.repo.GetByName(ctx, name)
}

func (s *EnvironmentService) Delete(ctx context.Context, id uuid.UUID) error {
	env, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateStatus(ctx, id, models.EnvStatusDeleting); err != nil {
		return err
	}
	if err := s.helm.Uninstall(ctx, env.HelmReleaseName, env.Namespace); err != nil {
		return fmt.Errorf("helm uninstall: %w", err)
	}
	return s.repo.Delete(ctx, id)
}

func (s *EnvironmentService) SyncHealth(ctx context.Context, id uuid.UUID) (*models.Environment, error) {
	env, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	h, err := s.kube.GetEnvironmentHealth(ctx, env.Namespace, env.HelmReleaseName)
	if err != nil {
		return nil, fmt.Errorf("get health: %w", err)
	}
	if err := s.repo.UpdateHealth(ctx, env.ID, h.Scheduler, h.Worker, h.Webserver, h.WorkerPodsRunning); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, id)
}
