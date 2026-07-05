package dto

type AssetResponse struct {
	ID     uint   `json:"id"`
	Type   string `json:"type"`
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	Unit   string `json:"unit"`
}
