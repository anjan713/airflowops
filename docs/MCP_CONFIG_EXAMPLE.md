# Claude Code MCP Config Example

Build the MCP binary first:

```bash
cd backend
go build -o ./bin/airflowops-mcp ./cmd/mcp
```

Then add to your local Claude Code config (do not commit your personal config):

```json
{
  "mcpServers": {
    "airflowops": {
      "command": "/absolute/path/to/airflowops/backend/bin/airflowops-mcp",
      "env": {
        "DATABASE_URL": "postgres://airflowops:airflowops@localhost:5432/airflowops?sslmode=disable",
        "UPLOAD_DIR": "/absolute/path/to/airflowops/backend/uploads",
        "HELM_FAKE": "true",
        "KUBE_FAKE": "true",
        "AIRFLOW_FAKE": "true",
        "LOG_LEVEL": "warn"
      }
    }
  }
}
```

The MCP server speaks JSON-RPC 2.0 over stdio and exposes:

- `list_airflow_environments`
- `get_environment_health`
- `list_failed_dag_runs`
- `fetch_airflow_logs`
- `validate_dag`
- `trigger_dag_run`
- `explain_latest_failure`

Every tool call is recorded in the `mcp_audit_events` table.
