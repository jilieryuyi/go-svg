package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestInvalidNestedNewCombinedBackgroundInputsDoNotFallThroughToOuterBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="combined-backdrop">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="over"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#combined-backdrop)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined inputs in unavailable nested new scope: %v", err)
	}

	// The nearest new scope has an empty region. Both BackgroundImage and
	// BackgroundAlpha must resolve to transparent black rather than exposing
	// the available outer red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.A < 126 || got.A > 130 || got.R < 126 || got.R > 130 || got.G != 0 || got.B != 0 {
				t.Errorf("pixel (%d,%d) with unavailable paired backdrop inputs = %#v, want half-alpha red only", x, y, got)
			}
		}
	}
}
