package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

type CreateHoldingRequest struct {
	AssetID     uint            `json:"assetId" validate:"required"`
	Amount      decimal.Decimal `json:"amount"`
	AvgBuyPrice decimal.Decimal `json:"avgBuyPrice"`
	Currency    string          `json:"currency" validate:"required,oneof=USD TRY"`
}

type UpdateHoldingRequest struct {
	Amount      decimal.Decimal `json:"amount"`
	AvgBuyPrice decimal.Decimal `json:"avgBuyPrice"`
	Currency    string          `json:"currency" validate:"required,oneof=USD TRY"`
}

type HoldingResponse struct {
	ID                uint             `json:"id"`
	AssetID           uint             `json:"assetId"`
	AssetSymbol       string           `json:"assetSymbol"`
	AssetName         string           `json:"assetName"`
	AssetType         string           `json:"assetType"`
	Unit              string           `json:"unit"`
	Amount            decimal.Decimal  `json:"amount"`
	AvgBuyPrice       decimal.Decimal  `json:"avgBuyPrice"`
	Currency          string           `json:"currency"`
	CurrentPrice      *decimal.Decimal `json:"currentPrice"`
	CurrentValue      *decimal.Decimal `json:"currentValue"`
	ProfitLoss        *decimal.Decimal `json:"profitLoss"`
	ProfitLossPercent *decimal.Decimal `json:"profitLossPercent"`
	CreatedAt         time.Time        `json:"createdAt"`
	UpdatedAt         time.Time        `json:"updatedAt"`
}
