// Package models holds the database models.
package models

import "go.laravel.com/model"

type Member struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	DeletedAt *string `json:"-"`
}

// Live excludes soft deleted rows, which models do not do on their own.
func Live[T any](q *model.Builder[T]) *model.Builder[T] { return q.WhereNull("deleted_at") }
