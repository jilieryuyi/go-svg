package svg2image

import (
	"image"
	"testing"
)

func TestNestedSnapshotAllocationFailurePreservesOuterPatternCacheForRetry(t *testing.T) {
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
	addPattern := func(id string, frame *backgroundContext) (patternContextKey, *image.RGBA, *svgPattern) {
		t.Helper()
		key := patternContextKey{
			definitionID: id, background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern tile %q", id)
		}
		pattern := &svgPattern{
			lastContextTile: tile, lastContextValid: true,
			lastContextCache: cache, lastContextBackground: frame,
			lastContextBackgroundGeneration: frame.generation,
		}
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
		return key, tile, pattern
	}

	ownerKey, ownerTile, ownerPattern := addPattern("nested-snapshot-owner", owner)
	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	outerKey, outerTile, outerPattern := addPattern("nested-snapshot-outer", outer)
	ownedPixels := budget.usedPixels
	if ownedPixels != 16 || cache.pixels != 8 || len(cache.entries) != 2 {
		t.Fatalf("outer snapshot accounting: reserved=%d cache=%d entries=%d, want 16/8/2",
			ownedPixels, cache.pixels, len(cache.entries))
	}

	// The second snapshot must fail without disturbing the already-live outer
	// snapshot or either frame's Pattern tile and fast-path owner.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot allocation unexpectedly succeeded beyond the pixel budget")
	}
	if budget.background != outer || outer.surface == nil || outer.release == nil ||
		budget.usedPixels != failedReservation {
		t.Fatal("failed nested snapshot allocation changed the active outer frame or reservation")
	}
	if budget.patternContexts != cache || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile || cache.entries[outerKey].tile != outerTile ||
		cache.pixels != 8 || len(cache.fastPatterns) != 2 {
		t.Fatal("failed nested snapshot allocation changed existing Pattern cache entries")
	}
	if ownerPattern.lastContextTile != ownerTile || !ownerPattern.lastContextValid ||
		ownerPattern.lastContextCache != cache || ownerPattern.lastContextBackground != owner ||
		outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("failed nested snapshot allocation invalidated a live Pattern fast path")
	}

	// Restore the real reservation baseline and retry the nested snapshot.
	budget.usedPixels = ownedPixels
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("nested snapshot retry: %v", err)
	}
	inner := budget.background
	innerKey, innerTile, _ := addPattern("nested-snapshot-inner", inner)
	if inner == outer || budget.usedPixels != ownedPixels+8 ||
		len(cache.entries) != 3 || cache.entries[innerKey].tile != innerTile {
		t.Fatal("successful nested snapshot retry did not establish an independent cache owner")
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile || cache.entries[outerKey].tile != outerTile {
		t.Fatal("inner snapshot restore did not preserve owner and outer Pattern cache entries")
	}
	if _, exists := cache.entries[innerKey]; exists || budget.usedPixels != ownedPixels {
		t.Fatal("inner snapshot restore retained its cache tile or surface reservation")
	}
	restoreOuter()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile || budget.usedPixels != 8 {
		t.Fatal("outer snapshot restore did not preserve owner Pattern cache resources")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		ownerPattern.lastContextTile != nil || ownerPattern.lastContextValid ||
		outerPattern.lastContextTile != nil || outerPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
