package helm

import (
	"context"
	"sync"
)

type FakeService struct {
	mu       sync.Mutex
	releases map[string]ReleaseStatus
}

func NewFake() *FakeService {
	return &FakeService{releases: map[string]ReleaseStatus{}}
}

func key(releaseName, namespace string) string {
	return namespace + "/" + releaseName
}

func (f *FakeService) Install(_ context.Context, p InstallParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releases[key(p.ReleaseName, p.Namespace)] = ReleaseStatusDeployed
	return nil
}

func (f *FakeService) Upgrade(_ context.Context, p InstallParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releases[key(p.ReleaseName, p.Namespace)] = ReleaseStatusDeployed
	return nil
}

func (f *FakeService) Uninstall(_ context.Context, releaseName, namespace string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.releases, key(releaseName, namespace))
	return nil
}

func (f *FakeService) Status(_ context.Context, releaseName, namespace string) (ReleaseStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.releases[key(releaseName, namespace)]
	if !ok {
		return ReleaseStatusMissing, nil
	}
	return s, nil
}
