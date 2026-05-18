package helm

import (
	"context"
	"testing"
)

func TestFakeService_InstallAndStatus(t *testing.T) {
	f := NewFake()
	ctx := context.Background()

	st, err := f.Status(ctx, "rel-a", "ns-a")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st != ReleaseStatusMissing {
		t.Fatalf("want missing, got %s", st)
	}

	if err := f.Install(ctx, InstallParams{ReleaseName: "rel-a", Namespace: "ns-a", AirflowVersion: "2.9.3"}); err != nil {
		t.Fatalf("install: %v", err)
	}
	st, _ = f.Status(ctx, "rel-a", "ns-a")
	if st != ReleaseStatusDeployed {
		t.Fatalf("want deployed, got %s", st)
	}

	if err := f.Uninstall(ctx, "rel-a", "ns-a"); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	st, _ = f.Status(ctx, "rel-a", "ns-a")
	if st != ReleaseStatusMissing {
		t.Fatalf("want missing after uninstall, got %s", st)
	}
}
