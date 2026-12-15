package svg2image

import (
	"fmt"
	"testing"
)

func TestSVGBlendNoCompositeRenderModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{128, 0, 0, 128}},
		{"multiply", [4]uint8{64, 0, 0, 128}},
		{"screen", [4]uint8{128, 0, 64, 128}},
		{"darken", [4]uint8{64, 0, 0, 128}},
		{"lighten", [4]uint8{128, 0, 64, 128}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			source := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"5\" height=\"3\"><defs><filter id=\"f\" filterUnits=\"userSpaceOnUse\" x=\"0\" y=\"0\" width=\"5\" height=\"3\" primitiveUnits=\"userSpaceOnUse\" color-interpolation-filters=\"sRGB\"><feFlood flood-color=\"red\" flood-opacity=\"0.5\" x=\"1\" y=\"1\" width=\"3\" height=\"1\" result=\"source\"/><feFlood flood-color=\"blue\" flood-opacity=\"0.5\" x=\"2\" y=\"1\" width=\"3\" height=\"1\" result=\"backdrop\"/><feBlend in=\"source\" in2=\"backdrop\" mode=\"%s\" no-composite=\"no-composite\"/></filter></defs><rect width=\"5\" height=\"3\" fill=\"white\" filter=\"url(#f)\"/></svg>", tc.mode)
			img, err := Render([]byte(source), Options{Width: 5, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for y := 0; y < 3; y++ {
				for x := 0; x < 5; x++ {
					got := img.RGBAAt(x, y)
					if y == 1 && x >= 1 && x < 4 {
						want := [4]uint8{128, 0, 0, 128}
						if x >= 2 {
							want = tc.want
						}
						values := [4]uint8{got.R, got.G, got.B, got.A}
						for channel := range values {
							delta := int(values[channel]) - int(want[channel])
							if delta < 0 {
								delta = -delta
							}
							if delta > 4 {
								t.Errorf("pixel at (%d,%d) channel %d = %d, want %d ± 4 (pixel %#v)", x, y, channel, values[channel], want[channel], got)
							}
						}
						continue
					}
					if got.A != 0 {
						t.Errorf("pixel outside source region at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
		})
	}
}
