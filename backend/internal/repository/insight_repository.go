package repository

import (
	"context"

	"gorm.io/gorm"

	"investinsight/backend/internal/models"
)

type InsightRepository interface {
	Create(ctx context.Context, insight *models.Insight) error
	ListByAssetType(ctx context.Context, assetType string) ([]*models.Insight, error)
}

type gormInsightRepository struct {
	db *gorm.DB
}

func NewInsightRepository(db *gorm.DB) InsightRepository {
	return &gormInsightRepository{db: db}
}

func (r *gormInsightRepository) Create(ctx context.Context, insight *models.Insight) error {
	return r.db.WithContext(ctx).Create(insight).Error
}

// ListByAssetType returns the single most recent insight per asset (not
// every historical row) - insights accumulate over time as the background
// refresher inserts new ones, so callers only ever want the latest.
func (r *gormInsightRepository) ListByAssetType(ctx context.Context, assetType string) ([]*models.Insight, error) {
	query := r.db.WithContext(ctx).Joins("Asset")
	if assetType != "" {
		query = query.Where(`"Asset".type = ?`, assetType)
	}

	var all []*models.Insight
	if err := query.Order("insights.created_at DESC").Find(&all).Error; err != nil {
		return nil, err
	}

	seen := make(map[uint]bool, len(all))
	latest := make([]*models.Insight, 0, len(all))
	for _, insight := range all {
		if seen[insight.AssetID] {
			continue
		}
		seen[insight.AssetID] = true
		latest = append(latest, insight)
	}
	return latest, nil
}
