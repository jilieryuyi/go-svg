package svg2image

import (
	"math"
	"testing"
)

func TestPatternViewportPercentageUsesViewBoxExtentWithoutAddingOrigin(t *testing.T) {
	tests := []struct {
		name string
		raw string
		extent float64
		want float64
	}{
		{name: "x position percentage", raw: "25%", extent: 200, want: 50},
		{name: "width percentage", raw: "25%", extent: 200, want: 50},
		{name: "negative position percentage", raw: "-10%", extent: 200, want: -20},
		{name: "y percentage uses its own viewport extent", raw: "50%", extent: 80, want: 40},
		{name: "fractional percentage", raw: "12.5%", extent: 16, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePatternCoordinateInViewport(tt.raw, "userSpaceOnUse", tt.extent)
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
		extent float64
	}{
		{name: "object bounding box percentage", raw: "25%", units: "objectBoundingBox", extent: 100},
		{name: "zero viewport extent", raw: "25%", units: "userSpaceOnUse", extent: 0},
		{name: "negative viewport extent", raw: "25%", units: "userSpaceOnUse", extent: -1},
		{name: "non finite extent", raw: "25%", units: "userSpaceOnUse", extent: math.Inf(1)},
		{name: "missing percent number", raw: "%", units: "userSpaceOnUse", extent: 100},
		{name: "repeated percent", raw: "25%%", units: "userSpaceOnUse", extent: 100},
		{name: "unsupported unit", raw: "25em", units: "userSpaceOnUse", extent: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := parsePatternCoordinateInViewport(tt.raw, tt.units, tt.extent); ok {
				t.Fatalf("invalid viewport coordinate accepted as %v", got)
			}
		})
	}
}
