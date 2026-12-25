package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"go.laravel.com/db"

	"app/store"
)

const (
	defaultPricesURL = "https://query1.finance.yahoo.com/v8/finance/chart/"
	pricesTTL        = 10 * time.Minute
)

// Quote is the last known price of one unit of a traded symbol.
type Quote struct {
	PriceMicro int64
	Currency   string
	AsOf       time.Time
}

// Prices quotes each symbol, refreshing old quotes from the provider. Only the
// symbols leave the machine. live is false when any refresh failed, in which
// case the last saved quote is used, if there is one.
func (s *Service) Prices(ctx context.Context, symbols []string) (out map[string]Quote, live bool, err error) {
	out, live = map[string]Quote{}, true
	rows, err := store.Select(ctx, db.From(ctx), "prices", "1")
	if err != nil {
		return nil, false, err
	}
	for _, r := range rows {
		asOf, _ := time.Parse(time.RFC3339, r.Str("as_of"))
		out[r.Str("symbol")] = Quote{r.Int("price_micro"), r.Str("currency"), asOf}
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		fresh = map[string]Quote{}
		done  = map[string]bool{}
	)
	for _, symbol := range symbols {
		if done[symbol] || time.Since(out[symbol].AsOf) < pricesTTL {
			continue
		}
		done[symbol] = true
		wg.Go(func() {
			q, err := fetchQuote(ctx, symbol)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				live = false
				return
			}
			fresh[symbol] = q
		})
	}
	wg.Wait()
	for symbol, q := range fresh {
		out[symbol] = q
		if _, err := db.From(ctx).ExecContext(ctx, "INSERT OR REPLACE INTO prices VALUES (?, ?, ?, ?)",
			symbol, q.PriceMicro, q.Currency, q.AsOf.Format(time.RFC3339)); err != nil {
			return nil, false, err
		}
	}
	return out, live, nil
}

// Exchanges that quote in hundredths of a currency.
var minorQuotes = map[string]string{"ILA": "ILS", "GBp": "GBP"}

func fetchQuote(ctx context.Context, symbol string) (Quote, error) {
	base := os.Getenv("PRICES_URL")
	if base == "" {
		base = defaultPricesURL
	}
	req, err := http.NewRequestWithContext(ctx, "GET", base+url.PathEscape(symbol)+"?range=1d&interval=1d", nil)
	if err != nil {
		return Quote{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, err := ratesHTTP.Do(req)
	if err != nil {
		return Quote{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Quote{}, fmt.Errorf("prices: %s: status %d", symbol, res.StatusCode)
	}
	var body struct {
		Chart struct {
			Result []struct {
				Meta struct {
					Currency string  `json:"currency"`
					Price    float64 `json:"regularMarketPrice"`
				} `json:"meta"`
			} `json:"result"`
		} `json:"chart"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return Quote{}, err
	}
	if len(body.Chart.Result) == 0 || body.Chart.Result[0].Meta.Price <= 0 {
		return Quote{}, fmt.Errorf("prices: %s: no quote", symbol)
	}
	m := body.Chart.Result[0].Meta
	price, currency := m.Price, m.Currency
	if major, ok := minorQuotes[currency]; ok {
		price, currency = price/100, major
	}
	return Quote{int64(math.Round(price * 1e6)), currency, time.Now()}, nil
}
