package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestUnavailableNestedNewScopeDoesNotExposeAncestorBackdropToFilters(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
		<defs>
			<filter id="read-inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="read-inner-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<rect x="0" width="1" height="1" fill="lime" filter="url(#read-inner-alpha)"/>
				<rect x="1" width="1" height="1" fill="blue" filter="url(#read-inner-image)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable nested new-scope fixture: %v", err)
	}

	// The nearest nested new scope is unavailable. Both background inputs
	// must therefore resolve to transparent black rather than falling through
	// to the available outer red backdrop.
	for x := 0; x < 2; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) after unavailable-scope background read = %#v, want untouched outer red %#v", x, got, want)
		}
	}
}
