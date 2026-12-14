package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestShearedNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="4" height="3"
		transform="matrix(1 0 1 1 0 0)" overflow="visible"
		enable-background="new 0 0.5 2 1">
		<rect x="0" y="0" width="4" height="3" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="4" height="3" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared nested SVG fractional background region: %v", err)
	}

	// x'=x+y, y'=y. The explicit user-space region [0, 2) x
	// [0.5, 1.5) includes device pixel centers (0.5, 0.5) and
	// (1.5, 0.5), but excludes the right-edge center (2.5, 0.5)
	// and every center on the exclusive bottom edge y'=1.5.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 0, y: 0, want: 192}, // inclusive top and left
		{x: 1, y: 0, want: 192}, // interior
		{x: 2, y: 0, want: 128}, // exclusive user-space right edge
		{x: 0, y: 1, want: 128}, // exclusive user-space bottom edge
		{x: 1, y: 1, want: 128}, // bottom edge remains excluded after shear
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("sheared nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}
