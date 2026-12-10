import { Link } from "react-router-dom";
import { Play, RotateCw, Square } from "lucide-react";
import type { Server } from "../lib/types";
import { ProviderIcon } from "./ProviderIcon";
import { StatusPill } from "./StatusPill";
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
      toast.push(`${server.name}: ${action}`, "success");
      window.setTimeout(() => onChanged?.(), 500);
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "action failed", "error");
    } finally {
      setTimeout(() => setBusy(false), 800);
    }
  }

  return (
    <article className="server-card">
      <header className="server-card-head">
        <span className="server-glyph">
          <ProviderIcon provider={server.provider} size={16} />
        </span>
        <div className="server-card-title">
          <Link to={`/servers/${server.id}`}>{server.name}</Link>
          <span>{server.provider === "custom" ? "custom" : `${server.provider} ${server.version}`}</span>
        </div>
        <StatusPill status={server.status} />
      </header>

      <div className="server-card-meta">
        <span>{formatRam(server.ram_mb)}</span>
        <span>:{server.port}</span>
        <span className="server-join">
          {server.join_address.startsWith("your-lan-ip") ? "home network" : server.join_address}
        </span>
      </div>

      <footer className="server-card-foot">
        <Link className="btn btn-ghost btn-sm" to={`/servers/${server.id}`}>
          open
        </Link>
        <div className="server-actions">
          {running ? (
            <>
              <button
                className="icon-btn"
                title="restart"
                disabled={busy || busyStatus}
                onClick={() => act("restart")}
              >
                <RotateCw size={14} />
              </button>
              <button
                className="icon-btn"
                title="stop"
                disabled={busy || busyStatus}
                onClick={() => act("stop")}
              >
                <Square size={13} />
              </button>
            </>
          ) : (
            <button
              className="icon-btn icon-btn-accent"
              title="start"
              disabled={busy || immutable || busyStatus}
              onClick={() => act("start")}
            >
              <Play size={14} />
            </button>
          )}
        </div>
      </footer>
    </article>
  );
}
