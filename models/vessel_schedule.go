package models

import "banchina/db"

type VesselSchedule struct {
	ID            int
	VesselID      int
	FromBaseID    int
	ToBaseID      int
	DepartureTime string
	ArrivalTime   string
	ValidFrom     string
	ValidUntil    string
	// join fields
	VesselName   string
	FromBaseName string
	ToBaseName   string
}

func GetAllVesselSchedules() ([]VesselSchedule, error) {
	rows, err := db.DB.Query(`
		SELECT vs.id, vs.vessel_id, vs.from_base_id, vs.to_base_id,
		       vs.departure_time, vs.arrival_time,
		       vs.valid_from, COALESCE(vs.valid_until, ''),
		       v.name, fb.name, tb.name
		FROM vessel_schedules vs
		JOIN vessels v  ON v.id  = vs.vessel_id
		JOIN bases fb   ON fb.id = vs.from_base_id
		JOIN bases tb   ON tb.id = vs.to_base_id
		ORDER BY vs.departure_time
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []VesselSchedule
	for rows.Next() {
		var s VesselSchedule
		if err := rows.Scan(
			&s.ID, &s.VesselID, &s.FromBaseID, &s.ToBaseID,
			&s.DepartureTime, &s.ArrivalTime,
			&s.ValidFrom, &s.ValidUntil,
			&s.VesselName, &s.FromBaseName, &s.ToBaseName,
		); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, nil
}

func GetActiveVesselSchedules(date string) ([]VesselSchedule, error) {
	rows, err := db.DB.Query(`
		SELECT vs.id, vs.vessel_id, vs.from_base_id, vs.to_base_id,
		       vs.departure_time, vs.arrival_time,
		       vs.valid_from, COALESCE(vs.valid_until, ''),
		       v.name, fb.name, tb.name
		FROM vessel_schedules vs
		JOIN vessels v  ON v.id  = vs.vessel_id
		JOIN bases fb   ON fb.id = vs.from_base_id
		JOIN bases tb   ON tb.id = vs.to_base_id
		WHERE vs.valid_from <= ?
		  AND (vs.valid_until IS NULL OR vs.valid_until >= ?)
		ORDER BY vs.departure_time
	`, date, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []VesselSchedule
	for rows.Next() {
		var s VesselSchedule
		if err := rows.Scan(
			&s.ID, &s.VesselID, &s.FromBaseID, &s.ToBaseID,
			&s.DepartureTime, &s.ArrivalTime,
			&s.ValidFrom, &s.ValidUntil,
			&s.VesselName, &s.FromBaseName, &s.ToBaseName,
		); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, nil
}

func CreateVesselSchedule(vesselID, fromBaseID, toBaseID int,
	departureTime, arrivalTime string) error {
	_, err := db.DB.Exec(`
		INSERT INTO vessel_schedules
		(vessel_id, from_base_id, to_base_id, departure_time, arrival_time)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, vesselID, fromBaseID, toBaseID, departureTime, arrivalTime)
	return err
}

func UpdateVesselSchedule(id, vesselID, fromBaseID, toBaseID int,
	departureTime, arrivalTime string) error {
	_, err := db.DB.Exec(`
		UPDATE vessel_schedules
		SET vessel_id = ?, from_base_id = ?, to_base_id = ?,
		    departure_time = ?, arrival_time = ?
		WHERE id = ?
	`, vesselID, fromBaseID, toBaseID, departureTime, arrivalTime, id)
	return err
}

func DeleteVesselSchedule(id int) error {
	_, err := db.DB.Exec(`DELETE FROM vessel_schedules WHERE id = ?`, id)
	return err
}
