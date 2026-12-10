import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { Plus, Search, Server as ServerIcon, SlidersHorizontal } from "lucide-react";
import { apiGet } from "../lib/api";
import type { Server } from "../lib/types";
import { PageHeader } from "../components/PageHeader";
import { ServerCard } from "../components/ServerCard";
import { EmptyState } from "../components/EmptyState";

export function ServersPage() {
  const [servers, setServers] = useState<Server[]>([]);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<"all" | "running" | "stopped">("all");
  const [loaded, setLoaded] = useState(false);

  async function load() {
    try {
      setServers(await apiGet<Server[]>("/api/servers"));
    } finally {
      setLoaded(true);
    }
  }

  useEffect(() => {
    load();
    const timer = window.setInterval(load, 6000);
    return () => window.clearInterval(timer);
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return servers.filter((s) => {
      if (filter === "running" && s.status !== "running") return false;
      if (filter === "stopped" && s.status === "running") return false;
      return !q || `${s.name} ${s.provider} ${s.version} ${s.join_address}`.toLowerCase().includes(q);
    });
  }, [servers, query, filter]);

  return (
    <div>
      <PageHeader
        eyebrow="worlds"
        title="servers"
        subtitle="all of your java servers in one tidy stack."
        actions={
          <Link className="btn btn-primary" to="/servers/new">
            <Plus size={16} /> new server
          </Link>
        }
      />

      <div className="toolbar">
        <div className="search-field">
          <Search size={16} />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="search servers..."
          />
        </div>
        <div className="segmented">
          <button className={filter === "all" ? "active" : ""} onClick={() => setFilter("all")}>
            all <span>{servers.length}</span>
          </button>
          <button className={filter === "running" ? "active" : ""} onClick={() => setFilter("running")}>
            running <span>{servers.filter((s) => s.status === "running").length}</span>
          </button>
          <button className={filter === "stopped" ? "active" : ""} onClick={() => setFilter("stopped")}>
            resting <span>{servers.filter((s) => s.status !== "running").length}</span>
          </button>
        </div>
      </div>

      {loaded && filtered.length === 0 ? (
        <div className="panel">
          <EmptyState
            icon={servers.length === 0 ? ServerIcon : SlidersHorizontal}
            title={servers.length === 0 ? "your stack is empty" : "nothing matched"}
            body={
              servers.length === 0
                ? "create a server and minehelm will handle the jar, files, console, and backups."
                : "try a different search or filter."
            }
            action={
              servers.length === 0 ? (
                <Link className="btn btn-primary btn-sm" to="/servers/new">
                  <Plus size={15} /> create server
                </Link>
              ) : undefined
            }
          />
        </div>
      ) : (
        <div className="server-grid">
          {filtered.map((server) => (
            <ServerCard key={server.id} server={server} onChanged={load} />
          ))}
        </div>
      )}
    </div>
  );
}
