package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// baseline creates the schema, or adopts a database created by the previous
// version of the app, which already has it.
func baseline(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "entries")
	if err != nil || exists {
		return err
	}
	for _, statement := range baselineSchema {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

var baselineSchema = []string{
	`CREATE TABLE accounts (
    id            INTEGER PRIMARY KEY,
    name          TEXT NOT NULL,
    kind          TEXT NOT NULL CHECK (kind IN ('bank', 'cash', 'savings')),
    currency      TEXT NOT NULL,
    opening_minor INTEGER NOT NULL DEFAULT 0,
    deleted_at    TEXT
)`,
	`CREATE TABLE categories (
    id         INTEGER PRIMARY KEY,
    kind       TEXT NOT NULL CHECK (kind IN ('income', 'expense')),
    name_he    TEXT NOT NULL,
    name_en    TEXT NOT NULL,
    deleted_at TEXT
)`,
	`CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
)`,
	`CREATE TABLE members (id INTEGER PRIMARY KEY, name TEXT NOT NULL, deleted_at TEXT)`,
	`CREATE TABLE cards (
    id INTEGER PRIMARY KEY, name TEXT NOT NULL, member_id INTEGER REFERENCES members,
    bill_day INTEGER NOT NULL, account_id INTEGER REFERENCES accounts, deleted_at TEXT
)`,
	`CREATE TABLE rates (
    id INTEGER PRIMARY KEY, currency TEXT NOT NULL, rate_micro INTEGER NOT NULL,
    as_of TEXT NOT NULL, deleted_at TEXT
)`,
	`CREATE TABLE rules (
    id INTEGER PRIMARY KEY, kind TEXT NOT NULL, name TEXT NOT NULL,
    amount_minor INTEGER NOT NULL, currency TEXT NOT NULL,
    member_id INTEGER REFERENCES members, category_id INTEGER REFERENCES categories,
    account_id INTEGER REFERENCES accounts, to_account_id INTEGER REFERENCES accounts, to_amount_minor INTEGER,
    freq TEXT NOT NULL, every INTEGER NOT NULL, start_date TEXT NOT NULL, end_date TEXT,
    variable INTEGER NOT NULL DEFAULT 0, deleted_at TEXT
)`,
	`CREATE TABLE entries (
    id INTEGER PRIMARY KEY, kind TEXT NOT NULL, name TEXT NOT NULL,
    amount_minor INTEGER NOT NULL, currency TEXT NOT NULL, rate_micro INTEGER NOT NULL,
    date TEXT NOT NULL,
    member_id INTEGER REFERENCES members, category_id INTEGER REFERENCES categories,
    account_id INTEGER REFERENCES accounts, to_account_id INTEGER REFERENCES accounts, to_amount_minor INTEGER,
    card_id INTEGER REFERENCES cards, rule_id INTEGER REFERENCES rules, occurrence TEXT,
    confirmed INTEGER NOT NULL DEFAULT 0, deleted_at TEXT
)`,
	`CREATE UNIQUE INDEX entries_occurrence ON entries (rule_id, occurrence) WHERE rule_id IS NOT NULL`,
	`CREATE TABLE forecasts (month TEXT PRIMARY KEY, income_minor INTEGER NOT NULL, expense_minor INTEGER NOT NULL)`,
	`CREATE TABLE idempotency (key TEXT PRIMARY KEY, resource TEXT NOT NULL, record_id INTEGER NOT NULL)`,
	`INSERT INTO categories (kind, name_he, name_en) VALUES
    ('income', 'משכורת', 'Salary'), ('income', 'קצבאות', 'Benefits'), ('income', 'הכנסה אחרת', 'Other income'),
    ('expense', 'דיור', 'Housing'), ('expense', 'חשבונות', 'Bills'), ('expense', 'מזון', 'Food'),
    ('expense', 'ילדים', 'Children'), ('expense', 'תחבורה', 'Transport'), ('expense', 'בריאות', 'Health'),
    ('expense', 'פנאי', 'Leisure'), ('expense', 'אחר', 'Other')`,
}
