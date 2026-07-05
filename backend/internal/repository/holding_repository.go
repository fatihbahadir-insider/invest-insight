package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"investinsight/backend/internal/models"
)

var ErrHoldingNotFound = errors.New("holding not found")

type HoldingRepository interface {
	Create(ctx context.Context, holding *models.Holding) error
	ListByUser(ctx context.Context, userID uint) ([]*models.Holding, error)
	FindByIDAndUser(ctx context.Context, id, userID uint) (*models.Holding, error)
	Update(ctx context.Context, holding *models.Holding) error
	Delete(ctx context.Context, id, userID uint) error
}

type gormHoldingRepository struct {
	db *gorm.DB
}

func NewHoldingRepository(db *gorm.DB) HoldingRepository {
	return &gormHoldingRepository{db: db}
}

func (r *gormHoldingRepository) Create(ctx context.Context, holding *models.Holding) error {
	if err := r.db.WithContext(ctx).Create(holding).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Joins("Asset").First(holding, "holdings.id = ?", holding.ID).Error
}

func (r *gormHoldingRepository) ListByUser(ctx context.Context, userID uint) ([]*models.Holding, error) {
	var holdings []*models.Holding
	err := r.db.WithContext(ctx).
		Joins("Asset").
		Where("holdings.user_id = ?", userID).
		Order("holdings.created_at DESC").
		Find(&holdings).Error
	if err != nil {
		return nil, err
	}
	return holdings, nil
}

func (r *gormHoldingRepository) FindByIDAndUser(ctx context.Context, id, userID uint) (*models.Holding, error) {
	var holding models.Holding
	err := r.db.WithContext(ctx).
		Joins("Asset").
		Where("holdings.id = ? AND holdings.user_id = ?", id, userID).
		First(&holding).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrHoldingNotFound
		}
		return nil, err
	}
	return &holding, nil
}

func (r *gormHoldingRepository) Update(ctx context.Context, holding *models.Holding) error {
	return r.db.WithContext(ctx).Model(holding).
		Select("Amount", "AvgBuyPrice", "Currency", "UpdatedAt").
		Updates(holding).Error
}

func (r *gormHoldingRepository) Delete(ctx context.Context, id, userID uint) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.Holding{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrHoldingNotFound
	}
	return nil
}
