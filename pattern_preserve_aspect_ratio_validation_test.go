package svg2image

import "testing"

func TestPatternInvalidPreserveAspectRatioDoesNotPaint(t *testing.T) {
	for _, value := range []string{
		"xMidYMid meet extra",
		"defer",
		"xMidYMid stretch",
	} {
		t.Run(value, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
						viewBox="0 0 4 4" preserveAspectRatio="` + value + `">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("malformed preserveAspectRatio %q must not paint: %#v", value, got)
			}
		})
	}
}

func TestPatternPreserveAspectRatioAcceptsValidForms(t *testing.T) {
	for _, value := range []string{
		"xMidYMid",
		"xMaxYMin slice",
		"none",
		"none meet",
		"none slice",
		"defer xMinYMax meet",
	} {
		t.Run(value, func(t *testing.T) {
			if _, ok := patternViewBoxTransform("0 0 4 4", value, 16, 16); !ok {
				t.Fatalf("valid preserveAspectRatio %q was rejected", value)
			}
		})
	}
}
