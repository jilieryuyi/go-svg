package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

// Source: pattern_context_test.go
// Source: pattern_context_test.go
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

// Source: pattern_context_cache_stale_generation_hit_test.go
func TestPatternCacheRejectsCacheHitAfterBackgroundGenerationChanges(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	oldKey := patternContextKey{
		definitionID: "generation-changes-before-cache-hit",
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

	// The key can become stale after it is created but before the cache is
	// queried. A cache hit must not bypass the generation check performed
	// after a newly built tile.
	frame.generation++
	if tile, ok := cache.getOrBuild(oldKey, bounds, budget, nil); ok || tile != nil {
		t.Fatalf("stale cache lookup returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale generation survived lookup: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("stale generation fast path survived cache lookup")
	}

	currentKey := oldKey
	currentKey.backgroundGeneration = frame.generation
	currentTile, ok := cache.getOrAllocate(currentKey, bounds, budget)
	if !ok || currentTile == nil || currentTile == oldTile {
		t.Fatal("current-generation cache allocation did not recover")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("current-generation accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cache close leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_cache_static_definition_teardown_order_test.go
func TestPatternDefinitionReleasePrecedesCacheAndBackgroundTeardown(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		background: &backgroundContext{mode: enableBackgroundAccumulate, value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true}},
	}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: false})
	parent := budget.background
	staticNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "static-release-order", "width": "2", "height": "2",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "userSpaceOnUse",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}}}
	contextualNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "contextual-release-order", "width": "2", "height": "2",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"}}}}
	root := &svgNode{name: "svg", children: []*svgNode{staticNode, contextualNode}}
	ids := map[string]*svgNode{
		"static-release-order": staticNode,
		"contextual-release-order": contextualNode,
	}
	patterns, releasePatterns := buildPatterns(root, nil, ids, budget)
	static := patterns["static-release-order"]
	contextual := patterns["contextual-release-order"]
	if static == nil || static.tile == nil || contextual == nil || !contextual.contextual {
		releasePatterns()
		restore()
		t.Fatal("expected one allocated static tile and one contextual Pattern")
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	if tile := contextual.contextualTile(bounds, identity()); tile == nil {
		releasePatterns()
		restore()
		t.Fatal("failed to build contextual Pattern tile")
	}
	cache := budget.patternContextCacheForRender()
	if budget.usedPixels == 0 || len(cache.entries) == 0 {
		releasePatterns()
		budget.closePatternContextCache()
		restore()
		t.Fatal("expected both static and contextual temporary allocations")
	}

	// renderTree's LIFO defers release the static definitions before closing
	// the contextual cache, then restore the root Background scope.
	releasePatterns()
	staticPixels := int64(static.tile.Bounds().Dx() * static.tile.Bounds().Dy())
	contextualPixels := int64(contextual.lastContextTile.Bounds().Dx() * contextual.lastContextTile.Bounds().Dy())
	if static.tile == nil || budget.usedPixels != staticPixels+contextualPixels {
		t.Fatalf("static Pattern ownership/accounting changed unexpectedly: tile=%v reserved=%d want=%d", static.tile != nil, budget.usedPixels, staticPixels+contextualPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != staticPixels ||
		contextual.lastContextTile != nil || contextual.lastContextCache != nil {
		t.Fatalf("cache teardown did not isolate contextual resources: cache=%p reserved=%d want=%d", budget.patternContexts, budget.usedPixels, staticPixels)
	}
	restore()
	if budget.background != parent || budget.usedPixels != staticPixels {
		t.Fatalf("root scope restore released unrelated static tile or leaked frame: frame=%p reserved=%d wantFrame=%p reserved=%d", budget.background, budget.usedPixels, parent, staticPixels)
	}
	// buildPatterns owns static tile reservations; its release closure is safe
	// to invoke again because each allocation release is one-shot.
	releasePatterns()
	if budget.usedPixels != 0 {
		t.Fatalf("releasing static definitions retained %d temporary pixels", budget.usedPixels)
	}
}

// Source: pattern_context_cache_success_generation_transition_test.go
func TestPatternContextCacheRejectsSuccessfulBuildAcrossBackgroundGeneration(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 32, G: 16, B: 8, A: 255})
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop, generation: 1,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "successful-generation-transition",
		background: frame, backgroundGeneration: frame.generation,
	}

	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("initial Background-generation tile build failed")
	}
	oldPixels := append([]byte(nil), oldTile.Pix...)
	oldGeneration := frame.generation

	contribution := image.NewRGBA(bounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 0, G: 160, B: 40, A: 255})
	if tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		budget.accumulateBackgroundSurface(contribution, 1)
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	}); ok || tile != nil {
		t.Fatalf("build spanning two Background generations was published: tile=%p ok=%t", tile, ok)
	}
	if frame.generation != oldGeneration+1 {
		t.Fatalf("Background generation = %d, want %d", frame.generation, oldGeneration+1)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 160, B: 40, A: 255}) {
		t.Fatalf("accumulated Background pixel = %#v", got)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("stale cache resources survived successful mixed-generation build: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !equalBytes(oldTile.Pix, oldPixels) {
		t.Fatal("generation invalidation mutated the previously published immutable tile")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, backdrop.RGBAAt(0, 0))
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry using the current Background generation failed")
	}
	if got := retried.RGBAAt(0, 0); got != (color.RGBA{R: 0, G: 160, B: 40, A: 255}) {
		t.Fatalf("retried tile pixel = %#v, want latest accumulated Background", got)
	}
	if retried == oldTile || len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry state: reusedOld=%t entries=%d cache=%d reserved=%d",
			retried == oldTile, len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked resources: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_successful_second_generation_transition_test.go
