package main

import (
	"testing"
	"time"
)

func TestParseUserDateFullDate(t *testing.T) {
	date, err := parseUserDate("5.12.2024")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if date.Year() != 2024 || date.Month() != time.December || date.Day() != 5 {
		t.Fatalf("unexpected date parsed: %v", date)
	}
}

func TestParseUserDateShortDate(t *testing.T) {
	date, err := parseUserDate("5.12.")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	currentYear := time.Now().Year()
	if date.Year() != currentYear || date.Month() != time.December || date.Day() != 5 {
		t.Fatalf("expected date in current year %d, got %v", currentYear, date)
	}
}

func TestParseUserDateInvalid(t *testing.T) {
	if _, err := parseUserDate("not-a-date"); err == nil {
		t.Fatalf("expected error for invalid date")
	}
}
