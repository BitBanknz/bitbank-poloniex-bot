package bitbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

type Signal struct {
	CurrencyPair string    `json:"currency_pair"`
	SignalType   string    `json:"signal_type"`
	BuyPrice     *float64  `json:"buy_price"`
	SellPrice    *float64  `json:"sell_price"`
	Confidence   *float64  `json:"confidence"`
	ModelType    string    `json:"model_type"`
	Timestamp    time.Time `json:"timestamp"`
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) LatestSignals(ctx context.Context) (map[string]Signal, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/trading-bot/public-signals-latest", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("bitbank status %d", resp.StatusCode)
	}
	var payload struct {
		Signals map[string]Signal `json:"signals"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	for pair, signal := range payload.Signals {
		if signal.CurrencyPair == "" {
			signal.CurrencyPair = pair
		}
		signal.SignalType = strings.ToLower(strings.TrimSpace(signal.SignalType))
		payload.Signals[pair] = signal
	}
	return payload.Signals, nil
}
