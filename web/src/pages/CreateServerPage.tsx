import { FormEvent, useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { ArrowLeft, ArrowRight, Check, ExternalLink, Info } from "lucide-react";
import { apiGet, apiPost } from "../lib/api";
import type { Capacity, Provider, Server } from "../lib/types";
import { useToast } from "../components/Toast";
import { formatRam } from "../lib/format";
import { ProviderIcon } from "../components/ProviderIcon";

export function CreateServerPage() {
  const navigate = useNavigate();
  const toast = useToast();
  const [providers, setProviders] = useState<Provider[]>([]);
  const [capacity, setCapacity] = useState<Capacity | null>(null);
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
    Promise.all([apiGet<Provider[]>("/api/providers"), apiGet<Capacity>("/api/capacity")])
      .then(([p, cap]) => {
        setProviders(p);
        setCapacity(cap);
        const paper = p.find((x) => x.id === "paper") ?? p[0];
        if (paper) {
          setProvider(paper.id);
          setVersion(paper.versions?.[0] ?? "");
        }
        setRam(Math.min(4096, Math.max(512, cap.available_mb)));
      })
      .catch((err) => setError(err instanceof Error ? err.message : "could not load server types"))
      .finally(() => setLoading(false));
  }, []);

  const maxRam = Math.max(512, capacity?.available_mb ?? 512);
  const noRoom = Boolean(capacity && capacity.available_mb < 512);

  const selectedProvider = useMemo(
    () => providers.find((p) => p.id === provider),
    [providers, provider],
  );

  useEffect(() => {
    setVersion(selectedProvider?.versions?.[0] ?? "");
  }, [provider, selectedProvider]);

  useEffect(() => {
    if (capacity) setRam((prev) => Math.min(prev, maxRam));
  }, [capacity, maxRam]);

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

  if (loading) return <div className="panel skeleton-panel">loading...</div>;

  return (
    <div>
      <button className="btn btn-ghost btn-sm create-back" onClick={() => navigate("/servers")}>
        <ArrowLeft size={14} /> back
      </button>

      <form className="create-form" onSubmit={submit}>
        <section className="panel form-panel">
          <div className="form-section-head">
            <span className="step-badge">1</span>
            <h2>type</h2>
          </div>
          <div className="provider-grid">
            {providers.map((p) => (
              <button
                type="button"
                key={p.id}
                className={`provider-option ${provider === p.id ? "selected" : ""}`}
                onClick={() => setProvider(p.id)}
              >
                <span className="provider-mark">
                  <ProviderIcon provider={p.id} size={16} />
                </span>
                <span className="provider-copy">
                  <strong>{p.name}</strong>
                  <small>{p.note}</small>
                </span>
                {provider === p.id && <Check size={14} className="provider-check" />}
              </button>
            ))}
          </div>
          {selectedProvider && selectedProvider.id !== "custom" && (
            <label className="field">
              <span>version</span>
              <select value={version} onChange={(e) => setVersion(e.target.value)} required>
                {(selectedProvider.versions ?? []).map((v) => (
                  <option key={v} value={v}>
                    {v}
                  </option>
                ))}
              </select>
              {(selectedProvider.versions ?? []).length === 0 && (
                <small className="field-hint">could not load versions. check your internet connection.</small>
              )}
            </label>
          )}
          {provider === "custom" && (
            <div className="inline-note">
              <Info size={15} /> upload your own server.jar after creating the server.
            </div>
          )}
        </section>

        <section className="panel form-panel">
          <div className="form-section-head">
            <span className="step-badge">2</span>
            <h2>name and port</h2>
          </div>
          <div className="field-row">
            <label className="field">
              <span>name</span>
              <input
                autoFocus
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="survival"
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
          <div className="radio-cards">
            <button
              type="button"
              className={network === "lan" ? "radio-card selected" : "radio-card"}
              onClick={() => setNetwork("lan")}
            >
              <span>
                <strong>home network</strong>
                <small>other devices can join</small>
              </span>
            </button>
            <button
              type="button"
              className={network === "local" ? "radio-card selected" : "radio-card"}
              onClick={() => setNetwork("local")}
            >
              <span>
                <strong>this computer</strong>
                <small>local only</small>
              </span>
            </button>
          </div>
        </section>

        <section className="panel form-panel">
          <div className="form-section-head">
            <span className="step-badge">3</span>
            <h2>ram</h2>
          </div>
          <div className="ram-row">
            <strong>{formatRam(ram)}</strong>
            <span>
              {capacity
                ? `${formatRam(capacity.available_mb)} available of ${formatRam(capacity.total_mb)}`
                : "scanning memory..."}
            </span>
          </div>
          <input
            className="range"
            type="range"
            min={512}
            max={maxRam}
            step={512}
            value={ram}
            onChange={(e) => setRam(Number(e.target.value))}
            disabled={noRoom}
          />
          {noRoom && <div className="form-error">not enough free ram for another server.</div>}
          <label className="field field-tight">
            <span>java path</span>
            <input value={javaPath} onChange={(e) => setJavaPath(e.target.value)} placeholder="java" />
          </label>
        </section>

        <label className="eula-box">
          <input type="checkbox" checked={eula} onChange={(e) => setEula(e.target.checked)} />
          <span>
            <strong>accept the minecraft eula</strong>
            <small>
              <a href="https://www.minecraft.net/en-us/eula" target="_blank" rel="noreferrer">
                eula <ExternalLink size={11} />
              </a>
            </small>
          </span>
        </label>

        {error && <div className="form-error">{error}</div>}

        <button className="btn btn-primary" type="submit" disabled={busy || !name || noRoom}>
          {busy ? "creating..." : "create server"} {!busy && <ArrowRight size={15} />}
        </button>
      </form>
    </div>
  );
}
