package dto

import "github.com/shopspring/decimal"

type AssetTypeSummary struct {
	Type              string          `json:"type"`
	TotalCost         decimal.Decimal `json:"totalCost"`
	TotalValue        decimal.Decimal `json:"totalValue"`
	ProfitLoss        decimal.Decimal `json:"profitLoss"`
	ProfitLossPercent decimal.Decimal `json:"profitLossPercent"`
}

type PortfolioSummaryResponse struct {
	TotalCost         decimal.Decimal    `json:"totalCost"`
	TotalValue        decimal.Decimal    `json:"totalValue"`
	ProfitLoss        decimal.Decimal    `json:"profitLoss"`
	ProfitLossPercent decimal.Decimal    `json:"profitLossPercent"`
	ByType            []AssetTypeSummary `json:"byType"`
}
