package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeMergeLinearRGBPreservesEarlierAndMergeNamedResultsForLaterPrimitive(t *testing.T) {
	render := func(t *testing.T, colorSpace string) [4]uint8 {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-result-lifetime">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-derived"/>
					<feMerge color-interpolation-filters="` + colorSpace + `" result="merged-backdrop">
						<feMergeNode in="alpha-derived"/>
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite in="alpha-derived" in2="merged-backdrop" operator="over" color-interpolation-filters="` + colorSpace + `"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#e08030" opacity="0.6"/>
				<rect width="2" height="2" fill="#2860d0" filter="url(#merge-result-lifetime)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render %s feMerge named-result follow-up: %v", colorSpace, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	srgb := render(t, "sRGB")
	linear := render(t, "linearRGB")
	for name, got := range map[string][4]uint8{"sRGB": srgb, "linearRGB": linear} {
		if got[3] == 0 {
			t.Fatalf("%s follow-up primitive could not read named results: output=%v", name, got)
		}
		if got[0] == 0 && got[1] == 0 && got[2] == 0 {
			t.Fatalf("%s follow-up primitive produced black from named results: output=%v", name, got)
		}
	}
	if srgb == linear {
		t.Fatalf("linearRGB merge/follow-up did not affect named-result chain: both outputs=%v", srgb)
	}
}