func TestPatternCacheReclaimsPublishedGenerationWhenSuccessfulBuildAdvancesAgain(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 2,
	}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	key := patternContextKey{
		definitionID: "successful-build-second-generation-transition",
		background: frame, backgroundGeneration: frame.generation,
	}
	oldTile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{R: 20, A: 255})
		return nil
	})
	if !ok || oldTile == nil {
		t.Fatal("initial generation-two Pattern tile build failed")
	}
	pattern := &svgPattern{
		lastContextTile: oldTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: frame,
		lastContextBackgroundGeneration: frame.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	secondKey := key
	secondKey.definitionID = "builder-advances-generation"
	if tile, ok := cache.getOrBuild(secondKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{G: 200, A: 255})
		frame.generation++
		return nil
	}); ok || tile != nil {
		t.Fatalf("cross-generation successful build published tile=%p ok=%t", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("generation-two entries survived generation-three transition: entries=%d cache=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("generation-two Pattern fast path survived generation-three transition")
	}

	currentKey := key
	currentKey.backgroundGeneration = frame.generation
	retried, ok := cache.getOrBuild(currentKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("retry with current Background generation failed")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retry pixel = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("retry accounting: entries=%d cache=%d reserved=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final cleanup leaked cache resources: entries=%d fast=%d cache=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_suspended_ancestor_test.go
func TestPatternCacheRejectsSuspendedAncestorKeyWithoutEviction(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	ownerKey := patternContextKey{
		definitionID: "suspended-ancestor-frame",
		background: owner, backgroundGeneration: owner.generation,
	}
	ownerTile, ok := cache.getOrAllocate(ownerKey, bounds, budget)
	if !ok || ownerTile == nil {
		t.Fatal("allocate owner Pattern cache tile")
	}
	pattern := &svgPattern{
		lastContextTile: ownerTile, lastContextValid: true,
		lastContextCache: cache, lastContextBackground: owner,
		lastContextBackgroundGeneration: owner.generation,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	restoreNested := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	nested := budget.background
	if nested == owner || activeBackgroundFrame(budget) != nested {
		t.Fatal("nested Background scope did not become the active frame")
	}

	if tile, ok := cache.getOrBuild(ownerKey, bounds, budget, nil); ok || tile != nil {
		t.Fatalf("suspended ancestor lookup returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 1 || cache.entries[ownerKey].tile != ownerTile ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatal("rejecting a suspended ancestor key evicted its still-live cache entry")
	}
	if pattern.lastContextTile != ownerTile || !pattern.lastContextValid ||
		pattern.lastContextCache != cache || pattern.lastContextBackground != owner ||
		pattern.lastContextBackgroundGeneration != owner.generation ||
		len(cache.fastPatterns) != 1 {
		t.Fatal("rejecting a suspended ancestor key cleared its reusable fast path")
	}

	restoreNested()
	if budget.background != owner || activeBackgroundFrame(budget) != owner {
		t.Fatal("nested Background scope did not restore the owner frame")
	}
	if tile, ok := cache.getOrBuild(ownerKey, bounds, budget, nil); !ok || tile != ownerTile {
		t.Fatal("owner Pattern tile was not reusable after nested scope exit")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d fast=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: pattern_context_cache_test.go
func TestPatternContextKeyPreservesExactTargetContext(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportOriginX: 1.25, viewportOriginY: -2.5,
		viewportWidth: 320, viewportHeight: 240,
	}
	bounds := floatBounds{minX: 10.125, minY: 20.25, maxX: 40.5, maxY: 60.75, valid: true}
	transform := matrix{a: 2, b: .25, c: -.5, d: 3, e: 4, f: 5}
	key, ok := newPatternContextKey("pattern-a", bounds, transform, budget, 1.5, 1.5)
	if !ok {
		t.Fatal("valid target context rejected")
	}
	same, ok := newPatternContextKey("pattern-a", bounds, transform, budget, 1.5, 1.5)
	if !ok || same != key {
		t.Fatal("identical target context did not produce a stable key")
	}
	changed := bounds
	changed.minX += .0001
	other, ok := newPatternContextKey("pattern-a", changed, transform, budget, 1.5, 1.5)
	if !ok || other == key {
		t.Fatal("fractional target-bound change aliased the cache key")
	}
	other, ok = newPatternContextKey("pattern-b", bounds, transform, budget, 1.5, 1.5)
	if !ok || other == key {
		t.Fatal("different pattern definition aliased the cache key")
	}
}

func TestPatternContextCacheReusesAndReleasesTiles(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "pattern-a"}
	first, ok := cache.getOrAllocate(key, image.Rect(0, 0, 8, 4), budget)
	if !ok || first == nil {
		t.Fatal("failed to allocate contextual tile")
	}
	first.Set(2, 1, color.Black)
	second, ok := cache.getOrAllocate(key, image.Rect(0, 0, 8, 4), budget)
	if !ok || second != first || color.RGBAModel.Convert(second.At(2, 1)) != color.RGBA{A: 255} {
		t.Fatal("cache did not reuse the original tile")
	}
	if budget.usedPixels != 32 || cache.pixels != 32 {
		t.Fatalf("allocated pixels = budget:%d cache:%d, want 32 each", budget.usedPixels, cache.pixels)
	}
	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close did not release resources: budget=%d cache=%d entries=%d", budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

func TestPatternContextCacheEnforcesEntryAndPixelBudgets(t *testing.T) {
	t.Run("aggregate pixels", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := &patternContextCache{}
		if _, ok := cache.getOrAllocate(patternContextKey{definitionID: "one"}, image.Rect(0, 0, maxPatternContextCachePixels, 1), budget); !ok {
			t.Fatal("allocation at exact pixel limit rejected")
		}
		if _, ok := cache.getOrAllocate(patternContextKey{definitionID: "two"}, image.Rect(0, 0, 1, 1), budget); ok {
			t.Fatal("allocation beyond aggregate pixel limit accepted")
		}
		cache.close()
		if budget.usedPixels != 0 {
			t.Fatalf("budget after close = %d, want 0", budget.usedPixels)
		}
	})
	t.Run("entry count", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := &patternContextCache{}
		for i := 0; i < maxPatternContextCacheEntries; i++ {
			key := patternContextKey{values: [16]uint64{uint64(i + 1)}}
			if _, ok := cache.getOrAllocate(key, image.Rect(0, 0, 1, 1), budget); !ok {
				t.Fatalf("entry %d unexpectedly rejected", i)
			}
		}
		if _, ok := cache.getOrAllocate(patternContextKey{values: [16]uint64{999}}, image.Rect(0, 0, 1, 1), budget); ok {
			t.Fatal("entry beyond cache limit accepted")
		}
		cache.close()
	})
	t.Run("invalid rectangle", func(t *testing.T) {
		cache := &patternContextCache{}
		if _, ok := cache.getOrAllocate(patternContextKey{}, image.Rect(4, 0, 3, 1), &temporarySurfaceBudget{}); ok {
			t.Fatal("negative-width rectangle accepted")
		}
	})
}

func TestPatternContextCacheRejectsMismatchedBoundsForSameKey(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "same-key"}
	first, ok := cache.getOrAllocate(key, image.Rect(0, 0, 4, 4), budget)
	if !ok || first == nil {
		t.Fatal("initial allocation failed")
	}
	if tile, ok := cache.getOrAllocate(key, image.Rect(0, 0, 8, 2), budget); ok || tile != nil {
		t.Fatal("same key with different dimensions reused an incompatible tile")
	}
	if budget.usedPixels != 16 || cache.pixels != 16 {
		t.Fatalf("mismatched lookup changed allocation: budget=%d cache=%d", budget.usedPixels, cache.pixels)
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after close = %d, want 0", budget.usedPixels)
	}
}

func TestPatternContextKeyIncludesEveryTargetInput(t *testing.T) {
	baseBudget := &temporarySurfaceBudget{
		viewportOriginX: 2.5, viewportOriginY: -3.25,
		viewportWidth: 320, viewportHeight: 240,
	}
	baseBounds := floatBounds{minX: 1.25, minY: 2.5, maxX: 30.75, maxY: 40.125, valid: true}
	baseTransform := matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 7, f: -9}
	base, ok := newPatternContextKey("pattern", baseBounds, baseTransform, baseBudget, 1.25, 2.5)
	if !ok {
		t.Fatal("base target context rejected")
	}

	tests := []struct {
		name string
		bounds floatBounds
		transform matrix
		budget *temporarySurfaceBudget
		scaleX, scaleY float64
	}{
		{name: "min x", bounds: floatBounds{minX: 1.5, minY: 2.5, maxX: 30.75, maxY: 40.125, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "min y", bounds: floatBounds{minX: 1.25, minY: 2.75, maxX: 30.75, maxY: 40.125, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "max x", bounds: floatBounds{minX: 1.25, minY: 2.5, maxX: 31, maxY: 40.125, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "max y", bounds: floatBounds{minX: 1.25, minY: 2.5, maxX: 30.75, maxY: 40.5, valid: true}, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix a", bounds: baseBounds, transform: matrix{a: 1.75, b: 0.25, c: -0.5, d: 2, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix b", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.5, c: -0.5, d: 2, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix c", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.75, d: 2, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix d", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.5, d: 2.25, e: 7, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix e", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 7.5, f: -9}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "matrix f", bounds: baseBounds, transform: matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 7, f: -9.5}, budget: baseBudget, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport origin x", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.75, viewportOriginY: -3.25, viewportWidth: 320, viewportHeight: 240}, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport origin y", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.5, viewportOriginY: -3.5, viewportWidth: 320, viewportHeight: 240}, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport width", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.5, viewportOriginY: -3.25, viewportWidth: 321, viewportHeight: 240}, scaleX: 1.25, scaleY: 2.5},
		{name: "viewport height", bounds: baseBounds, transform: baseTransform, budget: &temporarySurfaceBudget{viewportOriginX: 2.5, viewportOriginY: -3.25, viewportWidth: 320, viewportHeight: 241}, scaleX: 1.25, scaleY: 2.5},
		{name: "scale x", bounds: baseBounds, transform: baseTransform, budget: baseBudget, scaleX: 1.5, scaleY: 2.5},
		{name: "scale y", bounds: baseBounds, transform: baseTransform, budget: baseBudget, scaleX: 1.25, scaleY: 2.75},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := newPatternContextKey("pattern", tt.bounds, tt.transform, tt.budget, tt.scaleX, tt.scaleY)
			if !ok {
				t.Fatal("modified target context rejected")
			}
			if got == base {
				t.Fatal("changed target input did not change cache key")
			}
		})
	}
}

func TestPatternContextKeyRejectsOverflowingTargetDimensions(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 100}
	transform := identity()
	tests := []struct {
		name string
		bounds floatBounds
	}{
		{
			name: "width overflow",
			bounds: floatBounds{minX: -math.MaxFloat64, minY: 0, maxX: math.MaxFloat64, maxY: 1, valid: true},
		},
		{
			name: "height overflow",
			bounds: floatBounds{minX: 0, minY: -math.MaxFloat64, maxX: 1, maxY: math.MaxFloat64, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.bounds.usable() {
				t.Fatal("test bounds should have finite endpoints and positive extents")
			}
			if _, ok := newPatternContextKey("pattern", tt.bounds, transform, budget, 1, 1); ok {
				t.Fatal("overflowing target dimension accepted into cache key")
			}
		})
	}
}

func TestPatternContentTransformRejectsOverflowingTargetDimensions(t *testing.T) {
	pattern := &svgPattern{contentUnits: "objectBoundingBox"}
	tests := []struct {
		name   string
		bounds floatBounds
	}{
		{
			name:   "width overflow",
			bounds: floatBounds{minX: -math.MaxFloat64, minY: 0, maxX: math.MaxFloat64, maxY: 1, valid: true},
		},
		{
			name:   "height overflow",
			bounds: floatBounds{minX: 0, minY: -math.MaxFloat64, maxX: 1, maxY: math.MaxFloat64, valid: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.bounds.usable() {
				t.Fatal("test bounds should have finite endpoints and positive extents")
			}
			if _, ok := pattern.contentTransformForTarget(tt.bounds, identity()); ok {
				t.Fatal("overflowing target dimension accepted for objectBoundingBox content")
			}
		})
	}
}

func TestPatternContextCacheBuildPublishesOnlyCompletedTiles(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "transactional"}
	bounds := image.Rect(0, 0, 6, 5)

	t.Run("failed builder releases reservation and remains retryable", func(t *testing.T) {
		calls := 0
		if tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			calls++
			tile.Set(1, 1, color.RGBA{R: 255, A: 255})
			return ErrDocumentTooComplex
		}); ok || tile != nil {
			t.Fatal("failed contextual build was published")
		}
		if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
			t.Fatalf("failed build leaked cache state: budget=%d pixels=%d entries=%d", budget.usedPixels, cache.pixels, len(cache.entries))
		}
		tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			calls++
			tile.Set(2, 2, color.RGBA{G: 255, A: 255})
			return nil
		})
		if !ok || tile == nil || calls != 2 {
			t.Fatalf("retry after failed build: tile=%v ok=%v calls=%d", tile, ok, calls)
		}
		if got := tile.RGBAAt(2, 2); got.G != 255 || got.A != 255 {
			t.Fatalf("completed tile content missing: %#v", got)
		}
		// The failed builder wrote an opaque red pixel before returning an
		// error. That unpublished partial content must not survive into the
		// successful retry, even if the allocator reuses the same storage.
		if got := tile.RGBAAt(1, 1); got != (color.RGBA{}) {
			t.Fatalf("failed builder's partial pixel leaked into retried tile: %#v", got)
		}
	})

	t.Run("cached tile is not rebuilt", func(t *testing.T) {
		calls := 0
		first, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			calls++
			return nil
		})
		if !ok {
			t.Fatal("initial cache lookup failed")
		}
		second, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			calls++
			return nil
		})
		if !ok || second != first || calls != 0 {
			t.Fatalf("cache hit rebuilt tile: same=%v calls=%d", second == first, calls)
		}
	})
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels", budget.usedPixels)
	}
}

func TestPatternContextCacheRejectsFailedBuilderWithoutConsumingEntryLimit(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	for i := 0; i < maxPatternContextCacheEntries; i++ {
		key := patternContextKey{definitionID: "failed"}
		key.values[0] = uint64(i + 1)
		if _, ok := cache.getOrBuild(key, image.Rect(0, 0, 1, 1), budget, func(*image.RGBA) error {
			return ErrDocumentTooComplex
		}); ok {
			t.Fatalf("failed builder %d unexpectedly published", i)
		}
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed builds consumed bounded resources: entries=%d pixels=%d budget=%d", len(cache.entries), cache.pixels, budget.usedPixels)
	}
	key := patternContextKey{definitionID: "success"}
	if _, ok := cache.getOrBuild(key, image.Rect(0, 0, 1, 1), budget, func(*image.RGBA) error { return nil }); !ok {
		t.Fatal("failed builds consumed cache entry capacity")
	}
	cache.close()
}

