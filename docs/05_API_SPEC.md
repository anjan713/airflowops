# REST API Specification: AirflowOps

Base URL:

```text
/api/v1
```

## Health

### GET /health

Returns API health.

Response:

```json
{
  "status": "ok"
}
```

## Dashboard

### GET /dashboard/summary

Returns dashboard metrics.

Response:

```json
{
  "total_environments": 4,
  "running_dags": 12,
  "failed_dag_runs": 2,
  "scheduler_health": "Healthy",
  "worker_pods_running": 6
}
```

## Environments

### GET /environments

Returns all Airflow environments.

### POST /environments

Creates an Airflow environment.

Request:

```json
{
  "name": "dev-airflow",
  "namespace": "airflow-dev",
  "airflow_version": "2.9.3",
  "worker_replicas": 2
}
```

Response:

```json
{
  "id": "uuid",
  "name": "dev-airflow",
  "status": "deploying"
}
```

### GET /environments/{id}

Returns environment details.

### POST /environments/{id}/sync-health

Refreshes scheduler, worker, and webserver health from Kubernetes/Airflow adapters.

### DELETE /environments/{id}

Deletes an Airflow environment.

## DAGs

### GET /dags

Query params:

- `environment_id`
- `status`

Returns DAGs.

### POST /dags/upload

Uploads a DAG file.

Request:

- multipart form data
- `environment_id`
- `file`

Response:

```json
{
  "dag_id": "uuid",
  "validation_status": "valid",
  "validation_message": "DAG validation passed"
}
```

### POST /dags/{id}/validate

Validates a DAG.

### POST /dags/{id}/deploy

Deploys a DAG to its Airflow environment.

### POST /dags/{id}/runs

Triggers a DAG run.

Request:

```json
{
  "conf": {}
}
```

## Runs

### GET /runs

Query params:

- `environment_id`
- `dag_id`
- `status`

Returns DAG runs.

### GET /runs/{id}

Returns DAG run details.

## Logs

### GET /logs

Query params:

- `environment_id`
- `dag_id`
- `dag_run_id`
- `source`
- `level`

Returns logs.

Example sources:

- scheduler
- worker
- webserver
- task
- kubernetes

## Settings

### GET /settings

Returns platform settings.

### PUT /settings

Updates settings.

Request:

```json
{
  "default_namespace_prefix": "airflow",
  "default_airflow_version": "2.9.3",
  "helm_chart_version": "1.15.0",
  "log_retention_days": "7",
  "mcp_enabled": "true"
}
```
