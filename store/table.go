package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Record is a row keyed by column name; values are int64, string or nil.
type Record map[string]any

func (r Record) Int(k string) int64 {
	v, _ := r[k].(int64)
	return v
}

func (r Record) Str(k string) string {
	v, _ := r[k].(string)
	return v
}

var ErrNotFound = errors.New("not found")

// Querier is satisfied by *sql.DB and *sql.Tx. Table and column names passed
// alongside it must come from code, never from input.
type Querier interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Select returns rows matching a trusted WHERE clause.
func Select(ctx context.Context, q Querier, table, where string, args ...any) ([]Record, error) {
	rows, err := q.QueryContext(ctx, "SELECT * FROM "+table+" WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []Record
	for rows.Next() {
		values := make([]any, len(cols))
		targets := make([]any, len(cols))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		r := Record{}
		for i, c := range cols {
			r[c] = values[i]
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func Get(ctx context.Context, q Querier, table string, id int64) (Record, error) {
	rs, err := Select(ctx, q, table, "id = ? AND deleted_at IS NULL", id)
	if err == nil && len(rs) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return rs[0], nil
}

// Save inserts r, or updates the row with the given id when it is non-zero.
func Save(ctx context.Context, q Querier, table string, id int64, r Record) (int64, error) {
	var cols []string
	var args []any
	for _, c := range slices.Sorted(maps.Keys(r)) {
		if c != "id" {
			cols, args = append(cols, c), append(args, r[c])
		}
	}
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(cols, ","),
		strings.TrimSuffix(strings.Repeat("?,", len(cols)), ","))
	if id != 0 {
		query = fmt.Sprintf("UPDATE %s SET %s=? WHERE id=?", table, strings.Join(cols, "=?,"))
		args = append(args, id)
	}
	res, err := q.ExecContext(ctx, query, args...)
	if err != nil || id != 0 {
		return id, err
	}
	return res.LastInsertId()
}

func SoftDelete(ctx context.Context, q Querier, table string, id int64) error {
	res, err := q.ExecContext(ctx, "UPDATE "+table+" SET deleted_at = datetime('now') WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrNotFound)
	}
	return nil
}
