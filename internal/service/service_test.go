package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"household-financial-management/internal/domain"
	"household-financial-management/internal/i18n"
	"household-financial-management/internal/store"
	"household-financial-management/migrations"
)

func newService(t *testing.T) *Service {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"), migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := New(db)
	s.Now = func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }
	return s
}

func create(t *testing.T, s *Service, resource string, in Input) int64 {
	t.Helper()
	r, _ := Lookup(resource)
	id, err := s.Create(context.Background(), r, in, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func totals(t *testing.T, s *Service, month string) domain.Totals {
	t.Helper()
	d, err := s.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return domain.MonthTotals(d.Entries, month)
}

func TestRecurringEditKeepsHistory(t *testing.T) {
	s, ctx := newService(t), context.Background()
	rules, _ := Lookup("recurring")
	id := create(t, s, "recurring", Input{"name": "rent", "amount": "100", "currency": "ILS", "start_date": "2026-10-01"})

	if err := s.Update(ctx, rules, id, Input{"amount": "200"}, Options{From: "2027-01-01"}); err != nil {
		t.Fatal(err)
	}
	for month, want := range map[string]int64{"2026-10": 10000, "2026-12": 10000, "2027-01": 20000, "2027-02": 20000} {
		if got := totals(t, s, month).Expense; got != want {
			t.Errorf("%s: %d, want %d", month, got, want)
		}
	}
	if err := s.Delete(ctx, rules, id, Options{From: "2027-01-01"}); err != nil {
		t.Fatal(err)
	}
	if totals(t, s, "2026-10").Expense != 10000 || totals(t, s, "2027-01").Expense != 0 {
		t.Fatal("delete must keep history and remove the future")
	}
}

func TestDeletedOccurrenceStaysDeleted(t *testing.T) {
	s, ctx := newService(t), context.Background()
	create(t, s, "recurring", Input{"name": "gym", "amount": "10", "currency": "ILS", "start_date": "2026-12-01"})
	entries, _ := Lookup("entries")
	rows, err := s.List(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, entries, rows[0].Int("id"), Options{}); err != nil {
		t.Fatal(err)
	}
	if got := totals(t, s, "2026-12").Expense; got != 0 {
		t.Fatal(got)
	}
}

func TestCardBillsAndValidation(t *testing.T) {
	s, ctx := newService(t), context.Background()
	card := create(t, s, "cards", Input{"name": "visa", "bill_day": "2"})
	bills, _ := Lookup("card-bills")
	in := Input{"card_id": "1", "date": "2027-01-02", "amount": "50"}
	if card != 1 {
		t.Fatal(card)
	}
	create(t, s, "card-bills", in)
	var invalid *Invalid
	if _, err := s.Create(ctx, bills, in, Options{}); !errors.As(err, &invalid) || invalid.Code != "error.duplicateBill" {
		t.Fatal(err)
	}
	entries, _ := Lookup("entries")
	for _, bad := range []Input{
		{"name": "x", "amount": "-1", "currency": "ILS", "date": "2026-12-01"},
		{"name": "x", "amount": "1", "currency": "USD", "date": "2026-12-01"},
		{"name": "x", "amount": "1", "currency": "ILS", "date": "2026-12-01", "kind": "transfer"},
		{"name": "x", "amount": "1", "currency": "ILS", "date": "2026-12-01", "member_id": "99"},
	} {
		if _, err := s.Create(ctx, entries, bad, Options{}); !errors.As(err, &invalid) {
			t.Errorf("%v accepted: %v", bad, err)
		}
	}
	if f, _, err := s.Forecast(ctx, i18n.English); err != nil || f.Total.Expense != 5000 {
		t.Fatal(f, err)
	}
}

func TestIdempotentCreateAndFrozenRate(t *testing.T) {
	s, ctx := newService(t), context.Background()
	create(t, s, "rates", Input{"currency": "USD", "rate": "3.5", "as_of": "2026-12-01"})
	entries, _ := Lookup("entries")
	in := Input{"name": "x", "amount": "10", "currency": "USD", "date": "2026-12-01"}
	a, err := s.Create(ctx, entries, in, Options{IdempotencyKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(ctx, entries, in, Options{IdempotencyKey: "k"})
	if err != nil || a != b {
		t.Fatal(a, b, err)
	}
	create(t, s, "rates", Input{"currency": "USD", "rate": "4", "as_of": "2026-12-10"})
	if got := totals(t, s, "2026-12").Expense; got != 3500 {
		t.Fatal(got)
	}
}
