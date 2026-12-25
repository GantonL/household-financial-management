package service

import (
	"context"
	"strconv"

	"household-financial-management/internal/domain"
	"household-financial-management/internal/i18n"
	"household-financial-management/internal/store"
)

// Snapshot is all data needed to render any view, loaded once per request.
type Snapshot struct {
	Today, Month string
	Entries      []domain.Entry
	Records      map[string][]store.Record // by resource, including soft deleted
}

func (s *Service) Snapshot(ctx context.Context) (*Snapshot, error) {
	if err := s.Materialize(ctx, s.horizon()); err != nil {
		return nil, err
	}
	d := &Snapshot{Today: s.Today(), Month: s.ThisMonth(), Records: map[string][]store.Record{}}
	for _, r := range Resources {
		if r.Table == "entries" {
			continue
		}
		rs, err := store.Select(ctx, s.db, r.Table, "1 ORDER BY id")
		if err != nil {
			return nil, err
		}
		d.Records[r.Name] = rs
	}
	rows, err := store.Select(ctx, s.db, "entries", "deleted_at IS NULL ORDER BY date, id")
	if err != nil {
		return nil, err
	}
	variable := d.VariableRules()
	for _, x := range rows {
		e := domain.Entry{
			ID: x.Int("id"), Kind: x.Str("kind"), Name: x.Str("name"), Date: x.Str("date"),
			Minor: x.Int("amount_minor"), ToMinor: x.Int("to_amount_minor"), Currency: x.Str("currency"),
			Member: x.Int("member_id"), Category: x.Int("category_id"), Account: x.Int("account_id"),
			ToAccount: x.Int("to_account_id"), Card: x.Int("card_id"), Rule: x.Int("rule_id"),
			Confirmed: x.Int("confirmed") == 1,
		}
		e.Expected = !e.Confirmed && (e.Date > d.Today || e.Card != 0 || variable[e.Rule])
		rate := x.Int("rate_micro")
		// Money that has not moved yet is valued at today's rate.
		if e.Expected {
			rate = d.Rate(e.Currency, rate)
		}
		e.Base = domain.Base(e.Minor, rate)
		d.Entries = append(d.Entries, e)
	}
	return d, nil
}

// Live returns the records of a resource that are not deleted.
func (d *Snapshot) Live(resource string) (out []store.Record) {
	for _, r := range d.Records[resource] {
		if r["deleted_at"] == nil {
			out = append(out, r)
		}
	}
	return out
}

// Label names a referenced record, even a deleted one.
func (d *Snapshot) Label(resource string, id int64, lang i18n.Lang) string {
	for _, r := range d.Records[resource] {
		if r.Int("id") == id {
			if resource == "categories" {
				return r.Str("name_" + string(lang))
			}
			return r.Str("name")
		}
	}
	return ""
}

func (d *Snapshot) Rate(currency string, fallback int64) int64 {
	best := ""
	for _, r := range d.Live("rates") {
		if r.Str("currency") == currency && r.Str("as_of") >= best {
			best, fallback = r.Str("as_of"), r.Int("rate_micro")
		}
	}
	if currency == domain.BaseCurrency {
		return domain.RateScale
	}
	return fallback
}

