# Technical Requirements Document: AirflowOps

## System Overview

AirflowOps has four major parts:

1. Next.js frontend for users.
2. Go REST API for application logic.
3. PostgreSQL database for persistent state.
4. Kubernetes + Helm integration for Airflow environment deployment.
5. MCP server for AI-assisted platform operations.

## Backend Requirements

The backend must be written in Go and expose REST APIs for:

- Environment management
- DAG upload and validation
- DAG deployment
- DAG run triggering
- Run status retrieval
- Log retrieval
- Dashboard metrics
- Settings management

Recommended Go structure:

```text
backend/
  cmd/api/main.go
  cmd/mcp/main.go
  internal/config/
  internal/http/
  internal/handlers/
  internal/services/
  internal/repositories/
  internal/models/
  internal/db/
  internal/kube/
  internal/helm/
  internal/airflow/
  internal/mcp/
  internal/logging/
```

## Frontend Requirements

The frontend must use Next.js and Tailwind CSS.

Required pages:

- Dashboard
- Environments
- DAGs
- Runs
- Logs
- Settings

## Database Requirements

Use PostgreSQL for:

- Airflow environment records
- DAG metadata
- DAG deployment history
- DAG run records
- Log references or stored log excerpts
- Settings
- MCP audit events

## Kubernetes Requirements

The platform should support Kubernetes-backed Airflow environments.

For a simple version:

- Use a local Kubernetes cluster such as kind or minikube.
- Use Helm to install or simulate installing Airflow.
- Store environment metadata even if the Helm action is mocked during local development.

## Helm Requirements

The platform should have a Helm service interface that supports:

- Install Airflow chart
- Upgrade Airflow release
- Uninstall release
- Get release status

Use an interface so the local demo can run in fake mode.

## Airflow Requirements

The platform should interact with Airflow at a basic level:

- Validate uploaded DAG files
- Deploy DAG files to the target environment
- Trigger DAG run through Airflow API or a simulated adapter
- Fetch DAG run status
- Fetch task logs or log references

## MCP Requirements

The MCP server should expose tools such as:

- list_airflow_environments
- get_environment_health
- list_failed_dag_runs
- get_dag_run_details
- fetch_airflow_logs
- validate_dag
- trigger_dag_run
- explain_latest_failure

The MCP server should call the Go backend API or shared service layer.

## Security Requirements

- Do not commit kubeconfig, cloud credentials, database passwords, or Airflow secrets.
- Redact secrets from logs.
- Validate file uploads.
- Only allow `.py` DAG uploads.
- Store uploaded DAG files in a safe local directory or object-storage-like abstraction.

## Testing Requirements

- Unit tests for services and validators.
- API tests for Go handlers.
- Repository tests for PostgreSQL queries.
- Fake Kubernetes and Helm adapters for local testing.
- MCP tool tests for tool input/output behavior.
