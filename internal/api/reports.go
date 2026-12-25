package api

import (
	"net/http"
	"strconv"

	"household-financial-management/internal/domain"
	"household-financial-management/internal/i18n"
)

func (a *api) month(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = a.svc.ThisMonth()
	}
	if !domain.ValidMonth(month) {
		problem(w, 400, "bad_parameter", "month", "use YYYY-MM")
		return
	}
	d, err := a.svc.Snapshot(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	t := domain.MonthTotals(d.MemberEntries(r.URL.Query().Get("member_id")), month)
	reply(w, 200, map[string]any{
		"month": month, "currency": domain.BaseCurrency,
		"income": domain.Decimal(t.Income, 2), "expense": domain.Decimal(t.Expense, 2), "net": domain.Decimal(t.Net(), 2),
	})
}

func (a *api) year(w http.ResponseWriter, r *http.Request) {
	year := r.URL.Query().Get("year")
	if year == "" {
		year = a.svc.ThisMonth()[:4]
	}
	if n, err := strconv.Atoi(year); err != nil || n < 2000 || n > 2100 {
		problem(w, 400, "bad_parameter", "year", "use YYYY")
		return
	}
	d, err := a.svc.Snapshot(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, struct {
		Currency string `json:"currency"`
		domain.YearReport
	}{domain.BaseCurrency, domain.Year(d.MemberEntries(r.URL.Query().Get("member_id")), year, d.Month)})
}

func (a *api) forecast(w http.ResponseWriter, r *http.Request) {
	f, _, err := a.svc.Forecast(r.Context(), i18n.Parse(r.URL.Query().Get("lang")))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, struct {
		Currency string `json:"currency"`
		domain.Forecast
	}{domain.BaseCurrency, f})
}
