package svg2image

import "testing"

// The first kernel tap samples the upper-left diagonal neighbor when target
// is the lower-right cell. At the top-left output pixel this crosses both
// input boundaries, exercising the two-dimensional edge rule end to end.
func TestSVGConvolveMatrixTwoDimensionalEdgeModesPublicRender(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"duplicate", [4]uint8{255, 0, 0, 255}},
		{"wrap", [4]uint8{255, 255, 0, 255}},
		{"none", [4]uint8{0, 0, 0, 0}},
	}

	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feConvolveMatrix order="2 2" kernelMatrix="1 0 0 0"
						targetX="1" targetY="1" edgeMode="` + tc.mode + `"/>
				</filter></defs>
				<g filter="url(#f)">
					<rect width="1" height="1" fill="red"/>
					<rect x="1" width="1" height="1" fill="lime"/>
					<rect y="1" width="1" height="1" fill="blue"/>
					<rect x="1" y="1" width="1" height="1" fill="yellow"/>
				</g>
			</svg>`)
			img, err := Render(source, Options{Width: 2, Height: 2})
			if err != nil {
				t.Fatalf("Render(edgeMode=%s): %v", tc.mode, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			if pixel != tc.want {
				t.Fatalf("top-left 2D edge sample = %v, want %v", pixel, tc.want)
			}
		})
	}
}
