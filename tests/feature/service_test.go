package feature_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"app/domain"
	"app/service"
	"app/tests"
)

func stubRates(t *testing.T, perILS map[string]float64) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"result": "success", "rates": perILS})
	}))
	t.Cleanup(server.Close)
	t.Setenv("RATES_URL", server.URL)
	service.ResetRatesCache()
	t.Cleanup(service.ResetRatesCache)
}

func usdPerILS(rate float64) map[string]float64 {
	return map[string]float64{"ILS": 1, "USD": 1 / rate, "EUR": 0.28, "GBP": 0.24}
}

func newService(t *testing.T) (*service.Service, context.Context) {
	t.Helper()
	stubRates(t, usdPerILS(3.5))
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))
	return service.New(), client.Context()
}

func create(t *testing.T, ctx context.Context, s *service.Service, resource string, in service.Input) int64 {
	t.Helper()
	r, _ := service.Lookup(resource)
	id, err := s.Create(ctx, r, in, service.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func totals(t *testing.T, ctx context.Context, s *service.Service, month string) domain.Totals {
	t.Helper()
	d, err := s.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return domain.MonthTotals(d.Entries, month)
}

func TestRecurringEditKeepsHistory(t *testing.T) {
	s, ctx := newService(t)
	rules, _ := service.Lookup("recurring")
	id := create(t, ctx, s, "recurring", service.Input{"name": "rent", "amount": "100", "currency": "ILS", "start_date": "2026-10-01"})

	if err := s.Update(ctx, rules, id, service.Input{"amount": "200"}, service.Options{From: "2027-01-01"}); err != nil {
		t.Fatal(err)
	}
	for month, want := range map[string]int64{"2026-10": 10000, "2026-12": 10000, "2027-01": 20000, "2027-02": 20000} {
		if got := totals(t, ctx, s, month).Expense; got != want {
			t.Errorf("%s: %d, want %d", month, got, want)
		}
	}
	if err := s.Delete(ctx, rules, id, service.Options{From: "2027-01-01"}); err != nil {
		t.Fatal(err)
	}
	if totals(t, ctx, s, "2026-10").Expense != 10000 || totals(t, ctx, s, "2027-01").Expense != 0 {
		t.Fatal("delete must keep history and remove the future")
	}
}

func TestRecurringOccurrenceScope(t *testing.T) {
	s, ctx := newService(t)
	rules, _ := service.Lookup("recurring")
	entries, _ := service.Lookup("entries")
	rule := create(t, ctx, s, "recurring", service.Input{
		"name": "rent", "amount": "100", "currency": "ILS", "freq": "monthly",
		"every": "1", "start_date": "2026-10-01",
	})
	amountOf := func(month string) int64 {
		d, err := s.Snapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range d.Entries {
			if e.Rule == rule && domain.MonthOf(e.Date) == month {
				return e.Minor
			}
		}
		t.Fatalf("no entry in %s", month)
		return 0
	}
	current, err := s.List(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	var target int64
	for _, e := range current {
		if e.Str("date") == "2026-12-01" {
			target = e.Int("id")
		}
	}
	if target == 0 {
		t.Fatal("no current occurrence")
	}

	// Default: only this event changes.
	if err := s.Update(ctx, entries, target, service.Input{"amount": "200"},
		service.Options{From: "2026-12-01"}); err != nil {
		t.Fatal(err)
	}
	if amountOf("2026-12") != 20000 || amountOf("2027-01") != 10000 {
		t.Fatal("default update should only affect this occurrence")
	}

	// Checked: this and all future events change; past history stays.
	if err := s.Update(ctx, entries, target, service.Input{"amount": "300"},
		service.Options{From: "2026-12-01", ApplyFuture: true}); err != nil {
		t.Fatal(err)
	}
	for month, want := range map[string]int64{"2026-10": 10000, "2026-11": 10000, "2026-12": 30000, "2027-01": 30000, "2027-02": 30000} {
		if got := amountOf(month); got != want {
			t.Errorf("%s: %d, want %d", month, got, want)
		}
	}
	if r, err := s.Get(ctx, rules, rule); err != nil || r.Int("amount_minor") != 30000 {
		t.Fatalf("rule amount: %v, %v", r, err)
	}
}

func TestDeletedOccurrenceStaysDeleted(t *testing.T) {
	s, ctx := newService(t)
	create(t, ctx, s, "recurring", service.Input{"name": "gym", "amount": "10", "currency": "ILS", "start_date": "2026-12-01"})
	entries, _ := service.Lookup("entries")
	rows, err := s.List(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, entries, rows[0].Int("id"), service.Options{}); err != nil {
		t.Fatal(err)
	}
	if got := totals(t, ctx, s, "2026-12").Expense; got != 0 {
		t.Fatal(got)
	}
}

func TestCardBillsAndValidation(t *testing.T) {
	s, ctx := newService(t)
	card := create(t, ctx, s, "cards", service.Input{"name": "visa", "bill_day": "2"})
	bills, _ := service.Lookup("card-bills")
	in := service.Input{"card_id": "1", "date": "2027-01-02", "amount": "50"}
	if card != 1 {
		t.Fatal(card)
	}
	create(t, ctx, s, "card-bills", in)
	var invalid *service.Invalid
	if _, err := s.Create(ctx, bills, in, service.Options{}); !errors.As(err, &invalid) || invalid.Code != "error.duplicateBill" {
		t.Fatal(err)
	}
	entries, _ := service.Lookup("entries")
	for _, bad := range []service.Input{
		{"name": "x", "amount": "-1", "currency": "ILS", "date": "2026-12-01"},
		{"name": "x", "amount": "1", "currency": "JPY", "date": "2026-12-01"},
		{"name": "x", "amount": "1", "currency": "ILS", "date": "2026-12-01", "kind": "transfer"},
		{"name": "x", "amount": "1", "currency": "ILS", "date": "2026-12-01", "member_id": "99"},
	} {
		if _, err := s.Create(ctx, entries, bad, service.Options{}); !errors.As(err, &invalid) {
			t.Errorf("%v accepted: %v", bad, err)
		}
	}
	if f, _, err := s.Forecast(ctx, "en"); err != nil || f.Total.Expense != 5000 {
		t.Fatal(f, err)
	}
}

func TestIdempotentCreateAndFrozenRate(t *testing.T) {
	s, ctx := newService(t)
	entries, _ := service.Lookup("entries")
	in := service.Input{"name": "x", "amount": "10", "currency": "USD", "date": "2026-12-01"}
	a, err := s.Create(ctx, entries, in, service.Options{IdempotencyKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(ctx, entries, in, service.Options{IdempotencyKey: "k"})
	if err != nil || a != b {
		t.Fatal(a, b, err)
	}

	stubRates(t, usdPerILS(4))
	if got := totals(t, ctx, s, "2026-12").Expense; got != 3500 {
		t.Fatalf("confirmed past entry must keep its rate: %d, want 3500", got)
	}
	future := create(t, ctx, s, "entries", service.Input{"name": "expected", "amount": "10", "currency": "USD", "date": "2027-01-10"})
	if got := totals(t, ctx, s, "2027-01").Expense; got != 4000 {
		t.Fatalf("expected entry must use the live rate: %d, want 4000", got)
	}
	if err := s.Confirm(ctx, future); err != nil {
		t.Fatal(err)
	}
	stubRates(t, usdPerILS(5))
	if got := totals(t, ctx, s, "2027-01").Expense; got != 4000 {
		t.Fatalf("confirmation must freeze the rate: %d, want 4000", got)
	}
}

func TestLiveRatesOfflineFallback(t *testing.T) {
	stubRates(t, usdPerILS(3.5))
	if q := service.LiveRates(context.Background()); !q.Live || q.Rate("USD", 0) != 3500000 {
		t.Fatalf("live quote: %+v", q)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	t.Setenv("RATES_URL", server.URL)
	service.ExpireRatesCache()
	q := service.LiveRates(context.Background())
	if q.Live || q.Rate("USD", 0) != 3500000 {
		t.Fatalf("last good quote: %+v", q)
	}
	service.ResetRatesCache()
	q = service.LiveRates(context.Background())
	if q.Live || q.Rate("USD", 0) != domain.RateScale {
		t.Fatalf("unity fallback: %+v", q)
	}
}

func TestSeedDemo(t *testing.T) {
	s, ctx := newService(t)
	if err := s.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	d, err := s.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int{"members": 2, "accounts": 3, "cards": 2, "recurring": 7} {
		if got := len(d.Records[table]); got != want {
			t.Errorf("%s: %d, want %d", table, got, want)
		}
	}
	if len(d.Entries) < 20 {
		t.Errorf("entries: %d, want at least 20", len(d.Entries))
	}
	if totals(t, ctx, s, "2026-12").Income == 0 || totals(t, ctx, s, "2026-12").Expense == 0 {
		t.Error("current month has no income or expense")
	}
	if _, _, err := s.Forecast(ctx, "en"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDemo(ctx); !errors.Is(err, service.ErrDemoExists) {
		t.Fatalf("second seed: %v, want ErrDemoExists", err)
	}
}
