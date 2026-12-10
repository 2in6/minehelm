import { FormEvent, useEffect, useState } from "react";
import { AlertTriangle, Cpu, Network, Save, Settings2, Trash2 } from "lucide-react";
import { apiDelete, apiPatch } from "../../lib/api";
import type { Server } from "../../lib/types";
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
  }, [server]);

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
      toast.push("server settings saved", "success");
      onSaved(updated);
    } catch (err) {
      setError(err instanceof Error ? err.message : "could not save settings");
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    const check = window.prompt(`this deletes ${server.name} and all of its files. type the server name to confirm.`);
    if (check !== server.name) {
      if (check !== null) toast.push("name did not match", "error");
      return;
    }
    try {
      await apiDelete(`/api/servers/${server.id}`);
      toast.push("server deleted", "success");
      onDeleted();
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not delete server", "error");
    }
  }

  return (
    <div className="settings-layout">
      <form className="panel form-panel" onSubmit={save}>
        <div className="form-section-head">
          <span className="step-badge">
            <Settings2 size={15} />
          </span>
          <div>
            <h2>server settings</h2>
            <p>changes to ram, port, and jvm args need a restart.</p>
          </div>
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
          <span>memory · {formatRam(ram)}</span>
          <input
            className="range"
            type="range"
            min={512}
            max={32768}
            step={512}
            value={ram}
            onChange={(e) => setRam(Number(e.target.value))}
          />
        </div>

        <label className="field">
          <span>java path</span>
          <input value={javaPath} onChange={(e) => setJavaPath(e.target.value)} placeholder="java" />
        </label>

        <label className="field">
          <span>who can join?</span>
          <select value={network} onChange={(e) => setNetwork(e.target.value)}>
            <option value="lan">home network</option>
            <option value="local">this computer only</option>
            <option value="public">public internet</option>
          </select>
        </label>

        <label className="field">
          <span>extra jvm args <em>optional</em></span>
          <input
            value={jvmArgs}
            onChange={(e) => setJvmArgs(e.target.value)}
            placeholder="-XX:+UseG1GC"
            spellCheck={false}
          />
          <small className="field-hint">advanced. leave empty unless you know what you need.</small>
        </label>

        <label className="toggle-row">
          <span>
            <strong>start on boot</strong>
            <small>minehelm starts this server when the panel starts.</small>
          </span>
          <input type="checkbox" checked={autoStart} onChange={(e) => setAutoStart(e.target.checked)} />
        </label>

        <div className="readonly-grid">
          <div>
            <span>engine</span>
            <strong>{server.provider} {server.version}</strong>
          </div>
          <div>
            <span>startup</span>
            <strong>{server.startup_mode === "script" ? server.script_file || "run.sh" : server.jar_file}</strong>
          </div>
          <div>
            <span>created</span>
            <strong>{new Date(server.created_at * 1000).toLocaleDateString()}</strong>
          </div>
        </div>

        {error && <div className="form-error">{error}</div>}
        <button className="btn btn-primary" disabled={busy} type="submit">
          <Save size={15} /> {busy ? "saving..." : "save settings"}
        </button>
      </form>

      <aside className="settings-side">
        <div className="side-tip">
          <Cpu size={17} />
          <div>
            <strong>ram is a promise, not a wish.</strong>
            <p>keep total server memory below your host’s physical memory. the panel will warn, not stop you.</p>
          </div>
        </div>
        <div className="side-tip">
          <Network size={17} />
          <div>
            <strong>public means public.</strong>
            <p>only the game port changes. the panel stays on your home network.</p>
          </div>
        </div>
        <div className="danger-zone">
          <span className="eyebrow">
            <AlertTriangle size={13} /> danger zone
          </span>
          <h3>delete this server</h3>
          <p>removes the database entry, console logs, backups, and every world file.</p>
          <button className="btn btn-danger btn-sm" type="button" onClick={remove}>
            <Trash2 size={14} /> delete server
          </button>
        </div>
      </aside>
    </div>
  );
}
