package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropRates removes the old manually edited rates table. Exchange rates are
// fetched live; confirmed entries keep their rate in entries.rate_micro.
func dropRates(ctx context.Context) error {
	return schema.DropIfExists(ctx, "rates")
}
