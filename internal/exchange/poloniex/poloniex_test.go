package poloniex

import "testing"

func TestPoloniexSymbol(t *testing.T) {
	if got := poloniexSymbol("btcusdt"); got != "BTC_USDT" {
		t.Fatalf("symbol=%s", got)
	}
}

func TestSignDeterministic(t *testing.T) {
	got := sign("POST", "/orders", `{"side":"BUY"}`, "1700000000000", "secret")
	want := "OdgWAoYY7PxdZduF3r5Ug3OHE/vDxl9QmtvbHDefh5I="
	if got != want {
		t.Fatalf("signature=%s want %s", got, want)
	}
}
