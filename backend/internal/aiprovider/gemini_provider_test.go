package aiprovider

import (
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestBuildPrompt(t *testing.T) {
	t.Run("no history", func(t *testing.T) {
		prompt := buildPrompt(InsightInput{
			Symbol:       "BTC",
			Name:         "Bitcoin",
			Type:         "crypto",
			Unit:         "piece",
			CurrentPrice: decimal.NewFromInt(60000),
		})
		if !strings.Contains(prompt, "No historical price data is available yet.") {
			t.Fatalf("expected no-history note in prompt, got: %s", prompt)
		}
		if !strings.Contains(prompt, "BTC") || !strings.Contains(prompt, "60000.00") {
			t.Fatalf("expected symbol and current price in prompt, got: %s", prompt)
		}
	})

	t.Run("with history", func(t *testing.T) {
		prompt := buildPrompt(InsightInput{
			Symbol:       "BTC",
			Name:         "Bitcoin",
			Type:         "crypto",
			Unit:         "piece",
			CurrentPrice: decimal.NewFromInt(60000),
			History: []PricePoint{
				{Price: decimal.NewFromInt(58000), RecordedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)},
				{Price: decimal.NewFromInt(59000), RecordedAt: time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)},
			},
		})
		if !strings.Contains(prompt, "Recent price history") {
			t.Fatalf("expected history section in prompt, got: %s", prompt)
		}
		if !strings.Contains(prompt, "58000.00") || !strings.Contains(prompt, "59000.00") {
			t.Fatalf("expected both history points in prompt, got: %s", prompt)
		}
	})
}
