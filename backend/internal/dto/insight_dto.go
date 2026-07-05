package dto

import "time"

type InsightResponse struct {
	ID             uint      `json:"id"`
	AssetID        uint      `json:"assetId"`
	AssetSymbol    string    `json:"assetSymbol"`
	AssetName      string    `json:"assetName"`
	Recommendation string    `json:"recommendation"`
	Rationale      string    `json:"rationale"`
	Confidence     int       `json:"confidence"`
	CreatedAt      time.Time `json:"createdAt"`
}
