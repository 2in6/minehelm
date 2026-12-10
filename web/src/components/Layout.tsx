import { useEffect, useState } from "react";
import { Link, NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import {
  ChevronRight,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  Plus,
  ScrollText,
  Search,
  Server,
  Settings,
  Sun,
  Users,
  X,
} from "lucide-react";
import { useApp } from "../lib/context";
import { Avatar } from "./Avatar";
import { Logo } from "./Logo";
import { CommandPalette } from "./CommandPalette";
import { prefsOf } from "../lib/types";

const nav = [
  { to: "/", label: "dashboard", icon: LayoutDashboard, end: true },
  { to: "/servers", label: "servers", icon: Server },
  { to: "/people", label: "people", icon: Users },
  { to: "/audit", label: "audit log", icon: ScrollText },
  { to: "/settings", label: "settings", icon: Settings },
];

export function Layout() {
  const { user, status, updatePrefs, logout } = useApp();
  const location = useLocation();
  const navigate = useNavigate();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const prefs = prefsOf(user);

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
          : location.pathname === "/people"
            ? "people"
            : location.pathname === "/audit"
              ? "audit log"
              : location.pathname === "/profile"
                ? "your profile"
                : location.pathname === "/settings"
                  ? "host settings"
                  : "minehelm";

  return (
    <div className="app-shell">
      <div
        className={`sidebar-scrim ${sidebarOpen ? "visible" : ""}`}
        onClick={() => setSidebarOpen(false)}
      />
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <div className="sidebar-head">
          <Link to="/" className="brand-link">
            <Logo />
          </Link>
          <button className="icon-btn sidebar-close" onClick={() => setSidebarOpen(false)} aria-label="close menu">
            <X size={18} />
          </button>
        </div>

        <button className="btn btn-primary sidebar-create" onClick={() => navigate("/servers/new")}>
          <Plus size={16} /> new server
        </button>

        <nav className="nav">
          <span className="nav-label">panel</span>
          {nav.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) => `nav-item ${isActive ? "active" : ""}`}
              >
                <Icon size={17} />
                <span>{item.label}</span>
                <ChevronRight size={14} className="nav-chevron" />
              </NavLink>
            );
          })}
        </nav>

        <div className="sidebar-spacer" />

        <div className="sidebar-status">
          <span className="status-dot" />
          <span>
            <strong>panel online</strong>
            <small>{status.lan_ip ? "home network + localhost" : "localhost only"}</small>
          </span>
        </div>

        <div className="sidebar-profile">
          <Link to="/profile" className="sidebar-user">
            <Avatar user={user} size={38} />
            <span>
              <strong>{user.display_name}</strong>
              <small>@{user.username}</small>
            </span>
          </Link>
          <div className="sidebar-profile-actions">
            <button
              className="icon-btn"
              title={prefs.theme === "dark" ? "switch to light" : "switch to dark"}
              onClick={() => updatePrefs({ theme: prefs.theme === "dark" ? "light" : "dark" })}
            >
              {prefs.theme === "dark" ? <Sun size={16} /> : <Moon size={16} />}
            </button>
            <button className="icon-btn" title="sign out" onClick={() => logout()}>
              <LogOut size={16} />
            </button>
          </div>
        </div>
      </aside>

      <main className="main">
        <header className="topbar">
          <div className="topbar-left">
            <button className="icon-btn mobile-menu" onClick={() => setSidebarOpen(true)} aria-label="open menu">
              <Menu size={19} />
            </button>
            <div className="topbar-crumb">
              <span>minehelm</span>
              <ChevronRight size={13} />
              <strong>{title}</strong>
            </div>
          </div>
          <div className="topbar-actions">
            <button className="search-trigger" onClick={() => setPaletteOpen(true)}>
              <Search size={15} />
              <span>search</span>
              <kbd>ctrl k</kbd>
            </button>
            <button className="btn btn-primary btn-sm topbar-create" onClick={() => navigate("/servers/new")}>
              <Plus size={15} /> add server
            </button>
          </div>
        </header>
        <div className="page-wrap">
          <Outlet />
        </div>
      </main>

      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  );
}
