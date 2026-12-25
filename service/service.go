package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain"
	"app/store"
)

// Invalid is a rejected input. Code is a translation key.
type Invalid struct{ Field, Code string }

func (e *Invalid) Error() string { return e.Field + ": " + e.Code }

// Service is stateless: the database and clock come from the context.
type Service struct{}

func New() *Service { return &Service{} }

func now(ctx context.Context) time.Time { return date.Now(ctx).In(time.Local) }

func (s *Service) Today(ctx context.Context) string     { return now(ctx).Format(domain.DateLayout) }
func (s *Service) ThisMonth(ctx context.Context) string { return now(ctx).Format(domain.MonthLayout) }

// tx runs fn in a transaction, which the context it receives belongs to.
func (s *Service) tx(ctx context.Context, fn func(context.Context, store.Querier) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error { return fn(ctx, db.From(ctx)) })
}

func (r Resource) where() string {
	if r.Where != "" {
		return r.Where + " AND deleted_at IS NULL"
	}
	return "deleted_at IS NULL"
}

// List returns live records of a resource.
func (s *Service) List(ctx context.Context, r Resource) ([]store.Record, error) {
	if r.Table == "entries" {
		if err := s.Materialize(ctx, s.horizon(ctx)); err != nil {
			return nil, err
		}
	}
	return store.Select(ctx, db.From(ctx), r.Table, r.where()+" ORDER BY id")
}

func (s *Service) Get(ctx context.Context, r Resource, id int64) (store.Record, error) {
	rs, err := store.Select(ctx, db.From(ctx), r.Table, r.where()+" AND id = ?", id)
	if err == nil && len(rs) == 0 {
		err = store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return rs[0], nil
}

// Input holds raw field values; absent fields keep their current value.
type Input map[string]string

// Options alter a save.
type Options struct {
	// From is the first date a recurring change applies to; earlier history is kept.
	From string
	// ApplyFuture also updates the recurring rule behind an edited entry.
	ApplyFuture bool
	// ExceptEntry keeps this entry when a recurring edit drops future occurrences.
	ExceptEntry int64
	// IdempotencyKey makes repeated creates return the first record.
	IdempotencyKey string
}

// Create validates and stores a new record.
func (s *Service) Create(ctx context.Context, r Resource, in Input, o Options) (int64, error) {
	return s.save(ctx, r, 0, in, o)
}

func (s *Service) Update(ctx context.Context, r Resource, id int64, in Input, o Options) error {
	_, err := s.save(ctx, r, id, in, o)
	return err
}

func (s *Service) save(ctx context.Context, r Resource, id int64, in Input, o Options) (int64, error) {
	var out int64
	err := s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		return s.saveIn(ctx, tx, r, id, in, o, &out)
	})
	return out, err
}

func (s *Service) saveIn(ctx context.Context, tx store.Querier, r Resource, id int64, in Input, o Options, out *int64) error {
	if id == 0 && o.IdempotencyKey != "" {
		seen, err := store.Select(ctx, tx, "idempotency", "key = ? AND resource = ?", o.IdempotencyKey, r.Name)
		if err != nil {
			return err
		}
		if len(seen) > 0 {
			*out = seen[0].Int("record_id")
			return nil
		}
	}
	current := store.Record{}
	if id != 0 {
		rs, err := store.Select(ctx, tx, r.Table, r.where()+" AND id = ?", id)
		if err != nil {
			return err
		}
		if len(rs) == 0 {
			return store.ErrNotFound
		}
		current = rs[0]
	}
	next := store.Record{}
	for _, f := range r.Fields {
		raw, ok := in[f.Name]
		if !ok {
			if id != 0 {
				next[f.Column] = current[f.Column]
				continue
			}
			raw = f.Default
		}
		v, err := s.parse(ctx, tx, f, raw)
		if err != nil {
			return err
		}
		next[f.Column] = v
	}
	if err := s.prepare(ctx, tx, r, id, current, next, in, o); err != nil {
		return err
	}
	var err error
	if *out, err = store.Save(ctx, tx, r.Table, id, next); err != nil {
		return err
	}
	if id == 0 && o.IdempotencyKey != "" {
		_, err = tx.ExecContext(ctx, "INSERT INTO idempotency VALUES (?, ?, ?)", o.IdempotencyKey, r.Name, *out)
	}
	return err
}

