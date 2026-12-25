package service

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/domain"
	"app/store"
)

// Holding is a position with its current price and worth in the base currency.
type Holding struct {
	ID, Asset              int64
	Name, Symbol, Currency string
	Quantity               int64 // 8 decimals
	Price                  int64 // per unit, 6 decimals; 0 when unknown
	PriceCurrency          string
	Value, Cost            int64 // base minor units
}

// Portfolio is everything the net worth screens show.
type Portfolio struct {
	Assets   []domain.Asset
	Holdings []Holding
	Computed map[int64]bool // assets valued from their holdings
	Live     bool           // false when a price could not be refreshed
	Unpriced bool           // a holding has no price at all
}

type storedValue struct{ minor, rate int64 }

func (s *Service) assetValues(ctx context.Context, q store.Querier) (map[int64]map[string]storedValue, error) {
	rows, err := store.Select(ctx, q, "asset_values", "1")
	if err != nil {
		return nil, err
	}
	out := map[int64]map[string]storedValue{}
	for _, r := range rows {
		id := r.Int("asset_id")
		if out[id] == nil {
			out[id] = map[string]storedValue{}
		}
		out[id][r.Str("month")] = storedValue{r.Int("value_minor"), r.Int("rate_micro")}
	}
	return out, nil
}

func latest(values map[string]storedValue, month string) (storedValue, bool) {
	best := ""
	for m := range values {
		if m <= month && m > best {
			best = m
		}
	}
	return values[best], best != ""
}

func saveValue(ctx context.Context, q store.Querier, asset int64, month string, minor, rate int64) error {
	_, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO asset_values VALUES (?, ?, ?, ?)", asset, month, minor, rate)
	return err
}

// Portfolio values every asset. Past months are as recorded; the current month
// uses live prices and rates, and holdings values are recorded so they freeze
// once the month is over.
func (s *Service) Portfolio(ctx context.Context, d *Snapshot) (*Portfolio, error) {
	values, err := s.assetValues(ctx, db.From(ctx))
	if err != nil {
		return nil, err
	}
	p := &Portfolio{Computed: map[int64]bool{}}
	var symbols []string
	for _, h := range d.Live("holdings") {
		if h.Str("symbol") != "" {
			symbols = append(symbols, h.Str("symbol"))
		}
	}
	quotes, live, err := s.Prices(ctx, symbols)
	if err != nil {
		return nil, err
	}
	p.Live = live

	alive := map[int64]bool{}
	for _, a := range d.Live("assets") {
		alive[a.Int("id")] = true
	}
	sums, incomplete := map[int64]int64{}, map[int64]bool{}
	for _, r := range d.Live("holdings") {
		h := Holding{
			ID: r.Int("id"), Asset: r.Int("asset_id"), Name: r.Str("name"), Symbol: r.Str("symbol"),
			Currency: r.Str("currency"), Quantity: r.Int("quantity_e8"),
			Price: r.Int("price_micro"), PriceCurrency: r.Str("currency"),
		}
		if !alive[h.Asset] {
			continue
		}
		if q, ok := quotes[h.Symbol]; ok && d.Rate(q.Currency, 0) > 0 {
			h.Price, h.PriceCurrency = q.PriceMicro, q.Currency
		}
		h.Value = domain.HoldingValue(h.Quantity, h.Price, d.Rate(h.PriceCurrency, 0))
		h.Cost = domain.HoldingValue(h.Quantity, r.Int("cost_micro"), d.Rate(h.Currency, 0))
		if h.Price == 0 {
			incomplete[h.Asset], p.Unpriced = true, true
		}
		sums[h.Asset] += h.Value
		p.Holdings = append(p.Holdings, h)
	}

	for _, r := range d.Records["assets"] {
		id := r.Int("id")
		a := domain.Asset{
			ID: id, Name: r.Str("name"), Category: r.Str("category"),
			Liquid: r.Int("liquid") == 1, Included: r.Int("included") == 1, Values: map[string]int64{},
		}
		for month, v := range values[id] {
			a.Values[month] = domain.Base(v.minor, v.rate)
		}
		if deleted := r.Str("deleted_at"); deleted != "" {
			// History stays; the asset is worth nothing from its removal on.
			for month := range a.Values {
				if month >= deleted[:7] {
					delete(a.Values, month)
				}
			}
			if len(a.Values) > 0 {
				a.Values[deleted[:7]] = 0
				p.Assets = append(p.Assets, a)
			}
			continue
		}
		rate := d.Rate(r.Str("currency"), domain.RateScale)
		if v, ok := latest(values[id], d.Month); ok {
			a.Values[d.Month] = domain.Base(v.minor, rate)
		}
		if sum, ok := sums[id]; ok && !incomplete[id] {
			p.Computed[id] = true
			a.Values[d.Month] = sum
			own := int64(float64(sum) * domain.RateScale / float64(rate))
			if err := saveValue(ctx, db.From(ctx), id, d.Month, own, rate); err != nil {
				return nil, err
			}
		}
		p.Assets = append(p.Assets, a)
	}
	return p, nil
}

