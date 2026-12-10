import { useEffect, useState } from "react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { LayoutDashboard, Menu, Plus, Search, Server, Volume2, VolumeX, X } from "lucide-react";
import { CommandPalette } from "./CommandPalette";
import { isSoundEnabled, setSoundEnabled } from "../lib/sound";

const nav = [
  { to: "/", label: "dashboard", icon: LayoutDashboard, end: true },
  { to: "/servers", label: "servers", icon: Server },
];

export function Layout() {
  const location = useLocation();
  const navigate = useNavigate();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [sound, setSound] = useState(isSoundEnabled());

  useEffect(() => {
    setSidebarOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPaletteOpen((v) => !v);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const title =
    location.pathname === "/"
      ? "dashboard"
      : location.pathname === "/servers/new"
        ? "new server"
        : location.pathname.startsWith("/servers/")
          ? "server"
          : "servers";

  return (
    <div className="app-shell">
      <div
        className={`sidebar-scrim ${sidebarOpen ? "visible" : ""}`}
        onClick={() => setSidebarOpen(false)}
      />
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <button className="icon-btn sidebar-close" onClick={() => setSidebarOpen(false)} aria-label="close menu">
          <X size={17} />
        </button>

        <nav className="nav">
          {nav.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) => `nav-item ${isActive ? "active" : ""}`}
              >
                <Icon size={16} />
                <span>{item.label}</span>
              </NavLink>
            );
          })}
        </nav>
      </aside>

      <main className="main">
        <header className="topbar">
          <div className="topbar-left">
            <button className="icon-btn mobile-menu" onClick={() => setSidebarOpen(true)} aria-label="open menu">
              <Menu size={18} />
            </button>
            <strong className="page-title">{title}</strong>
          </div>
          <div className="topbar-actions">
            <button
              className="icon-btn sound-toggle"
              title={sound ? "mute sounds" : "enable sounds"}
              onClick={() => {
                const next = !sound;
                setSound(next);
                setSoundEnabled(next);
              }}
            >
              {sound ? <Volume2 size={15} /> : <VolumeX size={15} />}
            </button>
            <button className="search-trigger" onClick={() => setPaletteOpen(true)}>
              <Search size={14} />
              <span>search</span>
              <kbd>ctrl k</kbd>
            </button>
            {location.pathname !== "/servers/new" && (
              <button className="btn btn-primary btn-sm topbar-create" onClick={() => navigate("/servers/new")}>
                <Plus size={14} /> add server
              </button>
            )}
          </div>
        </header>
        <div className="page-wrap">
          <div className="page-view" key={location.pathname}>
            <Outlet />
          </div>
        </div>
      </main>

      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  );
}
