package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Holding struct {
	ID          uint            `gorm:"column:id;primaryKey"`
	UserID      uint            `gorm:"column:user_id"`
	AssetID     uint            `gorm:"column:asset_id"`
	Asset       Asset           `gorm:"foreignKey:AssetID"`
	Amount      decimal.Decimal `gorm:"column:amount"`
	AvgBuyPrice decimal.Decimal `gorm:"column:avg_buy_price"`
	Currency    string          `gorm:"column:currency"`
	CreatedAt   time.Time       `gorm:"column:created_at"`
	UpdatedAt   time.Time       `gorm:"column:updated_at"`
}

func (Holding) TableName() string {
	return "holdings"
}
