package db

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init() {
	var err error
	DB, err = sql.Open("sqlite", "banchina.db")
	if err != nil {
		log.Fatal(err)
	}
	err = DB.Ping()
	if err != nil {
		log.Fatal(err)
	}

	// Split PRAGMAs into separate Exec calls
	if _, err = DB.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		log.Fatal(err)
	}
	if _, err = DB.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		log.Fatal(err)
	}

	createTables()
	seedSheetTypes()
	createAdmin()
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS bases (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			username        TEXT NOT NULL UNIQUE,
			password_hash   TEXT NOT NULL,
			full_name       TEXT,
			role            TEXT NOT NULL,
			active          BOOLEAN DEFAULT 1,
			default_base_id INTEGER REFERENCES bases(id)
		)`,
		`CREATE TABLE IF NOT EXISTS vessels (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			type TEXT NOT NULL CHECK(type IN ('veloce','nave','mini_crociera','nave_cisterna'))
		)`,
		`CREATE TABLE IF NOT EXISTS service_sheet_types (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS service_sheets (
			id       INTEGER PRIMARY KEY AUTOINCREMENT,
			base_id  INTEGER NOT NULL REFERENCES bases(id),
			type_id  INTEGER NOT NULL REFERENCES service_sheet_types(id),
			year     INTEGER NOT NULL,
			month    INTEGER NOT NULL,
			UNIQUE(base_id, type_id, year, month)
		)`,
		`CREATE TABLE IF NOT EXISTS crossings (
			id                INTEGER PRIMARY KEY AUTOINCREMENT,
			sheet_id          INTEGER NOT NULL REFERENCES service_sheets(id),
			arrival_time      TEXT NOT NULL,
			departure_time    TEXT NOT NULL,
			default_vessel_id INTEGER REFERENCES vessels(id),
			user_id           INTEGER REFERENCES users(id),
			mon BOOLEAN DEFAULT 1,
			tue BOOLEAN DEFAULT 1,
			wed BOOLEAN DEFAULT 1,
			thu BOOLEAN DEFAULT 1,
			fri BOOLEAN DEFAULT 1,
			sat BOOLEAN DEFAULT 1,
			sun BOOLEAN DEFAULT 1,
			UNIQUE(sheet_id, arrival_time)
		)`,
		`CREATE TABLE IF NOT EXISTS crossing_entries (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			crossing_id INTEGER NOT NULL REFERENCES crossings(id),
			date        TEXT NOT NULL,
			vessel_id   INTEGER REFERENCES vessels(id),
			moorings    INTEGER DEFAULT 0,
			notes       TEXT,
			confirmed   BOOLEAN DEFAULT 0,
			late_flag   BOOLEAN DEFAULT 0,
			UNIQUE(crossing_id, date)
		)`,
	}
	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatal(err)
		}
	}
}

func seedSheetTypes() {
	types := []string{
		"Mezzi veloci statali",
		"Mezzi veloci regionali",
		"Navi cisterna",
		"Mini crociere",
		"Navi",
	}
	for _, t := range types {
		DB.Exec(`INSERT OR IGNORE INTO service_sheet_types (name) VALUES (?)`, t)
	}
}

func createAdmin() {
	var count int
	err := DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	if count > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(`
		INSERT INTO users (username, password_hash, full_name, role)
		VALUES (?, ?, ?, ?)
	`, "admin", string(hash), "Administrator", "admin")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Admin creato automaticamente — username: admin / password: admin")
}
