// Package service holds the application rules shared by the web UI and the API.
package service

import "app/domain"

type Type string

const (
	Text     Type = "text"
	Money    Type = "money"
	Date     Type = "date"
	Int      Type = "int"
	Select   Type = "select"
	Ref      Type = "ref"
	Bool     Type = "bool"
	Currency Type = "currency"
	Decimal  Type = "decimal" // a fixed point number with Places decimals
)

type Field struct {
	Name     string // API and form name
	Column   string // database column
	Type     Type
	Required bool
	Options  []string // for Select
	Ref      string   // resource name for Ref
	Min, Max int64    // for Int
	Places   int      // for Money and Decimal
	Zero     bool     // a number may be zero
	Signed   bool     // a number may be negative
	Default  string
	ShowFor  string // space separated kinds; empty means always
}

// Resource describes one editable collection. Forms, validation, tables, the
// API and its OpenAPI document are all generated from it.
type Resource struct {
	Name   string
	Table  string
	Where  string // extra trusted filter for resources sharing a table
	Fields []Field
}

func (r Resource) Field(name string) (Field, bool) {
	for _, f := range r.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

func field(name string, t Type) Field     { return Field{Name: name, Column: name, Type: t} }
func required(f Field) Field              { f.Required = true; return f }
func showFor(kinds string, f Field) Field { f.ShowFor = kinds; return f }

func choice(name string, options ...string) Field {
	return Field{Name: name, Column: name, Type: Select, Options: options, Required: true, Default: options[0]}
}

func ref(name, resource string) Field {
	return Field{Name: name, Column: name, Type: Ref, Ref: resource}
}

func money(name, column string) Field {
	return Field{Name: name, Column: column, Type: Money, Places: 2}
}

func decimal(name, column string, places int) Field {
	return Field{Name: name, Column: column, Type: Decimal, Places: places}
}

func flag(name string) Field {
	f := field(name, Bool)
	f.Default = "1"
	return f
}

// opening balances may be zero or negative.
func opening() Field {
	f := money("opening", "opening_minor")
	f.Zero, f.Signed, f.Default = true, true, "0"
	return f
}

func flow() []Field {
	return []Field{
		choice("kind", domain.Expense, domain.Income, domain.Transfer),
		required(field("name", Text)),
		required(money("amount", "amount_minor")),
		required(field("currency", Currency)),
	}
}

func parties() []Field {
	return []Field{
		ref("member_id", "members"),
		showFor("income expense", ref("category_id", "categories")),
		ref("account_id", "accounts"),
		showFor("transfer", ref("to_account_id", "accounts")),
		showFor("transfer", money("to_amount", "to_amount_minor")),
	}
}

var Resources = []Resource{
	{Name: "entries", Table: "entries", Fields: append(append(flow(),
		required(field("date", Date))),
		append(parties(), field("confirmed", Bool))...)},
	{Name: "card-bills", Table: "entries", Where: "card_id IS NOT NULL", Fields: []Field{
		required(ref("card_id", "cards")),
		required(field("date", Date)),
		required(money("amount", "amount_minor")),
		field("confirmed", Bool),
	}},
	{Name: "recurring", Table: "rules", Fields: append(append(flow(),
		choice("freq", string(domain.Monthly), string(domain.Weekly), string(domain.Yearly)),
		Field{Name: "every", Column: "every", Type: Int, Required: true, Min: 1, Max: 120, Default: "1"},
		required(field("start_date", Date)),
		field("end_date", Date),
		field("variable", Bool)),
		parties()...)},
	{Name: "members", Table: "members", Fields: []Field{required(field("name", Text))}},
	{Name: "accounts", Table: "accounts", Fields: []Field{
		required(field("name", Text)),
		choice("kind", "bank", "cash", "savings"),
		required(field("currency", Currency)),
		opening(),
	}},
	{Name: "cards", Table: "cards", Fields: []Field{
		required(field("name", Text)),
		ref("member_id", "members"),
		{Name: "bill_day", Column: "bill_day", Type: Int, Required: true, Min: 1, Max: 31},
		ref("account_id", "accounts"),
	}},
	{Name: "categories", Table: "categories", Fields: []Field{
		choice("kind", domain.Expense, domain.Income),
		required(field("name_he", Text)),
		required(field("name_en", Text)),
	}},
	{Name: "assets", Table: "assets", Fields: []Field{
		required(field("name", Text)),
		choice("category", domain.Categories...),
		ref("member_id", "members"),
		required(field("currency", Currency)),
		flag("liquid"),
		flag("included"),
	}},
	{Name: "holdings", Table: "holdings", Fields: []Field{
		required(ref("asset_id", "assets")),
		required(field("name", Text)),
		field("symbol", Text),
		required(field("currency", Currency)),
		required(decimal("quantity", "quantity_e8", 8)),
		decimal("cost", "cost_micro", 6),
		decimal("price", "price_micro", 6),
	}},
}

func Lookup(name string) (Resource, bool) {
	for _, r := range Resources {
		if r.Name == name {
			return r, true
		}
	}
	return Resource{}, false
}
