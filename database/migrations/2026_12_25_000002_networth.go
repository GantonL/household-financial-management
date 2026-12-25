package migrations

import (
	"context"

	"go.laravel.com/db"
)

var networthSchema = []string{
	`CREATE TABLE assets (
    id INTEGER PRIMARY KEY, name TEXT NOT NULL, category TEXT NOT NULL,
    member_id INTEGER REFERENCES members, currency TEXT NOT NULL,
    liquid INTEGER NOT NULL DEFAULT 1, included INTEGER NOT NULL DEFAULT 1, deleted_at TEXT
)`,
	`CREATE TABLE asset_values (
    asset_id INTEGER NOT NULL REFERENCES assets, month TEXT NOT NULL,
    value_minor INTEGER NOT NULL, rate_micro INTEGER NOT NULL,
    PRIMARY KEY (asset_id, month)
)`,
	`CREATE TABLE holdings (
    id INTEGER PRIMARY KEY, asset_id INTEGER NOT NULL REFERENCES assets, name TEXT NOT NULL,
    symbol TEXT, currency TEXT NOT NULL, quantity_e8 INTEGER NOT NULL,
    cost_micro INTEGER, price_micro INTEGER, deleted_at TEXT
)`,
	`CREATE TABLE prices (symbol TEXT PRIMARY KEY, price_micro INTEGER NOT NULL, currency TEXT NOT NULL, as_of TEXT NOT NULL)`,
}

func networth(ctx context.Context) error {
	for _, statement := range networthSchema {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
