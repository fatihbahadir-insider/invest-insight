package priceprovider

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestParseTurkishDecimal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    decimal.Decimal
		wantErr bool
	}{
		{name: "thousands and decimal separators", input: "6.276,76", want: decimal.RequireFromString("6276.76")},
		{name: "no thousands separator", input: "93,88", want: decimal.RequireFromString("93.88")},
		{name: "large value with multiple thousands groups", input: "203.619,52", want: decimal.RequireFromString("203619.52")},
		{name: "invalid input", input: "not-a-number", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTurkishDecimal(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !got.Equal(tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
