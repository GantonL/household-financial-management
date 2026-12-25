// Package forms serves the editor and applies its changes.
package forms

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/domain"
	"app/service"
	"app/store"
	"app/view"
)

var svc = service.New()

func resourceOf(r *web.Request) (service.Resource, int64, bool) {
	res, ok := service.Lookup(r.PathValue("resource"))
	id, err := int64(0), error(nil)
	if v := r.PathValue("id"); v != "" {
		id, err = strconv.ParseInt(v, 10, 64)
	}
	return res, id, ok && err == nil
}

// fail turns a rejected change into form errors.
func Fail(r *web.Request, err error) *web.Response {
	var invalid *service.Invalid
	switch {
	case errors.As(err, &invalid):
		return web.Invalid(invalid.Field, lang.Get(r, "field."+invalid.Field)+": "+lang.Get(r, invalid.Code))
	case errors.Is(err, store.ErrNotFound):
		return web.Abort(404)
	}
	return web.Fail(err)
}

// input reads the submitted values of a resource's fields as text, along with
// the scope options that control recurring changes.
func input(r *web.Request, res service.Resource) (service.Input, service.Options, error) {
	body, err := r.JSON[map[string]json.RawMessage]()
	if err != nil {
		return nil, service.Options{}, err
	}
	in := service.Input{}
	for _, f := range res.Fields {
		if raw, ok := body[f.Name]; ok {
			in[f.Name] = service.InputText(raw)
		}
	}
	o := service.Options{
		From:        service.InputText(body["from"]),
		ApplyFuture: service.InputText(body["apply_future"]) == "1",
	}
	return in, o, nil
}

// done flashes a toast, optionally with a way to undo, and reloads the page.
func done(r *web.Request, toast, undo string) *web.Response {
	inertia.Flash(r, "toast", "toast."+toast)
	if undo != "" {
		inertia.Flash(r, "undo", undo)
	}
	return web.Back()
}

func Store(r *web.Request) *web.Response {
	res, _, ok := resourceOf(r)
	if !ok {
		return web.Abort(404)
	}
	in, _, err := input(r, res)
	if err != nil {
		return web.Fail(err)
	}
	id, err := svc.Create(r, res, in, service.Options{})
	if err != nil {
		return Fail(r, err)
	}
	// Undoing a new recurring rule removes all of its occurrences.
	return done(r, "added", view.URL("/form/"+res.Name+"/"+strconv.FormatInt(id, 10), nil, "from", "2000-01-01"))
}

func Update(r *web.Request) *web.Response {
	res, id, ok := resourceOf(r)
	if !ok {
		return web.Abort(404)
	}
	in, o, err := input(r, res)
	if err != nil {
		return web.Fail(err)
	}
	if err := svc.Update(r, res, id, in, o); err != nil {
		return Fail(r, err)
	}
	return done(r, "saved", "")
}

func Destroy(r *web.Request) *web.Response {
	res, id, ok := resourceOf(r)
	if !ok {
		return web.Abort(404)
	}
	if err := svc.Delete(r, res, id, service.Options{From: r.URL.Query().Get("from")}); err != nil {
		return Fail(r, err)
	}
	return done(r, "deleted", "")
}

// Confirm marks an entry as having happened.
func Confirm(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err == nil {
		err = svc.Confirm(r, id)
	}
	if err != nil {
		return Fail(r, err)
	}
	return done(r, "saved", "")
}

func options(r *web.Request, d *service.Snapshot, f service.Field, current string) []view.Option {
	var out []view.Option
	switch f.Type {
	case service.Select:
		for _, o := range f.Options {
			out = append(out, view.Option{Value: o, Label: lang.Get(r, "option."+o)})
		}
	case service.Currency:
		for _, c := range d.Currencies() {
			out = append(out, view.Option{Value: c, Label: c})
		}
	case service.Ref:
		if !f.Required {
			key := "form.none"
			if f.Ref == "members" {
				key = "member.home"
			}
			out = append(out, view.Option{Label: lang.Get(r, key)})
		}
		for _, x := range d.Records[f.Ref] {
			id := strconv.FormatInt(x.Int("id"), 10)
			// A deleted record stays selectable on the entries that already use it.
			if x["deleted_at"] == nil || id == current {
				o := view.Option{Value: id, Label: d.Label(f.Ref, x.Int("id"), lang.Locale(r))}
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
	service.Text: "text", service.Money: "number", service.Decimal: "number", service.Int: "number",
	service.Date: "date", service.Bool: "checkbox",
	service.Select: "select", service.Ref: "select", service.Currency: "select",
}

var addTabs = []string{"entries", "recurring", "card-bills"}

// Show returns the editor for a new or existing record.
func Show(r *web.Request) *web.Response {
	res, _, ok := resourceOf(r)
	if !ok {
		return web.Abort(404)
	}
	d, err := svc.Snapshot(r)
	if err != nil {
		return web.Fail(err)
	}
	q := r.URL.Query()
	id, _ := strconv.ParseInt(q.Get("id"), 10, 64)
	record := store.Record{}
	if id != 0 {
		if record, err = svc.Get(r, res, id); err != nil {
			return Fail(r, err)
		}
	}
	return web.JSON(build(r, d, res, id, record, q))
}

func build(r *web.Request, d *service.Snapshot, res service.Resource, id int64, record store.Record, q url.Values) view.Form {
	f := view.Form{Action: "/form/" + res.Name, Title: lang.Get(r, "add."+res.Name), Edit: id != 0, Hidden: map[string]string{}}
	if id != 0 {
		f.Action += "/" + strconv.FormatInt(id, 10)
		f.Title = lang.Get(r, "edit."+res.Name)
	} else if slices.Contains(addTabs, res.Name) {
		f.Active = "/form/" + res.Name
		for _, t := range addTabs {
			f.Tabs = append(f.Tabs, view.Option{Value: "/form/" + t, Label: lang.Get(r, "tab."+t)})
		}
	}
	from := q.Get("from")
	for _, field := range res.Fields {
		value := field.Display(record[field.Column])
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
		x := view.FormField{
			Name: field.Name, Label: lang.Get(r, "field."+field.Name), Type: inputTypes[field.Type],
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
		if id != 0 && record.Int("rule_id") != 0 {
			f.Note = lang.Get(r, "note.entryScope")
			f.Hidden["from"] = record.Str("occurrence")
			f.Fields = append(f.Fields, view.FormField{
				Name: "apply_future", Label: lang.Get(r, "field.applyFuture"), Type: "checkbox",
			})
		}
	case "recurring":
		f.Note = lang.Get(r, "note.recurring")
		if from != "" {
			f.Hidden["from"] = from
			f.Fields = append(f.Fields, view.FormField{
				Name: "apply_future", Label: lang.Get(r, "field.applyFuture"), Type: "checkbox",
			})
		}
	case "card-bills":
		f.Note = lang.Get(r, "note.cards")
		if len(d.Live("cards")) == 0 {
			f.Note = lang.Get(r, "note.noCards")
		}
	}
	return f
}
