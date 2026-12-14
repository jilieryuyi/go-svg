package svg2image

import "testing"

func TestPatternStrokeClosedPathMatchesSolidPaintWithDash(t *testing.T) {
	cases := []struct {
		name string
		dash string
	}{
		{name: "continuous", dash: "100 10"},
		{name: "separated-runs", dash: "12 4"},
		{name: "seam-near-gap", dash: "47.999999999 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stroke string) []byte {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
					<defs><pattern id="solid" patternUnits="userSpaceOnUse" width="2" height="2">
						<rect width="2" height="2" fill="red"/>
					</pattern></defs>
					<path d="M4 4 H20 V20 H4 Z" fill="none" stroke="` + stroke + `"
						stroke-width="3" stroke-linecap="round" stroke-linejoin="round"
						stroke-dasharray="` + tc.dash + `"/>
				</svg>`)
				img, err := Render(src, Options{Width: 24, Height: 24})
				if err != nil {
					t.Fatalf("Render with stroke %q failed: %v", stroke, err)
				}
				return img.Pix
			}
			patternPixels := render("url(#solid)")
			solidPixels := render("red")
			if string(patternPixels) != string(solidPixels) {
				t.Fatalf("closed-path Pattern stroke differs from solid paint for stroke-dasharray=%q", tc.dash)
			}
		})
	}
}
