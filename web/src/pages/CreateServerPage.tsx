import { FormEvent, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  ArrowLeft,
  ArrowRight,
  Box,
  Check,
  Cpu,
  ExternalLink,
  Globe2,
  HardDrive,
  Info,
  MemoryStick,
  Network,
  ShieldAlert,
  Sparkles,
  Terminal,
} from "lucide-react";
import { apiGet, apiPost } from "../lib/api";
import type { HostMetrics, Provider, Server } from "../lib/types";
import { PageHeader } from "../components/PageHeader";
import { useToast } from "../components/Toast";
import { formatBytes, formatRam } from "../lib/format";

export function CreateServerPage() {
  const navigate = useNavigate();
  const toast = useToast();
  const [providers, setProviders] = useState<Provider[]>([]);
  const [metrics, setMetrics] = useState<HostMetrics | null>(null);
  const [provider, setProvider] = useState("paper");
  const [version, setVersion] = useState("");
  const [name, setName] = useState("");
  const [ram, setRam] = useState(4096);
  const [port, setPort] = useState(25565);
  const [network, setNetwork] = useState("lan");
  const [javaPath, setJavaPath] = useState("java");
  const [eula, setEula] = useState(false);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    Promise.all([apiGet<Provider[]>("/api/providers"), apiGet<HostMetrics>("/api/metrics")])
      .then(([p, m]) => {
        setProviders(p);
        setMetrics(m);
        const paper = p.find((x) => x.id === "paper") ?? p[0];
        if (paper) {
          setProvider(paper.id);
          setVersion(paper.versions[0] ?? "");
        }
        const hostGB = m.mem_total > 0 ? Math.floor(m.mem_total / 1024 / 1024 / 1024) : 8;
        setRam(Math.max(1024, Math.min(4096, hostGB * 1024 / 2)));
      })
      .catch((err) => setError(err instanceof Error ? err.message : "could not load server types"))
      .finally(() => setLoading(false));
  }, []);

  const selectedProvider = useMemo(
    () => providers.find((p) => p.id === provider),
    [providers, provider],
  );

  useEffect(() => {
    setVersion(selectedProvider?.versions[0] ?? "");
  }, [provider, selectedProvider]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setError("");
    if (!eula) {
      setError("accept the minecraft eula first.");
      return;
    }
    setBusy(true);
    try {
      const created = await apiPost<Server>("/api/servers", {
        name,
        provider,
        version: provider === "custom" ? "custom" : version,
        ram_mb: ram,
        port,
        java_path: javaPath,
        network_mode: network,
        eula,
      });
      toast.push(`${created.name} is installing`, "success");
      navigate(`/servers/${created.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "could not create server");
    } finally {
      setBusy(false);
    }
  }

  if (loading) {
    return <div className="panel skeleton-panel">loading server types...</div>;
  }

  return (
    <div>
      <PageHeader
        eyebrow="new world"
        title="make a server"
        subtitle="pick a jar, give it ram, and minehelm handles the rest."
        actions={
          <button className="btn btn-ghost" onClick={() => navigate("/servers")}>
            <ArrowLeft size={16} /> back
          </button>
        }
      />

      <form className="create-layout" onSubmit={submit}>
        <div className="create-main">
          <section className="panel form-panel">
            <div className="form-section-head">
              <span className="step-badge">01</span>
              <div>
                <h2>what kind of server?</h2>
                <p>pick the engine. you can still upload a custom jar later.</p>
              </div>
            </div>
            <div className="provider-grid">
              {providers.map((p) => (
                <button
                  type="button"
                  key={p.id}
                  className={`provider-option ${provider === p.id ? "selected" : ""}`}
                  onClick={() => setProvider(p.id)}
                >
                  <span className={`provider-mark provider-${p.id}`}>
                    <Box size={18} />
                  </span>
                  <span className="provider-copy">
                    <strong>{p.name}</strong>
                    <small>{p.note}</small>
                  </span>
                  {provider === p.id && <Check size={15} className="provider-check" />}
                </button>
              ))}
            </div>
            {selectedProvider && selectedProvider.id !== "custom" && (
              <label className="field">
                <span>minecraft version</span>
                <select value={version} onChange={(e) => setVersion(e.target.value)} required>
                  {selectedProvider.versions.map((v) => (
                    <option key={v} value={v}>
                      {v}
                    </option>
                  ))}
                </select>
                {selectedProvider.versions.length === 0 && (
                  <small className="field-hint">could not reach the version list. check your internet connection.</small>
                )}
              </label>
            )}
            {provider === "custom" && (
              <div className="inline-note">
                <Info size={16} /> create the server now, then upload your own `server.jar` from the
                files tab.
              </div>
            )}
          </section>

          <section className="panel form-panel">
            <div className="form-section-head">
              <span className="step-badge">02</span>
              <div>
                <h2>name and home</h2>
                <p>the small details that make it yours.</p>
              </div>
            </div>
            <div className="field-row">
              <label className="field">
                <span>server name</span>
                <input
                  autoFocus
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="the cozy cabin"
                  maxLength={48}
                  required
                />
              </label>
              <label className="field">
                <span>port</span>
                <input
                  type="number"
                  min={1024}
                  max={65535}
                  value={port}
                  onChange={(e) => setPort(Number(e.target.value))}
                  required
                />
              </label>
            </div>
            <label className="field">
              <span>who can join?</span>
              <div className="radio-cards">
                <button
                  type="button"
                  className={network === "lan" ? "radio-card selected" : "radio-card"}
                  onClick={() => setNetwork("lan")}
                >
                  <Network size={17} />
                  <span>
                    <strong>home network</strong>
                    <small>friends on your wifi can join. recommended.</small>
                  </span>
                </button>
                <button
                  type="button"
                  className={network === "local" ? "radio-card selected" : "radio-card"}
                  onClick={() => setNetwork("local")}
                >
                  <Terminal size={17} />
                  <span>
                    <strong>this computer only</strong>
                    <small>nobody else can reach the game port.</small>
                  </span>
                </button>
                <button
                  type="button"
                  className={network === "public" ? "radio-card selected radio-danger" : "radio-card radio-danger"}
                  onClick={() => setNetwork("public")}
                >
                  <Globe2 size={17} />
                  <span>
                    <strong>public internet</strong>
                    <small>needs port forwarding. exposes the game port.</small>
                  </span>
                </button>
              </div>
            </label>
            {network === "public" && (
              <div className="inline-note note-warn">
                <ShieldAlert size={16} /> the panel stays private, but the game server will be reachable
                from the internet. only do this if you know your firewall.
              </div>
            )}
          </section>

          <section className="panel form-panel">
            <div className="form-section-head">
              <span className="step-badge">03</span>
              <div>
                <h2>fuel</h2>
                <p>how much memory this world gets.</p>
              </div>
            </div>
            <div className="ram-row">
              <div>
                <span className="ram-value">{formatRam(ram)}</span>
                <span className="ram-hint">
                  host has {formatBytes(metrics?.mem_total ?? 0)} total memory
                </span>
              </div>
              <MemoryStick size={22} className="ram-icon" />
            </div>
            <input
              className="range"
              type="range"
              min={512}
              max={Math.max(4096, Math.min(65536, Math.floor((metrics?.mem_total ?? 8 * 1024 ** 3) / 1024 ** 2)))}
              step={512}
              value={ram}
              onChange={(e) => setRam(Number(e.target.value))}
            />
            <div className="range-labels">
              <span>512 mb</span>
              <span>4 gb</span>
              <span>16 gb</span>
              <span>max</span>
            </div>
            <label className="field field-tight">
              <span>java path</span>
              <input value={javaPath} onChange={(e) => setJavaPath(e.target.value)} placeholder="java" />
              <small className="field-hint">leave as `java` to use the one on your system.</small>
            </label>
          </section>

          <label className="eula-box">
            <input type="checkbox" checked={eula} onChange={(e) => setEula(e.target.checked)} />
            <span>
              <strong>i accept the minecraft eula.</strong>
              <small>
                minehelm writes eula=true only after you check this.{" "}
                <a href="https://www.minecraft.net/en-us/eula" target="_blank" rel="noreferrer">
                  read it <ExternalLink size={11} />
                </a>
              </small>
            </span>
          </label>

          {error && <div className="form-error">{error}</div>}

          <button className="btn btn-primary btn-lg" type="submit" disabled={busy || !name}>
            {busy ? "creating..." : "create server"} {!busy && <ArrowRight size={17} />}
          </button>
        </div>

        <aside className="create-side">
          <div className="panel summary-card">
            <span className="eyebrow">
              <Sparkles size={13} /> summary
            </span>
            <h2>{name || "your new server"}</h2>
            <div className="summary-list">
              <SummaryRow icon={Box} label="engine" value={`${selectedProvider?.name ?? provider} ${provider === "custom" ? "" : version}`} />
              <SummaryRow icon={Cpu} label="memory" value={formatRam(ram)} />
              <SummaryRow icon={Network} label="port" value={String(port)} />
              <SummaryRow
                icon={Globe2}
                label="access"
                value={network === "lan" ? "home network" : network === "local" ? "local only" : "public internet"}
              />
              <SummaryRow icon={HardDrive} label="java" value={javaPath || "java"} />
            </div>
            <div className="summary-note">
              the server is created first, then the jar downloads in the background. watch the console
              for progress.
            </div>
          </div>

          <div className="side-tip">
            <Terminal size={17} />
            <div>
              <strong>ram, but make it sensible.</strong>
              <p>
                vanilla and paper are happy with 2–4 gb. modded packs usually want 6–8 gb.
                leave room for the panel and the rest of your system.
              </p>
            </div>
          </div>
        </aside>
      </form>
    </div>
  );
}

function SummaryRow({
  icon: Icon,
  label,
  value,
}: {
  icon: typeof Box;
  label: string;
  value: string;
}) {
  return (
    <div className="summary-row">
      <span>
        <Icon size={15} /> {label}
      </span>
      <strong>{value}</strong>
    </div>
  );
}
