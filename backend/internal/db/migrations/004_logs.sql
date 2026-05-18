CREATE TABLE IF NOT EXISTS logs (
  id UUID PRIMARY KEY,
  environment_id UUID REFERENCES airflow_environments(id) ON DELETE SET NULL,
  dag_id UUID REFERENCES dags(id) ON DELETE SET NULL,
  dag_run_id UUID REFERENCES dag_runs(id) ON DELETE SET NULL,
  source TEXT NOT NULL,
  level TEXT NOT NULL DEFAULT 'info',
  message TEXT NOT NULL,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_logs_env ON logs(environment_id);
CREATE INDEX IF NOT EXISTS idx_logs_dag ON logs(dag_id);
CREATE INDEX IF NOT EXISTS idx_logs_run ON logs(dag_run_id);
CREATE INDEX IF NOT EXISTS idx_logs_source ON logs(source);
CREATE INDEX IF NOT EXISTS idx_logs_level ON logs(level);
CREATE INDEX IF NOT EXISTS idx_logs_created_at ON logs(created_at DESC);

CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS mcp_audit_events (
  id UUID PRIMARY KEY,
  tool_name TEXT NOT NULL,
  input JSONB NOT NULL DEFAULT '{}'::jsonb,
  output_summary TEXT,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mcp_audit_tool ON mcp_audit_events(tool_name);
CREATE INDEX IF NOT EXISTS idx_mcp_audit_created_at ON mcp_audit_events(created_at DESC);
