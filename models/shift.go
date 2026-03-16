package models

import (
	"banchina/db"
	"fmt"
	"time"
)

type SlotType string

const (
	SlotMattina    SlotType = "mattina"
	SlotPomeriggio SlotType = "pomeriggio"
	SlotNave       SlotType = "nave"
	SlotFerie      SlotType = "ferie"
)

type Shift struct {
	ID     int
	UserID int
	BaseID int
	Date   string
	Slot   SlotType
	// join fields
	UserFullName string
	BaseName     string
}

// ShiftDay raggruppa tutti gli slot di un utente in un giorno
type ShiftDay struct {
	User  User
	Base  Base
	Slots []SlotType
}

// GetShiftsByMonth restituisce tutti i turni del mese raggruppati per data e base
func GetShiftsByMonth(year, month int) (map[string]map[int][]Shift, error) {
	rows, err := db.DB.Query(`
		SELECT s.id, s.user_id, s.base_id, s.date, s.slot,
		       u.full_name, b.name
		FROM shifts s
		JOIN users u ON u.id = s.user_id
		JOIN bases b ON b.id = s.base_id
		WHERE strftime('%Y', s.date) = ?
		  AND strftime('%m', s.date) = ?
		ORDER BY s.date, s.base_id, s.slot
	`, fmt.Sprintf("%04d", year), fmt.Sprintf("%02d", month))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// result: date -> base_id -> []Shift
	result := make(map[string]map[int][]Shift)
	for rows.Next() {
		var s Shift
		if err := rows.Scan(&s.ID, &s.UserID, &s.BaseID, &s.Date, &s.Slot,
			&s.UserFullName, &s.BaseName); err != nil {
			return nil, err
		}
		if result[s.Date] == nil {
			result[s.Date] = make(map[int][]Shift)
		}
		result[s.Date][s.BaseID] = append(result[s.Date][s.BaseID], s)
	}
	return result, nil
}

// GetShiftsByUser restituisce i turni di un utente nel mese
func GetShiftsByUser(userID, year, month int) ([]Shift, error) {
	rows, err := db.DB.Query(`
		SELECT s.id, s.user_id, s.base_id, s.date, s.slot,
		       u.full_name, b.name
		FROM shifts s
		JOIN users u ON u.id = s.user_id
		JOIN bases b ON b.id = s.base_id
		WHERE s.user_id = ?
		  AND strftime('%Y', s.date) = ?
		  AND strftime('%m', s.date) = ?
		ORDER BY s.date, s.slot
	`, userID, fmt.Sprintf("%04d", year), fmt.Sprintf("%02d", month))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []Shift
	for rows.Next() {
		var s Shift
		if err := rows.Scan(&s.ID, &s.UserID, &s.BaseID, &s.Date, &s.Slot,
			&s.UserFullName, &s.BaseName); err != nil {
			return nil, err
		}
		shifts = append(shifts, s)
	}
	return shifts, nil
}

func CreateShift(userID, baseID int, date string, slot SlotType) error {
	_, err := db.DB.Exec(`
		INSERT INTO shifts (user_id, base_id, date, slot)
		VALUES (?, ?, ?, ?)
	`, userID, baseID, date, slot)
	return err
}

func UpdateShift(id, userID, baseID int, slot SlotType) error {
	_, err := db.DB.Exec(`
		UPDATE shifts SET user_id = ?, base_id = ?, slot = ? WHERE id = ?
	`, userID, baseID, slot, id)
	return err
}

func DeleteShift(id int) error {
	_, err := db.DB.Exec(`DELETE FROM shifts WHERE id = ?`, id)
	return err
}

func DeleteShiftsByMonth(year, month int) error {
	_, err := db.DB.Exec(`
		DELETE FROM shifts
		WHERE strftime('%Y', date) = ?
		  AND strftime('%m', date) = ?
	`, fmt.Sprintf("%04d", year), fmt.Sprintf("%02d", month))
	return err
}

// GenerateMonthlyShifts genera la rotazione automatica per il mese
func GenerateMonthlyShifts(year, month int) error {
	// carica tutti gli utenti attivi con la loro base di default
	rows, err := db.DB.Query(`
		SELECT id, full_name, default_base_id
		FROM users
		WHERE active = 1
		  AND role IN ('admin', 'user')
		  AND default_base_id IS NOT NULL
		ORDER BY default_base_id, id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type userEntry struct {
		ID     int
		Name   string
		BaseID int
	}

	// raggruppa per base
	byBase := make(map[int][]userEntry)
	for rows.Next() {
		var u userEntry
		if err := rows.Scan(&u.ID, &u.Name, &u.BaseID); err != nil {
			return err
		}
		byBase[u.BaseID] = append(byBase[u.BaseID], u)
	}

	// elimina turni esistenti del mese
	if err := DeleteShiftsByMonth(year, month); err != nil {
		return err
	}

	// genera i giorni del mese
	firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	daysInMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()

	// per ogni base, rotazione indipendente
	for baseID, users := range byBase {
		if len(users) < 2 {
			continue // serve almeno 2 ormeggiatori per base
		}

		// traccia chi ha fatto nave ieri (per vincolo no-nave-consecutiva)
		hadNaveYesterday := make(map[int]bool)

		for day := 0; day < daysInMonth; day++ {
			date := firstDay.AddDate(0, 0, day).Format("2006-01-02")

			// con 2 ormeggiatori: rotazione nave ogni giorno alternata
			// con 3+: il terzo fa mattina/pomeriggio senza nave quel giorno
			naveIdx := -1

			// trova chi può fare nave oggi (non l'ha fatto ieri)
			for i, u := range users {
				if !hadNaveYesterday[u.ID] {
					naveIdx = i
					break
				}
			}
			if naveIdx == -1 {
				naveIdx = 0 // fallback
			}

			newHadNave := make(map[int]bool)

			for i, u := range users {
				if i == naveIdx {
					// fa nave + mattina
					if err := CreateShift(u.ID, baseID, date, SlotNave); err != nil {
						return fmt.Errorf("nave %s user %d: %w", date, u.ID, err)
					}
					if err := CreateShift(u.ID, baseID, date, SlotMattina); err != nil {
						return fmt.Errorf("mattina %s user %d: %w", date, u.ID, err)
					}
					newHadNave[u.ID] = true
				} else if i == (naveIdx+1)%len(users) {
					// fa pomeriggio
					if err := CreateShift(u.ID, baseID, date, SlotPomeriggio); err != nil {
						return fmt.Errorf("pomeriggio %s user %d: %w", date, u.ID, err)
					}
				} else {
					// terzo ormeggiatore (se presente): mattina
					if err := CreateShift(u.ID, baseID, date, SlotMattina); err != nil {
						return fmt.Errorf("mattina extra %s user %d: %w", date, u.ID, err)
					}
				}
			}
			hadNaveYesterday = newHadNave
		}
	}
	return nil
}
