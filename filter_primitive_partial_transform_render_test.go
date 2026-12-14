package svg2image

import "testing"

func TestSVGFilterPartialPrimitiveDefaultsRenderThroughTransforms(t *testing.T) {
	tests := []struct {
		name string
		transform string
		want map[[2]int]bool
	}{
		{
			name: "rotation",
			transform: "translate(6 0) rotate(90)",
			want: map[[2]int]bool{{3, 2}: true, {4, 2}: true},
		},
		{
			name: "skew",
			transform: "skewX(45)",
			want: map[[2]int]bool{{3, 1}: true, {4, 1}: true, {5, 1}: true, {3, 2}: true, {4, 2}: true, {5, 2}: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
				<defs>
					<filter id="transformed-partial-region" filterUnits="userSpaceOnUse" x="-10" y="-10" width="30" height="30" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
						<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="small"/>
						<feOffset in="small" dx="0" dy="0" x="2"/>
					</filter>
				</defs>
				<rect x="0" y="0" width="10" height="10" transform="` + tt.transform + `" fill="white" filter="url(#transformed-partial-region)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 12, Height: 12})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 12; y++ {
				for x := 0; x < 12; x++ {
					got := img.RGBAAt(x, y)
					if tt.want[[2]int{x, y}] {
						if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
							t.Errorf("pixel at (%d,%d) = %#v, want opaque red", x, y, got)
						}
					} else if got.A != 0 {
						t.Errorf("pixel outside transformed partial primitive region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
