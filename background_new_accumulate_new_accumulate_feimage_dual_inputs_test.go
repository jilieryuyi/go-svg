package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNewAccumulateNewAccumulateNestedFeImagePublishesDualBackdropResult(t *testing.T) {
	render := func(t *testing.T, innerReadsBackdrop bool) *image.RGBA {
		t.Helper()
		innerFilter, innerReference := "", ""
		if innerReadsBackdrop {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="mixed"/>
				<feComposite in="mixed" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="deep-feimage">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="ancestor-observer">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<rect id="inner-target" width="2" height="2" fill="lime" opacity="0.65" ` + innerReference + `/>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="red" opacity="0.35"/>
			<g enable-background="accumulate" opacity="0.75">
				<g enable-background="new">
					<rect width="2" height="2" fill="green" opacity="0.4"/>
					<g enable-background="accumulate" opacity="0.6">
						<rect width="2" height="2" fill="blue" opacity="0.65" filter="url(#deep-feimage)"/>
						<rect width="2" height="2" fill="white" opacity="0.25"/>
					</g>
				</g>
			</g>
			<rect width="4" height="2" fill="yellow" filter="url(#ancestor-observer)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested new/accumulate feImage fixture (inner backdrop=%t): %v", innerReadsBackdrop, err)
		}
		return dst
	}

	withInnerBackdrop := render(t, true)
	withoutInnerBackdrop := render(t, false)
	changed, unchanged := 0, 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got, plain := withInnerBackdrop.RGBAAt(x, y), withoutInnerBackdrop.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) did not propagate nested feImage dual-backdrop result through new/accumulate scopes: %#v", x, y, got)
			} else {
				changed++
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withInnerBackdrop.RGBAAt(x, y), withoutInnerBackdrop.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested new scopes changed: with=%#v without=%#v", x, y, got, plain)
			} else {
				unchanged++
			}
		}
	}
	if changed == 0 || unchanged == 0 {
		t.Fatalf("fixture coverage incomplete: changed=%d unchanged=%d", changed, unchanged)
	}
}
