package svg2image

import "testing"

func TestPatternHrefMultiLevelPatternTransformOverrides(t *testing.T) {
	tests := []struct {
		name            string
		baseTransform   string
		middleTransform string
		leafTransform   string
		redX            []int
		transparentX    []int
	}{
		{
			name:            "middle overrides base and leaf inherits middle",
			baseTransform:   "translate(1 0)",
			middleTransform: "translate(2 0)",
			redX:            []int{2, 6},
			transparentX:    []int{0, 1, 3, 4, 5, 7},
		},
		{
			name:          "leaf overrides base through an attribute-free middle",
			baseTransform: "translate(1 0)",
			leafTransform: "translate(3 0)",
			redX:          []int{3, 7},
			transparentX:  []int{0, 1, 2, 4, 5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseAttr := ""
			if tt.baseTransform != "" {
				baseAttr = ` patternTransform="` + tt.baseTransform + `"`
			}
			middleAttr := ""
			if tt.middleTransform != "" {
				middleAttr = ` patternTransform="` + tt.middleTransform + `"`
			}
			leafAttr := ""
			if tt.leafTransform != "" {
				leafAttr = ` patternTransform="` + tt.leafTransform + `"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"` + baseAttr + `>
						<rect width="1" height="4" fill="red"/>
					</pattern>
					<pattern id="middle" href="#base"` + middleAttr + `/>
					<pattern id="leaf" href="#middle"` + leafAttr + `/>
				</defs>
				<rect width="8" height="4" fill="url(#leaf)"/>
			</svg>`

			img, err := Render([]byte(svg), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.redX {
				got := img.RGBAAt(x, 2)
				if got.R < 240 || got.A < 240 {
					t.Errorf("nearest inherited patternTransform should paint red at (%d,2), got %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Errorf("overridden patternTransform painted unexpected pixel at (%d,2): %#v", x, got)
				}
			}
		})
	}
}
