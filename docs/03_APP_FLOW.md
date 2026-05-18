# Application Flow: AirflowOps

## 1. Dashboard Flow

1. User opens Dashboard.
2. Frontend calls `GET /api/v1/dashboard/summary`.
3. Backend aggregates data from PostgreSQL and Kubernetes health adapters.
4. Frontend displays:
   - Total Airflow Environments
   - Running DAGs
   - Failed DAG Runs
   - Scheduler Health
   - Worker Pods

## 2. Create Airflow Environment Flow

1. User opens Environments page.
2. User clicks Create Environment.
3. User enters:
   - Environment name
   - Namespace
   - Airflow version
   - Worker replica count
4. Frontend calls `POST /api/v1/environments`.
5. Backend validates input.
6. Backend creates environment record with status `deploying`.
7. Backend calls Helm service to install Airflow.
8. Backend updates status to `running` or `failed`.
9. Frontend shows environment status.

## 3. DAG Upload and Validation Flow

1. User opens DAGs page.
2. User selects target environment.
3. User uploads Python DAG file.
4. Frontend calls `POST /api/v1/dags/upload`.
5. Backend validates:
   - File extension is `.py`
   - File size is within limit
   - Basic DAG syntax is valid
   - Required Airflow imports or DAG definition exist
6. Backend stores DAG metadata.
7. Frontend shows validation result.

## 4. DAG Deployment Flow

1. User clicks Deploy DAG.
2. Frontend calls `POST /api/v1/dags/{dag_id}/deploy`.
3. Backend checks target environment health.
4. Backend copies DAG to environment storage or calls an Airflow/Kubernetes adapter.
5. Backend records deployment history.
6. Backend returns deployment status.

## 5. Trigger DAG Run Flow

1. User clicks Trigger Run.
2. Frontend calls `POST /api/v1/dags/{dag_id}/runs`.
3. Backend calls Airflow API adapter.
4. Backend stores DAG run record.
5. Frontend redirects to Runs page.

## 6. Logs Flow

1. User opens Logs page.
2. User filters by environment and source.
3. Frontend calls `GET /api/v1/logs`.
4. Backend fetches logs from:
   - Stored log excerpts
   - Airflow adapter
   - Kubernetes pod event adapter
5. Frontend displays log stream/table.

## 7. MCP Flow

1. User asks Claude Code: `Show me failed DAG runs in dev-airflow`.
2. Claude Code calls AirflowOps MCP tool `list_failed_dag_runs`.
3. MCP server calls backend API or service layer.
4. Backend returns failed runs.
5. MCP server formats result for Claude Code.
6. Claude Code explains the issue to the user.
