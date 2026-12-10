# headless linux

minehelm is a web panel. on a headless box you open it from your laptop.

## ssh tunnel

run this on your laptop, not the server:

```bash
ssh -L 8787:127.0.0.1:8787 you@your-server
```

leave that terminal open and visit `http://localhost:8787`.

the panel also listens on private home-network addresses. if you are on the same
network you can use those addresses directly. it never binds to a public
interface.

there is no login. only run minehelm on a network you trust.

## run as a service

create a dedicated user:

```bash
sudo useradd --system --create-home --shell /usr/sbin/nologin minehelm
```

put the binary in `/opt/minehelm/minehelm` and the unit in
`/etc/systemd/system/minehelm.service`, then:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now minehelm
```

logs:

```bash
journalctl -u minehelm -f
```

## data

default data directory:

```text
/home/minehelm/.local/share/minehelm
```

change it with `MINEHELM_DATA`.

## servers survive a panel restart

server processes are managed by a small supervisor process per server. the
unit uses `KillMode=process`, so restarting the panel does not kill them. use
the panel to stop a server cleanly before stopping the host.
