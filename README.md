# palmia-lunch

Command-line tool and Go package for fetching the Järvenpään yhteiskoulu lunch menu from Palmia.

## Usage

```sh
go run ./cmd/lunch
```

Common flags:

- `-today` (default): Show today's menu.
- `-tomorrow`: Show tomorrow's menu.
- `-week`: Show the current week's menu.
- `-all`: Show all available weeks.
- `-day 5.12.2025`: Show a specific day (`2.1.2006` or `2.1.`).
- `-json`: Output data as JSON.

Examples:

```sh
go run ./cmd/lunch -week

go run ./cmd/lunch -day 5.12. -json
```

## Tests

```sh
go test ./...
```

The tests cover HTML parsing, menu lookup, formatting output, and date parsing for the CLI.
