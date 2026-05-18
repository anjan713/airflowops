package services

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/anjan713/airflowops/backend/internal/models"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

type LogService struct {
	repo *repositories.LogRepo
}

func NewLogService(r *repositories.LogRepo) *LogService {
	return &LogService{repo: r}
}

func (s *LogService) Record(ctx context.Context, e *models.LogEntry) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now().UTC()
	}
	if e.Level == "" {
		e.Level = models.LogLevelInfo
	}
	return s.repo.Insert(ctx, e)
}

func (s *LogService) List(ctx context.Context, f repositories.LogFilter) ([]models.LogEntry, error) {
	return s.repo.List(ctx, f)
}