// Currencies are the base currency and every currency with a rate.
func (d *Snapshot) Currencies() []string {
	out := []string{domain.BaseCurrency}
	seen := map[string]bool{}
	for _, r := range d.Live("rates") {
		if c := r.Str("currency"); !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func (d *Snapshot) VariableRules() map[int64]bool {
	out := map[int64]bool{}
	for _, r := range d.Records["recurring"] {
		out[r.Int("id")] = r.Int("variable") == 1
	}
	return out
}

// Balance is the household total at the end of date, in the base currency.
func (d *Snapshot) Balance(date string) (total int64) {
	for _, a := range d.Live("accounts") {
		total += domain.Base(a.Int("opening_minor"), d.Rate(a.Str("currency"), domain.RateScale))
	}
	for _, e := range d.Entries {
		if e.Date > date {
			continue
		}
		switch e.Kind {
		case domain.Income:
			total += e.Base
		case domain.Expense:
			total -= e.Base
		}
	}
	return total
}

// AccountBalance is one account's balance today, in its own currency.
func (d *Snapshot) AccountBalance(account store.Record) int64 {
	id, currency := account.Int("id"), account.Str("currency")
	rate := d.Rate(currency, domain.RateScale)
	own := func(e domain.Entry) int64 {
		if e.Currency == currency {
			return e.Minor
		}
		return int64(float64(e.Base) * domain.RateScale / float64(rate))
	}
	total := account.Int("opening_minor")
	for _, e := range d.Entries {
		if e.Date > d.Today {
			continue
		}
		if e.Account == id {
			if e.Kind == domain.Income {
				total += own(e)
			} else {
				total -= own(e)
			}
		}
		if e.ToAccount == id {
			if e.ToMinor != 0 {
				total += e.ToMinor
			} else {
				total += own(e)
			}
		}
	}
	return total
}

// MemberEntries filters by member: "" is everyone, "0" the household itself.
func (d *Snapshot) MemberEntries(member string) []domain.Entry {
	id, err := strconv.ParseInt(member, 10, 64)
	if err != nil {
		return d.Entries
	}
	var out []domain.Entry
	for _, e := range d.Entries {
		if e.Member == id {
			out = append(out, e)
		}
	}
	return out
}

// Settings are the user adjustable preferences.
type Settings struct {
	ForecastMonths int
	Effects        bool
}

func (s *Service) Settings(ctx context.Context) (Settings, error) {
	out := Settings{ForecastMonths: 3, Effects: true}
	rs, err := store.Select(ctx, s.db, "settings", "1")
	if err != nil {
		return out, err
	}
	for _, r := range rs {
		switch r.Str("key") {
		case "forecast_months":
			if n, err := strconv.Atoi(r.Str("value")); err == nil {
				out.ForecastMonths = n
			}
		case "effects":
			out.Effects = r.Str("value") == "1"
		}
	}
	return out, nil
}

func (s *Service) SaveSettings(ctx context.Context, v Settings) error {
	if v.ForecastMonths < 1 || v.ForecastMonths > 24 {
		return &Invalid{"forecast_months", "error.range"}
	}
	effects := "0"
	if v.Effects {
		effects = "1"
	}
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO settings VALUES ('forecast_months', ?), ('effects', ?)",
		strconv.Itoa(v.ForecastMonths), effects)
	return err
}

type PastForecast struct {
	Month             string
	Predicted, Actual domain.Totals
}

// Forecast predicts next month, remembers the prediction and returns how
// earlier predictions compared with what happened.
func (s *Service) Forecast(ctx context.Context, lang i18n.Lang) (domain.Forecast, []PastForecast, error) {
	var none domain.Forecast
	settings, err := s.Settings(ctx)
	if err != nil {
		return none, nil, err
	}
	d, err := s.Snapshot(ctx)
	if err != nil {
		return none, nil, err
	}
	cards, categories := map[int64]string{}, map[int64]string{0: i18n.T(i18n.With(ctx, lang), "category.none")}
	for _, c := range d.Live("cards") {
		cards[c.Int("id")] = c.Str("name")
	}
	for _, c := range d.Records["categories"] {
		categories[c.Int("id")] = c.Str("name_" + string(lang))
	}
	f := domain.Predict(domain.ForecastInput{
		Entries: d.Entries, Target: domain.AddMonths(d.Month, 1), CurrentMonth: d.Month,
		History: settings.ForecastMonths, Cards: cards, VariableRules: d.VariableRules(),
		Categories: categories, Balance: d.Balance(domain.MonthEnd(d.Month)),
	})
	if len(f.Lines) > 0 {
		if _, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO forecasts VALUES (?, ?, ?)", f.Month, f.Total.Income, f.Total.Expense); err != nil {
			return none, nil, err
		}
	}
	rows, err := store.Select(ctx, s.db, "forecasts", "month < ? ORDER BY month DESC LIMIT 12", d.Month)
	if err != nil {
		return none, nil, err
	}
	var past []PastForecast
	for _, r := range rows {
		m := r.Str("month")
		past = append(past, PastForecast{m, domain.Totals{Income: r.Int("income_minor"), Expense: r.Int("expense_minor")}, domain.MonthTotals(d.Entries, m)})
	}
	return f, past, nil
}
