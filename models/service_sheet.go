package models

import (
	"banchina/db"
	"fmt"
	"time"
)

type ServiceSheetType struct {
	ID   int
	Name string
}

type ServiceSheet struct {
	ID       int
	BaseID   int
	TypeID   int
	Year     int
	Month    int
	BaseName string
	TypeName string
}

type Crossing struct {
	ID                int
	SheetID           int
	ArrivalTime       string
	DepartureTime     string
	DefaultVesselID   *int
	Mon, Tue, Wed     bool
	Thu, Fri, Sat     bool
	Sun               bool
	DefaultVesselName string
}

type CrossingEntry struct {
	ID           int
	CrossingID   int
	Date         string
	VesselID     *int
	UserID       *int
	Moorings     int
	Notes        string
	Confirmed    bool
	Cancelled    bool
	LateFlag     bool
	EarlyFlag    bool
	ConfirmedAt  string
	VesselName   string
	UserFullName string
}

type CellData struct {
	CrossingID        int
	Date              string
	Entry             *CrossingEntry
	IsLate            bool
	IsActive          bool
	DefaultVesselName string
	ArrivalTime       string
	DepartureTime     string
}

type SheetRow struct {
	Date    string
	DayNum  int
	Weekday string
	Cells   []CellData
}

func VesselTypeForSheet(sheetTypeName string) string {
	switch sheetTypeName {
	case "Mezzi veloci statali", "Mezzi veloci regionali":
		return "veloce"
	case "Nave servizio statale", "Nave servizio integrativo":
		return "nave"
	case "Mini crociere":
		return "mini_crociera"
	case "Navi cisterna":
		return "nave_cisterna"
	}
	return ""
}

