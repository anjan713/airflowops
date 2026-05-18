"use client";

import { useEffect, useState } from "react";
import { api, DAG, Environment, LogEntry } from "@/lib/api";
import { StatusBadge } from "@/components/StatusBadge";

const SOURCES = ["scheduler", "worker", "webserver", "task", "kubernetes", "helm", "backend", "mcp"];
const LEVELS = ["debug", "info", "warn", "error"];

export default function LogsPage() {
  const [envs, setEnvs] = useState<Environment[]>([]);
  const [dags, setDags] = useState<DAG[]>([]);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [envID, setEnvID] = useState("");
  const [dagID, setDagID] = useState("");
  const [source, setSource] = useState("");
  const [level, setLevel] = useState("");
  const [err, setErr] = useState("");

  async function load() {
    try {
      const [e, d, l] = await Promise.all([
        api.environments.list(),
        api.dags.list(envID ? { environment_id: envID } : {}),
        api.logs.list({
          environment_id: envID || undefined,
          dag_id: dagID || undefined,
          source: source || undefined,
          level: level || undefined,
          limit: 200,
        }),
      ]);
      setEnvs(e.environments);
      setDags(d.dags);
      setLogs(l.logs);
    } catch (ex) {
      setErr(String(ex));
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [envID, dagID, source, level]);

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Logs</h1>
      {err ? <div className="text-rose-700 bg-rose-50 p-3 rounded">{err}</div> : null}

      <div className="grid grid-cols-1 md:grid-cols-4 gap-3 bg-white border border-slate-200 rounded-lg p-4">
        <Select label="Environment" value={envID} onChange={setEnvID} options={envs.map((e) => ({ value: e.id, label: e.name }))} />
        <Select label="DAG" value={dagID} onChange={setDagID} options={dags.map((d) => ({ value: d.id, label: d.dag_id }))} />
        <Select label="Source" value={source} onChange={setSource} options={SOURCES.map((s) => ({ value: s, label: s }))} />
        <Select label="Level" value={level} onChange={setLevel} options={LEVELS.map((l) => ({ value: l, label: l }))} />
      </div>

      <div className="bg-white border border-slate-200 rounded-lg divide-y divide-slate-100">
        {logs.length === 0 ? (
          <div className="p-4 text-center text-slate-500">No logs.</div>
        ) : (
          logs.map((l) => (
            <div key={l.id} className="p-3 text-sm">
              <div className="flex items-center gap-2">
                <span className="text-xs text-slate-400">{new Date(l.created_at).toLocaleString()}</span>
                <StatusBadge value={l.level} />
                <span className="font-mono text-xs">{l.source}</span>
              </div>
              <div className="text-slate-700 mt-1 whitespace-pre-wrap">{l.message}</div>
            </div>
          ))
        )}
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
