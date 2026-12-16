package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

func TestGradientHrefNamespacePrefixMatrix(t *testing.T) {
	t.Run("alternate XLink prefix is accepted", func(t *testing.T) {
		root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink">
			<defs>
				<linearGradient id="base"><stop offset="0" stop-color="lime"/></linearGradient>
				<linearGradient id="derived" legacy:href="#base"/>
			</defs>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		got := parseGradients(root)["derived"]
		if got == nil || len(got.stops) != 1 || got.stops[0].col.G < 200 {
			t.Fatalf("alternate-prefix XLink href did not inherit stops: %#v", got)
		}
	})

	t.Run("foreign namespace href is ignored", func(t *testing.T) {
		root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign">
			<defs>
				<linearGradient id="base"><stop offset="0" stop-color="lime"/></linearGradient>
				<linearGradient id="derived" foreign:href="#base"><stop offset="0" stop-color="red"/></linearGradient>
			</defs>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		got := parseGradients(root)["derived"]
		if got == nil || len(got.stops) != 1 || got.stops[0].col.R < 200 || got.stops[0].col.G > 10 {
			t.Fatalf("foreign namespace href must not replace local Gradient content: %#v", got)
		}
	})
}

func TestPatternHrefNamespacePrefixMatrix(t *testing.T) {
	t.Run("alternate XLink prefix is accepted", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:legacy="http://www.w3.org/1999/xlink" width="4" height="4" viewBox="0 0 4 4">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
				<pattern id="derived" legacy:href="#base"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 4, Height: 4})
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
			t.Fatalf("alternate-prefix XLink Pattern pixel = %#v, want opaque blue", got)
		}
	})

	t.Run("foreign namespace href is ignored", func(t *testing.T) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign" width="4" height="4" viewBox="0 0 4 4">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"><rect width="4" height="4" fill="blue"/></pattern>
				<pattern id="derived" foreign:href="#base" patternUnits="userSpaceOnUse" width="4" height="4"/>
			</defs>
			<rect width="4" height="4" fill="url(#derived)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 4, Height: 4})
		if err != nil {
			t.Fatal(err)
		}
		got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
		if got.A != 0 {
			t.Fatalf("foreign namespace href unexpectedly inherited Pattern content: %#v", got)
		}
	})
}
