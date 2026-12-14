package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestComposedAffineNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="9" height="10">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="5" height="5"
		transform="matrix(1 1 1 2 1 1)" overflow="visible"
		enable-background="new 0.5 1 3 1">
		<rect x="0" y="0" width="5" height="5" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="5" height="5" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 9, 10))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed-affine nested SVG fractional background region: %v", err)
	}

	// The composed matrix maps x'=x+y+1 and y'=x+2y+1.
	// Inverse-mapped device pixel centers below land exactly on the
	// user-space region edges [0.5, 3.5) x [1, 2). Left/top are
	// inclusive; right/bottom are exclusive even after composition.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 2, y: 3, want: 192}, // inclusive left/top corner
		{x: 3, y: 4, want: 192}, // interior
		{x: 4, y: 5, want: 192}, // interior near right edge
		{x: 5, y: 6, want: 128}, // exclusive right edge
		{x: 3, y: 5, want: 128}, // exclusive bottom edge
		{x: 4, y: 6, want: 128}, // exclusive bottom edge
		{x: 5, y: 7, want: 128}, // bottom and right edges
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("composed-affine nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}
