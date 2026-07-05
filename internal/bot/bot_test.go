package bot

import (
	"testing"
	"time"

	"github.com/BitBanknz/bitbank-poloniex-bot/internal/bitbank"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/config"
)

func TestIntentForSignalRequiresConfidence(t *testing.T) {
	conf := 0.40
	runner := Runner{Config: config.Config{MinConfidence: 0.55, OrderQuoteAmount: 10}}
	_, ok := runner.intentForSignal("BTC_USDT", bitbank.Signal{
		CurrencyPair: "BTC_USDT",
		SignalType:   "buy",
		Confidence:   &conf,
		Timestamp:    time.Now(),
	})
	if ok {
		t.Fatal("low-confidence signal produced an order")
	}
}

func TestIntentForSignalBuildsBuy(t *testing.T) {
	conf := 0.80
	runner := Runner{Config: config.Config{MinConfidence: 0.55, OrderQuoteAmount: 25}}
	intent, ok := runner.intentForSignal("BTC_USDT", bitbank.Signal{
		CurrencyPair: "BTC_USDT",
		SignalType:   "buy",
		Confidence:   &conf,
		Timestamp:    time.Unix(100, 0).UTC(),
	})
	if !ok {
		t.Fatal("buy signal did not produce an order")
	}
	if intent.Side != "BUY" || intent.QuoteAmount != 25 || intent.Pair != "BTC_USDT" {
		t.Fatalf("unexpected intent: %#v", intent)
	}
}
