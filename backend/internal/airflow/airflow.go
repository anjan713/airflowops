package airflow

import (
	"context"
	"time"
)

type RunStatus string

const (
	RunStatusQueued  RunStatus = "queued"
	RunStatusRunning RunStatus = "running"
	RunStatusSuccess RunStatus = "success"
	RunStatusFailed  RunStatus = "failed"
	RunStatusSkipped RunStatus = "skipped"
	RunStatusUnknown RunStatus = "unknown"
)

type Run struct {
	AirflowRunID string
	DAGID        string
	Status       RunStatus
	StartedAt    time.Time
	CompletedAt  *time.Time
	LogSnippet   string
}

type Adapter interface {
	DeployDAG(ctx context.Context, namespace, releaseName, dagID, filePath string) error
	TriggerRun(ctx context.Context, namespace, releaseName, dagID string, conf map[string]any) (Run, error)
	GetRun(ctx context.Context, namespace, releaseName, dagID, runID string) (Run, error)
}
