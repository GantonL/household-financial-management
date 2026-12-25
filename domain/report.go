package domain

import (
	"cmp"
	"slices"
)

const (
	Income   = "income"
	Expense  = "expense"
	Transfer = "transfer"
)

// Entry is one cash flow event. Base is the amount in BaseCurrency.
type Entry struct {
	ID, Member, Category, Account, ToAccount, Card, Rule int64
	Kind, Name, Date, Currency                           string
	Minor, ToMinor, Base                                 int64
	Confirmed, Expected                                  bool
}

type Totals struct {
	Income  int64 `json:"income_minor"`
	Expense int64 `json:"expense_minor"`
}

func (t Totals) Net() int64 { return t.Income - t.Expense }

// Add counts e; transfers move money between own accounts and are ignored.
func (t *Totals) Add(e Entry) {
	switch e.Kind {
	case Income:
		t.Income += e.Base
	case Expense:
		t.Expense += e.Base
	}
}

func MonthTotals(entries []Entry, month string) (t Totals) {
	for _, e := range entries {
		if MonthOf(e.Date) == month {
			t.Add(e)
		}
	}
	return t
}

type MonthSummary struct {
	Month string `json:"month"`
	Totals
}

type YearReport struct {
	Year      string          `json:"year"`
	Months    []MonthSummary  `json:"months"`
	Average   Totals          `json:"average"`
	Averaged  int             `json:"averaged_months"`
	ByExpense map[int64]int64 `json:"expense_by_category"`
}

// Year averages only completed months since the first recorded entry.
func Year(entries []Entry, year, currentMonth string) YearReport {
	r := YearReport{Year: year, ByExpense: map[int64]int64{}}
	first := ""
	for _, e := range entries {
		if m := MonthOf(e.Date); first == "" || m < first {
			first = m
		}
		if e.Kind == Expense && e.Date[:4] == year {
			r.ByExpense[e.Category] += e.Base
		}
	}
	var sum Totals
	for i := range 12 {
		m := AddMonths(year+"-01", i)
		t := MonthTotals(entries, m)
		r.Months = append(r.Months, MonthSummary{m, t})
		if first != "" && m >= first && m < currentMonth {
			sum.Income += t.Income
			sum.Expense += t.Expense
			r.Averaged++
		}
	}
	if n := int64(r.Averaged); n > 0 {
		r.Average = Totals{sum.Income / n, sum.Expense / n}
	}
	return r
}

// Line is one forecast item. Low and High bound estimated amounts.
type Line struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Amount    int64  `json:"amount_minor"`
	Low       int64  `json:"low_minor"`
	High      int64  `json:"high_minor"`
	Estimated bool   `json:"estimated"`
	Category  int64  `json:"category_id,omitempty"`
}

type Forecast struct {
	Month   string `json:"month"`
	Lines   []Line `json:"lines"`
	Total   Totals `json:"total"`
	Low     int64  `json:"net_low_minor"`
	High    int64  `json:"net_high_minor"`
	Balance int64  `json:"projected_balance_minor"`
}

func median(v []int64) (mid, low, high int64) {
	if len(v) == 0 {
		return 0, 0, 0
	}
	s := slices.Sorted(slices.Values(v))
	n := len(s)
	return (s[(n-1)/2] + s[n/2]) / 2, s[0], s[n-1]
}

type ForecastInput struct {
	Entries       []Entry
	Target        string // month being predicted
	CurrentMonth  string
	History       int // completed months used for estimates
	Cards         map[int64]string
	VariableRules map[int64]bool
	Categories    map[int64]string
	Balance       int64 // expected balance at the end of the month before Target
}

// Predict combines entries already known for the target month with estimates for
// missing card bills, variable recurring amounts and irregular spending.
func Predict(in ForecastInput) Forecast {
	f := Forecast{Month: in.Target}
	history := map[string]bool{}
	first := in.CurrentMonth
	for _, e := range in.Entries {
		first = min(first, MonthOf(e.Date))
	}
	for i := 1; i <= in.History; i++ {
		if m := AddMonths(in.CurrentMonth, -i); m >= first {
			history[m] = true
		}
	}

	past := slices.Clone(in.Entries)
	slices.SortFunc(past, func(a, b Entry) int { return cmp.Compare(b.Date, a.Date) })
	lastAmounts := func(match func(Entry) bool) (out []int64) {
		for _, e := range past {
			if MonthOf(e.Date) <= in.CurrentMonth && match(e) && len(out) < in.History {
				out = append(out, e.Base)
			}
		}
		return out
	}

	billed := map[int64]bool{}
	knownIrregular := map[int64]int64{}
	for _, e := range in.Entries {
		if MonthOf(e.Date) != in.Target || e.Kind == Transfer {
			continue
		}
		l := Line{Name: e.Name, Kind: e.Kind, Amount: e.Base, Low: e.Base, High: e.Base}
		if e.Card != 0 {
			billed[e.Card] = true
		} else if e.Rule == 0 && e.Kind == Expense {
			knownIrregular[e.Category] += e.Base
		}
		if !e.Confirmed && e.Rule != 0 && in.VariableRules[e.Rule] {
			samples := lastAmounts(func(p Entry) bool { return p.Rule == e.Rule && p.Confirmed })
			if len(samples) > 0 {
				l.Amount, l.Low, l.High = median(samples)
				l.Estimated = true
			}
		}
		f.Lines = append(f.Lines, l)
	}

	for card, name := range in.Cards {
		if billed[card] {
			continue
		}
		if s := lastAmounts(func(e Entry) bool { return e.Card == card }); len(s) > 0 {
			mid, low, high := median(s)
			f.Lines = append(f.Lines, Line{Name: name, Kind: Expense, Amount: mid, Low: low, High: high, Estimated: true})
		}
	}

	monthly := map[int64]map[string]int64{}
	for _, e := range in.Entries {
		if m := MonthOf(e.Date); history[m] && e.Kind == Expense && e.Card == 0 && e.Rule == 0 {
			if monthly[e.Category] == nil {
				monthly[e.Category] = map[string]int64{}
			}
			monthly[e.Category][m] += e.Base
		}
	}
	for category, sums := range monthly {
		var samples []int64
		for m := range history {
			samples = append(samples, sums[m])
		}
		mid, low, high := median(samples)
		known := knownIrregular[category]
		if high > known {
			f.Lines = append(f.Lines, Line{
				Name: in.Categories[category], Kind: Expense, Category: category, Estimated: true,
				Amount: max(mid-known, 0), Low: max(low-known, 0), High: high - known,
			})
		}
	}

	slices.SortFunc(f.Lines, func(a, b Line) int {
		if a.Amount != b.Amount {
			return int(min(max(b.Amount-a.Amount, -1), 1))
		}
		return cmp.Compare(a.Name, b.Name)
	})
	for _, l := range f.Lines {
		if l.Kind == Income {
			f.Total.Income += l.Amount
			f.Low += l.Low
			f.High += l.High
		} else {
			f.Total.Expense += l.Amount
			f.Low -= l.High
			f.High -= l.Low
		}
	}
	f.Balance = in.Balance + f.Total.Net()
	return f
}
