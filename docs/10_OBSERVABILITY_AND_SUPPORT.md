# Observability and Support Plan: AirflowOps

## Observability Goals

AirflowOps should make failures easy to understand. The platform should show what failed, where it failed, and what a developer can check next.

## Logs

Use structured logs in the Go backend.

Recommended fields:

- timestamp
- level
- request_id
- route
- method
- environment_id
- dag_id
- dag_run_id
- component
- event_type
- message
- error

## Log Sources

The Logs page should show logs from:

- Airflow scheduler
- Airflow worker
- Airflow webserver
- Failed DAG task
- Kubernetes pod events
- Helm install/upgrade actions
- Backend API
- MCP server

## Health Signals

Track:

- Scheduler status
- Worker status
- Webserver status
- Worker pods running
- Failed DAG runs
- Recent DAG deployment failures
- Kubernetes pod restarts

## Support Workflows

### Failed DAG Deployment

1. Open DAGs page.
2. Check validation status.
3. Open deployment history.
4. Open Logs page with source `backend`, `airflow`, or `kubernetes`.
5. Check pod events.
6. Revalidate DAG.
7. Redeploy DAG.

### Failed DAG Run

1. Open Runs page.
2. Filter status = failed.
3. Open run details.
4. Check failed task logs.
5. Check scheduler and worker logs.
6. Trigger rerun if safe.

### Environment Failed

1. Open Environments page.
2. Check scheduler, worker, and webserver statuses.
3. Sync health.
4. Check Kubernetes pod events.
5. Check Helm release status.
6. Recreate environment if needed.

## Secret Redaction

Never log:

- Database passwords
- Cloud credentials
- Kubeconfig content
- Airflow admin password
- API tokens
- Authorization headers
- Cookies

## MCP Support Use Cases

Example prompts:

```text
Show me all failed DAG runs in dev-airflow.
Fetch scheduler logs for ml-pipeline-airflow.
Explain why the latest DAG deployment failed.
Trigger the daily_sales_report DAG.
Validate this DAG before deployment.
```
