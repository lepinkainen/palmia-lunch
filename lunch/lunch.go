// Package lunch provides functionality to fetch and parse school lunch menus
// from the Palmia ruoka service.
package lunch

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// DefaultURL is the default URL for Järvenpään yhteiskoulu lunch menu
const DefaultURL = "https://www.palmia.fi/ravintola/jarvenpaan-yhteiskoulu/"

// Meal represents a single meal option
type Meal struct {
	Name       string   `json:"name"`
	Allergens  []string `json:"allergens,omitempty"`
	Components []string `json:"components,omitempty"`
}

// Day represents a single day's lunch menu
type Day struct {
	Date       time.Time `json:"date"`
	Weekday    string    `json:"weekday"`
	Lunch      Meal      `json:"lunch"`
	Vegetarian Meal      `json:"vegetarian"`
}

// Week represents a full week's lunch menu
type Week struct {
	WeekNumber int   `json:"week_number"`
	Year       int   `json:"year"`
	Days       []Day `json:"days"`
}

// Menu represents the complete menu which may span multiple weeks
type Menu struct {
	FetchedAt time.Time `json:"fetched_at"`
	Weeks     []Week    `json:"weeks"`
}

// GetDay returns the lunch menu for a specific date.
// Returns nil if the date is not found in the menu.
func (m *Menu) GetDay(date time.Time) *Day {
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	for _, week := range m.Weeks {
		for i := range week.Days {
			dayDate := time.Date(week.Days[i].Date.Year(), week.Days[i].Date.Month(), week.Days[i].Date.Day(), 0, 0, 0, 0, time.UTC)
			if dayDate.Equal(dateOnly) {
				return &week.Days[i]
			}
		}
	}
	return nil
}

// GetToday returns today's lunch menu.
// Returns nil if today is not found in the menu (e.g., weekend).
func (m *Menu) GetToday() *Day {
	return m.GetDay(time.Now())
}

// GetCurrentWeek returns the current week's menu.
// Returns nil if the current week is not found.
func (m *Menu) GetCurrentWeek() *Week {
	_, currentWeek := time.Now().ISOWeek()
	for i := range m.Weeks {
		if m.Weeks[i].WeekNumber == currentWeek {
			return &m.Weeks[i]
		}
	}
	return nil
}

// Fetch retrieves and parses the lunch menu from the default URL
func Fetch() (*Menu, error) {
	return FetchFromURL(DefaultURL)
}

// FetchFromURL retrieves and parses the lunch menu from a custom URL
func FetchFromURL(url string) (*Menu, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch menu: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	return parseMenu(doc)
}

func parseMenu(doc *goquery.Document) (*Menu, error) {
	menu := &Menu{
		FetchedAt: time.Now(),
		Weeks:     []Week{},
	}

	menuContent := doc.Find(".menu-content")
	if menuContent.Length() == 0 {
		return menu, nil
	}

	// Get week numbers from tab buttons ("Viikko 14" → 14)
	thisWeekNum, nextWeekNum := 0, 0
	menuContent.Find("button.aromi-this-week-button").Each(func(_ int, s *goquery.Selection) {
		fmt.Sscanf(strings.TrimPrefix(strings.TrimSpace(s.Text()), "Viikko "), "%d", &thisWeekNum)
	})
	menuContent.Find("button.aromi-next-week-button").Each(func(_ int, s *goquery.Selection) {
		fmt.Sscanf(strings.TrimPrefix(strings.TrimSpace(s.Text()), "Viikko "), "%d", &nextWeekNum)
	})

	parseWeekSection := func(weekSel *goquery.Selection, weekNum int) {
		week := Week{Days: []Day{}}
		weekSel.Find(".aromi-menu-day").Each(func(_ int, daySel *goquery.Selection) {
			day := parseDayFromHTML(daySel)
			if !day.Date.IsZero() {
				if week.Year == 0 {
					week.Year, _ = day.Date.ISOWeek()
				}
				week.Days = append(week.Days, day)
			}
		})
		if len(week.Days) > 0 {
			week.WeekNumber = weekNum
			if weekNum == 0 {
				_, week.WeekNumber = week.Days[0].Date.ISOWeek()
			}
			menu.Weeks = append(menu.Weeks, week)
		}
	}

	menuContent.Find(".aromi-this-week.aromi-menu-language-fi").Each(func(_ int, s *goquery.Selection) {
		parseWeekSection(s, thisWeekNum)
	})
	menuContent.Find(".aromi-next-week.aromi-menu-language-fi").Each(func(_ int, s *goquery.Selection) {
		parseWeekSection(s, nextWeekNum)
	})

	return menu, nil
}

