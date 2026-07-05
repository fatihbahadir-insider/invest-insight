package models

import "time"

type Insight struct {
	ID             uint      `gorm:"column:id;primaryKey"`
	AssetID        uint      `gorm:"column:asset_id"`
	Asset          Asset     `gorm:"foreignKey:AssetID"`
	Recommendation string    `gorm:"column:recommendation"`
	Rationale      string    `gorm:"column:rationale"`
	Confidence     int       `gorm:"column:confidence"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Insight) TableName() string {
	return "insights"
}
