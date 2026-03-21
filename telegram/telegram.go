package telegram

import (
	"banchina/config"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type message struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

func Send(chatIDs []string, text string) {
	if config.App.TelegramToken == "" {
		return
	}
	for _, chatID := range chatIDs {
		chatID = strings.TrimSpace(chatID)
		if chatID == "" {
			continue
		}
		go sendTo(chatID, text)
	}
}

func sendTo(chatID, text string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage",
		config.App.TelegramToken)

	body, _ := json.Marshal(message{
		ChatID:    chatID,
		Text:      text,
		ParseMode: "HTML",
	})

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("telegram sendTo error: %v", err)
		return
	}
	defer resp.Body.Close()
}
