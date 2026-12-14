package svg2image

import "testing"

func TestContextualPatternResolvesGradientHrefContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="base-gradient" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="red"/>
			</linearGradient>
			<linearGradient id="derived-gradient" href="#base-gradient"/>
			<pattern id="context-gradient-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#derived-gradient)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context-gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("contextual Pattern child should paint opaque red through inherited Gradient at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("contextual Pattern tile gap should remain transparent at x=%d; got %#v", x, got)
		}
	}
}
