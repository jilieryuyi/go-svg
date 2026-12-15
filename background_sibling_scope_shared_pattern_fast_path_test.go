package svg2image

import (
	"image"
	"testing"
)

func TestSharedPatternFastPathIsClearedBetweenSiblingBackgroundScopes(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	root := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate root Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}

	pattern := &svgPattern{}
	bind := func(frame *backgroundContext, tile *image.RGBA) {
		t.Helper()
		pattern.lastContextTile = tile
		pattern.lastContextValid = true
		pattern.lastContextCache = cache
		pattern.lastContextBackground = frame
		pattern.lastContextBackgroundGeneration = frame.generation
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
	}
	keyFor := func(frame *backgroundContext) patternContextKey {
		t.Helper()
		return patternContextKey{
			definitionID: "one-shared-pattern-definition",
			background: frame, backgroundGeneration: frame.generation,
		}
	}

	rootTile, ok := cache.getOrAllocate(keyFor(root), bounds, budget)
	if !ok || rootTile == nil {
		t.Fatal("allocate root-scope Pattern tile")
	}
	bind(root, rootTile)

	restoreFirst := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	first := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate first sibling Background surface: %v", err)
	}
	firstTile, ok := cache.getOrAllocate(keyFor(first), bounds, budget)
	if !ok || firstTile == nil || firstTile == rootTile {
		t.Fatal("first sibling did not allocate an independent Pattern tile")
	}
	bind(first, firstTile)
	restoreFirst()

	if budget.background != root {
		t.Fatal("restoring first sibling did not return to root scope")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("first sibling teardown retained the shared Pattern fast path")
	}
	if _, exists := cache.entries[keyFor(first)]; exists {
		t.Fatal("first sibling Pattern cache entry survived scope teardown")
	}
	if entry, exists := cache.entries[keyFor(root)]; !exists || entry.tile != rootTile {
		t.Fatal("first sibling teardown invalidated the root Pattern cache entry")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	second := budget.background
	if second == first || second == root || second.parent != root {
		t.Fatal("second sibling did not receive a distinct Background frame")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate second sibling Background surface: %v", err)
	}
	secondTile, ok := cache.getOrAllocate(keyFor(second), bounds, budget)
	if !ok || secondTile == nil || secondTile == rootTile || secondTile == firstTile {
		t.Fatal("second sibling reused a Pattern tile from another Background scope")
	}
	bind(second, secondTile)
	restoreSecond()

	if budget.background != root {
		t.Fatal("restoring second sibling did not return to root scope")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("second sibling teardown retained the shared Pattern fast path")
	}
	if _, exists := cache.entries[keyFor(second)]; exists {
		t.Fatal("second sibling Pattern cache entry survived scope teardown")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("sibling teardown retained unexpected cache state: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	// The same Pattern definition must be able to bind back to its still-live
	// root tile after both sibling scopes have exited.
	reusedRootTile, ok := cache.getOrAllocate(keyFor(root), bounds, budget)
	if !ok || reusedRootTile != rootTile {
		t.Fatal("shared Pattern definition could not reuse the root-scope tile")
	}
	bind(root, reusedRootTile)

	cache.close()
	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
