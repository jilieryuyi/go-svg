package svg2image

import "testing"

func TestPatternStrokeComposesWithDashArrayAndOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="6" viewBox="0 0 16 6">
		<defs>
			<pattern id="solid-red" patternUnits="userSpaceOnUse" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<path d="M1 3 H15" fill="none" stroke="url(#solid-red)"
			stroke-width="2" stroke-dasharray="4 4" stroke-opacity="0.5"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 6})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{2, 3, 10, 11} {
		got := img.RGBAAt(x, 3)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 110 || got.A > 145 {
			t.Errorf("dashed Pattern stroke should retain red paint with approximately half opacity at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{6, 7, 14, 15} {
		got := img.RGBAAt(x, 3)
		if got.A != 0 {
			t.Errorf("stroke dash gap should remain transparent at x=%d, got %#v", x, got)
		}
	}
}
