# Banchina

Shift and service-sheet management for a mooring crew (*ormeggiatori*) that works across several bases and vessels. It replaces paper service sheets with a small, self-hosted web app.

**Status:** in use by a real crew and actively developed. The interface is in Italian.

## Why it exists

The crew used paper service sheets. Banchina keeps them in one database: admins build the sheets for each base and period, each crew member logs their own shifts, and the admins get the totals from the same data.

## What it does

- **Login and roles.** Two roles: `admin` and crew member. Passwords are stored as bcrypt hashes, sessions use cookies, and every route checks the role.
- **Service sheets** (*schede*). Admins create one sheet per base, sheet type and month, and add the runs (*corse*) to it. Runs can be copied from one sheet to another.
- **Shift entries** (*turni*). Each crew member opens the sheet and records, for each run, the date, the vessel, the number of moorings and notes. A run can also be marked as cancelled.
- **Telegram notifications.** When a run is confirmed, the admins receive a message in Telegram.
- **Statistics.** An admin page totals moorings and un-moorings per crew member, base and sheet type. Only confirmed, non-cancelled runs are counted.
- **Vessels, bases and users.** Admins create and edit vessels, bases and users, deactivate users and reset passwords.

## Stack

- **Go**, standard library `net/http` (no web framework) and `html/template` for server-rendered pages
- **HTMX** for partial page updates, so there is no frontend build step
- **SQLite** through `modernc.org/sqlite` (pure Go, no CGO)
- **bcrypt** (`golang.org/x/crypto`) for passwords, `godotenv` for configuration

## Architecture

- `main.go` registers all routes on one `ServeMux`, each wrapped in `RequireAuth` or `RequireAdmin`.
- `handlers/` reads the request and renders the templates. `templates/partials/` holds the fragments that HTMX swaps into a page.
- `models/` holds the SQL queries. `db/` opens SQLite, creates the schema and applies small schema changes at startup.
- `telegram/` sends messages through the Telegram Bot API in a background goroutine, so a slow send never blocks a request.
- `config/` reads the settings from environment variables or a `.env` file.

## Running locally

Requires Go 1.26 or newer.

```bash
cp .env.example .env   # set ADMIN_PASSWORD; leave TELEGRAM_TOKEN empty to turn notifications off
go run .
```

Open http://localhost:3000 and log in with `ADMIN_USERNAME`. The SQLite file is created at `DB_PATH` on the first start, and the admin account is created only if the database has no users yet. Without a `TELEGRAM_TOKEN`, the app runs with notifications disabled.

## Deployment

The app builds to a single binary. The server needs the binary, the `templates/` and `static/` folders and a `.env` file:

```bash
GOOS=linux GOARCH=amd64 go build -o banchina .
```

In production it runs as a systemd service (`EnvironmentFile` pointing at the `.env`, `Restart=always`). The database is backed up every night with `sqlite3 .backup`, and the server is reached over Tailscale.

## Limits

- The interface is in Italian only.
- If `ADMIN_PASSWORD` is not set, the first admin account gets the password `admin`. Set it before the first start.
- There are no automated tests yet.
- It is built for one server and one SQLite database. There is no multi-server setup.
- Telegram sends are best effort: a failed send is only written to the log.

## License

Copyright (c) 2026 Davide Mark Sardella. All rights reserved. See the LICENSE file.
