package models

import "time"

type Asset struct {
	ID        uint      `gorm:"column:id;primaryKey"`
	Type      string    `gorm:"column:type"`
	Symbol    string    `gorm:"column:symbol;uniqueIndex"`
	Name      string    `gorm:"column:name"`
	Unit      string    `gorm:"column:unit"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Asset) TableName() string {
	return "assets"
}
