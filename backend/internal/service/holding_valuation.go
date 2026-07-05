package service

import (
	"context"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/models"
)

// computeHoldingValuation returns nil fields when no current price is known
// for the holding's asset (see PriceService), rather than erroring.
func computeHoldingValuation(
	amount, avgBuyPrice decimal.Decimal,
	currentPrice *decimal.Decimal,
) (currentValue, profitLoss, profitLossPercent *decimal.Decimal) {
	if currentPrice == nil {
		return nil, nil, nil
	}
	value := amount.Mul(*currentPrice)
	cost := amount.Mul(avgBuyPrice)
	pl := value.Sub(cost)
	plPercent := percentChange(cost, value)
	return &value, &pl, &plPercent
}

func percentChange(cost, value decimal.Decimal) decimal.Decimal {
	if cost.IsZero() {
		return decimal.Zero
	}
	return value.Sub(cost).Div(cost).Mul(decimal.NewFromInt(100))
}

// fetchPricesForHoldings batches distinct asset symbols across the given
// holdings into a single PriceService call, keyed by symbol for easy lookup.
func fetchPricesForHoldings(ctx context.Context, prices PriceService, holdings []*models.Holding) (map[string]decimal.Decimal, error) {
	symbolSet := make(map[string]struct{}, len(holdings))
	for _, h := range holdings {
		symbolSet[h.Asset.Symbol] = struct{}{}
	}
	if len(symbolSet) == 0 {
		return map[string]decimal.Decimal{}, nil
	}

	symbols := make([]string, 0, len(symbolSet))
	for symbol := range symbolSet {
		symbols = append(symbols, symbol)
	}

	priceResponses, err := prices.GetPrices(ctx, symbols)
	if err != nil {
		return nil, err
	}

	result := make(map[string]decimal.Decimal, len(priceResponses))
	for _, p := range priceResponses {
		result[p.Symbol] = p.Price
	}
	return result, nil
}
