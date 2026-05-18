package kube

import "context"

type ComponentHealth struct {
	Scheduler         string
	Worker            string
	Webserver         string
	WorkerPodsRunning int
}

type Health interface {
	GetEnvironmentHealth(ctx context.Context, namespace, releaseName string) (ComponentHealth, error)
}