func TestTemporarySurfaceBudgetOwnsPatternContextCacheLifecycle(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	first := budget.patternContextCacheForRender()
	second := budget.patternContextCacheForRender()
	if first == nil || second != first {
		t.Fatal("render operation did not reuse its Pattern context cache")
	}
	if _, ok := first.getOrAllocate(patternContextKey{definitionID: "lifetime"}, image.Rect(0, 0, 3, 7), budget); !ok {
		t.Fatal("failed to allocate render-scoped contextual tile")
	}
	if budget.usedPixels != 21 {
		t.Fatalf("temporary pixel reservation = %d, want 21", budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil {
		t.Fatalf("render-scoped cache was not released: pixels=%d cache=%v", budget.usedPixels, budget.patternContexts)
	}
	// Closing is intentionally idempotent so all render exit paths can defer it.
	budget.closePatternContextCache()
}

func TestPatternContextRasterBoundsTransformsAndClipsTarget(t *testing.T) {
	clip := image.Rect(0, 0, 100, 80)
	bounds := floatBounds{minX: 10, minY: 20, maxX: 30, maxY: 40, valid: true}
	tests := []struct {
		name string
		transform matrix
		want image.Rectangle
	}{
		{name: "identity", transform: identity(), want: image.Rect(10, 20, 30, 40)},
		{name: "translation", transform: matrix{a: 1, d: 1, e: 5, f: -3}, want: image.Rect(15, 17, 35, 37)},
		{name: "rotation", transform: matrix{a: 0, b: 1, c: -1, d: 0, e: 60}, want: image.Rect(20, 10, 40, 30)},
		{name: "skew", transform: matrix{a: 1, b: .5, c: .25, d: 1}, want: image.Rect(15, 25, 40, 55)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternContextRasterBounds(bounds, tt.transform, clip)
			if tt.want.Empty() {
				if ok {
					t.Fatalf("unexpected visible region %v", got)
				}
				return
			}
			if !ok || got != tt.want {
				t.Fatalf("raster bounds = %v, %v; want %v", got, ok, tt.want)
			}
		})
	}
}

func TestPatternContextRasterBoundsRejectsInvalidAndOffCanvasTargets(t *testing.T) {
	clip := image.Rect(0, 0, 64, 64)
	valid := floatBounds{minX: 1, minY: 2, maxX: 8, maxY: 9, valid: true}
	if got, ok := patternContextRasterBounds(valid, matrix{a: math.NaN(), d: 1}, clip); ok {
		t.Fatalf("non-finite transform produced bounds %v", got)
	}
	if got, ok := patternContextRasterBounds(valid, matrix{a: 1, d: 1, e: 1e300, f: 1e300}, clip); ok {
		t.Fatalf("off-canvas target produced bounds %v", got)
	}
	if got, ok := patternContextRasterBounds(floatBounds{}, identity(), clip); ok {
		t.Fatalf("invalid geometry produced bounds %v", got)
	}
	if got, ok := patternContextRasterBounds(valid, identity(), image.Rectangle{}); ok {
		t.Fatalf("empty clip produced bounds %v", got)
	}
}

func TestPatternContextRasterBoundsClampsBeforeIntegerConversion(t *testing.T) {
	clip := image.Rect(-20, -10, 30, 40)
	bounds := floatBounds{minX: -1e300, minY: -1e300, maxX: 1e300, maxY: 1e300, valid: true}
	got, ok := patternContextRasterBounds(bounds, identity(), clip)
	if !ok || got != clip {
		t.Fatalf("clamped raster bounds = %v, %v; want %v", got, ok, clip)
	}
}

func TestPatternContextRasterBoundsPreservesNonZeroClipOrigin(t *testing.T) {
	clip := image.Rect(40, -30, 140, 70)
	bounds := floatBounds{minX: 1.25, minY: 2.5, maxX: 8.75, maxY: 9.125, valid: true}
	target := matrix{a: 2, b: .25, c: -.5, d: 1.5, e: 38, f: -35}
	want := image.Rect(40, -31, 55, -19)
	got, ok := patternContextRasterBounds(bounds, target, clip)
	if !ok || got != want {
		t.Fatalf("raster bounds = %v, %v; want %v", got, ok, want)
	}
}

func TestContextualPatternTileIsMemoizedForActiveTarget(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "contextual",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("contextual tile build failed")
	}
	second := pattern.contextualTile(bounds, identity())
	if second != first {
		t.Fatal("identical active target did not reuse the memoized tile")
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 {
		t.Fatalf("context cache entries = %v, want exactly one", cache)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("budget after cache close = %d, want 0", budget.usedPixels)
	}
}

func TestContextualPatternRenderFailureReleasesReservation(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "broken",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "-1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("invalid child geometry unexpectedly produced a contextual tile")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed build leaked %d temporary pixels", budget.usedPixels)
	}
	if cache := budget.patternContexts; cache != nil && (len(cache.entries) != 0 || cache.pixels != 0) {
		t.Fatalf("failed build polluted cache: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	budget.closePatternContextCache()
}

func TestContextualPatternBudgetExhaustionDoesNotCachePartialTile(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 8}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "over-budget",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile exceeding the temporary pixel budget was accepted")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("budget after rejected allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if cache := budget.patternContexts; cache != nil && (len(cache.entries) != 0 || cache.pixels != 0) {
		t.Fatalf("budget failure polluted cache: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	budget.usedPixels = 0
	budget.closePatternContextCache()
}


func TestContextualPatternBudgetExhaustionCanRetrySameTarget(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels - 8}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "retry-after-budget",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile exceeding the temporary pixel budget was accepted")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("budget after rejected allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if cache := budget.patternContexts; cache != nil && (len(cache.entries) != 0 || cache.pixels != 0) {
		t.Fatalf("budget failure published a partial cache entry: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextValid || pattern.lastContextTile != nil {
		t.Fatal("budget failure was memoized as a successful active context")
	}

	// Simulate another temporary surface being released within the same render.
	budget.usedPixels = 0
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("same target could not be retried after temporary capacity became available")
	}
	if got := tile.RGBAAt(0, 0); got.R != 255 || got.A != 255 {
		t.Fatalf("retried contextual tile has unexpected content: %#v", got)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 || cache.pixels != 16 {
		t.Fatalf("successful retry was not published exactly once: cache=%v", cache)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close leaked %d temporary pixels after retry", budget.usedPixels)
	}
}


func TestPatternContextCachePreservesNonZeroRasterOrigin(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "offset-raster"}
	bounds := image.Rect(40, -30, 44, -27)

	first, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		if tile.Bounds() != bounds {
			t.Fatalf("builder bounds = %v, want %v", tile.Bounds(), bounds)
		}
		tile.Set(bounds.Min.X, bounds.Min.Y, color.RGBA{R: 255, A: 255})
		tile.Set(bounds.Max.X-1, bounds.Max.Y-1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || first == nil {
		t.Fatal("failed to build tile with a non-zero raster origin")
	}
	if first.Bounds() != bounds {
		t.Fatalf("cached tile bounds = %v, want %v", first.Bounds(), bounds)
	}
	if got := first.RGBAAt(bounds.Min.X, bounds.Min.Y); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("top-left offset pixel = %#v", got)
	}
	if got := first.RGBAAt(bounds.Max.X-1, bounds.Max.Y-1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("bottom-right offset pixel = %#v", got)
	}

	second, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("cache hit unexpectedly rebuilt the offset tile")
		return nil
	})
	if !ok || second != first {
		t.Fatal("identical offset raster context did not reuse its tile")
	}

	mismatchedOrigin := image.Rect(41, -30, 45, -27)
	if tile, ok := cache.getOrBuild(key, mismatchedOrigin, budget, nil); ok || tile != nil {
		t.Fatal("same-sized raster with a different origin reused an incompatible tile")
	}
	if cache.pixels != 12 || budget.usedPixels != 12 {
		t.Fatalf("offset cache lookup changed accounting: entries=%d cache pixels=%d budget=%d", len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("closing offset cache leaked resources: entries=%d cache pixels=%d budget=%d", len(cache.entries), cache.pixels, budget.usedPixels)
	}
}


func TestPatternContentTransformForRasterAccountsForOffsetOrigin(t *testing.T) {
	target := matrix{a: 2, b: 0.5, c: -0.25, d: 3, e: 100, f: -40}
	raster := image.Rect(30, -12, 80, 48)
	bounds := floatBounds{minX: 4, minY: 5, maxX: 14, maxY: 15, valid: true}

	tests := []struct {
		name         string
		contentUnits string
		point        [2]float64
		want         [2]float64
	}{
		{
			name:         "user space content",
			contentUnits: "userSpaceOnUse",
			point:        [2]float64{4, 5},
			// target*(4,5) = (106.75,-23); subtract raster.Min.
			want: [2]float64{76.75, -11},
		},
		{
			name:         "object bounding box content",
			contentUnits: "objectBoundingBox",
			point:        [2]float64{0.5, 0.5},
			// bounds maps (0.5,0.5) to (9,10), then target to
			// (115.5,-5.5); subtract raster.Min.
			want: [2]float64{85.5, 6.5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := &svgPattern{contentUnits: tt.contentUnits}
			transform, ok := pattern.contentTransformForRaster(bounds, target, raster)
			if !ok {
				t.Fatal("content transform rejected valid offset raster")
			}
			gotX, gotY := transform.point(tt.point[0], tt.point[1])
			if math.Abs(gotX-tt.want[0]) > 1e-9 || math.Abs(gotY-tt.want[1]) > 1e-9 {
				t.Fatalf("offset raster mapping = (%g,%g), want (%g,%g)", gotX, gotY, tt.want[0], tt.want[1])
			}
		})
	}
}

func TestPatternContentTransformForRasterRejectsEmptyRasterAndOverflow(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 3, valid: true}
	pattern := &svgPattern{contentUnits: "userSpaceOnUse"}
	if _, ok := pattern.contentTransformForRaster(bounds, identity(), image.Rectangle{}); ok {
		t.Fatal("empty raster bounds accepted")
	}
	overflowingPattern := &svgPattern{contentUnits: "objectBoundingBox"}
	if _, ok := overflowingPattern.contentTransformForRaster(bounds, matrix{a: math.MaxFloat64, d: 1}, image.Rect(-1, 0, 2, 3)); ok {
		t.Fatal("overflowing object-bounds transform accepted")
	}
}


