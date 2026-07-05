package service

import (
	"context"
	"log"
	"time"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/aiprovider"
	"investinsight/backend/internal/models"
	"investinsight/backend/internal/repository"
)

const insightHistoryLimit = 10

type InsightRefresher struct {
	assets    repository.AssetRepository
	history   repository.PriceHistoryRepository
	insights  repository.InsightRepository
	prices    PriceService
	generator aiprovider.InsightGenerator
	interval  time.Duration
}

func NewInsightRefresher(
	assets repository.AssetRepository,
	history repository.PriceHistoryRepository,
	insights repository.InsightRepository,
	prices PriceService,
	generator aiprovider.InsightGenerator,
	interval time.Duration,
) *InsightRefresher {
	return &InsightRefresher{
		assets:    assets,
		history:   history,
		insights:  insights,
		prices:    prices,
		generator: generator,
		interval:  interval,
	}
}

// Start generates fresh AI insights once immediately, then every r.interval,
// until ctx is cancelled. Meant to be launched as `go refresher.Start(ctx)`.
func (r *InsightRefresher) Start(ctx context.Context) {
	r.refreshOnce(ctx)

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.refreshOnce(ctx)
		}
	}
}

func (r *InsightRefresher) refreshOnce(ctx context.Context) {
	assets, err := r.assets.List(ctx, "")
	if err != nil {
		log.Printf("insight refresher: failed to list assets: %v", err)
		return
	}
	if len(assets) == 0 {
		return
	}

	symbols := make([]string, 0, len(assets))
	for _, asset := range assets {
		symbols = append(symbols, asset.Symbol)
	}

	prices, err := r.prices.GetPrices(ctx, symbols)
	if err != nil {
		log.Printf("insight refresher: failed to fetch prices: %v", err)
		return
	}
	priceBySymbol := make(map[string]decimal.Decimal, len(prices))
	for _, p := range prices {
		priceBySymbol[p.Symbol] = p.Price
	}

	for _, asset := range assets {
		r.refreshAsset(ctx, asset, priceBySymbol)
	}
}

func (r *InsightRefresher) refreshAsset(ctx context.Context, asset *models.Asset, priceBySymbol map[string]decimal.Decimal) {
	currentPrice, ok := priceBySymbol[asset.Symbol]
	if !ok {
		return // no current price known for this asset right now, skip this cycle
	}

	history, err := r.history.ListRecent(ctx, asset.ID, insightHistoryLimit)
	if err != nil {
		log.Printf("insight refresher: failed to load history for %s: %v", asset.Symbol, err)
		return
	}

	generated, err := r.generator.Generate(ctx, aiprovider.InsightInput{
		Symbol:       asset.Symbol,
		Name:         asset.Name,
		Type:         asset.Type,
		Unit:         asset.Unit,
		CurrentPrice: currentPrice,
		History:      toOldestFirst(history),
	})
	if err != nil {
		log.Printf("insight refresher: generation failed for %s: %v", asset.Symbol, err)
		return
	}

	insight := &models.Insight{
		AssetID:        asset.ID,
		Recommendation: generated.Recommendation,
		Rationale:      generated.Rationale,
		Confidence:     generated.Confidence,
	}
	if err := r.insights.Create(ctx, insight); err != nil {
		log.Printf("insight refresher: failed to save insight for %s: %v", asset.Symbol, err)
	}
}

// toOldestFirst reverses ListRecent's newest-first order, since the prompt
// reads more naturally as a chronological trend.
func toOldestFirst(history []*models.PriceHistory) []aiprovider.PricePoint {
	points := make([]aiprovider.PricePoint, len(history))
	for i, h := range history {
		points[len(history)-1-i] = aiprovider.PricePoint{Price: h.Price, RecordedAt: h.RecordedAt}
	}
	return points
}
