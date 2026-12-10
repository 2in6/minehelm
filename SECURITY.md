# security

minehelm is a local hobby panel. it is not a public hosting control panel.

## network

- the panel listens on `127.0.0.1` and private home-network addresses only.
- it refuses to bind to `0.0.0.0` or a public address.
- minecraft server ports are separate. public game servers are opt-in.
- never port-forward the panel port.

## accounts

- local accounts, argon2id passwords, http-only same-site sessions.
- signups are open by default while the panel is local. turn them off in host
  settings when your crew is complete.
- account removal and password recovery are terminal-only by design.

## files

- file operations are jailed to each server folder.
- path traversal and symlink escapes are rejected.
- uploads and zip extraction have size limits.
- zip extraction rejects path traversal.

## reporting

this is a vibecoded hobby project. if you find a security issue, open a private
security advisory on github instead of a public issue.
