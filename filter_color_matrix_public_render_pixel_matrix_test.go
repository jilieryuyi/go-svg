package svg2image

import (
	"fmt"
	"testing"
)

// Fixed sRGB pixels exercise the four normative feColorMatrix types through
// the public API. The matrix case also uses comma/whitespace-separated values
// to cover the SVG number-list grammar at the rendering boundary.
func TestSVGFeColorMatrixTypesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		name   string
		attrs  string
		want   [4]uint8
	}{
		{
			name:  "matrix channel permutation",
			attrs: `type="matrix" values="0,1,0,0,0 0,0,1,0,0 1,0,0,0,0 0,0,0,1,0"`,
			want:  [4]uint8{77, 26, 204, 255},
		},
		{
			name:  "saturate zero",
			attrs: `type="saturate" values="0"`,
			want:  [4]uint8{100, 100, 100, 255},
		},
		{
			name:  "hue rotate ninety degrees",
			attrs: `type="hueRotate" values="90"`,
			want:  [4]uint8{26, 133, 0, 255},
		},
		{
			name:  "luminance to alpha",
			attrs: `type="luminanceToAlpha"`,
			want:  [4]uint8{0, 0, 0, 100},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feColorMatrix %s/>
				</filter></defs>
				<rect width="1" height="1" fill="#cc4d1a" filter="url(#f)"/>
			</svg>`, tc.attrs)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid feColorMatrix %s: %v", tc.name, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.name, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

func TestSVGFeColorMatrixPublicRenderAlphaPremultiplication(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feColorMatrix type="matrix" values="
				1 0 0 0 0
				0 1 0 0 0
				0 0 1 0 0
				0 0 0 0.5 0"/>
		</filter></defs>
		<rect width="1" height="1" fill="#cc4d1a" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 1, Height: 1})
	if err != nil {
		t.Fatalf("Render rejected alpha matrix: %v", err)
	}
	got := img.RGBAAt(0, 0)
	want := [4]uint8{102, 39, 13, 128}
	pixel := [4]uint8{got.R, got.G, got.B, got.A}
	for channel, value := range want {
		if pixel[channel] != value {
			t.Errorf("alpha matrix channel %d = %d, want %d; pixel=%v", channel, pixel[channel], value, pixel)
		}
	}
}