func (s *Service) parse(ctx context.Context, q store.Querier, f Field, raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	bad := func(code string) (any, error) { return nil, &Invalid{f.Name, code} }
	if f.Type == Bool {
		if raw == "1" || raw == "true" || raw == "on" {
			return int64(1), nil
		}
		return int64(0), nil
	}
	if raw == "" {
		switch {
		case f.Required:
			return bad("error.required")
		case f.Zero && f.Default != "":
			raw = f.Default
		default:
			return nil, nil
		}
	}
	switch f.Type {
	case Text:
		if utf8.RuneCountInString(raw) > 100 {
			return bad("error.tooLong")
		}
	case Money, Decimal:
		n, err := domain.ParseDecimal(raw, f.Places)
		if err != nil || n < 0 && !f.Signed || n == 0 && !f.Zero {
			return bad("error.amount")
		}
		return n, nil
	case Date:
		if t, err := time.Parse(domain.DateLayout, raw); err != nil || t.Year() < 2000 || t.Year() > 2100 {
			return bad("error.date")
		}
	case Int:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < f.Min || n > f.Max {
			return bad("error.range")
		}
		return n, nil
	case Select:
		for _, o := range f.Options {
			if o == raw {
				return raw, nil
			}
		}
		return bad("error.choice")
	case Currency:
		if raw != domain.BaseCurrency {
			if _, ok := LiveRates(ctx).Rates[raw]; !ok {
				return bad("error.choice")
			}
		}
	case Ref:
		target, _ := Lookup(f.Ref)
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return bad("error.choice")
		}
		if _, err := store.Get(ctx, q, target.Table, id); err != nil {
			return bad("error.choice")
		}
		return id, nil
	}
	return raw, nil
}

// prepare applies the rules that span several fields.
func (s *Service) prepare(ctx context.Context, tx store.Querier, r Resource, id int64, current, next store.Record, in Input, o Options) error {
	if r.Name == "entries" || r.Name == "recurring" {
		if next.Str("kind") == domain.Transfer {
			next["category_id"] = nil
			from, to := next.Int("account_id"), next.Int("to_account_id")
			if from == 0 || to == 0 || from == to {
				return &Invalid{"to_account_id", "error.transfer"}
			}
		} else {
			next["to_account_id"], next["to_amount_minor"] = nil, nil
		}
	}
	switch r.Name {
	case "entries":
		// Card bills are edited through their own resource.
		if current.Int("card_id") != 0 {
			return &Invalid{"card_id", "error.useCardBill"}
		}
		if _, ok := in["confirmed"]; !ok && id == 0 && next.Str("date") <= s.Today(ctx) {
			next["confirmed"] = int64(1)
		}
		s.setRate(ctx, current, next)
		if o.ApplyFuture && id != 0 && current.Int("rule_id") != 0 && o.From != "" {
			if err := s.applyToFuture(ctx, tx, current, in, o); err != nil {
				return err
			}
		}
		return nil
	case "card-bills":
		card, err := store.Get(ctx, tx, "cards", next.Int("card_id"))
		if err != nil {
			return err
		}
		month := domain.MonthOf(next.Str("date"))
		same, err := store.Select(ctx, tx, "entries", "card_id = ? AND substr(date,1,7) = ? AND id != ? AND deleted_at IS NULL", card.Int("id"), month, id)
		if err != nil {
			return err
		}
		if len(same) > 0 {
			return &Invalid{"date", "error.duplicateBill"}
		}
		next["kind"], next["name"], next["currency"] = domain.Expense, card["name"], domain.BaseCurrency
		next["member_id"], next["account_id"] = card["member_id"], card["account_id"]
		next["rate_micro"] = int64(domain.RateScale)
	case "recurring":
		if next.Str("end_date") != "" && next.Str("end_date") < next.Str("start_date") {
			return &Invalid{"end_date", "error.endBeforeStart"}
		}
		if id != 0 {
			from := o.From
			if from == "" {
				from = s.Today(ctx)
			}
			if current.Str("start_date") < from && next.Str("start_date") < from {
				// Keep the schedule's day but apply it from the change date on.
				dates := domain.Occurrences(domain.Frequency(next.Str("freq")), int(next.Int("every")), next.Str("start_date"), "", s.horizon(ctx))
				for _, d := range dates {
					if d >= from {
						next["start_date"] = d
						break
					}
				}
			}
			return s.cut(ctx, tx, current, from, o.ExceptEntry)
		}
	}
	return nil
}

// setRate freezes the live exchange rate unless the currency is unchanged.
func (s *Service) setRate(ctx context.Context, current, next store.Record) {
	if current.Str("currency") == next.Str("currency") && current.Int("rate_micro") != 0 {
		next["rate_micro"] = current["rate_micro"]
		return
	}
	next["rate_micro"] = LiveRates(ctx).Rate(next.Str("currency"), int64(domain.RateScale))
}

