package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lepinkainen/palmia-lunch/lunch"
)

func main() {
	var (
		dayFlag      string
		weekFlag     bool
		allFlag      bool
		jsonFlag     bool
		todayFlag    bool
		tomorrowFlag bool
	)

	flag.StringVar(&dayFlag, "day", "", "Get menu for specific day (format: 2.1.2006 or 2.1.)")
	flag.BoolVar(&weekFlag, "week", false, "Get current week's menu")
	flag.BoolVar(&allFlag, "all", false, "Get all available weeks")
	flag.BoolVar(&jsonFlag, "json", false, "Output as JSON")
	flag.BoolVar(&todayFlag, "today", false, "Get today's menu (default)")
	flag.BoolVar(&tomorrowFlag, "tomorrow", false, "Get tomorrow's menu")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Fetch and display Järvenpään yhteiskoulu lunch menu.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s              # Today's menu\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -week        # Current week's menu\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -all         # All available weeks\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -day 5.12.   # Specific date\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -json        # Today's menu as JSON\n", os.Args[0])
	}

	flag.Parse()

	// Fetch the menu
	menu, err := lunch.Fetch()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching menu: %v\n", err)
		os.Exit(1)
	}

	// Determine what to output
	switch {
	case allFlag:
		outputAll(menu, jsonFlag)
	case weekFlag:
		outputWeek(menu, jsonFlag)
	case dayFlag != "":
		outputSpecificDay(menu, dayFlag, jsonFlag)
	case tomorrowFlag:
		outputDay(menu, time.Now().AddDate(0, 0, 1), jsonFlag)
	default:
		// Default to today
		outputDay(menu, time.Now(), jsonFlag)
	}
}

func outputAll(menu *lunch.Menu, asJSON bool) {
	if len(menu.Weeks) == 0 {
		fmt.Fprintln(os.Stderr, "No menu data available")
		os.Exit(1)
	}

	if asJSON {
		outputJSON(menu)
	} else {
		for _, week := range menu.Weeks {
			fmt.Print(week.String())
		}
	}
}

func outputWeek(menu *lunch.Menu, asJSON bool) {
	week := menu.GetCurrentWeek()
	if week == nil {
		fmt.Fprintln(os.Stderr, "No menu found for current week")
		os.Exit(1)
	}

	if asJSON {
		outputJSON(week)
	} else {
		fmt.Print(week.String())
	}
}

func outputDay(menu *lunch.Menu, date time.Time, asJSON bool) {
	day := menu.GetDay(date)
	if day == nil {
		fmt.Fprintf(os.Stderr, "No menu found for %s\n", date.Format("2.1.2006"))
		os.Exit(1)
	}

	if asJSON {
		outputJSON(day)
	} else {
		fmt.Print(day.String())
	}
}

func outputSpecificDay(menu *lunch.Menu, dateStr string, asJSON bool) {
	date, err := parseUserDate(dateStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid date format: %v\n", err)
		fmt.Fprintln(os.Stderr, "Use format: 2.1.2006 or 2.1.")
		os.Exit(1)
	}

	outputDay(menu, date, asJSON)
}

func parseUserDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)

	// Try full date format
	if t, err := time.Parse("2.1.2006", dateStr); err == nil {
		return t, nil
	}

	// Try short format (assume current year)
	if strings.HasSuffix(dateStr, ".") {
		dateStr = dateStr + fmt.Sprintf("%d", time.Now().Year())
		if t, err := time.Parse("2.1.2006", dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("could not parse date: %s", dateStr)
}

func outputJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
		os.Exit(1)
	}
}
