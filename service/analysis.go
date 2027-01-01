package service

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"app/domain"
)

// Decimal formats minor units as a decimal string for API consumers.
func MoneyText(minor int64) string { return domain.Decimal(minor, 2) }

type ScenarioValues struct {
	Month  string `json:"month"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Amount string `json:"amount"`
	Low    string `json:"low"`
	High   string `json:"high"`
}

type AccountBalance struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Currency string `json:"currency"`
	Balance  string `json:"balance"`
}

type Summary struct {
	Today            string           `json:"today"`
	Month            string           `json:"month"`
	DataThrough      string           `json:"data_through"`
	Currency         string           `json:"currency"`
	CashBalance      string           `json:"cash_balance"`
	Accounts         []AccountBalance `json:"accounts"`
	Cards            []string         `json:"cards"`
	Members          []string         `json:"members"`
	LastMonth        MonthValues      `json:"last_month"`
	Average          MonthValues      `json:"average"`
	ForecastMonths   int              `json:"forecast_months"`
	NetWorth         string           `json:"net_worth"`
	LiquidNetWorth   string           `json:"liquid_net_worth"`
	GoalTarget       string           `json:"goal_target"`
	GoalReachedMonth string           `json:"goal_reached_month,omitempty"`
}

type MonthValues struct {
	Month   string `json:"month,omitempty"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
	Net     string `json:"net"`
}

// Summary is a compact snapshot for an external agent to orient itself.
func (s *Service) Summary(ctx context.Context) (Summary, error) {
	d, err := s.Snapshot(ctx)
	if err != nil {
		return Summary{}, err
	}
	settings, err := s.Settings(ctx)
	if err != nil {
		return Summary{}, err
	}
	goal, _, err := s.Goal(ctx, d)
	if err != nil {
		return Summary{}, err
	}
	p, err := s.Portfolio(ctx, d)
	if err != nil {
		return Summary{}, err
	}
	history := domain.History(p.Assets, d.Month)
	var worth, liquid int64
	if len(history) > 0 {
		worth, liquid = history[len(history)-1].Total, history[len(history)-1].Liquid
	}
	through := ""
	for _, e := range d.Entries {
		if e.Confirmed && e.Date > through {
			through = e.Date
		}
	}
	avg := averageTotals(d, 12)
	last := domain.MonthTotals(d.Entries, domain.AddMonths(d.Month, -1))
	out := Summary{
		Today: d.Today, Month: d.Month, DataThrough: through, Currency: domain.BaseCurrency,
		CashBalance: MoneyText(d.Balance(domain.MonthEnd(d.Month))), ForecastMonths: settings.ForecastMonths,
		LastMonth: MonthValues{domain.AddMonths(d.Month, -1), MoneyText(last.Income), MoneyText(last.Expense), MoneyText(last.Net())},
		Average:   MonthValues{"", MoneyText(avg.Income), MoneyText(avg.Expense), MoneyText(avg.Net())},
		NetWorth:  MoneyText(worth), LiquidNetWorth: MoneyText(liquid), GoalTarget: MoneyText(goal.Target()),
	}
	for _, a := range d.Live("accounts") {
		out.Accounts = append(out.Accounts, AccountBalance{
			a.Int("id"), a.Str("name"), a.Str("kind"), a.Str("currency"),
			MoneyText(d.AccountBalance(a)),
		})
	}
	for _, c := range d.Live("cards") {
		out.Cards = append(out.Cards, c.Str("name"))
	}
	for _, m := range d.Live("members") {
		out.Members = append(out.Members, m.Str("name"))
	}
	if goal.MonthlyExpense > 0 {
		if months, ok := goal.Project(liquid); ok && len(months) == 0 {
			out.GoalReachedMonth = d.Month
		} else if ok {
			out.GoalReachedMonth = domain.AddMonths(d.Month, len(months))
		}
	}
	return out, nil
}