func TestContextualPatternAffineBudgetFailureCanRetrySameTarget(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 32, viewportHeight: 24,
		usedPixels: maxTemporarySurfacePixels - 8,
	}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "affine-retry",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.5", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	bounds := floatBounds{minX: 2, minY: 3, maxX: 10, maxY: 7, valid: true}
	target := matrix{a: 1, b: 0.25, c: 0.5, d: 1, e: 6, f: 9}

	if tile := pattern.contextualTile(bounds, target); tile != nil {
		t.Fatal("affine contextual tile exceeding the temporary pixel budget was accepted")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-8 {
		t.Fatalf("budget after rejected affine allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels-8)
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("failed affine build left published cache state: %#v", cache)
	}
	if pattern.lastContextValid || pattern.lastContextTile != nil {
		t.Fatal("failed affine build was memoized as a completed contextual tile")
	}

	// Release the competing temporary surface, then retry with exactly the
	// same target bounds and affine matrix in the same render scope.
	budget.usedPixels = 0
	tile := pattern.contextualTile(bounds, target)
	if tile == nil {
		t.Fatal("same affine target could not be retried after budget became available")
	}
	if got := tile.RGBAAt(8, 12); got.R < 240 || got.A < 240 {
		t.Fatalf("retried affine tile has unexpected content at mapped content origin: %#v", got)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 {
		t.Fatalf("successful affine retry was not published exactly once: %#v", cache)
	}
	if !pattern.lastContextValid || pattern.lastContextTile != tile {
		t.Fatal("successful affine retry did not publish its fast-path context")
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing affine retry cache leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestContextualPatternCacheSeparatesTargetBoundsAndCTM(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 64, viewportHeight: 64}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 4, scaleY: 4,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "same-definition-different-targets",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.25", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	boundsA := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	boundsB := floatBounds{minX: 0, minY: 0, maxX: 12, maxY: 4, valid: true}

	first := pattern.contextualTile(boundsA, identity())
	if first == nil {
		t.Fatal("initial target context failed to build")
	}
	if got := first.RGBAAt(7, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("first target content missing at expected pixel: %#v", got)
	}
	if got := first.RGBAAt(9, 2); got.A != 0 {
		t.Fatalf("first target content unexpectedly exceeded its mapped width: %#v", got)
	}

	// Same Pattern definition and CTM, but different object bounds must
	// rasterize the objectBoundingBox content at a different tile extent.
	second := pattern.contextualTile(boundsB, identity())
	if second == nil || second == first {
		t.Fatal("different target bounds reused the first contextual tile")
	}
	if got := second.RGBAAt(9, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("second target content did not reflect its wider object bounds: %#v", got)
	}

	// Keep the geometry bounds fixed while changing the target CTM. Even
	// though this fixture's tile-local content is unchanged, its exact render
	// context must not alias the prior cache entry.
	third := pattern.contextualTile(boundsB, matrix{a: 1, d: 1, e: 3, f: -2})
	if third == nil || third == second {
		t.Fatal("different target CTM reused an incompatible contextual cache entry")
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 3 {
		t.Fatalf("context cache entries = %v, want three distinct target contexts", cache)
	}

	// Repeating each exact context must hit its own entry, not the most recent
	// tile merely because the Pattern object has a single-entry fast path.
	if got := pattern.contextualTile(boundsA, identity()); got != first {
		t.Fatal("returning to first target context did not reuse its own cached tile")
	}
	if got := pattern.contextualTile(boundsB, identity()); got != second {
		t.Fatal("returning to second target context did not reuse its own cached tile")
	}
	if got := pattern.contextualTile(boundsB, matrix{a: 1, d: 1, e: 3, f: -2}); got != third {
		t.Fatal("returning to transformed target context did not reuse its own cached tile")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing target-context cache leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestPatternContextCacheFailurePreservesOtherCompletedEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	goodKey := patternContextKey{definitionID: "completed-before-failure"}
	failedKey := patternContextKey{definitionID: "independent-failure"}
	bounds := image.Rect(0, 0, 4, 3)
	want := color.RGBA{R: 90, G: 40, B: 10, A: 255}

	completed, ok := cache.getOrBuild(goodKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(1, 1, want)
		return nil
	})
	if !ok || completed == nil {
		t.Fatal("initial completed entry failed to build")
	}
	if budget.usedPixels != 12 || cache.pixels != 12 {
		t.Fatalf("initial accounting: budget=%d cache=%d, want 12 each", budget.usedPixels, cache.pixels)
	}

	if tile, ok := cache.getOrBuild(failedKey, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 1, color.RGBA{B: 255, A: 255})
		return ErrDocumentTooComplex
	}); ok || tile != nil {
		t.Fatal("independent failed entry was published")
	}
	if len(cache.entries) != 1 || cache.entries[goodKey].tile != completed ||
		cache.pixels != 12 || budget.usedPixels != 12 || len(cache.entries) != 1 {
		t.Fatalf("failed build disturbed completed entry or accounting: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := completed.RGBAAt(1, 1); got != want {
		t.Fatalf("previous completed tile changed after independent failure: got %#v want %#v", got, want)
	}

	calls := 0
	retried, ok := cache.getOrBuild(failedKey, bounds, budget, func(tile *image.RGBA) error {
		calls++
		tile.SetRGBA(2, 1, color.RGBA{B: 255, A: 255})
		return nil
	})
	if !ok || retried == nil || calls != 1 {
		t.Fatalf("independent failed key retry: tile=%v ok=%v calls=%d", retried, ok, calls)
	}
	if got := retried.RGBAAt(2, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("retried tile pixel = %#v", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 24 || budget.usedPixels != 24 {
		t.Fatalf("post-retry accounting: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("cache close failed to release mixed success/failure lifecycle: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCacheBuilderPanicReleasesReservationAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-then-retry"}
	bounds := image.Rect(0, 0, 5, 4)

	func() {
		defer func() {
			if recovered := recover(); recovered != "pattern builder panic" {
				t.Fatalf("builder panic = %v, want %q", recovered, "pattern builder panic")
			}
		}()
		cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
			tile.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
			panic("pattern builder panic")
		})
	}()

	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 {
		t.Fatalf("panic leaked cache reservation or publication: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	retried, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.SetRGBA(2, 2, color.RGBA{G: 255, A: 255})
		return nil
	})
	if !ok || retried == nil {
		t.Fatal("cache could not retry same key after builder panic")
	}
	if got := retried.RGBAAt(1, 1); got != (color.RGBA{}) {
		t.Fatalf("panicking builder's partial pixel leaked into retry: %#v", got)
	}
	if got := retried.RGBAAt(2, 2); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("retried tile content = %#v, want opaque green", got)
	}
	if budget.usedPixels != 20 || cache.pixels != 20 ||
		len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 {
		t.Fatalf("cache close after panic/retry leaked state: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCacheEntryLimitPreservesCompletedTiles(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	keys := make([]patternContextKey, maxPatternContextCacheEntries)

	for i := range keys {
		keys[i] = patternContextKey{values: [16]uint64{uint64(i + 1)}}
		want := color.RGBA{R: uint8(i + 1), G: 40, B: 80, A: 255}
		tile, ok := cache.getOrBuild(keys[i], bounds, budget, func(dst *image.RGBA) error {
			dst.SetRGBA(0, 0, want)
			return nil
		})
		if !ok || tile == nil {
			t.Fatalf("entry %d failed before reaching configured limit", i)
		}
	}

	if len(cache.entries) != maxPatternContextCacheEntries ||
		cache.pixels != maxPatternContextCacheEntries*4 ||
		budget.usedPixels != maxPatternContextCacheEntries*4 {
		t.Fatalf("full-cache accounting: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	extraKey := patternContextKey{values: [16]uint64{uint64(maxPatternContextCacheEntries + 1)}}
	if tile, ok := cache.getOrBuild(extraKey, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, color.RGBA{A: 255})
		return nil
	}); ok || tile != nil {
		t.Fatal("cache admitted an entry beyond its configured limit")
	}

	for i, key := range keys {
		tile, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			t.Fatal("completed cache entry unexpectedly rebuilt")
			return nil
		})
		want := color.RGBA{R: uint8(i + 1), G: 40, B: 80, A: 255}
		if !ok || tile == nil || tile.RGBAAt(0, 0) != want {
			t.Fatalf("completed entry %d was evicted or modified: tile=%v ok=%v", i, tile, ok)
		}
	}

	if len(cache.entries) != maxPatternContextCacheEntries ||
		cache.pixels != maxPatternContextCacheEntries*4 ||
		budget.usedPixels != maxPatternContextCacheEntries*4 {
		t.Fatalf("rejected overflow changed cache ownership: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("closing saturated cache leaked state: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextCachePixelLimitPreservesCompletedTile(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "pixel-budget-complete"}
	bounds := image.Rect(0, 0, maxPatternContextCachePixels, 1)
	want := color.RGBA{R: 25, G: 100, B: 175, A: 255}

	tile, ok := cache.getOrBuild(key, bounds, budget, func(dst *image.RGBA) error {
		dst.SetRGBA(0, 0, want)
		dst.SetRGBA(dst.Bounds().Max.X-1, 0, want)
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("allocation at exact aggregate pixel limit rejected")
	}
	if cache.pixels != maxPatternContextCachePixels || budget.usedPixels != maxPatternContextCachePixels {
		t.Fatalf("exact-limit accounting: cache=%d budget=%d", cache.pixels, budget.usedPixels)
	}

	extraKey := patternContextKey{definitionID: "pixel-budget-overflow"}
	if extra, ok := cache.getOrBuild(extraKey, image.Rect(0, 0, 1, 1), budget, nil); ok || extra != nil {
		t.Fatal("allocation beyond aggregate pixel limit accepted")
	}

	reused, ok := cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
		t.Fatal("completed tile unexpectedly rebuilt after pixel-budget rejection")
		return nil
	})
	if !ok || reused != tile || reused.RGBAAt(0, 0) != want ||
		reused.RGBAAt(bounds.Max.X-1, 0) != want {
		t.Fatalf("pixel-budget rejection disturbed completed tile: tile=%p reused=%p ok=%v", tile, reused, ok)
	}
	if len(cache.entries) != 1 || cache.pixels != maxPatternContextCachePixels ||
		budget.usedPixels != maxPatternContextCachePixels {
		t.Fatalf("rejected allocation changed ownership: entries=%d pixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("closing pixel-saturated cache leaked state: budget=%d pixels=%d entries=%d",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
}


func TestPatternContextKeyIsolatesBackgroundSnapshotIdentityAndGeneration(t *testing.T) {
	bounds := floatBounds{minX: 1, minY: 2, maxX: 5, maxY: 6, valid: true}
	transform := identity()
	firstFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		background: firstFrame,
	}
	base, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok {
		t.Fatal("valid background snapshot context rejected")
	}

	otherFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 8, 8)),
	}
	budget.background = otherFrame
	other, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok || other == base {
		t.Fatal("distinct Background snapshot frame reused a contextual Pattern key")
	}

	budget.background = firstFrame
	contribution := image.NewRGBA(image.Rect(0, 0, 8, 8))
	contribution.SetRGBA(2, 2, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	updated, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok || updated == base {
		t.Fatal("updated pixels in the same Background frame reused a stale contextual Pattern key")
	}

	// A disabled or unavailable nearest new scope must not inherit a more
	// distant ancestor's snapshot identity.
	ancestor := &backgroundContext{mode: enableBackgroundNew, available: true}
	unavailable := &backgroundContext{parent: ancestor, mode: enableBackgroundNew, available: false}
	budget.background = unavailable
	withoutBackground, ok := newPatternContextKey("background-sensitive", bounds, transform, budget, 1, 1)
	if !ok || withoutBackground.background != nil {
		t.Fatal("unavailable nearest Background scope exposed an ancestor snapshot in the cache key")
	}
}

// Source: pattern_context_cache_unavailable_scope_lifecycle_test.go
func TestPatternCacheReleasesUnavailableBackgroundScopeOnExit(t *testing.T) {
	frame := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	floatBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key, ok := newPatternContextKey("unavailable-scope-lifecycle", floatBounds, identity(), budget, 1, 1)
	if !ok || key.background != nil || key.backgroundScope != frame {
		t.Fatal("key did not retain unavailable Background scope identity")
	}

	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, nil)
	if !ok || tile == nil {
		t.Fatal("cache unavailable-scope Pattern tile")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("initial cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	cache.invalidateBackgroundFrame(frame)
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("unavailable-scope exit retained cache resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.fastPatterns) != 0 || pattern.lastContextTile != nil ||
		pattern.lastContextValid || pattern.lastContextCache != nil ||
		pattern.lastContextBackground != nil || pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("unavailable-scope exit retained a Pattern fast-path reference")
	}
	cache.close()
}

func TestPatternCacheCloseClearsFastPathBeforeUnavailableScopeUnwinds(t *testing.T) {
	frame := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: frame}
	cache := &patternContextCache{}
	bounds := image.Rect(0, 0, 2, 2)
	key := patternContextKey{
		definitionID: "unavailable-scope-close-order",
		backgroundScope: frame,
	}
	tile, ok := cache.getOrBuild(key, bounds, budget, nil)
	if !ok || tile == nil {
		t.Fatal("build Pattern tile in unavailable Background scope")
	}
	pattern := &svgPattern{
		lastContextTile: tile, lastContextValid: true,
		lastContextCache: cache, lastContextBackgroundScope: frame,
	}
	cache.fastPatterns = map[*svgPattern]struct{}{pattern: {}}

	// Render teardown closes the render-scoped cache before deferred root
	// Background-scope restoration runs. The Pattern must not retain the
	// released tile during that interval.
	cache.close()
	if budget.background != frame {
		t.Fatal("closing Pattern cache unexpectedly changed the active Background scope")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("cache close left a Pattern fast path pointing at the released tile")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cache close leaked unavailable-scope resources: entries=%d fast=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
}

// Source: pattern_context_cache_unavailable_scope_transition_test.go
func TestPatternCacheRejectsBuildWhenUnavailableBackgroundScopeChanges(t *testing.T) {
	first := &backgroundContext{mode: enableBackgroundNew, available: false}
	second := &backgroundContext{mode: enableBackgroundNew, available: false}
	budget := &temporarySurfaceBudget{background: first}
	cache := &patternContextCache{}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	key, ok := newPatternContextKey("unavailable-scope-transition", targetBounds, identity(), budget, 1, 1)
	if !ok || key.background != nil || key.backgroundScope != first {
		t.Fatal("key did not capture the unavailable nearest Background scope")
	}

	tile, ok := cache.getOrBuild(key, image.Rect(0, 0, 2, 2), budget, func(*image.RGBA) error {
		// Switch to another unavailable new scope. The active Background
		// snapshot remains nil, so only scope-identity validation detects it.
		budget.background = second
		return nil
	})
	if ok || tile != nil {
		t.Fatalf("cross-scope build returned tile=%p ok=%t, want nil/false", tile, ok)
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cross-scope build leaked cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	cache.close()
}

// Source: pattern_context_cycle_recovery_test.go
func TestContextualPatternCycleDoesNotBlockIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="a" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#b)"/>
			</pattern>
			<pattern id="b" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="1" height="1" fill="url(#a)"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
				<rect width="0.25" height="1" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("cyclic and independent contextual patterns should render safely: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("mutually recursive pattern unexpectedly painted: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern was blocked after recursive build: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent Pattern gap unexpectedly painted: %#v", got)
	}
}


func TestContextualPatternCycleGuardRejectsDifferentTargetBoundsAndAllowsRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "recursive-definition",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "0.25", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render-scoped Pattern cache was not initialized")
	}
	if cache.buildingDefinitions == nil {
		cache.buildingDefinitions = make(map[string]bool)
	}
	// A recursive paint-server traversal can arrive with different object
	// bounds, so the guard must be keyed by definition rather than exact tile
	// context. Simulate the outer invocation already building this definition.
	cache.buildingDefinitions[pattern.definitionID] = true
	outerBounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}
	nestedBounds := floatBounds{minX: 10, minY: 0, maxX: 14, maxY: 4, valid: true}
	if tile := pattern.contextualTile(nestedBounds, identity()); tile != nil {
		t.Fatal("same recursive definition with different target bounds bypassed the cycle guard")
	}
	if !cache.buildingDefinitions[pattern.definitionID] {
		t.Fatal("rejected nested lookup cleared the outer invocation's cycle marker")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("cycle rejection allocated or published a tile: entries=%d cachePixels=%d budget=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	// Once the outer invocation unwinds, the same definition must be usable
	// again. Remove the simulated outer marker and retry a valid target.
	delete(cache.buildingDefinitions, pattern.definitionID)
	tile := pattern.contextualTile(outerBounds, identity())
	if tile == nil {
		t.Fatal("valid Pattern build remained blocked after recursive invocation unwound")
	}
	if got := tile.RGBAAt(0, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("retried Pattern tile content = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
		t.Fatalf("retry accounting: entries=%d cachePixels=%d budget=%d, want 1/16/16",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
	}
}

// Source: pattern_context_deep_chain_recovery_test.go
func TestContextualPatternDeepAcyclicChainDoesNotBlockIndependentPattern(t *testing.T) {
	const chainLength = maxSVGReferenceDepth + 2
	var src strings.Builder
	src.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4"><defs>`)
	for i := 0; i < chainLength; i++ {
		fmt.Fprintf(&src, `<pattern id="deep%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="1" height="1" fill="url(#deep%d)"/></pattern>`, i, i+1)
	}
	fmt.Fprintf(&src, `<pattern id="deep%d" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="1" height="1" fill="blue"/></pattern>`, chainLength)
	src.WriteString(`<pattern id="independent" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4"><rect width="0.25" height="1" fill="blue"/></pattern></defs>`)
	src.WriteString(`<rect x="0" y="0" width="4" height="4" fill="url(#deep0)"/><rect x="4" y="0" width="4" height="4" fill="url(#independent)"/></svg>`)

	img, err := Render([]byte(src.String()), Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("deep acyclic contextual Pattern chain should fail closed without aborting the document: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.A != 0 {
		t.Fatalf("over-depth contextual Pattern chain unexpectedly painted at x=1: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent contextual Pattern was blocked by deep chain: %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("independent contextual Pattern gap unexpectedly painted: %#v", got)
	}
}

// Source: pattern_context_depth_limit_test.go
func TestContextualPatternBuildDepthIsBounded(t *testing.T) {
	newPattern := func(budget *temporarySurfaceBudget) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			contextual: true, definitionID: "depth-limit-pattern",
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "0.25", "height": "1", "fill": "blue",
			}}},
			budget: budget,
		}
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	t.Run("last permitted level", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := budget.patternContextCacheForRender()
		for i := 0; i < maxSVGReferenceDepth-1; i++ {
			cache.buildingDefinitions[fmt.Sprintf("ancestor-%d", i)] = true
		}

		tile := newPattern(budget).contextualTile(bounds, identity())
		if tile == nil {
			t.Fatal("Pattern at the final permitted nested level was rejected")
		}
		if cache.buildingDefinitions["depth-limit-pattern"] {
			t.Fatal("completed Pattern retained its active-build marker")
		}
		if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 16 {
			t.Fatalf("permitted-level accounting: entries=%d cachePixels=%d budget=%d",
				len(cache.entries), cache.pixels, budget.usedPixels)
		}
		budget.closePatternContextCache()
		if budget.usedPixels != 0 {
			t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
		}
	})

	t.Run("one beyond limit", func(t *testing.T) {
		budget := &temporarySurfaceBudget{}
		cache := budget.patternContextCacheForRender()
		for i := 0; i < maxSVGReferenceDepth; i++ {
			cache.buildingDefinitions[fmt.Sprintf("ancestor-%d", i)] = true
		}

		if tile := newPattern(budget).contextualTile(bounds, identity()); tile != nil {
			t.Fatal("Pattern beyond the nested build-depth limit was accepted")
		}
		if len(cache.buildingDefinitions) != maxSVGReferenceDepth {
			t.Fatalf("rejected build changed active ancestors: got %d, want %d",
				len(cache.buildingDefinitions), maxSVGReferenceDepth)
		}
		if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 || len(cache.releases) != 0 {
			t.Fatalf("depth rejection allocated or published resources: entries=%d cachePixels=%d budget=%d releases=%d",
				len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
		}
		budget.closePatternContextCache()
		if budget.usedPixels != 0 {
			t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
		}
	})
}

// Source: pattern_context_failure_generation_retry_isolation_test.go
func TestPatternContextFailureGenerationDoesNotPoisonLaterBuilds(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	broken := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "failure-generation-isolation-broken",
		content: []*svgNode{{name: "foreignObject"}},
		budget: budget,
	}
	if tile := broken.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("unsupported child unexpectedly produced a Pattern tile")
	}
	failedGeneration := budget.patternContextFailureGeneration
	if failedGeneration == 0 {
		t.Fatal("failed Pattern build did not advance the failure generation")
	}

	// The counter is a snapshot token, not a sticky error flag. An unrelated
	// successful Pattern build must compare against its own starting value.
	healthy := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "failure-generation-isolation-healthy",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	if tile := healthy.contextualTile(bounds, identity()); tile == nil {
		t.Fatal("an earlier unrelated failure poisoned a healthy Pattern build")
	}
	if budget.patternContextFailureGeneration != failedGeneration {
		t.Fatalf("healthy build changed failure generation: got %d, want %d",
			budget.patternContextFailureGeneration, failedGeneration)
	}

	// Repair the original definition and retry it in the same render budget.
	// The non-zero historical counter must not make this retry fail either.
	broken.content = []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}
	if tile := broken.contextualTile(bounds, identity()); tile == nil {
		t.Fatal("Pattern did not recover after repairing its failed content")
	}
	if budget.patternContextFailureGeneration != failedGeneration {
		t.Fatalf("successful retry changed failure generation: got %d, want %d",
			budget.patternContextFailureGeneration, failedGeneration)
	}

	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 32 {
		t.Fatalf("post-retry cache accounting: entries=%d cache=%d reserved=%d, want 2/32/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing cache retained %d temporary pixels", budget.usedPixels)
	}
}

// Source: pattern_context_key_test.go
func TestPatternContextKeyPreservesFractionalGeometryAndViewportInputs(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportOriginX: 3.25,
		viewportOriginY: -1.5,
		viewportWidth:   80.5,
		viewportHeight:  60.25,
	}
	bounds := floatBounds{
		minX: 0.125, minY: 0.25,
		maxX: 12.875, maxY: 9.75,
		valid: true,
	}
	target := matrix{a: 1.25, b: 0.125, c: -0.25, d: 0.875, e: 2.5, f: -3.75}

	base, ok := newPatternContextKey("fractional-pattern", bounds, target, budget, 2.5, 3.25)
	if !ok {
		t.Fatal("valid fractional Pattern context was rejected")
	}

	tests := []struct {
		name   string
		bounds floatBounds
		target matrix
		budget *temporarySurfaceBudget
		scaleX float64
		scaleY float64
	}{
		{
			name: "fractional minimum x",
			bounds: floatBounds{minX: math.Nextafter(bounds.minX, math.Inf(1)), minY: bounds.minY, maxX: bounds.maxX, maxY: bounds.maxY, valid: true},
			target: target, budget: budget, scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "fractional maximum y",
			bounds: floatBounds{minX: bounds.minX, minY: bounds.minY, maxX: bounds.maxX, maxY: math.Nextafter(bounds.maxY, math.Inf(1)), valid: true},
			target: target, budget: budget, scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "fractional target translation",
			bounds: bounds,
			target: matrix{a: target.a, b: target.b, c: target.c, d: target.d, e: math.Nextafter(target.e, math.Inf(1)), f: target.f},
			budget: budget, scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "viewport origin",
			bounds: bounds, target: target,
			budget: &temporarySurfaceBudget{viewportOriginX: math.Nextafter(budget.viewportOriginX, math.Inf(1)), viewportOriginY: budget.viewportOriginY, viewportWidth: budget.viewportWidth, viewportHeight: budget.viewportHeight},
			scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "viewport dimensions",
			bounds: bounds, target: target,
			budget: &temporarySurfaceBudget{viewportOriginX: budget.viewportOriginX, viewportOriginY: budget.viewportOriginY, viewportWidth: math.Nextafter(budget.viewportWidth, math.Inf(1)), viewportHeight: budget.viewportHeight},
			scaleX: 2.5, scaleY: 3.25,
		},
		{
			name: "raster scale x",
			bounds: bounds, target: target, budget: budget,
			scaleX: math.Nextafter(2.5, math.Inf(1)), scaleY: 3.25,
		},
		{
			name: "raster scale y",
			bounds: bounds, target: target, budget: budget,
			scaleX: 2.5, scaleY: math.Nextafter(3.25, math.Inf(1)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := newPatternContextKey("fractional-pattern", tt.bounds, tt.target, tt.budget, tt.scaleX, tt.scaleY)
			if !ok {
				t.Fatal("valid changed Pattern context was rejected")
			}
			if got == base {
				t.Fatal("distinct fractional Pattern context aliased the base cache key")
			}
		})
	}
}

