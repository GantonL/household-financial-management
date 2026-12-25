package store

import (
	"context"
	"path/filepath"
	"testing"

	"household-financial-management/migrations"
)

func TestOpenMigratesAndReopens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "with space.db")
	for range 2 {
		db, err := Open(context.Background(), path, migrations.FS)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`SELECT id FROM members`); err != nil {
			t.Fatal(err)
		}
		db.Close()
	}
}
