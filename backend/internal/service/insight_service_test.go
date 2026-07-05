package service

import (
	"context"
	"errors"
	"testing"

	"investinsight/backend/internal/models"
)

type fakeInsightRepository struct {
	insights []*models.Insight
	err      error
}

func (f *fakeInsightRepository) Create(_ context.Context, insight *models.Insight) error {
	if f.err != nil {
		return f.err
	}
	f.insights = append(f.insights, insight)
	return nil
}

func (f *fakeInsightRepository) ListByAssetType(_ context.Context, assetType string) ([]*models.Insight, error) {
	if f.err != nil {
		return nil, f.err
	}
	if assetType == "" {
		return f.insights, nil
	}
	var filtered []*models.Insight
	for _, i := range f.insights {
		if i.Asset.Type == assetType {
			filtered = append(filtered, i)
		}
	}
	return filtered, nil
}

func TestInsightService_List(t *testing.T) {
	repo := &fakeInsightRepository{
		insights: []*models.Insight{
			{
				ID:             1,
				AssetID:        1,
				Asset:          models.Asset{ID: 1, Type: "crypto", Symbol: "BTC", Name: "Bitcoin"},
				Recommendation: "buy",
				Rationale:      "bullish",
				Confidence:     72,
			},
			{
				ID:             2,
				AssetID:        2,
				Asset:          models.Asset{ID: 2, Type: "gold", Symbol: "GRAM_GOLD", Name: "Gram Gold"},
				Recommendation: "hold",
				Rationale:      "steady",
				Confidence:     50,
			},
		},
	}
	svc := NewInsightService(repo)

	tests := []struct {
		name      string
		assetType string
		wantLen   int
	}{
		{name: "all", assetType: "", wantLen: 2},
		{name: "filtered by type", assetType: "crypto", wantLen: 1},
		{name: "no match", assetType: "stock", wantLen: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.List(context.Background(), tt.assetType)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result) != tt.wantLen {
				t.Fatalf("expected %d results, got %d", tt.wantLen, len(result))
			}
		})
	}

	t.Run("flattens asset fields onto the insight", func(t *testing.T) {
		result, err := svc.List(context.Background(), "crypto")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result[0].AssetSymbol != "BTC" || result[0].AssetName != "Bitcoin" || result[0].Recommendation != "buy" {
			t.Fatalf("unexpected mapping: %+v", result[0])
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		errRepo := &fakeInsightRepository{err: errors.New("db down")}
		errSvc := NewInsightService(errRepo)
		if _, err := errSvc.List(context.Background(), ""); err == nil {
			t.Fatal("expected error")
		}
	})
}
