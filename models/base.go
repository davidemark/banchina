package models

import "banchina/db"

type Base struct {
	ID   int
	Name string
}

func GetAllBases() ([]Base, error) {
	rows, err := db.DB.Query(`SELECT id, name FROM bases ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bases []Base
	for rows.Next() {
		var b Base
		if err := rows.Scan(&b.ID, &b.Name); err != nil {
			return nil, err
		}
		bases = append(bases, b)
	}
	return bases, nil
}

func GetBaseByID(id int) (*Base, error) {
	row := db.DB.QueryRow(`SELECT id, name FROM bases WHERE id = ?`, id)
	var b Base
	if err := row.Scan(&b.ID, &b.Name); err != nil {
		return nil, err
	}
	return &b, nil
}

func CreateBase(name string) error {
	_, err := db.DB.Exec(`INSERT INTO bases (name) VALUES (?)`, name)
	return err
}

func UpdateBase(id int, name string) error {
	_, err := db.DB.Exec(`UPDATE bases SET name = ? WHERE id = ?`, name, id)
	return err
}

func DeleteBase(id int) error {
	_, err := db.DB.Exec(`DELETE FROM bases WHERE id = ?`, id)
	return err
}
