package service

import (
	"context"
	"errors"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/models"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/repository"
)

type HoldingService interface {
	Create(ctx context.Context, userID uint, req dto.CreateHoldingRequest) (*dto.HoldingResponse, error)
	List(ctx context.Context, userID uint) ([]dto.HoldingResponse, error)
	Get(ctx context.Context, userID, id uint) (*dto.HoldingResponse, error)
	Update(ctx context.Context, userID, id uint, req dto.UpdateHoldingRequest) (*dto.HoldingResponse, error)
	Delete(ctx context.Context, userID, id uint) error
}

type holdingService struct {
	holdings repository.HoldingRepository
	prices   PriceService
}

func NewHoldingService(holdings repository.HoldingRepository, prices PriceService) HoldingService {
	return &holdingService{holdings: holdings, prices: prices}
}

func (s *holdingService) Create(ctx context.Context, userID uint, req dto.CreateHoldingRequest) (*dto.HoldingResponse, error) {
	if err := validateHoldingAmounts(req.Amount, req.AvgBuyPrice); err != nil {
		return nil, err
	}

	holding := &models.Holding{
		UserID:      userID,
		AssetID:     req.AssetID,
		Amount:      req.Amount,
		AvgBuyPrice: req.AvgBuyPrice,
		Currency:    req.Currency,
	}
	if err := s.holdings.Create(ctx, holding); err != nil {
		return nil, err
	}

	return s.toResponse(ctx, holding)
}

func (s *holdingService) List(ctx context.Context, userID uint) ([]dto.HoldingResponse, error) {
	holdings, err := s.holdings.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	prices, err := fetchPricesForHoldings(ctx, s.prices, holdings)
	if err != nil {
		return nil, err
	}

	result := make([]dto.HoldingResponse, 0, len(holdings))
	for _, h := range holdings {
		result = append(result, toHoldingResponse(h, prices))
	}
	return result, nil
}

func (s *holdingService) Get(ctx context.Context, userID, id uint) (*dto.HoldingResponse, error) {
	holding, err := s.holdings.FindByIDAndUser(ctx, id, userID)
	if err != nil {
		return nil, mapHoldingErr(err)
	}
	return s.toResponse(ctx, holding)
}

func (s *holdingService) Update(ctx context.Context, userID, id uint, req dto.UpdateHoldingRequest) (*dto.HoldingResponse, error) {
	if err := validateHoldingAmounts(req.Amount, req.AvgBuyPrice); err != nil {
		return nil, err
	}

	holding, err := s.holdings.FindByIDAndUser(ctx, id, userID)
	if err != nil {
		return nil, mapHoldingErr(err)
	}

	holding.Amount = req.Amount
	holding.AvgBuyPrice = req.AvgBuyPrice
	holding.Currency = req.Currency

	if err := s.holdings.Update(ctx, holding); err != nil {
		return nil, err
	}
	return s.toResponse(ctx, holding)
}

func (s *holdingService) Delete(ctx context.Context, userID, id uint) error {
	if err := s.holdings.Delete(ctx, id, userID); err != nil {
		return mapHoldingErr(err)
	}
	return nil
}

func (s *holdingService) toResponse(ctx context.Context, holding *models.Holding) (*dto.HoldingResponse, error) {
	prices, err := fetchPricesForHoldings(ctx, s.prices, []*models.Holding{holding})
	if err != nil {
		return nil, err
	}
	resp := toHoldingResponse(holding, prices)
	return &resp, nil
}

func mapHoldingErr(err error) error {
	if errors.Is(err, repository.ErrHoldingNotFound) {
		return apperrors.NotFound("HOLDING_NOT_FOUND", "holding not found")
	}
	return err
}

func validateHoldingAmounts(amount, avgBuyPrice decimal.Decimal) error {
	if !amount.IsPositive() {
		return apperrors.BadRequest("INVALID_AMOUNT", "amount must be greater than zero")
	}
	if avgBuyPrice.IsNegative() {
		return apperrors.BadRequest("INVALID_AVG_BUY_PRICE", "average buy price must not be negative")
	}
	return nil
}

func toHoldingResponse(h *models.Holding, prices map[string]decimal.Decimal) dto.HoldingResponse {
	resp := dto.HoldingResponse{
		ID:          h.ID,
		AssetID:     h.AssetID,
		AssetSymbol: h.Asset.Symbol,
		AssetName:   h.Asset.Name,
		AssetType:   h.Asset.Type,
		Unit:        h.Asset.Unit,
		Amount:      h.Amount,
		AvgBuyPrice: h.AvgBuyPrice,
		Currency:    h.Currency,
		CreatedAt:   h.CreatedAt,
		UpdatedAt:   h.UpdatedAt,
	}

	if price, ok := prices[h.Asset.Symbol]; ok {
		currentValue, profitLoss, profitLossPercent := computeHoldingValuation(h.Amount, h.AvgBuyPrice, &price)
		resp.CurrentPrice = &price
		resp.CurrentValue = currentValue
		resp.ProfitLoss = profitLoss
		resp.ProfitLossPercent = profitLossPercent
	}

	return resp
}
