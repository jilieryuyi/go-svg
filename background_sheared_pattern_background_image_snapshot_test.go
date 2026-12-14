package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundImageReadsShearedPatternInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="sheared-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="100%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="10" y="20" width="4" height="2"
			transform="matrix(1 0 0.5 1 -10 0)" fill="url(#sheared-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-image)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sheared nested-viewBox Pattern BackgroundImage fixture: %v", err)
	}

	// The x'=x+0.5*(y-20) shear shifts the Pattern marks rightward as
	// y increases. BackgroundImage must expose the transformed half-alpha
	// pixels at their final device locations, preserving transparent gaps.
	for _, point := range [][2]int{{0, 0}, {2, 3}, {6, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in sheared Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{3, 0}, {4, 3}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in sheared Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
