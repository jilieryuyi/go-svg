package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternCacheRejectsBuildWhenActiveBackgroundFrameChanges(t *testing.T) {
	owner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: owner}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "active-frame-changes-during-build",
		background: owner, backgroundGeneration: owner.generation,
	}

	ownerTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || ownerTile == nil {
		t.Fatal("initial owner-frame tile build failed")
	}
	if budget.usedPixels != 4 || cache.pixels != 4 {
		t.Fatalf("initial accounting: reserved=%d cache=%d, want 4/4", budget.usedPixels, cache.pixels)
	}

	// A nested new Background scope becomes active while the owner tile is
	// being built. The completed tile must not be published under the owner
	// key, even if the owner generation itself did not change.
	nested := &backgroundContext{
		parent: owner, mode: enableBackgroundNew, available: true, generation: 1,
	}
	if tile, ok := cache.getOrBuild(patternContextKey{
		definitionID: "nested-build-frame-transition",
		background: owner, backgroundGeneration: owner.generation,
	}, bounds, budget, func(dst *image.RGBA) error {
		budget.background = nested
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	}); ok || tile != nil {
		t.Fatalf("cross-frame build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	if budget.background != nested {
		t.Fatal("build callback did not leave the nested Background frame active")
	}
	if len(cache.entries) != 1 || cache.entries[key].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("cross-frame build changed owner cache: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Once the nested scope exits, the exact owner key remains reusable and
	// no second tile allocation is needed.
	budget.background = owner
	if tile, ok := cache.getOrBuild(key, bounds, budget, nil); !ok || tile != ownerTile {
		t.Fatal("owner tile was not reusable after nested Background scope exit")
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}
