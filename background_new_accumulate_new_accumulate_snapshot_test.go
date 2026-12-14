package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNewAccumulateNewAccumulatePublishesCompletedNestedBackdrop(t *testing.T) {
	render := func(t *testing.T, deepestFilter bool) *image.RGBA {
		t.Helper()
		filterDefinition, filterReference := "", ""
		if deepestFilter {
			filterDefinition = `<filter id="deep-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			filterReference = `filter="url(#deep-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + filterDefinition + `
				<filter id="ancestor-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
					<feBlend in="gated" in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.35"/>
				<g enable-background="accumulate" opacity="0.75">
					<g enable-background="new">
						<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.4"/>
						<g enable-background="accumulate" opacity="0.6">
							<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.65" ` + filterReference + `/>
							<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>
						</g>
					</g>
				</g>
				<rect x="0" y="0" width="4" height="2" fill="yellow" filter="url(#ancestor-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render new/accumulate/new/accumulate fixture (deepestFilter=%t): %v", deepestFilter, err)
		}
		return dst
	}

	withDeepestFilter := render(t, true)
	withoutDeepestFilter := render(t, false)
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got, plain := withDeepestFilter.RGBAAt(x, y), withoutDeepestFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) did not reflect deepest Filter through both accumulate groups: %#v", x, y, got)
			} else {
				changed++
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withDeepestFilter.RGBAAt(x, y), withoutDeepestFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested new scopes changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changed == 0 {
		t.Fatal("deepest Filter did not propagate through nested accumulate/new publication")
	}
}
