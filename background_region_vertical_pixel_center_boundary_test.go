package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundRegionUsesHalfOpenVerticalPixelCenterBoundaries(t *testing.T) {
	frame := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{
			x: 0,
			y: 0.5,
			width: 2,
			height: 2,
		},
	}
	if err := configureBackgroundRegion(frame, identity(), image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatalf("configure fractional background region: %v", err)
	}

	// Pixel centers at y=0.5 and y=1.5 are inside [0.5, 2.5).
	// The center at y=2.5 lies exactly on the exclusive bottom edge.
	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 0, y: 0, want: true},
		{x: 1, y: 1, want: true},
		{x: 0, y: 2, want: false},
		{x: 1, y: 3, want: false},
		{x: 2, y: 0, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}
