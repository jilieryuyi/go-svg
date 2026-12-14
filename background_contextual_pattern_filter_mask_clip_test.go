package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestContextualPatternBackgroundFilterRespectsMaskClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="contextual-backdrop" patternUnits="userSpaceOnUse"
			patternContentUnits="objectBoundingBox" x="2" y="2" width="2" height="2">
			<rect width="0.5" height="1" fill="red" opacity="0.5"/>
		</pattern>
		<filter id="read-contextual-pattern-background">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="middle-area" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="2" y="2" width="4" height="4">
			<rect x="2" y="2" width="4" height="4" fill="white"/>
		</mask>
		<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
			<rect x="3" y="2" width="3" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="url(#contextual-backdrop)"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			FILTER_ATTRIBUTE mask="url(#middle-area)" clip-path="url(#right-area)"/>
	</g>
</svg>`

	render := func(filtered bool) *image.RGBA {
		markup := strings.Replace(svg, "FILTER_ATTRIBUTE", "", 1)
		if filtered {
			markup = strings.Replace(svg, "FILTER_ATTRIBUTE",
				`filter="url(#read-contextual-pattern-background)"`, 1)
		}
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(markup), dst); err != nil {
			t.Fatalf("render contextual Pattern BackgroundImage Filter (filtered=%v): %v", filtered, err)
		}
		return dst
	}

	baseline := render(false)
	filtered := render(true)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			before, after := baseline.RGBAAt(x, y), filtered.RGBAAt(x, y)
			inside := x >= 3 && x < 6 && y >= 2 && y < 6
			if !inside && after != before {
				t.Errorf("pixel outside contextual Pattern/Mask/ClipPath intersection (%d,%d) changed: %#v -> %#v",
					x, y, before, after)
			}
			if inside && after != before {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("contextual Pattern BackgroundImage Filter changed no pixel inside the Mask/ClipPath intersection")
	}
}
