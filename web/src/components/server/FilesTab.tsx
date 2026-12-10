import { ChangeEvent, useEffect, useRef, useState } from "react";
import {
  ArrowUp,
  ChevronRight,
  Download,
  File as FileIcon,
  FileArchive,
  FileCode2,
  FileText,
  Folder,
  FolderPlus,
  Pencil,
  RefreshCw,
  Save,
  Trash2,
  Upload,
  X,
} from "lucide-react";
import { apiDelete, apiGet, apiPost, apiPut, apiForm } from "../../lib/api";
import type { FileEntry, Server } from "../../lib/types";
import { formatBytes, timeAgo } from "../../lib/format";
import { useToast } from "../Toast";
import { EmptyState } from "../EmptyState";
import { Modal } from "../Modal";

export function FilesTab({ server }: { server: Server }) {
  const toast = useToast();
  const [path, setPath] = useState("");
  const [entries, setEntries] = useState<FileEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState<{ path: string; content: string } | null>(null);
  const uploadRef = useRef<HTMLInputElement | null>(null);

  async function load(p = path) {
    setLoading(true);
    setError("");
    try {
      const data = await apiGet<{ path: string; entries: FileEntry[] }>(
        `/api/servers/${server.id}/files?path=${encodeURIComponent(p)}`,
      );
      setPath(data.path);
      setEntries(data.entries || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "could not load files");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load("");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [server.id]);

  async function act(fn: () => Promise<unknown>, success: string) {
    setBusy(true);
    try {
      await fn();
      toast.push(success, "success");
      await load();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "action failed", "error");
    } finally {
      setBusy(false);
    }
  }

  function parentPath() {
    const parts = path.split("/").filter(Boolean);
    parts.pop();
    return parts.join("/");
  }

  async function newFolder() {
    const name = window.prompt("folder name");
    if (!name) return;
    await act(
      () => apiPost(`/api/servers/${server.id}/files/mkdir`, { path: join(path, name) }),
      "folder created",
    );
  }

  async function rename(entry: FileEntry) {
    const name = window.prompt("new name", entry.name);
    if (!name || name === entry.name) return;
    await act(
      () =>
        apiPost(`/api/servers/${server.id}/files/rename`, {
          from: entry.path,
          to: join(path, name),
        }),
      "renamed",
    );
  }

  async function remove(entry: FileEntry) {
    if (!window.confirm(`delete ${entry.name}? this cannot be undone.`)) return;
    await act(
      () => apiPost(`/api/servers/${server.id}/files/delete`, { path: entry.path }),
      "deleted",
    );
  }

  async function archive(entry: FileEntry) {
    await act(
      () => apiPost(`/api/servers/${server.id}/files/archive`, { path: entry.path }),
      "zip created",
    );
  }

  async function extract(entry: FileEntry) {
    await act(
      () => apiPost(`/api/servers/${server.id}/files/extract`, { path: entry.path }),
      "zip extracted",
    );
  }

  async function edit(entry: FileEntry) {
    try {
      const data = await apiGet<{ content: string }>(
        `/api/servers/${server.id}/files/content?path=${encodeURIComponent(entry.path)}`,
      );
      setEditing({ path: entry.path, content: data.content });
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not open file", "error");
    }
  }

  async function save() {
    if (!editing) return;
    setBusy(true);
    try {
      await apiPut(`/api/servers/${server.id}/files/content`, {
        path: editing.path,
        content: editing.content,
      });
      toast.push("file saved", "success");
      setEditing(null);
      await load();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not save", "error");
    } finally {
      setBusy(false);
    }
  }

  async function upload(e: ChangeEvent<HTMLInputElement>) {
    const files = e.target.files;
    if (!files || files.length === 0) return;
    const form = new FormData();
    form.append("path", path);
    for (const file of Array.from(files)) form.append("files", file);
    setBusy(true);
    try {
      await apiForm(`/api/servers/${server.id}/files/upload`, form);
      toast.push(`uploaded ${files.length} file(s)`, "success");
      await load();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "upload failed", "error");
    } finally {
      setBusy(false);
      e.target.value = "";
    }
  }

  const crumbs = path.split("/").filter(Boolean);

  return (
    <div className="files-card panel">
      <div className="files-toolbar">
        <div className="files-path">
          <button className="crumb" onClick={() => load("")}>
            server
          </button>
          {crumbs.map((crumb, i) => (
            <span className="crumb-wrap" key={`${crumb}-${i}`}>
              <ChevronRight size={13} />
              <button className="crumb" onClick={() => load(crumbs.slice(0, i + 1).join("/"))}>
                {crumb}
              </button>
            </span>
          ))}
        </div>
        <div className="files-actions">
          <button className="icon-btn" title="refresh" onClick={() => load()} disabled={busy}>
            <RefreshCw size={15} />
          </button>
          <button className="icon-btn" title="new folder" onClick={newFolder} disabled={busy}>
            <FolderPlus size={16} />
          </button>
          <button className="btn btn-ghost btn-sm" onClick={() => uploadRef.current?.click()} disabled={busy}>
            <Upload size={15} /> upload
          </button>
          <input ref={uploadRef} type="file" multiple hidden onChange={upload} />
        </div>
      </div>

      {error && <div className="form-error file-error">{error}</div>}

      {path !== "" && (
        <button className="file-up" onClick={() => load(parentPath())}>
          <ArrowUp size={15} /> up one folder
        </button>
      )}

      <div className="file-table">
        <div className="file-row file-head">
          <span>name</span>
          <span>size</span>
          <span>modified</span>
          <span />
        </div>
        {loading ? (
          <div className="file-loading">reading folder...</div>
        ) : entries.length === 0 ? (
          <EmptyState
            icon={Folder}
            title="empty folder"
            body="drop in a jar, a config, or a whole world."
            action={
              <button className="btn btn-primary btn-sm" onClick={() => uploadRef.current?.click()}>
                <Upload size={15} /> upload file
              </button>
            }
          />
        ) : (
          entries.map((entry) => (
            <div className="file-row" key={entry.path}>
              <button
                className="file-name"
                onClick={() => (entry.dir ? load(entry.path) : edit(entry))}
                title={entry.dir ? "open folder" : "edit file"}
              >
                <span className={`file-icon ${entry.dir ? "file-icon-dir" : ""}`}>
                  <FileGlyph entry={entry} />
                </span>
                <span>{entry.name}</span>
              </button>
              <span className="file-size">{entry.dir ? "folder" : formatBytes(entry.size)}</span>
              <span className="file-date">{timeAgo(entry.mod_time)}</span>
              <div className="file-actions">
                {entry.dir && (
                  <button className="file-action" title="zip folder" onClick={() => archive(entry)} disabled={busy}>
                    <FileArchive size={14} />
                  </button>
                )}
                {entry.name.toLowerCase().endsWith(".zip") && (
                  <button className="file-action" title="extract zip" onClick={() => extract(entry)} disabled={busy}>
                    <FileArchive size={14} />
                  </button>
                )}
                {!entry.dir && (
                  <>
                    <a
                      className="file-action"
                      title="download"
                      href={`/api/servers/${server.id}/files/download?path=${encodeURIComponent(entry.path)}`}
                    >
                      <Download size={14} />
                    </a>
                    <button className="file-action" title="edit" onClick={() => edit(entry)}>
                      <Pencil size={14} />
                    </button>
                  </>
                )}
                <button className="file-action" title="rename" onClick={() => rename(entry)} disabled={busy}>
                  <RefreshCw size={13} />
                </button>
                <button className="file-action file-action-danger" title="delete" onClick={() => remove(entry)} disabled={busy}>
                  <Trash2 size={14} />
                </button>
              </div>
            </div>
          ))
        )}
      </div>

      {editing && (
        <Modal
          wide
          title={editing.path.split("/").pop() || "file"}
          subtitle={editing.path}
          onClose={() => setEditing(null)}
        >
          <textarea
            className="file-editor"
            value={editing.content}
            onChange={(e) => setEditing({ ...editing, content: e.target.value })}
            spellCheck={false}
          />
          <div className="modal-actions">
            <button className="btn btn-ghost" onClick={() => setEditing(null)}>
              <X size={15} /> cancel
            </button>
            <button className="btn btn-primary" onClick={save} disabled={busy}>
              <Save size={15} /> save file
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}

function FileGlyph({ entry }: { entry: FileEntry }) {
  if (entry.dir) return <Folder size={16} />;
  const name = entry.name.toLowerCase();
  if (name.endsWith(".zip") || name.endsWith(".jar") || name.endsWith(".tar.gz")) return <FileArchive size={16} />;
  if (name.endsWith(".yml") || name.endsWith(".yaml") || name.endsWith(".json") || name.endsWith(".toml")) {
    return <FileCode2 size={16} />;
  }
  if (name.endsWith(".txt") || name.endsWith(".log") || name.endsWith(".properties") || name.endsWith(".md")) {
    return <FileText size={16} />;
  }
  return <FileIcon size={16} />;
}

function join(path: string, name: string) {
  return path ? `${path}/${name}` : name;
}
