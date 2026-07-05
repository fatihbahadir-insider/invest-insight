package service

import (
	"context"
	"sync"
	"time"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/priceprovider"
)

const priceCacheTTL = 5 * time.Minute

type cachedPrice struct {
	price     priceprovider.Price
	fetchedAt time.Time
	expiresAt time.Time
}

type PriceService interface {
	GetPrices(ctx context.Context, symbols []string) ([]dto.PriceResponse, error)
}

type priceService struct {
	provider priceprovider.Provider
	ttl      time.Duration
	now      func() time.Time

	mu    sync.RWMutex
	cache map[string]cachedPrice
}

func NewPriceService(provider priceprovider.Provider) PriceService {
	return newPriceService(provider, priceCacheTTL, time.Now)
}

func newPriceService(provider priceprovider.Provider, ttl time.Duration, now func() time.Time) *priceService {
	return &priceService{
		provider: provider,
		ttl:      ttl,
		now:      now,
		cache:    make(map[string]cachedPrice),
	}
}

func (s *priceService) GetPrices(ctx context.Context, symbols []string) ([]dto.PriceResponse, error) {
	now := s.now()

	found := make(map[string]cachedPrice, len(symbols))
	missing := make([]string, 0, len(symbols))

	s.mu.RLock()
	for _, symbol := range symbols {
		if cached, ok := s.cache[symbol]; ok && now.Before(cached.expiresAt) {
			found[symbol] = cached
		} else {
			missing = append(missing, symbol)
		}
	}
	s.mu.RUnlock()

	if len(missing) > 0 {
		fetched, err := s.provider.GetPrices(ctx, missing)
		if err != nil {
			return nil, err
		}

		s.mu.Lock()
		for symbol, price := range fetched {
			entry := cachedPrice{price: price, fetchedAt: now, expiresAt: now.Add(s.ttl)}
			s.cache[symbol] = entry
			found[symbol] = entry
		}
		s.mu.Unlock()
	}

	responses := make([]dto.PriceResponse, 0, len(symbols))
	for _, symbol := range symbols {
		if entry, ok := found[symbol]; ok {
			responses = append(responses, dto.PriceResponse{
				Symbol:    entry.price.Symbol,
				Price:     entry.price.Amount,
				UpdatedAt: entry.fetchedAt,
			})
		}
	}
	return responses, nil
}
