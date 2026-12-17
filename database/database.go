package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/xuri/excelize/v2"
	_ "modernc.org/sqlite"
)

type StateInfo struct {
	Code string
	Name string
}

type TechOccupation struct {
	OccCode   string
	OccTitle  string
	OGroup    string
	TotEmp    string
	APct10    string
	APct25    string
	AMedian   string
	APct75    string
	APct90    string
	AMean     string
	MedianNum float64
}

type TechDreamEfficiency struct {
	StateCode            string
	StateName            string
	TargetYears          int
	DreamCostMillions    float64
	DreamCostDollars     float64
	FlatMedianYears      float64
	FlatCumuDollars      float64
	FlatYearSharePct     float64
	CurveCumuDollars     float64
	CurveYearSharePct    float64
	SeniorPayBoostAnnual float64
	SeniorToMedianRatio  float64
}

func OpenDataBase(dbfile string) *sql.DB {
	database, err := sql.Open("sqlite", dbfile)
	if err != nil {
		log.Fatal(err)
	}
	_, err = database.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatal(err)
	}
	return database
}

func OpenEmbeddedDatabase(embeddedBytes []byte) *sql.DB {
	tmpPath := filepath.Join(os.TempDir(), "embedded_american_dream_data.db")
	if err := os.WriteFile(tmpPath, embeddedBytes, 0600); err != nil {
		log.Fatal(err)
	}
	return OpenDataBase(tmpPath)
}

func SetupDatabase(database *sql.DB) {
	createTables(database)
	insertStates(database)
	insertSalary(database)
	insertRent(database)
	insertHomePrice(database)
	insertAmericanDreamCost(database)
}

func createTables(database *sql.DB) {
	states := `CREATE TABLE IF NOT EXISTS states (
		code TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE
	);`

	salaries := `CREATE TABLE IF NOT EXISTS salaries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		area TEXT,
		state_code TEXT NOT NULL,
		state_name TEXT,
		area_type TEXT,
		naics TEXT,
		naics_title TEXT,
		i_group TEXT,
		own_code TEXT,
		occ_code TEXT,
		occ_title TEXT,
		o_group TEXT,
		tot_emp TEXT,
		emp_prse TEXT,
		jobs_1000 TEXT,
		loc_quotient TEXT,
		pct_total TEXT,
		pct_rpt TEXT,
		h_mean TEXT,
		a_mean TEXT,
		mean_prse TEXT,
		h_pct10 TEXT,
		h_pct25 TEXT,
		h_median TEXT,
		h_pct75 TEXT,
		h_pct90 TEXT,
		a_pct10 TEXT,
		a_pct25 TEXT,
		a_median TEXT,
		a_pct75 TEXT,
		a_pct90 TEXT,
		annual TEXT,
		hourly TEXT,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	rents := `CREATE TABLE IF NOT EXISTS rents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		metro TEXT,
		period TEXT,
		rent TEXT,
		preceding_period TEXT,
		year_ago TEXT,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	homePrices := `CREATE TABLE IF NOT EXISTS home_prices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT,
		hpi_type TEXT,
		hpi_flavor TEXT,
		frequency TEXT,
		level TEXT,
		place_name TEXT,
		place_id TEXT,
		year TEXT,
		period TEXT,
		index_nsa TEXT,
		index_sa TEXT,
		rstderr TEXT,
		note TEXT,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	americanDreamCosts := `CREATE TABLE IF NOT EXISTS american_dream_costs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rank INTEGER,
		state_code TEXT NOT NULL UNIQUE,
		state_name TEXT NOT NULL,
		cost_text TEXT NOT NULL,
		cost_millions REAL NOT NULL,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	for _, s := range []string{states, salaries, rents, homePrices, americanDreamCosts} {
		if _, err := database.Exec(s); err != nil {
			log.Fatal(err)
		}
	}
}

