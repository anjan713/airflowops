# Frontend Pages: Next.js + Tailwind

## Design Direction

Keep the UI simple, clean, and dashboard-focused.

Use:

- Next.js App Router
- Tailwind CSS
- Simple cards, tables, forms, and status badges
- No complex design system required

## Navigation

Main navigation:

- Dashboard
- Environments
- DAGs
- Runs
- Logs
- Settings

## Dashboard Page

Route:

```text
/dashboard
```

Show cards:

- Total Airflow Environments: 4
- Running DAGs: 12
- Failed DAG Runs: 2
- Scheduler Health: Healthy
- Worker Pods: 6 Running

Also show:

- Recent failed DAG runs
- Recently created environments
- Worker pod summary

## Environments Page

Route:

```text
/environments
```

Show environments:

- dev-airflow
- prod-airflow
- ml-pipeline-airflow
- analytics-airflow

Each row shows:

- Name
- Status: Running / Failed / Deploying
- Namespace
- Airflow version
- Created date
- Scheduler status
- Worker status
- Webserver status

Actions:

- View details
- Sync health
- Delete environment

## Environment Detail Page

Route:

```text
/environments/[id]
```

Show:

- Environment metadata
- Scheduler health
- Worker health
- Webserver health
- DAGs in this environment
- Recent runs
- Recent logs

## DAGs Page

Route:

```text
/dags
```

Allow users to:

- Select environment
- Upload Python DAG
- Validate DAG
- Deploy DAG
- View DAG status
- Trigger DAG run

Show DAG table:

- DAG ID
- Environment
- Validation status
- Deployment status
- Created date
- Last updated

## Runs Page

Route:

```text
/runs
```

Show DAG runs with filters:

- Environment
- DAG
- Status

Columns:

- DAG ID
- Environment
- Airflow run ID
- Status
- Started at
- Completed at

## Logs Page

Route:

```text
/logs
```

Show logs from:

- Airflow scheduler
- Airflow worker
- Airflow webserver
- Failed DAG task
- Kubernetes pod events

Filters:

- Environment
- DAG
- Run
- Source
- Level

## Settings Page

Route:

```text
/settings
```

Fields:

- Default namespace prefix
- Default Airflow version
- Helm chart version
- Log retention days
- MCP enabled
