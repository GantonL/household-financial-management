---
name: household-finance
description: Query the local household cash flow and net worth API to answer affordability, forecast, and spending questions. Use when the user asks about their money, budget, savings, vacation or large purchase, recurring bills, categories, net worth, or financial freedom.
---

# Household finance API

The app runs locally on `http://127.0.0.1:8080` with no login. All amounts are decimal ILS strings (positive, in shekels); months are `YYYY-MM`.

## Start / check

```sh
curl -sf http://127.0.0.1:8080/api/v1/summary >/dev/null || (make run &)
```

The server refuses non-loopback hosts. Start it with `DATABASE_URL=sqlite:data/household.db ./app serve` (or `make run`). Never edit `data/household.db` directly.

## Endpoints

| Endpoint | Use |
|---|---|
| `GET /api/v1/summary` | Start here: current balances, last month and 12-month average, cards, members, net worth, goal |
| `POST /api/v1/projection` | **Affordability / what-if**: month-by-month expected, low and high net and balance, with scenario costs or income |
| `GET /api/v1/projection` | Same without scenario |
| `GET /api/v1/reports/spending?from=YYYY-MM&to=YYYY-MM&lang=he` | Actual income/expense by category and top names |
| `GET /api/v1/networth` | Assets by category, liquid worth, financial freedom goal |
| `GET /api/v1/reports/month?month=YYYY-MM` | One month's income/expense/net |
| `GET /api/v1/reports/year?year=YYYY` | All months of a year and averages |
| `GET /api/v1/forecast` | Next month's estimate |
| `GET /api/v1/openapi.json` | Full schema including CRUD endpoints |

Add `?lang=he` (default) or `?lang=en` for category and member names.

## Answering "can we afford X in month Y?"

1. Call `/api/v1/summary` for context.
2. Call `POST /api/v1/projection` with `from` (next month), `until` (at least one month after the event), and the hypothetical event in `scenario`:

```sh
curl -s -X POST 'http://127.0.0.1:8080/api/v1/projection?lang=he' \
  -H 'Content-Type: application/json' \
  -d '{"from":"2027-01","until":"2027-12","scenario":[
    {"month":"2027-08","name":"vacation","kind":"expense","amount":"27500","low":"25000","high":"30000"}
  ]}'
```

`scenario` items: `month`, `name`, `kind` (`expense`, `income`, `transfer`), `amount`, optional `low`/`high`. Nothing is saved.

3. Read `months[]`: `income`, `expense`, `net`, `net_low`, `net_high`, `projected_balance`, `projected_balance_low`, `projected_balance_high`. Use `lowest_net`, `lowest_net_month`, `lowest_balance_low`, `lowest_balance_low_month`, `end_balance`, `all_positive_net`, `all_positive_low_net`, and `assumptions`.
4. Answer with a **range**, not a single number: expected saving, worst-case (`projected_balance_low`), the tightest month, and the assumptions. The low/high replay whole historical months together, so they are not a sum of independent worst cases. If the user gives a minimum monthly saving or cash buffer, compare it against `net_low` and `projected_balance_low`.

## Rules

- **Do the math via the API, not from raw entries.** Use `/api/v1/reports/spending` for "where did the money go", never invent category splits.
- Read-only by default. The API also has `POST`/`PATCH`/`DELETE` on `/api/v1/entries`, `/api/v1/recurring`, etc. **Ask for explicit confirmation before any write**, and send an `Idempotency-Key` header for POSTs.
- State the currency, the period, and that projections are estimates based on the last few completed months (see `assumptions`). Real one-off expenses (car, medical) can swing a month widely.
- Future card bills and variable recurring amounts are estimated; retired cards are excluded. Card bills are stored as lump sums, so category breakdowns inside a card are not available.
- Use `lang=he` names when answering in Hebrew.
