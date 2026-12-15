package svg2image

import (
	"image"
	"testing"
)

func TestNestedSnapshotOutOfOrderRestorePreservesAncestorPatternCacheOwnership(t *testing.T) {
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
	addEntry := func(id string, frame *backgroundContext) (patternContextKey, *image.RGBA) {
		t.Helper()
		key := patternContextKey{
			definitionID: id, background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern cache tile %q", id)
		}
		return key, tile
	}

	ownerKey, ownerTile := addEntry("nested-snapshot-owner", owner)
	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer Background snapshot: %v", err)
	}
	outer := budget.background
	outerKey, outerTile := addEntry("nested-snapshot-outer", outer)

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner Background snapshot: %v", err)
	}
	inner := budget.background
	innerKey, innerTile := addEntry("nested-snapshot-inner", inner)
	if owner == outer || outer == inner || len(cache.entries) != 3 {
		t.Fatal("nested snapshots did not establish three independent cache owners")
	}
	if budget.usedPixels != 24 || cache.pixels != 12 {
		t.Fatalf("initial resource accounting: reserved=%d cache=%d, want 24/12",
			budget.usedPixels, cache.pixels)
	}

	// The outer restore is deliberately attempted while its inner snapshot
	// remains active. It must leave every frame's Pattern tile reachable.
	restoreOuter()
	if budget.background != inner || len(cache.entries) != 3 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[outerKey].tile != outerTile ||
		cache.entries[innerKey].tile != innerTile ||
		budget.usedPixels != 24 || cache.pixels != 12 {
		t.Fatal("out-of-order outer restore changed nested snapshot/cache ownership")
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[outerKey].tile != outerTile {
		t.Fatal("inner snapshot exit did not invalidate only the inner Pattern entry")
	}
	if _, exists := cache.entries[innerKey]; exists ||
		budget.usedPixels != 16 || cache.pixels != 8 {
		t.Fatalf("inner snapshot resources remain after restore: entries=%d reserved=%d cache=%d",
			len(cache.entries), budget.usedPixels, cache.pixels)
	}

	// The outer closure must remain retryable after the inner snapshot exits.
	restoreOuter()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile {
		t.Fatal("outer snapshot retry did not restore owner while preserving owner cache")
	}
	if _, exists := cache.entries[outerKey]; exists ||
		budget.usedPixels != 8 || cache.pixels != 4 {
		t.Fatalf("outer snapshot resources remain after restore: entries=%d reserved=%d cache=%d",
			len(cache.entries), budget.usedPixels, cache.pixels)
	}

	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
