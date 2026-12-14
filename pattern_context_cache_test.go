package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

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
		if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
			t.Fatalf("failed build leaked cache state: budget=%d pixels=%d entries=%d releases=%d", budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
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
	if cache.pixels != 12 || budget.usedPixels != 12 || len(cache.entries) != 1 {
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
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 0 || cache.pixels != 0 || len(cache.releases) != 0 {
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
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 16 || len(cache.releases) != 1 {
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
		cache.pixels != 12 || budget.usedPixels != 12 || len(cache.releases) != 1 {
		t.Fatalf("failed build disturbed completed entry or accounting: entries=%d pixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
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
	if len(cache.entries) != 2 || cache.pixels != 24 || budget.usedPixels != 24 || len(cache.releases) != 2 {
		t.Fatalf("post-retry accounting: entries=%d pixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("cache close failed to release mixed success/failure lifecycle: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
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
		len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("panic leaked cache reservation or publication: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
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
		len(cache.entries) != 1 || len(cache.releases) != 1 {
		t.Fatalf("successful retry accounting: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 ||
		len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("cache close after panic/retry leaked state: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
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
		budget.usedPixels != maxPatternContextCacheEntries*4 ||
		len(cache.releases) != maxPatternContextCacheEntries {
		t.Fatalf("rejected overflow changed cache ownership: entries=%d pixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("closing saturated cache leaked state: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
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
		budget.usedPixels != maxPatternContextCachePixels || len(cache.releases) != 1 {
		t.Fatalf("rejected allocation changed ownership: entries=%d pixels=%d budget=%d releases=%d",
			len(cache.entries), cache.pixels, budget.usedPixels, len(cache.releases))
	}

	cache.close()
	if budget.usedPixels != 0 || cache.pixels != 0 || len(cache.entries) != 0 || len(cache.releases) != 0 {
		t.Fatalf("closing pixel-saturated cache leaked state: budget=%d pixels=%d entries=%d releases=%d",
			budget.usedPixels, cache.pixels, len(cache.entries), len(cache.releases))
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
