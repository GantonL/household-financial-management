// Package api serves the JSON interface used by scripts and agents.
package api

import (
	"cmp"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/domain"
	"app/service"
	"app/store"
)

var svc = service.New()

type handler = func(*web.Request) *web.Response

// Routes registers /api/v1; Laravel adds the /api prefix.
func Routes(route *routing.Router) {
	route.Get("/v1/openapi.json", func(*web.Request) *web.Response { return reply(200, openAPI()) })
	route.Get("/v1/reports/month", month)
	route.Get("/v1/reports/year", year)
	route.Get("/v1/reports/spending", spending)
	route.Get("/v1/forecast", forecast)
	route.Get("/v1/summary", summary)
	route.Get("/v1/networth", networth)
	route.Get("/v1/projection", projection)
	route.Post("/v1/projection", projection)
	for _, r := range service.Resources {
		base := "/v1/" + r.Name
		route.Get(base, list(r))
		route.Post(base, write(r))
		route.Get(base+"/{id}", get(r))
		route.Patch(base+"/{id}", write(r))
		route.Delete(base+"/{id}", remove(r))
	}
	unknown := func(*web.Request) *web.Response { return problem(404, "not_found", "", "unknown endpoint") }
	route.Any("/v1/{path...}", unknown)
}

// JSONBody rejects malformed bodies in the API's error shape, before the router
// parses them and answers in its own.
func JSONBody(r *web.Request, next web.Next) *web.Response {
	if strings.HasPrefix(r.URL.Path, "/api/v1/") && r.IsJSON() && r.ParseInput() != nil {
		return badJSON()
	}
	return next(r)
}

func badJSON() *web.Response {
	return problem(400, "bad_json", "", "body must be a JSON object")
}

func locale(r *web.Request) string {
	if r.URL.Query().Get("lang") == "en" {
		return "en"
	}
	return "he"
}

func reply(status int, body any) *web.Response { return web.JSON(body).WithStatus(status) }

func problem(status int, code, field, message string) *web.Response {
	return reply(status, map[string]any{"error": map[string]string{"code": code, "field": field, "message": message}})
}

func fail(r *web.Request, err error) *web.Response {
	var invalid *service.Invalid
	switch {
	case errors.As(err, &invalid):
		code := strings.TrimPrefix(invalid.Code, "error.")
		return problem(422, code, invalid.Field, lang.Get(lang.WithLocale(r, "en"), invalid.Code))
	case errors.Is(err, store.ErrNotFound):
		return problem(404, "not_found", "", "not found")
	default:
		slog.ErrorContext(r, "api", "error", err)
		return problem(500, "internal", "", "internal error")
	}
}

// present renders a record with decimal amounts and the same names as input.
func present(r service.Resource, x store.Record) map[string]any {
	out := map[string]any{"id": x["id"]}
	for _, f := range r.Fields {
		v := x[f.Column]
		if n, ok := v.(int64); ok {
			switch f.Type {
			case service.Money, service.Decimal:
				v = f.Display(n)
			case service.Bool:
				v = n == 1
			}
		}
		out[f.Name] = v
	}
	if r.Name == "entries" {
		out["card_id"], out["recurring_id"] = x["card_id"], x["rule_id"]
	}
	if r.Name == "card-bills" {
		out["currency"] = domain.BaseCurrency
	}
	return out
}

