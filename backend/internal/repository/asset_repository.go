package repository

import (
	"context"

	"gorm.io/gorm"

	"investinsight/backend/internal/models"
)

type AssetRepository interface {
	List(ctx context.Context, assetType string) ([]*models.Asset, error)
}

type gormAssetRepository struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) AssetRepository {
	return &gormAssetRepository{db: db}
}

func (r *gormAssetRepository) List(ctx context.Context, assetType string) ([]*models.Asset, error) {
	query := r.db.WithContext(ctx)
	if assetType != "" {
		query = query.Where("type = ?", assetType)
	}

	var assets []*models.Asset
	if err := query.Order("symbol").Find(&assets).Error; err != nil {
		return nil, err
	}
	return assets, nil
}