func insertStates(database *sql.DB) {
	count := 0
	//allStates slice created with AI assistance
	allStates := [][]string{
		{"AL", "Alabama"}, {"AK", "Alaska"}, {"AZ", "Arizona"}, {"AR", "Arkansas"},
		{"CA", "California"}, {"CO", "Colorado"}, {"CT", "Connecticut"}, {"DE", "Delaware"},
		{"FL", "Florida"}, {"GA", "Georgia"}, {"HI", "Hawaii"}, {"ID", "Idaho"},
		{"IL", "Illinois"}, {"IN", "Indiana"}, {"IA", "Iowa"}, {"KS", "Kansas"},
		{"KY", "Kentucky"}, {"LA", "Louisiana"}, {"ME", "Maine"}, {"MD", "Maryland"},
		{"MA", "Massachusetts"}, {"MI", "Michigan"}, {"MN", "Minnesota"}, {"MS", "Mississippi"},
		{"MO", "Missouri"}, {"MT", "Montana"}, {"NE", "Nebraska"}, {"NV", "Nevada"},
		{"NH", "New Hampshire"}, {"NJ", "New Jersey"}, {"NM", "New Mexico"}, {"NY", "New York"},
		{"NC", "North Carolina"}, {"ND", "North Dakota"}, {"OH", "Ohio"}, {"OK", "Oklahoma"},
		{"OR", "Oregon"}, {"PA", "Pennsylvania"}, {"RI", "Rhode Island"}, {"SC", "South Carolina"},
		{"SD", "South Dakota"}, {"TN", "Tennessee"}, {"TX", "Texas"}, {"UT", "Utah"},
		{"VT", "Vermont"}, {"VA", "Virginia"}, {"WA", "Washington"}, {"WV", "West Virginia"},
		{"WI", "Wisconsin"}, {"WY", "Wyoming"}, {"DC", "Washington DC"}, {"PR", "Puerto Rico"},
		{"US", "Nationwide"},
	}

	for _, s := range allStates {
		if _, err := database.Exec("INSERT OR IGNORE INTO states (code, name) VALUES (?, ?)", s[0], s[1]); err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Println("Finished states:", count, "entries")
}

func insertSalary(database *sql.DB) {
	file, err := excelize.OpenFile("BLSsalaryDara2025.xlsx")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	allRows, err := file.GetRows("state_M2025_dl")
	if err != nil {
		log.Fatal(err)
	}

	validCodes := getValidStateCodes()
	count := 0
	for _, row := range allRows[1:] {
		if len(row) < 19 {
			continue
		}
		stateName := strings.TrimSpace(row[1])
		stateCode := strings.ToUpper(strings.TrimSpace(row[3]))
		if !validCodes[stateCode] {
			continue
		}

		//AI was used to fill in remaining tabs for each table
		area := getCol(row, 0)
		areaType := getCol(row, 2)
		naics := getCol(row, 4)
		naicsTitle := getCol(row, 5)
		iGroup := getCol(row, 6)
		ownCode := getCol(row, 7)
		occCode := getCol(row, 8)
		occTitle := getCol(row, 9)
		oGroup := getCol(row, 10)
		totEmp := getCol(row, 11)
		empPrse := getCol(row, 12)
		jobs1000 := getCol(row, 13)
		locQuotient := getCol(row, 14)
		pctTotal := getCol(row, 15)
		pctRpt := getCol(row, 16)
		hMean := getCol(row, 17)
		aMean := getCol(row, 18)
		meanPrse := getCol(row, 19)
		hPct10 := getCol(row, 20)
		hPct25 := getCol(row, 21)
		hMedian := getCol(row, 22)
		hPct75 := getCol(row, 23)
		hPct90 := getCol(row, 24)
		aPct10 := getCol(row, 25)
		aPct25 := getCol(row, 26)
		aMedian := getCol(row, 27)
		aPct75 := getCol(row, 28)
		aPct90 := getCol(row, 29)
		annual := getCol(row, 30)
		hourly := getCol(row, 31)

		if _, err := database.Exec(
			`INSERT INTO salaries (
				area, state_code, state_name, area_type, naics, naics_title, i_group, own_code,
				occ_code, occ_title, o_group, tot_emp, emp_prse, jobs_1000, loc_quotient,
				pct_total, pct_rpt, h_mean, a_mean, mean_prse, h_pct10, h_pct25, h_median,
				h_pct75, h_pct90, a_pct10, a_pct25, a_median, a_pct75, a_pct90, annual, hourly
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			area, stateCode, stateName, areaType, naics, naicsTitle, iGroup, ownCode,
			occCode, occTitle, oGroup, totEmp, empPrse, jobs1000, locQuotient,
			pctTotal, pctRpt, hMean, aMean, meanPrse, hPct10, hPct25, hMedian,
			hPct75, hPct90, aPct10, aPct25, aMedian, aPct75, aPct90, annual, hourly,
		); err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Println("Finished salaries:", count, "entries")
}

func insertRent(database *sql.DB) {
	file, err := excelize.OpenFile("RentPer10SquareFt2026.xlsx")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	allRows, err := file.GetRows("RentPerSquareFootAug2026")
	if err != nil {
		log.Fatal(err)
	}

	validCodes := getValidStateCodes()
	count := 0
	for _, row := range allRows[2:] {
		if len(row) < 3 {
			continue
		}
		metro := getCol(row, 0)
		period := getCol(row, 1)
		rent := getCol(row, 2)
		precedingPeriod := getCol(row, 3)
		yearAgo := getCol(row, 4)

		stateCode := ""
		if index := strings.LastIndex(metro, ","); index != -1 {
			candidate := strings.ToUpper(strings.TrimSpace(metro[index+1:]))
			if validCodes[candidate] {
				stateCode = candidate
			}
		}
		if !validCodes[stateCode] {
			continue
		}

		if _, err := database.Exec(
			"INSERT INTO rents (state_code, metro, period, rent, preceding_period, year_ago) VALUES (?, ?, ?, ?, ?, ?)",
			stateCode, metro, period, rent, precedingPeriod, yearAgo,
		); err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Println("Finished rents:", count, "entries")
}

func insertHomePrice(database *sql.DB) {
	file, err := excelize.OpenFile("homepriceindex.xlsx")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	allRows, err := file.Rows("hpi_master")
	if err != nil {
		log.Fatal(err)
	}
	defer allRows.Close()

	validCodes := getValidStateCodes()
	nameToCode := getStateNameToCode()
	//AI assist: Use rowNum and allRows.Next() instead of file.GetRows() to save memory and not load 200,000 rows at once
	rowNum := 0
	count := 0
	for allRows.Next() {
		rowNum++
		row, err := allRows.Columns()
		if err != nil || rowNum == 1 || len(row) < 9 {
			continue
		}

		hpiType := getCol(row, 0)
		hpiFlavor := getCol(row, 1)
		frequency := getCol(row, 2)
		level := getCol(row, 3)
		placeName := getCol(row, 4)
		placeID := getCol(row, 5)
		year := getCol(row, 6)
		period := getCol(row, 7)
		indexNSA := getCol(row, 8)
		indexSA := getCol(row, 9)
		rstderr := getCol(row, 10)
		note := getCol(row, 11)

		lowSet := strings.ToLower(placeName)
		var stateCode any
		if lowSet == "united states" {
			stateCode = "US"
		} else if code, ok := nameToCode[lowSet]; ok {
			stateCode = code
		} else if index := strings.LastIndex(placeName, ","); index != -1 {
			suffix := strings.ToUpper(strings.TrimSpace(placeName[index+1:]))
			firstPart := strings.Fields(strings.Split(suffix, "-")[0])
			if len(firstPart) > 0 && validCodes[firstPart[0]] {
				stateCode = firstPart[0]
			}
		}

		if _, err := database.Exec(
			`INSERT INTO home_prices (
				state_code, hpi_type, hpi_flavor, frequency, level, place_name,
				place_id, year, period, index_nsa, index_sa, rstderr, note
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			stateCode, hpiType, hpiFlavor, frequency, level, placeName,
			placeID, year, period, indexNSA, indexSA, rstderr, note,
		); err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Println("Finished home_prices:", count, "entries")
}

func insertAmericanDreamCost(database *sql.DB) {
	file, err := excelize.OpenFile("AmericanDreamCost.xlsx")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	allRows, err := file.GetRows("Sheet1")
	if err != nil {
		log.Fatal(err)
	}

	nameToCode := getStateNameToCode()
	count := 0
	for _, row := range allRows[1:] {
		if len(row) < 3 {
			continue
		}
		rank, _ := strconv.Atoi(getCol(row, 0))
		stateName := getCol(row, 1)
		costText := getCol(row, 2)

		cleanName := strings.ToLower(strings.ReplaceAll(stateName, ",", ""))
		cleanName = strings.Join(strings.Fields(cleanName), " ")
		stateCode, ok := nameToCode[cleanName]
		if !ok {
			continue
		}

		numStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(costText, "$"), "M"))
		costMillions, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			continue
		}

		if _, err := database.Exec(
			"INSERT OR REPLACE INTO american_dream_costs (rank, state_code, state_name, cost_text, cost_millions) VALUES (?, ?, ?, ?, ?)",
			rank, stateCode, stateName, costText, costMillions,
		); err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Println("Finished american_dream_costs:", count, "entries")
}

func getCol(row []string, index int) string {
	if index < len(row) {
		return strings.TrimSpace(row[index])
	}
	return ""
}

func GetAllStates(database *sql.DB) ([]StateInfo, error) {
	rows, err := database.Query(`
		SELECT DISTINCT s.code, s.name
		FROM states s
		INNER JOIN salaries sal ON sal.state_code = s.code
		WHERE s.code NOT IN ('US', 'PR')
		ORDER BY s.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []StateInfo
	for rows.Next() {
		var st StateInfo
		if err := rows.Scan(&st.Code, &st.Name); err != nil {
			return nil, err
		}
		result = append(result, st)
	}
	return result, rows.Err()
}

func GetTechOccupationsByState(database *sql.DB, stateCode string) ([]TechOccupation, error) {
	rows, err := database.Query(`
		SELECT occ_code, occ_title, o_group, tot_emp, a_pct10, a_pct25, a_median, a_pct75, a_pct90, a_mean
		FROM salaries
		WHERE state_code = ? AND occ_code LIKE '15-%'
		ORDER BY occ_code ASC
	`, stateCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []TechOccupation
	for rows.Next() {
		var t TechOccupation
		if err := rows.Scan(
			&t.OccCode, &t.OccTitle, &t.OGroup, &t.TotEmp,
			&t.APct10, &t.APct25, &t.AMedian, &t.APct75, &t.APct90, &t.AMean,
		); err != nil {
			return nil, err
		}
		t.MedianNum = ParseDollarAmount(t.AMedian)
		list = append(list, t)
	}
	return list, rows.Err()
}

func GetAmericanDreamCost(database *sql.DB, stateCode string) (float64, string, int, error) {
	var costMillions float64
	var costText string
	var rank int
	err := database.QueryRow(
		"SELECT cost_millions, cost_text, rank FROM american_dream_costs WHERE state_code = ?",
		stateCode,
	).Scan(&costMillions, &costText, &rank)
	return costMillions, costText, rank, err
}

func CurveCumulativeEarnings(occ TechOccupation, years int) (float64, bool) {
	if years <= 0 {
		return 0, true
	}
	p10 := ParseDollarAmount(occ.APct10)
	p25 := ParseDollarAmount(occ.APct25)
	med := ParseDollarAmount(occ.AMedian)
	p75 := ParseDollarAmount(occ.APct75)
	if p10 <= 0 || p25 <= 0 || med <= 0 || p75 <= 0 {
		return 0, false
	}

	total := 0.0
	for y := 1; y <= years; y++ {
		switch {
		case y <= 2:
			total += p10
		case y <= 9:
			total += p25
		case y <= 20:
			total += med
		default:
			total += p75
		}
	}
	return total, true
}

func GetTechDreamEfficiency(database *sql.DB, stateCode string, occ TechOccupation, targetYears int) (TechDreamEfficiency, error) {
	var out TechDreamEfficiency
	out.StateCode = stateCode
	out.TargetYears = targetYears

	_ = database.QueryRow("SELECT name FROM states WHERE code = ?", stateCode).Scan(&out.StateName)
	err := database.QueryRow(
		"SELECT cost_millions FROM american_dream_costs WHERE state_code = ?",
		stateCode,
	).Scan(&out.DreamCostMillions)
	if err != nil {
		return out, err
	}

	out.DreamCostDollars = out.DreamCostMillions * 1_000_000.0
	p75 := ParseDollarAmount(occ.APct75)

	if occ.MedianNum > 0 && out.DreamCostDollars > 0 {
		out.FlatMedianYears = out.DreamCostDollars / occ.MedianNum
		out.FlatCumuDollars = float64(targetYears) * occ.MedianNum
		out.FlatYearSharePct = (out.FlatCumuDollars / out.DreamCostDollars) * 100.0

		if curveTotal, ok := CurveCumulativeEarnings(occ, targetYears); ok {
			out.CurveCumuDollars = curveTotal
			out.CurveYearSharePct = (curveTotal / out.DreamCostDollars) * 100.0
		}

		if p75 > 0 {
			out.SeniorPayBoostAnnual = p75 - occ.MedianNum
			out.SeniorToMedianRatio = p75 / occ.MedianNum
		}
	}

	return out, nil
}

func ParseDollarAmount(raw string) float64 {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, "$", "")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return -1
	}
	return val
}

// Below functions created with the help of AI, for easy access of valid state codes and conversion from name to code
func getValidStateCodes() map[string]bool {
	codes := []string{
		"AL", "AK", "AZ", "AR", "CA", "CO", "CT", "DE", "FL", "GA",
		"HI", "ID", "IL", "IN", "IA", "KS", "KY", "LA", "ME", "MD",
		"MA", "MI", "MN", "MS", "MO", "MT", "NE", "NV", "NH", "NJ",
		"NM", "NY", "NC", "ND", "OH", "OK", "OR", "PA", "RI", "SC",
		"SD", "TN", "TX", "UT", "VT", "VA", "WA", "WV", "WI", "WY",
		"DC", "PR", "US",
	}
	m := make(map[string]bool, len(codes))
	for _, c := range codes {
		m[c] = true
	}
	return m
}

func getStateNameToCode() map[string]string {
	return map[string]string{
		"alabama": "AL", "alaska": "AK", "arizona": "AZ", "arkansas": "AR",
		"california": "CA", "colorado": "CO", "connecticut": "CT", "delaware": "DE",
		"florida": "FL", "georgia": "GA", "hawaii": "HI", "idaho": "ID",
		"illinois": "IL", "indiana": "IN", "iowa": "IA", "kansas": "KS",
		"kentucky": "KY", "louisiana": "LA", "maine": "ME", "maryland": "MD",
		"massachusetts": "MA", "michigan": "MI", "minnesota": "MN", "mississippi": "MS",
		"missouri": "MO", "montana": "MT", "nebraska": "NE", "nevada": "NV",
		"new hampshire": "NH", "new jersey": "NJ", "new mexico": "NM", "new york": "NY",
		"north carolina": "NC", "north dakota": "ND", "ohio": "OH", "oklahoma": "OK",
		"oregon": "OR", "pennsylvania": "PA", "rhode island": "RI", "south carolina": "SC",
		"south dakota": "SD", "tennessee": "TN", "texas": "TX", "utah": "UT",
		"vermont": "VT", "virginia": "VA", "washington": "WA", "west virginia": "WV",
		"wisconsin": "WI", "wyoming": "WY",
		"washington dc": "DC", "district of columbia": "DC",
		"puerto rico": "PR",
		"nationwide":  "US", "nation wide": "US", "united states": "US",
	}
}
