package svg2image

import "testing"

func TestPatternHrefRejectsUnresolvedReferences(t *testing.T) {
	tests := []struct {
		name  string
		href  string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "target is not a pattern", href: "#shape", extra: `<rect id="shape" width="4" height="4" fill="blue"/>`},
		{name: "external target is unsupported", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					` + tt.extra + `
					<pattern id="derived" href="` + tt.href + `" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("unresolved Pattern href must fail closed, got %#v", got)
			}
		})
	}
}
