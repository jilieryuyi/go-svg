package svg2image

import "testing"

func TestPatternInvalidHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	tests := []struct {
		name  string
		href  string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "empty href attribute", href: ""},
		{name: "whitespace-only href attribute", href: "   "},
		{name: "wrong element type", href: "#shape", extra: `<rect id="shape" width="4" height="4" fill="red"/>`},
		{name: "external target", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				xmlns:xlink="http://www.w3.org/1999/xlink"
				width="8" height="4" viewBox="0 0 8 4">
				<defs>
					` + tt.extra + `
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="blue"/>
					</pattern>
					<pattern id="derived" href="` + tt.href + `" xlink:href="#base"/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`)

			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Fatalf("invalid authoritative href must not fall back to xlink:href; pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}
