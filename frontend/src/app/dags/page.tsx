"use client";

import { useEffect, useState } from "react";
import { api, DAG, Environment } from "@/lib/api";
import { StatusBadge } from "@/components/StatusBadge";

export default function DAGsPage() {
  const [envs, setEnvs] = useState<Environment[]>([]);
  const [dags, setDags] = useState<DAG[]>([]);
  const [selectedEnv, setSelectedEnv] = useState<string>("");
  const [file, setFile] = useState<File | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      const [e, d] = await Promise.all([
        api.environments.list(),
        api.dags.list(selectedEnv ? { environment_id: selectedEnv } : {}),
      ]);
      setEnvs(e.environments);
      setDags(d.dags);
    } catch (ex) {
      setErr(String(ex));
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedEnv]);

  async function upload(e: React.FormEvent) {
    e.preventDefault();
    if (!selectedEnv || !file) {
      setErr("Select an environment and pick a .py file");
      return;
    }
    setBusy(true);
    setErr("");
    try {
      await api.dags.upload(selectedEnv, file);
      setFile(null);
      await load();
    } catch (ex) {
      setErr(String(ex));
    } finally {
      setBusy(false);
    }
  }

  async function action(fn: () => Promise<unknown>) {
    setErr("");
    try {
      await fn();
      await load();
    } catch (ex) {
      setErr(String(ex));
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">DAGs</h1>
      {err ? <div className="text-rose-700 bg-rose-50 p-3 rounded">{err}</div> : null}

      <form
        onSubmit={upload}
        className="bg-white border border-slate-200 rounded-lg p-4 grid grid-cols-1 md:grid-cols-3 gap-3 items-end"
      >
        <label className="block">
          <span className="block text-xs text-slate-600 mb-1">Environment</span>
          <select
            className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
            value={selectedEnv}
            onChange={(e) => setSelectedEnv(e.target.value)}
          >
            <option value="">— All environments —</option>
            {envs.map((e) => (
              <option key={e.id} value={e.id}>
                {e.name}
              </option>
            ))}
          </select>
        </label>
        <label className="block">
          <span className="block text-xs text-slate-600 mb-1">DAG file (.py)</span>
          <input
            type="file"
            accept=".py"
            className="w-full text-sm"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
          />
        </label>
        <button
          type="submit"
          disabled={busy}
          className="px-4 py-2 bg-brand-600 text-white rounded hover:bg-brand-700 disabled:opacity-50"
        >
          {busy ? "Uploading…" : "Upload DAG"}
        </button>
      </form>

      <div className="bg-white border border-slate-200 rounded-lg overflow-x-auto">
        <table className="w-full text-sm">
          <thead className="bg-slate-50 text-slate-600">
            <tr>
              <Th>DAG ID</Th>
              <Th>File</Th>
              <Th>Validation</Th>
              <Th>Deployment</Th>
              <Th>Created</Th>
              <Th>Actions</Th>
            </tr>
          </thead>
          <tbody>
            {dags.length === 0 ? (
              <tr>
                <td colSpan={6} className="p-4 text-center text-slate-500">
                  No DAGs.
                </td>
              </tr>
            ) : (
              dags.map((d) => (
                <tr key={d.id} className="border-t border-slate-100">
                  <Td className="font-mono">{d.dag_id}</Td>
                  <Td className="font-mono text-xs">{d.file_name}</Td>
                  <Td>
                    <div className="flex flex-col gap-1">
                      <StatusBadge value={d.validation_status} />
                      {d.validation_message ? (
                        <span className="text-xs text-slate-500">{d.validation_message}</span>
                      ) : null}
                    </div>
                  </Td>
                  <Td>
                    <StatusBadge value={d.deployed_status} />
                  </Td>
                  <Td className="whitespace-nowrap">{new Date(d.created_at).toLocaleString()}</Td>
                  <Td>
                    <div className="flex flex-wrap gap-2">
                      <button
                        className="text-brand-700 hover:underline text-sm"
                        onClick={() => action(() => api.dags.validate(d.id))}
                      >
                        Validate
                      </button>
                      <button
                        className="text-brand-700 hover:underline text-sm"
                        onClick={() => action(() => api.dags.deploy(d.id))}
                      >
                        Deploy
                      </button>
                      <button
                        className="text-brand-700 hover:underline text-sm"
                        onClick={() => action(() => api.dags.trigger(d.id))}
                      >
                        Trigger Run
                      </button>
                    </div>
                  </Td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function Th({ children }: { children: React.ReactNode }) {
  return <th className="text-left px-3 py-2 font-medium">{children}</th>;
}
function Td({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  return <td className={`px-3 py-2 ${className}`}>{children}</td>;
}
