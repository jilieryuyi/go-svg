package svg2image

import (
	"image"
	"strings"
	"testing"
)

// A contextual Pattern sampled after a nested new viewport exits must see
// the completed contribution published to the ancestor Background frame.
// The same Pattern definition and target geometry are used in both renders;
// only the nested viewport's contribution changes.
func TestPatternAfterNestedViewportExitUsesRestoredOuterBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="outer-context-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.5"/>
				<svg x="0" y="0" width="2" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="2" height="2" fill="` + nestedColor + `" opacity="0.75"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#outer-context-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render outer-scope Pattern after nested viewport (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")

	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, want := redNested.RGBAAt(x, y), blueNested.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with its backdrop color: red=%#v blue=%#v", x, y, got, want)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("outer-scope Pattern Filter did not observe the nested viewport's completed BackgroundImage contribution")
	}
}