// Projection builds a multi-month scenario from the current snapshot without
// writing anything to the database.
func (s *Service) Projection(ctx context.Context, locale, from, until string, history int, scenario []ScenarioValues) (domain.Projection, error) {
	d, err := s.Snapshot(ctx)
	if err != nil {
		return domain.Projection{}, err
	}
	settings, err := s.Settings(ctx)
	if err != nil {
		return domain.Projection{}, err
	}
	if from == "" {
		from = domain.AddMonths(d.Month, 1)
	}
	if until == "" {
		until = domain.AddMonths(from, 11)
	}
	if !domain.ValidMonth(from) || from <= d.Month {
		return domain.Projection{}, &Invalid{"from", "error.date"}
	}
	if !domain.ValidMonth(until) || until < from {
		return domain.Projection{}, &Invalid{"until", "error.date"}
	}
	if history <= 0 {
		history = max(settings.ForecastMonths, 6)
	}
	cards, categories := map[int64]string{}, map[int64]string{0: "Other"}
	for _, c := range d.Live("cards") {
		cards[c.Int("id")] = c.Str("name")
	}
	for _, c := range d.Records["categories"] {
		categories[c.Int("id")] = c.Str("name_" + locale)
	}
	items := make([]domain.ScenarioItem, 0, len(scenario))
	for _, s := range scenario {
		if !domain.ValidMonth(s.Month) {
			return domain.Projection{}, &Invalid{"month", "error.date"}
		}
		if s.Kind != domain.Income && s.Kind != domain.Expense && s.Kind != domain.Transfer {
			return domain.Projection{}, &Invalid{"kind", "error.choice"}
		}
		item := domain.ScenarioItem{Month: s.Month, Name: s.Name, Kind: s.Kind}
		var err error
		item.Amount, err = domain.ParseDecimal(s.Amount, 2)
		if err != nil || item.Amount < 0 {
			return domain.Projection{}, &Invalid{"amount", "error.money"}
		}
		if s.Low != "" {
			item.Low, err = domain.ParseDecimal(s.Low, 2)
			if err != nil || item.Low < 0 {
				return domain.Projection{}, &Invalid{"low", "error.money"}
			}
		}
		if s.High != "" {
			item.High, err = domain.ParseDecimal(s.High, 2)
			if err != nil || item.High < 0 {
				return domain.Projection{}, &Invalid{"high", "error.money"}
			}
		}
		items = append(items, item)
	}
	return domain.Project(domain.ProjectionInput{
		Entries: d.Entries, From: from, Until: until, CurrentMonth: d.Month, History: history,
		Cards: cards, VariableRules: d.VariableRules(), Categories: categories,
		Balance: d.Balance(domain.MonthEnd(domain.AddMonths(from, -1))), Scenario: items,
	}), nil
}

type SpendingRow struct {
	Category string `json:"category,omitempty"`
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	Count    int    `json:"count,omitempty"`
	Share    string `json:"share_percent,omitempty"`
}

type SpendingReport struct {
	From         string        `json:"from"`
	To           string        `json:"to"`
	Currency     string        `json:"currency"`
	Months       int           `json:"months"`
	TotalIncome  string        `json:"total_income"`
	TotalExpense string        `json:"total_expense"`
	ByCategory   []SpendingRow `json:"by_category"`
	TopNames     []SpendingRow `json:"top_names"`
}

// Spending groups actual expenses by category and by name over a month range.
func (s *Service) Spending(ctx context.Context, from, to, locale string) (SpendingReport, error) {
	d, err := s.Snapshot(ctx)
	if err != nil {
		return SpendingReport{}, err
	}
	if from == "" {
		from = domain.AddMonths(d.Month, -12)
	}
	if to == "" {
		to = domain.AddMonths(d.Month, -1)
	}
	if !domain.ValidMonth(from) || !domain.ValidMonth(to) || from > to {
		return SpendingReport{}, &Invalid{"from", "error.date"}
	}
	cats := map[int64]string{}
	for _, c := range d.Records["categories"] {
		cats[c.Int("id")] = c.Str("name_" + locale)
	}
	byCat, byName := map[int64]int64{}, map[string]struct {
		amount int64
		count  int
	}{}
	var income, expense int64
	months := map[string]bool{}
	for _, e := range d.Entries {
		if !e.Confirmed {
			continue
		}
		m := domain.MonthOf(e.Date)
		if m < from || m > to {
			continue
		}
		months[m] = true
		switch e.Kind {
		case domain.Income:
			income += e.Base
		case domain.Expense:
			expense += e.Base
			byCat[e.Category] += e.Base
			name := e.Name
			if e.Card != 0 {
				name = d.Label("cards", e.Card, locale)
			}
			k := cats[e.Category] + "\x00" + name
			v := byName[k]
			v.amount += e.Base
			v.count++
			byName[k] = v
		}
	}
	out := SpendingReport{
		From: from, To: to, Currency: domain.BaseCurrency, Months: len(months),
		TotalIncome: MoneyText(income), TotalExpense: MoneyText(expense),
	}
	for id, amount := range byCat {
		share := ""
		if expense > 0 {
			share = strconv.FormatFloat(float64(amount)*100/float64(expense), 'f', 1, 64)
		}
		out.ByCategory = append(out.ByCategory, SpendingRow{cats[id], "", MoneyText(amount), 0, share})
	}
	for k, v := range byName {
		cat, name, _ := strings.Cut(k, "\x00")
		out.TopNames = append(out.TopNames, SpendingRow{cat, name, MoneyText(v.amount), v.count, ""})
	}
	sortRows(out.ByCategory)
	sortRows(out.TopNames)
	if len(out.TopNames) > 30 {
		out.TopNames = out.TopNames[:30]
	}
	return out, nil
}

