# Implementation Plan: AirflowOps

Each phase must be split into small commit-sized units. Do not commit only at the end of a phase.

## Phase 1: Project Scaffolding

Small implementation steps:

1. Create monorepo folders: `backend`, `frontend`, `infra`, `docs`.
2. Add Go module and basic API entry point.
3. Add Next.js + Tailwind frontend scaffold.
4. Add Dockerfile for backend.
5. Add docker-compose with backend and PostgreSQL.
6. Add basic GitHub Actions workflow.

## Phase 2: Backend Core

Small implementation steps:

1. Add config loader.
2. Add structured logging.
3. Add PostgreSQL connection.
4. Add database migration setup.
5. Add health route.
6. Add error response format.

## Phase 3: Environment Management

Small implementation steps:

1. Add `airflow_environments` migration.
2. Add environment model.
3. Add environment repository.
4. Add create environment service.
5. Add list environments route.
6. Add environment detail route.
7. Add delete environment route.
8. Add tests for environment repository and handlers.

## Phase 4: Helm and Kubernetes Adapters

Small implementation steps:

1. Define Helm service interface.
2. Add fake Helm adapter for local development.
3. Define Kubernetes health interface.
4. Add fake Kubernetes health adapter.
5. Connect create environment flow to Helm adapter.
6. Connect sync health endpoint to Kubernetes adapter.
7. Add tests for adapter behavior.

## Phase 5: DAG Management

Small implementation steps:

1. Add `dags` migration.
2. Add DAG model and repository.
3. Add file upload route.
4. Add file extension and size validation.
5. Add basic Python DAG validation service.
6. Add DAG deployment status model.
7. Add deploy DAG endpoint.
8. Add tests for upload, validation, and deployment.

## Phase 6: DAG Runs

Small implementation steps:

1. Add `dag_runs` migration.
2. Add DAG run model and repository.
3. Define Airflow API adapter interface.
4. Add fake Airflow adapter.
5. Add trigger DAG run endpoint.
6. Add list DAG runs endpoint.
7. Add run details endpoint.
8. Add tests for run APIs.

## Phase 7: Logs

Small implementation steps:

1. Add `logs` migration.
2. Add log model and repository.
3. Add backend log recording service.
4. Add log query endpoint.
5. Add fake scheduler/worker/webserver/task/Kubernetes logs.
6. Add log filters by source and level.
7. Add tests for log queries.

## Phase 8: Frontend Pages

Small implementation steps:

1. Add shared API client.
2. Build Dashboard cards.
3. Build Environments table.
4. Build Environment detail view.
5. Build DAG upload form.
6. Build DAG validation and deployment actions.
7. Build Runs table.
8. Build Logs page with filters.
9. Build Settings page.

## Phase 9: MCP Server

Small implementation steps:

1. Add MCP server entry point in Go.
2. Add MCP tool registration structure.
3. Add `list_airflow_environments` tool.
4. Add `get_environment_health` tool.
5. Add `list_failed_dag_runs` tool.
6. Add `fetch_airflow_logs` tool.
7. Add `validate_dag` tool.
8. Add `trigger_dag_run` tool.
9. Add MCP audit event logging.
10. Add example Claude Code MCP config.

## Phase 10: Final Polish

Small implementation steps:

1. Add seed data for demo environments.
2. Add README quickstart.
3. Add screenshots or screen descriptions.
4. Add API examples.
5. Add resume bullet points.
6. Add final test coverage.
7. Add project demo script.
