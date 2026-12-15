package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageMaskFilterPreservesCallerBackgroundPair(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter, maskFilterRef := "", ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-inputs)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="outer-filter">
				<!-- Pin the caller frame before entering the nested SVG and Mask. -->
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect width="4" height="4" fill="red" opacity="0.5"/>
				<rect width="4" height="4" fill="lime" mask="url(#nested-mask)"/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with combined-background Mask content Filter (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller alpha changed after nested Mask Filter: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("nested Mask content Filter did not affect its feImage result")
	}
}
