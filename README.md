# Banchina

A shift and service-sheet management system for a mooring crew (*ormeggiatori*) operating across multiple bases and vessels — built to replace paper service sheets with a small self-hosted web app.

## What it does

- **Auth & roles** — cookie-session login with bcrypt-hashed passwords; two roles, `admin` and regular user, enforced via middleware on every route.
- **Service sheets** (*schede*) — admins create and manage service sheets per base/period, including individual crossings/runs (*corse*), copying a sheet forward, and deleting entries.
- **Crew shift entries** (*turni*) — each user opens their own sheet and logs their shift entries against it.
- **Vessels & bases** (*mezzi*, *basi*) — CRUD for the vessels and operating bases the schedule is built around.
- **Statistics** — an admin-only stats page aggregating moorings, un-moorings, and cancelled runs.
- **User management** — admins create/update/delete users and reset passwords.
- **Telegram notifications** — the app can push updates to a Telegram chat.

## Stack

- **Language:** Go
- **HTTP:** standard library `net/http` (no framework), `html/template` for server-rendered pages
- **Database:** SQLite (`modernc.org/sqlite`, pure Go, no CGO)
- **Auth:** bcrypt password hashing, cookie-based sessions
- **Config:** `godotenv`

## Getting started

```bash
go mod tidy
go run .
```

Build a binary:

```bash
go build
```

## Deployment

Cross-compile for a Linux server:

```bash
GOOS=linux GOARCH=amd64 go build -o banchina .
```

Copy the binary and assets over:

```bash
scp banchina user@server:/opt/banchina/
scp -r templates/ static/ user@server:/opt/banchina/
scp .env user@server:/opt/banchina/
```

On the server:

```bash
mkdir -p /opt/banchina/data
cd /opt/banchina
./banchina
```

### systemd service

```ini
[Unit]
Description=Banchina
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/banchina
EnvironmentFile=/opt/banchina/.env
ExecStart=/opt/banchina/banchina
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable banchina
sudo systemctl start banchina
```

### Automated backups

Nightly SQLite backup, keeping the last 30, via cron (`0 3 * * *`):

```bash
#!/bin/bash
BACKUP_DIR="/opt/banchina/backups"
DB_PATH="/opt/banchina/data/banchina.db"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="$BACKUP_DIR/banchina_$DATE.db"

mkdir -p "$BACKUP_DIR"
sqlite3 "$DB_PATH" ".backup '$BACKUP_FILE'"
gzip "$BACKUP_FILE"
ls -t "$BACKUP_DIR"/*.db.gz | tail -n +31 | xargs rm -f
echo "$(date): backup completato ${BACKUP_FILE}.gz" >> "$BACKUP_DIR/backup.log"
```

### Networking

The server is reached over [Tailscale](https://tailscale.com/):

```bash
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up --authkey=<your-authkey>
tailscale status
```
