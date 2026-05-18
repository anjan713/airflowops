"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, DashboardSummary, Environment, DAGRun } from "@/lib/api";
import { Card, Panel } from "@/components/Card";
import { StatusBadge } from "@/components/StatusBadge";

export default function DashboardPage() {
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [envs, setEnvs] = useState<Environment[]>([]);
  const [failed, setFailed] = useState<DAGRun[]>([]);
  const [err, setErr] = useState<string>("");

  useEffect(() => {
    (async () => {
      try {
        const [s, e, r] = await Promise.all([
          api.dashboard.summary(),
          api.environments.list(),
          api.runs.list({ status: "failed" }),
        ]);
        setSummary(s);
        setEnvs(e.environments);
        setFailed(r.runs.slice(0, 5));
      } catch (ex) {
        setErr(String(ex));
      }
    })();
  }, []);

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Dashboard</h1>
      {err ? <div className="text-rose-700 bg-rose-50 p-3 rounded">{err}</div> : null}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-4">
        <Card title="Airflow Environments" value={summary?.total_environments ?? "—"} />
        <Card title="Running DAGs" value={summary?.running_dags ?? "—"} />
        <Card title="Failed DAG Runs" value={summary?.failed_dag_runs ?? "—"} />
        <Card title="Scheduler Health" value={summary?.scheduler_health ?? "—"} />
        <Card title="Worker Pods" value={`${summary?.worker_pods_running ?? "—"} Running`} />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <Panel title="Recent Environments">
          {envs.length === 0 ? (
            <div className="text-slate-500 text-sm">No environments yet.</div>
          ) : (
            <ul className="divide-y divide-slate-100">
              {envs.slice(0, 5).map((e) => (
                <li key={e.id} className="py-2 flex items-center justify-between">
                  <Link href={`/environments/${e.id}`} className="font-medium hover:underline">
                    {e.name}
                  </Link>
                  <StatusBadge value={e.status} />
                </li>
              ))}
            </ul>
          )}
        </Panel>

        <Panel title="Recent Failed Runs">
          {failed.length === 0 ? (
            <div className="text-slate-500 text-sm">No failed runs.</div>
          ) : (
            <ul className="divide-y divide-slate-100">
              {failed.map((r) => (
                <li key={r.id} className="py-2 flex items-center justify-between text-sm">
                  <span className="font-mono">{r.airflow_run_id}</span>
                  <StatusBadge value={r.status} />
                </li>
              ))}
            </ul>
          )}
        </Panel>
      </div>
    </div>
  );
}
