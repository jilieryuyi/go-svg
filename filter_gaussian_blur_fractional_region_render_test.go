package svg2image

import "testing"

func TestSVGGaussianBlurFractionalNegativePrimitiveRegionClipsToViewport(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="6">
		<defs>
			<filter id="fractional-negative-blur" filterUnits="userSpaceOnUse"
				x="0" y="0" width="6" height="6" primitiveUnits="userSpaceOnUse">
				<feGaussianBlur in="SourceGraphic" stdDeviation="0.8"
					x="-1.5" y="1.25" width="3.25" height="2.5"/>
			</filter>
		</defs>
		<rect width="6" height="6" fill="red" filter="url(#fractional-negative-blur)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 6})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The user-space primitive rectangle is [-1.5,1.75) x [1.25,3.75).
	// Raster bounds use floor(min)/ceil(max), then clip to the 6x6 viewport.
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 0 && x < 2 && y >= 1 && y < 4
			if inside {
				if got.R == 0 || got.A == 0 {
					t.Errorf("pixel inside fractional primitive region at (%d,%d) = %#v, want blurred red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside fractional primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
