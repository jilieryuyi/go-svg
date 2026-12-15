package svg2image

import "testing"

func TestSVGGaussianBlurPrimitiveRegionIntersectsFilterRegion(t *testing.T) {
	tests := []struct {
		name string
		x, y, width, height string
		want imageRect
	}{
		{name: "partial overlap clipped by filter region", x: "-1", y: "2", width: "3", height: "3", want: imageRect{minX: 0, minY: 2, maxX: 2, maxY: 5}},
		{name: "disjoint primitive region", x: "8", y: "2", width: "2", height: "3", want: imageRect{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
				<defs>
					<filter id="region-intersection" filterUnits="userSpaceOnUse"
						x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
						<feGaussianBlur stdDeviation="0.7" x="` + tt.x + `" y="` + tt.y + `" width="` + tt.width + `" height="` + tt.height + `"/>
					</filter>
				</defs>
				<rect width="7" height="7" fill="red" filter="url(#region-intersection)"/>
			</svg>`)
			img, err := Render(source, Options{Width: 7, Height: 7})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 7; y++ {
				for x := 0; x < 7; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= tt.want.minX && x < tt.want.maxX && y >= tt.want.minY && y < tt.want.maxY
					if inside {
						if got.A == 0 || got.R == 0 {
							t.Errorf("pixel inside region intersection at (%d,%d) = %#v, want red contribution", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside region intersection at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}

// imageRect keeps expected pixel bounds explicit without coupling the fixture
// to the implementation's internal rectangle helpers.
type imageRect struct {
	minX, minY, maxX, maxY int
}
