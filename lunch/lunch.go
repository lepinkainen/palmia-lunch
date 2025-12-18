// Package lunch provides functionality to fetch and parse school lunch menus
// from the Palmia ruoka service.
package lunch

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// DefaultURL is the default URL for Järvenpään yhteiskoulu lunch menu
const DefaultURL = "https://ruoka.palmia.fi/fi/ravintola/ravintola/jarvenpaan-yhteiskoulu/"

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

	// Find all week containers - they use .week-wrapper with data-week attribute
	// Only parse Finnish (FI) language versions
	doc.Find(".week-wrapper[data-language='FI']").Each(func(i int, weekSel *goquery.Selection) {
		week := Week{
			Days: []Day{},
		}

		// Get week number from data-week attribute
		if weekNum, exists := weekSel.Attr("data-week"); exists {
			fmt.Sscanf(weekNum, "%d", &week.WeekNumber)
		}

		// Parse each day within the week
		weekSel.Find(".menu-list-day").Each(func(j int, daySel *goquery.Selection) {
			day := parseDayFromHTML(daySel)
			if !day.Date.IsZero() {
				// Set week info from first valid day if not already set
				if week.WeekNumber == 0 || week.Year == 0 {
					week.Year, week.WeekNumber = day.Date.ISOWeek()
				}
				week.Days = append(week.Days, day)
			}
		})

		if len(week.Days) > 0 {
			if week.Year == 0 && len(week.Days) > 0 {
				week.Year, _ = week.Days[0].Date.ISOWeek()
			}
			menu.Weeks = append(menu.Weeks, week)
		}
	})

	return menu, nil
}

func parseDayFromHTML(daySel *goquery.Selection) Day {
	day := Day{}

	// Get date from data-date attribute (format: 2025-12-01)
	if dateStr, exists := daySel.Attr("data-date"); exists {
		if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			day.Date = t
		}
	}

	// Get weekday from h3 header text
	dateText := daySel.Find("h3").Text()
	_, day.Weekday = parseDate(dateText)

	// Parse each meal item
	daySel.Find("li[data-meal]").Each(func(i int, mealSel *goquery.Selection) {
		mealType := strings.TrimSpace(mealSel.Find(".meal-of-day").Text())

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

	// Get the meal name element
	mealNameSel := mealSel.Find(".meal-name")

	// Collect allergen codes from strong tags
	seen := make(map[string]bool)
	validCodes := map[string]bool{"L": true, "G": true, "K": true, "S": true, "M": true, "VEG": true, "VL": true}

	mealNameSel.Find("strong").Each(func(i int, s *goquery.Selection) {
		code := strings.TrimSpace(s.Text())
		code = strings.TrimSuffix(code, ",")
		if validCodes[code] && !seen[code] {
			meal.Allergens = append(meal.Allergens, code)
			seen[code] = true
		}
	})

	// Get HTML and extract text, preserving newlines
	html, _ := mealNameSel.Html()

	// Remove strong tags and their content (allergens)
	strongRe := regexp.MustCompile(`<strong[^>]*>.*?</strong>`)
	html = strongRe.ReplaceAllString(html, "")

	// Remove img tags
	imgRe := regexp.MustCompile(`<img[^>]*>`)
	html = imgRe.ReplaceAllString(html, "")

	// Split by newlines or <br> tags
	html = strings.ReplaceAll(html, "<br>", "\n")
	html = strings.ReplaceAll(html, "<br/>", "\n")
	html = strings.ReplaceAll(html, "<br />", "\n")

	// Clean up HTML entities and tags
	html = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(html, "")
	html = strings.ReplaceAll(html, "&nbsp;", " ")

	// Split into lines and process each
	lines := strings.Split(html, "\n")
	for _, line := range lines {
		// Clean up the line - remove extra commas and whitespace
		line = regexp.MustCompile(`\s*,\s*,+\s*`).ReplaceAllString(line, "")
		line = regexp.MustCompile(`\s*,\s*$`).ReplaceAllString(line, "")
		line = regexp.MustCompile(`^\s*,\s*`).ReplaceAllString(line, "")
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		if meal.Name == "" {
			meal.Name = line
		} else {
			meal.Components = append(meal.Components, line)
		}
	}

	return meal
}

func parseDate(text string) (time.Time, string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return time.Time{}, ""
	}

	// Finnish weekday abbreviations
	weekdays := map[string]string{
		"ma": "Maanantai",
		"ti": "Tiistai",
		"ke": "Keskiviikko",
		"to": "Torstai",
		"pe": "Perjantai",
		"la": "Lauantai",
		"su": "Sunnuntai",
	}

	// Pattern: "ma 1.12.2025" or "ma 1.12."
	re := regexp.MustCompile(`(?i)(ma|ti|ke|to|pe|la|su)\s+(\d{1,2})\.(\d{1,2})\.(\d{4})?`)
	matches := re.FindStringSubmatch(text)

	if len(matches) >= 4 {
		weekdayAbbr := strings.ToLower(matches[1])
		day := matches[2]
		month := matches[3]
		year := time.Now().Year()

		if len(matches) >= 5 && matches[4] != "" {
			fmt.Sscanf(matches[4], "%d", &year)
		}

		var dayInt, monthInt int
		fmt.Sscanf(day, "%d", &dayInt)
		fmt.Sscanf(month, "%d", &monthInt)

		date := time.Date(year, time.Month(monthInt), dayInt, 0, 0, 0, 0, time.UTC)
		weekday := weekdays[weekdayAbbr]

		return date, weekday
	}

	return time.Time{}, ""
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
