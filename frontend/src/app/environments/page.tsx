"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, Environment } from "@/lib/api";
import { StatusBadge } from "@/components/StatusBadge";

export default function EnvironmentsPage() {
  const [envs, setEnvs] = useState<Environment[]>([]);
  const [err, setErr] = useState("");
  const [name, setName] = useState("");
  const [ns, setNs] = useState("");
  const [version, setVersion] = useState("2.9.3");
  const [workers, setWorkers] = useState(1);

  async function load() {
    try {
      const r = await api.environments.list();
      setEnvs(r.environments);
    } catch (ex) {
      setErr(String(ex));
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setErr("");
    try {
      await api.environments.create({
        name,
        namespace: ns,
        airflow_version: version,
        worker_replicas: workers,
      });
      setName("");
      setNs("");
      await load();
    } catch (ex) {
      setErr(String(ex));
    }
  }

  async function syncHealth(id: string) {
    try {
      await api.environments.syncHealth(id);
      await load();
    } catch (ex) {
      setErr(String(ex));
    }
  }

  async function remove(id: string) {
    if (!confirm("Delete this environment?")) return;
    try {
      await api.environments.delete(id);
      await load();
    } catch (ex) {
      setErr(String(ex));
    }
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Environments</h1>
      {err ? <div className="text-rose-700 bg-rose-50 p-3 rounded">{err}</div> : null}

      <form
        onSubmit={create}
        className="bg-white border border-slate-200 rounded-lg p-4 grid grid-cols-1 md:grid-cols-5 gap-3 items-end"
      >
        <Field label="Name">
          <input
            className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="dev-airflow"
            required
          />
        </Field>
        <Field label="Namespace">
          <input
            className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
            value={ns}
            onChange={(e) => setNs(e.target.value)}
            placeholder="airflow-dev"
            required
          />
        </Field>
        <Field label="Airflow Version">
          <input
            className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
            value={version}
            onChange={(e) => setVersion(e.target.value)}
            required
          />
        </Field>
        <Field label="Worker Replicas">
          <input
            type="number"
            className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
            min={1}
            value={workers}
            onChange={(e) => setWorkers(parseInt(e.target.value || "1", 10))}
          />
        </Field>
        <button
          type="submit"
          className="px-4 py-2 bg-brand-600 text-white rounded hover:bg-brand-700"
        >
          Create
        </button>
      </form>

      <div className="bg-white border border-slate-200 rounded-lg overflow-x-auto">
        <table className="w-full text-sm">
          <thead className="bg-slate-50 text-slate-600">
            <tr>
              <Th>Name</Th>
              <Th>Status</Th>
              <Th>Namespace</Th>
              <Th>Version</Th>
              <Th>Scheduler</Th>
              <Th>Worker</Th>
              <Th>Webserver</Th>
              <Th>Created</Th>
              <Th>Actions</Th>
            </tr>
          </thead>
          <tbody>
            {envs.length === 0 ? (
              <tr>
                <td colSpan={9} className="p-4 text-center text-slate-500">
                  No environments yet.
                </td>
              </tr>
            ) : (
              envs.map((e) => (
                <tr key={e.id} className="border-t border-slate-100">
                  <Td>
                    <Link href={`/environments/${e.id}`} className="hover:underline">
                      {e.name}
                    </Link>
                  </Td>
                  <Td>
                    <StatusBadge value={e.status} />
                  </Td>
                  <Td className="font-mono">{e.namespace}</Td>
                  <Td>{e.airflow_version}</Td>
                  <Td>
                    <StatusBadge value={e.scheduler_status} />
                  </Td>
                  <Td>
                    <StatusBadge value={e.worker_status} />
                  </Td>
                  <Td>
                    <StatusBadge value={e.webserver_status} />
                  </Td>
                  <Td className="whitespace-nowrap">{new Date(e.created_at).toLocaleString()}</Td>
                  <Td>
                    <div className="flex gap-2">
                      <button className="text-brand-700 hover:underline text-sm" onClick={() => syncHealth(e.id)}>
                        Sync
                      </button>
                      <button className="text-rose-600 hover:underline text-sm" onClick={() => remove(e.id)}>
                        Delete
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
function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="block">
      <span className="block text-xs text-slate-600 mb-1">{label}</span>
      {children}
    </label>
  );
}
