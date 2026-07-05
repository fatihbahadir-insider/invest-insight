package priceprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shopspring/decimal"
)

// btcturkPairs maps our asset symbols to BTCTurk's TRY pair names. BTCTurk is
// a Turkish exchange, so its quotes are natively in TRY (no FX conversion).
var btcturkPairs = map[string]string{
	"BTC": "BTCTRY",
	"ETH": "ETHTRY",
}

type btcturkTickerResponse struct {
	Data []struct {
		Pair string  `json:"pair"`
		Last float64 `json:"last"`
	} `json:"data"`
}

type btcturkProvider struct {
	client *http.Client
}

func newBTCTurkProvider() *btcturkProvider {
	return &btcturkProvider{client: &http.Client{Timeout: 5 * time.Second}}
}

// GetPrices fetches the full BTCTurk ticker in one call and filters it down
// to the symbols this provider recognizes; unknown symbols are omitted.
func (p *btcturkProvider) GetPrices(ctx context.Context, symbols []string) (map[string]Price, error) {
	wanted := make(map[string]string, len(symbols)) // BTCTurk pair -> our symbol
	for _, symbol := range symbols {
		if pair, ok := btcturkPairs[symbol]; ok {
			wanted[pair] = symbol
		}
	}
	if len(wanted) == 0 {
		return map[string]Price{}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.btcturk.com/api/v2/ticker", nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("btcturk: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var parsed btcturkTickerResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("btcturk: decode response: %w", err)
	}

	result := make(map[string]Price, len(wanted))
	for _, entry := range parsed.Data {
		if symbol, ok := wanted[entry.Pair]; ok {
			result[symbol] = Price{Symbol: symbol, Amount: decimal.NewFromFloat(entry.Last)}
		}
	}
	return result, nil
}
