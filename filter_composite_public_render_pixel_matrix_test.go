package svg2image

import (
	"fmt"
	"testing"
)

// Each case uses two half-transparent named flood inputs. Expected values
// follow the Porter-Duff factors or the component-wise arithmetic equation.
func TestSVGFeCompositeAllOperatorsPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		operator string
		attrs    string
		want     [4]uint8
	}{
		{"over", "", [4]uint8{128, 0, 64, 192}},
		{"in", "", [4]uint8{64, 0, 0, 64}},
		{"out", "", [4]uint8{64, 0, 0, 64}},
		{"atop", "", [4]uint8{64, 0, 64, 128}},
		{"xor", "", [4]uint8{64, 0, 64, 128}},
		{"lighter", "", [4]uint8{128, 0, 128, 255}},
		{"arithmetic", `k1="1" k2="0.5" k3="0.25" k4="0.1"`, [4]uint8{90, 26, 58, 186}},
	}

	for _, tc := range tests {
		t.Run(tc.operator, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="#ff0000" flood-opacity="0.5" result="source"/>
					<feFlood flood-color="#0000ff" flood-opacity="0.5" result="backdrop"/>
					<feComposite in="source" in2="backdrop" operator="%s" %s/>
				</filter></defs>
				<rect width="1" height="1" fill="white" filter="url(#f)"/>
			</svg>`, tc.operator, tc.attrs)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid operator %q: %v", tc.operator, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.operator, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}
