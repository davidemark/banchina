package models

import "banchina/db"

type VesselType string

const (
	VesselVeloce       VesselType = "veloce"
	VesselNave         VesselType = "nave"
	VesselMiniCrociera VesselType = "mini_crociera"
	VesselCisterna     VesselType = "nave_cisterna"
)

var VesselTypes = []struct {
	Key   VesselType
	Label string
}{
	{VesselVeloce, "Veloce"},
	{VesselNave, "Nave"},
	{VesselMiniCrociera, "Mini Crociera"},
	{VesselCisterna, "Nave Cisterna"},
}

type Vessel struct {
	ID   int
	Name string
	Type VesselType
}

func GetAllVessels() ([]Vessel, error) {
	rows, err := db.DB.Query(`SELECT id, name, type FROM vessels ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var vessels []Vessel
	for rows.Next() {
		var v Vessel
		if err := rows.Scan(&v.ID, &v.Name, &v.Type); err != nil {
			return nil, err
		}
		vessels = append(vessels, v)
	}
	return vessels, nil
}

func GetVesselsByType(vesselType string) ([]Vessel, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, type FROM vessels
		WHERE type = ? ORDER BY name
	`, vesselType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var vessels []Vessel
	for rows.Next() {
		var v Vessel
		if err := rows.Scan(&v.ID, &v.Name, &v.Type); err != nil {
			return nil, err
		}
		vessels = append(vessels, v)
	}
	return vessels, nil
}

func GetVesselByID(id int) (*Vessel, error) {
	row := db.DB.QueryRow(`SELECT id, name, type FROM vessels WHERE id = ?`, id)
	var v Vessel
	if err := row.Scan(&v.ID, &v.Name, &v.Type); err != nil {
		return nil, err
	}
	return &v, nil
}

func CreateVessel(name string, vtype VesselType) error {
	_, err := db.DB.Exec(`INSERT INTO vessels (name, type) VALUES (?, ?)`, name, vtype)
	return err
}

func UpdateVessel(id int, name string, vtype VesselType) error {
	_, err := db.DB.Exec(`UPDATE vessels SET name = ?, type = ? WHERE id = ?`, name, vtype, id)
	return err
}

func DeleteVessel(id int) error {
	_, err := db.DB.Exec(`DELETE FROM vessels WHERE id = ?`, id)
	return err
}

func VesselTypeLabel(t VesselType) string {
	for _, vt := range VesselTypes {
		if vt.Key == t {
			return vt.Label
		}
	}
	return string(t)
}