func TestPatternContextKeyRejectsInvalidInputs(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 10, viewportHeight: 10}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	target := identity()

	tests := []struct {
		name string
		id string
		bounds floatBounds
		target matrix
		budget *temporarySurfaceBudget
		scaleX, scaleY float64
	}{
		{name: "missing definition", id: "", bounds: bounds, target: target, budget: budget, scaleX: 1, scaleY: 1},
		{name: "nil budget", id: "pattern", bounds: bounds, target: target, scaleX: 1, scaleY: 1},
		{name: "invalid bounds", id: "pattern", bounds: floatBounds{}, target: target, budget: budget, scaleX: 1, scaleY: 1},
		{name: "non-finite bound", id: "pattern", bounds: floatBounds{minX: 0, minY: 0, maxX: math.Inf(1), maxY: 4, valid: true}, target: target, budget: budget, scaleX: 1, scaleY: 1},
		{name: "non-finite transform", id: "pattern", bounds: bounds, target: matrix{a: math.NaN(), d: 1}, budget: budget, scaleX: 1, scaleY: 1},
		{name: "non-finite viewport", id: "pattern", bounds: bounds, target: target, budget: &temporarySurfaceBudget{viewportWidth: math.Inf(1), viewportHeight: 10}, scaleX: 1, scaleY: 1},
		{name: "zero scale", id: "pattern", bounds: bounds, target: target, budget: budget, scaleX: 0, scaleY: 1},
		{name: "negative scale", id: "pattern", bounds: bounds, target: target, budget: budget, scaleX: 1, scaleY: -1},
		{name: "non-finite scale", id: "pattern", bounds: bounds, target: target, budget: budget, scaleX: math.NaN(), scaleY: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if key, ok := newPatternContextKey(tt.id, tt.bounds, tt.target, tt.budget, tt.scaleX, tt.scaleY); ok {
				t.Fatalf("invalid Pattern context unexpectedly produced key: %#v", key)
			}
		})
	}
}


