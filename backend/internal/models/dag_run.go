package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	RunStatusQueued  = "queued"
	RunStatusRunning = "running"
	RunStatusSuccess = "success"
	RunStatusFailed  = "failed"
	RunStatusSkipped = "skipped"
	RunStatusUnknown = "unknown"
)

type DAGRun struct {
	ID            uuid.UUID  `json:"id"`
	DAGID         uuid.UUID  `json:"dag_id"`
	EnvironmentID uuid.UUID  `json:"environment_id"`
	AirflowRunID  string     `json:"airflow_run_id"`
	Status        string     `json:"status"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}
