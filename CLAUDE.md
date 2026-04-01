# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run the CLI
go run ./cmd/lunch [options]
go run ./cmd/lunch -week
go run ./cmd/lunch -day 2.4.
go run ./cmd/lunch -json

# Run all tests
go test ./...

# Run a single test
go test ./lunch/ -run TestFetchFromURLParsesMenu
go test ./cmd/lunch/ -run TestParseUserDateFullDate

# Format code
gofmt -w .
```

## Architecture

Two packages:

- **`lunch/`** — core library. `Fetch()` / `FetchFromURL(url)` HTTP-GETs the Palmia page, parses it with goquery, and returns a `*Menu`. Menu lookup methods: `GetDay(date)`, `GetToday()`, `GetCurrentWeek()`.
- **`cmd/lunch/`** — CLI wrapper. Parses flags, calls `lunch.Fetch()`, prints text or JSON.

### Parsing approach

The HTML has `.week-wrapper[data-language='FI']` elements (one per week); only Finnish variants are parsed. Each contains `.menu-list-day` elements with a `data-date="2006-01-02"` attribute. Within each day, `li[data-meal]` elements hold meal items — `.meal-of-day` identifies type ("Lounas" or "Kasvislounas"), and `.meal-name` contains the name text with allergen codes in `<strong>` tags.

The hardcoded default URL targets Järvenpään yhteiskoulu: `https://ruoka.palmia.fi/fi/ravintola/ravintola/jarvenpaan-yhteiskoulu/`

### Key data types

`Meal` → `Day` → `Week` → `Menu`. All implement `String()` for text output and carry JSON tags for `-json` mode.
