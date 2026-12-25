package web

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"household-financial-management/internal/domain"
	"household-financial-management/internal/i18n"
	"household-financial-management/internal/service"
	"household-financial-management/internal/store"
	ui "household-financial-management/internal/web/components"
	"household-financial-management/internal/web/pages"
)

// view carries what every page needs.
type view struct {
	*service.Snapshot
	r    *http.Request
	ctx  context.Context
	lang i18n.Lang
	info ui.PageInfo
}

func (v view) t(k string) string { return i18n.T(v.ctx, k) }

func ils(minor int64) domain.Money { return domain.Money{Minor: minor, Currency: domain.BaseCurrency} }

func (v view) monthName(month string) string {
	n, _ := strconv.Atoi(month[5:])
	return v.t("month."+strconv.Itoa(n)) + " " + month[:4]
}

func shortDate(d string) string { return d[8:] + "/" + d[5:7] }

func id(n int64) string { return strconv.FormatInt(n, 10) }

func (s *server) page(build func(view) (string, templ.Component, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := s.svc.Settings(r.Context())
		if err != nil {
			fail(w, r, err)
			return
		}
		d, err := s.svc.Snapshot(r.Context())
		if err != nil {
			fail(w, r, err)
			return
		}
		v := view{Snapshot: d, r: r, ctx: r.Context(), lang: i18n.From(r.Context())}
		title, body, err := build(v)
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, pages.Page(ui.PageInfo{Title: title, Path: r.URL.Path, Effects: settings.Effects}, body))
	}
}

func (v view) memberFilter() ui.Filter {
	o := []ui.Option{{Label: v.t("member.all")}, {Value: "0", Label: v.t("member.home")}}
	for _, m := range v.Live("members") {
		o = append(o, ui.Option{Value: id(m.Int("id")), Label: m.Str("name")})
	}
	return ui.Filter{Name: "member", Label: v.t("field.member_id"), Value: v.r.URL.Query().Get("member"), Options: o}
}

func (v view) who(member int64) string {
	if member == 0 {
		return v.t("member.home")
	}
	return v.Label("members", member, v.lang)
}

func (v view) categoryName(category int64) string {
	if category == 0 {
		return v.t("category.none")
	}
	return v.Label("categories", category, v.lang)
}

func (v view) entryRow(e domain.Entry) ui.Row {
	amount := domain.Money{Minor: e.Minor, Currency: e.Currency}
	category, base := v.categoryName(e.Category), e.Base
	switch {
	case e.Kind == domain.Expense:
		amount.Minor, base = -amount.Minor, -base
	case e.Kind == domain.Transfer:
		category = v.Label("accounts", e.Account, v.lang) + " → " + v.Label("accounts", e.ToAccount, v.lang)
	}
	if e.Card != 0 {
		category = v.t("category.card")
	}
	resource := "entries"
	if e.Card != 0 {
		resource = "card-bills"
	}
	row := ui.Row{
		Edit:   ui.URL("/form/"+resource, nil, "id", id(e.ID)),
		Delete: "/form/" + resource + "/" + id(e.ID),
		Cells: []ui.Cell{
			{Text: shortDate(e.Date), Sort: e.Date},
			{Text: e.Name, Sort: e.Name},
			{Text: category, Sort: category},
			{Text: v.who(e.Member), Sort: v.who(e.Member)},
			{Money: &amount, Sort: base},
		},
	}
	// A transfer is neither income nor expense, so it is shown unsigned.
	if e.Kind == domain.Transfer {
		row.Cells[4] = ui.Cell{Text: amount.String(), Sort: base}
	}
	if e.Rule != 0 {
		row.Cells[1].Text += " ↻"
	}
	if e.Expected {
		row.Cells[4].Badge = v.t("badge.expected")
		row.Confirm = "/confirm/" + id(e.ID)
	}
	return row
}

