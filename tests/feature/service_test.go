package feature_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"app/domain"
	"app/service"
	"app/tests"
)

func newService(t *testing.T) (*service.Service, context.Context) {
	t.Helper()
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
		{"name": "x", "amount": "1", "currency": "USD", "date": "2026-12-01"},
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
	create(t, ctx, s, "rates", service.Input{"currency": "USD", "rate": "3.5", "as_of": "2026-12-01"})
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
	create(t, ctx, s, "rates", service.Input{"currency": "USD", "rate": "4", "as_of": "2026-12-10"})
	if got := totals(t, ctx, s, "2026-12").Expense; got != 3500 {
		t.Fatal(got)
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
