package svg2image

import (
	"image"
	"math"
	"testing"
)

func TestPatternContextTileBoundsValidatesRasterDimensions(t *testing.T) {
	tests := []struct {
		name          string
		width, height float64
		scaleX, scaleY float64
		want          image.Rectangle
		ok            bool
	}{
		{
			name: "fractional dimensions round outward",
			width: 3.1, height: 2.01, scaleX: 2, scaleY: 1.5,
			want: image.Rect(0, 0, 7, 4), ok: true,
		},
		{
			name: "exact aggregate pixel limit",
			width: maxPatternContextCachePixels, height: 1, scaleX: 1, scaleY: 1,
			want: image.Rect(0, 0, maxPatternContextCachePixels, 1), ok: true,
		},
		{name: "aggregate pixel overflow", width: maxPatternContextCachePixels, height: 2, scaleX: 1, scaleY: 1},
		{name: "multiplication overflow", width: math.MaxFloat64, height: 1, scaleX: 2, scaleY: 1},
		{name: "infinite width", width: math.Inf(1), height: 1, scaleX: 1, scaleY: 1},
		{name: "NaN scale", width: 4, height: 4, scaleX: math.NaN(), scaleY: 1},
		{name: "zero width", width: 0, height: 4, scaleX: 1, scaleY: 1},
		{name: "negative scale", width: 4, height: 4, scaleX: -1, scaleY: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternContextTileBounds(tt.width, tt.height, tt.scaleX, tt.scaleY)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("patternContextTileBounds(%g, %g, %g, %g) = %v, %v; want %v, %v",
					tt.width, tt.height, tt.scaleX, tt.scaleY, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestContextualPatternRejectsOverflowingRasterBeforeCacheAllocation(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: math.MaxFloat64, height: 4, scaleX: 2, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "overflowing-raster",
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("overflowing contextual Pattern raster unexpectedly produced a tile")
	}
	if budget.patternContexts == nil {
		t.Fatal("render cache should be initialized for the attempted contextual build")
	}
	if len(budget.patternContexts.entries) != 0 || budget.patternContexts.pixels != 0 ||
		budget.usedPixels != 0 || len(budget.patternContexts.releases) != 0 {
		t.Fatalf("invalid raster dimensions reached cache allocation: entries=%d cachePixels=%d budget=%d releases=%d",
			len(budget.patternContexts.entries), budget.patternContexts.pixels,
			budget.usedPixels, len(budget.patternContexts.releases))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing rejected raster cache retained %d pixels", budget.usedPixels)
	}
}
