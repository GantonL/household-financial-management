package domain

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
)

// ScenarioItem is a hypothetical cash flow event, never saved. Amounts are
// positive in minor units; kind gives the direction.
type ScenarioItem struct {
	Month  string `json:"month"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Amount int64  `json:"amount_minor"`
	Low    int64  `json:"low_minor,omitempty"`
	High   int64  `json:"high_minor,omitempty"`
}

type ProjectionInput struct {
	Entries       []Entry
	From, Until   string
	CurrentMonth  string
	History       int // completed months used for estimates
	Cards         map[int64]string
	VariableRules map[int64]bool
	Categories    map[int64]string
	Balance       int64 // expected balance at the end of the month before From
	Scenario      []ScenarioItem
}

type ProjectionMonth struct {
	Month       string `json:"month"`
	Totals      Totals `json:"totals"`
	NetLow      int64  `json:"net_low_minor"`
	NetHigh     int64  `json:"net_high_minor"`
	Balance     int64  `json:"projected_balance_minor"`
	BalanceLow  int64  `json:"projected_balance_low_minor"`
	BalanceHigh int64  `json:"projected_balance_high_minor"`
	Lines       []Line `json:"lines"`
}

type Projection struct {
	From                  string            `json:"from"`
	Until                 string            `json:"until"`
	Months                []ProjectionMonth `json:"months"`
	LowestNet             int64             `json:"lowest_net_minor"`
	LowestNetMonth        string            `json:"lowest_net_month"`
	LowestBalance         int64             `json:"lowest_balance_minor"`
	LowestBalanceMonth    string            `json:"lowest_balance_month"`
	LowestBalanceLow      int64             `json:"lowest_balance_low_minor"`
	LowestBalanceLowMonth string            `json:"lowest_balance_low_month"`
	EndBalance            int64             `json:"end_balance_minor"`
	AllPositiveNet        bool              `json:"all_positive_net"`
	AllPositiveLow        bool              `json:"all_positive_low_net"`
	Assumptions           []string          `json:"assumptions"`
}

// estimate is one estimated amount whose low/high comes from a real historical
// month, so that all estimates vary together instead of compounding extremes.
type estimate struct {
	kind    string
	byMonth map[string]int64
	median  int64
}

func (e estimate) value(month string) int64 {
	if v, ok := e.byMonth[month]; ok {
		return v
	}
	return e.median
}

func sample(v []int64) (mid, low, high int64) {
	if len(v) == 0 {
		return 0, 0, 0
	}
	s := slices.Sorted(slices.Values(v))
	n := len(s)
	mid = (s[(n-1)/2] + s[n/2]) / 2
	lo, hi := n/5, (n-1)-(n/5)
	if hi < lo {
		hi = lo
	}
	return mid, s[lo], s[hi]
}

// Project estimates month by month from From through Until. Recurring variable
// amounts, card bills and irregular spending use the median of the last History
// completed months; the low/high net range replays whole historical months so
// independent worst cases do not compound.
func Project(in ProjectionInput) Projection {
	out := Projection{From: in.From, Until: in.Until, AllPositiveNet: true, AllPositiveLow: true}
	history := max(1, min(in.History, 24))
	if !ValidMonth(in.From) || !ValidMonth(in.Until) || in.Until < in.From {
		return out
	}
	if in.Until > AddMonths(in.From, 59) {
		in.Until = AddMonths(in.From, 59)
		out.Until = in.Until
	}

	first := in.CurrentMonth
	past := slices.Clone(in.Entries)
	slices.SortFunc(past, func(a, b Entry) int { return cmp.Compare(b.Date, a.Date) })
	for _, e := range past {
		if m := MonthOf(e.Date); first == "" || m < first {
			first = m
		}
	}
	window := []string{}
	for i := 1; i <= history; i++ {
		if m := AddMonths(in.CurrentMonth, -i); m >= first {
			window = append(window, m)
		}
	}
	months := map[string]bool{}
	for _, m := range window {
		months[m] = true
	}
	// Historical samples for variable rules and cards, keyed by month.
	ruleSamples := map[int64]map[string]int64{}
	cardSamples := map[int64]map[string]int64{}
	irregular := map[int64]map[string]int64{}
	for _, e := range past {
		m := MonthOf(e.Date)
		if !months[m] || !e.Confirmed || MonthOf(e.Date) > in.CurrentMonth {
			continue
		}
		switch {
		case e.Rule != 0 && in.VariableRules[e.Rule]:
			if ruleSamples[e.Rule] == nil {
				ruleSamples[e.Rule] = map[string]int64{}
			}
			ruleSamples[e.Rule][m] += e.Base
		case e.Card != 0:
			if cardSamples[e.Card] == nil {
				cardSamples[e.Card] = map[string]int64{}
			}
			cardSamples[e.Card][m] += e.Base
		case e.Kind == Expense && e.Rule == 0:
			if irregular[e.Category] == nil {
				irregular[e.Category] = map[string]int64{}
			}
			irregular[e.Category][m] += e.Base
		}
	}
	// Missing months are real zeros; without them, rare big expenses would
	// look like every-month spending.
	for _, group := range []map[int64]map[string]int64{ruleSamples, cardSamples, irregular} {
		for _, by := range group {
			for _, m := range window {
				if _, ok := by[m]; !ok {
					by[m] = 0
				}
			}
		}
	}

	balance, lowBalance, highBalance := in.Balance, in.Balance, in.Balance
	byMonth := map[string][]ScenarioItem{}
	for _, s := range in.Scenario {
		if ValidMonth(s.Month) {
			byMonth[s.Month] = append(byMonth[s.Month], s)
		}
	}

	for m := in.From; m <= in.Until; m = AddMonths(m, 1) {
		var lines []Line
		var estimates []estimate
		billed := map[int64]bool{}
		knownIrregular := map[int64]int64{}
		fixedNet, lowAdj, highAdj := int64(0), int64(0), int64(0)
		sign := func(kind string) int64 {
			if kind == Income {
				return 1
			}
			if kind == Expense {
				return -1
			}
			return 0
		}
		for _, e := range in.Entries {
			if MonthOf(e.Date) != m {
				continue
			}
			l := Line{Name: e.Name, Kind: e.Kind, Amount: e.Base, Low: e.Base, High: e.Base}
			if e.Card != 0 {
				billed[e.Card] = true
			} else if e.Rule == 0 && e.Kind == Expense {
				knownIrregular[e.Category] += e.Base
			}
			if !e.Confirmed && e.Rule != 0 && in.VariableRules[e.Rule] {
				if by, ok := ruleSamples[e.Rule]; ok {
					mid, low, high := sample(slices.Collect(maps.Values(by)))
					l.Amount, l.Low, l.High = mid, low, high
					l.Estimated = true
					estimates = append(estimates, estimate{l.Kind, by, mid})
				}
			}
			if !l.Estimated {
				fixedNet += sign(l.Kind) * l.Amount
			}
			lines = append(lines, l)
		}

		for card, name := range in.Cards {
			if billed[card] {
				continue
			}
			if by, ok := cardSamples[card]; ok {
				mid, low, high := sample(slices.Collect(maps.Values(by)))
				lines = append(lines, Line{Name: name, Kind: Expense, Amount: mid, Low: low, High: high, Estimated: true})
				estimates = append(estimates, estimate{Expense, by, mid})
			}
		}

		for category, by := range irregular {
			known := knownIrregular[category]
			adjusted := map[string]int64{}
			for mm, v := range by {
				adjusted[mm] = max(v-known, 0)
			}
			mid, low, high := sample(slices.Collect(maps.Values(adjusted)))
			if high <= 0 {
				continue
			}
			lines = append(lines, Line{
				Name: in.Categories[category], Kind: Expense, Category: category, Estimated: true,
				Amount: mid, Low: low, High: high,
			})
			estimates = append(estimates, estimate{Expense, adjusted, mid})
		}

		for _, s := range byMonth[m] {
			lines = append(lines, Line{Name: s.Name, Kind: s.Kind, Amount: s.Amount, Low: s.Low, High: s.High})
			fixedNet += sign(s.Kind) * s.Amount
			if s.Kind != Transfer && s.Low > 0 && s.High > 0 {
				lowAdj += sign(s.Kind) * (s.High - s.Amount)
				highAdj += sign(s.Kind) * (s.Low - s.Amount)
			}
		}

		slices.SortFunc(lines, func(a, b Line) int {
			if a.Amount != b.Amount {
				return -cmp.Compare(a.Amount, b.Amount)
			}
			return cmp.Compare(a.Name, b.Name)
		})
		pm := ProjectionMonth{Month: m, Lines: lines}
		for _, l := range lines {
			if l.Kind == Income {
				pm.Totals.Income += l.Amount
			} else if l.Kind == Expense {
				pm.Totals.Expense += l.Amount
			}
		}
		replayLow, replayHigh := fixedNet, fixedNet
		for i, h := range window {
			v := fixedNet
			for _, e := range estimates {
				v += sign(e.kind) * e.value(h)
			}
			if i == 0 {
				replayLow, replayHigh = v, v
			} else {
				replayLow, replayHigh = min(replayLow, v), max(replayHigh, v)
			}
		}
		pm.NetLow, pm.NetHigh = replayLow+lowAdj, replayHigh+highAdj
		pm.Balance, pm.BalanceLow, pm.BalanceHigh = balance+pm.Totals.Net(), lowBalance+pm.NetLow, highBalance+pm.NetHigh
		balance, lowBalance, highBalance = pm.Balance, pm.BalanceLow, pm.BalanceHigh
		out.Months = append(out.Months, pm)
	}

	for i, pm := range out.Months {
		net := pm.Totals.Net()
		if i == 0 || net < out.LowestNet {
			out.LowestNet, out.LowestNetMonth = net, pm.Month
		}
		if i == 0 || pm.Balance < out.LowestBalance {
			out.LowestBalance, out.LowestBalanceMonth = pm.Balance, pm.Month
		}
		if i == 0 || pm.BalanceLow < out.LowestBalanceLow {
			out.LowestBalanceLow, out.LowestBalanceLowMonth = pm.BalanceLow, pm.Month
		}
		if net <= 0 {
			out.AllPositiveNet = false
		}
		if pm.NetLow <= 0 {
			out.AllPositiveLow = false
		}
	}
	if len(out.Months) > 0 {
		out.EndBalance = out.Months[len(out.Months)-1].Balance
	}
	out.Assumptions = []string{
		"ILS, household total; transfers between own accounts are ignored",
		"variable recurring amounts, card bills and irregular spending estimated from the last " + strconv.Itoa(history) + " completed months",
		"low/high replay whole historical months together, so independent extremes do not compound",
		"starting balance is the expected household cash balance at the end of the month before " + out.From,
	}
	if len(in.Scenario) > 0 {
		out.Assumptions = append(out.Assumptions, "scenario events are hypothetical and are not saved")
	}
	return out
}
