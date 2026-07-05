package service

import (
	"context"
	"errors"
	"testing"

	"investinsight/backend/internal/models"
)

type fakeAssetRepository struct {
	assets []*models.Asset
	err    error
}

func (f *fakeAssetRepository) List(_ context.Context, assetType string) ([]*models.Asset, error) {
	if f.err != nil {
		return nil, f.err
	}
	if assetType == "" {
		return f.assets, nil
	}
	var filtered []*models.Asset
	for _, a := range f.assets {
		if a.Type == assetType {
			filtered = append(filtered, a)
		}
	}
	return filtered, nil
}

func TestAssetService_List(t *testing.T) {
	repo := &fakeAssetRepository{
		assets: []*models.Asset{
			{ID: 1, Type: "crypto", Symbol: "BTC", Name: "Bitcoin", Unit: "piece"},
			{ID: 2, Type: "gold", Symbol: "GRAM_GOLD", Name: "Gram Gold", Unit: "gram"},
		},
	}
	svc := NewAssetService(repo)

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

	t.Run("propagates repository error", func(t *testing.T) {
		errRepo := &fakeAssetRepository{err: errors.New("db down")}
		errSvc := NewAssetService(errRepo)
		if _, err := errSvc.List(context.Background(), ""); err == nil {
			t.Fatal("expected error")
		}
	})
}
