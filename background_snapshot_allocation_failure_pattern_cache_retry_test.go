package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundSnapshotAllocationFailurePreservesOwnerPatternCacheForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	key := patternContextKey{
		definitionID: "snapshot-allocation-failure-owner",
		background: owner,
		backgroundGeneration: owner.generation,
	}
	tile, ok := cache.getOrAllocate(key, bounds, budget)
	if !ok {
		t.Fatal("allocate owner Pattern cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	ownedPixels := budget.usedPixels
	if ownedPixels != 8 || cache.pixels != 4 {
		t.Fatalf("initial resource accounting: reserved=%d cache=%d, want 8 and 4", ownedPixels, cache.pixels)
	}

	// Force only the next 2x2 allocation to exceed the global pixel budget.
	// The already-owned Background and Pattern resources remain live.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("snapshot allocation unexpectedly succeeded beyond the pixel budget")
	}
	if budget.background != owner || owner.surface == nil || owner.release == nil ||
		budget.usedPixels != failedReservation {
		t.Fatal("failed snapshot allocation changed owner scope or pixel reservation")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cache.entries[key].tile != tile || cache.pixels != 4 ||
		pattern.lastContextTile != tile || !pattern.lastContextValid ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner {
		t.Fatal("failed snapshot allocation invalidated the live owner Pattern cache")
	}

	// Restore the real accounting baseline and retry. The successful snapshot
	// must coexist with the original owner cache and unwind without leaks.
	budget.usedPixels = ownedPixels
	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("snapshot retry after allocation failure: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.surface == nil ||
		budget.usedPixels != ownedPixels+4 ||
		cache.entries[key].tile != tile || pattern.lastContextTile != tile {
		t.Fatal("successful retry disturbed the owner Pattern cache or accounting")
	}
	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil || snapshot.release != nil ||
		budget.usedPixels != ownedPixels || cache.entries[key].tile != tile {
		t.Fatal("snapshot restore did not preserve owner resources after retry")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
