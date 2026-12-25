// Package domain holds pure business types with no I/O.
package domain

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Money is an amount in minor units (agorot, cents) of a currency.
type Money struct {
	Minor    int64
	Currency string
}

var symbols = map[string]string{"ILS": "₪", "USD": "$", "EUR": "€", "GBP": "£"}

// Symbol returns the currency sign, or the code when unknown.
func (m Money) Symbol() string {
	if s, ok := symbols[m.Currency]; ok {
		return s
	}
	return m.Currency + " "
}

// String formats as "-₪1,234.50". All supported currencies have two decimals.
func (m Money) String() string {
	sign, abs := "", uint64(m.Minor)
	if m.Minor < 0 {
		sign, abs = "-", -abs
	}
	whole := strconv.FormatUint(abs/100, 10)
	var b strings.Builder
	for i, d := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(d)
	}
	frac := strconv.FormatUint(abs%100+100, 10)[1:]
	return sign + m.Symbol() + b.String() + "." + frac
}

// BaseCurrency is the currency all totals are expressed in.
const BaseCurrency = "ILS"

// RateScale is the fixed-point scale of exchange rates.
const RateScale = 1_000_000

// Base converts an amount using a rate in base units per unit, scaled by RateScale.
func Base(minor, rateMicro int64) int64 {
	n := new(big.Int).Mul(big.NewInt(minor), big.NewInt(rateMicro))
	half := big.NewInt(RateScale / 2)
	if n.Sign() < 0 {
		half.Neg(half)
	}
	return n.Add(n, half).Quo(n, big.NewInt(RateScale)).Int64()
}

var decimalPattern = regexp.MustCompile(`^(-?)(\d{1,11})(?:\.(\d+))?$`)

// ParseDecimal reads a decimal string as a fixed-point integer, without floats.
func ParseDecimal(s string, places int) (int64, error) {
	m := decimalPattern.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil || len(m[3]) > places {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	n, err := strconv.ParseInt(m[2]+m[3]+strings.Repeat("0", places-len(m[3])), 10, 64)
	if m[1] == "-" {
		n = -n
	}
	return n, err
}

// Decimal is the inverse of ParseDecimal.
func Decimal(n int64, places int) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := fmt.Sprintf("%0*d", places+1, n)
	return sign + s[:len(s)-places] + "." + s[len(s)-places:]
}
