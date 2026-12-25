package service

import (
	"context"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"app/domain"
	"app/store"
	"app/xlsx"
)

// ErrNetworthExists means assets were already entered or imported.
var ErrNetworthExists = errors.New("net worth import requires no existing assets")

// ImportResult counts what an import created and lists what it left out.
type ImportResult struct {
	Assets, Values, Holdings int
	Skipped                  []string
}

// Sheets of the net worth tracking workbook, by their number prefix.
const (
	dashboardSheet = "1."
	balanceSheet   = "2."
	holdingsSheet  = "3."
	childrenSheet  = "5."
)

var sheetCategories = map[string]string{
	"מזומן": "cash", `נדל"ן`: "realestate", "מניות": "stocks", "אגרות חוב": "bonds", "קריפטו": "crypto",
	"הלוואות לדיור": "mortgage", "הלוואות שלא לדיור": "loan",
}

// Long term savings cannot be drawn before retirement or their term.
var lockedNames = []string{"פנסיה", "קופת גמל", "השתלמות"}

var etherQuantity = regexp.MustCompile(`\d+\.\d+`)

type importer struct {
	s       *Service
	ctx     context.Context
	tx      store.Querier
	result  ImportResult
	members []store.Record
}

// ImportNetworth loads the history and holdings of the tracking workbook.
func (s *Service) ImportNetworth(ctx context.Context, sheets []xlsx.Sheet) (ImportResult, error) {
	var result ImportResult
	err := s.tx(ctx, func(ctx context.Context, tx store.Querier) error {
		existing, err := store.Select(ctx, tx, "assets", "deleted_at IS NULL LIMIT 1")
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			return ErrNetworthExists
		}
		members, err := store.Select(ctx, tx, "members", "deleted_at IS NULL")
		if err != nil {
			return err
		}
		i := &importer{s: s, ctx: ctx, tx: tx, members: members}
		byPrefix := map[string]xlsx.Sheet{}
		for _, sheet := range sheets {
			prefix, _, _ := strings.Cut(sheet.Name, " ")
			byPrefix[prefix] = sheet
		}
		broker, ether, err := i.balance(byPrefix[balanceSheet])
		if err != nil {
			return err
		}
		if err := i.children(byPrefix[childrenSheet]); err != nil {
			return err
		}
		if err := i.holdings(byPrefix[holdingsSheet], broker, ether); err != nil {
			return err
		}
		if expense, ok := byPrefix[dashboardSheet].Number(18, "M"); ok && expense > 0 {
			if err := s.SaveGoal(ctx, Input{"monthly_expense": fixed(expense, 2)}); err != nil {
				return err
			}
		}
		result = i.result
		return nil
	})
	return result, err
}

func fixed(n float64, places int) string {
	return domain.Decimal(int64(math.Round(n*math.Pow10(places))), places)
}

// month reads a spreadsheet date cell as a month.
func month(sheet xlsx.Sheet, row int, column string) string {
	days, ok := sheet.Number(row, column)
	if !ok {
		return ""
	}
	return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(days)).Format(domain.MonthLayout)
}

func (i *importer) add(resource string, in Input) (int64, error) {
	res, _ := Lookup(resource)
	var id int64
	err := i.s.saveIn(i.ctx, i.tx, res, 0, in, Options{}, &id)
	return id, err
}

// asset creates an asset with its monthly values, unless it has none.
func (i *importer) asset(in Input, values map[string]float64) (int64, error) {
	if len(values) == 0 {
		return 0, nil
	}
	for _, m := range i.members {
		if strings.Contains(in["name"], m.Str("name")) {
			in["member_id"] = strconv.FormatInt(m.Int("id"), 10)
		}
	}
	in["name"], in["currency"] = strings.Trim(in["name"], " -"), domain.BaseCurrency
	id, err := i.add("assets", in)
	if err != nil {
		return 0, err
	}
	i.result.Assets++
	for m, v := range values {
		if err := saveValue(i.ctx, i.tx, id, m, int64(math.Round(v*100)), domain.RateScale); err != nil {
			return 0, err
		}
		i.result.Values++
	}
	return id, nil
}

