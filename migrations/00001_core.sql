-- +goose Up
CREATE TABLE members (
    id          INTEGER PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    deleted_at  TEXT
);

CREATE TABLE accounts (
    id            INTEGER PRIMARY KEY,
    name          TEXT NOT NULL,
    kind          TEXT NOT NULL CHECK (kind IN ('bank', 'cash', 'savings')),
    currency      TEXT NOT NULL,
    opening_minor INTEGER NOT NULL DEFAULT 0,
    deleted_at    TEXT
);

CREATE TABLE categories (
    id         INTEGER PRIMARY KEY,
    kind       TEXT NOT NULL CHECK (kind IN ('income', 'expense')),
    name_he    TEXT NOT NULL,
    name_en    TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- +goose Down
DROP TABLE settings;
DROP TABLE categories;
DROP TABLE accounts;
DROP TABLE members;
