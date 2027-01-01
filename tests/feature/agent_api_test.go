package feature_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"app/tests"
)

func TestAgentAPI(t *testing.T) {
	stubRates(t, usdPerILS(3.5))
	stubPrices(t, 100, "USD")
	client := tests.New(t)
	get := func(path string) (int, string) {
		t.Helper()
		res := client.Do(httptest.NewRequest("GET", base+path, nil))
		return res.Status, res.Body
	}
	post := func(path, body string) (int, string) {
		t.Helper()
		req := httptest.NewRequest("POST", base+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := client.Do(req)
		return res.Status, res.Body
	}

	if status, body := get("/api/v1/summary"); status != 200 || !strings.Contains(body, `"cash_balance"`) {
		t.Fatalf("summary: %d %.400s", status, body)
	}
	if status, body := get("/api/v1/networth?lang=he"); status != 200 || !strings.Contains(body, `"liquid"`) {
		t.Fatalf("networth: %d %.400s", status, body)
	}
	if status, body := get("/api/v1/reports/spending?from=2026-11&to=2026-11&lang=en"); status != 200 || !strings.Contains(body, `"by_category"`) {
		t.Fatalf("spending: %d %.400s", status, body)
	}
	if status, body := get("/api/v1/projection?from=2027-01&until=2027-03"); status != 200 || !strings.Contains(body, `"lowest_balance_low"`) {
		t.Fatalf("projection GET: %d %.400s", status, body)
	}
	before, _ := get("/api/v1/entries")
	const scenario = `{"from":"2027-01","until":"2027-09","scenario":[{"month":"2027-08","name":"vacation","kind":"expense","amount":"30000","low":"25000","high":"35000"}]}`
	status, body := post("/api/v1/projection?lang=en", scenario)
	if status != 200 || !strings.Contains(body, `"vacation"`) || !strings.Contains(body, `"lowest_net_month":"2027-08"`) {
		t.Fatalf("projection POST: %d %.800s", status, body)
	}
	after, _ := get("/api/v1/entries")
	if before != after {
		t.Fatal("projection changed stored entries")
	}
	if status, body := post("/api/v1/projection", `{"from":"2027-01","scenario":[{"month":"bad","name":"x","kind":"expense","amount":"10"}]}`); status != 422 {
		t.Fatalf("invalid scenario: %d %.400s", status, body)
	}
	if status, body := post("/api/v1/projection", `{"from":"2027-01","unknown":1}`); status != 422 {
		t.Fatalf("unknown field: %d %.400s", status, body)
	}
	if status, body := get("/api/v1/openapi.json"); status != 200 || !strings.Contains(body, `/api/v1/projection`) || !strings.Contains(body, `/api/v1/summary`) {
		t.Fatalf("openapi: %d %.400s", status, body)
	}
}
