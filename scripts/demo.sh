#!/usr/bin/env bash
# AirflowOps end-to-end demo against a running backend (default http://localhost:8080).
# Usage:
#   ./scripts/demo.sh
#   API=http://localhost:8080 ./scripts/demo.sh
set -euo pipefail

API="${API:-http://localhost:8080}"
BASE="$API/api/v1"

say() { printf "\n\033[1;36m▶ %s\033[0m\n" "$*"; }

say "Checking health"
curl -fsS "$BASE/health" | jq

say "Dashboard summary"
curl -fsS "$BASE/dashboard/summary" | jq

say "Listing environments"
ENV_ID=$(curl -fsS "$BASE/environments" | jq -r '.environments[0].id')
echo "First env: $ENV_ID"

say "Syncing health on first environment"
curl -fsS -X POST "$BASE/environments/$ENV_ID/sync-health" | jq

say "Uploading a sample DAG"
TMP=$(mktemp -t airflowops_demo_XXXX).py
cat >"$TMP" <<'PY'
from airflow import DAG
from datetime import datetime

with DAG("demo_pipeline", start_date=datetime(2024, 1, 1)) as dag:
    pass
PY
UPLOAD=$(curl -fsS -X POST "$BASE/dags/upload" -F "environment_id=$ENV_ID" -F "file=@$TMP")
echo "$UPLOAD" | jq
DAG_ID=$(echo "$UPLOAD" | jq -r '.dag.id')
rm -f "$TMP"

say "Deploying the DAG"
curl -fsS -X POST "$BASE/dags/$DAG_ID/deploy" | jq

say "Triggering a run"
curl -fsS -X POST "$BASE/dags/$DAG_ID/runs" -H 'Content-Type: application/json' -d '{"conf":{}}' | jq

say "Listing recent runs"
curl -fsS "$BASE/runs?environment_id=$ENV_ID" | jq '.runs | .[0:3]'

say "Done."
