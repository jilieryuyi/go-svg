package svg2image

import "testing"

func TestPatternMixedCoordinateModesRenderContextualContent(t *testing.T) {
	tests := []struct {
		name string
		src []byte
		paintedX []int
		transparentX []int
		y int
		width int
		height int
	}{
		{
			name: "user-space tile with object-bounding-box content",
			src: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
						<rect x="0" y="0" width="0.25" height="1" fill="blue"/>
					</pattern>
				</defs>
				<rect width="8" height="4" fill="url(#p)"/>
			</svg>`),
			paintedX: []int{0, 4},
			transparentX: []int{2, 6},
			y: 2,
			width: 8,
			height: 4,
		},
		{
			name: "object-bounding-box tile with user-space content",
			src: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="p" patternUnits="objectBoundingBox" width="0.5" height="1">
						<rect x="0" y="0" width="2" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#p)"/>
			</svg>`),
			paintedX: []int{2, 6},
			transparentX: []int{4, 8},
			y: 2,
			width: 12,
			height: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render(tt.src, Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, tt.y)
				if got.A < 240 || got.R+got.G+got.B < 240 {
					t.Errorf("expected contextual Pattern content at (%d,%d), got %#v", x, tt.y, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, tt.y); got.A != 0 {
					t.Errorf("expected transparent tile gap at (%d,%d), got %#v", x, tt.y, got)
				}
			}
		})
	}
}