func TestPatternContextKeyTracksNestedBackgroundFrameRestorationAndGeneration(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	target := identity()
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 7,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4, background: outer,
	}

	outerKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("outer Background frame did not produce a Pattern cache key")
	}

	inner := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: true,
		generation: outer.generation,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = inner
	innerKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("nested Background frame did not produce a Pattern cache key")
	}
	if innerKey == outerKey {
		t.Fatal("nested Background frame aliased its ancestor Pattern cache key")
	}

	// Leaving the nested SVG must restore the exact outer frame. Its key is
	// reusable until the outer backdrop itself receives another contribution.
	budget.background = outer
	restoredKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("restored outer Background frame did not produce a Pattern cache key")
	}
	if restoredKey != outerKey {
		t.Fatal("restoring the outer Background frame did not restore its cache identity")
	}

	outer.generation++
	updatedOuterKey, ok := newPatternContextKey("nested-scope-pattern", bounds, target, budget, 1, 1)
	if !ok {
		t.Fatal("updated outer Background generation did not produce a Pattern cache key")
	}
	if updatedOuterKey == outerKey {
		t.Fatal("outer Background mutation reused a stale Pattern cache key")
	}
}

func TestPatternContextKeyDoesNotFallThroughUnavailableNestedBackgroundFrame(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true, generation: 3,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	inner := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: false,
		generation: 9,
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4, background: inner,
	}
	key, ok := newPatternContextKey("unavailable-inner-background", bounds, identity(), budget, 1, 1)
	if !ok {
		t.Fatal("valid geometry with unavailable nested Background frame was rejected")
	}
	if key.background != nil || key.backgroundGeneration != 0 {
		t.Fatalf("unavailable nearest Background frame fell through to ancestor: frame=%p generation=%d", key.background, key.backgroundGeneration)
	}
}

// Source: pattern_context_key_transform_components_test.go
func TestPatternContextKeyTracksEveryTargetTransformComponent(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 6, valid: true}
	budget := &temporarySurfaceBudget{
		viewportOriginX: 2, viewportOriginY: 3,
		viewportWidth: 40, viewportHeight: 30,
	}
	baseTransform := matrix{a: 1.25, b: 0.125, c: -0.25, d: 0.875, e: 4.5, f: -6.75}
	base, ok := newPatternContextKey("transform-components", bounds, baseTransform, budget, 1, 1)
	if !ok {
		t.Fatal("valid base Pattern context was rejected")
	}

	tests := []struct {
		name string
		transform matrix
	}{
		{name: "scale x", transform: matrix{a: math.Nextafter(baseTransform.a, math.Inf(1)), b: baseTransform.b, c: baseTransform.c, d: baseTransform.d, e: baseTransform.e, f: baseTransform.f}},
		{name: "shear y", transform: matrix{a: baseTransform.a, b: math.Nextafter(baseTransform.b, math.Inf(1)), c: baseTransform.c, d: baseTransform.d, e: baseTransform.e, f: baseTransform.f}},
		{name: "shear x", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: math.Nextafter(baseTransform.c, math.Inf(1)), d: baseTransform.d, e: baseTransform.e, f: baseTransform.f}},
		{name: "scale y", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: baseTransform.c, d: math.Nextafter(baseTransform.d, math.Inf(1)), e: baseTransform.e, f: baseTransform.f}},
		{name: "translate x", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: baseTransform.c, d: baseTransform.d, e: math.Nextafter(baseTransform.e, math.Inf(1)), f: baseTransform.f}},
		{name: "translate y", transform: matrix{a: baseTransform.a, b: baseTransform.b, c: baseTransform.c, d: baseTransform.d, e: baseTransform.e, f: math.Nextafter(baseTransform.f, math.Inf(1))}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := newPatternContextKey("transform-components", bounds, tt.transform, budget, 1, 1)
			if !ok {
				t.Fatal("valid changed target transform was rejected")
			}
			if got == base {
				t.Fatal("target transform component change aliased the base Pattern cache key")
			}
		})
	}
}

// Source: pattern_context_mixed_availability_sibling_scopes_test.go
func TestContextualPatternSeparatesAvailableAndUnavailableSiblingScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "mixed-availability-sibling-scopes",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	restoreAvailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	available := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate available sibling Background surface: %v", err)
	}
	availableTile := pattern.contextualTile(target, identity())
	if availableTile == nil || pattern.lastContextBackground != available ||
		pattern.lastContextBackgroundScope != available {
		t.Fatal("failed to build Pattern tile in available sibling scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("available sibling cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}
	restoreAvailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("available sibling teardown retained its Pattern tile or fast path")
	}

	restoreUnavailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	unavailable := budget.background
	if unavailable == available || unavailable.available ||
		activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != unavailable {
		t.Fatal("fixture did not establish an unavailable sibling Background scope")
	}
	unavailableTile := pattern.contextualTile(target, identity())
	if unavailableTile == nil || unavailableTile == availableTile ||
		pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != unavailable {
		t.Fatal("unavailable sibling reused or misidentified the available sibling tile")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("unavailable sibling cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	restoreUnavailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("unavailable sibling teardown retained its Pattern tile or fast path")
	}

	restoreSecondAvailable := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	secondAvailable := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate second available sibling Background surface: %v", err)
	}
	secondAvailableTile := pattern.contextualTile(target, identity())
	if secondAvailableTile == nil || secondAvailableTile == availableTile ||
		secondAvailableTile == unavailableTile ||
		pattern.lastContextBackground != secondAvailable ||
		pattern.lastContextBackgroundScope != secondAvailable {
		t.Fatal("second available sibling reused a tile from another scope")
	}
	restoreSecondAvailable()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("second available sibling teardown leaked cache state: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("final render-cache close retained Pattern state")
	}
}

