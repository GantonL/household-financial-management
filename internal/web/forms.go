package web

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"

	"household-financial-management/internal/domain"
	"household-financial-management/internal/i18n"
	"household-financial-management/internal/service"
	"household-financial-management/internal/store"
	ui "household-financial-management/internal/web/components"
)

func resourceOf(w http.ResponseWriter, r *http.Request) (service.Resource, int64, bool) {
	res, ok := service.Lookup(r.PathValue("resource"))
	id, err := int64(0), error(nil)
	if v := r.PathValue("id"); v != "" {
		id, err = strconv.ParseInt(v, 10, 64)
	}
	if !ok || err != nil {
		http.NotFound(w, r)
		return res, 0, false
	}
	return res, id, true
}

// display formats a stored value for an input.
func display(f service.Field, v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int64:
		switch f.Type {
		case service.Money:
			return domain.Decimal(x, 2)
		case service.Rate:
			return domain.Decimal(x, 6)
		}
		return strconv.FormatInt(x, 10)
	}
	return ""
}

func options(r *http.Request, d *service.Snapshot, f service.Field, current string) []ui.Option {
	ctx := r.Context()
	var out []ui.Option
	switch f.Type {
	case service.Select:
		for _, o := range f.Options {
			out = append(out, ui.Option{Value: o, Label: i18n.T(ctx, "option."+o)})
		}
	case service.Currency:
		for _, c := range d.Currencies() {
			out = append(out, ui.Option{Value: c, Label: c})
		}
	case service.Ref:
		if !f.Required {
			key := "form.none"
			if f.Ref == "members" {
				key = "member.home"
			}
			out = append(out, ui.Option{Label: i18n.T(ctx, key)})
		}
		for _, x := range d.Records[f.Ref] {
			id := strconv.FormatInt(x.Int("id"), 10)
			// A deleted record stays selectable on the entries that already use it.
			if x["deleted_at"] == nil || id == current {
				o := ui.Option{Value: id, Label: d.Label(f.Ref, x.Int("id"), i18n.From(ctx))}
				if f.Ref == "categories" {
					o.Kind = x.Str("kind")
				}
				out = append(out, o)
			}
		}
	}
	return out
}

var inputTypes = map[service.Type]string{
	service.Text: "text", service.Money: "number", service.Rate: "number", service.Int: "number",
	service.Date: "date", service.Bool: "checkbox",
	service.Select: "select", service.Ref: "select", service.Currency: "select",
}

var addTabs = []string{"entries", "recurring", "card-bills"}

func (s *server) form(w http.ResponseWriter, r *http.Request) {
	res, _, ok := resourceOf(w, r)
	if !ok {
		return
	}
	d, err := s.svc.Snapshot(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	ctx, q := r.Context(), r.URL.Query()
	id, _ := strconv.ParseInt(q.Get("id"), 10, 64)
	record := store.Record{}
	if id != 0 {
		if record, err = s.svc.Get(ctx, res, id); err != nil {
			fail(w, r, err)
			return
		}
	}
	f := ui.Form{Action: "/form/" + res.Name, Title: i18n.T(ctx, "add."+res.Name), Edit: id != 0, Hidden: map[string]string{}}
	if id != 0 {
		f.Action += "/" + strconv.FormatInt(id, 10)
		f.Title = i18n.T(ctx, "edit."+res.Name)
	} else if slices.Contains(addTabs, res.Name) {
		f.Active = "/form/" + res.Name
		for _, t := range addTabs {
			f.Tabs = append(f.Tabs, ui.Option{Value: "/form/" + t, Label: i18n.T(ctx, "tab."+t)})
		}
	}
	from := q.Get("from")
	for _, field := range res.Fields {
		value := display(field, record[field.Column])
		if id == 0 {
			value = field.Default
			switch {
			case q.Has(field.Name):
				value = q.Get(field.Name)
			case field.Name == "date" || field.Name == "start_date" || field.Name == "as_of":
				value = d.Today
			case field.Name == "currency" && value == "":
				value = domain.BaseCurrency
			}
		}
		if field.Name == "start_date" && from > value {
			value = from
		}
		// New entries are marked as happened automatically from their date.
		if res.Name == "entries" && id == 0 && field.Name == "confirmed" {
			continue
		}
		x := ui.FormField{
			Name: field.Name, Label: i18n.T(ctx, "field."+field.Name), Type: inputTypes[field.Type],
			Value: value, ShowFor: field.ShowFor, Required: field.Required && field.Type != service.Bool,
			Options: options(r, d, field, value),
		}
		if field.Type == service.Int {
			x.Min, x.Max = strconv.FormatInt(field.Min, 10), strconv.FormatInt(field.Max, 10)
		}
		f.Fields = append(f.Fields, x)
	}
	switch res.Name {
	case "entries":
		if rule := record.Int("rule_id"); rule != 0 {
			f.Series = ui.URL("/form/recurring", nil, "id", strconv.FormatInt(rule, 10), "from", record.Str("occurrence"))
		}
	case "recurring":
		f.Note = i18n.T(ctx, "note.recurring")
		if from != "" {
			f.Hidden["from"] = from
		}
	case "card-bills":
		f.Note = i18n.T(ctx, "note.cards")
		if len(d.Live("cards")) == 0 {
			f.Note = i18n.T(ctx, "note.noCards")
		}
	}
	render(w, r, ui.FormView(f))
}

func input(r *http.Request, res service.Resource) (service.Input, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	in := service.Input{}
	for _, f := range res.Fields {
		if r.PostForm.Has(f.Name) {
			in[f.Name] = r.PostForm.Get(f.Name)
		} else if f.Type == service.Bool && !(res.Name == "entries" && r.Method == http.MethodPost) {
			in[f.Name] = "0" // unchecked boxes are not submitted
		}
	}
	return in, nil
}

// changed tells the page to refresh itself and announce what happened.
func changed(w http.ResponseWriter, toast, undo string) {
	event, _ := json.Marshal(map[string]any{"changed": map[string]string{"toast": toast, "undo": undo}})
	w.Header().Set("HX-Trigger", string(event))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	res, _, ok := resourceOf(w, r)
	if !ok {
		return
	}
	in, err := input(r, res)
	var id int64
	if err == nil {
		id, err = s.svc.Create(r.Context(), res, in, service.Options{})
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	// Undoing a new recurring rule removes all of its occurrences.
	changed(w, "added", ui.URL("/form/"+res.Name+"/"+strconv.FormatInt(id, 10), nil, "from", "2000-01-01"))
}

func (s *server) update(w http.ResponseWriter, r *http.Request) {
	res, id, ok := resourceOf(w, r)
	if !ok {
		return
	}
	in, err := input(r, res)
	if err == nil {
		err = s.svc.Update(r.Context(), res, id, in, service.Options{From: r.PostForm.Get("from")})
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	changed(w, "saved", "")
}

func (s *server) remove(w http.ResponseWriter, r *http.Request) {
	res, id, ok := resourceOf(w, r)
	if !ok {
		return
	}
	if err := s.svc.Delete(r.Context(), res, id, service.Options{From: r.URL.Query().Get("from")}); err != nil {
		fail(w, r, err)
		return
	}
	changed(w, "deleted", "")
}

func (s *server) confirm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.svc.Confirm(r.Context(), id)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	changed(w, "saved", "")
}

func (s *server) preferences(w http.ResponseWriter, r *http.Request) {
	months, _ := strconv.Atoi(r.FormValue("forecast_months"))
	err := s.svc.SaveSettings(r.Context(), service.Settings{ForecastMonths: months, Effects: r.FormValue("effects") == "1"})
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusNoContent)
}
