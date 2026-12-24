package svg2image

import (
	"bytes"
	"testing"
)

func renderSVGColorMappingFixture(t *testing.T, body string) []byte {
	t.Helper()
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">` + body + `</svg>`)
	img, err := Render(source, Options{Width: 16, Height: 8})
	if err != nil {
		t.Fatalf("Render SVG color-mapping fixture: %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestSVGWideGamutFillCompositesLikeMappedSRGBColor(t *testing.T) {
	wide := renderSVGColorMappingFixture(t, `
		<rect width="16" height="8" fill="#203040"/>
		<rect width="16" height="8" fill="color(display-p3 1 1 0 / 50%)"/>
	`)
	mapped := renderSVGColorMappingFixture(t, `
		<rect width="16" height="8" fill="#203040"/>
		<rect width="16" height="8" fill="rgb(254 255 0 / 50%)"/>
	`)
	if !bytes.Equal(wide, mapped) {
		t.Fatalf("wide-gamut translucent fill differs from its mapped sRGB equivalent: wide=%v mapped=%v", wide[:4], mapped[:4])
	}
}

func TestSVGWideGamutGradientStopMapsBeforeOpacityAndInterpolation(t *testing.T) {
	wide := renderSVGColorMappingFixture(t, `
		<defs><linearGradient id="g">
			<stop offset="0" stop-color="color(display-p3 1 1 0)" stop-opacity=".5"/>
			<stop offset="1" stop-color="#203040"/>
		</linearGradient></defs>
		<rect width="16" height="8" fill="url(#g)"/>
	`)
	mapped := renderSVGColorMappingFixture(t, `
		<defs><linearGradient id="g">
			<stop offset="0" stop-color="rgb(254 255 0)" stop-opacity=".5"/>
			<stop offset="1" stop-color="#203040"/>
		</linearGradient></defs>
		<rect width="16" height="8" fill="url(#g)"/>
	`)
	if !bytes.Equal(wide, mapped) {
		for i := range wide {
			if wide[i] != mapped[i] {
				pixel := i / 4
				t.Fatalf("wide-gamut gradient stop differs from mapped sRGB equivalent at (%d,%d): wide=%v mapped=%v",
					pixel%16, pixel/16, wide[pixel*4:pixel*4+4], mapped[pixel*4:pixel*4+4])
			}
		}
	}
}

func TestSVGWideGamutPatternContentUsesSameOutputGamutMapping(t *testing.T) {
	wide := renderSVGColorMappingFixture(t, `
		<defs><pattern id="p" width="4" height="4" patternUnits="userSpaceOnUse">
			<rect width="4" height="4" fill="color(display-p3 1 1 0)"/>
		</pattern></defs>
		<rect width="16" height="8" fill="url(#p)"/>
	`)
	mapped := renderSVGColorMappingFixture(t, `
		<defs><pattern id="p" width="4" height="4" patternUnits="userSpaceOnUse">
			<rect width="4" height="4" fill="rgb(254 255 0)"/>
		</pattern></defs>
		<rect width="16" height="8" fill="url(#p)"/>
	`)
	if !bytes.Equal(wide, mapped) {
		t.Fatalf("wide-gamut pattern content differs from mapped sRGB equivalent")
	}
}