// Source: pattern_context_nested_failure_propagation_test.go
func TestContextualPatternParentDoesNotPublishAfterNestedCycleFailure(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	child := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "recoverable-child",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#recoverable-child)",
		}}},
		budget: budget,
	}
	child.patterns = map[string]*svgPattern{"recoverable-child": child}
	parent := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "parent-with-failing-child",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#recoverable-child)",
		}}},
		patterns: map[string]*svgPattern{"recoverable-child": child},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if tile := parent.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("parent published a tile after its nested Pattern hit a cycle")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 || len(cache.releases) != 0 {
		t.Fatalf("nested cycle left partial cache state: entries=%d cachePixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	// Repair the nested definition and retry without replacing the render cache.
	child.content = []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "1", "height": "1", "fill": "blue",
	}}}
	retried := parent.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("parent did not recover after the nested Pattern definition was repaired")
	}
	if got := retried.RGBAAt(1, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("recovered parent pixel = %#v, want opaque blue", got)
	}
	if len(cache.entries) != 2 || cache.pixels != 32 ||
		budget.usedPixels != 32 || len(cache.releases) != 2 {
		t.Fatalf("recovered cache accounting: entries=%d cachePixels=%d budget=%d releases=%d; want 2/32/32/2",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing recovered cache retained %d pixels", budget.usedPixels)
	}
}

// Source: pattern_context_nested_unavailable_background_scopes_test.go
func TestContextualPatternSeparatesNestedUnavailableBackgroundScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	outerScope := budget.background
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-unavailable-scope-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outerTile := pattern.contextualTile(target, identity())
	if outerTile == nil || pattern.lastContextBackgroundScope != outerScope {
		t.Fatal("failed to build tile in outer unavailable Background scope")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	innerScope := budget.background
	if innerScope == outerScope || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != innerScope {
		t.Fatal("fixture did not establish a nearer unavailable Background scope")
	}
	innerTile := pattern.contextualTile(target, identity())
	if innerTile == nil || innerTile == outerTile ||
		pattern.lastContextBackgroundScope != innerScope {
		t.Fatal("nested unavailable scope reused the outer scope's Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("nested scope cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreInner()
	if budget.background != outerScope || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("inner scope teardown did not retain only outer tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != outerTile ||
		pattern.lastContextBackgroundScope != outerScope {
		t.Fatal("outer unavailable-scope tile was not reusable after inner scope exit")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || cache.pixels != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final nested-scope cleanup leaked resources: frame=%p reserved=%d entries=%d pixels=%d fast=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels, len(cache.fastPatterns))
	}
}

// Source: pattern_context_raster_bounds_test.go
func TestPatternContextRasterBoundsUsesAllTransformedCorners(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 2, valid: true}
	// The shear makes the lower-left corner determine minX and the
	// upper-right corner determine maxX; all four corners are required.
	target := matrix{a: 1, b: 0.5, c: -0.25, d: 1, e: 3, f: -2}
	clip := image.Rect(0, 0, 8, 8)

	got, ok := patternContextRasterBounds(bounds, target, clip)
	if !ok {
		t.Fatal("valid sheared target produced no raster bounds")
	}
	want := image.Rect(2, 0, 7, 2)
	if got != want {
		t.Fatalf("sheared raster bounds = %v, want %v", got, want)
	}
}

func TestPatternContextRasterBoundsRoundsOutwardAndClips(t *testing.T) {
	bounds := floatBounds{minX: -1.25, minY: 2.5, maxX: 4.1, maxY: 7.2, valid: true}
	got, ok := patternContextRasterBounds(bounds, identity(), image.Rect(0, 0, 5, 6))
	if !ok {
		t.Fatal("partially clipped target produced no raster bounds")
	}
	want := image.Rect(0, 2, 5, 6)
	if got != want {
		t.Fatalf("outward-rounded clipped bounds = %v, want %v", got, want)
	}
}

func TestPatternContextRasterBoundsRejectsInvalidOrInvisibleTargets(t *testing.T) {
	clip := image.Rect(0, 0, 10, 10)
	valid := floatBounds{minX: 1, minY: 1, maxX: 3, maxY: 3, valid: true}
	tests := []struct {
		name string
		bounds floatBounds
		target matrix
		clip image.Rectangle
	}{
		{name: "invalid bounds", bounds: floatBounds{}, target: identity(), clip: clip},
		{name: "non-finite transform", bounds: valid, target: matrix{a: 1, d: 1, e: math.NaN()}, clip: clip},
		{name: "empty clip", bounds: valid, target: identity(), clip: image.Rectangle{}},
		{name: "outside clip", bounds: floatBounds{minX: 20, minY: 20, maxX: 30, maxY: 30, valid: true}, target: identity(), clip: clip},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := patternContextRasterBounds(tt.bounds, tt.target, tt.clip); ok {
				t.Fatalf("invalid/invisible target unexpectedly produced bounds %v", got)
			}
		})
	}
}

