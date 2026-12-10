export type ThemeName = "dark" | "light";
export type AccentName = "emerald" | "amethyst" | "copper" | "redstone";
export type Density = "comfortable" | "compact";

export type Prefs = {
  theme?: ThemeName;
  accent?: AccentName;
  density?: Density;
};

export type User = {
  id: string;
  username: string;
  display_name: string;
  avatar: string;
  banner: string;
  prefs: string;
  created_at: number;
  disabled: boolean;
};

export type Status = {
  setup: boolean;
  signup: boolean;
  users: number;
  version: string;
  urls: string[];
  lan_ip: string;
  data_dir: string;
  java: string;
  server_now: number;
};

export type Server = {
  id: string;
  name: string;
  owner_id: string;
  provider: string;
  version: string;
  ram_mb: number;
  port: number;
  java_path: string;
  jar_file: string;
  startup_mode: string;
  script_file: string;
  network_mode: string;
  status: string;
  pid: number;
  auto_start: boolean;
  settings_json: string;
  created_at: number;
  updated_at: number;
  owner_name: string;
  owner_avatar: string;
  join_address: string;
};

export type Provider = {
  id: string;
  name: string;
  versions: string[];
  note?: string;
};

export type Audit = {
  id: number;
  user_id: string;
  username: string;
  action: string;
  target: string;
  detail: string;
  created_at: number;
};

export type Backup = {
  id: string;
  server_id: string;
  file: string;
  size: number;
  created_at: number;
};

export type FileEntry = {
  name: string;
  path: string;
  dir: boolean;
  size: number;
  mod_time: number;
  mode: string;
};

export type HostMetrics = {
  cpu: number;
  mem_used: number;
  mem_total: number;
  mem_pct: number;
  disk_used: number;
  disk_total: number;
  disk_pct: number;
  time: number;
};

export type ServerMetrics = {
  cpu: number;
  mem: number;
  running: boolean;
};

export type HostSettings = {
  signup_enabled: boolean;
  panel_name: string;
  urls: string[];
  lan_ip: string;
  data_dir: string;
  version: string;
};

export type ServerSettings = {
  jvm_args?: string;
};

export function prefsOf(user: User | null): Required<Prefs> {
  let raw: Prefs = {};
  try {
    raw = JSON.parse(user?.prefs || "{}") as Prefs;
  } catch {
    raw = {};
  }
  return {
    theme: raw.theme === "light" ? "light" : "dark",
    accent:
      raw.accent === "amethyst" || raw.accent === "copper" || raw.accent === "redstone"
        ? raw.accent
        : "emerald",
    density: raw.density === "compact" ? "compact" : "comfortable",
  };
}

export function serverSettingsOf(server: Server): ServerSettings {
  try {
    return JSON.parse(server.settings_json || "{}") as ServerSettings;
  } catch {
    return {};
  }
}
