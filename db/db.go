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
	// Split CREATE TABLE statements into separate Exec calls
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS bases (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			username      TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			full_name     TEXT,
			role          TEXT NOT NULL,
			active        BOOLEAN DEFAULT 1
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS vessels (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			type TEXT NOT NULL CHECK(type IN ('Veloce','Nave','Mini Crociera','Nave Cisterna'))
		);
	`)
	if err != nil {
		log.Fatal(err)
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
