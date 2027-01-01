package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/domain"
	"app/service"
)

func summary(r *web.Request) *web.Response {
	out, err := svc.Summary(r)
	if err != nil {
		return fail(r, err)
	}
	return reply(200, out)
}

func networth(r *web.Request) *web.Response {
	out, err := svc.NetWorth(r)
	if err != nil {
		return fail(r, err)
	}
	return reply(200, out)
}

func spending(r *web.Request) *web.Response {
	q := r.URL.Query()
	out, err := svc.Spending(r, q.Get("from"), q.Get("to"), locale(r))
	if err != nil {
		return fail(r, err)
	}
	return reply(200, out)
}

type projectionInput struct {
	From     string                   `json:"from"`
	Until    string                   `json:"until"`
	History  int                      `json:"history"`
	Scenario []service.ScenarioValues `json:"scenario"`
}

func projection(r *web.Request) *web.Response {
	in := projectionInput{}
	if r.Method == http.MethodPost {
		if !r.IsJSON() {
			return problem(415, "unsupported_media_type", "", "send application/json")
		}
		body, err := r.JSON[map[string]json.RawMessage]()
		if err != nil {
			return badJSON()
		}
		for k, v := range body {
			switch k {
			case "from":
				in.From = service.InputText(v)
			case "until":
				in.Until = service.InputText(v)
			case "history":
				in.History, err = strconv.Atoi(service.InputText(v))
				if err != nil {
					return problem(400, "bad_parameter", k, "must be a number")
				}
			case "scenario":
				if err := json.Unmarshal(v, &in.Scenario); err != nil {
					return problem(400, "bad_json", k, "scenario must be an array")
				}
			default:
				return problem(422, "unknown_field", k, "unknown field")
			}
		}
	} else {
		q := r.URL.Query()
		in.From, in.Until = q.Get("from"), q.Get("until")
		if h := q.Get("history"); h != "" {
			var err error
			in.History, err = strconv.Atoi(h)
			if err != nil {
				return problem(400, "bad_parameter", "history", "must be a number")
			}
		}
	}
	p, err := svc.Projection(r, locale(r), in.From, in.Until, in.History, in.Scenario)
	if err != nil {
		return fail(r, err)
	}
	return reply(200, projectionView(p))
}

type lineView struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Amount    string `json:"amount"`
	Low       string `json:"low"`
	High      string `json:"high"`
	Estimated bool   `json:"estimated"`
}

type monthView struct {
	Month       string     `json:"month"`
	Income      string     `json:"income"`
	Expense     string     `json:"expense"`
	Net         string     `json:"net"`
	NetLow      string     `json:"net_low"`
	NetHigh     string     `json:"net_high"`
	Balance     string     `json:"projected_balance"`
	BalanceLow  string     `json:"projected_balance_low"`
	BalanceHigh string     `json:"projected_balance_high"`
	Lines       []lineView `json:"lines"`
}

type projectionViewData struct {
	From                  string      `json:"from"`
	Until                 string      `json:"until"`
	Months                []monthView `json:"months"`
	LowestNet             string      `json:"lowest_net"`
	LowestNetMonth        string      `json:"lowest_net_month"`
	LowestBalance         string      `json:"lowest_balance"`
	LowestBalanceMonth    string      `json:"lowest_balance_month"`
	LowestBalanceLow      string      `json:"lowest_balance_low"`
	LowestBalanceLowMonth string      `json:"lowest_balance_low_month"`
	EndBalance            string      `json:"end_balance"`
	AllPositiveNet        bool        `json:"all_positive_net"`
	AllPositiveLowNet     bool        `json:"all_positive_low_net"`
	Assumptions           []string    `json:"assumptions"`
}

func projectionView(p domain.Projection) projectionViewData {
	out := projectionViewData{
		From: p.From, Until: p.Until, LowestNet: service.MoneyText(p.LowestNet), LowestNetMonth: p.LowestNetMonth,
		LowestBalance: service.MoneyText(p.LowestBalance), LowestBalanceMonth: p.LowestBalanceMonth,
		LowestBalanceLow: service.MoneyText(p.LowestBalanceLow), LowestBalanceLowMonth: p.LowestBalanceLowMonth,
		EndBalance: service.MoneyText(p.EndBalance), AllPositiveNet: p.AllPositiveNet,
		AllPositiveLowNet: p.AllPositiveLow, Assumptions: p.Assumptions,
	}
	for _, m := range p.Months {
		mv := monthView{
			Month: m.Month, Income: service.MoneyText(m.Totals.Income), Expense: service.MoneyText(m.Totals.Expense),
			Net: service.MoneyText(m.Totals.Net()), NetLow: service.MoneyText(m.NetLow), NetHigh: service.MoneyText(m.NetHigh),
			Balance: service.MoneyText(m.Balance), BalanceLow: service.MoneyText(m.BalanceLow),
			BalanceHigh: service.MoneyText(m.BalanceHigh), Lines: []lineView{},
		}
		for _, l := range m.Lines {
			mv.Lines = append(mv.Lines, lineView{
				l.Name, l.Kind, service.MoneyText(l.Amount), service.MoneyText(l.Low), service.MoneyText(l.High), l.Estimated,
			})
		}
		out.Months = append(out.Months, mv)
	}
	return out
}
