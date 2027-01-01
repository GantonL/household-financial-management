package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/domain"
	"app/service"
	"app/tests"
)

// stubPrices quotes every symbol at price in currency, or fails when price is 0.
func stubPrices(t *testing.T, price float64, currency string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if price == 0 {
			http.Error(w, "offline", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintf(w, `{"chart":{"result":[{"meta":{"currency":%q,"regularMarketPrice":%v}}]}}`, currency, price)
	}))
	t.Cleanup(server.Close)
	t.Setenv("PRICES_URL", server.URL+"/")
}

func portfolio(t *testing.T, ctx context.Context, s *service.Service) (*service.Portfolio, domain.Point) {
	t.Helper()
	d, err := s.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Portfolio(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	history := domain.History(p.Assets, d.Month)
	if len(history) == 0 {
		return p, domain.Point{}
	}
	return p, history[len(history)-1]
}

func TestPortfolioUsesLivePricesAndFreezesHistory(t *testing.T) {
	s, ctx := newService(t)
	stubPrices(t, 100, "USD")
	bank := create(t, ctx, s, "assets", service.Input{"name": "bank", "category": "cash", "currency": "ILS"})
	broker := create(t, ctx, s, "assets", service.Input{"name": "broker", "category": "stocks", "currency": "USD"})
	create(t, ctx, s, "assets", service.Input{"name": "card", "category": "loan", "currency": "ILS", "liquid": "0"})
	create(t, ctx, s, "holdings", service.Input{"asset_id": fmt.Sprint(broker), "name": "fund", "symbol": "F.L", "currency": "USD", "quantity": "2", "cost": "50"})
	if err := s.SaveValues(ctx, "2026-11", service.Input{fmt.Sprint(bank): "1000", "3": "300"}); err != nil {
		t.Fatal(err)
	}
	p, now := portfolio(t, ctx, s)
	// 1000 cash + 2 × $100 × 3.5 − 300 debt
	if !p.Live || now.Total != 140_000 || now.Liquid != 170_000 {
		t.Fatalf("live %v total %d liquid %d", p.Live, now.Total, now.Liquid)
	}
	if h := p.Holdings[0]; h.Value != 70_000 || h.Cost != 35_000 {
		t.Fatalf("holding: %+v", h)
	}
	// Offline, the saved quote keeps valuing the holding.
	stubPrices(t, 0, "")
	if _, now := portfolio(t, ctx, s); now.Total != 140_000 {
		t.Fatalf("offline total %d", now.Total)
	}
	var invalid *service.Invalid
	if err := s.SaveValues(ctx, "2027-01", service.Input{}); !errors.As(err, &invalid) {
		t.Fatalf("future month accepted: %v", err)
	}
	if err := s.SaveValues(ctx, "2026-12", service.Input{fmt.Sprint(bank): "-1"}); !errors.As(err, &invalid) {
		t.Fatalf("negative value accepted: %v", err)
	}
}

func TestGoalFollowsCashFlowUnlessSet(t *testing.T) {
	s, ctx := newService(t)
	create(t, ctx, s, "entries", service.Input{"name": "pay", "kind": "income", "amount": "300", "currency": "ILS", "date": "2026-11-01"})
	create(t, ctx, s, "entries", service.Input{"name": "rent", "amount": "100", "currency": "ILS", "date": "2026-11-02"})
	goal := func() domain.Goal {
		d, err := s.Snapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		g, _, err := s.Goal(ctx, d)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	if g := goal(); g.MonthlyExpense != 10_000 || g.MonthlySaving != 20_000 || g.Target() != 3_000_000 {
		t.Fatalf("automatic goal: %+v", g)
	}
	if err := s.SaveGoal(ctx, service.Input{"monthly_expense": "25000", "withdrawal_rate": "4", "return_rate": "0", "monthly_saving": ""}); err != nil {
		t.Fatal(err)
	}
	if g := goal(); g.Target() != 750_000_000 || g.ReturnBP != 0 || g.MonthlySaving != 20_000 {
		t.Fatalf("saved goal: %+v", g)
	}
}

func TestNetworthHTTP(t *testing.T) {
	stubRates(t, usdPerILS(3.5))
	stubPrices(t, 100, "USD")
	client := tests.New(t)
	do := func(method, path, body string, status int, want string) {
		t.Helper()
		req := httptest.NewRequest(method, base+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res := client.WithoutRedirects().Do(req)
		if res.Status != status || !strings.Contains(res.Body, want) {
			t.Fatalf("%s %s: status %d, body %.900s", method, path, res.Status, res.Body)
		}
	}
	do("GET", "/networth", "", 200, `"empty":true`)
	do("POST", "/form/assets", `{"name":"bank","category":"cash","currency":"ILS","liquid":"1","included":"1"}`, 302, "")
	do("POST", "/api/v1/assets", `{"name":"broker","category":"stocks","currency":"USD"}`, 201, `"liquid":true`)
	do("POST", "/api/v1/holdings", `{"asset_id":2,"name":"eth","symbol":"ETH-USD","currency":"USD","quantity":"0.72986"}`, 201, `"quantity":"0.72986"`)
	do("GET", "/networth/values", "", 200, `"label":"bank (ILS)"`)
	do("PUT", "/networth/values", `{"month":"2026-01","1":"5000"}`, 302, "")
	do("GET", "/networth/goal", "", 200, `"name":"withdrawal_rate"`)
	do("PUT", "/networth/goal", `{"monthly_expense":"10000","withdrawal_rate":"0","return_rate":"5","monthly_saving":""}`, 302, "")
	do("PUT", "/networth/goal", `{"monthly_expense":"10000","withdrawal_rate":"4","return_rate":"5","monthly_saving":"5000"}`, 302, "")
	do("GET", "/networth?range=goal", "", 200, `"reached":`)
	do("GET", "/networth/assets?month=2026-01", "", 200, "bank")
	do("GET", "/networth/holdings", "", 200, "ETH-USD")
}
