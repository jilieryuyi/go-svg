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
				<rect width="8" height="4" fill="url(#derived)"/>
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

func TestPatternHrefMultiLevelShadowContentUsesLeafHostStyles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<g fill="green" color="#00aa00">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red" color="red">
					<rect x="0" width="1" height="4"/>
					<rect x="1" width="1" height="4" fill="currentColor"/>
					<rect x="2" width="1" height="4" fill="blue"/>
				</pattern>
				<pattern id="middle" href="#base" style="fill: purple; color: purple"/>
				<pattern id="leaf" href="#middle"/>
			</defs>
		</g>
		<rect width="8" height="4" fill="url(#leaf)" color="red"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		x    int
		want string
	}{
		{x: 0, want: "green"},
		{x: 1, want: "currentColor from leaf ancestor"},
		{x: 2, want: "explicit child blue"},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.x, 2)
		switch tc.want {
		case "green":
			if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("multi-level template content should inherit leaf ancestor fill at x=%d; got %#v", tc.x, got)
			}
		case "currentColor from leaf ancestor":
			if got.G < 150 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("currentColor in cloned content should resolve against leaf host ancestry at x=%d; got %#v", tc.x, got)
			}
		case "explicit child blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("explicit child presentation attribute should override inherited host style at x=%d; got %#v", tc.x, got)
			}
		}
	}
	if gap := img.RGBAAt(3, 2); gap.A != 0 {
		t.Fatalf("unpainted area of the cloned template tile should remain transparent: %#v", gap)
	}
}
