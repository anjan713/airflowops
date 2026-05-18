# AirflowOps: Managed Apache Airflow Deployment Platform

AirflowOps is a Go-based management platform around Apache Airflow. It lets users create isolated Airflow environments, upload and validate DAGs, deploy DAGs to Kubernetes-backed Airflow instances, monitor DAG runs, and inspect scheduler, worker, webserver, task, and Kubernetes pod logs.

The project is intentionally simple but production-like. It focuses on platform engineering, Kubernetes operations, Airflow workflow management, REST APIs, PostgreSQL persistence, Helm-based deployment automation, and AI-assisted developer operations through an MCP server.

## Tech Stack

- Backend: Go
- Frontend: Next.js + Tailwind CSS
- Database: PostgreSQL
- Infrastructure: Kubernetes, Helm, Docker
- Workflow Engine: Apache Airflow
- AI/Developer Integration: MCP server for Claude Code, Codex, and other LLM developer tools

## Core Features

- Create and manage Airflow environments
- Deploy Airflow environments to Kubernetes using Helm
- Track scheduler, worker, and webserver health
- Upload Python DAG files
- Validate DAG syntax and metadata before deployment
- Deploy DAGs to selected Airflow environments
- Trigger DAG runs
- Track DAG run status and task failures
- View scheduler, worker, webserver, task, and Kubernetes pod logs
- Expose MCP tools for AI-assisted debugging and platform operations

## Main Pages

- Dashboard
- Environments
- DAGs
- Runs
- Logs
- Settings

## High-Level Architecture

```text
Next.js Frontend
      ↓
Go REST API
      ↓
PostgreSQL
      ↓
Kubernetes API + Helm SDK
      ↓
Apache Airflow running on Kubernetes
```

MCP integration:

```text
Claude Code / Codex / LLM Developer Tool
      ↓
AirflowOps MCP Server
      ↓
Go Backend API / PostgreSQL / Kubernetes
```

## Suggested Resume Bullets

```text
AirflowOps                                                Go, Apache Airflow, Kubernetes, Helm, PostgreSQL, Next.js, Docker
Built a Go-based management platform around Apache Airflow to create isolated Airflow environments, deploy DAG workloads to Kubernetes, and monitor scheduler, worker, and webserver health.
Implemented REST APIs, Helm-based deployment automation, DAG validation, log collection, smoke tests, and an MCP server for AI-assisted workflow debugging and platform operations.
```

## Quickstart

The easiest way to run everything (backend + Postgres + frontend) is Docker Compose:

```bash
docker compose up --build
```

Then visit:

- Frontend dashboard → http://localhost:3000
- Backend health    → http://localhost:8080/health

Run a full end-to-end demo against the API:

```bash
./scripts/demo.sh
```

### Local backend (without Docker)

```bash
# Start Postgres
docker compose up -d postgres

# Backend
cd backend
go test ./...
go run ./cmd/api
```

### Local frontend (without Docker)

```bash
cd frontend
npm install
npm run dev
# open http://localhost:3000
```

### MCP server for Claude Code

```bash
cd backend
go build -o ./bin/airflowops-mcp ./cmd/mcp
```

Wire it into your local Claude Code config — see [`docs/MCP_CONFIG_EXAMPLE.md`](docs/MCP_CONFIG_EXAMPLE.md).

## Project Layout

```
backend/                 Go REST API + MCP server
  cmd/api/               API entry point
  cmd/mcp/               MCP server entry point
  internal/              Application code
  internal/db/migrations Embedded SQL migrations
frontend/                Next.js + Tailwind frontend
docs/                    Design + spec documents
scripts/                 Helper scripts (demo, etc.)
docker-compose.yml       Local dev stack
```

## Adapter Toggles

The backend defaults to in-memory fakes for Helm, Kubernetes, and Airflow so you can run it end-to-end with no real cluster. Toggle with env vars:

| Env var       | Default | Notes                                  |
| ------------- | ------- | -------------------------------------- |
| `HELM_FAKE`   | `true`  | Use in-memory Helm release store       |
| `KUBE_FAKE`   | `true`  | Deterministic component health values  |
| `AIRFLOW_FAKE`| `true`  | In-memory deploy + run tracker         |

## Documentation Included

- `docs/01_PRD.md` — Product requirements
- `docs/02_TRD.md` — Technical requirements
- `docs/03_APP_FLOW.md` — Application flow
- `docs/04_BACKEND_SCHEMA.md` — PostgreSQL backend schema
- `docs/05_API_SPEC.md` — REST API design
- `docs/06_IMPLEMENTATION_PLAN.md` — Step-by-step build plan
- `docs/07_FRONTEND_PAGES.md` — Next.js + Tailwind page requirements
- `docs/08_MCP_SERVER.md` — MCP server design
- `docs/09_TEST_PLAN.md` — Testing strategy
- `docs/10_OBSERVABILITY_AND_SUPPORT.md` — Logs, health, troubleshooting
- `docs/MCP_CONFIG_EXAMPLE.md` — Local Claude Code MCP config
- `CLAUDE.md` — Engineering rules and commit granularity rules (local-only, do not push)

## Important Note

`CLAUDE.md` is for local AI-assisted development guidance only. Do not push `CLAUDE.md` to GitHub.
