package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundRegionPreservesHalfOpenPixelCentersAfterRotation(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0.5,
			y:      0.5,
			width:  2,
			height: 1,
		},
	}
	// A quarter-turn maps the user-space rectangle to a vertical strip.
	// The inverse mapping must retain inclusive left/top and exclusive
	// right/bottom semantics even though the device-space axes are swapped.
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 4, f: 0}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 6, 6)); err != nil {
		t.Fatalf("configure rotated fractional background region: %v", err)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 3, y: 0, want: true},  // inclusive user-space left and top edges
		{x: 3, y: 1, want: true},  // interior
		{x: 2, y: 0, want: false}, // exclusive user-space bottom edge
		{x: 3, y: 2, want: false}, // exclusive user-space right edge
		{x: 4, y: 0, want: false}, // outside transformed region
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("rotated backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}

func TestBackgroundRegionPreservesHalfOpenPixelCentersAfterShear(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0,
			y:      0.5,
			width:  2,
			height: 1,
		},
	}
	// x'=x+y, y'=y. Device pixel centers therefore inverse-map to
	// integer x coordinates and half-integer y coordinates. This makes
	// both the inclusive top and exclusive bottom edges observable.
	transform := matrix{a: 1, b: 0, c: 1, d: 1}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 6, 4)); err != nil {
		t.Fatalf("configure sheared fractional background region: %v", err)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 0, y: 0, want: true},
		{x: 1, y: 0, want: true},
		{x: 2, y: 0, want: false}, // exclusive user-space right edge
		{x: 0, y: 1, want: false}, // exclusive user-space bottom edge
		{x: 1, y: 1, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("sheared backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}