// Source: pattern_context_retry_test.go
func TestContextualPatternCacheCanRetryAfterContentRenderError(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		x:             0,
		y:             0,
		width:         2,
		height:        2,
		scaleX:        1,
		scaleY:        1,
		units:         "userSpaceOnUse",
		contentUnits:  "objectBoundingBox",
		transform:     identity(),
		opacity:       1,
		contextual:    true,
		definitionID:  "retry-pattern",
		content:       []*svgNode{{name: "foreignObject"}},
		budget:        budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("contextual tile was published after an unsupported child failed to render")
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("failed contextual build did not initialize its render cache")
	}
	if cache.buildingDefinitions["retry-pattern"] {
		t.Fatal("failed contextual build left its definition marked as building")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed contextual build leaked cache resources: entries=%d cachePixels=%d reservedPixels=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	pattern.content = []*svgNode{{
		name: "rect",
		attrs: map[string]string{
			"width":  "2",
			"height": "2",
			"fill":   "red",
		},
	}}
	tile := pattern.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("contextual tile could not be retried after the failed build")
	}
	got := color.RGBAModel.Convert(tile.At(0, 0)).(color.RGBA)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("retried contextual tile sample = %#v, want opaque red", got)
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("successful retry accounting: entries=%d cachePixels=%d reservedPixels=%d, want 1/4/4",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestPatternContextCacheReleasesReservationWhenBuilderPanics(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	cache := &patternContextCache{}
	key := patternContextKey{definitionID: "panic-retry"}
	bounds := image.Rect(0, 0, 4, 4)

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		cache.getOrBuild(key, bounds, budget, func(*image.RGBA) error {
			panic("simulated Pattern content panic")
		})
	}()
	if recovered == nil {
		t.Fatal("builder panic was not propagated")
	}
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("builder panic leaked cache resources: reserved=%d cachePixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}

	tile, ok := cache.getOrBuild(key, bounds, budget, func(tile *image.RGBA) error {
		tile.Set(1, 1, color.RGBA{R: 255, A: 255})
		return nil
	})
	if !ok || tile == nil {
		t.Fatal("cache could not retry after a builder panic")
	}
	if budget.usedPixels != 16 || cache.pixels != 16 || len(cache.entries) != 1 {
		t.Fatalf("successful retry accounting: reserved=%d cachePixels=%d entries=%d, want 16/16/1",
			budget.usedPixels, cache.pixels, len(cache.entries))
	}
	cache.close()
	if budget.usedPixels != 0 {
		t.Fatalf("cache close retained %d pixels after retry", budget.usedPixels)
	}
}

// Source: pattern_context_tile_bounds_test.go
func TestPatternContextTileBoundsValidatesRasterDimensions(t *testing.T) {
	tests := []struct {
		name          string
		width, height float64
		scaleX, scaleY float64
		want          image.Rectangle
		ok            bool
	}{
		{
			name: "fractional dimensions round outward",
			width: 3.1, height: 2.01, scaleX: 2, scaleY: 1.5,
			want: image.Rect(0, 0, 7, 4), ok: true,
		},
		{
			name: "exact aggregate pixel limit",
			width: maxPatternContextCachePixels, height: 1, scaleX: 1, scaleY: 1,
			want: image.Rect(0, 0, maxPatternContextCachePixels, 1), ok: true,
		},
		{name: "aggregate pixel overflow", width: maxPatternContextCachePixels, height: 2, scaleX: 1, scaleY: 1},
		{name: "multiplication overflow", width: math.MaxFloat64, height: 1, scaleX: 2, scaleY: 1},
		{name: "infinite width", width: math.Inf(1), height: 1, scaleX: 1, scaleY: 1},
		{name: "NaN scale", width: 4, height: 4, scaleX: math.NaN(), scaleY: 1},
		{name: "zero width", width: 0, height: 4, scaleX: 1, scaleY: 1},
		{name: "negative scale", width: 4, height: 4, scaleX: -1, scaleY: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := patternContextTileBounds(tt.width, tt.height, tt.scaleX, tt.scaleY)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("patternContextTileBounds(%g, %g, %g, %g) = %v, %v; want %v, %v",
					tt.width, tt.height, tt.scaleX, tt.scaleY, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestContextualPatternRejectsOverflowingRasterBeforeCacheAllocation(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	pattern := &svgPattern{
		width: math.MaxFloat64, height: 4, scaleX: 2, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "overflowing-raster",
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 8, maxY: 4, valid: true}

	if tile := pattern.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("overflowing contextual Pattern raster unexpectedly produced a tile")
	}
	if budget.patternContexts == nil {
		t.Fatal("render cache should be initialized for the attempted contextual build")
	}
	if len(budget.patternContexts.entries) != 0 || budget.patternContexts.pixels != 0 ||
		budget.usedPixels != 0 || len(budget.patternContexts.releases) != 0 {
		t.Fatalf("invalid raster dimensions reached cache allocation: entries=%d cachePixels=%d budget=%d releases=%d",
			len(budget.patternContexts.entries), budget.patternContexts.pixels,
			budget.usedPixels, len(budget.patternContexts.releases))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing rejected raster cache retained %d pixels", budget.usedPixels)
	}
}

// Source: pattern_context_transform_test.go
func TestPatternContentTransformForTargetObjectBoundingBox(t *testing.T) {
	pattern := &svgPattern{contentUnits: "objectBoundingBox"}
	bounds := floatBounds{minX: 10.25, minY: 20.5, maxX: 14.5, maxY: 26.75, valid: true}
	target := matrix{a: 2, b: 0.5, c: -0.25, d: 3, e: 5, f: 7}

	got, ok := pattern.contentTransformForTarget(bounds, target)
	if !ok {
		t.Fatal("contentTransformForTarget rejected a finite target")
	}
	// Content origin maps to the target's exact local bounding-box origin.
	x, y := got.point(0, 0)
	wantX, wantY := target.point(bounds.minX, bounds.minY)
	if math.Abs(x-wantX) > 1e-12 || math.Abs(y-wantY) > 1e-12 {
		t.Fatalf("mapped origin = (%v, %v), want (%v, %v)", x, y, wantX, wantY)
	}
	// Unit content extents map to the exact target width and height, including
	// the target's shear/non-uniform scale.
	x, y = got.point(1, 1)
	wantX, wantY = target.point(bounds.maxX, bounds.maxY)
	if math.Abs(x-wantX) > 1e-12 || math.Abs(y-wantY) > 1e-12 {
		t.Fatalf("mapped far corner = (%v, %v), want (%v, %v)", x, y, wantX, wantY)
	}
}

func TestPatternContentTransformForTargetUserSpace(t *testing.T) {
	pattern := &svgPattern{contentUnits: "userSpaceOnUse"}
	target := matrix{a: 1.5, b: 0.25, c: -0.5, d: 2, e: 8, f: -3}
	got, ok := pattern.contentTransformForTarget(floatBounds{}, target)
	if !ok || got != target {
		t.Fatalf("user-space content transform = %#v, %v; want target %#v, true", got, ok, target)
	}
}

func TestPatternContentTransformForTargetRejectsInvalidContext(t *testing.T) {
	tests := []struct {
		name string
		pattern *svgPattern
		bounds floatBounds
		target matrix
	}{
		{name: "missing pattern", target: identity()},
		{name: "unknown content units", pattern: &svgPattern{contentUnits: "invalid"}, target: identity()},
		{name: "degenerate object box", pattern: &svgPattern{contentUnits: "objectBoundingBox"}, bounds: floatBounds{minX: 1, minY: 2, maxX: 1, maxY: 4, valid: true}, target: identity()},
		{name: "non-finite target", pattern: &svgPattern{contentUnits: "userSpaceOnUse"}, target: matrix{a: math.NaN(), d: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := tt.pattern.contentTransformForTarget(tt.bounds, tt.target); ok {
				t.Fatalf("contentTransformForTarget = %#v, true; want false", got)
			}
		})
	}
}

func TestPatternContentTransformForTargetRejectsOverflowingBounds(t *testing.T) {
	pattern := &svgPattern{contentUnits: "objectBoundingBox"}
	target := identity()
	tests := []struct {
		name string
		bounds floatBounds
	}{
		{name: "width overflow", bounds: floatBounds{minX: -math.MaxFloat64, minY: 0, maxX: math.MaxFloat64, maxY: 1, valid: true}},
		{name: "height overflow", bounds: floatBounds{minX: 0, minY: -math.MaxFloat64, maxX: 1, maxY: math.MaxFloat64, valid: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.bounds.usable() {
				t.Fatal("test bounds should have finite endpoints and positive extents")
			}
			if got, ok := pattern.contentTransformForTarget(tt.bounds, target); ok {
				t.Fatalf("contentTransformForTarget = %#v, true; want false", got)
			}
		})
	}
}

// Source: pattern_context_unavailable_nested_background_test.go
func TestContextualPatternDoesNotFallThroughUnavailableNestedBackgroundScope(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-nearest-background",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outerTile := pattern.contextualTile(target, identity())
	if outerTile == nil || pattern.lastContextBackground != outer {
		t.Fatal("failed to build ancestor-context Pattern tile")
	}

	// The nearest new scope is unavailable. Background lookup must stop here
	// rather than falling through to the still-available ancestor snapshot.
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	inner := budget.background
	if inner == nil || inner.available || activeBackgroundFrame(budget) != nil ||
		nearestBackgroundNewFrame(budget) != inner {
		t.Fatal("fixture did not establish an unavailable nearest new scope")
	}

	innerTile := pattern.contextualTile(target, identity())
	if innerTile == nil {
		t.Fatal("Pattern without Background-dependent content failed in unavailable scope")
	}
	if innerTile == outerTile || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("Pattern reused the ancestor Background snapshot inside unavailable nested scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 2 || cache.pixels != 32 {
		t.Fatalf("scope-specific cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreInner()
	if budget.background != outer || activeBackgroundFrame(budget) != outer {
		t.Fatal("leaving unavailable nested scope did not restore ancestor frame")
	}
	restoredTile := pattern.contextualTile(target, identity())
	if restoredTile != outerTile || pattern.lastContextBackground != outer {
		t.Fatal("ancestor Pattern tile was not restored after unavailable nested scope")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || cache.pixels != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d pixels=%d fast=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels, len(cache.fastPatterns))
	}
}

// Source: pattern_context_unavailable_sibling_background_scopes_test.go
func TestContextualPatternDoesNotReuseTilesAcrossUnavailableSiblingScopes(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "unavailable-sibling-scope-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	rootTile := pattern.contextualTile(target, identity())
	if rootTile == nil || pattern.lastContextBackgroundScope != nil {
		t.Fatal("failed to build root-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache state: cache=%p entries=%d pixels=%d",
			cache, len(cache.entries), cache.pixels)
	}

	restoreFirst := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	firstScope := budget.background
	firstTile := pattern.contextualTile(target, identity())
	if firstTile == nil || firstTile == rootTile ||
		pattern.lastContextBackgroundScope != firstScope {
		t.Fatal("first unavailable sibling reused the root Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("first sibling cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	restoreFirst()

	if budget.background != nil || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("first sibling teardown did not preserve only root tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != rootTile ||
		pattern.lastContextBackgroundScope != nil {
		t.Fatal("root Pattern tile was not reusable after first sibling exit")
	}

	restoreSecond := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: false,
	})
	secondScope := budget.background
	secondTile := pattern.contextualTile(target, identity())
	if secondTile == nil || secondTile == rootTile || secondTile == firstTile ||
		pattern.lastContextBackgroundScope != secondScope {
		t.Fatal("second unavailable sibling reused a tile from another scope")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("second sibling cache state: entries=%d pixels=%d",
			len(cache.entries), cache.pixels)
	}
	restoreSecond()

	if budget.background != nil || len(cache.entries) != 1 ||
		cache.pixels != 4 || budget.usedPixels != 4 {
		t.Fatalf("second sibling teardown did not preserve only root tile: frame=%p entries=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := pattern.contextualTile(target, identity()); got != rootTile {
		t.Fatal("root Pattern tile was not reusable after second sibling exit")
	}

	budget.closePatternContextCache()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("final cleanup leaked resources: reserved=%d cache=%d entries=%d fast=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.fastPatterns))
	}
}

// Source: pattern_context_viewport_fast_cache_test.go
func TestContextualPatternFastCacheSeparatesViewportContexts(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth:  8,
		viewportHeight: 4,
	}
	pattern := &svgPattern{
		width:        2,
		height:       2,
		scaleX:       1,
		scaleY:       1,
		units:        "userSpaceOnUse",
		contentUnits: "objectBoundingBox",
		transform:    identity(),
		opacity:      1,
		contextual:   true,
		definitionID: "viewport-fast-cache",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width":  "50%",
				"height": "100%",
				"fill":   "red",
			},
		}},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("first viewport failed to build contextual Pattern tile")
	}

	budget.viewportOriginX = 3
	second := pattern.contextualTile(bounds, identity())
	if second == nil {
		t.Fatal("changed viewport origin failed to build contextual Pattern tile")
	}
	if first == second {
		t.Fatal("fast contextual cache reused a tile across different viewport origins")
	}

	budget.viewportOriginX = 0
	budget.viewportWidth = 16
	third := pattern.contextualTile(bounds, identity())
	if third == nil {
		t.Fatal("changed viewport dimensions failed to build contextual Pattern tile")
	}
	if first == third || second == third {
		t.Fatal("fast contextual cache reused a tile across distinct viewport contexts")
	}

	// Returning to the first context must find its original full-cache entry.
	budget.viewportWidth = 8
	restored := pattern.contextualTile(bounds, identity())
	if restored != first {
		t.Fatal("returning to the original viewport did not reuse its cached tile")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 3 {
		t.Fatalf("contextual cache entries=%d, want 3 for distinct viewport contexts", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing contextual cache retained %d reserved pixels, want 0", budget.usedPixels)
	}
}


func TestContextualPatternFastCacheSeparatesBackgroundSnapshots(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	frame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		background: frame,
	}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "background-fast-cache",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "50%", "height": "100%", "fill": "red"},
		}},
		budget: budget,
	}

	first := pattern.contextualTile(bounds, identity())
	if first == nil {
		t.Fatal("initial Background snapshot failed to build Pattern tile")
	}

	contribution := image.NewRGBA(image.Rect(0, 0, 4, 4))
	contribution.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	second := pattern.contextualTile(bounds, identity())
	if second == nil || second == first {
		t.Fatal("fast cache reused Pattern tile after Background pixels changed")
	}

	nextFrame := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = nextFrame
	third := pattern.contextualTile(bounds, identity())
	if third == nil || third == second || third == first {
		t.Fatal("fast cache reused Pattern tile across distinct Background scope identities")
	}

	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 3 {
		t.Fatalf("contextual cache entries=%d, want 3 distinct Background snapshots", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing Background-aware cache retained %d pixels", budget.usedPixels)
	}
}


func TestContextualPatternFastCacheRestoresOuterBackgroundAfterNestedScope(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		background: outer,
	}
	pattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-background-restore",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "50%", "height": "100%", "fill": "red"},
		}},
		budget: budget,
	}

	outerTile := pattern.contextualTile(bounds, identity())
	if outerTile == nil {
		t.Fatal("outer Background scope failed to build contextual Pattern tile")
	}

	nested := &backgroundContext{
		parent: outer, mode: enableBackgroundNew, available: true,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget.background = nested
	nestedTile := pattern.contextualTile(bounds, identity())
	if nestedTile == nil || nestedTile == outerTile {
		t.Fatal("nested Background scope reused the outer contextual Pattern tile")
	}

	// Simulate leaving the nested viewport/scope and restoring its parent.
	budget.background = outer
	restoredOuterTile := pattern.contextualTile(bounds, identity())
	if restoredOuterTile != outerTile {
		t.Fatal("restoring outer Background scope did not recover its original cached tile")
	}

	// A completed contribution in the restored outer scope must invalidate
	// that tile without disturbing the still-distinct nested-scope entry.
	contribution := image.NewRGBA(image.Rect(0, 0, 4, 4))
	contribution.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	updatedOuterTile := pattern.contextualTile(bounds, identity())
	if updatedOuterTile == nil || updatedOuterTile == outerTile || updatedOuterTile == nestedTile {
		t.Fatal("outer Background generation change did not rebuild its contextual Pattern tile")
	}

	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 3 {
		t.Fatalf("contextual cache entries=%d, want 3 across nested scope and restored generation", len(cache.entries))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing nested Background cache retained %d reserved pixels", budget.usedPixels)
	}
}
