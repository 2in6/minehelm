import { Link } from "react-router-dom";
import { Box, Cpu, Play, RotateCw, Square, Terminal } from "lucide-react";
import type { Server } from "../lib/types";
import { StatusPill } from "./StatusPill";
import { Avatar } from "./Avatar";
import { formatRam } from "../lib/format";
import { powerServer } from "../lib/power";
import { useState } from "react";
import { useToast } from "./Toast";

export function ServerCard({ server, onChanged }: { server: Server; onChanged?: () => void }) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const immutable = server.status === "creating";
  const running = server.status === "running";
  const busyStatus = server.status === "starting" || server.status === "stopping";

  async function act(action: "start" | "stop" | "restart") {
    setBusy(true);
    try {
      await powerServer(server.id, action);
      toast.push(`${server.name}: ${action} sent`, "success");
      window.setTimeout(() => onChanged?.(), 500);
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "action failed", "error");
    } finally {
      setTimeout(() => setBusy(false), 800);
    }
  }

  return (
    <article className={`server-card ${running ? "server-card-running" : ""}`}>
      <div className="server-card-glow" />
      <header className="server-card-head">
        <span className={`server-glyph glyph-${server.provider}`}>
          <Box size={18} />
        </span>
        <div className="server-card-title">
          <Link to={`/servers/${server.id}`}>{server.name}</Link>
          <span>
            {server.provider} <b>·</b> {server.version}
          </span>
        </div>
        <StatusPill status={server.status} />
      </header>

      <div className="server-card-meta">
        <span>
          <Cpu size={14} /> {formatRam(server.ram_mb)}
        </span>
        <span>
          <Terminal size={14} /> :{server.port}
        </span>
        <span className="server-join">{server.join_address}</span>
      </div>

      <footer className="server-card-foot">
        <span className="server-owner">
          <Avatar user={{ display_name: server.owner_name, avatar: server.owner_avatar }} size={22} />
          {server.owner_name || "unknown"}
        </span>
        <div className="server-actions">
          {running ? (
            <>
              <button
                className="icon-btn"
                title="restart"
                disabled={busy || busyStatus}
                onClick={() => act("restart")}
              >
                <RotateCw size={15} />
              </button>
              <button
                className="icon-btn icon-btn-danger"
                title="stop"
                disabled={busy || busyStatus}
                onClick={() => act("stop")}
              >
                <Square size={14} />
              </button>
            </>
          ) : (
            <button
              className="icon-btn icon-btn-accent"
              title="start"
              disabled={busy || immutable || busyStatus}
              onClick={() => act("start")}
            >
              <Play size={15} />
            </button>
          )}
          <Link className="btn btn-ghost btn-sm" to={`/servers/${server.id}`}>
            open
          </Link>
        </div>
      </footer>
    </article>
  );
}
