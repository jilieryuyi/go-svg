package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestPatternFilterDoesNotReadAncestorBackdropThroughUnavailableNestedScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="pattern-backdrop-only">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
			<pattern id="pattern-with-backdrop-filter" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="1" height="1">
				<rect width="1" height="1" fill="lime" filter="url(#pattern-backdrop-only)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<rect width="3" height="1" fill="url(#pattern-with-backdrop-filter)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render Pattern filter in unavailable nested Background scope: %v", err)
	}
	for x := 0; x < 3; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want unchanged ancestor red %#v; Pattern content must not bypass the unavailable nearest new scope",
				x, got, want)
		}
	}
}