func (v view) bills(month string) []pages.Bill {
	var out []pages.Bill
	for _, c := range v.Live("cards") {
		card := c.Int("id")
		var found *domain.Entry
		for _, e := range v.Entries {
			// The current month shows whatever is charged next.
			next := month == v.Month && e.Date >= v.Today
			if e.Card == card && (next || month != v.Month && domain.MonthOf(e.Date) == month) {
				found = &e
				break
			}
		}
		b := pages.Bill{Name: c.Str("name")}
		if found != nil {
			b.Date, b.Amount, b.Expected = shortDate(found.Date), ils(-found.Base), found.Expected
			b.Href = ui.URL("/form/card-bills", nil, "id", id(found.ID))
		} else {
			due := domain.DayOfMonth(month, int(c.Int("bill_day")))
			if month == v.Month && due < v.Today {
				due = domain.DayOfMonth(domain.AddMonths(month, 1), int(c.Int("bill_day")))
			}
			b.Date, b.Missing = shortDate(due), true
			b.Href = ui.URL("/form/card-bills", nil, "card_id", id(card), "date", due)
		}
		out = append(out, b)
	}
	return out
}

// history builds the income/expense bar chart; each bar links to its month.
func (v view) history(entries []domain.Entry, months []string, path string) map[string]any {
	var labels, links []string
	var in, out []float64
	for _, m := range months {
		t := domain.MonthTotals(entries, m)
		labels = append(labels, v.monthName(m))
		links = append(links, ui.URL(path, nil, "month", m, "member", v.r.URL.Query().Get("member")))
		in = append(in, float64(t.Income)/100)
		out = append(out, float64(t.Expense)/100)
	}
	return map[string]any{
		"type": "bar", "labels": labels, "links": links, "rtlAxis": true,
		"series": []map[string]any{
			{"label": v.t("stat.income"), "color": "--color-primary-strong", "data": in},
			{"label": v.t("stat.expense"), "color": "--color-chart-expense", "data": out},
		},
	}
}

// doughnut charts expenses by category, or returns nil when there are none.
func (v view) doughnut(sums map[int64]int64, link func(category int64) string) map[string]any {
	categories := make([]int64, 0, len(sums))
	for c := range sums {
		categories = append(categories, c)
	}
	slices.SortFunc(categories, func(a, b int64) int { return compare(sums[b], sums[a]) })
	var labels, links []string
	var data []float64
	for _, c := range categories {
		labels = append(labels, v.categoryName(c))
		data = append(data, float64(sums[c])/100)
		if link != nil {
			links = append(links, link(c))
		}
	}
	if len(data) == 0 {
		return nil
	}
	return map[string]any{"type": "doughnut", "labels": labels, "links": links, "series": []map[string]any{{"data": data}}}
}

