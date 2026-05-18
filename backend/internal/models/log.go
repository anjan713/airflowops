package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	LogSourceScheduler  = "scheduler"
	LogSourceWorker     = "worker"
	LogSourceWebserver  = "webserver"
	LogSourceTask       = "task"
	LogSourceKubernetes = "kubernetes"
	LogSourceHelm       = "helm"
	LogSourceBackend    = "backend"
	LogSourceMCP        = "mcp"

	LogLevelDebug = "debug"
	LogLevelInfo  = "info"
	LogLevelWarn  = "warn"
	LogLevelError = "error"
)

type LogEntry struct {
	ID            uuid.UUID      `json:"id"`
	EnvironmentID *uuid.UUID     `json:"environment_id,omitempty"`
	DAGID         *uuid.UUID     `json:"dag_id,omitempty"`
	DAGRunID      *uuid.UUID     `json:"dag_run_id,omitempty"`
	Source        string         `json:"source"`
	Level         string         `json:"level"`
	Message       string         `json:"message"`
	Metadata      map[string]any `json:"metadata,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
}
