# minehelm

[![ci](https://github.com/2in6/minehelm/actions/workflows/ci.yml/badge.svg)](https://github.com/2in6/minehelm/actions/workflows/ci.yml)

> [!WARNING]
> **minehelm is vibecoded.** it was built with heavy ai assistance. review the
> code, keep backups of your worlds, and do not expose the panel to the
> internet. this is a hobby project, not a hosting company.

a local-first minecraft server panel for headless linux.

minehelm gives you one clean dashboard for java servers: create them, give them
ram, start and stop them, watch the console, browse files, and take backups.

## features

- dashboard for cpu, memory, disk, and server health
- server creation for paper, vanilla, fabric, purpur, forge, neoforge, and
  custom jars
- live console over websocket with command input
- full file manager with upload, download, rename, delete, zip, extract, and a
  text editor
- manual backups with restore
- per-server ram, port, java path, and network mode
- ram guard based on the host's physical memory
- live cpu and memory usage for each running server
- built-in modrinth browser for plugins and mods
- generated ui sounds with a mute toggle
- smooth animations with reduced-motion support
- no login. anyone who can open the panel can manage it.
- monochrome interface, no telemetry, no third-party assets

## network model

the panel listens on localhost and private home-network addresses. it does not
bind to public interfaces. if no private address exists, it falls back to
localhost.

minecraft servers can be set to home-network access or local-only. there is no
public internet mode.

**there is no login.** only run this on a network you trust. never port-forward
the panel port.

## quick start

requirements: linux amd64 or arm64, java 21+ for most modern servers.

```bash
git clone https://github.com/2in6/minehelm.git
cd minehelm
make build
./minehelm
```

open `http://localhost:8787`.

if the machine is headless, use a tunnel from your laptop:

```bash
ssh -L 8787:127.0.0.1:8787 you@your-server
```

then open `http://localhost:8787` on the laptop.

## development

```bash
make tidy
make web
make run
```

frontend dev server:

```bash
cd web
npm run dev
```

the vite dev server proxies `/api` to `127.0.0.1:8787`.

## data

everything lives in `~/.local/share/minehelm` by default. change it with
`MINEHELM_DATA`.

```text
minehelm.db
runtimes/
servers/<id>/server/
servers/<id>/backups/
servers/<id>/logs/
run/<id>.sock
```

## security

- binds only to localhost and private lan addresses
- no login by design
- file manager paths are jailed to each server directory
- no telemetry, no cdn fonts, no external assets
- run as a normal user, not root

see [security.md](SECURITY.md) and
[headless.md](docs/headless.md).

## roadmap

- rcon player controls
- scheduled tasks
- world map
- modpack import
- one-click jar updates
- crash detection and safe mode
- sandbox mode

## license

mit
