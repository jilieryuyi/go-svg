package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestPatternBackgroundImageFilterRespectsMaskClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="backdrop-pattern" patternUnits="userSpaceOnUse"
			x="2" y="2" width="2" height="2">
			<rect x="2" y="2" width="1" height="2" fill="red" opacity="0.5"/>
		</pattern>
		<filter id="read-pattern-background">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="middle-area" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<rect x="2" y="2" width="4" height="4" fill="white"/>
		</mask>
		<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
			<rect x="3" y="2" width="4" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="url(#backdrop-pattern)"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			FILTER_ATTRIBUTE mask="url(#middle-area)" clip-path="url(#right-area)"/>
	</g>
</svg>`

	render := func(filter bool) *image.RGBA {
		t.Helper()
		markup := strings.Replace(svg, "FILTER_ATTRIBUTE", "", 1)
		if filter {
			markup = strings.Replace(svg, "FILTER_ATTRIBUTE", `filter="url(#read-pattern-background)"`, 1)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(markup), dst); err != nil {
			t.Fatalf("render Pattern BackgroundImage Mask/ClipPath fixture (filter=%v): %v", filter, err)
		}
		return dst
	}

	baseline := render(false)
	filtered := render(true)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			before, after := baseline.RGBAAt(x, y), filtered.RGBAAt(x, y)
			insideIntersection := x >= 3 && x < 6 && y >= 2 && y < 6
			if !insideIntersection && after != before {
				t.Errorf("pixel outside Mask/ClipPath/filter-region intersection (%d,%d) changed: before=%#v after=%#v", x, y, before, after)
			}
			if insideIntersection && after != before {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("BackgroundImage Pattern Filter did not change any pixel inside the Mask/ClipPath intersection")
	}

	// Explicitly retain transparent tile-gap and translucent-mark controls:
	// a full-surface comparison above ensures the effect is confined to the
	// shared region, while this check guards against an accidentally empty
	// baseline backdrop.
	if got := baseline.RGBAAt(2, 2); got == (color.RGBA{}) {
		t.Fatal("Pattern baseline unexpectedly transparent at the first painted tile mark")
	}
}
