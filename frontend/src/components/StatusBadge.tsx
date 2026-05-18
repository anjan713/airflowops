type Tone = "green" | "yellow" | "red" | "blue" | "gray";

const palette: Record<Tone, string> = {
  green: "bg-emerald-100 text-emerald-800",
  yellow: "bg-amber-100 text-amber-800",
  red: "bg-rose-100 text-rose-800",
  blue: "bg-sky-100 text-sky-800",
  gray: "bg-slate-200 text-slate-800",
};

function toneFor(value: string): Tone {
  const v = value.toLowerCase();
  if (["running", "deployed", "valid", "success", "healthy"].includes(v)) return "green";
  if (["deploying", "queued", "pending"].includes(v)) return "blue";
  if (["degraded", "warn"].includes(v)) return "yellow";
  if (["failed", "invalid", "unhealthy", "deleted", "error"].includes(v)) return "red";
  return "gray";
}

export function StatusBadge({ value }: { value: string }) {
  const tone = toneFor(value);
  return (
    <span className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-medium ${palette[tone]}`}>
      {value || "unknown"}
    </span>
  );
}
