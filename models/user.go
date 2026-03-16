package models

import "banchina/db"

type User struct {
	ID            int
	Username      string
	PasswordHash  string
	FullName      string
	Role          string
	Active        bool
	DefaultBaseID *int
}

func GetUserByUsername(username string) (*User, error) {
	row := db.DB.QueryRow(`
		SELECT id, username, password_hash, full_name, role, active, default_base_id
		FROM users WHERE username = ?
	`, username)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FullName, &u.Role, &u.Active, &u.DefaultBaseID)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetAllUsers() ([]User, error) {
	rows, err := db.DB.Query(`
		SELECT id, username, full_name, role, active, default_base_id
		FROM users ORDER BY username
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.FullName, &u.Role, &u.Active, &u.DefaultBaseID); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func CreateUser(username, fullName, role, password string, defaultBaseID *int) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(`
		INSERT INTO users (username, password_hash, full_name, role, active, default_base_id)
		VALUES (?, ?, ?, ?, 1, ?)
	`, username, hash, fullName, role, defaultBaseID)
	return err
}

func UpdateUser(id int, username, fullName, role string, active bool, defaultBaseID *int) error {
	_, err := db.DB.Exec(`
		UPDATE users SET username = ?, full_name = ?, role = ?, active = ?, default_base_id = ?
		WHERE id = ?
	`, username, fullName, role, active, defaultBaseID, id)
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
