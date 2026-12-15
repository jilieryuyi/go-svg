package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestAccumulatePublicationInvalidatesOnlyStalePatternGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}

	oldKey := patternContextKey{
		definitionID: "accumulate-generation-lifecycle",
		background: owner, backgroundGeneration: owner.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate Pattern tile for original Background generation")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	reservedBeforePublication := budget.usedPixels

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulate := budget.background
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(0, 0, color.RGBA{R: 190, G: 80, B: 30, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	newGeneration := owner.generation
	if newGeneration != oldKey.backgroundGeneration+1 {
		t.Fatalf("published Background generation = %d, want %d",
			newGeneration, oldKey.backgroundGeneration+1)
	}

	newKey := patternContextKey{
		definitionID: oldKey.definitionID,
		background: owner, backgroundGeneration: newGeneration,
	}
	newTile, ok := cache.getOrAllocate(newKey, bounds, budget)
	if !ok || newTile == nil {
		t.Fatal("allocate Pattern tile for published Background generation")
	}
	if newTile == oldTile {
		t.Fatal("new Background generation reused the stale Pattern tile")
	}
	if _, exists := cache.entries[oldKey]; exists {
		t.Fatal("old-generation Pattern cache entry survived new-generation lookup")
	}
	if entry, exists := cache.entries[newKey]; !exists || entry.tile != newTile {
		t.Fatal("new-generation Pattern cache entry was not retained")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale Pattern fast path still references the previous Background generation")
	}
	if len(cache.fastPatterns) != 0 {
		t.Fatalf("stale fast-path owner was not removed: %d remain", len(cache.fastPatterns))
	}
	if cache.pixels != 4 || budget.usedPixels != reservedBeforePublication+4 {
		t.Fatalf("generation replacement accounting: cache=%d reserved=%d, want 4/%d",
			cache.pixels, budget.usedPixels, reservedBeforePublication+4)
	}
	if got := owner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 190, G: 80, B: 30, A: 255}) {
		t.Fatalf("published Background pixel = %#v", got)
	}

	// Leaving accumulate must preserve the ancestor frame's current-generation
	// cache tile; only exiting the owning new frame may release it.
	restoreAccumulate()
	if budget.background != owner || owner.generation != newGeneration ||
		cache.entries[newKey].tile != newTile || cache.pixels != 4 {
		t.Fatal("accumulate restore invalidated the still-current ancestor generation")
	}
	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
