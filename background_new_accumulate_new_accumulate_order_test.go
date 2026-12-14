package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNewAccumulateNewAccumulateBackdropFollowsSiblingOrder(t *testing.T) {
	render := func(t *testing.T, deepestFilter, reverseSiblings bool) *image.RGBA {
		t.Helper()

		filterDefinition, filterReference := "", ""
		if deepestFilter {
			filterDefinition = `<filter id="deep-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="gated"/>
				<feBlend in="gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			filterReference = `filter="url(#deep-background)"`
		}

		blue := `<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.65" ` + filterReference + `/>`
		white := `<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>`
		siblings := blue + white
		if reverseSiblings {
			siblings = white + blue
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
						<g enable-background="accumulate" opacity="0.6">` + siblings + `</g>
					</g>
				</g>
				<rect x="0" y="0" width="4" height="2" fill="yellow" filter="url(#ancestor-background)"/>
			</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested background fixture (filter=%t reverse=%t): %v", deepestFilter, reverseSiblings, err)
		}
		return dst
	}

	forwardFiltered := render(t, true, false)
	forwardPlain := render(t, false, false)
	reverseFiltered := render(t, true, true)
	reversePlain := render(t, false, true)

	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := forwardFiltered.RGBAAt(x, y), forwardPlain.RGBAAt(x, y); got == plain {
				t.Errorf("forward pixel (%d,%d) did not include deepest Filter contribution: %#v", x, y, got)
			}
			if got, plain := reverseFiltered.RGBAAt(x, y), reversePlain.RGBAAt(x, y); got == plain {
				t.Errorf("reverse pixel (%d,%d) did not include deepest Filter contribution: %#v", x, y, got)
			}
			forwardDelta := backgroundRGBAChannelDelta(forwardFiltered.RGBAAt(x, y), forwardPlain.RGBAAt(x, y))
			reverseDelta := backgroundRGBAChannelDelta(reverseFiltered.RGBAAt(x, y), reversePlain.RGBAAt(x, y))
			if forwardDelta == reverseDelta {
				t.Errorf("pixel (%d,%d) deepest Filter contribution did not change with sibling paint order: forward=%#v reverse=%#v", x, y, forwardDelta, reverseDelta)
			}
		}
		for x := 2; x < 4; x++ {
			for _, pair := range [][2]*image.RGBA{
				{forwardFiltered, forwardPlain},
				{reverseFiltered, reversePlain},
				{forwardFiltered, reverseFiltered},
				{forwardPlain, reversePlain},
			} {
				if got, want := pair[0].RGBAAt(x, y), pair[1].RGBAAt(x, y); got != want {
					t.Errorf("pixel (%d,%d) outside nested new scopes changed: got=%#v want=%#v", x, y, got, want)
				}
			}
		}
	}
}

func backgroundRGBAChannelDelta(got, baseline color.RGBA) [4]int {
	return [4]int{
		int(got.R) - int(baseline.R),
		int(got.G) - int(baseline.G),
		int(got.B) - int(baseline.B),
		int(got.A) - int(baseline.A),
	}
}
