package svg2image

import (
	"image"
	"testing"
)

func TestDeferredSnapshotRestorePreservesPatternCacheUntilSnapshotExit(t *testing.T) {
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
			definitionID: id,
			background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok {
			t.Fatalf("allocate Pattern cache entry %q", id)
		}
		return key, tile
	}
	ownerKey, ownerTile := addEntry("snapshot-restore-owner", owner)

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push Background snapshot: %v", err)
	}
	snapshot := budget.background
	snapshotKey, snapshotTile := addEntry("snapshot-restore-private", snapshot)

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	accumulate := budget.background
	if activeBackgroundFrame(budget) != snapshot {
		t.Fatal("accumulate descendant did not resolve the private snapshot frame")
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	child := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate nested new Background surface: %v", err)
	}
	childKey, childTile := addEntry("snapshot-restore-child", child)
	if budget.usedPixels != 24 {
		t.Fatalf("reserved pixels with three surfaces and three cache tiles = %d, want 24", budget.usedPixels)
	}

	// An early restore must be a true no-op: descendant and snapshot cache
	// entries, including their fast-path owners, remain valid until their
	// corresponding Background frames actually leave the stack.
	restoreSnapshot()
	if budget.background != child || len(cache.entries) != 3 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[snapshotKey].tile != snapshotTile ||
		cache.entries[childKey].tile != childTile ||
		budget.usedPixels != 24 {
		t.Fatal("deferred snapshot restore invalidated cache entries or changed live resource accounting")
	}

	restoreChild()
	if budget.background != accumulate || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[snapshotKey].tile != snapshotTile ||
		budget.usedPixels != 16 {
		t.Fatal("nested new exit did not invalidate only its own Pattern cache and surface")
	}
	restoreSnapshot()
	if budget.background != accumulate || len(cache.entries) != 2 ||
		cache.entries[snapshotKey].tile != snapshotTile {
		t.Fatal("snapshot restore was not deferred while accumulate descendant remained active")
	}

	restoreAccumulate()
	if budget.background != snapshot {
		t.Fatal("accumulate exit did not restore the snapshot frame")
	}
	restoreSnapshot()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("snapshot exit did not invalidate only snapshot resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked Background or Pattern resources: frame=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
