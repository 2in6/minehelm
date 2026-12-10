import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import {
  Activity,
  ArrowUpRight,
  Cpu,
  HardDrive,
  MemoryStick,
  Plus,
  Server as ServerIcon,
  Sparkles,
  Terminal,
} from "lucide-react";
import { apiGet } from "../lib/api";
import type { Audit, HostMetrics, Server } from "../lib/types";
import { useApp } from "../lib/context";
import { formatBytes, timeAgo } from "../lib/format";
import { ServerCard } from "../components/ServerCard";
import { EmptyState } from "../components/EmptyState";
import { PageHeader } from "../components/PageHeader";
import { StatusPill } from "../components/StatusPill";

export function DashboardPage() {
  const { user, status } = useApp();
  const [servers, setServers] = useState<Server[]>([]);
  const [metrics, setMetrics] = useState<HostMetrics | null>(null);
  const [audit, setAudit] = useState<Audit[]>([]);
  const [loaded, setLoaded] = useState(false);

  async function load() {
    const [serverData, metricData, auditData] = await Promise.all([
      apiGet<Server[]>("/api/servers"),
      apiGet<HostMetrics>("/api/metrics"),
      apiGet<Audit[]>("/api/audit"),
    ]);
    setServers(serverData);
    setMetrics(metricData);
    setAudit(auditData);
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
  const hour = new Date().getHours();
  const greeting = hour < 5 ? "late night" : hour < 12 ? "good morning" : hour < 18 ? "good afternoon" : "good evening";

  return (
    <div className="dashboard">
      <PageHeader
        eyebrow="home"
        title={`${greeting}, ${user.display_name.split(" ")[0]}.`}
        subtitle="your little corner of the block universe."
        actions={
          <Link className="btn btn-primary" to="/servers/new">
            <Plus size={16} /> new server
          </Link>
        }
      />

      <section className="hero-strip">
        <div className="hero-copy">
          <span className="hero-badge">
            <Sparkles size={14} /> local first
          </span>
          <h2>everything stays in your house.</h2>
          <p>
            no cloud, no public panel, no surprise bills. just your servers, your files, and
            a dashboard that behaves.
          </p>
          <div className="hero-links">
            {status.urls.slice(0, 2).map((url) => (
              <span key={url}>{url}</span>
            ))}
          </div>
        </div>
        <div className="hero-art" aria-hidden="true">
          <div className="hero-orb orb-a" />
          <div className="hero-orb orb-b" />
          <div className="hero-cube cube-one" />
          <div className="hero-cube cube-two" />
          <div className="hero-cube cube-three" />
        </div>
      </section>

      <section className="stat-grid">
        <StatCard
          icon={Cpu}
          label="cpu load"
          value={`${(metrics?.cpu ?? 0).toFixed(0)}%`}
          detail={`${Math.max(0, 100 - (metrics?.cpu ?? 0)).toFixed(0)}% headroom`}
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
        <div className="stat-card stat-card-servers">
          <span className="stat-icon">
            <ServerIcon size={18} />
          </span>
          <div className="stat-main">
            <span className="stat-label">servers</span>
            <strong>{running}<small> / {servers.length} online</small></strong>
            <span className="stat-detail">
              {servers.length === 0 ? "nothing yet" : `${servers.length - running} resting`}
            </span>
          </div>
          <Link to="/servers" className="stat-link" aria-label="open servers">
            <ArrowUpRight size={16} />
          </Link>
        </div>
      </section>

      <div className="dashboard-grid">
        <section className="panel servers-panel">
          <header className="panel-head">
            <div>
              <h2>servers</h2>
              <p>start, stop, and jump into the console.</p>
            </div>
            <Link className="btn btn-ghost btn-sm" to="/servers">
              view all <ArrowUpRight size={14} />
            </Link>
          </header>
          {loaded && servers.length === 0 ? (
            <EmptyState
              icon={ServerIcon}
              title="no servers yet"
              body="make your first world. pick a jar, give it some ram, and go."
              action={
                <Link className="btn btn-primary btn-sm" to="/servers/new">
                  <Plus size={15} /> create server
                </Link>
              }
            />
          ) : (
            <div className="server-grid compact-grid">
              {servers.slice(0, 4).map((server) => (
                <ServerCard key={server.id} server={server} onChanged={load} />
              ))}
            </div>
          )}
        </section>

        <aside className="panel activity-panel">
          <header className="panel-head">
            <div>
              <h2>recent activity</h2>
              <p>what happened around here.</p>
            </div>
            <Activity size={18} className="muted-icon" />
          </header>
          <div className="activity-list">
            {audit.length === 0 && <div className="activity-empty">nothing has happened yet.</div>}
            {audit.slice(0, 8).map((item) => (
              <div className="activity-row" key={item.id}>
                <span className="activity-dot" />
                <div>
                  <strong>{item.username || "someone"}</strong>{" "}
                  <span>{item.action.replaceAll(".", " ")}</span>
                  <small>{item.target} · {timeAgo(item.created_at)}</small>
                </div>
              </div>
            ))}
          </div>
          <div className="activity-footer">
            <Terminal size={14} /> all local. all yours.
          </div>
        </aside>
      </div>

      {servers.some((s) => s.status === "running") && (
        <section className="panel running-panel">
          <header className="panel-head">
            <div>
              <h2>live now</h2>
              <p>servers currently breathing.</p>
            </div>
          </header>
          <div className="running-list">
            {servers
              .filter((s) => s.status === "running")
              .map((s) => (
                <Link to={`/servers/${s.id}`} className="running-row" key={s.id}>
                  <StatusPill status={s.status} />
                  <strong>{s.name}</strong>
                  <span>{s.join_address}</span>
                  <ArrowUpRight size={15} />
                </Link>
              ))}
          </div>
        </section>
      )}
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
        <Icon size={18} />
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
