CREATE TABLE IF NOT EXISTS dag_runs (
  id UUID PRIMARY KEY,
  dag_id UUID NOT NULL REFERENCES dags(id) ON DELETE CASCADE,
  environment_id UUID NOT NULL REFERENCES airflow_environments(id),
  airflow_run_id TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_dag_runs_dag ON dag_runs(dag_id);
CREATE INDEX IF NOT EXISTS idx_dag_runs_env ON dag_runs(environment_id);
CREATE INDEX IF NOT EXISTS idx_dag_runs_status ON dag_runs(status);
