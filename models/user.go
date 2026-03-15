package models

import (
	"banchina/db"
)

type User struct {
	ID           int
	Username     string
	PasswordHash string
	FullName     string
	Role         string
	Active       bool
}

func GetUserByUsername(username string) (*User, error) {

	row := db.DB.QueryRow(`
	SELECT id, username, password_hash, full_name, role, active
	FROM users
	WHERE username = ?
	`, username)

	var u User

	err := row.Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.FullName,
		&u.Role,
		&u.Active,
	)

	if err != nil {
		return nil, err
	}

	return &u, nil
}

func GetAllUsers() ([]User, error) {

	rows, err := db.DB.Query(`
	SELECT username, full_name, role
	FROM users
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {

		var u User

		err := rows.Scan(
			&u.Username,
			&u.FullName,
			&u.Role,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}
