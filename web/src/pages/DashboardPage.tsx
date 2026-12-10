import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Cpu, HardDrive, MemoryStick, Plus, Server as ServerIcon } from "lucide-react";
import { apiGet } from "../lib/api";
import type { HostMetrics, Server } from "../lib/types";
import { formatBytes } from "../lib/format";
import { ServerCard } from "../components/ServerCard";
import { EmptyState } from "../components/EmptyState";

export function DashboardPage() {
  const [servers, setServers] = useState<Server[]>([]);
  const [metrics, setMetrics] = useState<HostMetrics | null>(null);
  const [loaded, setLoaded] = useState(false);

  async function load() {
    const [serverData, metricData] = await Promise.all([
      apiGet<Server[]>("/api/servers"),
      apiGet<HostMetrics>("/api/metrics"),
    ]);
    setServers(serverData);
    setMetrics(metricData);
    setLoaded(true);
  }

  useEffect(() => {
    load().catch(() => setLoaded(true));
    const timer = window.setInterval(() => {
      apiGet<HostMetrics>("/api/metrics").then(setMetrics).catch(() => {});
      apiGet<Server[]>("/api/servers").then(setServers).catch(() => {});
    }, 5000);
    return () => window.clearInterval(timer);
  }, []);

  const running = servers.filter((s) => s.status === "running").length;

  return (
    <div className="dashboard">
      <section className="stat-grid">
        <StatCard
          icon={Cpu}
          label="cpu"
          value={`${(metrics?.cpu ?? 0).toFixed(0)}%`}
          detail={`${Math.max(0, 100 - (metrics?.cpu ?? 0)).toFixed(0)}% free`}
          percent={metrics?.cpu ?? 0}
        />
        <StatCard
          icon={MemoryStick}
          label="memory"
          value={formatBytes(metrics?.mem_used ?? 0)}
          detail={`${formatBytes(metrics?.mem_total ?? 0)} total`}
          percent={metrics?.mem_pct ?? 0}
        />
        <StatCard
          icon={HardDrive}
          label="disk"
          value={formatBytes(metrics?.disk_used ?? 0)}
          detail={`${formatBytes(metrics?.disk_total ?? 0)} total`}
          percent={metrics?.disk_pct ?? 0}
        />
        <div className="stat-card">
          <span className="stat-icon">
            <ServerIcon size={17} />
          </span>
          <div className="stat-main">
            <span className="stat-label">servers</span>
            <strong>{running}</strong>
            <span className="stat-detail">{servers.length} total</span>
          </div>
        </div>
      </section>

      <section className="panel servers-panel">
        <header className="panel-head">
          <h2>servers</h2>
        </header>
        {loaded && servers.length === 0 ? (
          <EmptyState
            icon={ServerIcon}
            title="no servers"
            body="create one to get started."
            action={
              <Link className="btn btn-primary btn-sm" to="/servers/new">
                <Plus size={14} /> new server
              </Link>
            }
          />
        ) : (
          <div className="server-grid">
            {servers.map((server) => (
              <ServerCard key={server.id} server={server} onChanged={load} />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}

function StatCard({
  icon: Icon,
  label,
  value,
  detail,
  percent,
}: {
  icon: typeof Cpu;
  label: string;
  value: string;
  detail: string;
  percent: number;
}) {
  const safe = Math.max(0, Math.min(100, percent));
  return (
    <div className="stat-card">
      <span className="stat-icon">
        <Icon size={17} />
      </span>
      <div className="stat-main">
        <span className="stat-label">{label}</span>
        <strong>{value}</strong>
        <span className="stat-detail">{detail}</span>
        <span className="stat-bar">
          <span style={{ width: `${safe}%` }} />
        </span>
      </div>
    </div>
  );
}
