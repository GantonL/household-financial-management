package pages

import "app/view"

type Bill struct {
	Name     string     `json:"name"`
	Date     string     `json:"date"`
	Href     string     `json:"href"`
	Amount   view.Money `json:"amount"`
	Expected bool       `json:"expected"`
	Missing  bool       `json:"missing"`
}

type Account struct {
	Name    string     `json:"name"`
	Balance view.Money `json:"balance"`
}

type MonthData struct {
	Month       string        `json:"month"`
	Title       string        `json:"title"`
	Current     bool          `json:"current"`
	Setup       bool          `json:"setup"`
	Prev        string        `json:"prev"`
	Next        string        `json:"next"`
	Today       string        `json:"today"`
	Income      view.Money    `json:"income"`
	Expense     view.Money    `json:"expense"`
	Net         view.Money    `json:"net"`
	IncomeLink  string        `json:"incomeLink"`
	ExpenseLink string        `json:"expenseLink"`
	NetLink     string        `json:"netLink"`
	Filters     []view.Filter `json:"filters"`
	Table       view.Table    `json:"table"`
	Bills       []Bill        `json:"bills"`
	Accounts    []Account     `json:"accounts"`
	History     view.Chart    `json:"history"`
	Categories  *view.Chart   `json:"categories"`
}

type YearData struct {
	Title      string        `json:"title"`
	Prev       string        `json:"prev"`
	Next       string        `json:"next"`
	Income     view.Money    `json:"income"`
	Expense    view.Money    `json:"expense"`
	Net        view.Money    `json:"net"`
	Averaged   int           `json:"averaged"`
	Filters    []view.Filter `json:"filters"`
	Table      view.Table    `json:"table"`
	History    view.Chart    `json:"history"`
	Categories *view.Chart   `json:"categories"`
}

type PastForecast struct {
	Month     string     `json:"month"`
	Predicted view.Money `json:"predicted"`
	Actual    view.Money `json:"actual"`
}

type ForecastData struct {
	Title   string         `json:"title"`
	Income  view.Money     `json:"income"`
	Expense view.Money     `json:"expense"`
	Net     view.Money     `json:"net"`
	Low     view.Money     `json:"low"`
	High    view.Money     `json:"high"`
	Balance view.Money     `json:"balance"`
	Filters []view.Filter  `json:"filters"`
	Table   view.Table     `json:"table"`
	Past    []PastForecast `json:"past"`
}

type Tab struct {
	Label  string `json:"label"`
	Href   string `json:"href"`
	Active bool   `json:"active"`
}

type Preferences struct {
	ForecastMonths string `json:"forecastMonths"`
	Effects        bool   `json:"effects"`
}

// Period steps a list through time; Next is empty at the latest period.
type Period struct {
	Label string `json:"label"`
	Prev  string `json:"prev"`
	Next  string `json:"next"`
}

// ListData drives the list screens.
type ListData struct {
	Title       string        `json:"title"`
	Add         string        `json:"add"`
	Tabs        []Tab         `json:"tabs"`
	Filters     []view.Filter `json:"filters"`
	Table       view.Table    `json:"table"`
	Preferences *Preferences  `json:"preferences"`
	Period      *Period       `json:"period"`
	Actions     []view.Option `json:"actions"` // value is a form URL
	Notice      string        `json:"notice"`
}
