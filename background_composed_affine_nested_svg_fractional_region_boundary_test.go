package svg2image

import (
	"image"
	"image/color"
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
			<feComposite in="BackgroundImage" in2="SourceGraphic" operator="in" result="backdrop-masked"/>
			<feBlend in="alpha-masked" in2="backdrop-masked" mode="multiply"/>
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

	// The two inputs are exercised independently before blending: the
	// BackgroundAlpha path contributes blue, while the BackgroundImage path
	// contributes red. Inside the shared region both channels are present.
	// At an exclusive edge, neither path may add a contribution, leaving
	// only the previously painted half-alpha red sibling.
	for _, point := range [][2]int{{3, 2}, {4, 1}} {
		got := dst.RGBAAt(point[0], point[1])
		if got.R == 0 || got.B == 0 || got.A <= 128 {
			t.Errorf("pixel inside shared background region (%d,%d) = %#v, want red and blue contributions over prior backdrop", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{5, 0}, {4, 2}, {5, 1}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside shared background region (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
}