func text(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// list filters by any field, q, date_from and date_to, then sorts and paginates.
func list(res service.Resource) handler {
	return func(r *web.Request) *web.Response {
		records, err := svc.List(r, res)
		if err != nil {
			return fail(r, err)
		}
		q := r.URL.Query()
		limit, offset := 100, 0
		items := []map[string]any{}
		for _, x := range records {
			items = append(items, present(res, x))
		}
		for key := range q {
			value := q.Get(key)
			var keep func(map[string]any) bool
			switch key {
			case "limit", "offset":
				n, err := strconv.Atoi(value)
				if err != nil || n < 0 || key == "limit" && (n == 0 || n > 500) {
					return problem(400, "bad_parameter", key, "must be a number; limit is 1 to 500")
				}
				if key == "limit" {
					limit = n
				} else {
					offset = n
				}
				continue
			case "sort":
				continue
			case "q":
				keep = func(m map[string]any) bool {
					return strings.Contains(strings.ToLower(text(m["name"])), strings.ToLower(value))
				}
			case "date_from", "date_to":
				if _, ok := res.Field("date"); !ok {
					return problem(400, "bad_parameter", key, "resource has no date")
				}
				keep = func(m map[string]any) bool {
					if key == "date_from" {
						return text(m["date"]) >= value
					}
					return text(m["date"]) <= value
				}
			default:
				if _, ok := res.Field(key); !ok {
					return problem(400, "bad_parameter", key, "unknown parameter")
				}
				keep = func(m map[string]any) bool { return text(m[key]) == value }
			}
			items = slices.DeleteFunc(items, func(m map[string]any) bool { return !keep(m) })
		}
		if key := q.Get("sort"); key != "" {
			name, desc := strings.CutPrefix(key, "-")
			field, ok := res.Field(name)
			if !ok && name != "id" {
				return problem(400, "bad_parameter", "sort", "unknown field")
			}
			numeric := name == "id" || field.Type == service.Money || field.Type == service.Decimal || field.Type == service.Int || field.Type == service.Ref
			slices.SortStableFunc(items, func(x, y map[string]any) int {
				n := strings.Compare(text(x[name]), text(y[name]))
				if numeric {
					a, _ := strconv.ParseFloat(text(x[name]), 64)
					b, _ := strconv.ParseFloat(text(y[name]), 64)
					n = cmp.Compare(a, b)
				}
				if desc {
					return -n
				}
				return n
			})
		}
		total := len(items)
		start := min(offset, total)
		return reply(200, map[string]any{"items": items[start:min(start+limit, total)], "total": total, "limit": limit, "offset": offset})
	}
}

func get(res service.Resource) handler {
	return func(r *web.Request) *web.Response {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		x, err := svc.Get(r, res, id)
		if err != nil {
			return fail(r, err)
		}
		return reply(200, present(res, x))
	}
}

// write handles POST (create) and PATCH (partial update).
func write(res service.Resource) handler {
	return func(r *web.Request) *web.Response {
		if !r.IsJSON() {
			return problem(415, "unsupported_media_type", "", "send application/json")
		}
		body, err := r.JSON[map[string]json.RawMessage]()
		if err != nil {
			return badJSON()
		}
		in := service.Input{}
		from := ""
		for k, v := range body {
			if k == "from" && res.Name == "recurring" {
				from = service.InputText(v)
				continue
			}
			if _, ok := res.Field(k); !ok {
				return problem(422, "unknown_field", k, "unknown field")
			}
			in[k] = service.InputText(v)
		}
		options := service.Options{From: from, IdempotencyKey: r.Header.Get("Idempotency-Key")}
		status := 200
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if r.Method == http.MethodPost {
			status = 201
			id, err = svc.Create(r, res, in, options)
		} else if err == nil {
			err = svc.Update(r, res, id, in, options)
		} else {
			err = store.ErrNotFound
		}
		var x store.Record
		if err == nil {
			x, err = svc.Get(r, res, id)
		}
		if err != nil {
			return fail(r, err)
		}
		return reply(status, present(res, x))
	}
}

func remove(res service.Resource) handler {
	return func(r *web.Request) *web.Response {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err := svc.Delete(r, res, id, service.Options{From: r.URL.Query().Get("from")}); err != nil {
			return fail(r, err)
		}
		return web.NoContent()
	}
}

func month(r *web.Request) *web.Response {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = svc.ThisMonth(r)
	}
	if !domain.ValidMonth(month) {
		return problem(400, "bad_parameter", "month", "use YYYY-MM")
	}
	d, err := svc.Snapshot(r)
	if err != nil {
		return fail(r, err)
	}
	t := domain.MonthTotals(d.MemberEntries(r.URL.Query().Get("member_id")), month)
	return reply(200, map[string]any{
		"month": month, "currency": domain.BaseCurrency,
		"income": domain.Decimal(t.Income, 2), "expense": domain.Decimal(t.Expense, 2), "net": domain.Decimal(t.Net(), 2),
	})
}

func year(r *web.Request) *web.Response {
	year := r.URL.Query().Get("year")
	if year == "" {
		year = svc.ThisMonth(r)[:4]
	}
	if n, err := strconv.Atoi(year); err != nil || n < 2000 || n > 2100 {
		return problem(400, "bad_parameter", "year", "use YYYY")
	}
	d, err := svc.Snapshot(r)
	if err != nil {
		return fail(r, err)
	}
	return reply(200, struct {
		Currency string `json:"currency"`
		domain.YearReport
	}{domain.BaseCurrency, domain.Year(d.MemberEntries(r.URL.Query().Get("member_id")), year, d.Month)})
}

func forecast(r *web.Request) *web.Response {
	f, _, err := svc.Forecast(r, locale(r))
	if err != nil {
		return fail(r, err)
	}
	return reply(200, struct {
		Currency string `json:"currency"`
		domain.Forecast
	}{domain.BaseCurrency, f})
}
