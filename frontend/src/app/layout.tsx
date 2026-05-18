import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "AirflowOps",
  description: "A management platform for Apache Airflow on Kubernetes",
};

const navItems = [
  { href: "/dashboard", label: "Dashboard" },
  { href: "/environments", label: "Environments" },
  { href: "/dags", label: "DAGs" },
  { href: "/runs", label: "Runs" },
  { href: "/logs", label: "Logs" },
  { href: "/settings", label: "Settings" },
];

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <div className="min-h-screen flex">
          <aside className="w-64 bg-slate-900 text-slate-100 p-6 space-y-2">
            <div className="text-xl font-semibold mb-6">AirflowOps</div>
            <nav className="space-y-1">
              {navItems.map((it) => (
                <Link
                  key={it.href}
                  href={it.href}
                  className="block px-3 py-2 rounded hover:bg-slate-800"
                >
                  {it.label}
                </Link>
              ))}
            </nav>
          </aside>
          <main className="flex-1 p-8">{children}</main>
        </div>
      </body>
    </html>
  );
}
