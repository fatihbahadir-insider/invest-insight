package priceprovider

import (
	"context"

	"github.com/shopspring/decimal"
)

type staticProvider struct {
	prices map[string]decimal.Decimal
}

func NewStaticProvider() Provider {
	return &staticProvider{
		prices: map[string]decimal.Decimal{
			"BTC":         decimal.NewFromFloat(62345.12),
			"ETH":         decimal.NewFromFloat(3421.67),
			"GRAM_GOLD":   decimal.NewFromFloat(2650.40),
			"GRAM_SILVER": decimal.NewFromFloat(31.85),
			"THYAO":       decimal.NewFromFloat(298.50),
			"GARAN":       decimal.NewFromFloat(112.30),
			"ASELS":       decimal.NewFromFloat(58.75),
		},
	}
}

func (p *staticProvider) GetPrices(_ context.Context, symbols []string) (map[string]Price, error) {
	result := make(map[string]Price, len(symbols))
	for _, symbol := range symbols {
		if amount, ok := p.prices[symbol]; ok {
			result[symbol] = Price{Symbol: symbol, Amount: amount}
		}
	}
	return result, nil
}
