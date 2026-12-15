package svg2image

import (
	"math"
	"testing"
)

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
