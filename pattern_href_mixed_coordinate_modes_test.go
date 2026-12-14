package svg2image

import "testing"

func TestPatternHrefInheritsMixedCoordinateModes(t *testing.T) {
	tests := []struct {
		name          string
		svg           string
		width         int
		height        int
		paintedX      []int
		transparentX  []int
		y             int
		red           bool
	}{
		{
			name: "user-space tile with inherited object-bounding-box content",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
						<rect width="0.25" height="1" fill="blue"/>
					</pattern>
					<pattern id="derived" href="#base"/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`,
			width: 8, height: 4,
			paintedX: []int{0, 4},
			transparentX: []int{2, 6},
			y: 2,
		},
		{
			name: "object-bounding-box tile with inherited user-space content",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width="0.5" height="1">
						<rect width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#derived)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{2, 6},
			transparentX: []int{4, 8},
			y: 2,
			red: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, tt.y)
				if got.A < 240 {
					t.Errorf("inherited mixed-coordinate Pattern did not paint at (%d,%d): %#v", x, tt.y, got)
					continue
				}
				if tt.red && got.R < 240 {
					t.Errorf("expected inherited red content at (%d,%d): %#v", x, tt.y, got)
				}
				if !tt.red && got.B < 240 {
					t.Errorf("expected inherited blue content at (%d,%d): %#v", x, tt.y, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, tt.y); got.A != 0 {
					t.Errorf("expected transparent inherited tile gap at (%d,%d): %#v", x, tt.y, got)
				}
			}
		})
	}
}
