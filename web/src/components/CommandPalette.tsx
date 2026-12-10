import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  ArrowRight,
  LayoutDashboard,
  Plus,
  ScrollText,
  Server,
  Settings,
  UserCircle,
  Users,
} from "lucide-react";
import { apiGet } from "../lib/api";
import type { Server as ServerType } from "../lib/types";
import { StatusPill } from "./StatusPill";

type Item = {
  id: string;
  label: string;
  hint?: string;
  to: string;
  icon: typeof Server;
  status?: string;
};

export function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const navigate = useNavigate();
  const [query, setQuery] = useState("");
  const [servers, setServers] = useState<ServerType[]>([]);

  useEffect(() => {
    if (!open) return;
    setQuery("");
    apiGet<ServerType[]>("/api/servers")
      .then(setServers)
      .catch(() => setServers([]));
  }, [open]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") onClose();
    }
    if (open) window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  const items = useMemo(() => {
    const nav: Item[] = [
      { id: "dash", label: "dashboard", to: "/", icon: LayoutDashboard },
      { id: "servers", label: "all servers", to: "/servers", icon: Server },
      { id: "new", label: "new server", to: "/servers/new", icon: Plus },
      { id: "people", label: "people", to: "/people", icon: Users },
      { id: "audit", label: "audit log", to: "/audit", icon: ScrollText },
      { id: "settings", label: "host settings", to: "/settings", icon: Settings },
      { id: "profile", label: "your profile", to: "/profile", icon: UserCircle },
    ];
    const serverItems: Item[] = servers.map((s) => ({
      id: s.id,
      label: s.name,
      hint: `${s.provider} ${s.version}`,
      to: `/servers/${s.id}`,
      icon: Server,
      status: s.status,
    }));
    const all = [...nav, ...serverItems];
    const q = query.trim().toLowerCase();
    if (!q) return all;
    return all.filter((item) => `${item.label} ${item.hint || ""}`.toLowerCase().includes(q));
  }, [servers, query]);

  if (!open) return null;

  function go(to: string) {
    onClose();
    navigate(to);
  }

  return (
    <div className="palette-backdrop" onMouseDown={onClose}>
      <div className="palette" onMouseDown={(e) => e.stopPropagation()}>
        <div className="palette-input-wrap">
          <span className="palette-slash">/</span>
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && items[0]) go(items[0].to);
            }}
            placeholder="jump to a page or server..."
          />
          <kbd>esc</kbd>
        </div>
        <div className="palette-list">
          {items.length === 0 && <div className="palette-empty">nothing matched.</div>}
          {items.map((item) => {
            const Icon = item.icon;
            return (
              <button className="palette-item" key={item.id} onClick={() => go(item.to)}>
                <span className="palette-icon">
                  <Icon size={16} />
                </span>
                <span className="palette-label">{item.label}</span>
                {item.hint && <span className="palette-hint">{item.hint}</span>}
                {item.status && <StatusPill status={item.status} />}
                <ArrowRight size={14} className="palette-arrow" />
              </button>
            );
          })}
        </div>
        <div className="palette-foot">
          <span><kbd>enter</kbd> open</span>
          <span><kbd>esc</kbd> close</span>
          <span className="palette-brand">minehelm</span>
        </div>
      </div>
    </div>
  );
}
