package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

// Source: pattern_context_test.go
// Source: pattern_context_background_generation_test.go
func TestContextualPatternReleasesStaleBackgroundGeneration(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8,
		viewportHeight: 8,
		background: frame,
	}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "background-generation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.5", "height": "0.5", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 ||
		budget.usedPixels != 16 || !pattern.lastContextValid {
		t.Fatalf("initial cache state: cache=%v reserved=%d fast=%v",
			cache, budget.usedPixels, pattern.lastContextValid)
	}

	// Updating the active Background snapshot advances its generation while
	// preserving the frame identity. The next lookup must retire the old tile.
	contribution := image.NewRGBA(image.Rect(0, 0, 8, 8))
	contribution.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)

	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("updated Background generation reused the stale contextual tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("stale generation retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != second ||
		pattern.lastContextBackground != frame ||
		pattern.lastContextBackgroundGeneration != frame.generation {
		t.Fatal("Pattern fast path does not reference the current Background generation")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owners = %d, want exactly one current owner", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextGenerationEvictionIsScopedToFrameAndPreservesCurrentGeneration(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frameA := &backgroundContext{mode: enableBackgroundNew, available: true}
	frameB := &backgroundContext{mode: enableBackgroundNew, available: true}
	bounds := image.Rect(0, 0, 2, 2)

	keys := []patternContextKey{
		{definitionID: "a-old", background: frameA, backgroundGeneration: 1},
		{definitionID: "a-current", background: frameA, backgroundGeneration: 2},
		{definitionID: "b-old", background: frameB, backgroundGeneration: 1},
		{definitionID: "no-background"},
	}
	cache.entries = make(map[patternContextKey]patternContextEntry, len(keys))
	for _, key := range keys {
		tile, release, err := budget.allocate(bounds)
		if err != nil {
			t.Fatalf("failed to allocate cache entry %q: %v", key.definitionID, err)
		}
		cache.entries[key] = patternContextEntry{tile: tile, bounds: bounds, pixels: 4, release: release}
		cache.pixels += 4
	}

	staleA := &svgPattern{lastContextCache: cache, lastContextBackground: frameA, lastContextBackgroundGeneration: 1, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	currentA := &svgPattern{lastContextCache: cache, lastContextBackground: frameA, lastContextBackgroundGeneration: 2, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	staleB := &svgPattern{lastContextCache: cache, lastContextBackground: frameB, lastContextBackgroundGeneration: 1, lastContextValid: true, lastContextTile: image.NewRGBA(bounds)}
	cache.fastPatterns = map[*svgPattern]struct{}{
		staleA: {}, currentA: {}, staleB: {},
	}

	cache.invalidateBackgroundGeneration(frameA, 2)

	if len(cache.entries) != 3 || cache.pixels != 12 || budget.usedPixels != 12 {
		t.Fatalf("frame-scoped eviction state: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if staleA.lastContextValid || staleA.lastContextTile != nil ||
		staleA.lastContextCache != nil || staleA.lastContextBackground != nil {
		t.Fatal("stale Pattern fast path was not cleared")
	}
	if !currentA.lastContextValid || currentA.lastContextTile == nil ||
		currentA.lastContextCache != cache || currentA.lastContextBackground != frameA {
		t.Fatal("current-generation Pattern fast path was unexpectedly cleared")
	}
	if !staleB.lastContextValid || staleB.lastContextTile == nil ||
		staleB.lastContextCache != cache || staleB.lastContextBackground != frameB {
		t.Fatal("another Background frame's Pattern fast path was unexpectedly cleared")
	}
	if len(cache.fastPatterns) != 2 {
		t.Fatalf("remaining fast-path owners = %d, want 2", len(cache.fastPatterns))
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextFailedBuildStillRetiresStaleBackgroundGeneration(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	bounds := image.Rect(0, 0, 3, 2)
	oldKey := patternContextKey{definitionID: "generation-failure", background: frame, backgroundGeneration: 1}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok { t.Fatal("could not allocate old-generation tile") }
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: 1,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	frame.generation = 2
	newKey := oldKey
	newKey.backgroundGeneration = 2
	if tile, ok := cache.getOrBuild(newKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return errors.New("injected new-generation Pattern build failure")
	}); ok || tile != nil {
		t.Fatalf("failed generation build returned tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed replacement retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed replacement left the stale Pattern fast path reachable")
	}
	if len(cache.fastPatterns) != 0 {
		t.Fatalf("stale fast-path owners = %d, want 0", len(cache.fastPatterns))
	}

	retried, ok := cache.getOrBuild(newKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil { t.Fatal("same-generation retry failed after stale-generation eviction") }
	if len(cache.entries) != 1 || cache.pixels != 6 || budget.usedPixels != 6 {
		t.Fatalf("retry accounting: entries=%d cachePixels=%d reserved=%d, want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 { t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels) }
}

// Source: pattern_context_cache_accumulate_failure_retry_test.go
func TestPatternCacheRefreshesAccumulatedBackdropAfterFailedBuildRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 40, G: 20, B: 10, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "accumulate-failure-retry",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build initial-generation contextual Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	oldPixels := append([]byte(nil), oldTile.Pix...)
	oldGeneration := frame.generation

	contribution := image.NewRGBA(bounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 0, G: 180, B: 0, A: 255})
	failedKey := key
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		// Model a nested accumulate contribution published while the
		// contextual tile is being built, followed by a later build failure.
		budget.accumulateBackgroundSurface(contribution, 1)
		return errors.New("injected failure after Background accumulate publication")
	}); ok || tile != nil {
		t.Fatalf("failed mixed-generation build returned tile=%p ok=%t", tile, ok)
	}
	if frame.generation != oldGeneration+1 {
		t.Fatalf("Background generation after accumulate = %d, want %d", frame.generation, oldGeneration+1)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 180, B: 0, A: 255}) {
		t.Fatalf("published Background pixel = %#v, want accumulated green", got)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed stale-generation build retained resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed stale-generation build left the old Pattern fast path reachable")
	}
	if !bytes.Equal(oldTile.Pix, oldPixels) {
		t.Fatal("generation invalidation mutated the previously published immutable tile")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry using the accumulated Background generation failed")
	}
	if got := retried.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 180, B: 0, A: 255}) {
		t.Fatalf("retry tile pixel = %#v, want current accumulated Background pixel", got)
	}
	if retried == oldTile || len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry cache state: reusedOld=%t entries=%d cache=%d reserved=%d",
			retried == oldTile, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_active_frame_transition_test.go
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

// Source: pattern_context_cache_background_generation_allocation_failure_test.go
func TestPatternCacheInvalidatesStaleBackgroundGenerationWhenReplacementAllocationFails(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frame := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	oldBounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-replacement-failure",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, oldBounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate initial generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// Keep enough synthetic budget pressure that invalidating the old 2x2
	// tile frees four pixels, but a replacement 3x3 tile still cannot fit.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - 8)
	if err != nil {
		t.Fatalf("reserve replacement pressure: %v", err)
	}
	frame.generation++
	newKey := oldKey
	newKey.backgroundGeneration = frame.generation
	newBounds := image.Rect(0, 0, 3, 3)

	if tile, ok := cache.getOrAllocate(newKey, newBounds, budget); ok || tile != nil {
		t.Fatalf("replacement allocation returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if _, exists := cache.entries[oldKey]; exists {
		t.Fatal("stale generation entry survived failed replacement allocation")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("cache retained stale entry after failed replacement: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 || len(cache.fastPatterns) != 0 {
		t.Fatal("Pattern fast path retained the invalidated Background generation")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("reservation after failed replacement = %d, want pressure baseline %d",
			budget.usedPixels, maxTemporarySurfacePixels-8)
	}

	releasePressure()
	if budget.usedPixels != 0 {
		t.Fatalf("reservation after releasing synthetic pressure = %d, want 0", budget.usedPixels)
	}
	newTile, ok := cache.getOrAllocate(newKey, newBounds, budget)
	if !ok || newTile == nil {
		t.Fatal("replacement allocation did not recover after pressure was removed")
	}
	if len(cache.entries) != 1 || cache.entries[newKey].tile != newTile ||
		cache.pixels != 9 || budget.usedPixels != 9 {
		t.Fatalf("replacement cache accounting: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_background_scope_invalidation_test.go
func TestPatternContextCacheInvalidatesOnlyExitedBackgroundScope(t *testing.T) {
	parentFrame := &backgroundContext{generation: 3}
	exitedFrame := &backgroundContext{generation: 7}
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 9,
	}

	released := map[string]int{}
	addEntry := func(name string, key patternContextKey) {
		tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
		cache.entries[key] = patternContextEntry{
			tile: tile,
			bounds: tile.Bounds(),
			pixels: 3,
			release: func() { released[name]++ },
		}
	}
	addEntry("exited-background", patternContextKey{
		definitionID: "exited-background",
		background: exitedFrame,
		backgroundGeneration: exitedFrame.generation,
	})
	addEntry("exited-scope-only", patternContextKey{
		definitionID: "exited-scope-only",
		backgroundScope: exitedFrame,
	})
	addEntry("parent", patternContextKey{
		definitionID: "parent",
		background: parentFrame,
		backgroundGeneration: parentFrame.generation,
		backgroundScope: parentFrame,
	})

	newPattern := func(frame, scope *backgroundContext) *svgPattern {
		var generation uint64
		if frame != nil {
			generation = frame.generation
		}
		p := &svgPattern{
			lastContextTile: image.NewRGBA(image.Rect(0, 0, 1, 1)),
			lastContextValid: true,
			lastContextCache: cache,
			lastContextBackground: frame,
			lastContextBackgroundGeneration: generation,
			lastContextBackgroundScope: scope,
		}
		cache.fastPatterns[p] = struct{}{}
		return p
	}
	backgroundFastPath := newPattern(exitedFrame, exitedFrame)
	scopeOnlyFastPath := newPattern(nil, exitedFrame)
	parentFastPath := newPattern(parentFrame, parentFrame)

	cache.invalidateBackgroundFrame(exitedFrame)

	if len(cache.entries) != 1 || cache.pixels != 3 {
		t.Fatalf("scope invalidation retained %d entries and %d pixels, want parent entry and 3 pixels",
			len(cache.entries), cache.pixels)
	}
	if released["exited-background"] != 1 || released["exited-scope-only"] != 1 ||
		released["parent"] != 0 {
		t.Fatalf("scope release counts = %v, want exited entries once and parent untouched", released)
	}
	if backgroundFastPath.lastContextTile != nil || backgroundFastPath.lastContextValid ||
		backgroundFastPath.lastContextCache != nil || backgroundFastPath.lastContextBackground != nil ||
		backgroundFastPath.lastContextBackgroundScope != nil {
		t.Fatal("fast path depending on exited Background frame was retained")
	}
	if scopeOnlyFastPath.lastContextTile != nil || scopeOnlyFastPath.lastContextValid ||
		scopeOnlyFastPath.lastContextCache != nil || scopeOnlyFastPath.lastContextBackgroundScope != nil {
		t.Fatal("fast path depending only on exited new-scope identity was retained")
	}
	if parentFastPath.lastContextTile == nil || !parentFastPath.lastContextValid ||
		parentFastPath.lastContextCache != cache || parentFastPath.lastContextBackground != parentFrame ||
		parentFastPath.lastContextBackgroundScope != parentFrame {
		t.Fatal("parent-scope fast path was invalidated with its nested child")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("remaining fast-path count = %d, want 1", len(cache.fastPatterns))
	}

	cache.invalidateBackgroundFrame(exitedFrame)
	if released["exited-background"] != 1 || released["exited-scope-only"] != 1 ||
		released["parent"] != 0 || cache.pixels != 3 {
		t.Fatalf("repeated scope invalidation changed surviving ownership: releases=%v pixels=%d",
			released, cache.pixels)
	}
}

// Source: pattern_context_cache_bounds_test.go
func TestPatternContextCacheRejectsBoundsMismatchWithoutDisturbingEntry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "same-key-different-raster-bounds"}
	originalBounds := image.Rect(1, 2, 5, 7)
	originalPixel := color.RGBA{R: 120, G: 60, B: 30, A: 255}

	original, ok := cache.getOrBuild(key, originalBounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 3, originalPixel)
		return nil
	})
	if !ok || original == nil {
		t.Fatal("initial cache entry failed to build")
	}
	if budget.usedPixels != 20 || cache.pixels != 20 {
		t.Fatalf("initial accounting: budget=%d cache=%d, want 20", budget.usedPixels, cache.pixels)
	}

	mismatchedBounds := image.Rect(1, 2, 6, 7)
	if tile, ok := cache.getOrBuild(key, mismatchedBounds, budget, func(*image.RGBA) error {
		t.Fatal("bounds mismatch unexpectedly invoked replacement builder")
		return nil
	}); ok || tile != nil {
		t.Fatalf("same key with incompatible raster bounds returned tile=%v ok=%v", tile, ok)
	}

	if len(cache.entries) != 1 || cache.entries[key].tile != original ||
		cache.entries[key].bounds != originalBounds ||
		cache.pixels != 20 || budget.usedPixels != 20 {
		t.Fatalf("bounds mismatch disturbed published entry: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := original.RGBAAt(2, 3); got != originalPixel {
		t.Fatalf("published tile changed after bounds mismatch: got %#v want %#v", got, originalPixel)
	}

	reused, ok := cache.getOrBuild(key, originalBounds, budget, func(*image.RGBA) error {
		t.Fatal("exact original bounds should reuse the published tile")
		return nil
	})
	if !ok || reused != original {
		t.Fatalf("original bounds could not reuse preserved entry: tile=%v ok=%v", reused, ok)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked state after bounds mismatch: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCacheRejectsEmptyAndExtremeCoordinateBounds(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	tests := []struct {
		name   string
		bounds image.Rectangle
	}{
		{name: "zero width", bounds: image.Rect(2, 1, 2, 4)},
		{name: "zero height", bounds: image.Rect(1, 3, 4, 3)},
		{name: "negative width", bounds: image.Rect(4, 0, 3, 1)},
		{name: "negative height", bounds: image.Rect(0, 4, 1, 3)},
		{name: "full signed x span", bounds: image.Rect(minInt, 0, maxInt, 1)},
		{name: "full signed y span", bounds: image.Rect(0, minInt, 1, maxInt)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			cache := &patternContextCache{}
			tile, ok := cache.getOrBuild(
				patternContextKey{definitionID: tt.name},
				tt.bounds,
				budget,
				func(*image.RGBA) error {
					t.Fatal("invalid bounds unexpectedly reached tile builder")
					return nil
				},
			)
			if ok || tile != nil {
				t.Fatalf("invalid bounds %v produced tile=%p ok=%t", tt.bounds, tile, ok)
			}
			if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
				t.Fatalf("invalid bounds changed cache ownership: entries=%d pixels=%d reserved=%d",
					len(cache.entries), cache.pixels, budget.usedPixels)
			}
		})
	}
}

// Source: pattern_context_cache_build_retry_test.go
func TestPatternContextCacheFailedBuildReleasesReservationAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 3, 2)
	key := patternContextKey{definitionID: "retry-after-failed-build"}
	buildErr := errors.New("injected Pattern content failure")

	partial, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		return buildErr
	})
	if ok || partial != nil {
		t.Fatalf("failed build returned tile=%p ok=%t, want nil/false", partial, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("failed build published cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed build retained %d temporary pixels, want 0", budget.usedPixels)
	}

	var built *image.RGBA
	tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		built = dst
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
			t.Fatalf("retry received partially rendered tile pixel %#v", got)
		}
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || tile == nil || tile != built {
		t.Fatalf("successful retry returned tile=%p built=%p ok=%t", tile, built, ok)
	}
	if len(cache.entries) != 1 || cache.pixels != 6 || budget.usedPixels != 6 {
		t.Fatalf("successful retry accounting: entries=%d cachePixels=%d reserved=%d, want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := tile.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("successful retry pixel = %#v, want green", got)
	}

	// A cache hit must return the completed immutable tile without rerunning
	// the builder or changing its reservation.
	hit, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("cache hit unexpectedly reran the Pattern builder")
		return nil
	})
	if !ok || hit != tile || budget.usedPixels != 6 || len(cache.entries) != 1 {
		t.Fatalf("cache hit changed tile ownership: hit=%p ok=%t reserved=%d entries=%d",
			hit, ok, budget.usedPixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_close_before_scope_restore_test.go
func TestPatternCacheCloseThenBackgroundScopeRestoreIsSafe(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		regionValid: false,
	})
	frame := budget.background
	if frame == nil || frame.available {
		t.Fatal("expected an unavailable new Background scope")
	}
	cache := budget.patternContextCacheForRender()
	key := patternContextKey{
		definitionID: "close-before-scope-restore",
		backgroundScope: frame,
	}
	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, nil)
	if !ok || tile == nil {
		t.Fatal("build Pattern tile in unavailable scope")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackgroundScope != nil {
		t.Fatal("render-cache close did not release Pattern ownership before scope restore")
	}

	// The deferred root-scope restore follows cache teardown in renderTree.
	// It must tolerate the cache already being closed and must not double
	// release any Pattern reservation.
	restore()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("scope restore after cache close leaked state: frame=%p reserved=%d",
			budget.background, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated cache close changed released accounting: %d", budget.usedPixels)
	}
}

