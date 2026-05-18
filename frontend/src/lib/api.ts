const BASE = "/api/v1";

async function http<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...(init?.headers || {}) },
    cache: "no-store",
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(`API ${res.status}: ${text || res.statusText}`);
  }
  if (res.status === 204) return undefined as unknown as T;
  return res.json() as Promise<T>;
}

export interface Environment {
  id: string;
  name: string;
  namespace: string;
  airflow_version: string;
  helm_release_name: string;
  status: string;
  scheduler_status: string;
  worker_status: string;
  webserver_status: string;
  worker_pods_running: number;
  created_at: string;
  updated_at: string;
}

export interface DAG {
  id: string;
  environment_id: string;
  dag_id: string;
  file_name: string;
  validation_status: string;
  validation_message?: string;
  deployed_status: string;
  created_at: string;
  updated_at: string;
}

export interface DAGRun {
  id: string;
  dag_id: string;
  environment_id: string;
  airflow_run_id: string;
  status: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
}

export interface LogEntry {
  id: string;
  environment_id?: string;
  dag_id?: string;
  dag_run_id?: string;
  source: string;
  level: string;
  message: string;
  metadata?: Record<string, unknown>;
  created_at: string;
}

export interface DashboardSummary {
  total_environments: number;
  running_dags: number;
  failed_dag_runs: number;
  scheduler_health: string;
  worker_pods_running: number;
}

export const api = {
  dashboard: {
    summary: () => http<DashboardSummary>("/dashboard/summary"),
  },
  environments: {
    list: () => http<{ environments: Environment[] }>("/environments"),
    get: (id: string) => http<Environment>(`/environments/${id}`),
    create: (body: { name: string; namespace: string; airflow_version: string; worker_replicas?: number }) =>
      http<Environment>("/environments", { method: "POST", body: JSON.stringify(body) }),
    syncHealth: (id: string) =>
      http<Environment>(`/environments/${id}/sync-health`, { method: "POST" }),
    delete: (id: string) =>
      http<{ status: string }>(`/environments/${id}`, { method: "DELETE" }),
  },
  dags: {
    list: (params: { environment_id?: string; status?: string } = {}) => {
      const qs = new URLSearchParams();
      if (params.environment_id) qs.set("environment_id", params.environment_id);
      if (params.status) qs.set("status", params.status);
      const suffix = qs.toString() ? `?${qs.toString()}` : "";
      return http<{ dags: DAG[] }>(`/dags${suffix}`);
    },
    get: (id: string) => http<DAG>(`/dags/${id}`),
    upload: async (environmentId: string, file: File) => {
      const form = new FormData();
      form.append("environment_id", environmentId);
      form.append("file", file);
      const res = await fetch(`${BASE}/dags/upload`, { method: "POST", body: form });
      if (!res.ok) throw new Error(`Upload failed: ${res.status} ${await res.text()}`);
      return res.json() as Promise<{ dag_id: string; validation_status: string; validation_message: string; dag: DAG }>;
    },
    validate: (id: string) => http<DAG>(`/dags/${id}/validate`, { method: "POST" }),
    deploy: (id: string) => http<DAG>(`/dags/${id}/deploy`, { method: "POST" }),
    trigger: (id: string, conf: Record<string, unknown> = {}) =>
      http<DAGRun>(`/dags/${id}/runs`, { method: "POST", body: JSON.stringify({ conf }) }),
  },
  runs: {
    list: (params: { environment_id?: string; dag_id?: string; status?: string } = {}) => {
      const qs = new URLSearchParams();
      Object.entries(params).forEach(([k, v]) => v && qs.set(k, v));
      const suffix = qs.toString() ? `?${qs.toString()}` : "";
      return http<{ runs: DAGRun[] }>(`/runs${suffix}`);
    },
    get: (id: string) => http<DAGRun>(`/runs/${id}`),
  },
  logs: {
    list: (params: { environment_id?: string; dag_id?: string; dag_run_id?: string; source?: string; level?: string; limit?: number } = {}) => {
      const qs = new URLSearchParams();
      Object.entries(params).forEach(([k, v]) => {
        if (v !== undefined && v !== "") qs.set(k, String(v));
      });
      const suffix = qs.toString() ? `?${qs.toString()}` : "";
      return http<{ logs: LogEntry[] }>(`/logs${suffix}`);
    },
  },
  settings: {
    get: () => http<Record<string, string>>("/settings"),
    update: (body: Record<string, string>) =>
      http<{ status: string }>("/settings", { method: "PUT", body: JSON.stringify(body) }),
  },
};
