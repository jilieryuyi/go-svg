package svg2image

import (
	"math"
	"testing"
)

func TestPatternViewportPercentageSeparatesPositionOriginFromLength(t *testing.T) {
	tests := []struct {
		name string
		raw string
		origin, extent float64
		positional bool
		want float64
	}{
		{name: "x position includes viewport origin", raw: "25%", origin: 12.5, extent: 200, positional: true, want: 62.5},
		{name: "width is relative length from zero", raw: "25%", origin: 12.5, extent: 200, positional: false, want: 50},
		{name: "negative position percentage", raw: "-10%", origin: 12.5, extent: 200, positional: true, want: -7.5},
		{name: "negative length percentage", raw: "-10%", origin: 12.5, extent: 200, positional: false, want: -20},
		{name: "y position uses its own viewport extent", raw: "50%", origin: -4, extent: 80, positional: true, want: 36},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, "userSpaceOnUse", tt.origin, tt.extent, tt.positional)
			if !ok {
				t.Fatal("valid viewport percentage rejected")
			}
			if got != tt.want {
				t.Fatalf("resolved coordinate = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPatternViewportPercentageRejectsInvalidContextAndSyntax(t *testing.T) {
	tests := []struct {
		name string
		raw, units string
		origin, extent float64
		positional bool
	}{
		{name: "object bounding box percentage", raw: "25%", units: "objectBoundingBox", extent: 100},
		{name: "zero viewport extent", raw: "25%", units: "userSpaceOnUse", extent: 0},
		{name: "negative viewport extent", raw: "25%", units: "userSpaceOnUse", extent: -1},
		{name: "non finite origin", raw: "25%", units: "userSpaceOnUse", origin: math.Inf(1), extent: 100, positional: true},
		{name: "non finite extent", raw: "25%", units: "userSpaceOnUse", extent: math.Inf(1)},
		{name: "missing percent number", raw: "%", units: "userSpaceOnUse", extent: 100},
		{name: "repeated percent", raw: "25%%", units: "userSpaceOnUse", extent: 100},
		{name: "unsupported unit", raw: "25em", units: "userSpaceOnUse", extent: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := parsePatternCoordinateInViewport(tt.raw, tt.units, tt.origin, tt.extent, tt.positional); ok {
				t.Fatalf("invalid viewport coordinate accepted as %v", got)
			}
		})
	}
}
