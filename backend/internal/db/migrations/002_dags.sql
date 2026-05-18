CREATE TABLE IF NOT EXISTS dags (
  id UUID PRIMARY KEY,
  environment_id UUID NOT NULL REFERENCES airflow_environments(id),
  dag_id TEXT NOT NULL,
  file_name TEXT NOT NULL,
  file_path TEXT NOT NULL,
  validation_status TEXT NOT NULL,
  validation_message TEXT,
  deployed_status TEXT NOT NULL DEFAULT 'not_deployed',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(environment_id, dag_id)
);

CREATE INDEX IF NOT EXISTS idx_dags_env ON dags(environment_id);
CREATE INDEX IF NOT EXISTS idx_dags_validation_status ON dags(validation_status);

CREATE TABLE IF NOT EXISTS dag_deployments (
  id UUID PRIMARY KEY,
  dag_id UUID NOT NULL REFERENCES dags(id) ON DELETE CASCADE,
  environment_id UUID NOT NULL REFERENCES airflow_environments(id),
  status TEXT NOT NULL,
  message TEXT,
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_dag_deployments_dag ON dag_deployments(dag_id);
