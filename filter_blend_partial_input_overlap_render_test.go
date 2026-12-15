package svg2image

import "testing"

func TestSVGBlendPartiallyOverlappingInputRegions(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-partial-input-overlap" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="4" height="1" result="left"/>
				<feFlood flood-color="blue" x="3" y="1" width="4" height="1" result="right"/>
				<feBlend in="left" in2="right" mode="normal"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-partial-input-overlap)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y == 1 && x >= 1 && x < 5:
				// feBlend's normal mode composites the first input over
				// the second input; the opaque first input wins in overlap.
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("first-input region at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y == 1 && x >= 5 && x < 7:
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("second-only region at (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside input-region union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}
