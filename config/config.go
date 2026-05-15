package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramToken   string
	AdminUsername   string
	AdminPassword   string
	AdminFullName   string
	AdminTelegramID string
	DBPath          string
	Port            string
}

var App Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println("nessun .env trovato, uso variabili d'ambiente")
	}
	App = Config{
		TelegramToken:   strings.TrimSpace(os.Getenv("TELEGRAM_TOKEN")),
		AdminUsername:   strings.TrimSpace(os.Getenv("ADMIN_USERNAME")),
		AdminPassword:   strings.TrimSpace(os.Getenv("ADMIN_PASSWORD")),
		AdminFullName:   strings.TrimSpace(os.Getenv("ADMIN_FULLNAME")),
		AdminTelegramID: strings.TrimSpace(os.Getenv("ADMIN_TELEGRAM_ID")),
		DBPath:          strings.TrimSpace(os.Getenv("DB_PATH")),
		Port:            strings.TrimSpace(os.Getenv("PORT")),
	}
}
