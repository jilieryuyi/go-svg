package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

func TestUsePercentEncodedHrefRendersReferencedElement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs><rect id="shape-one" width="4" height="4" fill="red"/></defs>
		<use href="#shape%2Done"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 || got.A == 0 {
		t.Fatalf("encoded use href pixel = %#v, want opaque red", got)
	}
}

func TestGradientHrefPercentEncodedFragmentInheritsStops(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg">
		<defs>
			<linearGradient id="base-gradient"><stop offset="0" stop-color="lime"/></linearGradient>
			<linearGradient id="derived-gradient" href="#base%2Dgradient"/>
		</defs>
	</svg>`))
	if err != nil { t.Fatal(err) }
	gradient := parseGradients(root)["derived-gradient"]
	if gradient == nil || len(gradient.stops) != 1 || gradient.stops[0].col.G < 200 {
		t.Fatalf("percent-encoded gradient href did not inherit base stops: %#v", gradient)
	}
}

func TestPatternHrefPercentEncodedFragmentInheritsTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
		<defs>
			<pattern id="base-pattern" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived-pattern" href="#base%2Dpattern"/>
		</defs>
		<rect width="4" height="4" fill="url(#derived-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 4, Height: 4})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 || got.A == 0 {
		t.Fatalf("encoded pattern href pixel = %#v, want opaque blue", got)
	}
}
