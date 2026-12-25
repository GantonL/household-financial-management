// Package pages composes components into screens.
package pages

import (
	"household-financial-management/internal/domain"
	ui "household-financial-management/internal/web/components"
)

type Bill struct {
	Name, Date, Href  string
	Amount            domain.Money
	Expected, Missing bool
}

type Account struct {
	Name    string
	Balance domain.Money
}

type MonthData struct {
	Month, Title                     string
	Current, Setup                   bool
	Prev, Next, Today                string
	Income, Expense, Net             domain.Money
	IncomeLink, ExpenseLink, NetLink string
	Keep                             map[string]string
	Filters                          []ui.Filter
	Table                            ui.Table
	Bills                            []Bill
	Accounts                         []Account
	History, Categories              map[string]any
}

type YearData struct {
	Title, Prev, Next    string
	Income, Expense, Net domain.Money
	Averaged             int
	Keep                 map[string]string
	Filters              []ui.Filter
	Table                ui.Table
	History, Categories  map[string]any
}

type PastForecast struct {
	Month             string
	Predicted, Actual domain.Money
}

type ForecastData struct {
	Title                                    string
	Income, Expense, Net, Low, High, Balance domain.Money
	Keep                                     map[string]string
	Filters                                  []ui.Filter
	Table                                    ui.Table
	Past                                     []PastForecast
}

type Tab struct {
	Label, Href string
	Active      bool
}

type Preferences struct {
	ForecastMonths string
	Effects        bool
}

// ListData drives the recurring and settings screens.
type ListData struct {
	Title, Add  string
	Tabs        []Tab
	Keep        map[string]string
	Filters     []ui.Filter
	Table       ui.Table
	Preferences *Preferences
}

func toolbarPath(d ListData) string { return d.Table.Path }
