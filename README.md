# thelinuxers-ssh

A tiny TUI served over SSH — `ssh ssh.thelinuxers.com` lands here.

Built with Go using [Wish](https://github.com/charmbracelet/wish) (SSH server middleware) and [Bubble Tea](https://github.com/charmbracelet/bubbletea) (TUI framework).

## Run locally

```sh
go mod tidy
go run .
# in another terminal
ssh -p 23234 localhost
```

A host key is generated at `.ssh/id_ed25519` on first run.

## Configuration

| Env var          | Default              | Notes                                    |
|------------------|----------------------|------------------------------------------|
| `TLX_SSH_HOST`   | `0.0.0.0`            | Bind address                             |
| `TLX_SSH_PORT`   | `23234`              | Listen port (use 22 in prod, behind nat) |
| `TLX_SSH_HOSTKEY`| `.ssh/id_ed25519`    | Host key path; generated if missing      |

## Deploying to `ssh.thelinuxers.com`

1. Point an `A`/`AAAA` record for `ssh.thelinuxers.com` at the server.
2. Build and run on the server. Two options:

### Option A — systemd

```sh
go build -o /usr/local/bin/thelinuxers-ssh .
useradd -r -d /var/lib/thelinuxers-ssh -m tlx
install -m 644 deploy/thelinuxers-ssh.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now thelinuxers-ssh
```

To answer on port 22 directly, either set `TLX_SSH_PORT=22` (the unit grants `CAP_NET_BIND_SERVICE`) **and** move the host's real `sshd` to a different port, or keep this on 23234 and add a redirect:

```sh
iptables -t nat -A PREROUTING -p tcp --dport 22 -d <pubip> -j REDIRECT --to-port 23234
```

(Better: keep sshd on 22 for admin, advertise `ssh -p 23234 ssh.thelinuxers.com`, and put a friendly note on the website.)

### Option B — Docker

```sh
docker build -t thelinuxers-ssh .
docker run -d --name tlx-ssh -p 23234:23234 -v tlx-ssh-keys:/app/.ssh thelinuxers-ssh
```

## Editing content

All page copy lives in `tui/content.go`. The menu order and titles live in `tui/model.go` (`pageOrder` and `page.title()`). Adding a page = add an enum value, append it to `pageOrder`, add its title, add a case in `pageContent`.

## Keybindings

| Key       | Action          |
|-----------|-----------------|
| ↑ / k     | previous tab    |
| ↓ / j     | next tab        |
| 1..7      | jump to tab     |
| ?         | help            |
| q / esc   | disconnect      |
