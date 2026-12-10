import { useEffect, useState } from "react";
import { Archive, Download, History, Plus, RotateCcw, Trash2 } from "lucide-react";
import { apiDelete, apiGet, apiPost } from "../../lib/api";
import type { Backup, Server } from "../../lib/types";
import { formatBytes, formatDate } from "../../lib/format";
import { useToast } from "../Toast";
import { EmptyState } from "../EmptyState";

export function BackupsTab({ server, onChanged }: { server: Server; onChanged: () => void }) {
  const toast = useToast();
  const [backups, setBackups] = useState<Backup[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      setBackups(await apiGet<Backup[]>(`/api/servers/${server.id}/backups`));
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not load backups", "error");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [server.id]);

  async function create() {
    setBusy(true);
    try {
      const b = await apiPost<Backup>(`/api/servers/${server.id}/backups`);
      toast.push("backup created", "success");
      setBackups((prev) => [b, ...prev]);
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "backup failed", "error");
    } finally {
      setBusy(false);
    }
  }

  async function restore(b: Backup) {
    if (!window.confirm(`restore ${b.file}? the current server folder is kept as a safety copy.`)) return;
    setBusy(true);
    try {
      await apiPost(`/api/servers/${server.id}/backups/${b.id}/restore`);
      toast.push("backup restored", "success");
      onChanged();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "restore failed", "error");
    } finally {
      setBusy(false);
    }
  }

  async function remove(b: Backup) {
    if (!window.confirm(`delete ${b.file}?`)) return;
    setBusy(true);
    try {
      await apiDelete(`/api/servers/${server.id}/backups/${b.id}`);
      setBackups((prev) => prev.filter((x) => x.id !== b.id));
      toast.push("backup deleted", "success");
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not delete", "error");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="panel backups-panel">
      <div className="panel-head">
        <div>
          <h2>backups</h2>
          <p>local snapshots of the whole server folder.</p>
        </div>
        <button className="btn btn-primary btn-sm" onClick={create} disabled={busy}>
          <Plus size={15} /> {busy ? "working..." : "backup now"}
        </button>
      </div>

      {loading ? (
        <div className="file-loading">looking for snapshots...</div>
      ) : backups.length === 0 ? (
        <EmptyState
          icon={Archive}
          title="no backups yet"
          body="take a snapshot before an update, a mod change, or a brave new world."
          action={
            <button className="btn btn-primary btn-sm" onClick={create} disabled={busy}>
              <Plus size={15} /> create backup
            </button>
          }
        />
      ) : (
        <div className="backup-list">
          {backups.map((b) => (
            <div className="backup-row" key={b.id}>
              <span className="backup-icon">
                <History size={17} />
              </span>
              <div className="backup-copy">
                <strong>{b.file}</strong>
                <small>
                  {formatDate(b.created_at)} · {formatBytes(b.size)}
                </small>
              </div>
              <div className="backup-actions">
                <button className="btn btn-ghost btn-sm" onClick={() => restore(b)} disabled={busy}>
                  <RotateCcw size={14} /> restore
                </button>
                <a className="icon-btn" title="download" href={`/api/servers/${server.id}/backups/${b.id}/download`}>
                  <Download size={15} />
                </a>
                <button className="icon-btn icon-btn-danger" title="delete" onClick={() => remove(b)} disabled={busy}>
                  <Trash2 size={15} />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      <div className="panel-foot-note">
        <Archive size={14} /> restore stops the server first and keeps the old folder beside it.
      </div>
    </div>
  );
}
