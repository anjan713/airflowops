"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";

const KEYS = [
  { key: "default_namespace_prefix", label: "Default Namespace Prefix" },
  { key: "default_airflow_version", label: "Default Airflow Version" },
  { key: "helm_chart_version", label: "Helm Chart Version" },
  { key: "log_retention_days", label: "Log Retention (Days)" },
  { key: "mcp_enabled", label: "MCP Enabled" },
];

export default function SettingsPage() {
  const [values, setValues] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");

  useEffect(() => {
    api.settings.get().then(setValues).catch((e) => setErr(String(e)));
  }, []);

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setErr("");
    setMsg("");
    try {
      await api.settings.update(values);
      setMsg("Saved.");
    } catch (ex) {
      setErr(String(ex));
    }
  }

  return (
    <div className="space-y-6 max-w-2xl">
      <h1 className="text-2xl font-semibold">Settings</h1>
      {err ? <div className="text-rose-700 bg-rose-50 p-3 rounded">{err}</div> : null}
      {msg ? <div className="text-emerald-700 bg-emerald-50 p-3 rounded">{msg}</div> : null}

      <form onSubmit={save} className="bg-white border border-slate-200 rounded-lg p-5 space-y-4">
        {KEYS.map(({ key, label }) => (
          <label key={key} className="block">
            <span className="block text-sm text-slate-700 mb-1">{label}</span>
            <input
              className="w-full border border-slate-300 rounded px-3 py-2 text-sm"
              value={values[key] ?? ""}
              onChange={(e) => setValues({ ...values, [key]: e.target.value })}
            />
          </label>
        ))}
        <button type="submit" className="px-4 py-2 bg-brand-600 text-white rounded hover:bg-brand-700">
          Save
        </button>
      </form>
    </div>
  );
}
