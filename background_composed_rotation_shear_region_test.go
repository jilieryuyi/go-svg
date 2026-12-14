package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundRegionUsesComposedRotationAndShearMapping(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 2},
	}
	// This affine matrix represents a rotation composed with a shear and
	// translation. The transformed region is a parallelogram, not its bounds.
	composed := matrix{a: 0, b: 1, c: -1, d: 1, e: 4, f: 0}
	if err := configureBackgroundRegion(frame, composed, image.Rect(0, 0, 6, 6)); err != nil {
		t.Fatalf("configure composed rotation/shear region: %v", err)
	}
	if !backgroundPixelInRegion(frame, 3, 1) {
		t.Fatal("composed transform rejected a pixel whose center maps inside the user-space region")
	}
	if backgroundPixelInRegion(frame, 2, 0) {
		t.Fatal("composed transform accepted a pixel outside the transformed parallelogram")
	}
	if backgroundPixelInRegion(frame, 3, 3) {
		t.Fatal("composed transform accepted a pixel inside the bounding box but outside the region")
	}
}
