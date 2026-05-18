# Test Plan: AirflowOps

## Testing Goals

The project should prove that the platform is reliable, easy to debug, and safe to run locally.

## Backend Tests

### Unit Tests

Test:

- Config loading
- Input validation
- Environment service logic
- DAG validation logic
- Log filtering logic
- MCP tool handlers

### Repository Tests

Test PostgreSQL queries for:

- Environments
- DAGs
- DAG deployments
- DAG runs
- Logs
- Settings
- MCP audit events

### Handler/API Tests

Test REST endpoints:

- `GET /health`
- `GET /dashboard/summary`
- `POST /environments`
- `GET /environments`
- `POST /dags/upload`
- `POST /dags/{id}/validate`
- `POST /dags/{id}/deploy`
- `POST /dags/{id}/runs`
- `GET /runs`
- `GET /logs`

## Adapter Tests

Use fake adapters for local development:

- Fake Helm adapter
- Fake Kubernetes adapter
- Fake Airflow API adapter

Test that services correctly call the adapter interfaces.

## Frontend Tests

Test:

- Dashboard renders metrics
- Environments table renders status badges
- DAG upload form validates file type
- Runs page filters by status
- Logs page filters by source

## MCP Tests

Test each MCP tool:

- Correct input parsing
- Correct backend/service call
- Correct output shape
- Audit event created
- Errors are returned clearly

## CI Checks

GitHub Actions should run:

- Go tests
- Go vet
- Go formatting check
- Frontend lint
- Frontend build
- Docker build
