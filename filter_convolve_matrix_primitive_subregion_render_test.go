package svg2image

import "testing"

func TestSVGConvolveMatrixOutputIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feConvolveMatrix in="SourceGraphic" order="2 1" kernelMatrix="1 1"
				divisor="2" targetX="0" edgeMode="none" x="3" y="1" width="1" height="4"/>
		</filter></defs>
		<rect x="3" y="1" width="3" height="4" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x == 3 && y >= 1 && y < 5 {
				if got.R < 240 || got.A < 240 {
					t.Fatalf("pixel (%d,%d) = %#v, want opaque red convolution result inside primitive subregion", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion", x, y, got)
			}
		}
	}
}
