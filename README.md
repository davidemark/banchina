# Banchina Go
go mod init banchina
go get modernc.org/sqlite
go get golang.org/x/crypto/bcrypt
go get github.com/joho/godotenv
go install github.com/go-delve/delve/cmd/dlv@latest

go mod tidy
go run .
go build

non viene selezionato in automatico lo user loggato nel campo ormeggiatore della modale.
questo rompe tutto il resto

nelle statistiche oltre a ormeggi e disormeggi voglio aggiungere la colonna delle corse annullate

- anno e mese devono essere quelli correnti di default nella creazione scheda
- sabgato e domenica devono avere la stesso colore degi altri giorni. non mi interessa che siano weekend.


## How to deploy

### Compilo su linux
GOOS=linux GOARCH=amd64 go build -o banchina .

### Copio sul server
scp banchina user@server:/opt/banchina/
scp -r templates/ static/ user@server:/opt/banchina/
scp .env user@server:/opt/banchina/

### Sul server
mkdir -p /opt/banchina/data
cd /opt/banchina
./banchina

### Servizio systemd
sudo nano /etc/systemd/system/banchina.service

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

sudo systemctl daemon-reload
sudo systemctl enable banchina
sudo systemctl start banchina

## Script backup db
sudo nano /opt/banchina/backup.sh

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

sudo chmod +x /opt/banchina/backup.sh

## Crontab ogni notte alle 3
sudo crontab -e
0 3 * * * /opt/banchina/backup.sh

sudo dnf install sqlite -y