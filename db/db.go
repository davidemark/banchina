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
			type TEXT NOT NULL CHECK(type IN ('Veloce','Nave','Mini Crociera','Nave Cisterna'))
		)`,
		`CREATE TABLE IF NOT EXISTS shifts (
			id      INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users(id),
			base_id INTEGER NOT NULL REFERENCES bases(id),
			date    TEXT NOT NULL,
			slot    TEXT NOT NULL CHECK(slot IN ('Mattina','Pomeriggio','Nave','Ferie')),
			UNIQUE(user_id, date, slot)
		)`,
		`CREATE TABLE IF NOT EXISTS vessel_schedules (
			id             INTEGER PRIMARY KEY AUTOINCREMENT,
			vessel_id      INTEGER NOT NULL REFERENCES vessels(id),
			from_base_id   INTEGER NOT NULL REFERENCES bases(id),
			to_base_id     INTEGER NOT NULL REFERENCES bases(id),
			departure_time TEXT NOT NULL,
			arrival_time   TEXT NOT NULL,
			valid_from     TEXT NOT NULL,
			valid_until    TEXT,
			CHECK(from_base_id != to_base_id)
		)`,
	}
	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatal(err)
		}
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
