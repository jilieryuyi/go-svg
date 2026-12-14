package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestComposedAffineNestedSVGBackgroundRegionUsesHalfOpenPixelCenters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<filter id="background-alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="5" height="5"
		transform="matrix(1 -1 1 0 2 3)" overflow="visible"
		enable-background="new 0.5 1 2 1">
		<rect x="0" y="0" width="5" height="5" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="5" height="5" fill="blue" filter="url(#background-alpha-mask)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed-affine nested SVG fractional background region: %v", err)
	}

	// The affine matrix maps x'=x+y+2 and y'=-x+3, combining
	// rotation, shear, and translation. The explicit user-space region
	// is [0.5, 2.5) x [1, 2). The chosen device pixel centers inverse-map
	// exactly to its edges, so left/top must be included and right/bottom
	// must remain excluded after the composed transform.
	for _, sample := range []struct {
		x, y int
		want uint8
	}{
		{x: 3, y: 2, want: 192}, // inclusive left/top corner
		{x: 4, y: 1, want: 192}, // interior
		{x: 4, y: 2, want: 128}, // exclusive bottom edge
		{x: 5, y: 0, want: 128}, // exclusive right edge
		{x: 5, y: 1, want: 128}, // interior x, exclusive bottom edge
	} {
		if got := dst.RGBAAt(sample.x, sample.y).A; got != sample.want {
			t.Errorf("composed-affine nested SVG pixel (%d,%d) alpha = %d, want %d", sample.x, sample.y, got, sample.want)
		}
	}
}

func TestComposedAffineNestedSVGBackgroundInputsShareHalfOpenRegionEdges(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<filter id="background-input-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-masked"/>
			<feBlend in="alpha-masked" in2="BackgroundImage" mode="multiply"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="5" height="5"
		transform="matrix(1 -1 1 0 2 3)" overflow="visible"
		enable-background="new 0.5 1 2 1">
		<rect x="0" y="0" width="5" height="5" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="5" height="5" fill="blue" filter="url(#background-input-chain)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed-affine nested SVG with both background inputs: %v", err)
	}

	// Both inputs must use the same [0.5, 2.5) x [1, 2) region.
	// Inside, BackgroundAlpha admits the blue source and BackgroundImage
	// supplies the red multiply backdrop, producing translucent black.
	// At either exclusive edge both inputs are transparent, leaving the
	// already-painted half-alpha red sibling unchanged.
	for _, sample := range []struct {
		x, y int
		want [4]uint8
	}{
		{x: 3, y: 2, want: [4]uint8{0, 0, 0, 192}},       // inclusive left/top
		{x: 4, y: 1, want: [4]uint8{0, 0, 0, 192}},       // interior
		{x: 5, y: 0, want: [4]uint8{255, 0, 0, 128}},     // exclusive right
		{x: 4, y: 2, want: [4]uint8{255, 0, 0, 128}},     // exclusive bottom
		{x: 5, y: 1, want: [4]uint8{255, 0, 0, 128}},     // bottom edge
	} {
		got := dst.RGBAAt(sample.x, sample.y)
		if got.R != sample.want[0] || got.G != sample.want[1] || got.B != sample.want[2] || got.A != sample.want[3] {
			t.Errorf("composed-affine nested SVG pixel (%d,%d) = %#v, want RGBA%v", sample.x, sample.y, got, sample.want)
		}
	}
}