// Source: pattern_context_cache_close_fast_path_lifecycle_test.go
func TestPatternContextCacheCloseReleasesEntriesAndFastPathsOnce(t *testing.T) {
	cache := &patternContextCache{
		entries: make(map[patternContextKey]patternContextEntry),
		buildingDefinitions: map[string]bool{"in-progress": true},
		fastPatterns: make(map[*svgPattern]struct{}),
		pixels: 6,
	}
	pattern := &svgPattern{
		lastContextTile: image.NewRGBA(image.Rect(0, 0, 2, 3)),
		lastContextValid: true,
		lastContextCache: cache,
		lastContextBackground: &backgroundContext{generation: 4},
		lastContextBackgroundGeneration: 4,
		lastContextBackgroundScope: &backgroundContext{},
	}
	cache.fastPatterns[pattern] = struct{}{}
	releases := 0
	cache.entries[patternContextKey{definitionID: "contextual"}] = patternContextEntry{
		tile: pattern.lastContextTile,
		bounds: image.Rect(0, 0, 2, 3),
		pixels: 6,
		release: func() { releases++ },
	}

	cache.close()
	if releases != 1 {
		t.Fatalf("cache close released entry %d times, want 1", releases)
	}
	if cache.entries != nil || cache.buildingDefinitions != nil ||
		cache.fastPatterns != nil || cache.pixels != 0 {
		t.Fatalf("cache close retained cache state: entries=%v building=%v fast=%v pixels=%d",
			cache.entries, cache.buildingDefinitions, cache.fastPatterns, cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 || pattern.lastContextBackgroundScope != nil {
		t.Fatalf("cache close retained a Pattern fast-path reference: %+v", pattern)
	}

	// Render teardown can be reached through more than one cleanup path.
	// Closing an already closed cache must not release the same tile twice.
	cache.close()
	if releases != 1 {
		t.Fatalf("repeated cache close released entry %d times, want exactly 1", releases)
	}
}

// Source: pattern_context_cache_failed_build_generation_transition_test.go
func TestPatternCacheReclaimsStaleGenerationWhenBuildFailsAfterAdvance(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "failed-build-generation-transition-owner",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate original-generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	failedKey := patternContextKey{
		definitionID: "builder-fails-after-generation-advance",
		background: frame, backgroundGeneration: frame.generation,
	}
	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		// Model an accumulate publication followed by a later rendering error.
		frame.generation++
		return errors.New("nested Filter failed after publishing Background")
	}); ok || tile != nil {
		t.Fatalf("failed mixed-generation build returned tile=%p ok=%t, want nil/false", tile, ok)
	}

	// The failed build must reclaim both its own unpublished reservation and
	// every cache/fast-path reference tied to the now-obsolete generation.
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed generation transition retained stale resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("failed generation transition retained stale Pattern fast-path owner")
	}

	currentKey := failedKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation retry did not recover")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque green", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_failed_generation_frame_scope_test.go
