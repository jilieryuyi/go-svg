package svg2image

import (
	"fmt"
	"testing"
)

// These expected pixels are computed from the W3C blend-mode equations for
// opaque source #cc4d1a and backdrop #336699 in sRGB. Keeping this as a
// public-Render test exercises SVG input resolution, primitive dispatch,
// compositing, and final surface encoding together.
func TestSVGFeBlendAllModesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{204, 77, 26, 255}},
		{"multiply", [4]uint8{41, 31, 16, 255}},
		{"screen", [4]uint8{214, 148, 163, 255}},
		{"overlay", [4]uint8{82, 62, 72, 255}},
		{"darken", [4]uint8{51, 77, 26, 255}},
		{"lighten", [4]uint8{204, 102, 153, 255}},
		{"color-dodge", [4]uint8{255, 146, 170, 255}},
		{"color-burn", [4]uint8{0, 0, 0, 255}},
		{"hard-light", [4]uint8{173, 62, 31, 255}},
		{"soft-light", [4]uint8{89, 78, 104, 255}},
		{"difference", [4]uint8{153, 25, 127, 255}},
		{"exclusion", [4]uint8{173, 117, 148, 255}},
		{"hue", [4]uint8{146, 74, 44, 255}},
		{"saturation", [4]uint8{20, 109, 198, 255}},
		{"color", [4]uint8{187, 60, 9, 255}},
		{"luminosity", [4]uint8{68, 119, 170, 255}},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="#cc4d1a" result="source"/>
					<feFlood flood-color="#336699" result="backdrop"/>
					<feBlend in="source" in2="backdrop" mode="%s"/>
				</filter></defs>
				<rect width="1" height="1" fill="white" filter="url(#f)"/>
			</svg>`, tc.mode)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid mode %q: %v", tc.mode, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.mode, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}
