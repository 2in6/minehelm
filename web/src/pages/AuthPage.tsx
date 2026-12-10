import { FormEvent, useState } from "react";
import { ArrowRight, Check, Globe2, LockKeyhole, ShieldCheck, Sparkles } from "lucide-react";
import { apiPost } from "../lib/api";
import type { Status, User } from "../lib/types";
import { Logo } from "../components/Logo";

export function AuthPage({ status, onAuth }: { status: Status; onAuth: (user: User) => void }) {
  const [mode, setMode] = useState<"login" | "signup">(status.setup ? "signup" : "login");
  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const user =
        mode === "signup"
          ? await apiPost<User>("/api/auth/signup", {
              username,
              display_name: displayName,
              password,
            })
          : await apiPost<User>("/api/auth/login", { username, password });
      onAuth(user);
    } catch (err) {
      setError(err instanceof Error ? err.message : "something went wrong");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="auth-screen">
      <section className="auth-brand-panel">
        <div className="auth-grid" />
        <div className="auth-brand-top">
          <Logo />
          <span className="auth-version">v{status.version}</span>
        </div>
        <div className="auth-brand-copy">
          <span className="eyebrow">
            <Sparkles size={14} /> local-first minecraft
          </span>
          <h1>
            your worlds,
            <br />
            under one helm.
          </h1>
          <p>
            create servers, give them ram, watch the console, and keep every file in
            one calm place. runs on your linux box. stays on your network.
          </p>
          <div className="auth-feature-list">
            <span>
              <Check size={15} /> live console and file manager
            </span>
            <span>
              <Check size={15} /> one-click backups and restore
            </span>
            <span>
              <Check size={15} /> no cloud, no telemetry, no nonsense
            </span>
          </div>
        </div>
        <div className="auth-brand-footer">
          <span>
            <ShieldCheck size={15} /> local accounts
          </span>
          <span>
            <Globe2 size={15} /> home network only
          </span>
        </div>
      </section>

      <section className="auth-form-panel">
        <div className="auth-form-wrap">
          <div className="auth-form-heading">
            <span className="auth-lock">
              <LockKeyhole size={18} />
            </span>
            <h2>{status.setup ? "set up minehelm" : "welcome back"}</h2>
            <p>
              {status.setup
                ? "make the first account. after this, anyone on your home network can sign up."
                : "sign in to your local panel."}
            </p>
          </div>

          {!status.setup && status.signup && (
            <div className="segmented auth-segmented">
              <button className={mode === "login" ? "active" : ""} onClick={() => setMode("login")} type="button">
                sign in
              </button>
              <button className={mode === "signup" ? "active" : ""} onClick={() => setMode("signup")} type="button">
                create account
              </button>
            </div>
          )}

          <form className="auth-form" onSubmit={submit}>
            <label className="field">
              <span>username</span>
              <input
                autoFocus
                autoComplete="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="steve"
                minLength={3}
                maxLength={24}
                required
              />
            </label>
            {mode === "signup" && (
              <label className="field">
                <span>display name <em>optional</em></span>
                <input
                  autoComplete="nickname"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  placeholder="steve the builder"
                  maxLength={48}
                />
              </label>
            )}
            <label className="field">
              <span>password</span>
              <input
                type="password"
                autoComplete={mode === "signup" ? "new-password" : "current-password"}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="at least 10 characters"
                minLength={mode === "signup" ? 10 : 1}
                required
              />
            </label>
            {error && <div className="form-error">{error}</div>}
            <button className="btn btn-primary btn-lg btn-block" disabled={busy} type="submit">
              {busy ? "working..." : mode === "signup" ? "create account" : "sign in"}
              {!busy && <ArrowRight size={17} />}
            </button>
          </form>

          <div className="auth-note">
            <span className="status-dot" />
            panel is reachable on this machine and your home network. not the internet.
          </div>
        </div>
      </section>
    </div>
  );
}
