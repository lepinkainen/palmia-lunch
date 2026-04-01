package lunch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleHTML = `<!doctype html>
<html>
<body>
  <div class="menu-content">
    <div class="aromi-menu-week-tabs">
      <button class="aromi-this-week-button aromi-menu-week-tab-button active">Viikko 49</button>
      <button class="aromi-next-week-button aromi-menu-week-tab-button">Viikko 50</button>
    </div>
    <div class="aromi-this-week aromi-menu-language-fi">
      <div class="aromi-menu-day">
        <h2 class="aromi-menu-day-name">Maanantai 1.12.2025</h2>
        <div class="aromi-menu-day-meals-wrapper">
          <div class="aromi-menu-day-meal">
            <div class="aromi-menu-meal-category__wrapper">
              <span class="aromi-menu-meal-category">Lounas</span>
            </div>
            <div class="aromi-menu-day-meal-name-list__wrapper">
              <strong class="aromi-menu-day-meal-name">Kalat</strong>
              <strong class="diet-character">L</strong>
            </div>
            <div class="aromi-menu-day-meal-name-list__wrapper">
              <span class="aromi-menu-day-meal-name">Perunat</span>
            </div>
            <div class="aromi-menu-day-meal-name-list__wrapper">
              <span class="aromi-menu-day-meal-name">Salaatti</span>
            </div>
          </div>
          <div class="aromi-menu-day-meal">
            <div class="aromi-menu-meal-category__wrapper">
              <span class="aromi-menu-meal-category">Kasvislounas</span>
            </div>
            <div class="aromi-menu-day-meal-name-list__wrapper">
              <strong class="aromi-menu-day-meal-name">Kasvispata</strong>
              <strong class="diet-character">VEG</strong>
            </div>
            <div class="aromi-menu-day-meal-name-list__wrapper">
              <span class="aromi-menu-day-meal-name">Riisi</span>
            </div>
          </div>
        </div>
      </div>
    </div>
    <div class="aromi-next-week aromi-menu-language-fi hidden"></div>
    <div class="aromi-this-week aromi-menu-language-en hidden">
      <div class="aromi-menu-day">
        <h2 class="aromi-menu-day-name">Monday 1.12.2025</h2>
      </div>
    </div>
  </div>
</body>
</html>`

func TestFetchFromURLParsesMenu(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sampleHTML))
	}))
	defer server.Close()

	menu, err := FetchFromURL(server.URL)
	if err != nil {
		t.Fatalf("FetchFromURL returned error: %v", err)
	}

	if len(menu.Weeks) != 1 {
		t.Fatalf("expected 1 week, got %d", len(menu.Weeks))
	}

	week := menu.Weeks[0]
	if week.WeekNumber != 49 {
		t.Fatalf("expected week number 49, got %d", week.WeekNumber)
	}
	if week.Year != 2025 {
		t.Fatalf("expected week year 2025, got %d", week.Year)
	}
	if len(week.Days) != 1 {
		t.Fatalf("expected 1 day, got %d", len(week.Days))
	}

	day := week.Days[0]
	if day.Weekday != "Maanantai" {
		t.Fatalf("expected weekday Maanantai, got %q", day.Weekday)
	}
	if day.Date.Format("2006-01-02") != "2025-12-01" {
		t.Fatalf("unexpected date parsed: %s", day.Date.Format("2006-01-02"))
	}
	if day.Lunch.Name != "Kalat" {
		t.Fatalf("expected lunch name Kalat, got %q", day.Lunch.Name)
	}
	if len(day.Lunch.Allergens) != 1 || day.Lunch.Allergens[0] != "L" {
		t.Fatalf("expected lunch allergens [L], got %v", day.Lunch.Allergens)
	}
	if len(day.Lunch.Components) != 2 || day.Lunch.Components[0] != "Perunat" || day.Lunch.Components[1] != "Salaatti" {
		t.Fatalf("unexpected lunch components: %v", day.Lunch.Components)
	}
	if day.Vegetarian.Name != "Kasvispata" {
		t.Fatalf("expected vegetarian name Kasvispata, got %q", day.Vegetarian.Name)
	}
	if len(day.Vegetarian.Allergens) != 1 || day.Vegetarian.Allergens[0] != "VEG" {
		t.Fatalf("expected vegetarian allergens [VEG], got %v", day.Vegetarian.Allergens)
	}
	if len(day.Vegetarian.Components) != 1 || day.Vegetarian.Components[0] != "Riisi" {
		t.Fatalf("unexpected vegetarian components: %v", day.Vegetarian.Components)
	}

	if menu.GetDay(time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)) == nil {
		t.Fatalf("expected GetDay to find menu for 2025-12-01")
	}
}

func TestDayStringContainsDetails(t *testing.T) {
	day := Day{
		Date:    time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Weekday: "Maanantai",
		Lunch: Meal{
			Name:       "Kalat",
			Allergens:  []string{"L"},
			Components: []string{"Perunat", "Salaatti"},
		},
		Vegetarian: Meal{
			Name:       "Kasvispata",
			Allergens:  []string{"VEG"},
			Components: []string{"Riisi"},
		},
	}

	output := day.String()
	checks := []string{
		"Maanantai 1.12.2025",
		"Lounas: Kalat (L)",
		"Perunat, Salaatti",
		"Kasvislounas: Kasvispata (VEG)",
		"Riisi",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Fatalf("expected output to contain %q, got:\n%s", check, output)
		}
	}
}
