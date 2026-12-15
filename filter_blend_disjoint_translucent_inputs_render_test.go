package svg2image

import "testing"

func TestSVGBlendDisjointTranslucentInputsPreserveEachAlpha(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-disjoint-translucent-inputs" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.25" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.75" x="5" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-disjoint-translucent-inputs)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPixel := func(x, y int, want [4]uint8, tolerance uint8) {
		t.Helper()
		got := img.RGBAAt(x, y)
		values := [4]uint8{got.R, got.G, got.B, got.A}
		for channel := range values {
			delta := int(values[channel]) - int(want[channel])
			if delta < 0 {
				delta = -delta
			}
			if delta > int(tolerance) {
				t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± %d (pixel %#v)", x, y, channel, values[channel], want[channel], tolerance, got)
			}
		}
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			switch {
			case y == 1 && x >= 1 && x < 3:
				// With no backdrop sample, the source retains its own alpha.
				assertPixel(x, y, [4]uint8{64, 0, 0, 64}, 3)
			case y == 1 && x >= 5 && x < 7:
				// With no source sample, the backdrop remains unchanged.
				assertPixel(x, y, [4]uint8{0, 0, 191, 191}, 3)
			default:
				if got := img.RGBAAt(x, y); got.A != 0 {
					t.Errorf("pixel outside disjoint input regions at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
