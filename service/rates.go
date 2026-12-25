package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"sync"
	"time"

	"app/domain"
)

const (
	defaultRatesURL = "https://open.er-api.com/v6/latest/ILS"
	ratesTTL        = 10 * time.Minute
	fallbackTTL     = time.Minute
)

var rateCurrencies = []string{domain.BaseCurrency, "USD", "EUR", "GBP"}

// RateQuote holds exchange rates in base units per unit of foreign currency
// (see domain.RateScale). Live is false when the provider could not be reached.
type RateQuote struct {
	Rates map[string]int64
	Live  bool
	AsOf  time.Time
}

// Rate returns the rate of currency against the base currency.
func (q RateQuote) Rate(currency string, fallback int64) int64 {
	if currency == domain.BaseCurrency {
		return int64(domain.RateScale)
	}
	if r, ok := q.Rates[currency]; ok && r > 0 {
		return r
	}
	return fallback
}

func (q RateQuote) Currencies() []string {
	return rateCurrencies
}

func (q RateQuote) Display() map[string]string {
	out := map[string]string{}
	for _, currency := range rateCurrencies[1:] {
		if r, ok := q.Rates[currency]; ok {
			out[currency] = domain.Decimal(r, 6)
		}
	}
	return out
}

var ratesCache = struct {
	mu    sync.Mutex
	quote RateQuote
}{}

var ratesHTTP = &http.Client{Timeout: 3 * time.Second}

// ResetRatesCache clears the in-memory quote so the next call fetches again.
func ResetRatesCache() {
	ratesCache.mu.Lock()
	ratesCache.quote = RateQuote{}
	ratesCache.mu.Unlock()
}

// ExpireRatesCache marks the cached quote stale without discarding it.
func ExpireRatesCache() {
	ratesCache.mu.Lock()
	ratesCache.quote.AsOf = time.Now().Add(-ratesTTL - time.Second)
	ratesCache.mu.Unlock()
}

// LiveRates fetches current ILS rates from a public provider and caches them
// briefly. On failure it uses the last successful quote, or 1:1 as a last resort.
func LiveRates(ctx context.Context) RateQuote {
	ratesCache.mu.Lock()
	defer ratesCache.mu.Unlock()

	last := ratesCache.quote
	ttl := ratesTTL
	if !last.Live {
		ttl = fallbackTTL
	}
	if len(last.Rates) > 0 && time.Since(last.AsOf) < ttl {
		return last
	}
	fresh, err := fetchRates(ctx)
	if err == nil {
		ratesCache.quote = fresh
		return fresh
	}
	if len(last.Rates) > 0 {
		last.Live = false
		last.AsOf = time.Now()
		ratesCache.quote = last
		return last
	}
	fallback := RateQuote{Rates: unityRates(), Live: false, AsOf: time.Now()}
	ratesCache.quote = fallback
	return fallback
}

func fetchRates(ctx context.Context) (RateQuote, error) {
	target := os.Getenv("RATES_URL")
	if target == "" {
		target = defaultRatesURL
	}
	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return RateQuote{}, err
	}
	res, err := ratesHTTP.Do(req)
	if err != nil {
		return RateQuote{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return RateQuote{}, fmt.Errorf("rates: status %d", res.StatusCode)
	}
	var body struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return RateQuote{}, err
	}
	if body.Result != "" && body.Result != "success" {
		return RateQuote{}, fmt.Errorf("rates: %s", body.Result)
	}
	rates := map[string]int64{}
	for _, currency := range rateCurrencies[1:] {
		perILS := body.Rates[currency]
		if perILS <= 0 || perILS > 100 {
			return RateQuote{}, fmt.Errorf("rates: invalid %s quote", currency)
		}
		rates[currency] = int64(math.Round(float64(domain.RateScale) / perILS))
	}
	return RateQuote{Rates: rates, Live: true, AsOf: time.Now()}, nil
}

func unityRates() map[string]int64 {
	out := map[string]int64{}
	for _, c := range rateCurrencies[1:] {
		out[c] = int64(domain.RateScale)
	}
	return out
}
