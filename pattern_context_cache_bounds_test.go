package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternContextCacheRejectsBoundsMismatchWithoutDisturbingEntry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "same-key-different-raster-bounds"}
	originalBounds := image.Rect(1, 2, 5, 7)
	originalPixel := color.RGBA{R: 120, G: 60, B: 30, A: 255}

	original, ok := cache.getOrBuild(key, originalBounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 3, originalPixel)
		return nil
	})
	if !ok || original == nil {
		t.Fatal("initial cache entry failed to build")
	}
	if budget.usedPixels != 20 || cache.pixels != 20 {
		t.Fatalf("initial accounting: budget=%d cache=%d, want 20", budget.usedPixels, cache.pixels)
	}

	mismatchedBounds := image.Rect(1, 2, 6, 7)
	if tile, ok := cache.getOrBuild(key, mismatchedBounds, budget, func(*image.RGBA) error {
		t.Fatal("bounds mismatch unexpectedly invoked replacement builder")
		return nil
	}); ok || tile != nil {
		t.Fatalf("same key with incompatible raster bounds returned tile=%v ok=%v", tile, ok)
	}

	if len(cache.entries) != 1 || cache.entries[key].tile != original ||
		cache.entries[key].bounds != originalBounds ||
		cache.pixels != 20 || budget.usedPixels != 20 || len(cache.releases) != 1 {
		t.Fatalf("bounds mismatch disturbed published entry: entries=%d pixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}
	if got := original.RGBAAt(2, 3); got != originalPixel {
		t.Fatalf("published tile changed after bounds mismatch: got %#v want %#v", got, originalPixel)
	}

	reused, ok := cache.getOrBuild(key, originalBounds, budget, func(*image.RGBA) error {
		t.Fatal("exact original bounds should reuse the published tile")
		return nil
	})
	if !ok || reused != original {
		t.Fatalf("original bounds could not reuse preserved entry: tile=%v ok=%v", reused, ok)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("cache close leaked state after bounds mismatch: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}
}


func TestPatternContextCacheRejectsEmptyAndExtremeCoordinateBounds(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	tests := []struct {
		name   string
		bounds image.Rectangle
	}{
		{name: "zero width", bounds: image.Rect(2, 1, 2, 4)},
		{name: "zero height", bounds: image.Rect(1, 3, 4, 3)},
		{name: "negative width", bounds: image.Rect(4, 0, 3, 1)},
		{name: "negative height", bounds: image.Rect(0, 4, 1, 3)},
		{name: "full signed x span", bounds: image.Rect(minInt, 0, maxInt, 1)},
		{name: "full signed y span", bounds: image.Rect(0, minInt, 1, maxInt)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			cache := &patternContextCache{}
			tile, ok := cache.getOrBuild(
				patternContextKey{definitionID: tt.name},
				tt.bounds,
				budget,
				func(*image.RGBA) error {
					t.Fatal("invalid bounds unexpectedly reached tile builder")
					return nil
				},
			)
			if ok || tile != nil {
				t.Fatalf("invalid bounds %v produced tile=%p ok=%t", tt.bounds, tile, ok)
			}
			if len(cache.entries) != 0 || cache.pixels != 0 || len(cache.releases) != 0 || budget.usedPixels != 0 {
				t.Fatalf("invalid bounds changed cache ownership: entries=%d pixels=%d releases=%d reserved=%d",
					len(cache.entries), cache.pixels, len(cache.releases), budget.usedPixels)
			}
		})
	}
}
