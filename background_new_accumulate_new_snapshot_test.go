package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNewAccumulateNewNestedScopesPublishCompletedBackdropInOrder(t *testing.T) {
	render := func(t *testing.T, innerFilter bool) *image.RGBA {
		t.Helper()
		innerDefinition := ""
		innerReference := ""
		if innerFilter {
			innerDefinition = `<filter id="inner-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerReference = `filter="url(#inner-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + innerDefinition + `
				<filter id="outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
					<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
				<g enable-background="accumulate" opacity="0.5">
					<g enable-background="new">
						<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
						<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5" ` + innerReference + `/>
					</g>
				</g>
				<rect x="0" y="0" width="4" height="2" fill="yellow" filter="url(#outer-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested new/accumulate/new fixture (innerFilter=%t): %v", innerFilter, err)
		}
		return dst
	}

	withInnerFilter := render(t, true)
	withoutInnerFilter := render(t, false)

	// The innermost new scope reads its own seeded backdrop. Its completed
	// contribution must then publish through the isolated accumulate group
	// (including that group's opacity) into the outer new scope. The final
	// outer Filter consumes the refreshed ancestor BackgroundAlpha/Image.
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerFilter.RGBAAt(x, y)
			plain := withoutInnerFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) did not reflect the inner new-scope Filter in the later ancestor snapshot: got %#v", x, y, got)
			} else {
				changed++
			}
		}
		for x := 2; x < 4; x++ {
			got := withInnerFilter.RGBAAt(x, y)
			plain := withoutInnerFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested new scope changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changed == 0 {
		t.Fatal("innermost new-scope filter did not affect the later ancestor backdrop result")
	}
}
