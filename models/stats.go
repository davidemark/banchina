package models

import "banchina/db"

type UserStat struct {
	UserFullName string
	BaseName     string
	TypeName     string
	Moorings     int
	Unmoorings   int
}

type StatRow struct {
	UserFullName string
	Stats        []UserStat
	TotalMoor    int
	TotalUnmoor  int
}

type BaseTotal struct {
	BaseName    string
	TotalMoor   int
	TotalUnmoor int
}

type SheetTypeTotal struct {
	TypeName    string
	TotalMoor   int
	TotalUnmoor int
}

type BaseSheetTypeTotal struct {
	BaseName    string
	TypeName    string
	TotalMoor   int
	TotalUnmoor int
}

type StatsResult struct {
	Rows                []StatRow
	SheetTypeTotals     []SheetTypeTotal
	BaseSheetTypeTotals []BaseSheetTypeTotal
	BaseTotals          []BaseTotal
	GrandMoor           int
	GrandUnmoor         int
}

func GetStats(year, month int, sheetTypeName string) (*StatsResult, error) {
	args := []interface{}{}
	where := `WHERE ce.confirmed = 1 AND ce.cancelled = 0`

	if year != 0 {
		where += ` AND ss.year = ?`
		args = append(args, year)
	}
	if month != 0 {
		where += ` AND ss.month = ?`
		args = append(args, month)
	}
	if sheetTypeName != "" {
		where += ` AND sst.name = ?`
		args = append(args, sheetTypeName)
	}

	baseJoin := `
		FROM crossing_entries ce
		JOIN crossings c             ON c.id   = ce.crossing_id
		JOIN service_sheets ss       ON ss.id  = c.sheet_id
		JOIN bases b                 ON b.id   = ss.base_id
		JOIN service_sheet_types sst ON sst.id = ss.type_id
		LEFT JOIN users u            ON u.id   = ce.user_id
	` + where

	// --- per utente ---
	userRows, err := db.DB.Query(`
		SELECT COALESCE(u.full_name, 'Sconosciuto') AS user_name,
		       b.name, sst.name,
		       COALESCE(SUM(ce.moorings), 0)
	`+baseJoin+`
		GROUP BY u.id, ss.base_id, ss.type_id
		ORDER BY user_name, b.name`, args...)
	if err != nil {
		return nil, err
	}
	defer userRows.Close()

	userMap := map[string]*StatRow{}
	userOrder := []string{}
	baseMap := map[string]*BaseTotal{}
	baseOrder := []string{}
	grandMoor := 0

	for userRows.Next() {
		var fullName, baseName, typeName string
		var moorings int
		if err := userRows.Scan(&fullName, &baseName, &typeName, &moorings); err != nil {
			return nil, err
		}
		if _, ok := userMap[fullName]; !ok {
			userMap[fullName] = &StatRow{UserFullName: fullName}
			userOrder = append(userOrder, fullName)
		}
		userMap[fullName].Stats = append(userMap[fullName].Stats, UserStat{
			UserFullName: fullName,
			BaseName:     baseName,
			TypeName:     typeName,
			Moorings:     moorings,
			Unmoorings:   moorings,
		})
		userMap[fullName].TotalMoor += moorings
		userMap[fullName].TotalUnmoor += moorings

		if _, ok := baseMap[baseName]; !ok {
			baseMap[baseName] = &BaseTotal{BaseName: baseName}
			baseOrder = append(baseOrder, baseName)
		}
		baseMap[baseName].TotalMoor += moorings
		baseMap[baseName].TotalUnmoor += moorings
		grandMoor += moorings
	}
	userRows.Close()

	// --- totale per tipo scheda (tutte le basi) ---
	stRows, err := db.DB.Query(`
		SELECT sst.name, COALESCE(SUM(ce.moorings), 0)
	`+baseJoin+`
		GROUP BY sst.id ORDER BY sst.name`, args...)
	if err != nil {
		return nil, err
	}
	defer stRows.Close()

	var sheetTypeTotals []SheetTypeTotal
	for stRows.Next() {
		var typeName string
		var moorings int
		if err := stRows.Scan(&typeName, &moorings); err != nil {
			return nil, err
		}
		sheetTypeTotals = append(sheetTypeTotals, SheetTypeTotal{
			TypeName:    typeName,
			TotalMoor:   moorings,
			TotalUnmoor: moorings,
		})
	}
	stRows.Close()

	// --- totale per base + tipo scheda ---
	bstRows, err := db.DB.Query(`
		SELECT b.name, sst.name, COALESCE(SUM(ce.moorings), 0)
	`+baseJoin+`
		GROUP BY ss.base_id, ss.type_id ORDER BY b.name, sst.name`, args...)
	if err != nil {
		return nil, err
	}
	defer bstRows.Close()

	var baseSheetTypeTotals []BaseSheetTypeTotal
	for bstRows.Next() {
		var baseName, typeName string
		var moorings int
		if err := bstRows.Scan(&baseName, &typeName, &moorings); err != nil {
			return nil, err
		}
		baseSheetTypeTotals = append(baseSheetTypeTotals, BaseSheetTypeTotal{
			BaseName:    baseName,
			TypeName:    typeName,
			TotalMoor:   moorings,
			TotalUnmoor: moorings,
		})
	}
	bstRows.Close()

	result := &StatsResult{
		GrandMoor:           grandMoor,
		GrandUnmoor:         grandMoor,
		SheetTypeTotals:     sheetTypeTotals,
		BaseSheetTypeTotals: baseSheetTypeTotals,
	}
	for _, name := range userOrder {
		result.Rows = append(result.Rows, *userMap[name])
	}
	for _, name := range baseOrder {
		result.BaseTotals = append(result.BaseTotals, *baseMap[name])
	}
	return result, nil
}
