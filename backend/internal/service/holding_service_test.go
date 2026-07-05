package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/models"
	"investinsight/backend/internal/repository"
)

type fakeHoldingRepository struct {
	assets   map[uint]models.Asset
	holdings map[uint]*models.Holding
	nextID   uint
}

func newFakeHoldingRepository(assets map[uint]models.Asset) *fakeHoldingRepository {
	return &fakeHoldingRepository{assets: assets, holdings: map[uint]*models.Holding{}}
}

func (f *fakeHoldingRepository) seed(h *models.Holding) {
	f.nextID++
	h.ID = f.nextID
	h.Asset = f.assets[h.AssetID]
	f.holdings[h.ID] = h
}

func (f *fakeHoldingRepository) Create(_ context.Context, holding *models.Holding) error {
	f.nextID++
	holding.ID = f.nextID
	holding.Asset = f.assets[holding.AssetID]
	f.holdings[holding.ID] = holding
	return nil
}

func (f *fakeHoldingRepository) ListByUser(_ context.Context, userID uint) ([]*models.Holding, error) {
	var result []*models.Holding
	for _, h := range f.holdings {
		if h.UserID == userID {
			result = append(result, h)
		}
	}
	return result, nil
}

func (f *fakeHoldingRepository) FindByIDAndUser(_ context.Context, id, userID uint) (*models.Holding, error) {
	h, ok := f.holdings[id]
	if !ok || h.UserID != userID {
		return nil, repository.ErrHoldingNotFound
	}
	return h, nil
}

func (f *fakeHoldingRepository) Update(_ context.Context, holding *models.Holding) error {
	if _, ok := f.holdings[holding.ID]; !ok {
		return repository.ErrHoldingNotFound
	}
	f.holdings[holding.ID] = holding
	return nil
}

func (f *fakeHoldingRepository) Delete(_ context.Context, id, userID uint) error {
	h, ok := f.holdings[id]
	if !ok || h.UserID != userID {
		return repository.ErrHoldingNotFound
	}
	delete(f.holdings, id)
	return nil
}

type fakePriceService struct {
	prices map[string]decimal.Decimal
}

func (f *fakePriceService) GetPrices(_ context.Context, symbols []string) ([]dto.PriceResponse, error) {
	result := make([]dto.PriceResponse, 0, len(symbols))
	for _, symbol := range symbols {
		if price, ok := f.prices[symbol]; ok {
			result = append(result, dto.PriceResponse{Symbol: symbol, Price: price})
		}
	}
	return result, nil
}

var btcAsset = models.Asset{ID: 1, Type: "crypto", Symbol: "BTC", Name: "Bitcoin", Unit: "piece"}

func TestHoldingService_Create(t *testing.T) {
	tests := []struct {
		name       string
		req        dto.CreateHoldingRequest
		wantErr    bool
		wantStatus int
	}{
		{
			name: "success computes valuation",
			req: dto.CreateHoldingRequest{
				AssetID:     1,
				Amount:      decimal.NewFromInt(2),
				AvgBuyPrice: decimal.NewFromInt(50000),
				Currency:    "USD",
			},
		},
		{
			name: "zero amount rejected",
			req: dto.CreateHoldingRequest{
				AssetID:     1,
				Amount:      decimal.Zero,
				AvgBuyPrice: decimal.NewFromInt(50000),
				Currency:    "USD",
			},
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "negative avg buy price rejected",
			req: dto.CreateHoldingRequest{
				AssetID:     1,
				Amount:      decimal.NewFromInt(1),
				AvgBuyPrice: decimal.NewFromInt(-1),
				Currency:    "USD",
			},
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeHoldingRepository(map[uint]models.Asset{1: btcAsset})
			prices := &fakePriceService{prices: map[string]decimal.Decimal{"BTC": decimal.NewFromInt(60000)}}
			svc := NewHoldingService(repo, prices)

			result, err := svc.Create(context.Background(), 42, tt.req)

			if tt.wantErr {
				requireAppErrorStatus(t, err, tt.wantStatus)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !result.CurrentValue.Equal(decimal.NewFromInt(120000)) {
				t.Fatalf("expected current value 120000, got %v", result.CurrentValue)
			}
			if !result.ProfitLoss.Equal(decimal.NewFromInt(20000)) {
				t.Fatalf("expected profit/loss 20000, got %v", result.ProfitLoss)
			}
		})
	}
}

func TestHoldingService_List(t *testing.T) {
	repo := newFakeHoldingRepository(map[uint]models.Asset{1: btcAsset})
	repo.seed(&models.Holding{UserID: 1, AssetID: 1, Amount: decimal.NewFromInt(1), AvgBuyPrice: decimal.NewFromInt(50000), Currency: "USD"})
	repo.seed(&models.Holding{UserID: 2, AssetID: 1, Amount: decimal.NewFromInt(5), AvgBuyPrice: decimal.NewFromInt(40000), Currency: "USD"})

	prices := &fakePriceService{prices: map[string]decimal.Decimal{"BTC": decimal.NewFromInt(60000)}}
	svc := NewHoldingService(repo, prices)

	result, err := svc.List(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 holding for user 1, got %d", len(result))
	}
	if !result[0].CurrentValue.Equal(decimal.NewFromInt(60000)) {
		t.Fatalf("expected current value 60000, got %v", result[0].CurrentValue)
	}
}

func TestHoldingService_GetUpdateDelete_Ownership(t *testing.T) {
	repo := newFakeHoldingRepository(map[uint]models.Asset{1: btcAsset})
	repo.seed(&models.Holding{UserID: 1, AssetID: 1, Amount: decimal.NewFromInt(1), AvgBuyPrice: decimal.NewFromInt(50000), Currency: "USD"})

	prices := &fakePriceService{prices: map[string]decimal.Decimal{"BTC": decimal.NewFromInt(60000)}}
	svc := NewHoldingService(repo, prices)

	t.Run("get by owner succeeds", func(t *testing.T) {
		if _, err := svc.Get(context.Background(), 1, 1); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("get by non-owner returns 404", func(t *testing.T) {
		_, err := svc.Get(context.Background(), 999, 1)
		requireAppErrorStatus(t, err, http.StatusNotFound)
	})

	t.Run("update by non-owner returns 404", func(t *testing.T) {
		req := dto.UpdateHoldingRequest{Amount: decimal.NewFromInt(2), AvgBuyPrice: decimal.NewFromInt(51000), Currency: "USD"}
		_, err := svc.Update(context.Background(), 999, 1, req)
		requireAppErrorStatus(t, err, http.StatusNotFound)
	})

	t.Run("update by owner succeeds and recomputes valuation", func(t *testing.T) {
		req := dto.UpdateHoldingRequest{Amount: decimal.NewFromInt(2), AvgBuyPrice: decimal.NewFromInt(51000), Currency: "USD"}
		result, err := svc.Update(context.Background(), 1, 1, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.CurrentValue.Equal(decimal.NewFromInt(120000)) {
			t.Fatalf("expected current value 120000, got %v", result.CurrentValue)
		}
	})

	t.Run("delete by non-owner returns 404", func(t *testing.T) {
		err := svc.Delete(context.Background(), 999, 1)
		requireAppErrorStatus(t, err, http.StatusNotFound)
	})

	t.Run("delete by owner succeeds", func(t *testing.T) {
		if err := svc.Delete(context.Background(), 1, 1); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, err := svc.Get(context.Background(), 1, 1)
		requireAppErrorStatus(t, err, http.StatusNotFound)
	})
}
