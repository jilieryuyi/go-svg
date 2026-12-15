package svg2image

import "testing"

func TestSVGGaussianBlurClipsOutputToPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<defs>
			<filter id="blur-subregion" filterUnits="userSpaceOnUse"
				x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
				<feGaussianBlur in="SourceGraphic" stdDeviation="1"
					x="3" y="3" width="1" height="1"/>
			</filter>
		</defs>
		<rect width="7" height="7" fill="red" filter="url(#blur-subregion)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 7})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 && y == 3 {
				if got.R == 0 || got.A == 0 {
					t.Errorf("primitive-region pixel = %#v, want nontransparent blurred red", got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside blur primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
