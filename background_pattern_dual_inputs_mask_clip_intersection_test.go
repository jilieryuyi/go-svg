package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestPatternCombinedBackgroundInputsRespectMaskClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="backdrop-pattern" patternUnits="userSpaceOnUse"
			x="2" y="2" width="2" height="2">
			<rect x="2" y="2" width="1" height="2" fill="red" opacity="0.5"/>
		</pattern>
		<filter id="read-both-pattern-inputs" filterUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
				result="image-blend"/>
			<feComposite in="image-blend" in2="BackgroundAlpha" operator="in"/>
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
			markup = strings.Replace(svg, "FILTER_ATTRIBUTE", `filter="url(#read-both-pattern-inputs)"`, 1)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(markup), dst); err != nil {
			t.Fatalf("render combined Pattern BackgroundAlpha/BackgroundImage Mask/ClipPath fixture (filter=%v): %v", filter, err)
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
				t.Errorf("pixel outside Pattern Background/Mask/ClipPath/filter-region intersection (%d,%d) changed: before=%#v after=%#v", x, y, before, after)
			}
			if insideIntersection && after != before {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Pattern Filter did not change any pixel inside the shared intersection")
	}
}
