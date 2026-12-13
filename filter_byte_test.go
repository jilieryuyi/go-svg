package svg2image

import (
	"math"
	"testing"
)

func TestFilterByteHandlesNonFiniteAndOutOfRangeValues(t *testing.T) {
	tests := []struct {
		name string
		value float64
		want uint8
	}{
		{name: "nan", value: math.NaN(), want: 0},
		{name: "positive infinity", value: math.Inf(1), want: 255},
		{name: "negative infinity", value: math.Inf(-1), want: 0},
		{name: "negative", value: -12, want: 0},
		{name: "zero", value: 0, want: 0},
		{name: "round down", value: 12.49, want: 12},
		{name: "round up", value: 12.5, want: 13},
		{name: "upper endpoint", value: 255, want: 255},
		{name: "above endpoint", value: 300, want: 255},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterByte(tt.value); got != tt.want {
				t.Fatalf("filterByte(%v) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}
