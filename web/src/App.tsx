import { useEffect, useMemo, useState } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { apiGet, apiPatch, apiPost } from "./lib/api";
import type { Prefs, Status, User } from "./lib/types";
import { prefsOf } from "./lib/types";
import { applyTheme } from "./lib/theme";
import { AppContext, type AppContextValue } from "./lib/context";
import { AuthPage } from "./pages/AuthPage";
import { Layout } from "./components/Layout";
import { DashboardPage } from "./pages/DashboardPage";
import { ServersPage } from "./pages/ServersPage";
import { CreateServerPage } from "./pages/CreateServerPage";
import { ServerDetailPage } from "./pages/ServerDetailPage";
import { PeoplePage } from "./pages/PeoplePage";
import { AuditPage } from "./pages/AuditPage";
import { SettingsPage } from "./pages/SettingsPage";
import { ProfilePage } from "./pages/ProfilePage";
import { Logo } from "./components/Logo";

export function App() {
  const [status, setStatus] = useState<Status | null>(null);
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const s = await apiGet<Status>("/api/status");
        if (!alive) return;
        setStatus(s);
        try {
          const u = await apiGet<User>("/api/me");
          if (alive) setUser(u);
        } catch {
          // not signed in yet
        }
      } catch (err) {
        if (alive) setError(err instanceof Error ? err.message : "could not reach the panel");
      } finally {
        if (alive) setLoading(false);
      }
    })();
    return () => {
      alive = false;
    };
  }, []);

  useEffect(() => {
    applyTheme(prefsOf(user));
  }, [user]);

  const context = useMemo<AppContextValue | null>(() => {
    if (!user || !status) return null;
    return {
      user,
      status,
      setUser: (next) => {
        setUser(next);
        applyTheme(prefsOf(next));
      },
      updatePrefs: async (patch: Partial<Prefs>) => {
        const merged = { ...prefsOf(user), ...patch };
        const updated = await apiPatch<User>("/api/me", {
          display_name: user.display_name,
          prefs: JSON.stringify(merged),
        });
        setUser(updated);
        applyTheme(prefsOf(updated));
      },
      logout: async () => {
        await apiPost<void>("/api/auth/logout");
        setUser(null);
      },
    };
  }, [user, status]);

  if (loading) {
    return (
      <div className="boot-screen">
        <div className="boot-mark">
          <Logo compact />
        </div>
        <span className="boot-line" />
        <p>opening the helm...</p>
      </div>
    );
  }

  if (error || !status) {
    return (
      <div className="boot-screen">
        <div className="boot-error">
          <h1>minehelm could not start</h1>
          <p>{error || "the panel did not answer."}</p>
          <button className="btn btn-primary" onClick={() => window.location.reload()}>
            try again
          </button>
        </div>
      </div>
    );
  }

  if (!user || !context) {
    return <AuthPage status={status} onAuth={setUser} />;
  }

  return (
    <AppContext.Provider value={context}>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<DashboardPage />} />
          <Route path="servers" element={<ServersPage />} />
          <Route path="servers/new" element={<CreateServerPage />} />
          <Route path="servers/:id" element={<ServerDetailPage />} />
          <Route path="people" element={<PeoplePage />} />
          <Route path="audit" element={<AuditPage />} />
          <Route path="settings" element={<SettingsPage />} />
          <Route path="profile" element={<ProfilePage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </AppContext.Provider>
  );
}
