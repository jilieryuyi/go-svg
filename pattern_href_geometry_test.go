package svg2image

import "testing"

func TestPatternHrefInheritsTileGeometryAndTransform(t *testing.T) {
	tests := []struct {
		name         string
		derivedAttrs string
		paintedX     []int
		transparentX []int
		paintedY     []int
		transparentY []int
		sampleYAtX   int
	}{
		{
			name:         "inherits x y width height and patternTransform",
			paintedX:     []int{2, 3, 6, 7, 10, 11},
			transparentX: []int{0, 1, 4, 5, 8, 9},
			paintedY:     []int{2, 3, 6, 7},
			transparentY: []int{0, 1, 4, 5},
			sampleYAtX:   2,
		},
		{
			name:         "derived x and patternTransform override inherited values",
			derivedAttrs: ` x="0" patternTransform="translate(0 0)"`,
			paintedX:     []int{0, 1, 4, 5, 8, 9},
			transparentX: []int{2, 3, 6, 7, 10, 11},
			paintedY:     []int{2, 6},
			transparentY: []int{0, 3, 4, 7},
			sampleYAtX:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="4" patternTransform="translate(1 1)">
						<rect width="2" height="2" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"` + tt.derivedAttrs + `/>
				</defs>
				<rect width="12" height="8" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, 2)
				if got.R < 240 || got.A < 240 {
					t.Errorf("expected inherited Pattern content at x=%d, got %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				got := img.RGBAAt(x, 2)
				if got.A != 0 {
					t.Errorf("expected transparent Pattern gap at x=%d, got %#v", x, got)
				}
			}
			for _, y := range tt.paintedY {
				got := img.RGBAAt(tt.sampleYAtX, y)
				if got.R < 240 || got.A < 240 {
					t.Errorf("expected inherited Pattern content at y=%d, got %#v", y, got)
				}
			}
			for _, y := range tt.transparentY {
				got := img.RGBAAt(tt.sampleYAtX, y)
				if got.A != 0 {
					t.Errorf("expected transparent Pattern gap at y=%d, got %#v", y, got)
				}
			}
		})
	}
}
