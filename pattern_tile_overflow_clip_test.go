package svg2image

import "testing"

func TestPatternContentIsClippedToTileByDefault(t *testing.T) {
	for _, overflow := range []string{"", `overflow="hidden"`} {
		name := "default"
		if overflow != "" {
			name = "explicit_hidden"
		}
		t.Run(name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4" viewBox="0 0 4 4" ` + overflow + `>
						<rect x="3" y="0" width="2" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range []int{0, 1, 2, 4, 5, 6} {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Fatalf("content outside tile leaked into x=%d: %#v", x, got)
				}
			}
			for _, x := range []int{3, 7} {
				if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
					t.Fatalf("in-tile content missing at x=%d: %#v", x, got)
				}
			}
		})
	}
}
