package priceprovider

import (
	"context"
	"maps"
	"sync"
)

// liveProvider fans the same symbol list out to each TRY-native source
// concurrently; each source silently ignores symbols it doesn't recognize,
// so no pre-partitioning by asset type is needed here.
type liveProvider struct {
	sources []Provider
}

func NewLiveProvider() Provider {
	return &liveProvider{
		sources: []Provider{
			newBTCTurkProvider(),
			newTruncgilProvider(),
			newYahooProvider(),
		},
	}
}

func (p *liveProvider) GetPrices(ctx context.Context, symbols []string) (map[string]Price, error) {
	results := make([]map[string]Price, len(p.sources))

	var wg sync.WaitGroup
	for i, source := range p.sources {
		wg.Add(1)
		go func(i int, source Provider) {
			defer wg.Done()
			// A single source failing (network blip, rate limit) shouldn't
			// take down prices from the other two - just contributes nothing.
			if prices, err := source.GetPrices(ctx, symbols); err == nil {
				results[i] = prices
			}
		}(i, source)
	}
	wg.Wait()

	merged := make(map[string]Price)
	for _, prices := range results {
		maps.Copy(merged, prices)
	}
	return merged, nil
}
