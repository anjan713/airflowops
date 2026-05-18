package services

import (
	"context"
	"testing"

	"github.com/anjan713/airflowops/backend/internal/helm"
	"github.com/anjan713/airflowops/backend/internal/kube"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

func TestCreate_InvalidInput(t *testing.T) {
	s := NewEnvironmentService((*repositories.EnvironmentRepo)(nil), helm.NewFake(), kube.NewFake())

	cases := []CreateEnvironmentInput{
		{Name: "", Namespace: "ns", AirflowVersion: "2.9.3"},
		{Name: "n", Namespace: "", AirflowVersion: "2.9.3"},
		{Name: "n", Namespace: "ns", AirflowVersion: ""},
		{Name: "n", Namespace: "ns", AirflowVersion: "2.9.3", WorkerReplicas: -1},
	}
	for _, in := range cases {
		_, err := s.Create(context.Background(), in)
		if err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
