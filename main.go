package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/xuri/excelize/v2"
)

func main() {
	myDatabase := OpenDataBase("./Data.db")
	defer myDatabase.Close()

	createTables(myDatabase)
	insertStates(myDatabase)
	insertSalary(myDatabase)
	insertRent(myDatabase)
	insertHomePrice(myDatabase)
}

func OpenDataBase(dbfile string) *sql.DB {
	database, err := sql.Open("sqlite3", dbfile)
	if err != nil {
		log.Fatal(err)
	}
	_, err = database.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatal(err)
	}
	return database
}

func createTables(database *sql.DB) {
	states := `CREATE TABLE IF NOT EXISTS states (
		code TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE
	);`

	salaries := `CREATE TABLE IF NOT EXISTS salaries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		state_name TEXT,
		a_mean TEXT,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	rents := `CREATE TABLE IF NOT EXISTS rents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		metro TEXT,
		period TEXT,
		rent TEXT,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	homePrices := `CREATE TABLE IF NOT EXISTS home_prices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT,
		place_name TEXT,
		year TEXT,
		period TEXT,
		index_nsa TEXT,
		index_sa TEXT,
		FOREIGN KEY (state_code) REFERENCES states(code)
	);`

	for _, s := range []string{states, salaries, rents, homePrices} {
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
		aMean := strings.TrimSpace(row[18])

		if _, err := database.Exec(
			"INSERT INTO salaries (state_code, state_name, a_mean) VALUES (?, ?, ?)",
			stateCode, stateName, aMean,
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
		metro := strings.TrimSpace(row[0])
		period := strings.TrimSpace(row[1])
		rent := strings.TrimSpace(row[2])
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
			"INSERT INTO rents (state_code, metro, period, rent) VALUES (?, ?, ?, ?)",
			stateCode, metro, period, rent,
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

		year := strings.TrimSpace(row[6])
		if year != "2026" {
			continue
		}
		placeName := strings.TrimSpace(row[4])
		period := strings.TrimSpace(row[7])
		indexNSA := strings.TrimSpace(row[8])
		indexSA := ""
		if len(row) > 9 {
			indexSA = strings.TrimSpace(row[9])
		}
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
			"INSERT INTO home_prices (state_code, place_name, year, period, index_nsa, index_sa) VALUES (?, ?, ?, ?, ?, ?)",
			stateCode, placeName, year, period, indexNSA, indexSA,
		); err != nil {
			log.Fatal(err)
		}
		count++
	}
	fmt.Println("Finished home_prices:", count, "entries")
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
		"nationwide":  "US", "united states": "US",
	}
}
