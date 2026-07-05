package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	BitBankAPIURL       string
	Pairs               []string
	PollInterval        time.Duration
	MinConfidence       float64
	OrderQuoteAmount    float64
	OrderBaseAmount     float64
	AllowSell           bool
	DryRun              bool
	AllowLiveTrading    bool
	ConfirmLiveTrading  string
	StateFile           string
	ExchangeBaseURL     string
	ExchangeAPIKey      string
	ExchangeAPISecret   string
	ExchangeAPIPassword string
}

func Load() Config {
	return Config{
		BitBankAPIURL:       strings.TrimRight(env("BITBANK_API_URL", "https://bitbank.nz"), "/"),
		Pairs:               parsePairs(env("BITBANK_PAIRS", "BTC_USDT,ETH_USDT,SOL_USDT")),
		PollInterval:        envDuration("BITBANK_POLL_INTERVAL", time.Minute),
		MinConfidence:       envFloat("BITBANK_MIN_CONFIDENCE", 0.55),
		OrderQuoteAmount:    envFloat("BITBANK_ORDER_QUOTE_AMOUNT", 25),
		OrderBaseAmount:     envFloat("BITBANK_ORDER_BASE_AMOUNT", 0),
		AllowSell:           envBool("BITBANK_ALLOW_SELL", false),
		DryRun:              envBool("BITBANK_DRY_RUN", true),
		AllowLiveTrading:    envBool("BITBANK_ALLOW_LIVE_TRADING", false),
		ConfirmLiveTrading:  os.Getenv("BITBANK_CONFIRM_LIVE_TRADING"),
		StateFile:           env("BITBANK_STATE_FILE", "state/bitbank-poloniex-bot.json"),
		ExchangeBaseURL:     strings.TrimRight(env("POLONIEX_BASE_URL", "https://api.poloniex.com"), "/"),
		ExchangeAPIKey:      os.Getenv("POLONIEX_API_KEY"),
		ExchangeAPISecret:   firstNonEmpty(os.Getenv("POLONIEX_API_SECRET"), os.Getenv("POLONIEX_SECRET_KEY")),
		ExchangeAPIPassword: "",
	}
}

func (c Config) LiveEnabled() bool {
	return !c.DryRun && c.AllowLiveTrading && c.ConfirmLiveTrading == "I_UNDERSTAND"
}

func env(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func envBool(name string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func envFloat(name string, fallback float64) float64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return value
}

func envDuration(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return value
}

func parsePairs(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t'
	})
	pairs := make([]string, 0, len(fields))
	seen := map[string]struct{}{}
	for _, field := range fields {
		pair := NormalizePair(field)
		if pair == "" {
			continue
		}
		if _, ok := seen[pair]; ok {
			continue
		}
		seen[pair] = struct{}{}
		pairs = append(pairs, pair)
	}
	return pairs
}

func NormalizePair(raw string) string {
	pair := strings.ToUpper(strings.TrimSpace(raw))
	pair = strings.ReplaceAll(pair, "/", "_")
	pair = strings.ReplaceAll(pair, "-", "_")
	if !strings.Contains(pair, "_") && strings.HasSuffix(pair, "USDT") && len(pair) > 4 {
		pair = strings.TrimSuffix(pair, "USDT") + "_USDT"
	}
	return pair
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
