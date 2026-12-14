package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundRegionPreservesHalfOpenPixelCentersAfterAffineTransform(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x:      0.25,
			y:      0.25,
			width:  1,
			height: 1,
		},
	}

	// The user-space region [0.25, 1.25) on each axis maps to
	// [1.5, 3.5) in device space. Pixel centers at 1.5 and 2.5
	// are included; the center at 3.5 is on the exclusive edge.
	transform := matrix{a: 2, d: 2, e: 1, f: 1}
	if err := configureBackgroundRegion(frame, transform, image.Rect(0, 0, 6, 6)); err != nil {
		t.Fatalf("configure transformed fractional background region: %v", err)
	}

	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 1, y: 1, want: true},
		{x: 2, y: 2, want: true},
		{x: 3, y: 2, want: false},
		{x: 2, y: 3, want: false},
		{x: 0, y: 1, want: false},
		{x: 1, y: 0, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}
