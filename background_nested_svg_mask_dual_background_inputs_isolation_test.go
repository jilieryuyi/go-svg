package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGMaskFilterConsumesBothBackgroundInputsWithoutPublishingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-dual-background-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-masked"/>
				<feComposite in="image-masked" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-dual-background-inputs)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + maskFilter + `
				<mask id="nested-dual-input-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect width="2" height="2" fill="white" ` + maskFilterRef + `/>
				</mask>
				<filter id="ancestor-background-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="4" height="2" fill="red" opacity="0.5"/>
				<svg width="2" height="2" overflow="hidden" enable-background="new">
					<rect width="2" height="2" fill="lime" mask="url(#nested-dual-input-mask)"/>
				</svg>
				<rect width="4" height="2" fill="blue" filter="url(#ancestor-background-alpha)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask dual-background Filter (enabled=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withFilter := render(t, true)
	withoutFilter := render(t, false)
	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := withFilter.RGBAAt(x, y), withoutFilter.RGBAAt(x, y); got != plain {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, plain := withFilter.RGBAAt(x, y), withoutFilter.RGBAAt(x, y); got != plain {
				t.Errorf("pixel outside nested Mask viewport (%d,%d) changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("Mask-content Filter consuming both BackgroundImage and BackgroundAlpha did not affect the nested contribution")
	}
}
