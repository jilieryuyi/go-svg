package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternContextCacheCloseIsIdempotentAndReusable(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	firstKey := patternContextKey{definitionID: "first-cache-generation"}
	secondKey := patternContextKey{definitionID: "second-cache-generation"}
	bounds := image.Rect(0, 0, 3, 2)

	firstPixel := color.RGBA{R: 210, A: 255}
	first, ok := cache.getOrBuild(firstKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(1, 1, firstPixel)
		return nil
	})
	if !ok || first == nil {
		t.Fatal("initial cache generation failed to build")
	}
	if budget.usedPixels != 6 || cache.pixels != 6 || len(cache.releases) != 1 {
		t.Fatalf("initial accounting: budget=%d cache=%d releases=%d; want 6/6/1",
			budget.usedPixels, cache.pixels, len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.releases) != 0 ||
		cache.buildingDefinitions != nil {
		t.Fatalf("first close retained cache state: budget=%d cache=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}

	// Repeated close must not invoke any old reservation release twice.
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated close changed released pixel budget to %d", budget.usedPixels)
	}

	secondPixel := color.RGBA{G: 190, A: 255}
	second, ok := cache.getOrBuild(secondKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 0, secondPixel)
		return nil
	})
	if !ok || second == nil || second == first {
		t.Fatalf("same cache object did not start an independent generation: tile=%p ok=%v", second, ok)
	}
	if got := second.RGBAAt(2, 0); got != secondPixel {
		t.Fatalf("reused cache content = %#v, want %#v", got, secondPixel)
	}
	if budget.usedPixels != 6 || cache.pixels != 6 ||
		len(cache.entries) != 1 || len(cache.releases) != 1 {
		t.Fatalf("reused generation accounting: budget=%d cache=%d entries=%d releases=%d; want 6/6/1/1",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("final close leaked reused generation: budget=%d cache=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}
}
