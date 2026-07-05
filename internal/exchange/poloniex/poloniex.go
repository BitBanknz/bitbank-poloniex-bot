package poloniex

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BitBanknz/bitbank-poloniex-bot/internal/config"
	"github.com/BitBanknz/bitbank-poloniex-bot/internal/exchange"
)

type Client struct {
	cfg  config.Config
	http *http.Client
}

func NewClient(cfg config.Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

func (c *Client) PlaceMarketOrder(ctx context.Context, order exchange.OrderIntent) (exchange.OrderResult, error) {
	if !c.cfg.LiveEnabled() {
		raw, _ := json.Marshal(order)
		return exchange.OrderResult{ClientOrderID: order.ClientOrderID, Raw: string(raw), DryRun: true}, nil
	}
	if c.cfg.ExchangeAPIKey == "" || c.cfg.ExchangeAPISecret == "" {
		return exchange.OrderResult{}, fmt.Errorf("missing Poloniex credentials")
	}
	body := map[string]string{
		"symbol":        poloniexSymbol(order.Pair),
		"side":          strings.ToUpper(order.Side),
		"type":          "MARKET",
		"clientOrderId": safeClientOrderID(order.ClientOrderID, 64),
	}
	if strings.EqualFold(order.Side, "BUY") {
		body["amount"] = formatAmount(order.QuoteAmount)
	} else {
		body["quantity"] = formatAmount(order.BaseAmount)
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return exchange.OrderResult{}, err
	}
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	signature := sign(http.MethodPost, "/orders", string(rawBody), timestamp, c.cfg.ExchangeAPISecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.ExchangeBaseURL+"/orders", bytes.NewReader(rawBody))
	if err != nil {
		return exchange.OrderResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("key", c.cfg.ExchangeAPIKey)
	req.Header.Set("signatureMethod", "HmacSHA256")
	req.Header.Set("signatureVersion", "2")
	req.Header.Set("signTimestamp", timestamp)
	req.Header.Set("signature", signature)
	resp, err := c.http.Do(req)
	if err != nil {
		return exchange.OrderResult{}, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return exchange.OrderResult{}, fmt.Errorf("poloniex status=%d body=%s", resp.StatusCode, string(respBody))
	}
	var parsed struct {
		ID            string `json:"id"`
		ClientOrderID string `json:"clientOrderId"`
	}
	_ = json.Unmarshal(respBody, &parsed)
	return exchange.OrderResult{ID: parsed.ID, ClientOrderID: firstNonEmpty(parsed.ClientOrderID, order.ClientOrderID), Raw: string(respBody)}, nil
}

func poloniexSymbol(pair string) string {
	pair = strings.ToUpper(strings.TrimSpace(pair))
	pair = strings.ReplaceAll(pair, "/", "_")
	pair = strings.ReplaceAll(pair, "-", "_")
	if !strings.Contains(pair, "_") && strings.HasSuffix(pair, "USDT") && len(pair) > 4 {
		return strings.TrimSuffix(pair, "USDT") + "_USDT"
	}
	return pair
}

func sign(method, path, requestBody, timestamp, secret string) string {
	params := url.Values{}
	if requestBody != "" {
		params.Set("requestBody", requestBody)
	}
	params.Set("signTimestamp", timestamp)
	payload := strings.ToUpper(method) + "\n" + path + "\n" + sortedQuery(params)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func sortedQuery(values url.Values) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, url.QueryEscape(key)+"="+url.QueryEscape(values.Get(key)))
	}
	return strings.Join(parts, "&")
}

func formatAmount(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func safeClientOrderID(raw string, max int) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return -1
	}, raw)
	if len(clean) > max {
		return clean[:max]
	}
	return clean
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
