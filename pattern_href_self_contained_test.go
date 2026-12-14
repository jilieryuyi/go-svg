package svg2image

import "testing"

func TestSelfContainedPatternDoesNotRequireHrefResolution(t *testing.T) {
	tests := []struct {
		name string
		href string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "wrong element type", href: "#shape", extra: `<rect id="shape" width="1" height="1"/>`},
		{name: "external target", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				width="4" height="4" viewBox="0 0 4 4">
				<defs>
					` + tt.extra + `
					<pattern id="self" href="` + tt.href + `"
						x="0" y="0" width="4" height="4"
						patternUnits="userSpaceOnUse"
						patternContentUnits="userSpaceOnUse"
						patternTransform="translate(0 0)"
						viewBox="0 0 4 4"
						preserveAspectRatio="none">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#self)"/>
			</svg>`)

			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(2, 2)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("self-contained Pattern must render without resolving optional href: %#v", got)
			}
		})
	}
}
