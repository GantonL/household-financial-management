package pages

import (
	"cmp"
	"slices"
	"strconv"

	"go.laravel.com/inertia"

	"app/domain"
	"app/service"
	"app/view"
)

var (
	NetWorth = render("NetWorth", networth)
	Assets   = render("List", assets)
	Holdings = render("List", holdings)
)

type Scenario struct {
	Rate string `json:"rate"`
	Date string `json:"date"`
}

type GoalData struct {
	Target        view.Money `json:"target"`
	Expense       view.Money `json:"expense"`
	Saving        view.Money `json:"saving"`
	Withdrawal    string     `json:"withdrawal"`
	LiquidPercent float64    `json:"liquidPercent"`
	TotalPercent  float64    `json:"totalPercent"`
	MonthsCovered int64      `json:"monthsCovered"`
	Reached       string     `json:"reached"`
	Scenarios     []Scenario `json:"scenarios"`
}

type NetWorthData struct {
	Title       string      `json:"title"`
	Empty       bool        `json:"empty"`
	Notice      string      `json:"notice"`
	Total       view.Money  `json:"total"`
	Liquid      view.Money  `json:"liquid"`
	MonthChange view.Money  `json:"monthChange"`
	YearChange  view.Money  `json:"yearChange"`
	Goal        GoalData    `json:"goal"`
	Ranges      []Tab       `json:"ranges"`
	Journey     view.Chart  `json:"journey"`
	Allocation  *view.Chart `json:"allocation"`
	Liquidity   *view.Chart `json:"liquidity"`
	Changes     view.Table  `json:"changes"`
	Excluded    []Account   `json:"excluded"`
}

var scenarioRates = []int64{300, 500, 700}

const journeyRanges = "year all goal"

func (v screen) priceNotice(p *service.Portfolio) string {
	switch {
	case p.Unpriced:
		return v.t("warning.unpriced")
	case !p.Live:
		return v.t("warning.pricesOffline")
	}
	return ""
}

// reached names the month a projection gets to the goal.
func (v screen) reached(g domain.Goal, liquid int64) string {
	series, ok := g.Project(liquid)
	switch {
	case !ok:
		return v.t("goal.outOfReach")
	case len(series) == 0:
		return v.t("goal.reached")
	}
	return v.monthName(domain.AddMonths(v.Month, len(series)))
}

func shekels(minor int64) float64 { return float64(minor) / 100 }

// journey charts worth by category over time, and in the goal range the
// projected liquid worth up to the target.
func (v screen) journey(history []domain.Point, goal domain.Goal, span string) view.Chart {
	if span == "year" && len(history) > 13 {
		history = history[len(history)-13:]
	}
	var future []int64
	if span == "goal" && len(history) > 0 {
		future, _ = goal.Project(history[len(history)-1].Liquid)
	}
	var labels []string
	for _, p := range history {
		labels = append(labels, v.monthName(p.Month))
	}
	for i := range future {
		labels = append(labels, v.monthName(domain.AddMonths(v.Month, i+1)))
	}
	// line builds a dataset over all labels, with gaps where at returns false.
	line := func(at func(int) (int64, bool)) []any {
		out := make([]any, len(labels))
		for i := range out {
			if n, ok := at(i); ok {
				out[i] = shekels(n)
			}
		}
		return out
	}
	past := func(value func(domain.Point) int64) []any {
		return line(func(i int) (int64, bool) {
			if i < len(history) {
				return value(history[i]), true
			}
			return 0, false
		})
	}
	chart := view.Chart{Type: "line", Labels: labels, Stacked: true}
	for i, category := range domain.Categories {
		if !slices.ContainsFunc(history, func(p domain.Point) bool { return p.ByCategory[category] != 0 }) {
			continue
		}
		stack := "assets"
		if domain.IsDebt(category) {
			stack = "debts"
		}
		chart.Series = append(chart.Series, view.Series{
			Label: v.t("option." + category), Color: categoryColor(i), Fill: true, Stack: stack,
			Data: past(func(p domain.Point) int64 { return p.ByCategory[category] }),
		})
	}
	chart.Series = append(chart.Series, view.Series{
		Label: v.t("stat.liquid"), Color: "--color-foreground", Stack: "liquid",
		Data: past(func(p domain.Point) int64 { return p.Liquid }),
	})
	if len(future) > 0 {
		now := len(history) - 1
		chart.Series = append(chart.Series,
			view.Series{Label: v.t("goal.projection"), Color: "--color-primary-strong", Stack: "projection", Dashed: true,
				Data: line(func(i int) (int64, bool) {
					switch {
					case i < now:
						return 0, false
					case i == now:
						return history[now].Liquid, true
					}
					return future[i-now-1], true
				})},
			view.Series{Label: v.t("goal.target"), Color: "--color-warn", Stack: "target", Dashed: true,
				Data: line(func(int) (int64, bool) { return goal.Target(), true })},
		)
	}
	return chart
}

