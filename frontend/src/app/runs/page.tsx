"use client";

import { useEffect, useState } from "react";
import { api, DAG, DAGRun, Environment } from "@/lib/api";
import { StatusBadge } from "@/components/StatusBadge";

export default function RunsPage() {
  const [envs, setEnvs] = useState<Environment[]>([]);
  const [dags, setDags] = useState<DAG[]>([]);
  const [runs, setRuns] = useState<DAGRun[]>([]);
  const [envID, setEnvID] = useState("");
  const [dagID, setDagID] = useState("");
  const [status, setStatus] = useState("");
  const [err, setErr] = useState("");

  async function load() {
    try {
      const [e, d, r] = await Promise.all([
        api.environments.list(),
        api.dags.list(envID ? { environment_id: envID } : {}),
        api.runs.list({
          environment_id: envID || undefined,
          dag_id: dagID || undefined,
          status: status || undefined,
        }),
      ]);
      setEnvs(e.environments);
      setDags(d.dags);
      setRuns(r.runs);
    } catch (ex) {
      setErr(String(ex));
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [envID, dagID, status]);

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Runs</h1>
      {err ? <div className="text-rose-700 bg-rose-50 p-3 rounded">{err}</div> : null}

      <div className="grid grid-cols-1 md:grid-cols-3 gap-3 bg-white border border-slate-200 rounded-lg p-4">
        <Select label="Environment" value={envID} onChange={setEnvID} options={envs.map((e) => ({ value: e.id, label: e.name }))} />
        <Select label="DAG" value={dagID} onChange={setDagID} options={dags.map((d) => ({ value: d.id, label: d.dag_id }))} />
        <Select
          label="Status"
          value={status}
          onChange={setStatus}
          options={[
            { value: "queued", label: "queued" },
            { value: "running", label: "running" },
            { value: "success", label: "success" },
            { value: "failed", label: "failed" },
            { value: "skipped", label: "skipped" },
          ]}
        />
      </div>

      <div className="bg-white border border-slate-200 rounded-lg overflow-x-auto">
        <table className="w-full text-sm">
          <thead className="bg-slate-50 text-slate-600">
            <tr>
              <Th>Airflow Run ID</Th>
              <Th>Status</Th>
              <Th>DAG</Th>
              <Th>Started</Th>
              <Th>Completed</Th>
            </tr>
          </thead>
          <tbody>
            {runs.length === 0 ? (
              <tr>
                <td colSpan={5} className="p-4 text-center text-slate-500">
                  No runs.
                </td>
              </tr>
            ) : (
              runs.map((r) => (
                <tr key={r.id} className="border-t border-slate-100">
                  <Td className="font-mono">{r.airflow_run_id}</Td>
                  <Td>
                    <StatusBadge value={r.status} />
                  </Td>
                  <Td className="font-mono text-xs">{r.dag_id.slice(0, 8)}</Td>
                  <Td>{r.started_at ? new Date(r.started_at).toLocaleString() : "—"}</Td>
                  <Td>{r.completed_at ? new Date(r.completed_at).toLocaleString() : "—"}</Td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function Select({
  label,
  value,
  onChange,
  options,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
}) {
  return (
    <label className="block">
      <span className="block text-xs text-slate-600 mb-1">{label}</span>
      <select
        className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      >
        <option value="">— Any —</option>
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </label>
  );
}
function Th({ children }: { children: React.ReactNode }) {
  return <th className="text-left px-3 py-2 font-medium">{children}</th>;
}
function Td({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  return <td className={`px-3 py-2 ${className}`}>{children}</td>;
}
