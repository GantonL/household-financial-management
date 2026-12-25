// Package pages builds the props of each screen.
package pages

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/domain"
	"app/service"
	"app/store"
	"app/view"
)

var svc = service.New()

// render builds a screen from a snapshot of the data.
func render(component string, build func(screen) (inertia.Props, error)) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		d, err := svc.Snapshot(r)
		if err != nil {
			return web.Fail(err)
		}
		props, err := build(screen{Snapshot: d, r: r, lang: lang.Locale(r)})
		if err != nil {
			return web.Fail(err)
		}
		return inertia.Render(component, props)
	}
}

var (
	Month     = render("Month", month)
	Year      = render("Year", year)
	Forecast  = render("Forecast", forecast)
	Recurring = render("List", recurring)
	Settings  = render("List", settings)
)

// screen carries what every page needs.
type screen struct {
	*service.Snapshot
	r    *web.Request
	lang string
}

func (v screen) t(k string) string { return lang.Get(v.r, k) }

var ils = view.ILS

func query(v screen) url.Values { return v.r.URL.Query() }

func (v screen) monthName(month string) string {
	n, _ := strconv.Atoi(month[5:])
	return v.t("month."+strconv.Itoa(n)) + " " + month[:4]
}

func shortDate(d string) string { return d[8:] + "/" + d[5:7] }

func id(n int64) string { return strconv.FormatInt(n, 10) }

func (v screen) memberFilter() view.Filter {
	o := []view.Option{{Label: v.t("member.all")}, {Value: "0", Label: v.t("member.home")}}
	for _, m := range v.Live("members") {
		o = append(o, view.Option{Value: id(m.Int("id")), Label: m.Str("name")})
	}
	return view.Filter{Name: "member", Label: v.t("field.member_id"), Value: query(v).Get("member"), Options: o}
}

func (v screen) who(member int64) string {
	if member == 0 {
		return v.t("member.home")
	}
	return v.Label("members", member, v.lang)
}

func (v screen) categoryName(category int64) string {
	if category == 0 {
		return v.t("category.none")
	}
	return v.Label("categories", category, v.lang)
}