func categoryColor(i int) string { return "--color-series-" + strconv.Itoa(i+1) }

// split charts positive amounts as parts of a whole.
func split(labels []string, colors []string, amounts []int64) *view.Chart {
	chart := view.Chart{Type: "doughnut"}
	var data []any
	for i, n := range amounts {
		if n > 0 {
			chart.Labels = append(chart.Labels, labels[i])
			chart.Colors = append(chart.Colors, colors[i])
			data = append(data, shekels(n))
		}
	}
	if data == nil {
		return nil
	}
	chart.Series = []view.Series{{Data: data}}
	return &chart
}

func networth(v screen) (inertia.Props, error) {
	p, err := svc.Portfolio(v.r, v.Snapshot)
	if err != nil {
		return nil, err
	}
	goal, _, err := svc.Goal(v.r, v.Snapshot)
	if err != nil {
		return nil, err
	}
	history := domain.History(p.Assets, v.Month)
	data := NetWorthData{Title: v.t("nav.networth"), Empty: len(v.Live("assets")) == 0, Notice: v.priceNotice(p)}
	for _, a := range p.Assets {
		if !a.Included {
			data.Excluded = append(data.Excluded, Account{Name: a.Name, Balance: view.Worth(a.Latest(v.Month))})
		}
	}
	var current, previous, yearAgo domain.Point
	if n := len(history); n > 0 {
		current, previous, yearAgo = history[n-1], history[max(n-2, 0)], history[max(n-13, 0)]
	}
	data.Total, data.Liquid = ils(current.Total), ils(current.Liquid)
	data.MonthChange, data.YearChange = ils(current.Total-previous.Total), ils(current.Total-yearAgo.Total)

	data.Goal = GoalData{
		Target: view.Worth(goal.Target()), Expense: view.Worth(goal.MonthlyExpense), Saving: view.Worth(goal.MonthlySaving),
		Withdrawal:    domain.Decimal(goal.WithdrawalBP, 2),
		LiquidPercent: domain.Percent(current.Liquid, goal.Target()),
		TotalPercent:  domain.Percent(current.Total, goal.Target()),
	}
	if goal.MonthlyExpense > 0 {
		data.Goal.MonthsCovered = max(current.Liquid, 0) / goal.MonthlyExpense
		data.Goal.Reached = v.reached(goal, current.Liquid)
		for _, rate := range scenarioRates {
			g := goal
			g.ReturnBP = rate
			data.Goal.Scenarios = append(data.Goal.Scenarios, Scenario{strconv.FormatInt(rate/100, 10) + "%", v.reached(g, current.Liquid)})
		}
	}

	span := cmp.Or(query(v).Get("range"), "all")
	for _, s := range []string{"year", "all", "goal"} {
		data.Ranges = append(data.Ranges, Tab{Label: v.t("range." + s), Href: view.URL("/networth", nil, "range", s), Active: s == span})
	}
	data.Journey = v.journey(history, goal, span)

	var names, colors []string
	var amounts []int64
	var rows []view.Row
	for i, category := range domain.Categories {
		now, before := current.ByCategory[category], previous.ByCategory[category]
		name := v.t("option." + category)
		names, colors, amounts = append(names, name), append(colors, categoryColor(i)), append(amounts, now)
		if now == 0 && before == 0 {
			continue
		}
		was, is, change := view.Worth(before), view.Worth(now), ils(now-before)
		rows = append(rows, view.Row{Cells: []view.Cell{
			{Text: name, Sort: name},
			{Money: &was, Sort: before},
			{Money: &is, Sort: now},
			{Money: &change, Sort: now - before},
		}})
	}
	data.Allocation = split(names, colors, amounts)
	data.Liquidity = split(
		[]string{v.t("stat.liquid"), v.t("stat.locked")},
		[]string{categoryColor(0), categoryColor(2)},
		[]int64{current.Liquid, current.Total - current.Liquid},
	)
	data.Changes = view.NewTable(query(v), []view.Column{
		{Key: "category", Label: v.t("field.category")},
		{Key: "before", Label: v.t("field.before"), Wide: true},
		{Key: "now", Label: v.t("field.now")},
		{Key: "change", Label: v.t("field.change")},
	}, rows, "now", true)
	data.Changes.Empty, data.Changes.EmptyBody = v.t("list.emptyTitle"), v.t("networth.emptyBody")
	return inertia.Props{"data": data}, nil
}

