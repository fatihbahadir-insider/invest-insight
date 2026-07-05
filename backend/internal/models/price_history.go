package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type PriceHistory struct {
	ID         uint            `gorm:"column:id;primaryKey"`
	AssetID    uint            `gorm:"column:asset_id"`
	Asset      Asset           `gorm:"foreignKey:AssetID"`
	Price      decimal.Decimal `gorm:"column:price"`
	RecordedAt time.Time       `gorm:"column:recorded_at"`
}

func (PriceHistory) TableName() string {
	return "price_history"
}
