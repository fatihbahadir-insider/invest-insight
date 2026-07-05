package service

import (
	"context"
	"log"
	"time"

	"investinsight/backend/internal/models"
	"investinsight/backend/internal/repository"
)

type PriceHistoryRecorder struct {
	assets   repository.AssetRepository
	history  repository.PriceHistoryRepository
	prices   PriceService
	interval time.Duration
}

func NewPriceHistoryRecorder(
	assets repository.AssetRepository,
	history repository.PriceHistoryRepository,
	prices PriceService,
	interval time.Duration,
) *PriceHistoryRecorder {
	return &PriceHistoryRecorder{assets: assets, history: history, prices: prices, interval: interval}
}

// Start records a price snapshot immediately (so there's at least one data
// point per run of this app), then every r.interval, until ctx is cancelled.
// Meant to be launched as `go recorder.Start(ctx)`.
func (r *PriceHistoryRecorder) Start(ctx context.Context) {
	r.recordOnce(ctx)

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.recordOnce(ctx)
		}
	}
}

func (r *PriceHistoryRecorder) recordOnce(ctx context.Context) {
	assets, err := r.assets.List(ctx, "")
	if err != nil {
		log.Printf("price history recorder: failed to list assets: %v", err)
		return
	}
	if len(assets) == 0 {
		return
	}

	symbols := make([]string, 0, len(assets))
	bySymbol := make(map[string]*models.Asset, len(assets))
	for _, asset := range assets {
		symbols = append(symbols, asset.Symbol)
		bySymbol[asset.Symbol] = asset
	}

	prices, err := r.prices.GetPrices(ctx, symbols)
	if err != nil {
		log.Printf("price history recorder: failed to fetch prices: %v", err)
		return
	}

	now := time.Now()
	for _, price := range prices {
		asset, ok := bySymbol[price.Symbol]
		if !ok {
			continue
		}
		entry := &models.PriceHistory{AssetID: asset.ID, Price: price.Price, RecordedAt: now}
		if err := r.history.Create(ctx, entry); err != nil {
			log.Printf("price history recorder: failed to record %s: %v", price.Symbol, err)
		}
	}
}
