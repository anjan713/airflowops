package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	EnvStatusDeploying = "deploying"
	EnvStatusRunning   = "running"
	EnvStatusFailed    = "failed"
	EnvStatusDeleting  = "deleting"
	EnvStatusDeleted   = "deleted"

	ComponentStatusHealthy   = "healthy"
	ComponentStatusDegraded  = "degraded"
	ComponentStatusUnhealthy = "unhealthy"
	ComponentStatusUnknown   = "unknown"
)

type Environment struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	Namespace         string    `json:"namespace"`
	AirflowVersion    string    `json:"airflow_version"`
	HelmReleaseName   string    `json:"helm_release_name"`
	Status            string    `json:"status"`
	SchedulerStatus   string    `json:"scheduler_status"`
	WorkerStatus      string    `json:"worker_status"`
	WebserverStatus   string    `json:"webserver_status"`
	WorkerPodsRunning int       `json:"worker_pods_running"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func IsValidEnvStatus(s string) bool {
	switch s {
	case EnvStatusDeploying, EnvStatusRunning, EnvStatusFailed, EnvStatusDeleting, EnvStatusDeleted:
		return true
	}
	return false
}
