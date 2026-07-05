package service

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/models"
)

func TestToOldestFirst(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		got := toOldestFirst(nil)
		if len(got) != 0 {
			t.Fatalf("expected empty slice, got %d entries", len(got))
		}
	})

	t.Run("reverses newest-first into oldest-first", func(t *testing.T) {
		newest := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
		middle := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
		oldest := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

		// ListRecent returns newest-first.
		input := []*models.PriceHistory{
			{Price: decimal.NewFromInt(3), RecordedAt: newest},
			{Price: decimal.NewFromInt(2), RecordedAt: middle},
			{Price: decimal.NewFromInt(1), RecordedAt: oldest},
		}

		got := toOldestFirst(input)

		if len(got) != 3 {
			t.Fatalf("expected 3 entries, got %d", len(got))
		}
		if !got[0].RecordedAt.Equal(oldest) || !got[1].RecordedAt.Equal(middle) || !got[2].RecordedAt.Equal(newest) {
			t.Fatalf("expected oldest-first order, got %+v", got)
		}
	})
}
