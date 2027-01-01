package domain

import (
	"testing"
)

func TestProjectEstimatesVariableRecurringCardsAndScenario(t *testing.T) {
	// Three completed months: 2026-09..2026-11; current month 2026-12.
	entries := []Entry{
		{Kind: Income, Name: "salary", Date: "2026-09-01", Base: 10000, Confirmed: true, Rule: 1},
		{Kind: Income, Name: "salary", Date: "2026-10-01", Base: 10000, Confirmed: true, Rule: 1},
		{Kind: Income, Name: "salary", Date: "2026-11-01", Base: 10000, Confirmed: true, Rule: 1},
		{Kind: Expense, Name: "rent", Date: "2026-09-01", Base: 5000, Confirmed: true, Rule: 2},
		{Kind: Expense, Name: "rent", Date: "2026-10-01", Base: 5000, Confirmed: true, Rule: 2},
		{Kind: Expense, Name: "rent", Date: "2026-11-01", Base: 5000, Confirmed: true, Rule: 2},
		{Kind: Expense, Name: "card", Date: "2026-09-05", Base: 2000, Confirmed: true, Card: 1},
		{Kind: Expense, Name: "card", Date: "2026-10-05", Base: 2000, Confirmed: true, Card: 1},
		{Kind: Expense, Name: "card", Date: "2026-11-05", Base: 2000, Confirmed: true, Card: 1},
		// Rare expense in one month only: must not become a monthly ₪900 estimate.
		{Kind: Expense, Name: "dentist", Date: "2026-10-12", Base: 900, Confirmed: true, Category: 9},
		// Next month: fixed salary, fixed rent, no card bill yet.
		{Kind: Income, Name: "salary", Date: "2027-01-01", Base: 10000, Confirmed: false, Rule: 1},
		{Kind: Expense, Name: "rent", Date: "2027-01-01", Base: 5000, Confirmed: false, Rule: 2},
	}
	p := Project(ProjectionInput{
		Entries: entries, From: "2027-01", Until: "2027-02", CurrentMonth: "2026-12", History: 3,
		Cards: map[int64]string{1: "credit"}, VariableRules: map[int64]bool{1: true},
		Categories: map[int64]string{9: "health", 0: "Other"}, Balance: 1000,
		Scenario: []ScenarioItem{{Month: "2027-01", Name: "trip", Kind: Expense, Amount: 3000, Low: 2500, High: 3500}},
	})
	if len(p.Months) != 2 {
		t.Fatalf("got %d months", len(p.Months))
	}
	jan := p.Months[0]
	if jan.Totals.Net() != 0 { // 10000 - 5000 - 2000(card) - 3000(trip)
		t.Fatalf("jan net = %d", jan.Totals.Net())
	}
	// Whole-month replay: worst historical month adds the ₪900 dentist,
	// combined with the scenario's ₪2500..₪3500 range.
	if jan.NetLow != -1400 || jan.NetHigh != 500 {
		t.Fatalf("jan range = %d..%d", jan.NetLow, jan.NetHigh)
	}
	for _, l := range jan.Lines {
		if l.Name == "health" && l.Amount != 0 {
			t.Fatalf("rare health expense estimated at %d", l.Amount)
		}
	}
	if p.LowestNet != -2000 || p.LowestNetMonth != "2027-02" {
		t.Fatalf("lowest net %d %s", p.LowestNet, p.LowestNetMonth)
	}
	if p.LowestBalanceLow != -3300 || p.LowestBalanceLowMonth != "2027-02" {
		t.Fatalf("lowest low balance %d %s", p.LowestBalanceLow, p.LowestBalanceLowMonth)
	}
}
