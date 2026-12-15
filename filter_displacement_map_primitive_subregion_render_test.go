package svg2image

import "testing"

func TestSVGDisplacementMapOutputIsClippedByPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feDisplacementMap in="SourceGraphic" in2="SourceGraphic" scale="2"
				xChannelSelector="R" yChannelSelector="G" x="3" y="1" width="2" height="3"/>
		</filter></defs>
		<rect x="2" y="1" width="4" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	inside := false
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if x >= 3 && x < 5 && y >= 1 && y < 4 {
				if got.A > 0 {
					inside = true
				}
				continue
			}
			if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside primitive subregion", x, y, got)
			}
		}
	}
	if !inside {
		t.Fatal("displacement map produced no output inside primitive subregion")
	}
}
