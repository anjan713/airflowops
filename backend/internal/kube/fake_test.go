package kube

import (
	"context"
	"testing"
)

func TestFakeHealth_IsDeterministic(t *testing.T) {
	f := NewFake()
	a, err := f.GetEnvironmentHealth(context.Background(), "ns", "rel")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	b, _ := f.GetEnvironmentHealth(context.Background(), "ns", "rel")
	if a != b {
		t.Fatalf("expected deterministic output: %+v vs %+v", a, b)
	}
	if a.WorkerPodsRunning < 1 || a.WorkerPodsRunning > 4 {
		t.Fatalf("unexpected pod count: %d", a.WorkerPodsRunning)
	}
}
