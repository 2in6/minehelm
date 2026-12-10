import type { Prefs } from "./types";

const accents: Record<NonNullable<Prefs["accent"]>, { main: string; soft: string; glow: string }> = {
  emerald: { main: "#3ddc97", soft: "rgba(61, 220, 151, 0.14)", glow: "rgba(61, 220, 151, 0.35)" },
  amethyst: { main: "#a78bfa", soft: "rgba(167, 139, 250, 0.15)", glow: "rgba(167, 139, 250, 0.36)" },
  copper: { main: "#f5a66b", soft: "rgba(245, 166, 107, 0.14)", glow: "rgba(245, 166, 107, 0.34)" },
  redstone: { main: "#ff6473", soft: "rgba(255, 100, 115, 0.14)", glow: "rgba(255, 100, 115, 0.34)" },
};

export function applyTheme(prefs: Required<Prefs>) {
  const root = document.documentElement;
  root.dataset.theme = prefs.theme;
  root.dataset.density = prefs.density;
  root.dataset.accent = prefs.accent;
  const accent = accents[prefs.accent] ?? accents.emerald;
  root.style.setProperty("--accent", accent.main);
  root.style.setProperty("--accent-soft", accent.soft);
  root.style.setProperty("--accent-glow", accent.glow);
  const meta = document.querySelector('meta[name="theme-color"]');
  if (meta) meta.setAttribute("content", prefs.theme === "light" ? "#f3f5f8" : "#0a0d12");
}

export const accentOptions = [
  { id: "emerald", label: "emerald" },
  { id: "amethyst", label: "amethyst" },
  { id: "copper", label: "copper" },
  { id: "redstone", label: "redstone" },
] as const;
