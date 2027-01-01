package domain

import "testing"

func TestHistoryCarriesValuesAndSubtractsDebts(t *testing.T) {
	got := History([]Asset{
		{Category: "cash", Liquid: true, Included: true, Values: map[string]int64{"2026-01": 100, "2026-03": 300}},
		{Category: "stocks", Included: true, Values: map[string]int64{"2026-02": 1000}},
		{Category: "loan", Liquid: true, Included: true, Values: map[string]int64{"2026-01": 40}},
		{Category: "other", Values: map[string]int64{"2025-01": 999}},
	}, "2026-04")
	want := []struct{ total, liquid int64 }{{60, 60}, {1060, 60}, {1260, 260}, {1260, 260}}
	if len(got) != len(want) {
		t.Fatalf("months: %d", len(got))
	}
	for i, w := range want {
		if got[i].Total != w.total || got[i].Liquid != w.liquid {
			t.Errorf("%s: %d/%d, want %d/%d", got[i].Month, got[i].Total, got[i].Liquid, w.total, w.liquid)
		}
	}
}

func TestGoalProjection(t *testing.T) {
	g := Goal{MonthlyExpense: 2_500_000, WithdrawalBP: 400, MonthlySaving: 100_000_000}
	if g.Target() != 750_000_000 {
		t.Fatalf("target %d", g.Target())
	}
	series, reached := g.Project(450_000_000)
	if !reached || len(series) != 3 {
		t.Fatalf("%v %v", series, reached)
	}
	g.MonthlySaving = 0
	if _, reached := g.Project(1); reached {
		t.Fatal("unreachable goal reported as reached")
	}
}

func TestHoldingValue(t *testing.T) {
	// 6 × $587.84 × 3.5
	if got := HoldingValue(6_00000000, 587_840000, 3_500000); got != 1_234_464 {
		t.Fatal(got)
	}
}
