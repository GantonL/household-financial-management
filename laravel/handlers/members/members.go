// Package members handles the household members.
package members

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Name string `json:"name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)).Label("field.name"))
}

type listQuery struct {
	Q    string `json:"q"`
	Sort string `json:"sort"`
	Dir  string `json:"dir"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[listQuery]()
	if err != nil {
		return web.Fail(err)
	}
	all, err := model.Query[models.Member]().Scope(models.Live).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// Filtering in Go keeps the search case insensitive for every alphabet.
	needle := strings.ToLower(query.Q)
	members := []models.Member{}
	for _, m := range all {
		if strings.Contains(strings.ToLower(m.Name), needle) {
			members = append(members, m)
		}
	}
	if query.Sort == "name" {
		slices.SortStableFunc(members, func(a, b models.Member) int {
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
	}
	if query.Dir == "desc" {
		slices.Reverse(members)
	}
	return inertia.Render("Members", inertia.Props{"members": members, "query": query})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	member := models.Member{Name: form.Name}
	if err := model.Create(r, &member); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "toast.added")
	inertia.Flash(r, "undo", "/members/"+strconv.FormatInt(member.ID, 10))
	return web.Back()
}

func find(r *web.Request) (models.Member, error) {
	id, err := r.PathInt("member")
	if err != nil {
		return models.Member{}, err
	}
	return model.Query[models.Member]().Scope(models.Live).Find(r, id)
}

func Update(r *web.Request) *web.Response {
	member, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &member, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "toast.saved")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	member, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now().UTC().Format(time.DateTime)
	if err := model.Update(r, &member, db.Values{"deleted_at": now}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "toast.deleted")
	return web.Back()
}