func GetAllSheetTypes() ([]ServiceSheetType, error) {
	rows, err := db.DB.Query(`SELECT id, name FROM service_sheet_types ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var types []ServiceSheetType
	for rows.Next() {
		var t ServiceSheetType
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		types = append(types, t)
	}
	return types, nil
}

func GetAllSheets() ([]ServiceSheet, error) {
	rows, err := db.DB.Query(`
		SELECT ss.id, ss.base_id, ss.type_id, ss.year, ss.month,
		       b.name, sst.name
		FROM service_sheets ss
		JOIN bases b                 ON b.id   = ss.base_id
		JOIN service_sheet_types sst ON sst.id = ss.type_id
		ORDER BY ss.year DESC, ss.month DESC, b.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sheets []ServiceSheet
	for rows.Next() {
		var s ServiceSheet
		if err := rows.Scan(&s.ID, &s.BaseID, &s.TypeID, &s.Year, &s.Month,
			&s.BaseName, &s.TypeName); err != nil {
			return nil, err
		}
		sheets = append(sheets, s)
	}
	return sheets, nil
}

func GetSheetsByMonth(year, month int) ([]ServiceSheet, error) {
	rows, err := db.DB.Query(`
		SELECT ss.id, ss.base_id, ss.type_id, ss.year, ss.month,
		       b.name, sst.name
		FROM service_sheets ss
		JOIN bases b                 ON b.id   = ss.base_id
		JOIN service_sheet_types sst ON sst.id = ss.type_id
		WHERE ss.year = ? AND ss.month = ?
		ORDER BY b.name, sst.name
	`, year, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sheets []ServiceSheet
	for rows.Next() {
		var s ServiceSheet
		if err := rows.Scan(&s.ID, &s.BaseID, &s.TypeID, &s.Year, &s.Month,
			&s.BaseName, &s.TypeName); err != nil {
			return nil, err
		}
		sheets = append(sheets, s)
	}
	return sheets, nil
}

func GetSheetByID(id int) (*ServiceSheet, error) {
	row := db.DB.QueryRow(`
		SELECT ss.id, ss.base_id, ss.type_id, ss.year, ss.month,
		       b.name, sst.name
		FROM service_sheets ss
		JOIN bases b                 ON b.id   = ss.base_id
		JOIN service_sheet_types sst ON sst.id = ss.type_id
		WHERE ss.id = ?
	`, id)
	var s ServiceSheet
	if err := row.Scan(&s.ID, &s.BaseID, &s.TypeID, &s.Year, &s.Month,
		&s.BaseName, &s.TypeName); err != nil {
		return nil, err
	}
	return &s, nil
}

func CreateSheet(baseID, typeID, year, month int) (int64, error) {
	res, err := db.DB.Exec(`
		INSERT INTO service_sheets (base_id, type_id, year, month)
		VALUES (?, ?, ?, ?)
	`, baseID, typeID, year, month)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func DeleteSheet(id int) error {
	if _, err := db.DB.Exec(`
		DELETE FROM crossing_entries
		WHERE crossing_id IN (SELECT id FROM crossings WHERE sheet_id = ?)
	`, id); err != nil {
		return err
	}
	if _, err := db.DB.Exec(`DELETE FROM crossings WHERE sheet_id = ?`, id); err != nil {
		return err
	}
	_, err := db.DB.Exec(`DELETE FROM service_sheets WHERE id = ?`, id)
	return err
}

func GetCrossingsBySheet(sheetID int) ([]Crossing, error) {
	rows, err := db.DB.Query(`
		SELECT c.id, c.sheet_id, c.arrival_time, c.departure_time,
		       c.default_vessel_id,
		       c.mon, c.tue, c.wed, c.thu, c.fri, c.sat, c.sun,
		       COALESCE(v.name, '')
		FROM crossings c
		LEFT JOIN vessels v ON v.id = c.default_vessel_id
		WHERE c.sheet_id = ?
		ORDER BY c.arrival_time
	`, sheetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCrossings(rows)
}

func GetCrossingByID(id int) (*Crossing, error) {
	row := db.DB.QueryRow(`
		SELECT c.id, c.sheet_id, c.arrival_time, c.departure_time,
		       c.default_vessel_id,
		       c.mon, c.tue, c.wed, c.thu, c.fri, c.sat, c.sun,
		       COALESCE(v.name, '')
		FROM crossings c
		LEFT JOIN vessels v ON v.id = c.default_vessel_id
		WHERE c.id = ?
	`, id)
	var c Crossing
	err := row.Scan(
		&c.ID, &c.SheetID, &c.ArrivalTime, &c.DepartureTime,
		&c.DefaultVesselID,
		&c.Mon, &c.Tue, &c.Wed, &c.Thu, &c.Fri, &c.Sat, &c.Sun,
		&c.DefaultVesselName,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

type sqlRows interface {
	Next() bool
	Scan(...interface{}) error
	Close() error
}

func scanCrossings(rows sqlRows) ([]Crossing, error) {
	defer rows.Close()
	var crossings []Crossing
	for rows.Next() {
		var c Crossing
		if err := rows.Scan(
			&c.ID, &c.SheetID, &c.ArrivalTime, &c.DepartureTime,
			&c.DefaultVesselID,
			&c.Mon, &c.Tue, &c.Wed, &c.Thu, &c.Fri, &c.Sat, &c.Sun,
			&c.DefaultVesselName,
		); err != nil {
			return nil, err
		}
		crossings = append(crossings, c)
	}
	return crossings, nil
}

func CreateCrossing(sheetID int, arrivalTime, departureTime string,
	defaultVesselID *int,
	mon, tue, wed, thu, fri, sat, sun bool) error {
	_, err := db.DB.Exec(`
		INSERT INTO crossings
		(sheet_id, arrival_time, departure_time, default_vessel_id,
		 mon, tue, wed, thu, fri, sat, sun)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, sheetID, arrivalTime, departureTime, defaultVesselID,
		mon, tue, wed, thu, fri, sat, sun)
	return err
}

func CopyCrossingsToSheet(fromSheetID, toSheetID int) error {
	rows, err := db.DB.Query(`
		SELECT arrival_time, departure_time, default_vessel_id,
		       mon, tue, wed, thu, fri, sat, sun
		FROM crossings WHERE sheet_id = ?
		ORDER BY arrival_time
	`, fromSheetID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var arrivalTime, departureTime string
		var defaultVesselID *int
		var mon, tue, wed, thu, fri, sat, sun bool
		if err := rows.Scan(&arrivalTime, &departureTime, &defaultVesselID,
			&mon, &tue, &wed, &thu, &fri, &sat, &sun); err != nil {
			return err
		}
		if err := CreateCrossing(toSheetID, arrivalTime, departureTime,
			defaultVesselID, mon, tue, wed, thu, fri, sat, sun); err != nil {
			return err
		}
	}
	return nil
}

func DeleteCrossing(id int) error {
	if _, err := db.DB.Exec(`
		DELETE FROM crossing_entries WHERE crossing_id = ?
	`, id); err != nil {
		return err
	}
	_, err := db.DB.Exec(`DELETE FROM crossings WHERE id = ?`, id)
	return err
}

func GetEntriesForSheet(sheetID int) (map[string]*CrossingEntry, error) {
	rows, err := db.DB.Query(`
		SELECT ce.id, ce.crossing_id, ce.date,
		       ce.vessel_id, ce.user_id,
		       ce.moorings, COALESCE(ce.notes, ''),
		       ce.confirmed, ce.cancelled,
		       ce.late_flag, ce.early_flag,
		       COALESCE(ce.confirmed_at, ''),
		       COALESCE(v.name, ''),
		       COALESCE(u.full_name, '')
		FROM crossing_entries ce
		LEFT JOIN vessels v ON v.id = ce.vessel_id
		LEFT JOIN users   u ON u.id = ce.user_id
		WHERE ce.crossing_id IN (
			SELECT id FROM crossings WHERE sheet_id = ?
		)
	`, sheetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]*CrossingEntry)
	for rows.Next() {
		var e CrossingEntry
		if err := rows.Scan(
			&e.ID, &e.CrossingID, &e.Date,
			&e.VesselID, &e.UserID,
			&e.Moorings, &e.Notes,
			&e.Confirmed, &e.Cancelled,
			&e.LateFlag, &e.EarlyFlag,
			&e.ConfirmedAt,
			&e.VesselName,
			&e.UserFullName,
		); err != nil {
			return nil, err
		}
		key := fmt.Sprintf("%d_%s", e.CrossingID, e.Date)
		result[key] = &e
	}
	return result, nil
}

func UpsertEntry(crossingID int, date string, vesselID, userID *int,
	moorings int, notes string, confirmed, cancelled bool) error {
	confirmedAt := ""
	if confirmed {
		confirmedAt = time.Now().Format("15:04")
	}
	_, err := db.DB.Exec(`
		INSERT INTO crossing_entries
			(crossing_id, date, vessel_id, user_id, moorings, notes,
			 confirmed, cancelled, confirmed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(crossing_id, date) DO UPDATE SET
			vessel_id    = excluded.vessel_id,
			user_id      = excluded.user_id,
			moorings     = excluded.moorings,
			notes        = excluded.notes,
			confirmed    = excluded.confirmed,
			cancelled    = excluded.cancelled,
			confirmed_at = CASE
				WHEN excluded.confirmed = 1 AND confirmed_at IS NULL
				THEN excluded.confirmed_at
				ELSE confirmed_at
			END
	`, crossingID, date, vesselID, userID, moorings, notes,
		confirmed, cancelled, confirmedAt)
	return err
}

func AdminUpdateEntry(id int, vesselID, userID *int,
	moorings int, notes string, confirmed, cancelled bool) error {
	confirmedAt := ""
	if confirmed {
		confirmedAt = time.Now().Format("15:04")
	}
	_, err := db.DB.Exec(`
		UPDATE crossing_entries
		SET vessel_id    = ?,
		    user_id      = ?,
		    moorings     = ?,
		    notes        = ?,
		    confirmed    = ?,
		    cancelled    = ?,
		    confirmed_at = CASE
		        WHEN ? = 1 AND confirmed_at IS NULL
		        THEN ?
		        ELSE confirmed_at
		    END
		WHERE id = ?
	`, vesselID, userID, moorings, notes, confirmed, cancelled,
		confirmed, confirmedAt, id)
	return err
}

func SetLateFlag(crossingID int, date string) error {
	_, err := db.DB.Exec(`
		INSERT INTO crossing_entries (crossing_id, date, late_flag)
		VALUES (?, ?, 1)
		ON CONFLICT(crossing_id, date) DO UPDATE SET late_flag = 1
	`, crossingID, date)
	return err
}

func BuildSheetRows(sheet *ServiceSheet, crossings []Crossing,
	entries map[string]*CrossingEntry) []SheetRow {

	first := time.Date(sheet.Year, time.Month(sheet.Month), 1, 0, 0, 0, 0, time.UTC)
	daysInMonth := time.Date(sheet.Year, time.Month(sheet.Month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	now := time.Now()

	rows := make([]SheetRow, daysInMonth)
	for i := 0; i < daysInMonth; i++ {
		d := first.AddDate(0, 0, i)
		date := d.Format("2006-01-02")
		wd := d.Weekday()

		cells := make([]CellData, len(crossings))
		for j, c := range crossings {
			isActive := crossingActiveOnDay(c, wd)
			cell := CellData{
				CrossingID:        c.ID,
				Date:              date,
				IsActive:          isActive,
				DefaultVesselName: c.DefaultVesselName,
				ArrivalTime:       c.ArrivalTime,
				DepartureTime:     c.DepartureTime,
			}

			if isActive {
				key := fmt.Sprintf("%d_%s", c.ID, date)
				entry := entries[key]
				cell.Entry = entry

				if entry == nil || (!entry.Confirmed && !entry.Cancelled) {
					deadline := parseDatetime(date, c.DepartureTime).Add(time.Hour)
					if now.After(deadline) {
						cell.IsLate = true
						if entry == nil || !entry.LateFlag {
							go SetLateFlag(c.ID, date)
						}
					}
				}
			}
			cells[j] = cell
		}

		rows[i] = SheetRow{
			Date:    date,
			DayNum:  i + 1,
			Weekday: italianWeekdayShort(wd),
			Cells:   cells,
		}
	}
	return rows
}

func crossingActiveOnDay(c Crossing, wd time.Weekday) bool {
	switch wd {
	case time.Monday:
		return c.Mon
	case time.Tuesday:
		return c.Tue
	case time.Wednesday:
		return c.Wed
	case time.Thursday:
		return c.Thu
	case time.Friday:
		return c.Fri
	case time.Saturday:
		return c.Sat
	case time.Sunday:
		return c.Sun
	}
	return false
}

func parseDatetime(date, t string) time.Time {
	dt, _ := time.Parse("2006-01-02 15:04", date+" "+t)
	return dt
}

func italianWeekdayShort(d time.Weekday) string {
	m := map[time.Weekday]string{
		time.Monday:    "Lun",
		time.Tuesday:   "Mar",
		time.Wednesday: "Mer",
		time.Thursday:  "Gio",
		time.Friday:    "Ven",
		time.Saturday:  "Sab",
		time.Sunday:    "Dom",
	}
	return m[d]
}
