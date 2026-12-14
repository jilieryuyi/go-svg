package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestRotatedNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="4" height="4"
		transform="matrix(0 1 -1 0 4 0)" overflow="visible"
		enable-background="new 0.5 0.5 2 1">
		<rect x="0" y="0" width="4" height="4" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="4" height="4" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested SVG fractional background region: %v", err)
	}

	// The user-space region [0.5, 2.5) x [0.5, 1.5) is rotated
	// into [2.5, 3.5] x [0.5, 2.5] in device space. Pixel centers on
	// the transformed inclusive left/top edges remain included; centers
	// on the transformed exclusive right/bottom edges remain excluded.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 3, y: 0, want: 192}, // inclusive transformed edge intersection
		{x: 3, y: 1, want: 192}, // interior
		{x: 2, y: 0, want: 128}, // exclusive user-space bottom edge
		{x: 3, y: 2, want: 128}, // exclusive user-space right edge
		{x: 4, y: 0, want: 128}, // outside transformed region
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("rotated nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}
