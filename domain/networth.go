package domain

import (
	"math"
	"math/big"
	"slices"
)

// Categories of assets; the last two are debts, which lower net worth.
var Categories = []string{"cash", "stocks", "bonds", "crypto", "realestate", "other", "mortgage", "loan"}

func IsDebt(category string) bool { return category == "mortgage" || category == "loan" }

// HoldingValue is quantity (8 decimals) × price (6) × rate (6), in base minor units.
func HoldingValue(quantityE8, priceMicro, rateMicro int64) int64 {
	n := new(big.Int).Mul(big.NewInt(quantityE8), big.NewInt(priceMicro))
	n.Mul(n, big.NewInt(rateMicro))
	d := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	n.Add(n, new(big.Int).Rsh(d, 1))
	return n.Quo(n, d).Int64()
}

// Asset is a possession or debt with its value per month, in base minor units.
type Asset struct {
	ID               int64
	Name, Category   string
	Liquid, Included bool
	Values           map[string]int64
}

// Point is the household's worth at the end of a month.
type Point struct {
	Month         string
	Total, Liquid int64
	ByCategory    map[string]int64 // debts are negative
}

// History lists every month from the first recorded value through until.
// An asset keeps its last value until a new one is recorded.
func History(assets []Asset, until string) []Point {
	first := ""
	for _, a := range assets {
		for m := range a.Values {
			if a.Included && m <= until && (first == "" || m < first) {
				first = m
			}
		}
	}
	if first == "" {
		return nil
	}
	last := map[int]int64{}
	var out []Point
	for month := first; month <= until; month = AddMonths(month, 1) {
		p := Point{Month: month, ByCategory: map[string]int64{}}
		for i, a := range assets {
			if !a.Included {
				continue
			}
			if v, ok := a.Values[month]; ok {
				last[i] = v
			}
			v := last[i]
			if IsDebt(a.Category) {
				v = -v
			}
			p.Total += v
			if a.Liquid {
				p.Liquid += v
			}
			p.ByCategory[a.Category] += v
		}
		out = append(out, p)
	}
	return out
}

// Latest returns the asset's most recent value up to month.
func (a Asset) Latest(month string) int64 {
	var months []string
	for m := range a.Values {
		if m <= month {
			months = append(months, m)
		}
	}
	if len(months) == 0 {
		return 0
	}
	return a.Values[slices.Max(months)]
}

// Goal is the plan for financial independence. Rates are in basis points per year.
type Goal struct {
	MonthlyExpense, MonthlySaving int64
	WithdrawalBP, ReturnBP        int64
}

// Target is the worth whose yearly withdrawal covers a year of expenses.
func (g Goal) Target() int64 {
	if g.WithdrawalBP <= 0 {
		return 0
	}
	return g.MonthlyExpense * 12 * 10_000 / g.WithdrawalBP
}

// MaxProjection bounds how far ahead the projection looks, in months.
const MaxProjection = 600

// Project returns the expected worth at the end of each coming month until the
// target is reached. reached is false when it is out of range.
func (g Goal) Project(start int64) (series []int64, reached bool) {
	target := g.Target()
	if target <= 0 {
		return nil, false
	}
	monthly := math.Pow(1+float64(g.ReturnBP)/10_000, 1.0/12) - 1
	worth := float64(start)
	for worth < float64(target) {
		if len(series) == MaxProjection {
			return series, false
		}
		worth = worth*(1+monthly) + float64(g.MonthlySaving)
		series = append(series, int64(math.Round(worth)))
	}
	return series, true
}

// Percent is part of whole, or 0 without a whole.
func Percent(part, whole int64) float64 {
	if whole <= 0 {
		return 0
	}
	return float64(part) * 100 / float64(whole)
}