// ValueInputs are the recorded values as of month, in each asset's currency.
func (s *Service) ValueInputs(ctx context.Context, month string) (map[int64]int64, error) {
	values, err := s.assetValues(ctx, db.From(ctx))
	if err != nil {
		return nil, err
	}
	out := map[int64]int64{}
	for id, v := range values {
		if x, ok := latest(v, month); ok {
			out[id] = x.minor
		}
	}
	return out, nil
}

// ValueMonth is the given month if values may be recorded for it, else this month.
func (s *Service) ValueMonth(ctx context.Context, month string) string {
	if domain.ValidMonth(month) && month >= "2000-01" && month <= s.ThisMonth(ctx) {
		return month
	}
	return s.ThisMonth(ctx)
}

// SaveValues records what assets were worth at the end of month. Blank values
// are left as they are.
func (s *Service) SaveValues(ctx context.Context, month string, in Input) error {
	if month != s.ValueMonth(ctx, month) {
		return &Invalid{"month", "error.date"}
	}
	field := money("amount", "value_minor")
	field.Zero = true
	return s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		values, err := s.assetValues(ctx, tx)
		if err != nil {
			return err
		}
		for key, raw := range in {
			id, err := strconv.ParseInt(key, 10, 64)
			if err != nil {
				continue
			}
			asset, err := store.Get(ctx, tx, "assets", id)
			if err != nil {
				return err
			}
			v, err := s.parse(ctx, tx, field, raw)
			if err != nil {
				return err
			}
			if v == nil {
				continue
			}
			rate := LiveRates(ctx).Rate(asset.Str("currency"), domain.RateScale)
			// A corrected past month keeps the rate it was recorded at.
			if old, ok := values[id][month]; ok && month < s.ThisMonth(ctx) {
				rate = old.rate
			}
			if err := saveValue(ctx, tx, id, month, v.(int64), rate); err != nil {
				return err
			}
		}
		return nil
	})
}

// GoalFields are the editable inputs of the financial independence goal. A
// blank expense or saving follows the cash flow.
var GoalFields = []Field{
	money("monthly_expense", "goal.monthly_expense"),
	{Name: "withdrawal_rate", Column: "goal.withdrawal_rate", Type: Decimal, Places: 2, Default: "4"},
	{Name: "return_rate", Column: "goal.return_rate", Type: Decimal, Places: 2, Zero: true, Default: "5"},
	{Name: "monthly_saving", Column: "goal.monthly_saving", Type: Money, Places: 2, Zero: true},
}

// Goal returns the plan and the saved inputs behind it.
func (s *Service) Goal(ctx context.Context, d *Snapshot) (domain.Goal, map[string]string, error) {
	rows, err := store.Select(ctx, db.From(ctx), "settings", "key LIKE 'goal.%'")
	if err != nil {
		return domain.Goal{}, nil, err
	}
	saved := map[string]string{}
	for _, r := range rows {
		saved[r.Str("key")] = r.Str("value")
	}
	values := map[string]int64{}
	inputs := map[string]string{}
	for _, f := range GoalFields {
		raw := saved[f.Column]
		if raw == "" {
			raw = f.Default
		}
		inputs[f.Name] = raw
		if raw != "" {
			values[f.Name], _ = domain.ParseDecimal(raw, f.Places)
		}
	}
	average := averageTotals(d, 12)
	if inputs["monthly_expense"] == "" {
		values["monthly_expense"] = average.Expense
	}
	if inputs["monthly_saving"] == "" {
		values["monthly_saving"] = max(average.Net(), 0)
	}
	return domain.Goal{
		MonthlyExpense: values["monthly_expense"], MonthlySaving: values["monthly_saving"],
		WithdrawalBP: values["withdrawal_rate"], ReturnBP: values["return_rate"],
	}, inputs, nil
}

// averageTotals averages the completed months, up to n back, that have entries.
func averageTotals(d *Snapshot, n int) (out domain.Totals) {
	month, err := time.Parse(domain.MonthLayout, d.Month)
	if err != nil {
		return out
	}
	count := int64(0)
	for i := 1; i <= n; i++ {
		t := domain.MonthTotals(d.Entries, month.AddDate(0, -i, 0).Format(domain.MonthLayout))
		if t.Income == 0 && t.Expense == 0 {
			continue
		}
		out.Income, out.Expense, count = out.Income+t.Income, out.Expense+t.Expense, count+1
	}
	if count > 0 {
		out.Income, out.Expense = out.Income/count, out.Expense/count
	}
	return out
}

// SaveGoal validates and stores the goal inputs.
func (s *Service) SaveGoal(ctx context.Context, in Input) error {
	return s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		for _, f := range GoalFields {
			raw, ok := in[f.Name]
			if !ok {
				continue
			}
			v, err := s.parse(ctx, tx, f, raw)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT OR REPLACE INTO settings VALUES (?, ?)", f.Column, f.Display(v)); err != nil {
				return err
			}
		}
		return nil
	})
}
