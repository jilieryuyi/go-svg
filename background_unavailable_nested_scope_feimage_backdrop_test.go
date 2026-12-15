package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedFeImageDoesNotFallBackPastUnavailableNearestNewScope(t *testing.T) {
	render := func(t *testing.T, filterReferencedTarget bool) *image.RGBA {
		t.Helper()
		innerFilter, innerFilterRef := "", ""
		if filterReferencedTarget {
			innerFilter = `<filter id="inner-backdrop-read">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-read"/>
				<feComposite in="image-read" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-backdrop-read)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
			<defs>
				` + innerFilter + `
				<filter id="outer-feimage">
					<feImage href="#nested-target" x="0" y="0" width="2" height="1"/>
				</filter>
				<rect id="nested-target" width="2" height="1" fill="lime" ` + innerFilterRef + `/>
			</defs>
			<g enable-background="new">
				<rect width="2" height="1" fill="red"/>
				<g enable-background="new 0 0 0 1">
					<rect width="2" height="1" fill="blue" filter="url(#outer-feimage)"/>
				</g>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage unavailable nearest-scope fixture (referenced filter=%t): %v", filterReferencedTarget, err)
		}
		return dst
	}

	withBackdropRead := render(t, true)
	withoutBackdropRead := render(t, false)
	for x := 0; x < 2; x++ {
		if got, want := withBackdropRead.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) with nested target backdrop reads = %#v, want untouched outer red %#v", x, got, want)
		}
		if got := withoutBackdropRead.RGBAAt(x, 0); got == (color.RGBA{R: 255, A: 255}) {
			t.Errorf("pixel (%d,0) without nested target backdrop filter = %#v, want visible referenced lime image", x, got)
		}
	}
}
