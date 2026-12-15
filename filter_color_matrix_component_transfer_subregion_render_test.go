package svg2image

import "testing"

// This fixture deliberately overlaps the two primitive subregions by one
// pixel. It exercises primitive output clipping, named-result lookup, and
// color-space conversion between feColorMatrix and feComponentTransfer.
func TestSVGFilterColorMatrixComponentTransferNamedChainIntersectsPrimitiveSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="linearRGB">
			<feColorMatrix type="saturate" values="0" x="4" y="0" width="2" height="8"
				result="linearGray"/>
			<feComponentTransfer in="linearGray" x="5" y="0" width="2" height="8">
				<feFuncG type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="10" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render color-matrix/component-transfer subregion chain: %v", err)
	}

	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x == 5 {
				// Saturation zero maps linear red to Rec.709 gray. The second
				// primitive halves only linear-light green before sRGB encoding.
				if got.R < 121 || got.R > 133 || got.G < 85 || got.G > 98 ||
					got.B < 121 || got.B > 133 || got.A < 240 {
					t.Fatalf("overlap pixel (%d,%d) = %#v, want approximately (127,91,127,255)", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the intersection of primitive subregions", x, y, got)
			}
		}
	}
}
