package main

import (
	_ "embed"
	"flag"
	"fmt"
	"image/color"
	"log"
	"os"

	"Project5_ElijahWalker/database"
	"Project5_ElijahWalker/gui"
)

//go:embed Data.db
var embeddedDB []byte

func main() {
	seedFlag := flag.Bool("seed", false, "Rebuild Data.db from the four Excel spreadsheets before launching")
	flag.Parse()
	if *seedFlag || len(embeddedDB) == 0 {
		if _, err := os.Stat("BLSsalaryDara2025.xlsx"); err == nil {
			_ = os.Remove("./Data.db")
			myDatabase := database.OpenDataBase("./Data.db")
			database.SetupDatabase(myDatabase)
			myDatabase.Close()

			freshBytes, err := os.ReadFile("./Data.db")
			if err != nil {
				log.Fatal(err)
			}
			embeddedDB = freshBytes
		}
	}

	myDatabase := database.OpenEmbeddedDatabase(embeddedDB)
	defer myDatabase.Close()
	gui.LaunchApp(myDatabase, calculateAmericanDreamTimeline)
	db := database.OpenEmbeddedDatabase(embeddedDB)
	defer db.Close()
	gui.LaunchApp(db, calculateAmericanDreamTimeline)
}

func calculateAmericanDreamTimeline(
	occ database.TechOccupation,
	stateName string,
	targetMillions float64,
	targetText string,
	rank int,
) gui.CalculationSet {
	p10 := database.ParseDollarAmount(occ.APct10)
	p25 := database.ParseDollarAmount(occ.APct25)
	med := database.ParseDollarAmount(occ.AMedian)
	p75 := database.ParseDollarAmount(occ.APct75)

	if p10 <= 0 || p25 <= 0 || med <= 0 || p75 <= 0 {
		return gui.CalculationSet{
			StateName: stateName,
			JobTitle:  occ.OccTitle,
			OccCode:   occ.OccCode,
			ValidData: false,
		}
	}

	targetDollars := targetMillions * 1_000_000.0
	cumulative := 0.0
	years := 0

	for cumulative < targetDollars && years < 100 {
		years++
		switch {
		case years <= 2:
			cumulative += p10
		case years <= 9:
			cumulative += p25
		case years <= 20:
			cumulative += med
		default:
			cumulative += p75
		}
	}

	const startAge = 22
	retirementAge := startAge + years

	var tierColor color.NRGBA

	switch {
	case years < 38:
		tierColor = color.NRGBA{R: 34, G: 139, B: 34, A: 255}
	case years < 43:
		tierColor = color.NRGBA{R: 30, G: 100, B: 200, A: 255}
	case years < 46:
		tierColor = color.NRGBA{R: 245, G: 205, B: 35, A: 255}
	default:
		tierColor = color.NRGBA{R: 230, G: 115, B: 20, A: 255}
	}

	breakdown := fmt.Sprintf(
		"Salary Progression for %s (%s) in %s:\n"+
			"  • Years 1–2 (2 Years @ Entry Level Salary): $%.0f / year | $%.0f subtotal\n"+
			"  • Years 3–9 (7 Years @ Next Level Salary): $%.0f / year | $%.0f subtotal\n"+
			"  • Years 10–20 (11 Years @ Median Level Salary): $%.0f / year | $%.0f subtotal\n"+
			"  • Years 21–%d (%d Years @ Senior Level Salary): $%.0f / year | $%.0f subtotal\n"+
			"  • Cumulative Earnings at Year %d: $%.2fM (Target: %s)",
		occ.OccTitle, occ.OccCode, stateName,
		p10, 2*p10,
		p25, 7*p25,
		med, 11*med,
		years, maxInt(0, years-20), p75, float64(maxInt(0, years-20))*p75,
		years, cumulative/1_000_000.0, targetText,
	)

	return gui.CalculationSet{
		StateName:       stateName,
		JobTitle:        occ.OccTitle,
		OccCode:         occ.OccCode,
		TargetMillions:  targetMillions,
		TargetText:      targetText,
		StateRank:       rank,
		YearsNeeded:     years,
		RetirementAge:   retirementAge,
		TierColor:       tierColor,
		CumulativeTotal: cumulative,
		ValidData:       true,
		BreakdownText:   breakdown,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
