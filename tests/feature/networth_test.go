package feature_test

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/domain"
	"app/service"
	"app/tests"
	"app/xlsx"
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

// workbook writes a minimal .xlsx whose sheets hold the given cells.
func workbook(t *testing.T, sheets map[string]map[string]string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "book.xlsx")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	write := func(name, content string) {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(content))
	}
	var list, rels, shared []string
	n := 0
	for name, cells := range sheets {
		n++
		list = append(list, fmt.Sprintf(`<sheet name="%s" r:id="r%d"/>`, name, n))
		rels = append(rels, fmt.Sprintf(`<Relationship Id="r%d" Target="worksheets/s%d.xml"/>`, n, n))
		var out []string
		for ref, v := range cells {
			if strings.Trim(v, "0123456789.") == "" {
				out = append(out, fmt.Sprintf(`<c r="%s"><v>%s</v></c>`, ref, v))
				continue
			}
			out = append(out, fmt.Sprintf(`<c r="%s" t="s"><v>%d</v></c>`, ref, len(shared)))
			shared = append(shared, "<si><t>"+v+"</t></si>")
		}
		write(fmt.Sprintf("xl/worksheets/s%d.xml", n), "<worksheet><sheetData><row>"+strings.Join(out, "")+"</row></sheetData></worksheet>")
	}
	write("xl/workbook.xml", `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`+strings.Join(list, "")+`</sheets></workbook>`)
	write("xl/_rels/workbook.xml.rels", "<Relationships>"+strings.Join(rels, "")+"</Relationships>")
	write("xl/sharedStrings.xml", "<sst>"+strings.Join(shared, "")+"</sst>")
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestImportNetworth(t *testing.T) {
	s, ctx := newService(t)
	stubPrices(t, 10, "USD")
	// 46327 is 2026-11-01 and 46357 is 2026-12-01; 46388 is in the future.
	sheets, err := xlsx.Open(workbook(t, map[string]map[string]string{
		"1. dashboard": {"M18": "20000"},
		"2. balance": {
			"D2": "46327", "E2": "46357", "F2": "46388", "D36": "1", "E36": "1", "F36": "1",
			"B4": "bank", "C4": "מזומן", "D4": "100.5", "E4": "200",
			"B5": "תיק (IB)", "C5": "מניות", "E5": "500",
			"B6": "קרן השתלמות", "C6": "מניות", "E6": "50",
			"B7": "איתריום 0.5", "C7": "קריפטו", "E7": "7",
		},
		"3. holdings": {"B5": "LON:CSPX", "C5": "S&amp;P", "F5": "2", "G5": "5", "B6": "5136544", "F6": "10", "B7": "ETHILS", "F7": "0.5", "G7": "7000"},
		"5. children": {"B1": "fund", "A2": "46357", "B2": "900"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.ImportNetworth(ctx, sheets)
	if err != nil {
		t.Fatal(err)
	}
	if result.Assets != 5 || result.Values != 6 || result.Holdings != 2 || len(result.Skipped) != 1 {
		t.Fatalf("imported %+v", result)
	}
	p, now := portfolio(t, ctx, s)
	// 200 bank + 2×$10×3.5 broker + 50 locked + 0.5×$10×3.5 ether; the fund is set aside.
	if now.Total != 33_750 || now.Liquid != 28_750 {
		t.Fatalf("total %d liquid %d: %+v", now.Total, now.Liquid, p.Assets)
	}
	if _, err := s.ImportNetworth(ctx, sheets); !errors.Is(err, service.ErrNetworthExists) {
		t.Fatalf("second import: %v", err)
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
