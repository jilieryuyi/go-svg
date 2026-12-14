package svg2image

import "testing"

func TestPatternStrokeMatchesSolidPaintForLineCapsAndJoins(t *testing.T) {
	cases := []struct {
		name string
		cap  string
		join string
	}{
		{name: "butt-miter", cap: "butt", join: "miter"},
		{name: "square-bevel", cap: "square", join: "bevel"},
		{name: "round-round", cap: "round", join: "round"},
		{name: "round-miter", cap: "round", join: "miter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render := func(stroke string) []byte {
				src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="20" viewBox="0 0 24 20">
					<defs><pattern id="solid" patternUnits="userSpaceOnUse" width="2" height="2">
						<rect width="2" height="2" fill="red"/>
					</pattern></defs>
					<path d="M4 4 H12 V14" fill="none" stroke="` + stroke + `"
						stroke-width="4" stroke-linecap="` + tc.cap + `" stroke-linejoin="` + tc.join + `"/>
				</svg>`)
				img, err := Render(src, Options{Width: 24, Height: 20})
				if err != nil {
					t.Fatalf("Render with stroke %q failed: %v", stroke, err)
				}
				return img.Pix
			}
			patternPixels := render("url(#solid)")
			solidPixels := render("red")
			if string(patternPixels) != string(solidPixels) {
				t.Fatalf("Pattern stroke pixels differ from equivalent solid stroke for linecap=%s linejoin=%s", tc.cap, tc.join)
			}
		})
	}
}
