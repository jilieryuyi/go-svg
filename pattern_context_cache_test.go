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
