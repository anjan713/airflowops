package helm

import "context"

type ReleaseStatus string

const (
	ReleaseStatusDeployed ReleaseStatus = "deployed"
	ReleaseStatusFailed   ReleaseStatus = "failed"
	ReleaseStatusPending  ReleaseStatus = "pending"
	ReleaseStatusMissing  ReleaseStatus = "missing"
)

type InstallParams struct {
	ReleaseName    string
	Namespace      string
	ChartVersion   string
	AirflowVersion string
	WorkerReplicas int
}

type Service interface {
	Install(ctx context.Context, p InstallParams) error
	Upgrade(ctx context.Context, p InstallParams) error
	Uninstall(ctx context.Context, releaseName, namespace string) error
	Status(ctx context.Context, releaseName, namespace string) (ReleaseStatus, error)
}
