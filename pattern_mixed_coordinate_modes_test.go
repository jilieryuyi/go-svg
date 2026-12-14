package svg2image

import "testing"

func TestPatternMixedCoordinateModesRemainUnpaintedUntilContextualRendering(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits string
	}{
		{"user-space tile with object-bounding-box content", "userSpaceOnUse", "objectBoundingBox"},
		{"object-bounding-box tile with user-space content", "objectBoundingBox", "userSpaceOnUse"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<pattern id="p" patternUnits="` + tt.patternUnits + `"
						patternContentUnits="` + tt.contentUnits + `" x="0" y="0" width="4" height="4">
						<rect width="2" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect x="2" y="1" width="8" height="6" fill="url(#p)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(3, 2); got.A != 0 {
				t.Fatalf("mixed coordinate mode %q/%q must not be approximated by a shared tile: %#v", tt.patternUnits, tt.contentUnits, got)
			}
		})
	}
}
