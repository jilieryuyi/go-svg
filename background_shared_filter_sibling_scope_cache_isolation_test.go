package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedFilterReevaluatesBackgroundAlphaForEachSiblingScope(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left, right := `
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#shared-filter)"/>
			</g>
			<g enable-background="new">
				<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
				<rect x="2" y="0" width="2" height="2" fill="blue" filter="url(#shared-filter)"/>
			</g>`
		if reverse {
			left, right = right, left
			// Keep the two scopes at their original positions while reversing
			// their paint order, so each result is checked independently.
			left = strings.ReplaceAll(left, "x=\"0\"", "x=\"2\"")
			right = strings.ReplaceAll(right, "x=\"2\"", "x=\"0\"")
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="shared-filter">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>` + left + right + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared-filter sibling scopes (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	for _, reverse := range []bool{false, true} {
		got := render(t, reverse)
		for y := 0; y < 2; y++ {
			for x, want := range []struct {
				min, max int
			}{{111, 113}, {237, 240}} {
				pixel := got.RGBAAt(x*2, y)
				if int(pixel.A) < want.min || int(pixel.A) > want.max {
					t.Errorf("reverse=%t scope=%d pixel (%d,%d) alpha=%d, want [%d,%d]", reverse, x, x*2, y, pixel.A, want.min, want.max)
				}
			}
		}
	}
}