func TestPatternCacheFailedGenerationReplacementEvictsOnlyStaleEntriesForItsFrame(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	frameA := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1}
	frameB := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 7}
	bounds := image.Rect(0, 0, 2, 2)

	staleAKey := patternContextKey{
		definitionID: "frame-a-stale", background: frameA, backgroundGeneration: 1,
	}
	currentAKey := patternContextKey{
		definitionID: "frame-a-current", background: frameA, backgroundGeneration: 2,
	}
	frameBKey := patternContextKey{
		definitionID: "frame-b-current", background: frameB, backgroundGeneration: 7,
	}
	plainKey := patternContextKey{definitionID: "without-background"}
	keys := []patternContextKey{staleAKey, currentAKey, frameBKey, plainKey}
	tiles := make(map[patternContextKey]*image.RGBA, len(keys))
	for _, key := range keys {
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok {
			t.Fatalf("allocate cache entry %q", key.definitionID)
		}
		tiles[key] = tile
	}

	staleA := &svgPattern{
		lastContextTile: tiles[staleAKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameA,
		lastContextBackgroundGeneration: 1,
	}
	currentA := &svgPattern{
		lastContextTile: tiles[currentAKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameA,
		lastContextBackgroundGeneration: 2,
	}
	currentB := &svgPattern{
		lastContextTile: tiles[frameBKey], lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frameB,
		lastContextBackgroundGeneration: 7,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{
		staleA: {}, currentA: {}, currentB: {},
	}

	// Four existing 2x2 entries consume 16 pixels. Leave room for the
	// retained 12 pixels but not for the requested 3x3 replacement after
	// the stale frame-A entry has been evicted.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - 20)
	if err != nil {
		t.Fatalf("reserve synthetic pressure: %v", err)
	}
	frameA.generation = 3
	newKey := patternContextKey{
		definitionID: "frame-a-new", background: frameA, backgroundGeneration: 3,
	}
	if tile, ok := cache.getOrAllocate(newKey, image.Rect(0, 0, 3, 3), budget); ok || tile != nil {
		t.Fatalf("replacement returned tile=%p ok=%t, want allocation failure", tile, ok)
	}

	if _, exists := cache.entries[staleAKey]; exists {
		t.Fatal("stale frame-A entry survived generation invalidation")
	}
	for _, key := range []patternContextKey{currentAKey, frameBKey, plainKey} {
		entry, exists := cache.entries[key]
		if !exists || entry.tile != tiles[key] {
			t.Fatalf("unrelated/current cache entry %q was evicted or replaced", key.definitionID)
		}
	}
	if len(cache.entries) != 3 || cache.pixels != 12 {
		t.Fatalf("cache after failed replacement: entries=%d pixels=%d, want 3/12", len(cache.entries), cache.pixels)
	}
	if staleA.lastContextTile != nil || staleA.lastContextValid ||
		staleA.lastContextCache != nil || staleA.lastContextBackground != nil ||
		staleA.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale frame-A fast path was not cleared")
	}
	if !currentA.lastContextValid || currentA.lastContextTile != tiles[currentAKey] ||
		currentA.lastContextCache != cache || currentA.lastContextBackground != frameA {
		t.Fatal("current frame-A generation fast path was unexpectedly cleared")
	}
	if !currentB.lastContextValid || currentB.lastContextTile != tiles[frameBKey] ||
		currentB.lastContextCache != cache || currentB.lastContextBackground != frameB {
		t.Fatal("frame-B fast path was unexpectedly cleared")
	}
	if len(cache.fastPatterns) != 2 {
		t.Fatalf("fast-path owners after failed replacement = %d, want 2", len(cache.fastPatterns))
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("reserved pixels after failed replacement = %d, want %d",
			budget.usedPixels, maxTemporarySurfacePixels-8)
	}

	releasePressure()
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels after pressure release = %d, want retained 12", budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d pixels=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_failed_nested_frame_transition_test.go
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
	if !bytes.Equal(ancestorTile.Pix, ancestorPixels) {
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

// Source: pattern_context_cache_generation_changes_during_build_test.go
func TestPatternCacheRejectsTileWhenBackgroundGenerationChangesDuringBuild(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-mutates-during-build",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrAllocate(oldKey, bounds, budget)
	if !ok || oldTile == nil {
		t.Fatal("allocate original-generation tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	frame.generation++
	mixedKey := oldKey
	mixedKey.backgroundGeneration = frame.generation
	if tile, ok := cache.getOrBuild(mixedKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
		// Simulate a nested accumulate publication while the Pattern's
		// content is being rasterized.
		frame.generation++
		return nil
	}); ok || tile != nil {
		t.Fatalf("mixed-generation build returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("mixed-generation tile was published or leaked: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale generation fast path survived failed mixed-generation build")
	}

	currentKey := oldKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation Pattern build did not recover")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque green", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("current-generation retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_lifecycle_test.go
func TestPatternContextCacheIsRenderScopedAndCloseIsIdempotent(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	first := budget.patternContextCacheForRender()
	if first == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}
	if reused := budget.patternContextCacheForRender(); reused != first {
		t.Fatal("same render operation did not reuse its Pattern context cache")
	}

	if _, ok := first.getOrAllocate(patternContextKey{definitionID: "render-one"}, image.Rect(0, 0, 4, 3), budget); !ok {
		t.Fatal("failed to allocate render-scoped Pattern tile")
	}
	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels = %d, want 12", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("render close retained cache or pixel reservation: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}

	// Cleanup is deliberately safe to call more than once, including when a
	// render exits through multiple deferred cleanup paths.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated render close changed pixel accounting: %d", budget.usedPixels)
	}

	second := budget.patternContextCacheForRender()
	if second == nil || second == first {
		t.Fatal("a subsequent render reused the closed render's Pattern cache")
	}
	if _, ok := second.getOrAllocate(patternContextKey{definitionID: "render-two"}, image.Rect(0, 0, 2, 2), budget); !ok {
		t.Fatal("new render could not allocate a Pattern tile")
	}
	if budget.usedPixels != 4 {
		t.Fatalf("new render reserved pixels = %d, want 4", budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render close leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestBackgroundScopeRestoreInvalidatesOnlyItsPatternCacheEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}

	bounds := image.Rect(0, 0, 2, 2)
	outerKey := patternContextKey{
		definitionID: "outer-scope-lifecycle",
		background: outer,
		backgroundGeneration: outer.generation,
	}
	outerTile, ok := cache.getOrAllocate(outerKey, bounds, budget)
	if !ok {
		t.Fatal("could not allocate outer-scope Pattern tile")
	}
	outerPattern := &svgPattern{
		lastContextTile: outerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: outer,
		lastContextBackgroundGeneration: outer.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{outerPattern: {}}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	innerSurface, releaseSurface, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	inner.surface = innerSurface
	inner.release = releaseSurface

	innerKey := patternContextKey{
		definitionID: "inner-scope-lifecycle",
		background: inner,
		backgroundGeneration: inner.generation,
	}
	innerTile, ok := cache.getOrAllocate(innerKey, bounds, budget)
	if !ok {
		t.Fatal("could not allocate inner-scope Pattern tile")
	}
	innerPattern := &svgPattern{
		lastContextTile: innerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	cache.fastPatterns[innerPattern] = struct{}{}

	if budget.usedPixels != 12 {
		t.Fatalf("reserved pixels before inner scope exit = %d, want 12", budget.usedPixels)
	}
	restoreInner()

	if budget.background != outer {
		t.Fatal("inner scope restore did not reinstate the exact outer Background frame")
	}
	if len(cache.entries) != 1 || cache.entries[outerKey].tile != outerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner scope restore did not release only inner resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if inner.surface != nil || inner.release != nil {
		t.Fatal("inner Background surface remained owned after scope restore")
	}
	if innerPattern.lastContextTile != nil || innerPattern.lastContextValid ||
		innerPattern.lastContextCache != nil || innerPattern.lastContextBackground != nil ||
		innerPattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("inner Pattern retained a fast-path reference after its Background scope exited")
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner scope restore disturbed the outer Pattern fast path")
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owner count after inner scope exit = %d, want 1", len(cache.fastPatterns))
	}

	budget.closePatternContextCache()
	restoreOuter()
	if budget.usedPixels != 0 || budget.background != nil {
		t.Fatalf("final scope cleanup leaked resources or frame: reserved=%d background=%p",
			budget.usedPixels, budget.background)
	}
	if outerPattern.lastContextTile != nil || outerPattern.lastContextValid ||
		outerPattern.lastContextCache != nil || len(cache.fastPatterns) != 0 {
		t.Fatal("final render cleanup retained the outer Pattern fast path")
	}
}

// Source: pattern_context_cache_lifetime_test.go
func TestContextualPatternFastCacheDoesNotReuseTileAfterRenderCacheClose(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width:        4,
		height:       4,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		opacity:      1,
		contextual:   true,
		definitionID: "render-lifetime",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "0.25",
				"height": "1",
				"fill":   "red",
			},
		}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial contextual tile build failed")
	}
	firstCache := budget.patternContexts
	if firstCache == nil || len(firstCache.entries) != 1 {
		t.Fatal("initial render cache was not populated")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("initial reserved pixels=%d, want 16", budget.usedPixels)
	}
	firstPixels := append([]byte(nil), first.Pix...)

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("render cache close did not release resources: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || len(firstCache.fastPatterns) != 0 {
		t.Fatal("render cache close retained the Pattern fast-path tile reference")
	}

	// Reuse the same Pattern definition identity with changed content in the
	// next render. A stale fast-cache entry or aliased tile would either return
	// the old pixels or mutate the completed tile retained by the prior render.
	pattern.content[0].attrs["fill"] = "blue"
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("contextual tile was not rebuilt after render cache close")
	}
	if second == first {
		t.Fatal("fast cache reused a tile from the closed render cache")
	}
	if bytes.Equal(second.Pix, firstPixels) {
		t.Fatal("new render reused stale pixels after the Pattern content changed")
	}
	if !bytes.Equal(first.Pix, firstPixels) {
		t.Fatal("new render mutated the completed tile from the closed render")
	}
	secondCache := budget.patternContexts
	if secondCache == nil || secondCache == firstCache || len(secondCache.entries) != 1 {
		t.Fatal("subsequent render did not create an independent cache entry")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("rebuilt tile reserved pixels=%d, want 16", budget.usedPixels)
	}
	if !bytes.Equal(first.Pix, firstPixels) {
		t.Fatal("second render changed the prior render's tile before cache cleanup")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("second render cache close retained %d reserved pixels", budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid || pattern.lastContextCache != nil ||
		secondCache != nil && len(secondCache.fastPatterns) != 0 {
		t.Fatal("second render cache close retained the Pattern fast-path tile reference")
	}
}


func TestPatternContextCacheCloseClearsEveryFastPathOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{
				name: "rect",
				attrs: map[string]string{
					"width": "1", "height": "1", "fill": fill,
				},
			}},
			budget: budget,
		}
	}
	first := newPattern("shared-cache-first", "red")
	second := newPattern("shared-cache-second", "blue")
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if first.contextualTile(bounds, identity()) == nil {
		t.Fatal("first Pattern tile build failed")
	}
	if second.contextualTile(bounds, identity()) == nil {
		t.Fatal("second Pattern tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || len(cache.fastPatterns) != 2 {
		t.Fatalf("shared render cache state: cache=%p entries=%d fast owners=%d, want 2/2",
			cache, len(cache.entries), len(cache.fastPatterns))
	}
	if budget.usedPixels != 32 {
		t.Fatalf("shared cache reserved pixels=%d, want 32", budget.usedPixels)
	}

	budget.closePatternContextCache()
	for name, pattern := range map[string]*svgPattern{"first": first, "second": second} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Errorf("%s Pattern retained a fast-path reference after shared cache close", name)
		}
	}
	if len(cache.fastPatterns) != 0 || len(cache.entries) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("shared cache was not fully cleared: owners=%d entries=%d cachePixels=%d reserved=%d",
			len(cache.fastPatterns), len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Cache close is also used by deferred cleanup paths. Repeating it must
	// not release the same temporary surfaces twice or resurrect references.
	cache.close()
	if budget.usedPixels != 0 || first.lastContextTile != nil ||
		second.lastContextTile != nil || len(cache.fastPatterns) != 0 {
		t.Fatal("repeated cache close changed the fully released state")
	}
}


