package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func renderPatternBackgroundInputVariant(t *testing.T, firstInput, secondInput string) *image.RGBA {
	t.Helper()
	filterBody := `<feComposite in="SourceGraphic" in2="` + firstInput + `" operator="in" result="alpha-gated"/>
			<feBlend in="alpha-gated" in2="` + secondInput + `" mode="multiply"/>`
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect x="0" y="0" width="1" height="2" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="dual-input">` + filterBody + `</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
			<rect x="0" y="0" width="4" height="2" fill="red"
				filter="url(#dual-input)"/>
		</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render Pattern background input variant %q then %q: %v", firstInput, secondInput, err)
	}
	return dst
}

func TestPatternBackdropSupportsCombinedBackgroundAlphaAndImageInputs(t *testing.T) {
	both := renderPatternBackgroundInputVariant(t, "BackgroundAlpha", "BackgroundImage")
	alphaOnly := renderPatternBackgroundInputVariant(t, "BackgroundAlpha", "SourceGraphic")
	imageOnly := renderPatternBackgroundInputVariant(t, "SourceGraphic", "BackgroundImage")

	// The Pattern paints only the first column of each 2px tile. Both
	// backdrop inputs must be available to the same Filter graph: the
	// combined graph must differ from either single-input control.
	for _, point := range [][2]int{{0, 0}, {2, 1}} {
		got := both.RGBAAt(point[0], point[1])
		if got == (color.RGBA{}) {
			t.Errorf("combined BackgroundAlpha/BackgroundImage output at Pattern mark (%d,%d) is transparent", point[0], point[1])
		}
		if got == alphaOnly.RGBAAt(point[0], point[1]) {
			t.Errorf("combined output at (%d,%d) unexpectedly matches BackgroundAlpha-only control: %#v", point[0], point[1], got)
		}
		if got == imageOnly.RGBAAt(point[0], point[1]) {
			t.Errorf("combined output at (%d,%d) unexpectedly matches SourceGraphic control: %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{1, 0}, {3, 1}} {
		if got := both.RGBAAt(point[0], point[1]); got != (color.RGBA{}) {
			t.Errorf("combined output in transparent Pattern gap (%d,%d) = %#v, want transparent", point[0], point[1], got)
		}
	}
}
