package gui

import (
	"database/sql"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"Project5_ElijahWalker/database"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type CalculationSet struct {
	StateName       string
	JobTitle        string
	OccCode         string
	TargetMillions  float64
	TargetText      string
	StateRank       int
	YearsNeeded     int
	RetirementAge   int
	TierColor       color.NRGBA
	TierDescription string
	CumulativeTotal float64
	ValidData       bool
	BreakdownText   string
}

type CalculatorFunc func(occ database.TechOccupation, stateName string, targetMillions float64, targetText string, rank int) CalculationSet

type ColorSet struct {
	bg   *canvas.Rectangle
	text *canvas.Text
	box  *fyne.Container
}

func NewColorSet(initialText string, bgColor color.NRGBA, textColor color.NRGBA, textSize float32) *ColorSet {
	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = 6
	txt := canvas.NewText(initialText, textColor)
	txt.TextSize = textSize
	txt.TextStyle = fyne.TextStyle{Bold: true}
	padded := container.NewPadded(txt)
	return &ColorSet{
		bg:   bg,
		text: txt,
		box:  container.NewStack(bg, padded),
	}
}

func (c *ColorSet) Set(text string, bgColor color.NRGBA, textColor color.NRGBA) {
	c.text.Text = text
	c.text.Color = textColor
	c.bg.FillColor = bgColor
	c.text.Refresh()
	c.bg.Refresh()
}

func (c *ColorSet) Object() fyne.CanvasObject {
	return c.box
}

func LaunchApp(db *sql.DB, calcDream CalculatorFunc) {
	myApp := app.New()
	myWindow := myApp.NewWindow("U.S. Tech Salary & American Dream Analyzer")

	myWindow.Resize(fyne.NewSize(960, 540))
	myWindow.CenterOnScreen()

	states, err := database.GetAllStates(db)
	if err != nil || len(states) == 0 {
		myWindow.SetContent(widget.NewLabel("Error loading states from embedded database: " + fmt.Sprint(err)))
		myWindow.ShowAndRun()
		return
	}

	tab1 := buildTechSalaryFinderTab(db, states)
	tab2 := buildAmericanDreamTab(db, states, calcDream)
	tab3 := buildDreamEfficiencyTab(db, states, calcDream)

	tabs := container.NewAppTabs(
		container.NewTabItem("Tech Salary Explorer", tab1),
		container.NewTabItem("Years to American Dream", tab2),
		container.NewTabItem("Flat-Median vs. Career-Curve", tab3),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	myWindow.SetContent(tabs)
	myWindow.ShowAndRun()
}

// TAB 1
func buildTechSalaryFinderTab(db *sql.DB, states []database.StateInfo) fyne.CanvasObject {
	stateLabels := make([]string, len(states))
	stateMap := make(map[string]database.StateInfo)
	for i, s := range states {
		label := fmt.Sprintf("%s (%s)", s.Name, s.Code)
		stateLabels[i] = label
		stateMap[label] = s
	}

	var filteredJobs []database.TechOccupation
	selectedState := states[0]
	minSalary := 90000.0

	jobHeaderLabel := widget.NewLabelWithStyle("Select a Computer & Mathematical occupation from the list on the left.", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	jobHeaderLabel.Wrapping = fyne.TextWrapWord

	empCountLabel := widget.NewLabel("-")
	entrySalaryLabel := widget.NewLabel("-")
	twoYrSalaryLabel := widget.NewLabel("-")

	medianGoodColor := NewColorSet(
		"Median Salary (Salary After 8-10 Years): -",
		color.NRGBA{R: 34, G: 139, B: 34, A: 255},
		color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		16,
	)
	seniorSalaryLabel := widget.NewLabel("-")
	topEarnerLabel := widget.NewLabel("-")
	resultCountLabel := widget.NewLabel("Matching Occupations: 0")
	resultCountLabel.TextStyle = fyne.TextStyle{Bold: true}

	jobList := widget.NewList(
		func() int { return len(filteredJobs) },
		func() fyne.CanvasObject {
			return widget.NewLabel("15-0000 Placeholder Occupation Title ($100,000)")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id >= 0 && id < len(filteredJobs) {
				job := filteredJobs[id]
				obj.(*widget.Label).SetText(fmt.Sprintf("[%s] %s - Median: %s", job.OccCode, job.OccTitle, formatMoneyStr(job.AMedian)))
			}
		},
	)

	resetDetails := func() {
		empCountLabel.SetText("-")
		entrySalaryLabel.SetText("-")
		twoYrSalaryLabel.SetText("-")
		medianGoodColor.Set("Median Salary (Salary After 8-10 Years): -", color.NRGBA{R: 27, G: 148, B: 68, A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		seniorSalaryLabel.SetText("-")
		topEarnerLabel.SetText("-")
	}

	jobList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(filteredJobs) {
			return
		}
		job := filteredJobs[id]
		jobHeaderLabel.SetText(fmt.Sprintf("%s (%s) in %s", job.OccTitle, job.OccCode, selectedState.Name))
		empCountLabel.SetText(formatCountStr(job.TotEmp))
		entrySalaryLabel.SetText(formatMoneyStr(job.APct10))
		twoYrSalaryLabel.SetText(formatMoneyStr(job.APct25))
		medianGoodColor.Set(
			fmt.Sprintf("Median Salary (Salary After 8–10 Years): %s", formatMoneyStr(job.AMedian)),
			color.NRGBA{R: 27, G: 148, B: 68, A: 255},
			color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		)
		seniorSalaryLabel.SetText(formatMoneyStr(job.APct75))
		topEarnerLabel.SetText(formatMoneyStr(job.APct90))
	}

	refreshJobs := func() {
		allTech, err := database.GetTechOccupationsByState(db, selectedState.Code)
		if err != nil {
			resultCountLabel.SetText("Database query error: " + err.Error())
			return
		}
		filteredJobs = nil
		for _, job := range allTech {
			if job.MedianNum >= minSalary {
				filteredJobs = append(filteredJobs, job)
			}
		}
		resultCountLabel.SetText(fmt.Sprintf("Tech Occupations in %s with Median Salary >= $%.0f: %d found", selectedState.Name, minSalary, len(filteredJobs)))
		jobList.UnselectAll()
		jobList.Refresh()
		resetDetails()
	}

	stateSelect := widget.NewSelect(stateLabels, func(choice string) {
		if st, ok := stateMap[choice]; ok {
			selectedState = st
			refreshJobs()
		}
	})

	salaryEntry := widget.NewEntry()
	salaryEntry.SetText("90000")

	applyBtn := widget.NewButton("Filter", func() {
		clean := strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(salaryEntry.Text), "$"), ",", "")
		val, err := strconv.ParseFloat(clean, 64)
		if err != nil || val < 0 {
			minSalary = 0
			salaryEntry.SetText("0")
		} else {
			minSalary = val
		}
		refreshJobs()
	})
	stateSelect.SetSelected(stateLabels[0])
	controlsCard := widget.NewCard(
		"Tech Salary Explorer",
		"Filter Tech Jobs by State & Target Median Salary",
		container.NewVBox(
			container.NewGridWithColumns(3,
				container.NewVBox(widget.NewLabel("Select State:"), stateSelect),
				container.NewVBox(widget.NewLabel("Enter Median Salary ($):"), salaryEntry),
				container.NewVBox(widget.NewLabel(" "), applyBtn),
			),
			resultCountLabel,
		),
	)

	detailsGrid := container.New(layout.NewFormLayout(),
		widget.NewLabelWithStyle("Total Jobs in State:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), empCountLabel,
		widget.NewLabelWithStyle("Entry-Level Salary:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), entrySalaryLabel,
		widget.NewLabelWithStyle("Salary After 2 Years:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), twoYrSalaryLabel,
		widget.NewLabelWithStyle("Salary After 20+ Years:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), seniorSalaryLabel,
		widget.NewLabelWithStyle("Top Earners:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), topEarnerLabel,
	)

	rightPanel := widget.NewCard(
		"Selected Occupation Data",
		"Annual wages based on standard career-curve",
		container.NewVBox(
			widget.NewSeparator(),
			medianGoodColor.Object(),
			widget.NewSeparator(),
			detailsGrid,
			widget.NewSeparator(),
		),
	)

	split := container.NewHSplit(
		container.NewBorder(widget.NewLabelWithStyle("Matching Tech Occupations (Click to Inspect):", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, jobList),
		rightPanel,
	)
	split.SetOffset(0.6)

	return container.NewBorder(controlsCard, nil, nil, nil, split)
}

// TAB 2
func buildAmericanDreamTab(db *sql.DB, states []database.StateInfo, calcDream CalculatorFunc) fyne.CanvasObject {
	stateLabels := make([]string, len(states))
	stateMap := make(map[string]database.StateInfo)
	defaultStateLabel := ""
	for i, s := range states {
		label := fmt.Sprintf("%s (%s)", s.Name, s.Code)
		stateLabels[i] = label
		stateMap[label] = s
		if s.Code == "AL" {
			defaultStateLabel = label
		}
	}
	if defaultStateLabel == "" && len(stateLabels) > 0 {
		defaultStateLabel = stateLabels[0]
	}

	var currentJobs []database.TechOccupation
	var jobLabels []string
	jobMap := make(map[string]database.TechOccupation)
	selectedState := states[0]

	outcomeBanner := NewColorSet(
		"Select a State and Tech Occupation to calculate years to the American Dream.",
		color.NRGBA{R: 70, G: 90, B: 110, A: 255},
		color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		16,
	)

	targetSummaryLabel := widget.NewLabel("State American Dream Cost Target: -")
	targetSummaryLabel.TextStyle = fyne.TextStyle{Bold: true}

	breakdownLabel := widget.NewLabel("")
	breakdownLabel.Wrapping = fyne.TextWrapWord

	legendText := widget.NewLabel(
		"Assuming career starts at age 22:\n" +
			"  • Green: Achieves American Dream before Age 60 (less than 38 years of work)\n" +
			"  • Blue: Achieves American Dream before Age 65 (38–42 years of work)\n" +
			"  • Yellow: Achieves American Dream before Age 68 (43–45 years of work)\n" +
			"  • Orange: Achieves American Dream at or after Age 68 (46+ years of work)\n" +
			"  • Gray: Wage data is unavailable",
	)
	legendText.Wrapping = fyne.TextWrapWord

	jobSelect := widget.NewSelect([]string{}, nil)

	recalculate := func(jobChoice string) {
		occ, ok := jobMap[jobChoice]
		if !ok {
			return
		}
		targetM, targetText, rank, err := database.GetAmericanDreamCost(db, selectedState.Code)
		if err != nil {
			targetSummaryLabel.SetText("No American Dream cost entry found for " + selectedState.Name)
			return
		}
		targetSummaryLabel.SetText(fmt.Sprintf(
			"American Dream Cost in %s: %s (Cost Rank #%d out of 51)",
			selectedState.Name, targetText, rank,
		))

		res := calcDream(occ, selectedState.Name, targetM, targetText, rank)
		if !res.ValidData {
			outcomeBanner.Set(
				fmt.Sprintf("Wage data for %s in %s is unavailable (*); cannot compute timeline.", occ.OccTitle, selectedState.Name),
				color.NRGBA{R: 120, G: 120, B: 120, A: 255},
				color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			)
			breakdownLabel.SetText("")
			return
		}
		txtColor := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		if res.TierColor.R > 220 && res.TierColor.G > 190 {
			txtColor = color.NRGBA{R: 20, G: 20, B: 20, A: 255}
		}

		bannerMsg := fmt.Sprintf(
			"\"%s\" in %s takes %d years (Age %d) to cross the %s American Dream Target",
			res.JobTitle, res.StateName, res.YearsNeeded, res.RetirementAge, res.TargetText,
		)
		outcomeBanner.Set(bannerMsg, res.TierColor, txtColor)
		breakdownLabel.SetText(res.BreakdownText)
	}

	jobSelect.OnChanged = recalculate

	stateSelect := widget.NewSelect(stateLabels, func(choice string) {
		st, ok := stateMap[choice]
		if !ok {
			return
		}
		selectedState = st
		jobs, err := database.GetTechOccupationsByState(db, st.Code)
		if err != nil {
			return
		}
		currentJobs = jobs
		jobLabels = make([]string, len(currentJobs))
		jobMap = make(map[string]database.TechOccupation)
		preferredJob := ""
		for i, j := range currentJobs {
			lbl := fmt.Sprintf("[%s] %s", j.OccCode, j.OccTitle)
			jobLabels[i] = lbl
			jobMap[lbl] = j
			if j.OccCode == "15-0000" {
				preferredJob = lbl
			}
		}
		jobSelect.Options = jobLabels
		jobSelect.Refresh()
		if preferredJob != "" {
			jobSelect.SetSelected(preferredJob)
		} else if len(jobLabels) > 0 {
			jobSelect.SetSelected(jobLabels[0])
		}
	})

	stateSelect.SetSelected(defaultStateLabel)

	selectorsCard := widget.NewCard(
		"Years to American Dream",
		"Model cumulative career earnings and how many years to the American Dream across the standard career-curve",
		container.NewGridWithColumns(2,
			container.NewVBox(widget.NewLabel("Select State:"), stateSelect),
			container.NewVBox(widget.NewLabel("Select Tech Occupation:"), jobSelect),
		),
	)

	resultCard := widget.NewCard(
		"Career Timeline",
		"Assumes starting career at age 22, after college graduation",
		container.NewVBox(
			targetSummaryLabel,
			outcomeBanner.Object(),
			widget.NewSeparator(),
			breakdownLabel,
		),
	)

	legendCard := widget.NewCard("Color Tier Guide", "", legendText)

	return container.NewVBox(selectorsCard, resultCard, legendCard)
}

// TAB 3
func buildDreamEfficiencyTab(db *sql.DB, states []database.StateInfo, calcDream CalculatorFunc) fyne.CanvasObject {
	stateLabels := make([]string, len(states))
	stateMap := make(map[string]database.StateInfo)
	defaultStateLabel := ""
	for i, s := range states {
		label := fmt.Sprintf("%s (%s)", s.Name, s.Code)
		stateLabels[i] = label
		stateMap[label] = s
		if s.Code == "AL" {
			defaultStateLabel = label
		}
	}
	if defaultStateLabel == "" && len(stateLabels) > 0 {
		defaultStateLabel = stateLabels[0]
	}

	var currentJobs []database.TechOccupation
	jobMap := make(map[string]database.TechOccupation)
	selectedState := states[0]
	selectedJobLabel := ""
	selectedYears := 10

	efficiencyColor := NewColorSet(
		"Select a state, tech occupation, and year horizon to inspect Dream progress.",
		color.NRGBA{R: 45, G: 95, B: 155, A: 255},
		color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		15,
	)

	flatYearsLabel := widget.NewLabel("-")
	progressionYearsLabel := widget.NewLabel("-")
	flatYearPctLabel := widget.NewLabel("-")
	curveYearPctLabel := widget.NewLabel("-")
	seniorBoostLabel := widget.NewLabel("-")
	seniorRatioLabel := widget.NewLabel("-")

	explanationText := widget.NewLabel(
		"Metrics guide:\n" +
			"  • Flat-Median % of Dream: The percentage of the American Dream that will have been achieved after the set amount of years using a flat-median.\n" +
			"  • Career-Curve % of Dream: The percentage of the American Dream that will have been achieved after the set amount of years using a standard career-curve.\n" +
			"  • Flat-Median Timeline: The amount of years it will take starting from age 22 to reach the American Dream using a flat-median.\n" +
			"  • Career Curve Timeline: The amount of years it will take starting from age 22 to reach the American Dream using a standard career-curve.\n" +
			"  • Senior-to-Median Pay Boost: The amount of extra annual pay gained at a senior position compared to a median position, obtained by calculating Senior Pay - Median Pay.\n" +
			"  • Senior-to-Median Multiple: The multiple of extra annual pay a senior position gains compared to a median position, obtained by calculating Senior Pay / Median Pay.",
	)
	explanationText.Wrapping = fyne.TextWrapWord

	explanationCard := widget.NewCard("", "", explanationText)

	yearEntry := widget.NewEntry()
	yearEntry.SetText("10")

	jobSelect := widget.NewSelect([]string{}, nil)

	recompute := func() {
		occ, ok := jobMap[selectedJobLabel]
		if !ok {
			return
		}
		targetM, targetText, rank, err := database.GetAmericanDreamCost(db, selectedState.Code)
		if err != nil {
			efficiencyColor.Set("No American Dream target found for "+selectedState.Name, color.NRGBA{R: 120, G: 120, B: 120, A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			return
		}

		eff, err := database.GetTechDreamEfficiency(db, selectedState.Code, occ, selectedYears)
		if err != nil || occ.MedianNum <= 0 {
			efficiencyColor.Set(
				fmt.Sprintf("Wage data for %s in %s is unavailable (*); cannot compute data.", occ.OccTitle, selectedState.Name),
				color.NRGBA{R: 120, G: 120, B: 120, A: 255},
				color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			)
			flatYearsLabel.SetText("-")
			progressionYearsLabel.SetText("-")
			flatYearPctLabel.SetText("-")
			curveYearPctLabel.SetText("-")
			seniorBoostLabel.SetText("-")
			seniorRatioLabel.SetText("-")
			return
		}

		progRes := calcDream(occ, selectedState.Name, targetM, targetText, rank)
		progStr := "N/A"
		if progRes.ValidData {
			progStr = fmt.Sprintf("%d years until American Dream", progRes.YearsNeeded)
		}

		flatYearsLabel.SetText(fmt.Sprintf("%.1f years until American Dream at %s / year", eff.FlatMedianYears, formatMoneyStr(occ.AMedian)))
		progressionYearsLabel.SetText(progStr)
		flatYearPctLabel.SetText(fmt.Sprintf("%.1f%% ($%.0f of %s)", eff.FlatYearSharePct, eff.FlatCumuDollars, targetText))

		if eff.CurveCumuDollars > 0 {
			curveYearPctLabel.SetText(fmt.Sprintf("%.1f%% ($%.0f of %s)", eff.CurveYearSharePct, eff.CurveCumuDollars, targetText))
		} else {
			curveYearPctLabel.SetText("Curve data unavailable (*)")
		}

		if eff.SeniorPayBoostAnnual > 0 {
			seniorBoostLabel.SetText(fmt.Sprintf("+$%.0f / year (%s vs %s)", eff.SeniorPayBoostAnnual, formatMoneyStr(occ.APct75), formatMoneyStr(occ.AMedian)))
			seniorRatioLabel.SetText(fmt.Sprintf("%.2fx median pay", eff.SeniorToMedianRatio))
		} else {
			seniorBoostLabel.SetText("Senior wage data unavailable (*)")
			seniorRatioLabel.SetText("-")
		}

		efficiencyColor.Set(
			fmt.Sprintf("Year %d (%s in %s): Flat-Median: %.1f%% | Career-Curve: %.1f%%",
				selectedYears, occ.OccTitle, selectedState.Name, eff.FlatYearSharePct, eff.CurveYearSharePct),
			color.NRGBA{R: 30, G: 100, B: 200, A: 255},
			color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		)
	}

	jobSelect.OnChanged = func(choice string) {
		selectedJobLabel = choice
		recompute()
	}

	applyYearBtn := widget.NewButton("Set Year", func() {
		if y, err := strconv.Atoi(strings.TrimSpace(yearEntry.Text)); err == nil && y > 0 && y <= 120 {
			selectedYears = y
			recompute()
		} else {
			selectedYears = 10
			yearEntry.SetText("10")
			recompute()
		}
	})

	stateSelect := widget.NewSelect(stateLabels, func(choice string) {
		st, ok := stateMap[choice]
		if !ok {
			return
		}
		selectedState = st
		jobs, err := database.GetTechOccupationsByState(db, st.Code)
		if err != nil {
			return
		}
		currentJobs = jobs
		labels := make([]string, len(currentJobs))
		jobMap = make(map[string]database.TechOccupation)
		preferred := ""
		for i, j := range currentJobs {
			lbl := fmt.Sprintf("[%s] %s", j.OccCode, j.OccTitle)
			labels[i] = lbl
			jobMap[lbl] = j
			if j.OccCode == "15-0000" {
				preferred = lbl
			}
		}
		jobSelect.Options = labels
		jobSelect.Refresh()
		if preferred != "" {
			jobSelect.SetSelected(preferred)
		} else if len(labels) > 0 {
			jobSelect.SetSelected(labels[0])
		}
	})

	stateSelect.SetSelected(defaultStateLabel)

	pickerCard := widget.NewCard(
		"Flat-Median vs. Career-Curve",
		"Choose a state, tech occupation, and career year to compare Flat-Median vs. Career-Curve progress",
		container.NewGridWithColumns(4,
			container.NewVBox(widget.NewLabel("Select State:"), stateSelect),
			container.NewVBox(widget.NewLabel("Select Tech Occupation:"), jobSelect),
			container.NewVBox(widget.NewLabel("Select Year (1-120):"), yearEntry),
			container.NewVBox(widget.NewLabel(" "), applyYearBtn),
		),
	)

	metricsForm := container.New(layout.NewFormLayout(),
		widget.NewLabelWithStyle("Flat-Median % of Dream (Year selected):", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), flatYearPctLabel,
		widget.NewLabelWithStyle("Career-Curve % of Dream (Year selected):", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), curveYearPctLabel,
		widget.NewLabelWithStyle("Flat-Median Timeline:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), flatYearsLabel,
		widget.NewLabelWithStyle("Career-Curve Timeline:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), progressionYearsLabel,
		widget.NewLabelWithStyle("Senior-to-Median Pay Boost:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), seniorBoostLabel,
		widget.NewLabelWithStyle("Senior-to-Median Multiple:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), seniorRatioLabel,
	)

	analysisCard := widget.NewCard(
		"Flat-Median vs. Career-Curve + Senior-to-Median Benefit",
		"",
		container.NewVBox(
			efficiencyColor.Object(),
			widget.NewSeparator(),
			metricsForm,
		),
	)

	return container.NewVBox(pickerCard, analysisCard, explanationCard)
}

func formatMoneyStr(raw string) string {
	val := database.ParseDollarAmount(raw)
	if val < 0 {
		return "Data Unavailable (" + strings.TrimSpace(raw) + ")"
	}
	return fmt.Sprintf("$%.0f", val)
}

func formatCountStr(raw string) string {
	val := database.ParseDollarAmount(raw)
	if val < 0 {
		return "Unavailable (" + strings.TrimSpace(raw) + ")"
	}
	return fmt.Sprintf("%.0f", val)
}
