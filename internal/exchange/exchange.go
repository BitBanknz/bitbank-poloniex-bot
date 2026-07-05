package exchange

import "context"

type OrderIntent struct {
	Pair          string
	Side          string
	QuoteAmount   float64
	BaseAmount    float64
	ClientOrderID string
}

type OrderResult struct {
	ID            string
	ClientOrderID string
	Raw           string
	DryRun        bool
}

type Client interface {
	PlaceMarketOrder(ctx context.Context, order OrderIntent) (OrderResult, error)
}
