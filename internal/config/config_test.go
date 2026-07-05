package config

import "testing"

func TestNormalizePair(t *testing.T) {
	tests := map[string]string{
		"btc/usdt": "BTC_USDT",
		"ETH-USDT": "ETH_USDT",
		"SOLUSDT":  "SOL_USDT",
	}
	for input, want := range tests {
		if got := NormalizePair(input); got != want {
			t.Fatalf("NormalizePair(%q)=%q want %q", input, got, want)
		}
	}
}