func TestOlderPatternContextCacheCloseDoesNotClearNewerFastPathOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "cache-owner-switch",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	firstTile := pattern.contextualTile(bounds, identity())
	if firstTile == nil {
		t.Fatal("first render tile build failed")
	}
	firstCache := budget.patternContexts
	if firstCache == nil || pattern.lastContextCache != firstCache {
		t.Fatal("Pattern did not register the first cache as its fast-path owner")
	}

	// Simulate the same long-lived Pattern being sampled by a subsequent
	// render operation before the previous cache's deferred close runs.
	budget.patternContexts = nil
	secondTile := pattern.contextualTile(bounds, identity())
	if secondTile == nil || secondTile == firstTile {
		t.Fatal("second render did not build an independent tile")
	}
	secondCache := budget.patternContexts
	if secondCache == nil || secondCache == firstCache || pattern.lastContextCache != secondCache {
		t.Fatal("Pattern fast path did not transfer to the newer render cache")
	}
	if budget.usedPixels != 32 {
		t.Fatalf("two live render caches reserved %d pixels, want 32", budget.usedPixels)
	}

	firstCache.close()
	if pattern.lastContextTile != secondTile || !pattern.lastContextValid ||
		pattern.lastContextCache != secondCache {
		t.Fatal("closing the older cache cleared or replaced the newer fast-path owner")
	}
	if budget.usedPixels != 16 {
		t.Fatalf("closing older cache left %d reserved pixels, want 16", budget.usedPixels)
	}

	budget.closePatternContextCache()
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || budget.usedPixels != 0 {
		t.Fatal("closing the current cache did not clear its fast path and release all pixels")
	}
}

