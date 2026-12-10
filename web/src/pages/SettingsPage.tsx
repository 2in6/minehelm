import { FormEvent, useEffect, useState } from "react";
import { Check, Globe2, HardDrive, Info, KeyRound, Network, ShieldCheck, UserPlus } from "lucide-react";
import { apiGet, apiPatch } from "../lib/api";
import type { HostSettings } from "../lib/types";
import { PageHeader } from "../components/PageHeader";
import { useToast } from "../components/Toast";

export function SettingsPage() {
  const toast = useToast();
  const [settings, setSettings] = useState<HostSettings | null>(null);
  const [signup, setSignup] = useState(true);
  const [panelName, setPanelName] = useState("minehelm");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    apiGet<HostSettings>("/api/settings").then((data) => {
      setSettings(data);
      setSignup(data.signup_enabled);
      setPanelName(data.panel_name);
    });
  }, []);

  async function save(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    try {
      await apiPatch("/api/settings", { signup_enabled: signup, panel_name: panelName });
      toast.push("host settings saved", "success");
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not save", "error");
    } finally {
      setBusy(false);
    }
  }

  if (!settings) return <div className="panel skeleton-panel">loading settings...</div>;

  return (
    <div>
      <PageHeader
        eyebrow="host"
        title="host settings"
        subtitle="how minehelm behaves on this machine and your home network."
      />

      <div className="settings-page-grid">
        <form className="panel form-panel" onSubmit={save}>
          <div className="form-section-head">
            <span className="step-badge">
              <Network size={15} />
            </span>
            <div>
              <h2>panel</h2>
              <p>the basics. everyone can change these, because everyone is an admin.</p>
            </div>
          </div>

          <label className="field">
            <span>panel name</span>
            <input value={panelName} onChange={(e) => setPanelName(e.target.value)} />
          </label>

          <label className="toggle-row">
            <span>
              <strong>open signups</strong>
              <small>let anyone on your home network make an account.</small>
            </span>
            <input type="checkbox" checked={signup} onChange={(e) => setSignup(e.target.checked)} />
          </label>

          <button className="btn btn-primary" disabled={busy} type="submit">
            <Check size={15} /> {busy ? "saving..." : "save host settings"}
          </button>
        </form>

        <aside className="settings-page-side">
          <div className="panel info-panel">
            <span className="eyebrow">
              <Globe2 size={13} /> reachable at
            </span>
            <div className="url-list">
              {settings.urls.map((url) => (
                <span key={url}>{url}</span>
              ))}
            </div>
            <p>only localhost and private home-network addresses. never the public internet.</p>
          </div>

          <div className="panel info-panel">
            <span className="eyebrow">
              <HardDrive size={13} /> data
            </span>
            <code>{settings.data_dir}</code>
            <div className="info-rows">
              <span>version <strong>{settings.version}</strong></span>
              <span>home ip <strong>{settings.lan_ip || "not found"}</strong></span>
            </div>
          </div>

          <div className="panel info-panel">
            <span className="eyebrow">
              <ShieldCheck size={13} /> safety
            </span>
            <div className="safety-list">
              <span><KeyRound size={14} /> argon2id passwords</span>
              <span><UserPlus size={14} /> open local signup</span>
              <span><Info size={14} /> no telemetry or external assets</span>
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}
