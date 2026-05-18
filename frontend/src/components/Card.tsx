import { ReactNode } from "react";

export function Card({ title, value, hint }: { title: string; value: ReactNode; hint?: string }) {
  return (
    <div className="bg-white rounded-lg shadow-sm border border-slate-200 p-5">
      <div className="text-sm text-slate-500">{title}</div>
      <div className="text-3xl font-semibold mt-2">{value}</div>
      {hint ? <div className="text-xs text-slate-400 mt-1">{hint}</div> : null}
    </div>
  );
}

export function Panel({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white rounded-lg shadow-sm border border-slate-200">
      <div className="px-5 py-3 border-b border-slate-100 font-medium">{title}</div>
      <div className="p-5">{children}</div>
    </div>
  );
}
