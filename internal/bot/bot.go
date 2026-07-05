package bot

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/BitBanknz/bitbank-poloniex-bot/internal/bitbank"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/config"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/exchange"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/state"
)

type Runner struct {
	Config   config.Config
	BitBank  *bitbank.Client
	Exchange exchange.Client
	State    *state.Store
	Logger   *log.Logger
}

func (r Runner) RunOnce(ctx context.Context) error {
	signals, err := r.BitBank.LatestSignals(ctx)
	if err != nil {
		return err
	}
	allowed := make(map[string]struct{}, len(r.Config.Pairs))
	for _, pair := range r.Config.Pairs {
		allowed[pair] = struct{}{}
	}
	for _, signal := range signals {
		pair := config.NormalizePair(signal.CurrencyPair)
		if _, ok := allowed[pair]; !ok {
			continue
		}
		intent, ok := r.intentForSignal(pair, signal)
		if !ok {
			continue
		}
		key := pair + ":" + intent.Side
		value := signalFingerprint(signal)
		if r.State.Seen(key, value) {
			continue
		}
		result, err := r.Exchange.PlaceMarketOrder(ctx, intent)
		if err != nil {
			return fmt.Errorf("%s %s: %w", pair, intent.Side, err)
		}
		r.logf("order pair=%s side=%s dry_run=%v id=%s raw=%s", pair, intent.Side, result.DryRun, result.ID, result.Raw)
		if err := r.State.Mark(key, value); err != nil {
			return err
		}
	}
	return nil
}

func (r Runner) intentForSignal(pair string, signal bitbank.Signal) (exchange.OrderIntent, bool) {
	side := strings.ToLower(strings.TrimSpace(signal.SignalType))
	if side != "buy" && side != "sell" {
		return exchange.OrderIntent{}, false
	}
	confidence := 0.0
	if signal.Confidence != nil {
		confidence = *signal.Confidence
	}
	if confidence < r.Config.MinConfidence {
		return exchange.OrderIntent{}, false
	}
	if side == "sell" && !r.Config.AllowSell {
		r.logf("sell signal ignored pair=%s confidence=%.4f because BITBANK_ALLOW_SELL=false", pair, confidence)
		return exchange.OrderIntent{}, false
	}
	intent := exchange.OrderIntent{
		Pair:          pair,
		Side:          strings.ToUpper(side),
		ClientOrderID: clientOrderID(pair, side, signal.Timestamp),
	}
	if side == "buy" {
		intent.QuoteAmount = r.Config.OrderQuoteAmount
	} else {
		intent.BaseAmount = r.Config.OrderBaseAmount
	}
	if intent.QuoteAmount <= 0 && intent.BaseAmount <= 0 {
		r.logf("signal ignored pair=%s side=%s because order amount is not configured", pair, side)
		return exchange.OrderIntent{}, false
	}
	return intent, true
}

func signalFingerprint(signal bitbank.Signal) string {
	ts := signal.Timestamp.UTC().Format(time.RFC3339Nano)
	return signal.SignalType + ":" + ts
}

func clientOrderID(pair, side string, ts time.Time) string {
	clean := strings.NewReplacer("_", "", "/", "", "-", "").Replace(pair)
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	return fmt.Sprintf("bb%s%s%d", strings.ToLower(side[:1]), clean, ts.Unix())
}

func (r Runner) logf(format string, args ...interface{}) {
	if r.Logger != nil {
		r.Logger.Printf(format, args...)
	}
}
