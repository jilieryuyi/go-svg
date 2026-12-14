package svg2image

import "testing"

func TestPatternHrefDoesNotCopyTemplatePresentationAttributes(t *testing.T) {
	tests := []struct {
		name        string
		derivedFill string
		want        string
	}{
		{name: "inherits from derived Pattern ancestors", want: "green"},
		{name: "derived Pattern presentation attribute wins", derivedFill: ` fill="blue"`, want: "blue"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<g fill="green">
					<defs>
						<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red">
							<rect width="2" height="4"/>
						</pattern>
						<pattern id="derived" href="#base"` + tt.derivedFill + `/>
					</defs>
				</g>
				<rect width="8" height="4" fill="yellow"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(0, 2)
			switch tt.want {
			case "green":
				if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
					t.Fatalf("template fill must not override derived Pattern ancestor fill; got %#v", got)
				}
			case "blue":
				if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
					t.Fatalf("derived Pattern fill should override its ancestor; got %#v", got)
				}
			}
			if gap := img.RGBAAt(3, 2); gap.A != 0 {
				t.Fatalf("transparent template tile gap was unexpectedly painted: %#v", gap)
			}
		})
	}
}
