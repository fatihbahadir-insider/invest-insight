package service

import (
	"context"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/repository"
)

type PortfolioService interface {
	Summary(ctx context.Context, userID uint) (*dto.PortfolioSummaryResponse, error)
}

type portfolioService struct {
	holdings repository.HoldingRepository
	prices   PriceService
}

func NewPortfolioService(holdings repository.HoldingRepository, prices PriceService) PortfolioService {
	return &portfolioService{holdings: holdings, prices: prices}
}

type valueAccumulator struct {
	cost  decimal.Decimal
	value decimal.Decimal
}

func (s *portfolioService) Summary(ctx context.Context, userID uint) (*dto.PortfolioSummaryResponse, error) {
	holdings, err := s.holdings.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	prices, err := fetchPricesForHoldings(ctx, s.prices, holdings)
	if err != nil {
		return nil, err
	}

	total := valueAccumulator{cost: decimal.Zero, value: decimal.Zero}
	byType := make(map[string]*valueAccumulator)
	var typeOrder []string

	for _, h := range holdings {
		cost := h.Amount.Mul(h.AvgBuyPrice)
		value := decimal.Zero
		if price, ok := prices[h.Asset.Symbol]; ok {
			value = h.Amount.Mul(price)
		}

		total.cost = total.cost.Add(cost)
		total.value = total.value.Add(value)

		acc, exists := byType[h.Asset.Type]
		if !exists {
			acc = &valueAccumulator{cost: decimal.Zero, value: decimal.Zero}
			byType[h.Asset.Type] = acc
			typeOrder = append(typeOrder, h.Asset.Type)
		}
		acc.cost = acc.cost.Add(cost)
		acc.value = acc.value.Add(value)
	}

	response := &dto.PortfolioSummaryResponse{
		TotalCost:         total.cost,
		TotalValue:        total.value,
		ProfitLoss:        total.value.Sub(total.cost),
		ProfitLossPercent: percentChange(total.cost, total.value),
		ByType:            make([]dto.AssetTypeSummary, 0, len(typeOrder)),
	}

	for _, t := range typeOrder {
		acc := byType[t]
		response.ByType = append(response.ByType, dto.AssetTypeSummary{
			Type:              t,
			TotalCost:         acc.cost,
			TotalValue:        acc.value,
			ProfitLoss:        acc.value.Sub(acc.cost),
			ProfitLossPercent: percentChange(acc.cost, acc.value),
		})
	}

	return response, nil
}
