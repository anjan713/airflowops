# MCP Server Design: AirflowOps

## Purpose

The AirflowOps MCP server lets Claude Code, Codex, and other LLM developer tools interact with the AirflowOps platform directly.

Instead of manually checking the dashboard, a developer can ask the AI assistant questions such as:

- Show me all failed DAG runs in the dev Airflow environment.
- Fetch scheduler logs for ml-pipeline-airflow.
- Create a new Airflow environment named analytics-dev.
- Validate this DAG before deployment.
- Explain why the latest DAG deployment failed.
- Trigger the daily_sales_report DAG.

## Architecture

```text
Claude Code / Codex
      ↓
AirflowOps MCP Server
      ↓
Go Backend API / PostgreSQL / Kubernetes
```

## MCP Tools

### list_airflow_environments

Returns all Airflow environments.

Input:

```json
{}
```

Output:

```json
{
  "environments": []
}
```

### get_environment_health

Returns scheduler, worker, and webserver health for an environment.

Input:

```json
{
  "environment_name": "dev-airflow"
}
```

### list_failed_dag_runs

Returns failed DAG runs for an environment.

Input:

```json
{
  "environment_name": "dev-airflow",
  "limit": 10
}
```

### fetch_airflow_logs

Fetches logs from scheduler, worker, webserver, task, or Kubernetes events.

Input:

```json
{
  "environment_name": "ml-pipeline-airflow",
  "source": "scheduler",
  "limit": 100
}
```

### validate_dag

Validates a DAG file or DAG content.

Input:

```json
{
  "file_path": "./dags/daily_sales_report.py"
}
```

### trigger_dag_run

Triggers a DAG run.

Input:

```json
{
  "environment_name": "prod-airflow",
  "dag_id": "daily_sales_report",
  "conf": {}
}
```

### explain_latest_failure

Returns the latest failed DAG run with logs and a short explanation.

Input:

```json
{
  "environment_name": "dev-airflow",
  "dag_id": "daily_sales_report"
}
```

## MCP Audit Events

Every MCP tool call should be recorded in `mcp_audit_events`.

Store:

- Tool name
- Input summary
- Output summary
- Status
- Timestamp

## Local Claude Code Config Example

Do not commit personal local config files. This example is for documentation only.

```json
{
  "mcpServers": {
    "airflowops": {
      "command": "./bin/airflowops-mcp",
      "args": ["--api-base-url", "http://localhost:8080/api/v1"]
    }
  }
}
```
