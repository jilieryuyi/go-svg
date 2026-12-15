package svg2image

import "testing"

func TestSVGGaussianBlurSpreadIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feGaussianBlur in="SourceGraphic" stdDeviation="1" x="4" y="0" width="2" height="8"/>
		</filter></defs>
		<rect x="3" y="2" width="1" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	insideHasBlur := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x >= 4 && x < 6 {
				if got.A > 0 {
					insideHasBlur = true
				}
				continue
			}
			if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion [4,6)", x, y, got)
			}
		}
	}
	if !insideHasBlur {
		t.Fatal("Gaussian blur produced no pixels inside its primitive subregion")
	}
}
