# Backend Schema: PostgreSQL

## airflow_environments

Stores managed Airflow environments.

```sql
CREATE TABLE airflow_environments (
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
```

Allowed `status` values:

- deploying
- running
- failed
- deleting
- deleted

## dags

Stores uploaded DAG metadata.

```sql
CREATE TABLE dags (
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
```

Allowed `validation_status` values:

- pending
- valid
- invalid

Allowed `deployed_status` values:

- not_deployed
- deploying
- deployed
- failed

## dag_deployments

Stores DAG deployment attempts.

```sql
CREATE TABLE dag_deployments (
  id UUID PRIMARY KEY,
  dag_id UUID NOT NULL REFERENCES dags(id),
  environment_id UUID NOT NULL REFERENCES airflow_environments(id),
  status TEXT NOT NULL,
  message TEXT,
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at TIMESTAMPTZ
);
```

## dag_runs

Stores DAG run history.

```sql
CREATE TABLE dag_runs (
  id UUID PRIMARY KEY,
  dag_id UUID NOT NULL REFERENCES dags(id),
  environment_id UUID NOT NULL REFERENCES airflow_environments(id),
  airflow_run_id TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

Allowed `status` values:

- queued
- running
- success
- failed
- skipped
- unknown

## logs

Stores log references or short log excerpts.

```sql
CREATE TABLE logs (
  id UUID PRIMARY KEY,
  environment_id UUID REFERENCES airflow_environments(id),
  dag_id UUID REFERENCES dags(id),
  dag_run_id UUID REFERENCES dag_runs(id),
  source TEXT NOT NULL,
  level TEXT NOT NULL DEFAULT 'info',
  message TEXT NOT NULL,
  metadata JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

Allowed `source` values:

- scheduler
- worker
- webserver
- task
- kubernetes
- helm
- backend
- mcp

## settings

Stores simple platform settings.

```sql
CREATE TABLE settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

## mcp_audit_events

Stores MCP tool usage history.

```sql
CREATE TABLE mcp_audit_events (
  id UUID PRIMARY KEY,
  tool_name TEXT NOT NULL,
  input JSONB NOT NULL DEFAULT '{}',
  output_summary TEXT,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```