// balance imports the monthly balance sheet and returns the brokerage and
// ether assets, which the holdings belong to.
func (i *importer) balance(sheet xlsx.Sheet) (broker, ether int64, err error) {
	months := map[string]string{}
	now := i.s.ThisMonth(i.ctx)
	for column := range sheet.Rows[2] {
		m := month(sheet, 2, column)
		// Future and unfilled months have a zero total.
		if total, ok := sheet.Number(36, column); m != "" && m <= now && ok && total != 0 {
			months[column] = m
		}
	}
	for row := 4; row <= 35; row++ {
		name, category := sheet.Cell(row, "B"), sheetCategories[sheet.Cell(row, "C")]
		if name == "" || name == "התחייבויות" {
			continue
		}
		if category == "" {
			category = "other"
		}
		values := map[string]float64{}
		for column, m := range months {
			if v, ok := sheet.Number(row, column); ok && v >= 0 {
				values[m] = v
			}
		}
		liquid := "1"
		for _, locked := range lockedNames {
			if strings.Contains(name, locked) {
				liquid = "0"
			}
		}
		id, err := i.asset(Input{"name": name, "category": category, "liquid": liquid}, values)
		if err != nil {
			return 0, 0, err
		}
		switch {
		case strings.HasSuffix(name, "(IB)"):
			broker = id
		case category == "crypto" && strings.Contains(name, "איתריום"):
			ether = id
			if q := etherQuantity.FindString(name); q != "" && id != 0 {
				if err := i.holding(ether, "Ethereum", "ETH-USD", q, ""); err != nil {
					return 0, 0, err
				}
			}
		}
	}
	return broker, ether, nil
}

// children imports the fund kept for the children, outside the household total.
func (i *importer) children(sheet xlsx.Sheet) error {
	values := map[string]float64{}
	now := i.s.ThisMonth(i.ctx)
	for row := range sheet.Rows {
		m := month(sheet, row, "A")
		if v, ok := sheet.Number(row, "B"); m != "" && m <= now && ok && v > 0 {
			values[m] = v
		}
	}
	name := sheet.Cell(1, "B")
	if name == "" {
		return nil
	}
	_, err := i.asset(Input{"name": name, "category": "stocks", "liquid": "0", "included": "0"}, values)
	return err
}

func (i *importer) holding(asset int64, name, symbol, quantity, cost string) error {
	_, err := i.add("holdings", Input{
		"asset_id": strconv.FormatInt(asset, 10), "name": name, "symbol": symbol,
		"currency": "USD", "quantity": quantity, "cost": cost,
	})
	if err == nil {
		i.result.Holdings++
	}
	return err
}

// yahooSymbol converts an exchange:symbol pair to the price provider's form.
func yahooSymbol(s string) string {
	if rest, ok := strings.CutPrefix(s, "LON:"); ok {
		return rest + ".L"
	}
	return strings.ReplaceAll(s, ".", "-")
}

func (i *importer) holdings(sheet xlsx.Sheet, broker, ether int64) error {
	for row := 5; row <= len(sheet.Rows)+5; row++ {
		symbol := sheet.Cell(row, "B")
		quantity, ok := sheet.Number(row, "F")
		if symbol == "" || !ok || quantity <= 0 {
			continue
		}
		// Funds listed by number have no price feed, and their worth is already
		// part of a monthly balance.
		if _, numeric := sheet.Number(row, "B"); numeric || broker == 0 {
			i.result.Skipped = append(i.result.Skipped, symbol)
			continue
		}
		cost := ""
		if c, ok := sheet.Number(row, "G"); ok && c > 0 {
			cost = fixed(c, 6)
		}
		name := sheet.Cell(row, "C")
		if name == "" {
			name = symbol
		}
		if err := i.holding(broker, name, yahooSymbol(symbol), fixed(quantity, 8), cost); err != nil {
			return err
		}
	}
	return nil
}