// Source: pattern_context_cache_multi_pattern_budget_retry_test.go
func TestMultipleContextualPatternsRecoverAfterNestedScopeBudgetFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	frame := budget.background
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	first := newPattern("nested-budget-first", "red")
	second := newPattern("nested-budget-second", "blue")
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	firstTile := first.contextualTile(target, identity())
	if firstTile == nil {
		t.Fatal("first contextual Pattern tile failed to build")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("first Pattern cache state: cache=%p entries=%d owners=%d pixels=%d reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	// Exhaust the shared temporary-surface budget without releasing the
	// completed first tile. The second Pattern must fail transactionally.
	releasePressure, err := budget.reservePixels(maxTemporarySurfacePixels - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic nested Pattern pressure: %v", err)
	}
	if got := second.contextualTile(target, identity()); got != nil {
		t.Fatal("second Pattern unexpectedly built while the temporary-surface budget was exhausted")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("failed second build changed completed cache: cache=%p entries=%d pixels=%d reserved=%d",
			budget.patternContexts, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if first.lastContextTile != firstTile || !first.lastContextValid ||
		first.lastContextCache != cache || first.lastContextBackground != frame {
		t.Fatal("failed second build invalidated the first Pattern's completed fast path")
	}
	if second.lastContextTile != nil || second.lastContextValid ||
		second.lastContextCache != nil || second.lastContextBackground != nil {
		t.Fatal("failed second build published a partial fast-path reference")
	}
	if _, ok := cache.fastPatterns[first]; !ok {
		t.Fatal("failed second build removed the first Pattern owner")
	}
	if _, ok := cache.fastPatterns[second]; ok {
		t.Fatal("failed second build registered the second Pattern owner")
	}

	releasePressure()
	if budget.usedPixels != cache.pixels || budget.usedPixels != 4 {
		t.Fatalf("released pressure left incorrect reservations: budget=%d cache=%d",
			budget.usedPixels, cache.pixels)
	}
	secondTile := second.contextualTile(target, identity())
	if secondTile == nil || secondTile == firstTile {
		t.Fatal("second Pattern did not recover with an independent tile after budget release")
	}
	if len(cache.entries) != 2 || len(cache.fastPatterns) != 2 ||
		cache.pixels != 8 || budget.usedPixels != 8 {
		t.Fatalf("recovered cache state: entries=%d owners=%d pixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if first.contextualTile(target, identity()) != firstTile {
		t.Fatal("first Pattern did not retain its original tile after second Pattern recovery")
	}

	restore()
	if budget.background != nil || frame.surface != nil || frame.release != nil {
		t.Fatal("nested Background scope did not restore and release its frame")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("nested scope exit leaked Pattern cache state: entries=%d owners=%d pixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for name, pattern := range map[string]*svgPattern{"first": first, "second": second} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("%s Pattern retained references after scope exit", name)
		}
	}
	// The render cache remains open after scope invalidation; its final close
	// must remain safe and must not release either tile a second time.
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Source: pattern_context_cache_nested_failure_test.go
func TestPatternContextCacheNestedBuildFailureRetainsCompletedChildForRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	childKey := patternContextKey{definitionID: "nested-child"}
	parentKey := patternContextKey{definitionID: "nested-parent"}
	childBounds := image.Rect(0, 0, 3, 2)
	parentBounds := image.Rect(0, 0, 4, 3)
	childPixel := color.RGBA{R: 30, G: 90, B: 150, A: 255}

	var firstChild *image.RGBA
	if _, ok := cache.getOrBuild(parentKey, parentBounds, budget, func(parent *image.RGBA) error {
		child, childOK := cache.getOrBuild(childKey, childBounds, budget, func(tile *image.RGBA) error {
			tile.SetRGBA(1, 1, childPixel)
			return nil
		})
		if !childOK || child == nil {
			t.Fatal("nested child tile failed to build")
		}
		firstChild = child
		parent.SetRGBA(0, 0, color.RGBA{A: 255})
		return ErrDocumentTooComplex
	}); ok {
		t.Fatal("parent tile was published after its builder failed")
	}

	if firstChild == nil || len(cache.entries) != 1 || cache.entries[childKey].tile != firstChild {
		t.Fatal("completed nested child was not retained after parent failure")
	}
	if cache.pixels != 6 || budget.usedPixels != 6 || len(cache.entries) != 1 {
		t.Fatalf("after parent failure: entries=%d cachePixels=%d budget=%d; want 1/6/6",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := firstChild.RGBAAt(1, 1); got != childPixel {
		t.Fatalf("nested child changed after parent failure: got %#v want %#v", got, childPixel)
	}

	parentBuilds := 0
	retriedParent, ok := cache.getOrBuild(parentKey, parentBounds, budget, func(parent *image.RGBA) error {
		parentBuilds++
		child, childOK := cache.getOrBuild(childKey, childBounds, budget, func(*image.RGBA) error {
			t.Fatal("completed nested child unexpectedly rebuilt during parent retry")
			return nil
		})
		if !childOK || child != firstChild {
			t.Fatal("parent retry did not reuse the completed nested child")
		}
		parent.SetRGBA(2, 1, color.RGBA{G: 220, A: 255})
		return nil
	})
	if !ok || retriedParent == nil || parentBuilds != 1 {
		t.Fatalf("parent retry: tile=%v ok=%v builds=%d", retriedParent, ok, parentBuilds)
	}
	if got := retriedParent.RGBAAt(2, 1); got != (color.RGBA{G: 220, A: 255}) {
		t.Fatalf("retried parent content = %#v, want opaque green", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 18 || budget.usedPixels != 18 {
		t.Fatalf("after parent retry: entries=%d cachePixels=%d budget=%d; want 2/18/18",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("nested failure/retry close leaked resources: budget=%d cachePixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_nested_frame_ancestor_generation_failure_test.go
func TestPatternCacheReclaimsChangedAncestorGenerationWhenNestedFrameIsActiveAfterBuildFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 8}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "ancestor-generation-fails-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || oldTile == nil {
		t.Fatal("build initial ancestor Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	child := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1, parent: ancestor}

	if tile, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		ancestor.generation++
		budget.background = child
		return errors.New("nested renderer failed after ancestor publication")
	}); ok || tile != nil {
		t.Fatalf("failed build returned tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor entries survived failed nested build: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("stale ancestor fast path survived failed nested build")
	}

	budget.background = ancestor
	currentKey := key
	currentKey.backgroundGeneration = ancestor.generation
	if tile, ok := cache.getOrBuild(currentKey, bounds, budget, nil); !ok || tile == nil {
		t.Fatal("ancestor cache retry failed after failed nested build")
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_nested_frame_ancestor_generation_test.go
func TestPatternCacheReclaimsChangedAncestorGenerationWhenNestedFrameIsActive(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ancestor := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 4,
	}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "ancestor-generation-changes-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 90, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build ancestor-generation Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	child := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
		parent: ancestor,
	}
	if tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 180, A: 255})
		// A nested scope becomes active while an ancestor accumulate
		// publication advances the ancestor's snapshot generation.
		ancestor.generation++
		budget.background = child
		return nil
	}); ok || tile != nil {
		t.Fatalf("build under nested frame published tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor cache survived nested generation change: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("ancestor Pattern fast path survived nested generation change")
	}

	budget.background = ancestor
	currentKey := key
	currentKey.backgroundGeneration = ancestor.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 220, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("ancestor Pattern retry failed after nested frame unwind")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 220, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	cache.close()
	if budget.usedPixels != 0 || len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("cache close leaked resources: reserved=%d entries=%d fast=%d",
			budget.usedPixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_nested_invalidation_test.go
func TestPatternContextCacheInvalidatesAllEntriesForExitedBackgroundFrame(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 4,
		viewportHeight: 4,
	}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
	}
	inner := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 7,
		parent: outer,
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize a Pattern context cache")
	}

	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	keyFor := func(definition string, frame *backgroundContext) patternContextKey {
		t.Helper()
		budget.background = frame
		key, ok := newPatternContextKey(definition, bounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatalf("could not build contextual key %q", definition)
		}
		return key
	}

	outerKey := keyFor("outer-pattern", outer)
	innerKeyA := keyFor("inner-pattern-a", inner)
	innerKeyB := keyFor("inner-pattern-b", inner)

	outerTile, ok := cache.getOrAllocate(outerKey, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate outer-scope Pattern tile")
	}
	innerTileA, ok := cache.getOrAllocate(innerKeyA, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate first inner-scope Pattern tile")
	}
	innerTileB, ok := cache.getOrAllocate(innerKeyB, image.Rect(0, 0, 2, 2), budget)
	if !ok {
		t.Fatal("could not allocate second inner-scope Pattern tile")
	}

	outerPattern := &svgPattern{
		lastContextTile: outerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: outer,
		lastContextBackgroundGeneration: outer.generation,
	}
	innerPatternA := &svgPattern{
		lastContextTile: innerTileA, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	innerPatternB := &svgPattern{
		lastContextTile: innerTileB, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: inner,
		lastContextBackgroundGeneration: inner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{
		outerPattern: {}, innerPatternA: {}, innerPatternB: {},
	}

	if got, want := budget.usedPixels, int64(12); got != want {
		t.Fatalf("reserved pixels before inner exit = %d, want %d", got, want)
	}
	cache.invalidateBackgroundFrame(inner)

	if len(cache.entries) != 1 || cache.entries[outerKey].tile != outerTile {
		t.Fatalf("inner-scope invalidation did not preserve the outer cache entry: entries=%d", len(cache.entries))
	}
	if cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner-scope invalidation retained incorrect pixel reservations: cache=%d budget=%d, want 4",
			cache.pixels, budget.usedPixels)
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner-scope invalidation cleared or changed the outer Pattern fast path")
	}
	for name, pattern := range map[string]*svgPattern{
		"first inner": innerPatternA,
		"second inner": innerPatternB,
	} {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Fatalf("%s Pattern retained an exited Background scope or tile", name)
		}
	}
	if len(cache.fastPatterns) != 1 {
		t.Fatalf("fast-path owner count after inner exit = %d, want 1", len(cache.fastPatterns))
	}
	if _, ok := cache.fastPatterns[outerPattern]; !ok {
		t.Fatal("outer Pattern fast-path owner was removed with the inner owners")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("render close leaked Pattern cache state: budget=%d cache=%p entries=%d owners=%d pixels=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	if outerPattern.lastContextTile != nil || outerPattern.lastContextValid ||
		outerPattern.lastContextCache != nil || outerPattern.lastContextBackground != nil {
		t.Fatal("render close left the outer Pattern fast path retaining a released tile")
	}
}

// Source: pattern_context_cache_panic_generation_transition_test.go
func TestPatternCacheReclaimsStaleGenerationWhenBuildPanicsAfterAdvance(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 5,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	oldKey := patternContextKey{
		definitionID: "panic-generation-owner",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(oldKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 120, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("build original-generation Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	panicKey := patternContextKey{
		definitionID: "panic-after-generation-advance",
		background: frame, backgroundGeneration: frame.generation,
	}
	func() {
		defer func() {
			if recovered := recover(); recovered != "injected nested render panic" {
				t.Fatalf("recovered panic = %v, want injected nested render panic", recovered)
			}
		}()
		cache.getOrBuild(panicKey, bounds, budget, func(dst *image.RGBA) error {
			dst.SetRGBA(1, 1, color.RGBA{G: 200, A: 255})
			frame.generation++
			panic("injected nested render panic")
		})
	}()

	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("panic unwind retained stale cache resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("panic unwind retained the obsolete Pattern fast path")
	}

	currentKey := panicKey
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("current-generation retry failed after panic unwind")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final cache close leaked resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_panic_test.go
func TestPatternContextCacheBuilderPanicReleasesReservationAndAllowsRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-retry"}
	bounds := image.Rect(0, 0, 7, 5)

	func() {
		defer func() {
			if recovered := recover(); recovered == nil {
				t.Fatal("builder panic was unexpectedly swallowed")
			}
		}()
		cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			panic("simulated renderer panic")
		})
	}()

	if budget.usedPixels != 0 {
		t.Fatalf("builder panic leaked %d temporary pixels", budget.usedPixels)
	}
	if cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("builder panic published partial cache state: pixels=%d entries=%d",
			cache.pixels, len(cache.entries))
	}

	want := color.RGBA{R: 17, G: 34, B: 51, A: 255}
	tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(3, 2, want)
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("same key could not be retried after builder panic")
	}
	if got := tile.RGBAAt(3, 2); got != want {
		t.Fatalf("retry tile pixel = %#v, want %#v", got, want)
	}
	if budget.usedPixels != 35 || cache.pixels != 35 || len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting = budget:%d cache:%d entries:%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels after retry", budget.usedPixels)
	}
}

// Source: pattern_context_cache_reuse_test.go
func TestPatternContextCacheCloseIsIdempotentAndReusable(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	firstKey := patternContextKey{definitionID: "first-cache-generation"}
	secondKey := patternContextKey{definitionID: "second-cache-generation"}
	bounds := image.Rect(0, 0, 3, 2)

	firstPixel := color.RGBA{R: 210, A: 255}
	first, ok := cache.getOrBuild(firstKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(1, 1, firstPixel)
		return nil
	})
	if !ok || first == nil {
		t.Fatal("initial cache generation failed to build")
	}
	if budget.usedPixels != 6 || cache.pixels != 6 || len(cache.entries) != 1 {
		t.Fatalf("initial accounting: budget=%d cache=%d entries=%d; want 6/6/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 ||
		cache.buildingDefinitions != nil {
		t.Fatalf("first close retained cache state: budget=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	// Repeated close must not invoke any old reservation release twice.
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("repeated close changed released pixel budget to %d", budget.usedPixels)
	}

	secondPixel := color.RGBA{G: 190, A: 255}
	second, ok := cache.getOrBuild(secondKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 0, secondPixel)
		return nil
	})
	if !ok || second == nil || second == first {
		t.Fatalf("same cache object did not start an independent generation: tile=%p ok=%v", second, ok)
	}
	if got := second.RGBAAt(2, 0); got != secondPixel {
		t.Fatalf("reused cache content = %#v, want %#v", got, secondPixel)
	}
	if budget.usedPixels != 6 || cache.pixels != 6 ||
		len(cache.entries) != 1 {
		t.Fatalf("reused generation accounting: budget=%d cache=%d entries=%d; want 6/6/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 {
		t.Fatalf("final close leaked reused generation: budget=%d cache=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: pattern_context_cache_stale_ancestor_key_child_scope_test.go
func TestPatternCacheRejectsStaleAncestorKeyAndReclaimsItWhileChildIsActive(t *testing.T) {
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 3}
	budget := &temporarySurfaceBudget{background: ancestor}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "stale-ancestor-key-under-child",
		background: ancestor, backgroundGeneration: ancestor.generation,
		backgroundScope: ancestor,
	}
	tile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || tile == nil {
		t.Fatal("build initial ancestor cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: ancestor,
		lastContextBackgroundGeneration: ancestor.generation,
		lastContextBackgroundScope: ancestor,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	ancestor.generation++
	child := &backgroundContext{mode: enableBackgroundNew, available: true, generation: 1, parent: ancestor}
	budget.background = child
	if got, ok := cache.getOrBuild(key, bounds, budget, nil); ok || got != nil {
		t.Fatalf("stale ancestor key under child returned tile=%p ok=%t", got, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale ancestor cache was retained: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("stale ancestor fast path was retained")
	}
	cache.close()
}
