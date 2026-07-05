package service

import (
	"context"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/repository"
)

type AssetService interface {
	List(ctx context.Context, assetType string) ([]dto.AssetResponse, error)
}

type assetService struct {
	assets repository.AssetRepository
}

func NewAssetService(assets repository.AssetRepository) AssetService {
	return &assetService{assets: assets}
}

func (s *assetService) List(ctx context.Context, assetType string) ([]dto.AssetResponse, error) {
	assets, err := s.assets.List(ctx, assetType)
	if err != nil {
		return nil, err
	}

	result := make([]dto.AssetResponse, 0, len(assets))
	for _, a := range assets {
		result = append(result, dto.AssetResponse{
			ID:     a.ID,
			Type:   a.Type,
			Symbol: a.Symbol,
			Name:   a.Name,
			Unit:   a.Unit,
		})
	}
	return result, nil
}
