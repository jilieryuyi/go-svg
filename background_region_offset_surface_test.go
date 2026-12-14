package svg2image

import (
	"image"
	"testing"
)

func TestBackgroundRegionUsesOffsetDestinationPixelCenters(t *testing.T) {
	bounds := image.Rect(7, 11, 11, 14)
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		hasRegion: true,
		region: enableBackgroundRegion{x: 7.5, y: 11.5, width: 2, height: 1.5},
	}
	if err := configureBackgroundRegion(frame, identity(), bounds); err != nil {
		t.Fatalf("configure offset background region: %v", err)
	}

	// The destination has a non-zero image origin. Region membership is
	// evaluated at absolute device-space pixel centers, not coordinates
	// relative to (0,0): [7.5,9.5) x [11.5,13).
	for _, sample := range []struct {
		x, y int
		want bool
	}{
		{x: 7, y: 11, want: true},  // inclusive left/top corner
		{x: 8, y: 11, want: true},  // interior
		{x: 8, y: 12, want: true},  // interior below the top edge
		{x: 9, y: 12, want: false}, // exclusive right edge
		{x: 7, y: 13, want: false}, // outside destination region
	} {
		if got := backgroundPixelInRegion(frame, sample.x, sample.y); got != sample.want {
			t.Errorf("backgroundPixelInRegion(%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
}
