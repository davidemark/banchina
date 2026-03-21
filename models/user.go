package models

import "banchina/db"

type User struct {
	ID             int
	Username       string
	PasswordHash   string
	FullName       string
	Role           string
	Active         bool
	TelegramChatID string
}

func GetUserByUsername(username string) (*User, error) {
	row := db.DB.QueryRow(`
		SELECT id, username, password_hash, full_name, role, active,
		       COALESCE(telegram_chat_id, '')
		FROM users WHERE username = ?
	`, username)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName,
		&u.Role, &u.Active, &u.TelegramChatID)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetAllUsers() ([]User, error) {
	rows, err := db.DB.Query(`
		SELECT id, username, full_name, role, active,
		       COALESCE(telegram_chat_id, '')
		FROM users ORDER BY username
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.FullName, &u.Role,
			&u.Active, &u.TelegramChatID); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func GetAdminChatIDs() ([]string, error) {
	rows, err := db.DB.Query(`
		SELECT telegram_chat_id FROM users
		WHERE role = 'admin'
		  AND active = 1
		  AND telegram_chat_id IS NOT NULL
		  AND telegram_chat_id != ''
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func CreateUser(username, fullName, role, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(`
		INSERT INTO users (username, password_hash, full_name, role, active)
		VALUES (?, ?, ?, ?, 1)
	`, username, hash, fullName, role)
	return err
}

func UpdateUser(id int, username, fullName, role string, active bool, telegramChatID string) error {
	var chatIDVal interface{}
	if telegramChatID != "" {
		chatIDVal = telegramChatID
	}
	_, err := db.DB.Exec(`
		UPDATE users
		SET username = ?, full_name = ?, role = ?, active = ?, telegram_chat_id = ?
		WHERE id = ?
	`, username, fullName, role, active, chatIDVal, id)
	return err
}

func UpdateUserPassword(id int, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id)
	return err
}

func DeleteUser(id int) error {
	_, err := db.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}
