import { ChangeEvent, FormEvent, useRef, useState } from "react";
import {
  Camera,
  Check,
  Image as ImageIcon,
  LogOut,
  Moon,
  Palette,
  Rows3,
  Save,
  Sun,
  UserRound,
} from "lucide-react";
import { apiForm, apiPatch } from "../lib/api";
import type { User } from "../lib/types";
import { prefsOf } from "../lib/types";
import { accentOptions } from "../lib/theme";
import { useApp } from "../lib/context";
import { useToast } from "../components/Toast";
import { Avatar } from "../components/Avatar";
import { formatDate } from "../lib/format";

export function ProfilePage() {
  const { user, setUser, updatePrefs, logout } = useApp();
  const toast = useToast();
  const prefs = prefsOf(user);
  const [displayName, setDisplayName] = useState(user.display_name);
  const [busy, setBusy] = useState(false);
  const avatarInput = useRef<HTMLInputElement | null>(null);
  const bannerInput = useRef<HTMLInputElement | null>(null);

  async function saveName(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    try {
      const updated = await apiPatch<User>("/api/me", {
        display_name: displayName,
        prefs: user.prefs,
      });
      setUser(updated);
      toast.push("profile saved", "success");
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "could not save", "error");
    } finally {
      setBusy(false);
    }
  }

  async function upload(kind: "avatar" | "banner", e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    const form = new FormData();
    form.append("file", file);
    setBusy(true);
    try {
      const updated = await apiForm<User>(`/api/me/${kind}`, form);
      setUser(updated);
      toast.push(`${kind} updated`, "success");
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "upload failed", "error");
    } finally {
      setBusy(false);
      e.target.value = "";
    }
  }

  return (
    <div>
      <div className="profile-hero">
        <div
          className="profile-banner"
          style={
            user.banner
              ? { backgroundImage: `url(${user.banner})` }
              : { background: "linear-gradient(120deg, #122d26, #1c1638 55%, #341b20)" }
          }
        >
          <button className="banner-edit" onClick={() => bannerInput.current?.click()} disabled={busy}>
            <ImageIcon size={15} /> change banner
          </button>
          <input ref={bannerInput} type="file" accept="image/*" hidden onChange={(e) => upload("banner", e)} />
        </div>
        <div className="profile-hero-body">
          <div className="profile-avatar-wrap">
            <Avatar user={user} size={104} className="profile-avatar" />
            <button className="avatar-edit" onClick={() => avatarInput.current?.click()} disabled={busy} title="change avatar">
              <Camera size={15} />
            </button>
            <input ref={avatarInput} type="file" accept="image/*" hidden onChange={(e) => upload("avatar", e)} />
          </div>
          <div className="profile-identity">
            <h1>{user.display_name}</h1>
            <span>@{user.username}</span>
            <small>joined {formatDate(user.created_at)}</small>
          </div>
          <button className="btn btn-ghost btn-sm profile-logout" onClick={() => logout()}>
            <LogOut size={15} /> sign out
          </button>
        </div>
      </div>

      <div className="profile-grid">
        <form className="panel form-panel" onSubmit={saveName}>
          <div className="form-section-head">
            <span className="step-badge">
              <UserRound size={15} />
            </span>
            <div>
              <h2>identity</h2>
              <p>your username is permanent. the display name is yours to change.</p>
            </div>
          </div>
          <label className="field">
            <span>display name</span>
            <input value={displayName} onChange={(e) => setDisplayName(e.target.value)} maxLength={48} />
          </label>
          <label className="field">
            <span>username</span>
            <input value={user.username} disabled />
            <small className="field-hint">used to sign in. cannot be changed here.</small>
          </label>
          <button className="btn btn-primary" disabled={busy} type="submit">
            <Save size={15} /> {busy ? "saving..." : "save profile"}
          </button>
        </form>

        <section className="panel form-panel">
          <div className="form-section-head">
            <span className="step-badge">
              <Palette size={15} />
            </span>
            <div>
              <h2>look and feel</h2>
              <p>this only changes minehelm for your account.</p>
            </div>
          </div>

          <div className="theme-preview-row">
            <button className={`theme-preview ${prefs.theme === "dark" ? "selected" : ""}`} onClick={() => updatePrefs({ theme: "dark" })}>
              <span className="preview-dark">
                <span />
                <span />
                <span />
              </span>
              <span>
                <Moon size={14} /> deepslate
              </span>
            </button>
            <button className={`theme-preview ${prefs.theme === "light" ? "selected" : ""}`} onClick={() => updatePrefs({ theme: "light" })}>
              <span className="preview-light">
                <span />
                <span />
                <span />
              </span>
              <span>
                <Sun size={14} /> quartz
              </span>
            </button>
          </div>

          <div className="pref-block">
            <span className="pref-label">accent</span>
            <div className="swatch-row">
              {accentOptions.map((accent) => (
                <button
                  key={accent.id}
                  className={`swatch swatch-${accent.id} ${prefs.accent === accent.id ? "selected" : ""}`}
                  title={accent.label}
                  onClick={() => updatePrefs({ accent: accent.id })}
                >
                  {prefs.accent === accent.id && <Check size={13} />}
                </button>
              ))}
            </div>
          </div>

          <div className="pref-block">
            <span className="pref-label">density</span>
            <div className="segmented">
              <button className={prefs.density === "comfortable" ? "active" : ""} onClick={() => updatePrefs({ density: "comfortable" })}>
                <Rows3 size={14} /> comfortable
              </button>
              <button className={prefs.density === "compact" ? "active" : ""} onClick={() => updatePrefs({ density: "compact" })}>
                <Rows3 size={14} /> compact
              </button>
            </div>
          </div>

          <div className="panel-foot-note">
            <Palette size={14} /> preferences are saved to your local account.
          </div>
        </section>
      </div>
    </div>
  );
}
