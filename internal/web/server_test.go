package web

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"household-financial-management/internal/api"
	"household-financial-management/internal/service"
	"household-financial-management/internal/store"
	"household-financial-management/migrations"
)

func TestHandler(t *testing.T) {
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"), migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	h := NewHandler(svc, api.NewHandler(svc))

	const form, js = "application/x-www-form-urlencoded", "application/json"
	// Steps run in order against one database.
	for _, tc := range []struct {
		method, target, body, contentType, site string
		status                                  int
		want                                    string
	}{
		{"GET", "/", "", "", "", 200, `dir="rtl"`},
		{"GET", "http://evil.example/", "", "", "", 403, ""},
		{"POST", "/form/members", "name=%3Cb%3E", form, "cross-site", 403, ""},
		{"POST", "/form/members", "name=%3Cb%3E", form, "", 204, ""},
		{"POST", "/form/accounts", "name=bank&kind=bank&currency=ILS&opening=-5", form, "", 204, ""},
		{"POST", "/form/cards", "name=visa&bill_day=2&member_id=1", form, "", 204, ""},
		{"POST", "/api/v1/entries", `{"name":"pay","kind":"income","amount":"42","currency":"ILS","date":"2026-01-05","member_id":1}`, js, "", 201, `"amount":"42.00"`},
		{"POST", "/api/v1/entries", `{"name":"pay"}`, js, "", 422, `"code":"required"`},
		{"POST", "/api/v1/entries", `{}`, "text/plain", "", 415, ""},
		{"PATCH", "/api/v1/entries/1", `{"amount":43}`, js, "", 200, `"amount":"43.00"`},
		{"GET", "/api/v1/entries?member_id=1&sort=-amount", "", "", "", 200, `"total":1`},
		{"GET", "/api/v1/entries?nope=1", "", "", "", 400, ""},
		{"GET", "/api/v1/reports/month?month=2026-01", "", "", "", 200, `"income":"43.00"`},
		{"GET", "/api/v1/reports/year?year=2026", "", "", "", 200, `"months"`},
		{"GET", "/api/v1/forecast", "", "", "", 200, `"month"`},
		{"GET", "/api/v1/openapi.json", "", "", "", 200, `/api/v1/card-bills`},
		{"POST", "/form/recurring", "kind=expense&name=rent&amount=10&currency=ILS&freq=monthly&every=1&start_date=2026-01-01", form, "", 204, ""},
		{"POST", "/form/card-bills", "card_id=1&date=2026-01-02&amount=7", form, "", 204, ""},
		{"GET", "/?month=2026-01&sort=amount&dir=desc&q=pay&member=1", "", "", "", 200, "&lt;b&gt;"},
		{"GET", "/?month=2026-01", "", "", "", 200, "rent"},
		{"GET", "/year?year=2026", "", "", "", 200, "data-chart"},
		{"GET", "/forecast", "", "", "", 200, "rent"},
		{"GET", "/recurring?sort=amount", "", "", "", 200, "rent"},
		{"GET", "/settings?tab=members", "", "", "", 200, "&lt;b&gt;"},
		{"GET", "/settings?tab=accounts", "", "", "", 200, "bank"},
		{"GET", "/settings?tab=cards", "", "", "", 200, "visa"},
		{"GET", "/settings?tab=categories", "", "", "", 200, "Housing"},
		{"GET", "/settings?tab=rates", "", "", "", 200, ""},
		{"GET", "/settings?tab=preferences", "", "", "", 200, "forecast_months"},
		{"GET", "/form/entries", "", "", "", 200, `name="amount"`},
		{"GET", "/form/entries?id=1", "", "", "", 200, `hx-put="/form/entries/1"`},
		{"GET", "/form/recurring?id=1&from=2027-01-01", "", "", "", 200, `value="2027-01-01"`},
		{"GET", "/form/card-bills?card_id=1&date=2027-01-02", "", "", "", 200, `value="2027-01-02"`},
		{"PUT", "/preferences", "forecast_months=6", form, "", 204, ""},
		{"DELETE", "/form/entries/1", "", "", "", 204, ""},
		{"DELETE", "/form/entries/1", "", "", "", 404, ""},
		{"GET", "/static/app.js", "", "", "", 200, ""},
	} {
		if strings.HasPrefix(tc.target, "/") {
			tc.target = "http://127.0.0.1:8080" + tc.target
		}
		req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.contentType)
		req.Header.Set("Sec-Fetch-Site", tc.site)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s %s: status %d, body %.300s", tc.method, tc.target, rec.Code, rec.Body.String())
		}
	}
}
