package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestPatternCachePreservesAncestorWhenBuildFailsAfterNestedFrameTransition(t *testing.T) {
	owner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
	}
	budget := &temporarySurfaceBudget{background: owner}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	ancestorKey := patternContextKey{
		definitionID: "ancestor-frame-survives-nested-failure",
		background: owner, backgroundGeneration: owner.generation,
	}
	ancestorTile, ok := cache.getOrBuild(ancestorKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || ancestorTile == nil {
		t.Fatal("build ancestor-frame tile")
	}
	pattern := &svgPattern{
		lastContextTile: ancestorTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	ancestorPixels := append([]byte(nil), ancestorTile.Pix...)

	nested := &backgroundContext{
		parent: owner, mode: enableBackgroundNew, available: true, generation: 1,
	}
	failedKey := patternContextKey{
		definitionID: "nested-frame-transition-fails",
		background: owner, backgroundGeneration: owner.generation,
	}
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		// The builder enters a nested Background frame before failing.
		budget.background = nested
		return errors.New("nested Filter failed after entering Background scope")
	}); ok || tile != nil {
		t.Fatalf("nested-frame failed build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	// The failed reservation must be released, but the suspended ancestor
	// snapshot remains valid and must not be invalidated as a stale generation.
	if budget.background != nested {
		t.Fatal("build callback did not leave nested Background frame active")
	}
	if len(cache.entries) != 1 || cache.entries[ancestorKey].tile != ancestorTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("nested-frame failure changed ancestor cache/accounting: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != ancestorTile ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner ||
		pattern.lastContextBackgroundGeneration != owner.generation {
		t.Fatal("nested-frame failure cleared the still-valid ancestor fast path")
	}
	if !equalBytes(ancestorTile.Pix, ancestorPixels) {
		t.Fatal("nested-frame failure mutated ancestor tile pixels")
	}

	// Once the nested scope is unwound, the ancestor cache entry remains a
	// hit and does not allocate a replacement tile.
	budget.background = owner
	if tile, ok := cache.getOrBuild(ancestorKey, bounds, budget, nil); !ok || tile != ancestorTile {
		t.Fatal("ancestor tile was not reusable after nested-frame failure unwind")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("ancestor cache hit changed accounting: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
