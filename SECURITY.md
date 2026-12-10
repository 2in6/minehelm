# security

minehelm is a local hobby panel. it is not a public hosting control panel.

## network

- the panel listens on `127.0.0.1` and private home-network addresses only.
- it refuses to bind to a public address.
- it has no login. anyone on your home network can manage it.
- never port-forward the panel port.
- minecraft servers can be local-only or home-network only.

## files

- file operations are jailed to each server folder.
- path traversal and symlink escapes are rejected.
- uploads and zip extraction have size limits.
- zip extraction rejects path traversal.

## reporting

this is a vibecoded hobby project. if you find a security issue, open a private
security advisory on github instead of a public issue.
