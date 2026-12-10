import { FormEvent, useEffect, useState } from "react";
import { Save, Trash2 } from "lucide-react";
import { apiDelete, apiGet, apiPatch } from "../../lib/api";
import type { Capacity, Server } from "../../lib/types";
import { serverSettingsOf, type ServerSettings } from "../../lib/types";
import { formatRam } from "../../lib/format";
import { useToast } from "../Toast";

export function ServerSettingsTab({
  server,
  onSaved,
  onDeleted,
}: {
  server: Server;
  onSaved: (server: Server) => void;
  onDeleted: () => void;
}) {
  const toast = useToast();
  const [name, setName] = useState(server.name);
  const [ram, setRam] = useState(server.ram_mb);
  const [port, setPort] = useState(server.port);
  const [javaPath, setJavaPath] = useState(server.java_path);
  const [network, setNetwork] = useState(server.network_mode);
  const [autoStart, setAutoStart] = useState(server.auto_start);
  const [jvmArgs, setJvmArgs] = useState(serverSettingsOf(server).jvm_args ?? "");
  const [capacity, setCapacity] = useState<Capacity | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    setName(server.name);
    setRam(server.ram_mb);
    setPort(server.port);
    setJavaPath(server.java_path);
    setNetwork(server.network_mode);
    setAutoStart(server.auto_start);
    setJvmArgs(serverSettingsOf(server).jvm_args ?? "");
    apiGet<Capacity>(`/api/capacity?exclude=${server.id}`)
      .then((cap) => {
        setCapacity(cap);
        setRam((prev) => Math.min(prev, Math.max(512, cap.available_mb)));
      })
      .catch(() => setCapacity(null));
  }, [server]);

  const maxRam = Math.max(512, capacity?.available_mb ?? server.ram_mb);

  async function save(e: FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const settings: ServerSettings = { ...serverSettingsOf(server), jvm_args: jvmArgs.trim() };
      const updated = await apiPatch<Server>(`/api/servers/${server.id}`, {
        name,
        ram_mb: ram,
        port,
        java_path: javaPath,
        network_mode: network,
        auto_start: autoStart,
        settings_json: JSON.stringify(settings),
      });
      toast.push("saved", "success");
      onSaved(updated);
    } catch (err) {
      setError(err instanceof Error ? err.message : "could not save settings");
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    const check = window.prompt(`type ${server.name} to delete this server and all of its files.`);
    if (check !== server.name) return;
    try {
      await apiDelete(`/api/servers/${server.id}`);
      toast.push("server deleted", "success");
      onDeleted();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not delete server", "error");
    }
  }

  return (
    <form className="panel form-panel settings-form" onSubmit={save}>
      <div className="form-section-head">
        <h2>settings</h2>
      </div>

      <div className="field-row">
        <label className="field">
          <span>name</span>
          <input value={name} onChange={(e) => setName(e.target.value)} maxLength={48} required />
        </label>
        <label className="field">
          <span>port</span>
          <input type="number" min={1024} max={65535} value={port} onChange={(e) => setPort(Number(e.target.value))} required />
        </label>
      </div>

      <div className="field">
        <span>ram · {formatRam(ram)}</span>
        <input
          className="range"
          type="range"
          min={512}
          max={maxRam}
          step={512}
          value={ram}
          onChange={(e) => setRam(Number(e.target.value))}
        />
        {capacity && <small className="field-hint">{formatRam(capacity.available_mb)} free on the host</small>}
      </div>

      <label className="field">
        <span>java path</span>
        <input value={javaPath} onChange={(e) => setJavaPath(e.target.value)} placeholder="java" />
      </label>

      <label className="field">
        <span>access</span>
        <select value={network} onChange={(e) => setNetwork(e.target.value)}>
          <option value="lan">home network</option>
          <option value="local">this computer only</option>
        </select>
      </label>

      <label className="field">
        <span>jvm args <em>optional</em></span>
        <input
          value={jvmArgs}
          onChange={(e) => setJvmArgs(e.target.value)}
          placeholder="-XX:+UseG1GC"
          spellCheck={false}
        />
      </label>

      <label className="toggle-row">
        <span>
          <strong>start on boot</strong>
          <small>start when the panel starts.</small>
        </span>
        <input type="checkbox" checked={autoStart} onChange={(e) => setAutoStart(e.target.checked)} />
      </label>

      {error && <div className="form-error">{error}</div>}

      <div className="settings-actions">
        <button className="btn btn-primary" disabled={busy} type="submit">
          <Save size={14} /> {busy ? "saving..." : "save"}
        </button>
        <button className="btn btn-ghost settings-delete" type="button" onClick={remove}>
          <Trash2 size={14} /> delete server
        </button>
      </div>

      <p className="settings-hint">ram, port, and jvm changes need a restart.</p>
    </form>
  );
}
