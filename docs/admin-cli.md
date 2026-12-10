# terminal commands

some account things are intentionally terminal-only, so nobody can lock the
whole panel out from the website.

```bash
minehelm user list
minehelm user reset-password <username>
minehelm user disable <username>
minehelm user enable <username>
minehelm user delete <username>
```

`delete` asks you to type the username, then transfers that user's servers to
another account before removing the account. the only account cannot be deleted.

use the same `MINEHELM_DATA` as the service:

```bash
sudo -u minehelm MINEHELM_DATA=/home/minehelm/.local/share/minehelm minehelm user list
```
