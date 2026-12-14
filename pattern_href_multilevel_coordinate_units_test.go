package svg2image

import "testing"

func TestPatternHrefMultiLevelCoordinateUnitOverrides(t *testing.T) {
	tests := []struct {
		name string
		svg string
		width, height int
		paintedX []int
		transparentX []int
		wantRed bool
	}{
		{
			name: "middle overrides inherited patternUnits while content units remain inherited",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
						x="0" y="0" width="50%" height="100%">
						<rect x="0" y="0" width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="middle" href="#base" patternUnits="userSpaceOnUse" width="4" height="4"/>
					<pattern id="leaf" href="#middle"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{4, 5, 8, 9},
			transparentX: []int{2, 3, 6, 7},
			wantRed: true,
		},
		{
			name: "middle overrides inherited patternContentUnits while tile units remain inherited",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
						x="0" y="0" width="4" height="4">
						<rect x="0" y="0" width="25%" height="100%" fill="blue"/>
					</pattern>
					<pattern id="middle" href="#base" patternContentUnits="userSpaceOnUse"/>
					<pattern id="leaf" href="#middle"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{2, 4, 5, 6, 8, 9},
			transparentX: []int{3, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, 2)
				if got.A < 240 {
					t.Errorf("inherited coordinate units did not paint at (%d,2): %#v", x, got)
					continue
				}
				if tt.wantRed && got.R < 240 {
					t.Errorf("expected inherited red content at (%d,2): %#v", x, got)
				}
				if !tt.wantRed && got.B < 240 {
					t.Errorf("expected overridden blue content at (%d,2): %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Errorf("coordinate-unit override painted unexpected pixel at (%d,2): %#v", x, got)
				}
			}
		})
	}
}
