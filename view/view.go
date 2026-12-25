// Package view holds the data the pages receive, and builds its tables.
package view

import (
	"cmp"
	"net/url"
	"slices"
	"strings"

	"app/domain"
)

type Money struct {
	Minor  int64  `json:"minor"`
	Text   string `json:"text"`
	Symbol string `json:"symbol"`
	Plain  bool   `json:"plain,omitempty"` // a worth, not money moving in or out
}

func Of(m domain.Money) Money { return Money{Minor: m.Minor, Text: m.String(), Symbol: m.Symbol()} }

// Worth is a base currency amount shown without a sign of direction.
func Worth(minor int64) Money {
	m := ILS(minor)
	m.Plain = true
	return m
}

// ILS is an amount in the base currency.
func ILS(minor int64) Money { return Of(domain.Money{Minor: minor, Currency: domain.BaseCurrency}) }

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Kind  string `json:"kind,omitempty"` // limits the option to one entry kind
}

type Column struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Wide  bool   `json:"wide"` // hidden on narrow screens
}

// Cell is shown as Money when set, otherwise as Text. Sort is an int64 or string.
type Cell struct {
	Text  string `json:"text"`
	Money *Money `json:"money,omitempty"`
	Badge string `json:"badge,omitempty"`
	Sort  any    `json:"-"`
}

type Row struct {
	Cells   []Cell `json:"cells"`
	Href    string `json:"href,omitempty"`    // row opens a page
	Edit    string `json:"edit,omitempty"`    // row opens a form
	Delete  string `json:"delete,omitempty"`  //
	Confirm string `json:"confirm,omitempty"` // row can be marked as happened
}

type Table struct {
	Columns   []Column `json:"columns"`
	Rows      []Row    `json:"rows"`
	Sort      string   `json:"sort"`
	Desc      bool     `json:"desc"`
	Empty     string   `json:"empty"`
	EmptyBody string   `json:"emptyBody"`
}

// Filter is one select, or a search box when it has no options.
type Filter struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Value   string   `json:"value"`
	Options []Option `json:"options,omitempty"`
}

type Series struct {
	Label  string `json:"label,omitempty"`
	Color  string `json:"color,omitempty"` // CSS variable
	Data   []any  `json:"data"`            // numbers, or nil for a gap
	Fill   bool   `json:"fill,omitempty"`
	Dashed bool   `json:"dashed,omitempty"`
	Stack  string `json:"stack,omitempty"`
}

type Chart struct {
	Type    string   `json:"type"`
	Labels  []string `json:"labels"`
	Links   []string `json:"links"`
	Colors  []string `json:"colors,omitempty"` // of the slices of a doughnut
	Stacked bool     `json:"stacked,omitempty"`
	Series  []Series `json:"series"`
}

type FormField struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Value    string   `json:"value"`
	ShowFor  string   `json:"showFor,omitempty"`
	Required bool     `json:"required,omitempty"`
	Min      string   `json:"min,omitempty"`
	Max      string   `json:"max,omitempty"`
	Options  []Option `json:"options,omitempty"`
}

type Form struct {
	Title  string            `json:"title"`
	Action string            `json:"action"`
	Edit   bool              `json:"edit"`
	Hidden map[string]string `json:"hidden"`
	Fields []FormField       `json:"fields"`
	Tabs   []Option          `json:"tabs,omitempty"` // value is the form URL
	Active string            `json:"active"`
	Note   string            `json:"note,omitempty"`
}

// URL returns path with query q, overriding the given key/value pairs.
func URL(path string, q url.Values, pairs ...string) string {
	out := url.Values{}
	for k, v := range q {
		out[k] = v
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		out.Set(pairs[i], pairs[i+1])
		if pairs[i+1] == "" {
			out.Del(pairs[i])
		}
	}
	if len(out) == 0 {
		return path
	}
	return path + "?" + out.Encode()
}

func matches(row Row, needle string) bool {
	for _, c := range row.Cells {
		text := c.Text + " " + c.Badge
		if c.Money != nil {
			text += c.Money.Text
		}
		if strings.Contains(strings.ToLower(text), needle) {
			return true
		}
	}
	return false
}

// Compare orders numbers numerically and text ignoring case.
func Compare(a, b any) int {
	if x, ok := a.(int64); ok {
		y, _ := b.(int64)
		return cmp.Compare(x, y)
	}
	x, _ := a.(string)
	y, _ := b.(string)
	return cmp.Compare(strings.ToLower(x), strings.ToLower(y))
}

// NewTable searches and sorts rows according to the query. Every list uses it.
func NewTable(q url.Values, columns []Column, rows []Row, sortKey string, desc bool) Table {
	if k := q.Get("sort"); k != "" {
		sortKey, desc = k, q.Get("dir") == "desc"
	}
	if needle := strings.ToLower(strings.TrimSpace(q.Get("q"))); needle != "" {
		rows = slices.DeleteFunc(rows, func(row Row) bool { return !matches(row, needle) })
	}
	if i := slices.IndexFunc(columns, func(c Column) bool { return c.Key == sortKey }); i >= 0 {
		slices.SortStableFunc(rows, func(a, b Row) int {
			n := Compare(a.Cells[i].Sort, b.Cells[i].Sort)
			if desc {
				return -n
			}
			return n
		})
	}
	if rows == nil {
		rows = []Row{}
	}
	return Table{Columns: columns, Rows: rows, Sort: sortKey, Desc: desc}
}