// applyToFuture updates the recurring rule behind an edited entry so that this
// occurrence and all unconfirmed future ones follow the new values.
func (s *Service) applyToFuture(ctx context.Context, tx store.Querier, entry store.Record, in Input, o Options) error {
	rule, err := store.Get(ctx, tx, "rules", entry.Int("rule_id"))
	if err != nil {
		return err
	}
	res, _ := Lookup("recurring")
	ruleIn := Input{}
	for _, f := range res.Fields {
		if v, ok := in[f.Name]; ok && f.Name != "start_date" && f.Name != "end_date" {
			ruleIn[f.Name] = v
		}
	}
	if len(ruleIn) == 0 {
		return nil
	}
	var id int64
	return s.saveIn(ctx, tx, res, rule.Int("id"), ruleIn, Options{From: o.From, ExceptEntry: entry.Int("id")}, &id)
}

// cut records a rule's history before from and drops its unconfirmed future.
func (s *Service) cut(ctx context.Context, tx store.Querier, rule store.Record, from string, exceptID int64) error {
	day, err := time.Parse(domain.DateLayout, from)
	if err != nil {
		return &Invalid{"from", "error.date"}
	}
	if err := s.materializeRule(ctx, tx, rule, day.AddDate(0, 0, -1).Format(domain.DateLayout)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		"DELETE FROM entries WHERE rule_id = ? AND occurrence >= ? AND confirmed = 0 AND deleted_at IS NULL AND id != ?",
		rule.Int("id"), from, exceptID)
	return err
}

// Delete soft deletes a record. For recurring rules, occurrences before o.From are kept.
func (s *Service) Delete(ctx context.Context, r Resource, id int64, o Options) error {
	if _, err := s.Get(ctx, r, id); err != nil {
		return err
	}
	return s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		if r.Name == "recurring" {
			rule, err := store.Get(ctx, tx, r.Table, id)
			if err != nil {
				return err
			}
			if o.From == "" {
				o.From = s.Today(ctx)
			}
			if err := s.cut(ctx, tx, rule, o.From, 0); err != nil {
				return err
			}
		}
		return store.SoftDelete(ctx, tx, r.Table, id)
	})
}

// Confirm marks an entry as having happened and freezes its exchange rate.
func (s *Service) Confirm(ctx context.Context, id int64) error {
	return s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		e, err := store.Get(ctx, tx, "entries", id)
		if err != nil {
			return err
		}
		rate := LiveRates(ctx).Rate(e.Str("currency"), int64(domain.RateScale))
		res, err := tx.ExecContext(ctx, "UPDATE entries SET confirmed = 1, rate_micro = ? WHERE id = ? AND deleted_at IS NULL", rate, id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, store.ErrNotFound)
		}
		return nil
	})
}

func (s *Service) horizon(ctx context.Context) string {
	return domain.MonthEnd(domain.AddMonths(s.ThisMonth(ctx), 24))
}

// Materialize saves the occurrences of every rule up to until, so that lists
// and reports only ever read entries. It is safe to repeat.
func (s *Service) Materialize(ctx context.Context, until string) error {
	return s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		rules, err := store.Select(ctx, tx, "rules", "deleted_at IS NULL")
		if err != nil {
			return err
		}
		for _, rule := range rules {
			if err := s.materializeRule(ctx, tx, rule, until); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) materializeRule(ctx context.Context, tx store.Querier, rule store.Record, until string) error {
	existing, err := store.Select(ctx, tx, "entries", "rule_id = ?", rule.Int("id"))
	if err != nil {
		return err
	}
	// Monthly and yearly rules occur once per month, even after their day changes.
	period := func(date string) string {
		if rule.Str("freq") == string(domain.Weekly) {
			return date
		}
		return domain.MonthOf(date)
	}
	done := map[string]bool{}
	for _, e := range existing {
		done[period(e.Str("occurrence"))] = true
	}
	for _, d := range domain.Occurrences(domain.Frequency(rule.Str("freq")), int(rule.Int("every")), rule.Str("start_date"), rule.Str("end_date"), until) {
		if done[period(d)] {
			continue
		}
		rate := LiveRates(ctx).Rate(rule.Str("currency"), int64(domain.RateScale))
		entry := store.Record{"rule_id": rule["id"], "occurrence": d, "date": d, "rate_micro": rate}
		for _, c := range []string{"kind", "name", "amount_minor", "currency", "member_id", "category_id", "account_id", "to_account_id", "to_amount_minor"} {
			entry[c] = rule[c]
		}
		if _, err := store.Save(ctx, tx, "entries", 0, entry); err != nil {
			return err
		}
	}
	return nil
}

// InputText reads a JSON value as field input; null is empty.
func InputText(raw json.RawMessage) string {
	var s string
	if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &s) == nil {
		return s
	}
	return string(raw)
}

// Display formats a stored value for an input.
func (f Field) Display(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int64:
		switch f.Type {
		case Money:
			return domain.Decimal(x, f.Places)
		case Decimal:
			return trimZeros(domain.Decimal(x, f.Places))
		}
		return strconv.FormatInt(x, 10)
	}
	return ""
}

func trimZeros(s string) string { return strings.TrimSuffix(strings.TrimRight(s, "0"), ".") }
