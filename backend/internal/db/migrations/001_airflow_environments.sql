CREATE TABLE IF NOT EXISTS airflow_environments (
  id UUID PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  namespace TEXT NOT NULL UNIQUE,
  airflow_version TEXT NOT NULL,
  helm_release_name TEXT NOT NULL,
  status TEXT NOT NULL,
  scheduler_status TEXT NOT NULL DEFAULT 'unknown',
  worker_status TEXT NOT NULL DEFAULT 'unknown',
  webserver_status TEXT NOT NULL DEFAULT 'unknown',
  worker_pods_running INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_airflow_envs_status ON airflow_environments(status);
