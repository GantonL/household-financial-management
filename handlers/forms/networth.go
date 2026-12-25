package forms

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/domain"
	"app/service"
	"app/view"
)

// body reads every submitted value as text.
func body(r *web.Request) (service.Input, error) {
	raw, err := r.JSON[map[string]json.RawMessage]()
	if err != nil {
		return nil, err
	}
	in := service.Input{}
	for k, v := range raw {
		in[k] = service.InputText(v)
	}
	return in, nil
}

// Goal returns the editor of the financial independence goal.
func Goal(r *web.Request) *web.Response {
	d, err := svc.Snapshot(r)
	if err != nil {
		return web.Fail(err)
	}
	goal, inputs, err := svc.Goal(r, d)
	if err != nil {
		return web.Fail(err)
	}
	f := view.Form{
		Title: lang.Get(r, "goal.edit"), Action: "/networth/goal", Edit: true, Hidden: map[string]string{},
		Note: lang.Get(r, "goal.note", "expense", view.ILS(goal.MonthlyExpense).Text, "saving", view.ILS(goal.MonthlySaving).Text),
	}
	for _, field := range service.GoalFields {
		f.Fields = append(f.Fields, view.FormField{
			Name: field.Name, Label: lang.Get(r, "field."+field.Name), Type: inputTypes[field.Type], Value: inputs[field.Name],
		})
	}
	return web.JSON(f)
}

func SaveGoal(r *web.Request) *web.Response {
	in, err := body(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := svc.SaveGoal(r, in); err != nil {
		return Fail(r, err)
	}
	return done(r, "saved", "")
}

// Values returns the editor of what every asset was worth in a month.
func Values(r *web.Request) *web.Response {
	d, err := svc.Snapshot(r)
	if err != nil {
		return web.Fail(err)
	}
	month := svc.ValueMonth(r, r.URL.Query().Get("month"))
	values, err := svc.ValueInputs(r, month)
	if err != nil {
		return web.Fail(err)
	}
	// This month's holdings are priced live, so they are not typed in.
	computed := map[int64]bool{}
	if month == d.Month {
		for _, h := range d.Live("holdings") {
			computed[h.Int("asset_id")] = true
		}
	}
	f := view.Form{
		Title: lang.Get(r, "action.updateValues") + " · " + month[5:] + "/" + month[:4], Action: "/networth/values",
		Edit: true, Hidden: map[string]string{"month": month}, Note: lang.Get(r, "note.values"),
	}
	for _, a := range d.Live("assets") {
		id := a.Int("id")
		if computed[id] {
			continue
		}
		value := ""
		if v, ok := values[id]; ok {
			value = domain.Decimal(v, 2)
		}
		f.Fields = append(f.Fields, view.FormField{
			Name: strconv.FormatInt(id, 10), Label: a.Str("name") + " (" + a.Str("currency") + ")", Type: "number", Value: value,
		})
	}
	return web.JSON(f)
}

func SaveValues(r *web.Request) *web.Response {
	in, err := body(r)
	if err != nil {
		return web.Fail(err)
	}
	month := in["month"]
	delete(in, "month")
	if err := svc.SaveValues(r, month, in); err != nil {
		return Fail(r, err)
	}
	return done(r, "saved", "")
}
