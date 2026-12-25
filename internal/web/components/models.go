package components

import (
	"net/url"
	"strings"

	"github.com/a-h/templ"

	"household-financial-management/internal/domain"
)

type Option struct {
	Value, Label string
	Kind         string // limits the option to one entry kind
}

type Column struct {
	Key, Label string
	Wide       bool // hidden on narrow screens
}

// Cell is shown as Money when set, otherwise as Text. Sort is an int64 or string.
type Cell struct {
	Text  string
	Money *domain.Money
	Badge string
	Sort  any
}

type Row struct {
	Cells   []Cell
	Href    string // row opens a page
	Edit    string // row opens a form
	Delete  string
	Confirm string // row can be marked as happened
}

type Table struct {
	Columns   []Column
	Rows      []Row
	Path      string
	Query     url.Values
	SortKey   string
	Desc      bool
	Empty     string
	EmptyBody string
}

// Filter is one select or search box in a toolbar.
type Filter struct {
	Name, Label, Value string
	Options            []Option // no options means free text search
}

// ViewLink swaps the page content in place and keeps a real href.
func ViewLink(href string) templ.Attributes {
	return templ.Attributes{
		"href": href, "hx-get": href, "hx-target": "#view", "hx-select": "#view",
		"hx-swap": "outerHTML", "hx-push-url": "true",
	}
}

func FormLink(href string) templ.Attributes {
	return templ.Attributes{"hx-get": href, "hx-target": "#editor-body", "hx-swap": "innerHTML"}
}

// URL returns path with query q, overriding the given key/value pairs.
func URL(path string, q url.Values, pairs ...string) string {
	out := url.Values{}
	for k, v := range q {
		out[k] = v
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		out.Set(pairs[i], pairs[i+1])
		if pairs[i+1] == "" {
			out.Del(pairs[i])
		}
	}
	if len(out) == 0 {
		return path
	}
	return path + "?" + out.Encode()
}

func signed(m domain.Money) string {
	if m.Minor > 0 {
		return "+" + m.String()
	}
	return m.String()
}

func isSearch(f Filter) bool { return f.Options == nil }

func searchKeys(filters []Filter) string {
	var keys []string
	for _, f := range filters {
		keys = append(keys, f.Name)
	}
	return strings.Join(keys, " ")
}

// merge adds a boolean attribute and one named attribute to a.
func merge(a templ.Attributes, flag, name, value string) templ.Attributes {
	a[flag], a[name] = true, value
	return a
}

func sortURL(t Table, key string) string {
	dir := "asc"
	if t.SortKey == key && !t.Desc {
		dir = "desc"
	}
	return URL(t.Path, t.Query, "sort", key, "dir", dir)
}
