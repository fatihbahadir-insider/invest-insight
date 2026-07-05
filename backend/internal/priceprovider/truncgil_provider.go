package priceprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// truncgilKeys maps our asset symbols to truncgil.com's TRY-denominated keys.
var truncgilKeys = map[string]string{
	"GRAM_GOLD":   "gram-altin",
	"GRAM_SILVER": "gumus",
}

type truncgilQuote struct {
	Alis  string `json:"Alış"`
	Satis string `json:"Satış"`
}

type truncgilProvider struct {
	client *http.Client
}

func newTruncgilProvider() *truncgilProvider {
	return &truncgilProvider{client: &http.Client{Timeout: 5 * time.Second}}
}

func (p *truncgilProvider) GetPrices(ctx context.Context, symbols []string) (map[string]Price, error) {
	wanted := make(map[string]string, len(symbols)) // truncgil key -> our symbol
	for _, symbol := range symbols {
		if key, ok := truncgilKeys[symbol]; ok {
			wanted[key] = symbol
		}
	}
	if len(wanted) == 0 {
		return map[string]Price{}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://finans.truncgil.com/today.json", nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("truncgil: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Decode into RawMessage first: the response also has non-quote fields
	// (e.g. "Update_Date" is a bare string), which would break a direct
	// map[string]truncgilQuote decode.
	var parsed map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("truncgil: decode response: %w", err)
	}

	result := make(map[string]Price, len(wanted))
	for key, symbol := range wanted {
		raw, ok := parsed[key]
		if !ok {
			continue
		}

		var quote truncgilQuote
		if err := json.Unmarshal(raw, &quote); err != nil {
			continue
		}

		buy, errBuy := parseTurkishDecimal(quote.Alis)
		sell, errSell := parseTurkishDecimal(quote.Satis)
		if errBuy != nil || errSell != nil {
			continue
		}

		mid := buy.Add(sell).Div(decimal.NewFromInt(2))
		result[symbol] = Price{Symbol: symbol, Amount: mid}
	}
	return result, nil
}

// parseTurkishDecimal converts a Turkish-locale formatted number, e.g.
// "6.276,76" (dot thousands separator, comma decimal separator), into a
// decimal.Decimal equivalent to "6276.76".
func parseTurkishDecimal(s string) (decimal.Decimal, error) {
	normalized := strings.ReplaceAll(s, ".", "")
	normalized = strings.ReplaceAll(normalized, ",", ".")
	return decimal.NewFromString(normalized)
}
