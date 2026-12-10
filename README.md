# minehelm

[![ci](https://github.com/2in6/minehelm/actions/workflows/ci.yml/badge.svg)](https://github.com/2in6/minehelm/actions/workflows/ci.yml)

> [!WARNING]
> **minehelm is vibecoded.** it was built with heavy ai assistance. review the
> code, keep backups of your worlds, and do not expose the panel to the
> internet. this is a hobby project, not a hosting company.

a local-first minecraft server panel for headless linux.

minehelm gives you one clean dashboard for java servers: create them, give them
ram, start and stop them, watch the console, browse files, take backups, and
manage profiles. it is designed to run on a box in your house and stay there.

## features

- open signup with local accounts, avatars, banners, and personal themes
- everyone is equal: any account can manage servers and host settings
- dashboard for cpu, memory, disk, and server health
- server creation for paper, vanilla, fabric, purpur, forge, neoforge, and
  custom jars
- live console over websocket with command input
- full file manager with upload, download, rename, copy, delete, zip, extract,
  and a text editor
- manual and scheduled backups with restore
- per-server ram, port, java path, network mode, and startup settings
- audit log
- dark deepslate theme, light quartz theme, and four accents
- no telemetry, no analytics, no third-party assets

## network model

the panel listens on localhost and on private home-network addresses. it does
not bind to public interfaces. if no private address exists, it falls back to
localhost.

minecraft servers default to home-network access. exposing a game server to the
internet is a separate, explicit toggle.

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

the vite dev server proxies `/api` and `/api/ws` to `127.0.0.1:8787`.

## data

everything lives in `~/.local/share/minehelm` by default. change it with
`MINEHELM_DATA`.

```text
minehelm.db
config.yaml
runtimes/
users/<id>/avatar.jpg
users/<id>/banner.jpg
servers/<id>/server/
servers/<id>/backups/
servers/<id>/logs/
run/<id>.sock
```

## security

- bind only to loopback and private lan addresses
- session cookies are http-only and same-site
- passwords use argon2id
- file manager paths are jailed to each server directory
- no telemetry, no external avatars, no cdn fonts
- run as a normal user, not root

see [security.md](SECURITY.md) for the full model and
[headless.md](docs/headless.md) for ssh tunnel and systemd setup.

## account recovery

some account actions are terminal-only so nobody can lock everyone out from the
website:

```bash
minehelm user list
minehelm user reset-password <username>
minehelm user disable <username>
minehelm user enable <username>
minehelm user delete <username>
```

see [admin-cli.md](docs/admin-cli.md).

## roadmap

- rcon player controls
- schedules ui
- world map
- modpack import
- one-click jar updates
- crash detection and safe mode
- bubblewrap or container sandbox mode
- two-factor login
- mobile qr code

## license

mit
