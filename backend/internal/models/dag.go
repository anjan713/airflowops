package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	ValidationStatusPending = "pending"
	ValidationStatusValid   = "valid"
	ValidationStatusInvalid = "invalid"

	DeployStatusNotDeployed = "not_deployed"
	DeployStatusDeploying   = "deploying"
	DeployStatusDeployed    = "deployed"
	DeployStatusFailed      = "failed"
)

type DAG struct {
	ID                uuid.UUID `json:"id"`
	EnvironmentID     uuid.UUID `json:"environment_id"`
	DAGID             string    `json:"dag_id"`
	FileName          string    `json:"file_name"`
	FilePath          string    `json:"-"`
	ValidationStatus  string    `json:"validation_status"`
	ValidationMessage string    `json:"validation_message,omitempty"`
	DeployedStatus    string    `json:"deployed_status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type DAGDeployment struct {
	ID            uuid.UUID  `json:"id"`
	DAGID         uuid.UUID  `json:"dag_id"`
	EnvironmentID uuid.UUID  `json:"environment_id"`
	Status        string     `json:"status"`
	Message       string     `json:"message,omitempty"`
	StartedAt     time.Time  `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}