func (s *server) month(v view) (string, templ.Component, error) {
	q := v.r.URL.Query()
	month := q.Get("month")
	if !domain.ValidMonth(month) {
		month = v.Month
	}
	entries := v.MemberEntries(q.Get("member"))
	kind, category := q.Get("kind"), q.Get("category")

	var rows []ui.Row
	byCategory := map[int64]int64{}
	for _, e := range entries {
		if domain.MonthOf(e.Date) != month {
			continue
		}
		// Card bills have no category and are charted on their own slice.
		key := e.Category
		if e.Card != 0 {
			key = -1
		}
		if e.Kind == domain.Expense {
			byCategory[key] += e.Base
		}
		if (kind == "" || e.Kind == kind) && (category == "" || id(key) == category) {
			rows = append(rows, v.entryRow(e))
		}
	}
	t := table(v.r, []ui.Column{
		{Key: "date", Label: v.t("field.date")},
		{Key: "name", Label: v.t("field.name")},
		{Key: "category", Label: v.t("field.category_id"), Wide: true},
		{Key: "member", Label: v.t("field.member_id"), Wide: true},
		{Key: "amount", Label: v.t("field.amount")},
	}, rows, "date", false)
	t.Empty, t.EmptyBody = v.t("empty.title"), v.t("empty.body")

	kinds := []ui.Option{{Label: v.t("filter.allKinds")}}
	for _, k := range []string{domain.Income, domain.Expense, domain.Transfer} {
		kinds = append(kinds, ui.Option{Value: k, Label: v.t("option." + k)})
	}
	categories := []ui.Option{{Label: v.t("filter.allCategories")}, {Value: "0", Label: v.t("category.none")}, {Value: "-1", Label: v.t("category.card")}}
	for _, c := range v.Live("categories") {
		categories = append(categories, ui.Option{Value: id(c.Int("id")), Label: v.categoryName(c.Int("id"))})
	}

	totals := domain.MonthTotals(entries, month)
	link := func(k string) string { return ui.URL("/", q, "month", month, "kind", k, "category", "") }
	var months []string
	for i := -5; i <= 0; i++ {
		months = append(months, domain.AddMonths(month, i))
	}
	at := func(m string) string { return ui.URL("/", q, "month", m, "q", "") }
	data := pages.MonthData{
		Month: month, Current: month == v.Month, Title: v.monthName(month),
		Prev: at(domain.AddMonths(month, -1)), Next: at(domain.AddMonths(month, 1)), Today: at(v.Month),
		Income: ils(totals.Income), Expense: ils(totals.Expense), Net: ils(totals.Net()),
		IncomeLink: link(domain.Income), ExpenseLink: link(domain.Expense), NetLink: link(""),
		Setup: len(v.Live("members")) == 0,
		Keep:  map[string]string{"month": month, "sort": q.Get("sort"), "dir": q.Get("dir")},
		Filters: []ui.Filter{
			{Name: "q", Label: v.t("filter.search"), Value: q.Get("q")},
			v.memberFilter(),
			{Name: "kind", Label: v.t("field.kind"), Value: kind, Options: kinds},
			{Name: "category", Label: v.t("field.category_id"), Value: category, Options: categories},
		},
		Table: t, Bills: v.bills(month),
		History: v.history(entries, months, "/"),
		Categories: v.doughnut(byCategory, func(c int64) string {
			return ui.URL("/", q, "month", month, "category", id(c), "kind", "")
		}),
	}
	for _, a := range v.Live("accounts") {
		data.Accounts = append(data.Accounts, pages.Account{
			Name:    a.Str("name"),
			Balance: domain.Money{Minor: v.AccountBalance(a), Currency: a.Str("currency")},
		})
	}
	return data.Title, pages.Month(data), nil
}

func (s *server) year(v view) (string, templ.Component, error) {
	q := v.r.URL.Query()
	year, err := strconv.Atoi(q.Get("year"))
	if err != nil || year < 2000 || year > 2100 {
		year, _ = strconv.Atoi(v.Month[:4])
	}
	entries := v.MemberEntries(q.Get("member"))
	report := domain.Year(entries, strconv.Itoa(year), v.Month)
	var rows []ui.Row
	var months []string
	for _, m := range report.Months {
		months = append(months, m.Month)
		in, out, net := ils(m.Income), ils(-m.Expense), ils(m.Net())
		rows = append(rows, ui.Row{
			Href: ui.URL("/", nil, "month", m.Month, "member", q.Get("member")),
			Cells: []ui.Cell{
				{Text: v.monthName(m.Month), Sort: m.Month},
				{Money: &in, Sort: m.Income},
				{Money: &out, Sort: m.Expense},
				{Money: &net, Sort: m.Net()},
			},
		})
	}
	title := v.t("nav.year") + " " + strconv.Itoa(year)
	return title, pages.Year(pages.YearData{
		Title: title,
		Prev:  ui.URL("/year", q, "year", strconv.Itoa(year-1)), Next: ui.URL("/year", q, "year", strconv.Itoa(year+1)),
		Income: ils(report.Average.Income), Expense: ils(report.Average.Expense), Net: ils(report.Average.Net()),
		Averaged: report.Averaged,
		Keep:     map[string]string{"year": strconv.Itoa(year), "sort": q.Get("sort"), "dir": q.Get("dir")},
		Filters:  []ui.Filter{v.memberFilter()},
		History:  v.history(entries, months, "/"), Categories: v.doughnut(report.ByExpense, nil),
		Table: table(v.r, []ui.Column{
			{Key: "month", Label: v.t("field.month")},
			{Key: "income", Label: v.t("stat.income")},
			{Key: "expense", Label: v.t("stat.expense")},
			{Key: "net", Label: v.t("stat.net")},
		}, rows, "month", false),
	}), nil
}

