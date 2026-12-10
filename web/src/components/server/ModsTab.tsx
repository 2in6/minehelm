import { FormEvent, useEffect, useState } from "react";
import { Download, Package, RefreshCw, Search, Trash2 } from "lucide-react";
import { apiGet, apiPost } from "../../lib/api";
import type { InstalledMod, ModrinthHit, Server } from "../../lib/types";
import { formatBytes, timeAgo } from "../../lib/format";
import { useToast } from "../Toast";
import { EmptyState } from "../EmptyState";

export function modKind(provider: string): "plugin" | "mod" | "" {
  if (provider === "paper" || provider === "purpur") return "plugin";
  if (provider === "fabric" || provider === "forge" || provider === "neoforge") return "mod";
  return "";
}

export function ModsTab({ server }: { server: Server }) {
  const toast = useToast();
  const kind = modKind(server.provider);
  const label = kind === "plugin" ? "plugins" : "mods";
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<ModrinthHit[]>([]);
  const [installed, setInstalled] = useState<InstalledMod[]>([]);
  const [loading, setLoading] = useState(false);
  const [installing, setInstalling] = useState("");
  const [busy, setBusy] = useState(false);

  async function loadInstalled() {
    try {
      setInstalled((await apiGet<InstalledMod[]>(`/api/servers/${server.id}/mods`)) ?? []);
    } catch {
      setInstalled([]);
    }
  }

  async function search(q: string) {
    setLoading(true);
    try {
      setResults((await apiGet<ModrinthHit[]>(`/api/servers/${server.id}/modrinth/search?q=${encodeURIComponent(q)}`)) ?? []);
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "search failed", "error");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadInstalled();
    search("");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [server.id]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    await search(query.trim());
  }

  async function install(hit: ModrinthHit) {
    setInstalling(hit.project_id);
    try {
      const result = await apiPost<{ file: string; restart_required: boolean }>(
        `/api/servers/${server.id}/modrinth/install`,
        { project_id: hit.project_id },
      );
      toast.push(`installed ${result.file}`, "success");
      if (result.restart_required) toast.push("restart the server to load it", "info");
      await loadInstalled();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "install failed", "error");
    } finally {
      setInstalling("");
    }
  }

  async function remove(name: string) {
    if (!window.confirm(`delete ${name}?`)) return;
    setBusy(true);
    try {
      await apiPost(`/api/servers/${server.id}/mods/delete`, { name });
      toast.push("removed", "success");
      await loadInstalled();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not remove", "error");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="panel mods-panel">
      <div className="mods-toolbar">
        <div>
          <h2>{label}</h2>
          <p>search modrinth and install into this server.</p>
        </div>
        <form className="mods-search" onSubmit={submit}>
          <Search size={14} />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={`search ${label}...`}
          />
          <button className="btn btn-primary btn-sm" type="submit" disabled={loading}>
            {loading ? <RefreshCw size={13} className="spin" /> : "search"}
          </button>
        </form>
      </div>

      <div className="mods-layout">
        <section className="mod-results">
          {loading && <div className="file-loading">searching modrinth...</div>}
          {results.length === 0 && !loading ? (
            <EmptyState icon={Package} title="no results" body="try another search." />
          ) : (
            results.map((hit) => (
              <article className="mod-card" key={hit.project_id}>
                <span className="mod-icon">
                  <Package size={17} />
                </span>
                <div className="mod-copy">
                  <h3>{hit.title}</h3>
                  <p>{hit.description}</p>
                  <span className="mod-meta">
                    {hit.author || "unknown"} · {hit.downloads.toLocaleString()} downloads
                  </span>
                </div>
                <button
                  className="btn btn-ghost btn-sm"
                  disabled={Boolean(installing) || busy}
                  onClick={() => install(hit)}
                >
                  <Download size={13} /> {installing === hit.project_id ? "installing..." : "install"}
                </button>
              </article>
            ))
          )}
        </section>

        <aside className="installed-panel">
          <div className="installed-head">
            <span>installed</span>
            <button className="icon-btn" title="refresh" onClick={loadInstalled}>
              <RefreshCw size={13} />
            </button>
          </div>
          {installed.length === 0 ? (
            <div className="installed-empty">nothing installed.</div>
          ) : (
            installed.map((mod) => (
              <div className="installed-row" key={mod.name}>
                <span className="installed-icon">
                  <Package size={14} />
                </span>
                <span className="installed-copy">
                  <strong>{mod.name}</strong>
                  <small>{formatBytes(mod.size)} · {timeAgo(mod.mod_time)}</small>
                </span>
                <button
                  className="icon-btn icon-btn-danger"
                  title="delete"
                  disabled={busy}
                  onClick={() => remove(mod.name)}
                >
                  <Trash2 size={13} />
                </button>
              </div>
            ))
          )}
        </aside>
      </div>
    </div>
  );
}
