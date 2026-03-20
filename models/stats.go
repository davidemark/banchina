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

type StatsResult struct {
	Rows        []StatRow
	BaseTotals  []BaseTotal
	GrandMoor   int
	GrandUnmoor int
}

func GetStats(year, month int, vesselType string) (*StatsResult, error) {
	query := `
		SELECT
			-- usa l'ormeggiatore della entry se presente, altrimenti quello della corsa
			COALESCE(ue.full_name, uc.full_name, 'Sconosciuto') AS user_name,
			b.name  AS base_name,
			sst.name AS type_name,
			COALESCE(SUM(ce.moorings), 0) AS moorings
		FROM crossing_entries ce
		JOIN crossings c             ON c.id   = ce.crossing_id
		JOIN service_sheets ss       ON ss.id  = c.sheet_id
		JOIN bases b                 ON b.id   = ss.base_id
		JOIN service_sheet_types sst ON sst.id = ss.type_id
		LEFT JOIN users uc           ON uc.id  = c.user_id
		LEFT JOIN users ue           ON ue.id  = ce.user_id
		LEFT JOIN vessels v          ON v.id   = ce.vessel_id
		WHERE ce.confirmed = 1
	`
	args := []interface{}{}

	if year != 0 {
		query += ` AND ss.year = ?`
		args = append(args, year)
	}
	if month != 0 {
		query += ` AND ss.month = ?`
		args = append(args, month)
	}
	if vesselType != "" {
		query += ` AND v.type = ?`
		args = append(args, vesselType)
	}

	query += ` GROUP BY COALESCE(ue.id, uc.id), ss.base_id, ss.type_id
	           ORDER BY user_name, b.name`

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	userMap := map[string]*StatRow{}
	userOrder := []string{}
	baseMap := map[string]*BaseTotal{}
	baseOrder := []string{}
	grandMoor := 0

	for rows.Next() {
		var fullName, baseName, typeName string
		var moorings int
		if err := rows.Scan(&fullName, &baseName, &typeName, &moorings); err != nil {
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

	result := &StatsResult{
		GrandMoor:   grandMoor,
		GrandUnmoor: grandMoor,
	}
	for _, name := range userOrder {
		result.Rows = append(result.Rows, *userMap[name])
	}
	for _, name := range baseOrder {
		result.BaseTotals = append(result.BaseTotals, *baseMap[name])
	}
	return result, nil
}
