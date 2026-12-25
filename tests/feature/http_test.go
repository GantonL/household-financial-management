package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"app/tests"
)

// Test requests default to a foreign host, which the app rejects.
const base = "http://127.0.0.1:8080"

func TestHTTP(t *testing.T) {
	stubRates(t, usdPerILS(3.5))
	client := tests.New(t)
	const js, plain = "application/json", "text/plain"
	// Steps run in order against one database.
	for _, tc := range []struct {
		method, target, body, contentType, site string
		status                                  int
		want                                    string
	}{
		{"GET", "/", "", "", "", 200, `dir="rtl"`},
		{"GET", "http://evil.example/", "", "", "", 403, ""},
		{"POST", "/form/members", `{"name": "<b>"}`, js, "cross-site", 403, ""},
		{"POST", "/form/members", `{"name": "<b>"}`, js, "", 302, ""},
		{"POST", "/form/accounts", `{"name": "bank", "kind": "bank", "currency": "ILS", "opening": "-5"}`, js, "", 302, ""},
		{"POST", "/form/cards", `{"name": "visa", "bill_day": "2", "member_id": "1"}`, js, "", 302, ""},
		{"POST", "/api/v1/entries", `{"name":"pay","kind":"income","amount":"42","currency":"ILS","date":"2026-01-05","member_id":1}`, js, "", 201, `"amount":"42.00"`},
		{"POST", "/api/v1/entries", `{"name":"pay"}`, js, "", 422, `"code":"required"`},
		{"POST", "/api/v1/entries", `{"name":"pay","kind":"expense","amount":"1","currency":"JPY","date":"2026-01-05"}`, js, "", 422, `"code":"choice"`},
		{"POST", "/api/v1/entries", `{}`, "text/plain", "", 415, ""},
		{"PATCH", "/api/v1/entries/1", `{"amount":43}`, js, "", 200, `"amount":"43.00"`},
		{"GET", "/api/v1/entries?member_id=1&sort=-amount", "", "", "", 200, `"total":1`},
		{"GET", "/api/v1/entries?nope=1", "", "", "", 400, ""},
		{"GET", "/api/v1/reports/month?month=2026-01", "", "", "", 200, `"income":"43.00"`},
		{"GET", "/api/v1/reports/year?year=2026", "", "", "", 200, `"months"`},
		{"GET", "/api/v1/forecast", "", "", "", 200, `"month"`},
		{"GET", "/api/v1/nope", "", "", "", 404, `"code":"not_found"`},
		{"POST", "/api/v1/nope", `{}`, js, "", 404, `"code":"not_found"`},
		{"POST", "/api/v1/entries", `{`, js, "", 400, `"code":"bad_json"`},
		{"GET", "/api/v1/openapi.json", "", "", "", 200, `/api/v1/card-bills`},
		{"POST", "/form/recurring", `{"kind": "expense", "name": "rent", "amount": "10", "currency": "ILS", "freq": "monthly", "every": "1", "start_date": "2026-01-01"}`, js, "", 302, ""},
		{"POST", "/form/card-bills", `{"card_id": "1", "date": "2026-01-02", "amount": "7"}`, js, "", 302, ""},
		{"GET", "/?month=2026-01&sort=amount&dir=desc&q=pay&member=1", "", "", "", 200, `\u003cb\u003e`},
		{"GET", "/?month=2026-01", "", "", "", 200, "rent"},
		{"GET", "/year?year=2026", "", "", "", 200, `"history"`},
		{"GET", "/forecast", "", "", "", 200, "rent"},
		{"GET", "/recurring?sort=amount", "", "", "", 200, "rent"},
		{"GET", "/settings?tab=members", "", "", "", 200, `\u003cb\u003e`},
		{"GET", "/settings?tab=accounts", "", "", "", 200, "bank"},
		{"GET", "/settings?tab=cards", "", "", "", 200, "visa"},
		{"GET", "/settings?tab=categories", "", "", "", 200, "Housing"},
		{"GET", "/settings?tab=preferences", "", "", "", 200, `"ratesLive":true`},
		{"GET", "/form/entries", "", "", "", 200, `"name":"amount"`},
		{"GET", "/form/entries?id=1", "", "", "", 200, `"action":"/form/entries/1"`},
		{"GET", "/form/recurring?id=1&from=2027-01-01", "", "", "", 200, `"value":"2027-01-01"`},
		{"GET", "/form/card-bills?card_id=1&date=2027-01-02", "", "", "", 200, `"value":"2027-01-02"`},
		{"PUT", "/settings", `{"forecast_months": 6, "effects": true}`, js, "", 302, ""},
		{"DELETE", "/form/entries/1", "", "", "", 302, ""},
		{"DELETE", "/form/entries/1", "", "", "", 404, ""},
		{"POST", "/confirm/999", "", js, "", 404, ""},
		{"POST", "/demo", "", js, "", 302, ""},
	} {
		if strings.HasPrefix(tc.target, "/") {
			tc.target = base + tc.target
		}
		req := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
		if tc.contentType != "" {
			req.Header.Set("Content-Type", tc.contentType)
		}
		if tc.site != "" {
			req.Header.Set("Sec-Fetch-Site", tc.site)
		}
		res := client.WithoutRedirects().Do(req)
		if res.Status != tc.status || !strings.Contains(res.Body, tc.want) {
			t.Errorf("%s %s: status %d, body %.600s", tc.method, tc.target, res.Status, res.Body)
		}
	}
}

