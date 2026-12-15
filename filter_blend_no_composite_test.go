package svg2image

import (
	"image"
	"testing"
)

func TestBlendFilterSurfacesNoCompositeModes(t *testing.T) {
	tests := []struct {
		mode string
		want [4]uint8
	}{
		{"normal", [4]uint8{64, 32, 16, 128}},
		{"multiply", [4]uint8{40, 24, 14, 128}},
		{"screen", [4]uint8{72, 56, 58, 128}},
		{"darken", [4]uint8{48, 32, 16, 128}},
		{"lighten", [4]uint8{64, 48, 56, 128}},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			a.Pix = []uint8{64, 32, 16, 128}
			b.Pix = []uint8{32, 64, 96, 128}

			blendFilterSurfacesNoComposite(dst, a, b, tc.mode)
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("%s channel %d = %d, want %d (pixel %v)", tc.mode, channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGBlendNoCompositePreservesSourceAlphaAndRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<filter id="blend-no-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="4" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="3" y="1" width="4" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="normal" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="8" height="3" fill="white" filter="url(#blend-no-composite)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 8, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			if y == 1 && x >= 1 && x < 5 {
				if got.R < 124 || got.R > 132 || got.G > 3 || got.B > 3 || got.A < 124 || got.A > 132 {
					t.Errorf("source region at (%d,%d) = %#v, want premultiplied half-alpha red", x, y, got)
				}
				continue
			}
			if got.A != 0 {
				t.Errorf("pixel outside no-composite source region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