func parseDayFromHTML(daySel *goquery.Selection) Day {
	day := Day{}

	// Day name format: "Maanantai 1.12.2025"
	dayNameText := strings.TrimSpace(daySel.Find("h2.aromi-menu-day-name").Text())
	if parts := strings.SplitN(dayNameText, " ", 2); len(parts) == 2 {
		day.Weekday = parts[0]
		if t, err := time.Parse("2.1.2006", parts[1]); err == nil {
			day.Date = t
		}
	}

	daySel.Find(".aromi-menu-day-meal").Each(func(_ int, mealSel *goquery.Selection) {
		mealType := strings.TrimSpace(mealSel.Find(".aromi-menu-meal-category").Text())
		meal := parseMealFromHTML(mealSel)
		if strings.EqualFold(mealType, "Lounas") {
			day.Lunch = meal
		} else if strings.EqualFold(mealType, "Kasvislounas") {
			day.Vegetarian = meal
		}
	})

	return day
}

func parseMealFromHTML(mealSel *goquery.Selection) Meal {
	meal := Meal{
		Allergens:  []string{},
		Components: []string{},
	}

	// First strong is the meal name; spans are side components
	if nameEl := mealSel.Find("strong.aromi-menu-day-meal-name").First(); nameEl.Length() > 0 {
		meal.Name = strings.TrimSpace(nameEl.Text())
	}

	mealSel.Find("span.aromi-menu-day-meal-name").Each(func(_ int, s *goquery.Selection) {
		if comp := strings.TrimSpace(s.Text()); comp != "" {
			meal.Components = append(meal.Components, comp)
		}
	})

	// Collect allergen codes, deduplicated
	seen := make(map[string]bool)
	mealSel.Find("strong.diet-character").Each(func(_ int, s *goquery.Selection) {
		code := strings.TrimSpace(s.Text())
		if code != "" && !seen[code] {
			meal.Allergens = append(meal.Allergens, code)
			seen[code] = true
		}
	})

	return meal
}

// String returns a human-readable representation of a Meal
func (m Meal) String() string {
	if len(m.Allergens) > 0 {
		return fmt.Sprintf("%s (%s)", m.Name, strings.Join(m.Allergens, ","))
	}
	return m.Name
}

// String returns a human-readable representation of a Day
func (d Day) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s %s\n", d.Weekday, d.Date.Format("2.1.2006")))
	sb.WriteString(fmt.Sprintf("  Lounas: %s\n", d.Lunch.String()))
	if len(d.Lunch.Components) > 0 {
		sb.WriteString(fmt.Sprintf("    + %s\n", strings.Join(d.Lunch.Components, ", ")))
	}
	sb.WriteString(fmt.Sprintf("  Kasvislounas: %s\n", d.Vegetarian.String()))
	if len(d.Vegetarian.Components) > 0 {
		sb.WriteString(fmt.Sprintf("    + %s\n", strings.Join(d.Vegetarian.Components, ", ")))
	}
	return sb.String()
}

// String returns a human-readable representation of a Week
func (w Week) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Viikko %d/%d\n", w.WeekNumber, w.Year))
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for _, day := range w.Days {
		sb.WriteString(day.String())
		sb.WriteString("\n")
	}
	return sb.String()
}