func (v screen) entryRow(e domain.Entry) view.Row {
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
	money := view.Of(amount)
	row := view.Row{
		Edit:   view.URL("/form/"+resource, nil, "id", id(e.ID)),
		Delete: "/form/" + resource + "/" + id(e.ID),
		Cells: []view.Cell{
			{Text: shortDate(e.Date), Sort: e.Date},
			{Text: e.Name, Sort: e.Name},
			{Text: category, Sort: category},
			{Text: v.who(e.Member), Sort: v.who(e.Member)},
			{Money: &money, Sort: base},
		},
	}
	// A transfer is neither income nor expense, so it is shown unsigned.
	if e.Kind == domain.Transfer {
		row.Cells[4] = view.Cell{Text: money.Text, Sort: base}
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

func (v screen) bills(month string) []Bill {
	var out []Bill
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
		b := Bill{Name: c.Str("name")}
		if found != nil {
			b.Date, b.Amount, b.Expected = shortDate(found.Date), ils(-found.Base), found.Expected
			b.Href = view.URL("/form/card-bills", nil, "id", id(found.ID))
		} else {
			due := domain.DayOfMonth(month, int(c.Int("bill_day")))
			if month == v.Month && due < v.Today {
				due = domain.DayOfMonth(domain.AddMonths(month, 1), int(c.Int("bill_day")))
			}
			b.Date, b.Missing = shortDate(due), true
			b.Href = view.URL("/form/card-bills", nil, "card_id", id(card), "date", due)
		}
		out = append(out, b)
	}
	return out
}

// history builds the income/expense bar chart; each bar links to its month.
func (v screen) history(entries []domain.Entry, months []string, path string) map[string]any {
	var labels, links []string
	var in, out []float64
	for _, m := range months {
		t := domain.MonthTotals(entries, m)
		labels = append(labels, v.monthName(m))
		links = append(links, view.URL(path, nil, "month", m, "member", query(v).Get("member")))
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
func (v screen) doughnut(sums map[int64]int64, link func(category int64) string) any {
	categories := make([]int64, 0, len(sums))
	for c := range sums {
		categories = append(categories, c)
	}
	slices.SortFunc(categories, func(a, b int64) int { return view.Compare(sums[b], sums[a]) })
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

func month(v screen) (inertia.Props, error) {
	q := query(v)
	month := q.Get("month")
	if !domain.ValidMonth(month) {
		month = v.Month
	}
	entries := v.MemberEntries(q.Get("member"))
	kind, category := q.Get("kind"), q.Get("category")

	var rows []view.Row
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
	t := view.NewTable(query(v), []view.Column{
		{Key: "date", Label: v.t("field.date")},
		{Key: "name", Label: v.t("field.name")},
		{Key: "category", Label: v.t("field.category_id"), Wide: true},
		{Key: "member", Label: v.t("field.member_id"), Wide: true},
		{Key: "amount", Label: v.t("field.amount")},
	}, rows, "date", false)
	t.Empty, t.EmptyBody = v.t("empty.title"), v.t("empty.body")

	kinds := []view.Option{{Label: v.t("filter.allKinds")}}
	for _, k := range []string{domain.Income, domain.Expense, domain.Transfer} {
		kinds = append(kinds, view.Option{Value: k, Label: v.t("option." + k)})
	}
	categories := []view.Option{{Label: v.t("filter.allCategories")}, {Value: "0", Label: v.t("category.none")}, {Value: "-1", Label: v.t("category.card")}}
	for _, c := range v.Live("categories") {
		categories = append(categories, view.Option{Value: id(c.Int("id")), Label: v.categoryName(c.Int("id"))})
	}

	totals := domain.MonthTotals(entries, month)
	link := func(k string) string { return view.URL("/", q, "month", month, "kind", k, "category", "") }
	var months []string
	for i := -5; i <= 0; i++ {
		months = append(months, domain.AddMonths(month, i))
	}
	at := func(m string) string { return view.URL("/", q, "month", m, "q", "") }
	data := MonthData{
		Month: month, Current: month == v.Month, Title: v.monthName(month),
		Prev: at(domain.AddMonths(month, -1)), Next: at(domain.AddMonths(month, 1)), Today: at(v.Month),
		Income: ils(totals.Income), Expense: ils(totals.Expense), Net: ils(totals.Net()),
		IncomeLink: link(domain.Income), ExpenseLink: link(domain.Expense), NetLink: link(""),
		Setup: len(v.Live("members")) == 0,
		Filters: []view.Filter{
			{Name: "q", Label: v.t("filter.search"), Value: q.Get("q")},
			v.memberFilter(),
			{Name: "kind", Label: v.t("field.kind"), Value: kind, Options: kinds},
			{Name: "category", Label: v.t("field.category_id"), Value: category, Options: categories},
		},
		Table: t, Bills: v.bills(month),
		History: v.history(entries, months, "/"),
		Categories: v.doughnut(byCategory, func(c int64) string {
			return view.URL("/", q, "month", month, "category", id(c), "kind", "")
		}),
	}
	for _, a := range v.Live("accounts") {
		data.Accounts = append(data.Accounts, Account{
			Name:    a.Str("name"),
			Balance: view.Of(domain.Money{Minor: v.AccountBalance(a), Currency: a.Str("currency")}),
		})
	}
	return inertia.Props{"data": data}, nil
}

func year(v screen) (inertia.Props, error) {
	q := query(v)
	year, err := strconv.Atoi(q.Get("year"))
	if err != nil || year < 2000 || year > 2100 {
		year, _ = strconv.Atoi(v.Month[:4])
	}
	entries := v.MemberEntries(q.Get("member"))
	report := domain.Year(entries, strconv.Itoa(year), v.Month)
	var rows []view.Row
	var months []string
	for _, m := range report.Months {
		months = append(months, m.Month)
		in, out, net := ils(m.Income), ils(-m.Expense), ils(m.Net())
		rows = append(rows, view.Row{
			Href: view.URL("/", nil, "month", m.Month, "member", q.Get("member")),
			Cells: []view.Cell{
				{Text: v.monthName(m.Month), Sort: m.Month},
				{Money: &in, Sort: m.Income},
				{Money: &out, Sort: m.Expense},
				{Money: &net, Sort: m.Net()},
			},
		})
	}
	title := v.t("nav.year") + " " + strconv.Itoa(year)
	return inertia.Props{"data": YearData{
		Title: title,
		Prev:  view.URL("/year", q, "year", strconv.Itoa(year-1)), Next: view.URL("/year", q, "year", strconv.Itoa(year+1)),
		Income: ils(report.Average.Income), Expense: ils(report.Average.Expense), Net: ils(report.Average.Net()),
		Averaged: report.Averaged,
		Filters:  []view.Filter{v.memberFilter()},
		History:  v.history(entries, months, "/"), Categories: v.doughnut(report.ByExpense, nil),
		Table: view.NewTable(query(v), []view.Column{
			{Key: "month", Label: v.t("field.month")},
			{Key: "income", Label: v.t("stat.income")},
			{Key: "expense", Label: v.t("stat.expense")},
			{Key: "net", Label: v.t("stat.net")},
		}, rows, "month", false),
	}}, nil
}

func forecast(v screen) (inertia.Props, error) {
	f, past, err := svc.Forecast(v.r, v.lang)
	if err != nil {
		return nil, err
	}
	kind := query(v).Get("kind")
	var rows []view.Row
	for _, l := range f.Lines {
		if kind != "" && l.Kind != kind {
			continue
		}
		signed := l.Amount
		if l.Kind == domain.Expense {
			signed = -signed
		}
		amount := ils(signed)
		source := v.t("source.known")
		if l.Estimated {
			source = v.t("source.estimated")
		}
		span := ""
		if l.Low != l.High {
			span = ils(l.Low).Text + " – " + ils(l.High).Text
		}
		rows = append(rows, view.Row{Cells: []view.Cell{
			{Text: l.Name, Sort: l.Name},
			{Text: source, Sort: source},
			{Text: span, Sort: l.High - l.Low},
			{Money: &amount, Sort: amount.Minor},
		}})
	}
	t := view.NewTable(query(v), []view.Column{
		{Key: "name", Label: v.t("field.name")},
		{Key: "source", Label: v.t("field.source")},
		{Key: "range", Label: v.t("field.range"), Wide: true},
		{Key: "amount", Label: v.t("field.amount")},
	}, rows, "amount", false)
	t.Empty, t.EmptyBody = v.t("forecast.emptyTitle"), v.t("forecast.emptyBody")

	data := ForecastData{
		Title:  v.t("nav.forecast") + " · " + v.monthName(f.Month),
		Income: ils(f.Total.Income), Expense: ils(f.Total.Expense), Net: ils(f.Total.Net()),
		Low: ils(f.Low), High: ils(f.High), Balance: ils(f.Balance),
		Filters: []view.Filter{
			{Name: "q", Label: v.t("filter.search"), Value: query(v).Get("q")},
			{Name: "kind", Label: v.t("field.kind"), Value: kind, Options: []view.Option{
				{Label: v.t("filter.allKinds")},
				{Value: domain.Income, Label: v.t("option.income")},
				{Value: domain.Expense, Label: v.t("option.expense")},
			}},
		},
		Table: t,
	}
	for _, p := range past {
		data.Past = append(data.Past, PastForecast{
			Month: v.monthName(p.Month), Predicted: ils(p.Predicted.Net()), Actual: ils(p.Actual.Net()),
		})
	}
	return inertia.Props{"data": data}, nil
}

// cell presents a stored field for a generated table.
func (v screen) cell(f service.Field, r store.Record) view.Cell {
	raw := f.Display(r[f.Column])
	switch f.Type {
	case service.Money, service.Rate:
		n := r.Int(f.Column)
		if f.Type == service.Money {
			currency := r.Str("currency")
			if currency == "" {
				currency = domain.BaseCurrency
			}
			money := view.Of(domain.Money{Minor: n, Currency: currency})
			return view.Cell{Money: &money, Sort: n}
		}
		return view.Cell{Text: strings.TrimRight(strings.TrimRight(raw, "0"), "."), Sort: n}
	case service.Int:
		return view.Cell{Text: raw, Sort: r.Int(f.Column)}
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
	return view.Cell{Text: raw, Sort: raw}
}

// resourceTable lists a resource with the given fields as columns. The second
// column opens the editor, so fields are ordered to put the name there.
func (v screen) resourceTable(resource string, fields ...string) view.Table {
	res, _ := service.Lookup(resource)
	columns := []view.Column{{Key: "#", Label: "#", Wide: true}}
	for i, name := range fields {
		columns = append(columns, view.Column{Key: name, Label: v.t("field." + name), Wide: i > 2})
	}
	var rows []view.Row
	for n, record := range v.Live(resource) {
		key := id(record.Int("id"))
		row := view.Row{
			Edit:   view.URL("/form/"+resource, nil, "id", key),
			Delete: "/form/" + resource + "/" + key,
			Cells:  []view.Cell{{Text: strconv.Itoa(n + 1), Sort: record.Int("id")}},
		}
		for _, name := range fields {
			f, _ := res.Field(name)
			row.Cells = append(row.Cells, v.cell(f, record))
		}
		rows = append(rows, row)
	}
	t := view.NewTable(query(v), columns, rows, "#", false)
	t.Empty, t.EmptyBody = v.t("list.emptyTitle"), v.t("list.emptyBody")
	return t
}

func (v screen) search() []view.Filter {
	return []view.Filter{{Name: "q", Label: v.t("filter.search"), Value: query(v).Get("q")}}
}

func recurring(v screen) (inertia.Props, error) {
	title := v.t("nav.recurring")
	return inertia.Props{"data": ListData{
		Title: title, Add: view.URL("/form/recurring", nil),
		Filters: v.search(),
		Table:   v.resourceTable("recurring", "name", "amount", "freq", "every", "start_date", "end_date", "member_id"),
	}}, nil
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

func settings(v screen) (inertia.Props, error) {
	q := query(v)
	tab := q.Get("tab")
	data := ListData{Title: v.t("nav.settings")}
	names := []string{}
	for _, t := range settingsTabs {
		names = append(names, t.resource)
	}
	names = append(names, "preferences")
	if !slices.Contains(names, tab) {
		tab = names[0]
	}
	for _, n := range names {
		data.Tabs = append(data.Tabs, Tab{Label: v.t("tab." + n), Href: view.URL("/settings", nil, "tab", n), Active: n == tab})
	}
	for _, t := range settingsTabs {
		if t.resource == tab {
			data.Add = view.URL("/form/"+tab, nil)
			data.Filters = v.search()
			data.Table = v.resourceTable(tab, t.fields...)
		}
	}
	if tab == "preferences" {
		preferences, err := svc.Settings(v.r)
		if err != nil {
			return nil, err
		}
		data.Preferences = &Preferences{ForecastMonths: strconv.Itoa(preferences.ForecastMonths), Effects: preferences.Effects}
	}
	return inertia.Props{"data": data}, nil
}
