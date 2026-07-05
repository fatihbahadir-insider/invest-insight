package priceprovider

import (
	"context"

	"github.com/shopspring/decimal"
)

type Price struct {
	Symbol string
	Amount decimal.Decimal
}

// Provider is the seam for fetching current prices from an external source.
// Symbols it doesn't recognize are simply omitted from the result map.
type Provider interface {
	GetPrices(ctx context.Context, symbols []string) (map[string]Price, error)
}
