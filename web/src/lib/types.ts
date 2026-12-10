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
  versions: string[] | null;
  note?: string;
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

export type Capacity = {
  total_mb: number;
  reserved_mb: number;
  allocated_mb: number;
  available_mb: number;
};

export type ModrinthHit = {
  project_id: string;
  slug: string;
  title: string;
  description: string;
  author: string;
  downloads: number;
  project_type: string;
};

export type InstalledMod = {
  name: string;
  size: number;
  mod_time: number;
};

export type ServerSettings = {
  jvm_args?: string;
};

export function serverSettingsOf(server: Server): ServerSettings {
  try {
    return JSON.parse(server.settings_json || "{}") as ServerSettings;
  } catch {
    return {};
  }
}
