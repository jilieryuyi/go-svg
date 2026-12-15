package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternContextCacheRejectsSuccessfulBuildAcrossBackgroundGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 32, G: 16, B: 8, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "successful-generation-transition",
		background: frame, backgroundGeneration: frame.generation,
	}

	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("initial Background-generation tile build failed")
	}
	oldPixels := append([]byte(nil), oldTile.Pix...)
	oldGeneration := frame.generation

	contribution := image.NewRGBA(bounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 0, G: 160, B: 40, A: 255})
	if tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		budget.accumulateBackgroundSurface(contribution, 1)
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	}); ok || tile != nil {
		t.Fatalf("build spanning two Background generations was published: tile=%p ok=%t", tile, ok)
	}
	if frame.generation != oldGeneration+1 {
		t.Fatalf("Background generation = %d, want %d", frame.generation, oldGeneration+1)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 160, B: 40, A: 255}) {
		t.Fatalf("accumulated Background pixel = %#v", got)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale cache resources survived successful mixed-generation build: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !equalBytes(oldTile.Pix, oldPixels) {
		t.Fatal("generation invalidation mutated the previously published immutable tile")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry using the current Background generation failed")
	}
	if got := retried.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 160, B: 40, A: 255}) {
		t.Fatalf("retried tile pixel = %#v, want latest accumulated Background", got)
	}
	if retried == oldTile || len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry state: reusedOld=%t entries=%d cache=%d reserved=%d",
			retried == oldTile, len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
}