func assets(v screen) (inertia.Props, error) {
	p, err := svc.Portfolio(v.r, v.Snapshot)
	if err != nil {
		return nil, err
	}
	month := svc.ValueMonth(v.r, query(v).Get("month"))
	values := map[int64]domain.Asset{}
	for _, a := range p.Assets {
		values[a.ID] = a
	}
	var rows []view.Row
	for _, r := range v.Live("assets") {
		asset := values[r.Int("id")]
		key := id(asset.ID)
		category, member := v.t("option."+asset.Category), v.who(r.Int("member_id"))
		worth := asset.Latest(month)
		value := view.Worth(worth)
		if domain.IsDebt(asset.Category) {
			value = view.Worth(-worth)
		}
		kind := ""
		if p.Computed[asset.ID] && month == v.Month {
			kind = v.t("badge.auto")
		}
		rows = append(rows, view.Row{
			Edit:   view.URL("/form/assets", nil, "id", key),
			Delete: "/form/assets/" + key,
			Cells: []view.Cell{
				{Text: category, Sort: category},
				{Text: asset.Name, Sort: asset.Name},
				{Text: member, Sort: member},
				{Money: &value, Sort: value.Minor, Badge: kind},
			},
		})
	}
	t := view.NewTable(query(v), []view.Column{
		{Key: "category", Label: v.t("field.category"), Wide: true},
		{Key: "name", Label: v.t("field.name")},
		{Key: "member", Label: v.t("field.member_id"), Wide: true},
		{Key: "value", Label: v.t("field.value")},
	}, rows, "category", false)
	t.Empty, t.EmptyBody = v.t("list.emptyTitle"), v.t("networth.emptyBody")

	at := func(m string) string { return view.URL("/networth/assets", nil, "month", m) }
	period := &Period{Label: v.monthName(month), Prev: at(domain.AddMonths(month, -1))}
	if month < v.Month {
		period.Next = at(domain.AddMonths(month, 1))
	}
	return inertia.Props{"data": ListData{
		Title: v.t("nav.assets"), Add: view.URL("/form/assets", nil), Filters: v.search(), Table: t,
		Notice: v.priceNotice(p), Period: period,
		Actions: []view.Option{{Label: v.t("action.updateValues"), Value: view.URL("/networth/values", nil, "month", month)}},
	}}, nil
}

func holdings(v screen) (inertia.Props, error) {
	p, err := svc.Portfolio(v.r, v.Snapshot)
	if err != nil {
		return nil, err
	}
	var rows []view.Row
	for _, h := range p.Holdings {
		key := id(h.ID)
		quantity := service.Field{Type: service.Decimal, Places: 8}.Display(h.Quantity)
		price := view.Cell{Text: "—", Sort: int64(0)}
		if h.Price != 0 {
			m := view.Of(domain.Money{Minor: (h.Price + 5_000) / 10_000, Currency: h.PriceCurrency})
			m.Plain = true
			price = view.Cell{Money: &m, Sort: h.Price}
		}
		value := view.Worth(h.Value)
		gain := view.Cell{Text: "—", Sort: int64(0)}
		if h.Cost > 0 && h.Price != 0 {
			percent := domain.Percent(h.Value-h.Cost, h.Cost)
			m := ils(h.Value - h.Cost)
			gain = view.Cell{Money: &m, Sort: m.Minor, Badge: strconv.FormatFloat(percent, 'f', 1, 64) + "%"}
		}
		rows = append(rows, view.Row{
			Edit:   view.URL("/form/holdings", nil, "id", key),
			Delete: "/form/holdings/" + key,
			Cells: []view.Cell{
				{Text: cmp.Or(h.Symbol, "—"), Sort: h.Symbol},
				{Text: h.Name, Sort: h.Name},
				{Text: quantity, Sort: h.Quantity},
				price,
				{Money: &value, Sort: h.Value},
				gain,
			},
		})
	}
	t := view.NewTable(query(v), []view.Column{
		{Key: "symbol", Label: v.t("column.symbol"), Wide: true},
		{Key: "name", Label: v.t("field.name")},
		{Key: "quantity", Label: v.t("field.quantity"), Wide: true},
		{Key: "price", Label: v.t("column.price"), Wide: true},
		{Key: "value", Label: v.t("field.value")},
		{Key: "gain", Label: v.t("field.gain"), Wide: true},
	}, rows, "value", true)
	t.Empty, t.EmptyBody = v.t("list.emptyTitle"), v.t("holdings.emptyBody")
	return inertia.Props{"data": ListData{
		Title: v.t("nav.holdings"), Add: view.URL("/form/holdings", nil), Filters: v.search(), Table: t,
		Notice: v.priceNotice(p),
	}}, nil
}
