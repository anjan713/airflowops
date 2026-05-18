# Product Requirements Document: AirflowOps

## Product Summary

AirflowOps is a simple managed Apache Airflow deployment platform. It gives developers and platform teams a web dashboard and REST API to create Airflow environments, deploy DAGs, monitor workflow health, and inspect logs from Airflow and Kubernetes.

## Target Users

- Platform engineers managing workflow infrastructure
- Data engineers deploying Airflow DAGs
- Backend engineers debugging workflow failures
- Students building a resume project around cloud platform engineering

## Goals

1. Create a realistic management platform around Apache Airflow.
2. Show backend engineering in Go.
3. Show Kubernetes and Helm deployment automation.
4. Show PostgreSQL-backed platform state management.
5. Show logs, health checks, and troubleshooting workflows.
6. Show AI/dev workflow integration through an MCP server.

## Non-Goals

- Build a replacement for Apache Airflow.
- Build a full enterprise SaaS product.
- Support every Airflow executor and provider.
- Support real multi-cloud billing or marketplace publishing.
- Build complex authentication in the first version.

## Core Features

### Dashboard

Show high-level platform health:

- Total Airflow Environments: 4
- Running DAGs: 12
- Failed DAG Runs: 2
- Scheduler Health: Healthy
- Worker Pods: 6 Running

### Environments

Users can view Airflow environments:

- dev-airflow
- prod-airflow
- ml-pipeline-airflow
- analytics-airflow

Each environment shows:

- Status: Running / Failed / Deploying
- Namespace
- Airflow version
- Created date
- Scheduler status
- Worker status
- Webserver status

### DAGs

Users can:

- Upload Python DAG
- Validate DAG
- Deploy DAG
- View DAG status
- Trigger DAG run

### Runs

Users can:

- View DAG runs
- Filter by environment, DAG, and status
- Inspect failed runs
- View task-level failure details

### Logs

Users can view logs from:

- Airflow scheduler
- Airflow worker
- Airflow webserver
- Failed DAG task
- Kubernetes pod events

### Settings

Users can configure:

- Default namespace prefix
- Default Airflow version
- Helm chart version
- Log retention days
- MCP server enable/disable flag

## Success Criteria

- A user can create an Airflow environment from the UI.
- The Go backend stores environment metadata in PostgreSQL.
- The backend can call Helm/Kubernetes services through clean interfaces.
- A user can upload, validate, and deploy a DAG.
- A user can view DAG runs and logs.
- Claude Code or another MCP client can query failed DAG runs and logs through MCP tools.
