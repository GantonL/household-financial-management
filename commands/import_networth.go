package commands

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/service"
	"app/xlsx"
)

// ImportNetworth loads the net worth tracking workbook.
type ImportNetworth struct{}

func (*ImportNetworth) Name() string { return "networth:import" }
func (*ImportNetworth) Description() string {
	return "Import assets, monthly history and holdings from the tracking spreadsheet"
}

func (*ImportNetworth) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "file", Description: "The .xlsx file", Required: true}}
}

func (*ImportNetworth) Run(ctx context.Context, c *console.Console) error {
	sheets, err := xlsx.Open(c.Args[0])
	if err != nil {
		return err
	}
	result, err := service.New().ImportNetworth(ctx, sheets)
	if err != nil {
		return err
	}
	c.Successf("Imported %d assets, %d monthly values and %d holdings.", result.Assets, result.Values, result.Holdings)
	if len(result.Skipped) > 0 {
		c.Info("Skipped: " + strings.Join(result.Skipped, ", "))
	}
	return nil
}
