// Package api serves the JSON interface used by scripts and agents.
package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"household-financial-management/internal/domain"
	"household-financial-management/internal/i18n"
	"household-financial-management/internal/service"
	"household-financial-management/internal/store"
)

const prefix = "/api/v1/"

type api struct{ svc *service.Service }

// NewHandler returns the /api/v1 routes.
func NewHandler(svc *service.Service) http.Handler {
	a := &api{svc}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+prefix+"openapi.json", func(w http.ResponseWriter, _ *http.Request) { reply(w, 200, openAPI()) })
	mux.HandleFunc("GET "+prefix+"reports/month", a.month)
	mux.HandleFunc("GET "+prefix+"reports/year", a.year)
	mux.HandleFunc("GET "+prefix+"forecast", a.forecast)
	for _, r := range service.Resources {
		base := prefix + r.Name
		mux.HandleFunc("GET "+base, a.list(r))
		mux.HandleFunc("POST "+base, a.write(r))
		mux.HandleFunc("GET "+base+"/{id}", a.get(r))
		mux.HandleFunc("PATCH "+base+"/{id}", a.write(r))
		mux.HandleFunc("DELETE "+base+"/{id}", a.remove(r))
	}
	mux.HandleFunc(prefix, func(w http.ResponseWriter, _ *http.Request) { problem(w, 404, "not_found", "", "unknown endpoint") })
	return mux
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func problem(w http.ResponseWriter, status int, code, field, message string) {
	reply(w, status, map[string]any{"error": map[string]string{"code": code, "field": field, "message": message}})
}

func fail(w http.ResponseWriter, err error) {
	var invalid *service.Invalid
	switch {
	case errors.As(err, &invalid):
		code := strings.TrimPrefix(invalid.Code, "error.")
		problem(w, 422, code, invalid.Field, i18n.T(i18n.With(context.Background(), i18n.English), invalid.Code))
	case errors.Is(err, store.ErrNotFound):
		problem(w, 404, "not_found", "", "not found")
	default:
		log.Printf("api: %v", err)
		problem(w, 500, "internal", "", "internal error")
	}
}

// present renders a record with decimal amounts and the same names as input.
func present(r service.Resource, x store.Record) map[string]any {
	out := map[string]any{"id": x["id"]}
	for _, f := range r.Fields {
		v := x[f.Column]
		if n, ok := v.(int64); ok {
			switch f.Type {
			case service.Money:
				v = domain.Decimal(n, 2)
			case service.Rate:
				v = domain.Decimal(n, 6)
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
func (a *api) list(res service.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		records, err := a.svc.List(r.Context(), res)
		if err != nil {
			fail(w, err)
			return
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
					problem(w, 400, "bad_parameter", key, "must be a number; limit is 1 to 500")
					return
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
					problem(w, 400, "bad_parameter", key, "resource has no date")
					return
				}
				keep = func(m map[string]any) bool {
					if key == "date_from" {
						return text(m["date"]) >= value
					}
					return text(m["date"]) <= value
				}
			default:
				if _, ok := res.Field(key); !ok {
					problem(w, 400, "bad_parameter", key, "unknown parameter")
					return
				}
				keep = func(m map[string]any) bool { return text(m[key]) == value }
			}
			items = slices.DeleteFunc(items, func(m map[string]any) bool { return !keep(m) })
		}
		if key := q.Get("sort"); key != "" {
			name, desc := strings.CutPrefix(key, "-")
			field, ok := res.Field(name)
			if !ok && name != "id" {
				problem(w, 400, "bad_parameter", "sort", "unknown field")
				return
			}
			numeric := name == "id" || field.Type == service.Money || field.Type == service.Rate || field.Type == service.Int || field.Type == service.Ref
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
		reply(w, 200, map[string]any{"items": items[start:min(start+limit, total)], "total": total, "limit": limit, "offset": offset})
	}
}

func (a *api) get(res service.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		x, err := a.svc.Get(r.Context(), res, id)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, 200, present(res, x))
	}
}

// write handles POST (create) and PATCH (partial update).
func (a *api) write(res service.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
			problem(w, 415, "unsupported_media_type", "", "send application/json")
			return
		}
		var body map[string]any
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		if err := dec.Decode(&body); err != nil {
			problem(w, 400, "bad_json", "", "body must be a JSON object")
			return
		}
		in := service.Input{}
		from := ""
		for k, v := range body {
			if k == "from" && res.Name == "recurring" {
				from = text(v)
				continue
			}
			if _, ok := res.Field(k); !ok {
				problem(w, 422, "unknown_field", k, "unknown field")
				return
			}
			in[k] = text(v)
		}
		options := service.Options{From: from, IdempotencyKey: r.Header.Get("Idempotency-Key")}
		status := 200
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if r.Method == http.MethodPost {
			status = 201
			id, err = a.svc.Create(r.Context(), res, in, options)
		} else if err == nil {
			err = a.svc.Update(r.Context(), res, id, in, options)
		} else {
			err = store.ErrNotFound
		}
		var x store.Record
		if err == nil {
			x, err = a.svc.Get(r.Context(), res, id)
		}
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, status, present(res, x))
	}
}

func (a *api) remove(res service.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err := a.svc.Delete(r.Context(), res, id, service.Options{From: r.URL.Query().Get("from")}); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