func (s *server) forecast(v view) (string, templ.Component, error) {
	f, past, err := s.svc.Forecast(v.ctx, v.lang)
	if err != nil {
		return "", nil, err
	}
	kind := v.r.URL.Query().Get("kind")
	var rows []ui.Row
	for _, l := range f.Lines {
		if kind != "" && l.Kind != kind {
			continue
		}
		amount := ils(l.Amount)
		if l.Kind == domain.Expense {
			amount.Minor = -amount.Minor
		}
		source := v.t("source.known")
		if l.Estimated {
			source = v.t("source.estimated")
		}
		span := ""
		if l.Low != l.High {
			span = ils(l.Low).String() + " – " + ils(l.High).String()
		}
		rows = append(rows, ui.Row{Cells: []ui.Cell{
			{Text: l.Name, Sort: l.Name},
			{Text: source, Sort: source},
			{Text: span, Sort: l.High - l.Low},
			{Money: &amount, Sort: amount.Minor},
		}})
	}
	t := table(v.r, []ui.Column{
		{Key: "name", Label: v.t("field.name")},
		{Key: "source", Label: v.t("field.source")},
		{Key: "range", Label: v.t("field.range"), Wide: true},
		{Key: "amount", Label: v.t("field.amount")},
	}, rows, "amount", false)
	t.Empty, t.EmptyBody = v.t("forecast.emptyTitle"), v.t("forecast.emptyBody")

	data := pages.ForecastData{
		Title:  v.t("nav.forecast") + " · " + v.monthName(f.Month),
		Income: ils(f.Total.Income), Expense: ils(f.Total.Expense), Net: ils(f.Total.Net()),
		Low: ils(f.Low), High: ils(f.High), Balance: ils(f.Balance),
		Keep: map[string]string{"sort": v.r.URL.Query().Get("sort"), "dir": v.r.URL.Query().Get("dir")},
		Filters: []ui.Filter{
			{Name: "q", Label: v.t("filter.search"), Value: v.r.URL.Query().Get("q")},
			{Name: "kind", Label: v.t("field.kind"), Value: kind, Options: []ui.Option{
				{Label: v.t("filter.allKinds")},
				{Value: domain.Income, Label: v.t("option.income")},
				{Value: domain.Expense, Label: v.t("option.expense")},
			}},
		},
		Table: t,
	}
	for _, p := range past {
		data.Past = append(data.Past, pages.PastForecast{
			Month: v.monthName(p.Month), Predicted: ils(p.Predicted.Net()), Actual: ils(p.Actual.Net()),
		})
	}
	return data.Title, pages.Forecast(data), nil
}

// cell presents a stored field for a generated table.
func (v view) cell(f service.Field, r store.Record) ui.Cell {
	raw := display(f, r[f.Column])
	switch f.Type {
	case service.Money, service.Rate:
		n := r.Int(f.Column)
		if f.Type == service.Money {
			currency := r.Str("currency")
			if currency == "" {
				currency = domain.BaseCurrency
			}
			money := domain.Money{Minor: n, Currency: currency}
			return ui.Cell{Money: &money, Sort: n}
		}
		return ui.Cell{Text: strings.TrimRight(strings.TrimRight(raw, "0"), "."), Sort: n}
	case service.Int:
		return ui.Cell{Text: raw, Sort: r.Int(f.Column)}
	case service.Select:
		raw = v.t("option." + raw)
	case service.Ref:
		if n := r.Int(f.Column); n != 0 {
			raw = v.Label(f.Ref, n, v.lang)
		} else if f.Ref == "members" {
			raw = v.t("member.home")
		}
	case service.Bool:
		if raw = ""; r.Int(f.Column) == 1 {
			raw = "✓"
		}
	}
	return ui.Cell{Text: raw, Sort: raw}
}

