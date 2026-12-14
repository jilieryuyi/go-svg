package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundRegionUsesHalfOpenPixelCenterBoundaries(t *testing.T) {
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 0.5, y: 0, width: 2, height: 1},
	}
	if err := configureBackgroundRegion(frame, identity(), image.Rect(0, 0, 4, 2)); err != nil {
		t.Fatalf("configure fractional background region: %v", err)
	}

	// Pixel centers are (0.5,0.5), (1.5,0.5), (2.5,0.5), and
	// (3.5,0.5). The first is exactly on the inclusive left edge; the
	// third is exactly on the exclusive right edge.
	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 0, y: 0, want: true},
		{x: 1, y: 0, want: true},
		{x: 2, y: 0, want: false},
		{x: 3, y: 0, want: false},
		{x: 0, y: 1, want: false},
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}
