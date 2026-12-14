package svg2image

import (
	"math"
	"testing"
)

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