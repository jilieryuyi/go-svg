package svg2image

import (
	"image"
	"math"
	"testing"
)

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
