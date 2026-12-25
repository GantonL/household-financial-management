package domain

import (
	"math"
	"testing"
)

func TestMoneyString(t *testing.T) {
	for minor, want := range map[int64]string{
		0:             "₪0.00",
		5:             "₪0.05",
		-5:            "-₪0.05",
		123450:        "₪1,234.50",
		-100000000:    "-₪1,000,000.00",
		math.MinInt64: "-₪92,233,720,368,547,758.08",
	} {
		if got := (Money{minor, "ILS"}).String(); got != want {
			t.Errorf("%d: got %q, want %q", minor, got, want)
		}
	}
}
