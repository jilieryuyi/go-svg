package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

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
