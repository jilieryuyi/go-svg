package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestNestedSnapshotAllocationFailurePreservesPublishedAccumulateGenerationForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("Pattern cache was not initialized")
	}
	ownerKey := patternContextKey{definitionID: "owner-generation", background: owner, backgroundGeneration: owner.generation}
	ownerTile, ok := cache.getOrAllocate(ownerKey, bounds, budget)
	if !ok || ownerTile == nil {
		t.Fatal("allocate owner Pattern tile")
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	initialGeneration := outer.generation
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 1, color.RGBA{R: 180, G: 70, B: 20, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	if outer.generation != initialGeneration+1 {
		t.Fatalf("published generation = %d, want %d", outer.generation, initialGeneration+1)
	}
	publishedGeneration := outer.generation
	if got := outer.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) {
		t.Fatalf("published outer pixel = %#v", got)
	}

	publishedKey := patternContextKey{definitionID: "outer-published-generation", background: outer, backgroundGeneration: publishedGeneration}
	publishedTile, ok := cache.getOrAllocate(publishedKey, bounds, budget)
	if !ok || publishedTile == nil {
		t.Fatal("allocate Pattern tile for published generation")
	}
	ownedPixels, cachePixels := budget.usedPixels, cache.pixels
	entryCount := len(cache.entries)
	if ownedPixels != 24 || cachePixels != 8 || entryCount != 2 {
		t.Fatalf("pre-failure accounting = reserved:%d cache:%d entries:%d, want 24/8/2", ownedPixels, cachePixels, entryCount)
	}

	// Exhaust the remaining reservation without changing the actual owned
	// surface/cache state. A nested snapshot must fail atomically.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot unexpectedly succeeded after budget exhaustion")
	}
	if budget.background != accumulate || outer.generation != publishedGeneration ||
		outer.surface.RGBAAt(1, 1) != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) ||
		budget.usedPixels != failedReservation || len(cache.entries) != entryCount ||
		cache.pixels != cachePixels || cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[publishedKey].tile != publishedTile {
		t.Fatal("failed nested snapshot disturbed published backdrop, generation, or live Pattern cache")
	}

	// Retry from the same active accumulate child after restoring the exact
	// reservation count. The new snapshot must observe the published pixels.
	budget.usedPixels = ownedPixels
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("retry nested snapshot after budget recovery: %v", err)
	}
	inner := budget.background
	if inner.parent != accumulate || inner.generation != publishedGeneration {
		t.Fatalf("retry snapshot parent/generation = %p/%d, want %p/%d",
			inner.parent, inner.generation, accumulate, publishedGeneration)
	}
	if got := inner.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) {
		t.Fatalf("retry snapshot missed published accumulate pixel: %#v", got)
	}
	restoreInner()
	if budget.background != accumulate || budget.usedPixels != ownedPixels {
		t.Fatal("inner restore did not retain published outer frame and reservation")
	}
	restoreAccumulate()
	if budget.background != outer || outer.generation != publishedGeneration {
		t.Fatal("accumulate restore did not reinstate the published outer snapshot")
	}
	restoreOuter()
	if budget.background != owner || owner.surface.RGBAAt(1, 1) != (color.RGBA{}) {
		t.Fatal("private accumulate publication escaped into original owner")
	}
	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 || len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels)
	}
}