func TestRecurringScopeHTTP(t *testing.T) {
	stubRates(t, usdPerILS(3.5))
	client := tests.New(t)
	const js = "application/json"
	do := func(method, path, body string, status int) string {
		req := httptest.NewRequest(method, base+path, strings.NewReader(body))
		req.Header.Set("Content-Type", js)
		res := client.WithoutRedirects().Do(req)
		if res.Status != status {
			t.Fatalf("%s %s: status %d, body %.600s", method, path, res.Status, res.Body)
		}
		return res.Body
	}
	do("POST", "/form/recurring", `{"kind":"expense","name":"rent","amount":"100","currency":"ILS","freq":"monthly","every":"1","start_date":"2026-10-01"}`, 302)
	var list struct{ Items []map[string]any }
	if err := json.Unmarshal([]byte(do("GET", "/api/v1/entries?date_from=2026-12-01&date_to=2026-12-01", "", 200)), &list); err != nil || len(list.Items) != 1 {
		t.Fatalf("current occurrence: %v, %v", list.Items, err)
	}
	id := fmt.Sprint(list.Items[0]["id"])
	if form := do("GET", "/form/entries?id="+id, "", 200); !strings.Contains(form, `"name":"apply_future"`) {
		t.Fatal("recurring entry form has no scope checkbox")
	}
	do("PUT", "/form/entries/"+id, `{"amount":"200","from":"2026-12-01"}`, 302)
	do("PUT", "/form/entries/"+id, `{"amount":"300","from":"2026-12-01","apply_future":"1"}`, 302)
	if err := json.Unmarshal([]byte(do("GET", "/api/v1/entries?date_from=2027-01-01&date_to=2027-01-01", "", 200)), &list); err != nil || len(list.Items) != 1 || list.Items[0]["amount"] != "300.00" {
		t.Fatalf("future occurrence: %v, %v", list.Items, err)
	}
}

func TestDemoHTTP(t *testing.T) {
	stubRates(t, usdPerILS(3.5))
	client := tests.New(t)
	const js = "application/json"
	post := func() {
		req := httptest.NewRequest("POST", base+"/demo", strings.NewReader(""))
		req.Header.Set("Content-Type", js)
		res := client.WithoutRedirects().Do(req)
		if res.Status != 302 {
			t.Fatalf("POST /demo: status %d, body %.600s", res.Status, res.Body)
		}
	}
	post()
	if res := client.Get(base + "/"); res.Status != 200 || !strings.Contains(res.Body, `"toast":"toast.demo"`) ||
		!strings.Contains(res.Body, `"name":"בנק משותף"`) {
		t.Fatalf("GET / after demo: status %d, body %.600s", res.Status, res.Body)
	}
	post()
	if res := client.Get(base + "/"); res.Status != 200 || !strings.Contains(res.Body, `"toast":"error.demoExists"`) {
		t.Fatalf("GET / after second demo: status %d, body %.600s", res.Status, res.Body)
	}
}
