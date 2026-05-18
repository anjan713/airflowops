package airflow

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
)

type FakeAdapter struct {
	mu      sync.Mutex
	rand    *rand.Rand
	deploys map[string]bool
	runs    map[string]Run
}

func NewFake() *FakeAdapter {
	return &FakeAdapter{
		rand:    rand.New(rand.NewSource(time.Now().UnixNano())),
		deploys: map[string]bool{},
		runs:    map[string]Run{},
	}
}

func deployKey(ns, rel, dagID string) string {
	return ns + "/" + rel + "/" + dagID
}

func (f *FakeAdapter) DeployDAG(_ context.Context, namespace, releaseName, dagID, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deploys[deployKey(namespace, releaseName, dagID)] = true
	return nil
}

func (f *FakeAdapter) TriggerRun(_ context.Context, namespace, releaseName, dagID string, _ map[string]any) (Run, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.deploys[deployKey(namespace, releaseName, dagID)] {
		return Run{}, fmt.Errorf("dag %s is not deployed to %s/%s", dagID, namespace, releaseName)
	}
	now := time.Now().UTC()
	completed := now.Add(time.Duration(2+f.rand.Intn(8)) * time.Second)
	statuses := []RunStatus{RunStatusSuccess, RunStatusSuccess, RunStatusSuccess, RunStatusFailed}
	r := Run{
		AirflowRunID: "manual__" + uuid.NewString(),
		DAGID:        dagID,
		Status:       statuses[f.rand.Intn(len(statuses))],
		StartedAt:    now,
		CompletedAt:  &completed,
	}
	if r.Status == RunStatusFailed {
		r.LogSnippet = "Task failed: NullPointerException at extract_step.py:42 (simulated)"
	} else {
		r.LogSnippet = "Run completed successfully (simulated)"
	}
	f.runs[r.AirflowRunID] = r
	return r, nil
}

func (f *FakeAdapter) GetRun(_ context.Context, _, _, _, runID string) (Run, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.runs[runID]
	if !ok {
		return Run{}, fmt.Errorf("run %s not found", runID)
	}
	return r, nil
}