type GoalReport struct {
	Target         string `json:"target"`
	MonthlyExpense string `json:"monthly_expense"`
	MonthlySaving  string `json:"monthly_saving"`
	WithdrawalRate string `json:"withdrawal_rate"`
	ReturnRate     string `json:"return_rate"`
	LiquidPercent  string `json:"liquid_percent"`
	TotalPercent   string `json:"total_percent"`
	MonthsCovered  int64  `json:"months_covered"`
	ReachedMonth   string `json:"reached_month,omitempty"`
}

type NetWorthReport struct {
	Month       string        `json:"month"`
	Currency    string        `json:"currency"`
	Total       string        `json:"total"`
	Liquid      string        `json:"liquid"`
	MonthChange string        `json:"month_change"`
	YearChange  string        `json:"year_change"`
	ByCategory  []SpendingRow `json:"by_category"`
	Goal        GoalReport    `json:"goal"`
	PricesLive  bool          `json:"prices_live"`
	Unpriced    bool          `json:"unpriced"`
}

// NetWorth is the latest valued portfolio and the financial independence goal.
func (s *Service) NetWorth(ctx context.Context) (NetWorthReport, error) {
	d, err := s.Snapshot(ctx)
	if err != nil {
		return NetWorthReport{}, err
	}
	p, err := s.Portfolio(ctx, d)
	if err != nil {
		return NetWorthReport{}, err
	}
	goal, _, err := s.Goal(ctx, d)
	if err != nil {
		return NetWorthReport{}, err
	}
	history := domain.History(p.Assets, d.Month)
	var current, previous, yearAgo domain.Point
	if n := len(history); n > 0 {
		current, previous, yearAgo = history[n-1], history[max(n-2, 0)], history[max(n-13, 0)]
	}
	out := NetWorthReport{
		Month: d.Month, Currency: domain.BaseCurrency,
		Total: MoneyText(current.Total), Liquid: MoneyText(current.Liquid),
		MonthChange: MoneyText(current.Total - previous.Total), YearChange: MoneyText(current.Total - yearAgo.Total),
		PricesLive: p.Live, Unpriced: p.Unpriced,
		Goal: GoalReport{
			Target: MoneyText(goal.Target()), MonthlyExpense: MoneyText(goal.MonthlyExpense),
			MonthlySaving: MoneyText(goal.MonthlySaving), WithdrawalRate: domain.Decimal(goal.WithdrawalBP, 2),
			ReturnRate: domain.Decimal(goal.ReturnBP, 2), LiquidPercent: pct(current.Liquid, goal.Target()),
			TotalPercent: pct(current.Total, goal.Target()),
		},
	}
	if goal.MonthlyExpense > 0 {
		out.Goal.MonthsCovered = max(current.Liquid, 0) / goal.MonthlyExpense
		if months, ok := goal.Project(current.Liquid); ok {
			if len(months) == 0 {
				out.Goal.ReachedMonth = d.Month
			} else {
				out.Goal.ReachedMonth = domain.AddMonths(d.Month, len(months))
			}
		}
	}
	for _, cat := range domain.Categories {
		if current.ByCategory[cat] == 0 && previous.ByCategory[cat] == 0 {
			continue
		}
		out.ByCategory = append(out.ByCategory, SpendingRow{cat, "", MoneyText(current.ByCategory[cat]), 0, ""})
	}
	return out, nil
}

func sortRows(rows []SpendingRow) {
	slices.SortFunc(rows, func(a, b SpendingRow) int {
		x, _ := domain.ParseDecimal(a.Amount, 2)
		y, _ := domain.ParseDecimal(b.Amount, 2)
		return -cmp.Compare(x, y)
	})
}

func pct(part, total int64) string {
	if total <= 0 {
		return "0"
	}
	return strconv.FormatFloat(float64(part)*100/float64(total), 'f', 1, 64)
}
