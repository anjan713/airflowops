package kube

import (
	"context"
	"hash/fnv"

	"github.com/anjan713/airflowops/backend/internal/models"
)

type FakeHealth struct{}

func NewFake() *FakeHealth { return &FakeHealth{} }

func (f *FakeHealth) GetEnvironmentHealth(_ context.Context, namespace, releaseName string) (ComponentHealth, error) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(namespace + "/" + releaseName))
	seed := h.Sum32()

	healthy := []string{
		models.ComponentStatusHealthy,
		models.ComponentStatusHealthy,
		models.ComponentStatusHealthy,
		models.ComponentStatusDegraded,
	}
	scheduler := healthy[seed%uint32(len(healthy))]
	worker := healthy[(seed/3)%uint32(len(healthy))]
	webserver := healthy[(seed/7)%uint32(len(healthy))]
	pods := int(seed%4) + 1

	return ComponentHealth{
		Scheduler:         scheduler,
		Worker:            worker,
		Webserver:         webserver,
		WorkerPodsRunning: pods,
	}, nil
}
