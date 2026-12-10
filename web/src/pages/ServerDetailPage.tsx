import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import {
  ArrowLeft,
  Box,
  ChevronRight,
  Copy,
  FolderOpen,
  History,
  Play,
  RotateCw,
  Settings2,
  Square,
  Terminal,
} from "lucide-react";
import { apiGet } from "../lib/api";
import type { Server } from "../lib/types";
import { formatRam } from "../lib/format";
import { StatusPill } from "../components/StatusPill";
import { Avatar } from "../components/Avatar";
import { useToast } from "../components/Toast";
import { powerServer } from "../lib/power";
import { ConsoleTab } from "../components/server/ConsoleTab";
import { FilesTab } from "../components/server/FilesTab";
import { BackupsTab } from "../components/server/BackupsTab";
import { ServerSettingsTab } from "../components/server/ServerSettingsTab";
import { EmptyState } from "../components/EmptyState";

type Tab = "console" | "files" | "backups" | "settings";

export function ServerDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [server, setServer] = useState<Server | null>(null);
  const [tab, setTab] = useState<Tab>("console");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    if (!id) return;
    try {
      const data = await apiGet<Server>(`/api/servers/${id}`);
      setServer(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "server not found");
    }
  }

  useEffect(() => {
    load();
    const timer = window.setInterval(load, 6000);
    return () => window.clearInterval(timer);
  }, [id]);

  if (error) {
    return (
      <div className="panel">
        <EmptyState
          icon={Box}
          title="server not found"
          body={error}
          action={
            <Link className="btn btn-primary btn-sm" to="/servers">
              back to servers
            </Link>
          }
        />
      </div>
    );
  }

  if (!server) {
    return <div className="panel skeleton-panel">loading server...</div>;
  }

  async function act(action: "start" | "stop" | "restart") {
    setBusy(true);
    try {
      await powerServer(server!.id, action);
      toast.push(`${server!.name}: ${action} sent`, "success");
      setTimeout(load, 700);
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "action failed", "error");
    } finally {
      setTimeout(() => setBusy(false), 900);
    }
  }

  async function copyAddress() {
    try {
      await navigator.clipboard.writeText(server!.join_address);
      toast.push("join address copied", "success");
    } catch {
      toast.push("could not copy", "error");
    }
  }

  const running = server.status === "running";
  const installing = server.status === "creating";

  return (
    <div className="server-detail">
      <div className="server-detail-top">
        <Link to="/servers" className="back-link">
          <ArrowLeft size={15} /> servers
        </Link>
        <ChevronRight size={13} className="muted-icon" />
        <span>{server.name}</span>
      </div>

      <header className="server-hero">
        <div className="server-hero-main">
          <span className={`server-glyph server-glyph-lg glyph-${server.provider}`}>
            <Box size={24} />
          </span>
          <div className="server-hero-copy">
            <div className="server-hero-title">
              <h1>{server.name}</h1>
              <StatusPill status={server.status} large />
            </div>
            <div className="server-hero-meta">
              <span>{server.provider} {server.version}</span>
              <span>{formatRam(server.ram_mb)}</span>
              <span>port {server.port}</span>
              <span className="owner-inline">
                <Avatar user={{ display_name: server.owner_name, avatar: server.owner_avatar }} size={19} />
                {server.owner_name}
              </span>
            </div>
          </div>
        </div>

        <div className="server-hero-actions">
          {running ? (
            <>
              <button className="btn btn-ghost" disabled={busy} onClick={() => act("restart")}>
                <RotateCw size={15} /> restart
              </button>
              <button className="btn btn-danger" disabled={busy} onClick={() => act("stop")}>
                <Square size={14} /> stop
              </button>
            </>
          ) : (
            <button className="btn btn-primary" disabled={busy || installing} onClick={() => act("start")}>
              <Play size={15} /> {installing ? "installing..." : "start"}
            </button>
          )}
        </div>
      </header>

      <div className="server-strip">
        <div className="server-strip-item">
          <span>join address</span>
          <button className="copy-value" onClick={copyAddress}>
            {server.join_address} <Copy size={13} />
          </button>
        </div>
        <div className="server-strip-item">
          <span>network</span>
          <strong>{server.network_mode === "lan" ? "home network" : server.network_mode === "local" ? "this computer" : "public internet"}</strong>
        </div>
        <div className="server-strip-item">
          <span>auto start</span>
          <strong>{server.auto_start ? "on boot" : "manual"}</strong>
        </div>
        <div className="server-strip-item">
          <span>java</span>
          <strong>{server.java_path || "java"}</strong>
        </div>
      </div>

      <div className="tabs">
        <TabButton active={tab === "console"} onClick={() => setTab("console")} icon={Terminal}>
          console
        </TabButton>
        <TabButton active={tab === "files"} onClick={() => setTab("files")} icon={FolderOpen}>
          files
        </TabButton>
        <TabButton active={tab === "backups"} onClick={() => setTab("backups")} icon={History}>
          backups
        </TabButton>
        <TabButton active={tab === "settings"} onClick={() => setTab("settings")} icon={Settings2}>
          settings
        </TabButton>
      </div>

      <div className="tab-panel">
        {tab === "console" && (
          <ConsoleTab
            server={server}
            onStatus={(status, pid) => setServer((prev) => (prev ? { ...prev, status, pid } : prev))}
          />
        )}
        {tab === "files" && <FilesTab server={server} />}
        {tab === "backups" && <BackupsTab server={server} onChanged={load} />}
        {tab === "settings" && (
          <ServerSettingsTab
            server={server}
            onSaved={(next) => setServer(next)}
            onDeleted={() => navigate("/servers")}
          />
        )}
      </div>
    </div>
  );
}

function TabButton({
  active,
  onClick,
  icon: Icon,
  children,
}: {
  active: boolean;
  onClick: () => void;
  icon: typeof Terminal;
  children: React.ReactNode;
}) {
  return (
    <button className={`tab ${active ? "active" : ""}`} onClick={onClick}>
      <Icon size={16} />
      {children}
    </button>
  );
}
