# household-financial-management

Household cash flow app: Laravel Go (beta, pinned in `go.mod`), Inertia, Svelte 5, Bun, SQLite. Hebrew (RTL) and English.

```sh
make deps     # once: packages, .env and app key
make run      # http://127.0.0.1:8080
make test
make browser  # click-through in the system Chrome
make backup   # copy of the database in data/backups
```

Local only: there is no login, so the server refuses non-loopback access.

## Using it

1. Settings: add members, accounts and cards. Exchange rates are fetched live.
2. `+` (or `n`) adds a one time entry, a recurring one, or a card's next bill.
3. Month, Year and Forecast pages report in ILS.

## Net worth

Assets and debts get a value per month; investments with a symbol are priced live (Yahoo Finance; only symbols are sent). The overview tracks progress to financial freedom.

To load the tracking spreadsheet into an empty net worth (add members first, so assets are matched to them):

```sh
go run . networth:import 'path/to/sheet.xlsx'
```

Add uninvested broker cash as an investment without a symbol, with price 1.

## API

JSON under `/api/v1`, described by `/api/v1/openapi.json`.

```sh
curl 'http://127.0.0.1:8080/api/v1/reports/month?month=2027-01'
curl -X POST http://127.0.0.1:8080/api/v1/entries \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: abc' \
  -d '{"name":"Groceries","amount":"120.50","currency":"ILS","date":"2027-01-03"}'
```
