package repository

import (
	"context"

	"gorm.io/gorm"

	"investinsight/backend/internal/models"
)

type PriceHistoryRepository interface {
	Create(ctx context.Context, entry *models.PriceHistory) error
	ListRecent(ctx context.Context, assetID uint, limit int) ([]*models.PriceHistory, error)
}

type gormPriceHistoryRepository struct {
	db *gorm.DB
}

func NewPriceHistoryRepository(db *gorm.DB) PriceHistoryRepository {
	return &gormPriceHistoryRepository{db: db}
}

func (r *gormPriceHistoryRepository) Create(ctx context.Context, entry *models.PriceHistory) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *gormPriceHistoryRepository) ListRecent(ctx context.Context, assetID uint, limit int) ([]*models.PriceHistory, error) {
	var entries []*models.PriceHistory
	err := r.db.WithContext(ctx).
		Where("asset_id = ?", assetID).
		Order("recorded_at DESC").
		Limit(limit).
		Find(&entries).Error
	if err != nil {
		return nil, err
	}
	return entries, nil
}
