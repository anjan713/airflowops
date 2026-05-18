"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { api, Environment, DAG, DAGRun, LogEntry } from "@/lib/api";
import { Panel } from "@/components/Card";
import { StatusBadge } from "@/components/StatusBadge";

export default function EnvironmentDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params.id;
  const [env, setEnv] = useState<Environment | null>(null);
  const [dags, setDags] = useState<DAG[]>([]);
  const [runs, setRuns] = useState<DAGRun[]>([]);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [err, setErr] = useState("");

  async function load() {
    try {
      const [e, d, r, l] = await Promise.all([
        api.environments.get(id),
        api.dags.list({ environment_id: id }),
        api.runs.list({ environment_id: id }),
        api.logs.list({ environment_id: id, limit: 20 }),
      ]);
      setEnv(e);
      setDags(d.dags);
      setRuns(r.runs);
      setLogs(l.logs);
    } catch (ex) {
      setErr(String(ex));
    }
  }

  useEffect(() => {
    if (id) load();
  }, [id]);

  if (!env) {
    return <div>{err ? <div className="text-rose-700">{err}</div> : "Loading..."}</div>;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">{env.name}</h1>
        <button
          className="px-3 py-2 bg-brand-600 text-white text-sm rounded hover:bg-brand-700"
          onClick={() => api.environments.syncHealth(id).then(load)}
        >
          Sync Health
        </button>
      </div>

      <Panel title="Metadata">
        <dl className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
          <Info label="Status" value={<StatusBadge value={env.status} />} />
          <Info label="Namespace" value={<span className="font-mono">{env.namespace}</span>} />
          <Info label="Airflow Version" value={env.airflow_version} />
          <Info label="Release" value={<span className="font-mono">{env.helm_release_name}</span>} />
          <Info label="Scheduler" value={<StatusBadge value={env.scheduler_status} />} />
          <Info label="Worker" value={<StatusBadge value={env.worker_status} />} />
          <Info label="Webserver" value={<StatusBadge value={env.webserver_status} />} />
          <Info label="Worker Pods" value={env.worker_pods_running} />
        </dl>
      </Panel>

      <Panel title="DAGs">
        {dags.length === 0 ? (
          <div className="text-slate-500 text-sm">No DAGs uploaded.</div>
        ) : (
          <ul className="divide-y divide-slate-100 text-sm">
            {dags.map((d) => (
              <li key={d.id} className="py-2 flex items-center justify-between">
                <span className="font-mono">{d.dag_id}</span>
                <span className="flex items-center gap-2">
                  <StatusBadge value={d.validation_status} />
                  <StatusBadge value={d.deployed_status} />
                </span>
              </li>
            ))}
          </ul>
        )}
      </Panel>

      <Panel title="Recent Runs">
        {runs.length === 0 ? (
          <div className="text-slate-500 text-sm">No runs.</div>
        ) : (
          <ul className="divide-y divide-slate-100 text-sm">
            {runs.slice(0, 10).map((r) => (
              <li key={r.id} className="py-2 flex items-center justify-between">
                <span className="font-mono">{r.airflow_run_id}</span>
                <StatusBadge value={r.status} />
              </li>
            ))}
          </ul>
        )}
      </Panel>

      <Panel title="Recent Logs">
        {logs.length === 0 ? (
          <div className="text-slate-500 text-sm">No logs.</div>
        ) : (
          <ul className="divide-y divide-slate-100 text-sm">
            {logs.map((l) => (
              <li key={l.id} className="py-2">
                <span className="text-xs text-slate-400">{new Date(l.created_at).toLocaleString()}</span>{" "}
                <StatusBadge value={l.level} />{" "}
                <span className="font-mono text-xs">{l.source}</span>
                <div className="text-slate-700 mt-1">{l.message}</div>
              </li>
            ))}
          </ul>
        )}
      </Panel>
    </div>
  );
}

function Info({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div>
      <dt className="text-xs text-slate-500">{label}</dt>
      <dd className="mt-1">{value}</dd>
    </div>
  );
}
