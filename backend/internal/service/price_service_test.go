package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"investinsight/backend/internal/priceprovider"
)

type fakeProvider struct {
	calls  int
	prices map[string]decimal.Decimal
	err    error
}

func (f *fakeProvider) GetPrices(_ context.Context, symbols []string) (map[string]priceprovider.Price, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	result := make(map[string]priceprovider.Price, len(symbols))
	for _, symbol := range symbols {
		if amount, ok := f.prices[symbol]; ok {
			result[symbol] = priceprovider.Price{Symbol: symbol, Amount: amount}
		}
	}
	return result, nil
}

func TestPriceService_GetPrices(t *testing.T) {
	t.Run("caches within TTL", func(t *testing.T) {
		provider := &fakeProvider{prices: map[string]decimal.Decimal{"BTC": decimal.NewFromInt(60000)}}
		current := time.Now()
		svc := newPriceService(provider, time.Minute, func() time.Time { return current })

		first, err := svc.GetPrices(context.Background(), []string{"BTC"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(first) != 1 || !first[0].Price.Equal(decimal.NewFromInt(60000)) {
			t.Fatalf("unexpected result: %+v", first)
		}
		if provider.calls != 1 {
			t.Fatalf("expected 1 provider call, got %d", provider.calls)
		}

		second, err := svc.GetPrices(context.Background(), []string{"BTC"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(second) != 1 {
			t.Fatalf("expected 1 result, got %d", len(second))
		}
		if provider.calls != 1 {
			t.Fatalf("expected cache hit (still 1 provider call), got %d", provider.calls)
		}
	})

	t.Run("refetches after TTL expires", func(t *testing.T) {
		provider := &fakeProvider{prices: map[string]decimal.Decimal{"BTC": decimal.NewFromInt(60000)}}
		current := time.Now()
		svc := newPriceService(provider, time.Minute, func() time.Time { return current })

		if _, err := svc.GetPrices(context.Background(), []string{"BTC"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		current = current.Add(2 * time.Minute)

		if _, err := svc.GetPrices(context.Background(), []string{"BTC"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if provider.calls != 2 {
			t.Fatalf("expected 2 provider calls after TTL expiry, got %d", provider.calls)
		}
	})

	t.Run("unknown symbol is omitted, not errored", func(t *testing.T) {
		provider := &fakeProvider{prices: map[string]decimal.Decimal{}}
		svc := newPriceService(provider, time.Minute, time.Now)

		result, err := svc.GetPrices(context.Background(), []string{"NOPE"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != 0 {
			t.Fatalf("expected 0 results, got %d", len(result))
		}
	})

	t.Run("propagates provider error", func(t *testing.T) {
		provider := &fakeProvider{err: errors.New("upstream down")}
		svc := newPriceService(provider, time.Minute, time.Now)

		if _, err := svc.GetPrices(context.Background(), []string{"BTC"}); err == nil {
			t.Fatal("expected error")
		}
	})
}
