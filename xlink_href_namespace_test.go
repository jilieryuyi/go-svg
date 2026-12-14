package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

func TestParseSVGPreservesXLinkHrefSeparately(t *testing.T) {
	root, err := parseSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><pattern id="p" href="#svg2" xlink:href="#legacy"/></svg>`))
	if err != nil {
		t.Fatalf("parseSVG() error = %v", err)
	}
	pattern := root.children[0]
	if got := pattern.attrs["href"]; got != "#svg2" {
		t.Fatalf("SVG 2 href = %q, want #svg2", got)
	}
	if got := pattern.attrs["xlink:href"]; got != "#legacy" {
		t.Fatalf("XLink href = %q, want #legacy", got)
	}
}

func TestPatternXLinkHrefFallbackAndSVG2Precedence(t *testing.T) {
	tests := []struct {
		name string
		derivedAttrs string
		want color.RGBA
	}{
		{
			name: "legacy XLink fallback",
			derivedAttrs: `xlink:href="#base"`,
			want: color.RGBA{B: 255, A: 255},
		},
		{
			name: "SVG 2 href takes precedence",
			derivedAttrs: `href="#base" xlink:href="#legacy"`,
			want: color.RGBA{B: 255, A: 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="2" height="2" viewBox="0 0 2 2">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="2" height="2" fill="blue"/></pattern>
					<pattern id="legacy" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="2" height="2" fill="red"/></pattern>
					<pattern id="derived" ` + tt.derivedAttrs + `/>
				</defs>
				<rect width="2" height="2" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
			if got != tt.want {
				t.Fatalf("rendered pixel = %#v, want %#v", got, tt.want)
			}
		})
	}
}
