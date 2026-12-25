package domain

import (
	"slices"
	"testing"
)

func TestOccurrencesClampWithoutDrift(t *testing.T) {
	got := Occurrences(Monthly, 1, "2027-01-31", "", "2027-04-30")
	want := []string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if got := Occurrences(Weekly, 2, "2027-01-01", "2027-01-20", "2027-12-31"); len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestDecimalAndBase(t *testing.T) {
	n, err := ParseDecimal("12.3", 2)
	if err != nil || n != 1230 || Decimal(n, 2) != "12.30" {
		t.Fatal(n, err)
	}
	for _, bad := range []string{"", "1.234", "1e3", "NaN", "--1"} {
		if _, err := ParseDecimal(bad, 2); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if got := Base(100, 3_705_000); got != 371 {
		t.Fatal(got)
	}
}

func entry(kind, date string, amount int64) Entry { return Entry{Kind: kind, Date: date, Base: amount} }

func TestYearAveragesCompletedMonths(t *testing.T) {
	r := Year([]Entry{
		entry(Income, "2026-11-01", 100), entry(Income, "2026-12-01", 900),
		entry(Transfer, "2026-11-02", 50),
	}, "2026", "2026-12")
	if r.Averaged != 1 || r.Average.Income != 100 || r.Average.Expense != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestPredict(t *testing.T) {
	bill := func(date string, amount int64) Entry {
		e := entry(Expense, date, amount)
		e.Card = 1
		return e
	}
	food := func(date string, amount int64) Entry {
		e := entry(Expense, date, amount)
		e.Category = 2
		return e
	}
	f := Predict(ForecastInput{
		Entries: []Entry{
			bill("2026-10-02", 100), bill("2026-11-02", 300), bill("2026-12-02", 200),
			food("2026-10-05", 40), food("2026-11-05", 60),
			entry(Income, "2027-01-01", 1000),
		},
		Target: "2027-01", CurrentMonth: "2026-12", History: 3,
		Cards: map[int64]string{1: "visa"}, Balance: 500,
	})
	// History is Oct and Nov only (nothing earlier): card median 200, food median 50.
	if f.Total.Income != 1000 || f.Total.Expense != 250 || f.Balance != 1250 || f.Low != 640 || f.High != 860 {
		t.Fatalf("%+v", f)
	}
}
