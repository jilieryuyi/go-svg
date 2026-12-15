package svg2image

import (
	"image"
	"testing"
)

func TestSiblingBackgroundScopesKeepPatternCacheIdentityIsolated(t *testing.T) {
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
	keyFor := func(frame *backgroundContext) patternContextKey {
		t.Helper()
		return patternContextKey{
			definitionID: "same-pattern-in-sibling-scopes",
			background: frame, backgroundGeneration: frame.generation,
		}
	}
	rootTile, ok := cache.getOrAllocate(keyFor(root), bounds, budget)
	if !ok || rootTile == nil {
		t.Fatal("allocate root-scope Pattern tile")
	}
	rootPattern := &svgPattern{
		lastContextTile: rootTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: root,
		lastContextBackgroundGeneration: root.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{rootPattern: {}}
	rootGeneration := root.generation

	restoreFirst := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	first := budget.background
	if first == root || first.parent != root {
		t.Fatal("first sibling did not receive an independent child Background frame")
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate first sibling Background surface: %v", err)
	}
	firstTile, ok := cache.getOrAllocate(keyFor(first), bounds, budget)
	if !ok || firstTile == nil || firstTile == rootTile {
		t.Fatal("first sibling did not receive an independent Pattern tile")
	}
	firstPattern := &svgPattern{
		lastContextTile: firstTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: first,
		lastContextBackgroundGeneration: first.generation,
	}
	cache.fastPatterns[firstPattern] = struct{}{}
	restoreFirst()

	if budget.background != root {
		t.Fatal("restoring first sibling did not return to root scope")
	}
	if _, exists := cache.entries[keyFor(first)]; exists ||
		firstPattern.lastContextTile != nil || firstPattern.lastContextValid ||
		firstPattern.lastContextCache != nil || firstPattern.lastContextBackground != nil {
		t.Fatal("first sibling cache entry or fast path survived its scope")
	}
	if entry, exists := cache.entries[keyFor(root)]; !exists || entry.tile != rootTile {
		t.Fatal("first sibling teardown invalidated the root Pattern entry")
	}
	if root.generation != rootGeneration || rootPattern.lastContextTile != rootTile ||
		!rootPattern.lastContextValid || rootPattern.lastContextBackground != root {
		t.Fatal("first sibling teardown changed root generation or fast path")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	second := budget.background
	if second == first || second == root || second.parent != root {
		t.Fatal("second sibling reused another scope's Background frame")
	}
	if second.generation != first.generation {
		t.Fatalf("sibling initial generations differ: first=%d second=%d", first.generation, second.generation)
	}
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate second sibling Background surface: %v", err)
	}
	secondTile, ok := cache.getOrAllocate(keyFor(second), bounds, budget)
	if !ok || secondTile == nil || secondTile == rootTile || secondTile == firstTile {
		t.Fatal("second sibling reused a Pattern tile from another Background frame")
	}
	secondPattern := &svgPattern{
		lastContextTile: secondTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: second,
		lastContextBackgroundGeneration: second.generation,
	}
	cache.fastPatterns[secondPattern] = struct{}{}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("second sibling cache accounting: entries=%d pixels=%d, want 2/8", len(cache.entries), cache.pixels)
	}
	restoreSecond()

	if budget.background != root {
		t.Fatal("restoring second sibling did not return to root scope")
	}
	if _, exists := cache.entries[keyFor(second)]; exists ||
		secondPattern.lastContextTile != nil || secondPattern.lastContextValid {
		t.Fatal("second sibling cache entry or fast path survived its scope")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("sibling teardown did not preserve only root cache: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if entry, exists := cache.entries[keyFor(root)]; !exists || entry.tile != rootTile {
		t.Fatal("second sibling teardown invalidated the root Pattern entry")
	}
	if rootPattern.lastContextTile != rootTile || !rootPattern.lastContextValid {
		t.Fatal("second sibling teardown invalidated root Pattern fast path")
	}

	cache.close()
	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		rootPattern.lastContextTile != nil || rootPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d pixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}
