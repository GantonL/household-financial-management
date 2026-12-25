// Package migrations lists the schema changes, run in name order.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_25_000000_baseline", Run: baseline},
	{Name: "2026_12_25_000001_drop_rates", Run: dropRates},
	{Name: "2026_12_25_000002_networth", Run: networth},
}
