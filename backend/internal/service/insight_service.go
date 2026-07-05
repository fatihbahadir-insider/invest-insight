package service

import (
	"context"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/repository"
)

type InsightService interface {
	List(ctx context.Context, assetType string) ([]dto.InsightResponse, error)
}

type insightService struct {
	insights repository.InsightRepository
}

func NewInsightService(insights repository.InsightRepository) InsightService {
	return &insightService{insights: insights}
}

func (s *insightService) List(ctx context.Context, assetType string) ([]dto.InsightResponse, error) {
	insights, err := s.insights.ListByAssetType(ctx, assetType)
	if err != nil {
		return nil, err
	}

	result := make([]dto.InsightResponse, 0, len(insights))
	for _, i := range insights {
		result = append(result, dto.InsightResponse{
			ID:             i.ID,
			AssetID:        i.AssetID,
			AssetSymbol:    i.Asset.Symbol,
			AssetName:      i.Asset.Name,
			Recommendation: i.Recommendation,
			Rationale:      i.Rationale,
			Confidence:     i.Confidence,
			CreatedAt:      i.CreatedAt,
		})
	}
	return result, nil
}
