package aiprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type PricePoint struct {
	Price      decimal.Decimal
	RecordedAt time.Time
}

type InsightInput struct {
	Symbol       string
	Name         string
	Type         string
	Unit         string
	CurrentPrice decimal.Decimal
	History []PricePoint
}

type GeneratedInsight struct {
	Recommendation string
	Rationale      string
	Confidence     int
}

type InsightGenerator interface {
	Generate(ctx context.Context, input InsightInput) (*GeneratedInsight, error)
}

type geminiProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGeminiProvider(apiKey, model string) InsightGenerator {
	return &geminiProvider{apiKey: apiKey, model: model, client: &http.Client{Timeout: 20 * time.Second}}
}

type geminiRequest struct {
	Contents         []geminiContent        `json:"contents"`
	GenerationConfig geminiGenerationConfig `json:"generationConfig"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerationConfig struct {
	ResponseMimeType string       `json:"responseMimeType"`
	ResponseSchema   geminiSchema `json:"responseSchema"`
}

type geminiSchema struct {
	Type       string                  `json:"type"`
	Properties map[string]geminiSchema `json:"properties,omitempty"`
	Enum       []string                `json:"enum,omitempty"`
	Required   []string                `json:"required,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

type generatedInsightJSON struct {
	Recommendation string `json:"recommendation"`
	Rationale      string `json:"rationale"`
	Confidence     int    `json:"confidence"`
}

func (p *geminiProvider) Generate(ctx context.Context, input InsightInput) (*GeneratedInsight, error) {
	payload, err := json.Marshal(geminiRequest{
		Contents: []geminiContent{{Parts: []geminiPart{{Text: buildPrompt(input)}}}},
		GenerationConfig: geminiGenerationConfig{
			ResponseMimeType: "application/json",
			ResponseSchema: geminiSchema{
				Type: "OBJECT",
				Properties: map[string]geminiSchema{
					"recommendation": {Type: "STRING", Enum: []string{"buy", "hold", "sell"}},
					"rationale":      {Type: "STRING"},
					"confidence":     {Type: "INTEGER"},
				},
				Required: []string{"recommendation", "rationale", "confidence"},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: marshal request: %w", err)
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", p.model, p.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini: request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gemini: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var parsed geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("gemini: decode response: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("gemini: empty response")
	}

	var result generatedInsightJSON
	if err := json.Unmarshal([]byte(parsed.Candidates[0].Content.Parts[0].Text), &result); err != nil {
		return nil, fmt.Errorf("gemini: parse model output: %w", err)
	}

	if result.Recommendation != "buy" && result.Recommendation != "hold" && result.Recommendation != "sell" {
		return nil, fmt.Errorf("gemini: invalid recommendation %q", result.Recommendation)
	}
	if result.Confidence < 0 || result.Confidence > 100 {
		return nil, fmt.Errorf("gemini: confidence out of range: %d", result.Confidence)
	}

	return &GeneratedInsight{
		Recommendation: result.Recommendation,
		Rationale:      result.Rationale,
		Confidence:     result.Confidence,
	}, nil
}

func buildPrompt(input InsightInput) string {
	var sb strings.Builder
	sb.WriteString("You are a financial analysis assistant for a personal portfolio tracker demo app. ")
	sb.WriteString("This is NOT real financial advice, just a demo feature.\n")
	fmt.Fprintf(&sb,
		"Give a short buy/hold/sell recommendation for %s (%s), an asset of type %q priced in Turkish Lira (TRY) per %s.\n",
		input.Name, input.Symbol, input.Type, input.Unit,
	)
	fmt.Fprintf(&sb, "Current price: %s TRY.\n", input.CurrentPrice.StringFixed(2))

	if len(input.History) == 0 {
		sb.WriteString("No historical price data is available yet.\n")
	} else {
		sb.WriteString("Recent price history (oldest first):\n")
		for _, point := range input.History {
			fmt.Fprintf(&sb, "- %s: %s TRY\n", point.RecordedAt.Format("2006-01-02 15:04"), point.Price.StringFixed(2))
		}
	}

	sb.WriteString("Respond with a recommendation of exactly \"buy\", \"hold\", or \"sell\", a one or two sentence rationale, and a confidence score from 0 to 100.")
	return sb.String()
}