// resourceTable lists a resource with the given fields as columns. The second
// column opens the editor, so fields are ordered to put the name there.
func (v view) resourceTable(resource string, fields ...string) ui.Table {
	res, _ := service.Lookup(resource)
	columns := []ui.Column{{Key: "#", Label: "#", Wide: true}}
	for i, name := range fields {
		columns = append(columns, ui.Column{Key: name, Label: v.t("field." + name), Wide: i > 2})
	}
	var rows []ui.Row
	for n, record := range v.Live(resource) {
		key := id(record.Int("id"))
		row := ui.Row{
			Edit:   ui.URL("/form/"+resource, nil, "id", key),
			Delete: "/form/" + resource + "/" + key,
			Cells:  []ui.Cell{{Text: strconv.Itoa(n + 1), Sort: record.Int("id")}},
		}
		for _, name := range fields {
			f, _ := res.Field(name)
			row.Cells = append(row.Cells, v.cell(f, record))
		}
		rows = append(rows, row)
	}
	t := table(v.r, columns, rows, "#", false)
	t.Empty, t.EmptyBody = v.t("list.emptyTitle"), v.t("list.emptyBody")
	return t
}

func (v view) search() []ui.Filter {
	return []ui.Filter{{Name: "q", Label: v.t("filter.search"), Value: v.r.URL.Query().Get("q")}}
}

func (s *server) recurring(v view) (string, templ.Component, error) {
	title := v.t("nav.recurring")
	q := v.r.URL.Query()
	return title, pages.List(pages.ListData{
		Title: title, Add: ui.URL("/form/recurring", nil),
		Keep:    map[string]string{"sort": q.Get("sort"), "dir": q.Get("dir")},
		Filters: v.search(),
		Table:   v.resourceTable("recurring", "name", "amount", "freq", "every", "start_date", "end_date", "member_id"),
	}), nil
}

var settingsTabs = []struct {
	resource string
	fields   []string
}{
	{"members", []string{"name"}},
	{"accounts", []string{"name", "kind", "currency", "opening"}},
	{"cards", []string{"name", "member_id", "bill_day", "account_id"}},
	{"categories", []string{"name_he", "name_en", "kind"}},
	{"rates", []string{"currency", "rate", "as_of"}},
}

func (s *server) settings(v view) (string, templ.Component, error) {
	q := v.r.URL.Query()
	tab := q.Get("tab")
	data := pages.ListData{Title: v.t("nav.settings")}
	names := []string{}
	for _, t := range settingsTabs {
		names = append(names, t.resource)
	}
	names = append(names, "preferences")
	if !slices.Contains(names, tab) {
		tab = names[0]
	}
	for _, n := range names {
		data.Tabs = append(data.Tabs, pages.Tab{Label: v.t("tab." + n), Href: ui.URL("/settings", nil, "tab", n), Active: n == tab})
	}
	for _, t := range settingsTabs {
		if t.resource == tab {
			data.Add = ui.URL("/form/"+tab, nil)
			data.Keep = map[string]string{"tab": tab, "sort": q.Get("sort"), "dir": q.Get("dir")}
			data.Filters = v.search()
			data.Table = v.resourceTable(tab, t.fields...)
		}
	}
	if tab == "preferences" {
		settings, err := s.svc.Settings(v.ctx)
		if err != nil {
			return "", nil, err
		}
		data.Preferences = &pages.Preferences{ForecastMonths: strconv.Itoa(settings.ForecastMonths), Effects: settings.Effects}
	}
	return data.Title, pages.List(data), nil
}
