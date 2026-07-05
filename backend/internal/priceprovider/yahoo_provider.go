package priceprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shopspring/decimal"
)

// yahooTickers maps our asset symbols to Yahoo Finance's Istanbul (.IS)
// tickers. BIST stocks already trade in TRY, so no conversion is needed.
var yahooTickers = map[string]string{
	"THYAO": "THYAO.IS",
	"GARAN": "GARAN.IS",
	"ASELS": "ASELS.IS",
}

type yahooChartResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				RegularMarketPrice float64 `json:"regularMarketPrice"`
			} `json:"meta"`
		} `json:"result"`
	} `json:"chart"`
}

type yahooProvider struct {
	client *http.Client
}

func newYahooProvider() *yahooProvider {
	return &yahooProvider{client: &http.Client{Timeout: 5 * time.Second}}
}

// GetPrices issues one request per ticker (Yahoo's chart endpoint is
// per-symbol); a failure on one ticker is skipped rather than failing the
// whole batch, same "omit what we can't get" contract as the other providers.
func (p *yahooProvider) GetPrices(ctx context.Context, symbols []string) (map[string]Price, error) {
	result := make(map[string]Price)
	for _, symbol := range symbols {
		ticker, ok := yahooTickers[symbol]
		if !ok {
			continue
		}

		price, err := p.fetchOne(ctx, ticker)
		if err != nil {
			continue
		}
		result[symbol] = Price{Symbol: symbol, Amount: price}
	}
	return result, nil
}

func (p *yahooProvider) fetchOne(ctx context.Context, ticker string) (decimal.Decimal, error) {
	url := "https://query1.finance.yahoo.com/v8/finance/chart/" + ticker
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return decimal.Decimal{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := p.client.Do(req)
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("yahoo: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var parsed yahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return decimal.Decimal{}, fmt.Errorf("yahoo: decode response: %w", err)
	}
	if len(parsed.Chart.Result) == 0 {
		return decimal.Decimal{}, fmt.Errorf("yahoo: no result for %s", ticker)
	}

	return decimal.NewFromFloat(parsed.Chart.Result[0].Meta.RegularMarketPrice), nil
}
