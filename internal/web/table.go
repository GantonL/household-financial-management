package web

import (
	"cmp"
	"net/http"
	"slices"
	"strings"

	ui "household-financial-management/internal/web/components"
)

func matches(row ui.Row, q string) bool {
	for _, c := range row.Cells {
		text := c.Text + " " + c.Badge
		if c.Money != nil {
			text += c.Money.String()
		}
		if strings.Contains(strings.ToLower(text), q) {
			return true
		}
	}
	return false
}

func compare(a, b any) int {
	if x, ok := a.(int64); ok {
		y, _ := b.(int64)
		return cmp.Compare(x, y)
	}
	x, _ := a.(string)
	y, _ := b.(string)
	return cmp.Compare(strings.ToLower(x), strings.ToLower(y))
}

// table searches and sorts rows according to the request. Every list uses it.
func table(r *http.Request, columns []ui.Column, rows []ui.Row, sortKey string, desc bool) ui.Table {
	q := r.URL.Query()
	if k := q.Get("sort"); k != "" {
		sortKey, desc = k, q.Get("dir") == "desc"
	}
	if search := strings.ToLower(strings.TrimSpace(q.Get("q"))); search != "" {
		rows = slices.DeleteFunc(rows, func(row ui.Row) bool { return !matches(row, search) })
	}
	i := slices.IndexFunc(columns, func(c ui.Column) bool { return c.Key == sortKey })
	if i >= 0 {
		slices.SortStableFunc(rows, func(a, b ui.Row) int {
			n := compare(a.Cells[i].Sort, b.Cells[i].Sort)
			if desc {
				return -n
			}
			return n
		})
	}
	return ui.Table{
		Columns: columns, Rows: rows, Path: r.URL.Path, Query: q, SortKey: sortKey, Desc: desc,
	}
}
