package services

import (
	"testing"

	"github.com/anjan713/airflowops/backend/internal/models"
)

func TestValidate_GoodDAG(t *testing.T) {
	s := &DAGService{}
	content := []byte(`
from airflow import DAG
from datetime import datetime

with DAG(
    "daily_sales_report",
    start_date=datetime(2024, 1, 1),
) as dag:
    pass
`)
	v := s.Validate(content, "daily_sales_report.py")
	if v.Status != models.ValidationStatusValid {
		t.Fatalf("expected valid, got %s (msg=%s)", v.Status, v.Message)
	}
	if v.DAGID != "daily_sales_report" {
		t.Fatalf("expected dag_id daily_sales_report, got %s", v.DAGID)
	}
}

func TestValidate_MissingImport(t *testing.T) {
	s := &DAGService{}
	v := s.Validate([]byte(`print("hi")`), "x.py")
	if v.Status != models.ValidationStatusInvalid {
		t.Fatalf("expected invalid, got %s", v.Status)
	}
}

func TestValidate_MissingDAGDecl(t *testing.T) {
	s := &DAGService{}
	v := s.Validate([]byte("from airflow.operators.python import PythonOperator\n"), "x.py")
	if v.Status != models.ValidationStatusInvalid {
		t.Fatalf("expected invalid, got %s", v.Status)
	}
}

func TestValidate_Empty(t *testing.T) {
	s := &DAGService{}
	v := s.Validate(nil, "x.py")
	if v.Status != models.ValidationStatusInvalid {
		t.Fatalf("expected invalid, got %s", v.Status)
	}
}

func TestSafeFileName(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd": "passwd",
		"my dag.py":        "my_dag.py",
		"good_name-1.py":   "good_name-1.py",
		"weird!@#$.py":     "weird.py",
	}
	for in, want := range cases {
		got := safeFileName(in)
		if got != want {
			t.Fatalf("safeFileName(%q)=%q want %q", in, got, want)
		}
	}
}
