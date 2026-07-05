package service

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/models"
)

var goldAsset = models.Asset{ID: 2, Type: "gold", Symbol: "GRAM_GOLD", Name: "Gram Gold", Unit: "gram"}

func TestPortfolioService_Summary(t *testing.T) {
	t.Run("empty portfolio is all zeros", func(t *testing.T) {
		repo := newFakeHoldingRepository(map[uint]models.Asset{})
		prices := &fakePriceService{prices: map[string]decimal.Decimal{}}
		svc := NewPortfolioService(repo, prices)

		summary, err := svc.Summary(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !summary.TotalCost.IsZero() || !summary.TotalValue.IsZero() {
			t.Fatalf("expected zero totals, got cost=%v value=%v", summary.TotalCost, summary.TotalValue)
		}
		if len(summary.ByType) != 0 {
			t.Fatalf("expected no type breakdown, got %d entries", len(summary.ByType))
		}
	})

	t.Run("aggregates across asset types", func(t *testing.T) {
		repo := newFakeHoldingRepository(map[uint]models.Asset{1: btcAsset, 2: goldAsset})
		repo.seed(&models.Holding{UserID: 1, AssetID: 1, Amount: decimal.NewFromInt(2), AvgBuyPrice: decimal.NewFromInt(50000), Currency: "USD"})
		repo.seed(&models.Holding{UserID: 1, AssetID: 2, Amount: decimal.NewFromInt(10), AvgBuyPrice: decimal.NewFromInt(2500), Currency: "USD"})
		repo.seed(&models.Holding{UserID: 2, AssetID: 1, Amount: decimal.NewFromInt(100), AvgBuyPrice: decimal.NewFromInt(1), Currency: "USD"}) // other user, must be excluded

		prices := &fakePriceService{prices: map[string]decimal.Decimal{
			"BTC":       decimal.NewFromInt(60000),
			"GRAM_GOLD": decimal.NewFromInt(2650),
		}}
		svc := NewPortfolioService(repo, prices)

		summary, err := svc.Summary(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		wantCost := decimal.NewFromInt(2 * 50000).Add(decimal.NewFromInt(10 * 2500))
		wantValue := decimal.NewFromInt(2 * 60000).Add(decimal.NewFromInt(10 * 2650))
		if !summary.TotalCost.Equal(wantCost) {
			t.Fatalf("expected total cost %v, got %v", wantCost, summary.TotalCost)
		}
		if !summary.TotalValue.Equal(wantValue) {
			t.Fatalf("expected total value %v, got %v", wantValue, summary.TotalValue)
		}
		if len(summary.ByType) != 2 {
			t.Fatalf("expected 2 type entries, got %d", len(summary.ByType))
		}
	})

	t.Run("missing price contributes zero value but cost is still counted", func(t *testing.T) {
		repo := newFakeHoldingRepository(map[uint]models.Asset{1: btcAsset})
		repo.seed(&models.Holding{UserID: 1, AssetID: 1, Amount: decimal.NewFromInt(3), AvgBuyPrice: decimal.NewFromInt(50000), Currency: "USD"})

		prices := &fakePriceService{prices: map[string]decimal.Decimal{}} // no price for BTC
		svc := NewPortfolioService(repo, prices)

		summary, err := svc.Summary(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !summary.TotalCost.Equal(decimal.NewFromInt(150000)) {
			t.Fatalf("expected total cost 150000, got %v", summary.TotalCost)
		}
		if !summary.TotalValue.IsZero() {
			t.Fatalf("expected total value 0 (no price known), got %v", summary.TotalValue)
		}
	})
}
