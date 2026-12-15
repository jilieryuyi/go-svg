package svg2image

import (
	"image"
	"testing"
)

func TestBlendFilterSurfacesNoCompositeTransparentInputs(t *testing.T) {
	tests := []struct {
		name string
		source [4]uint8
		backdrop [4]uint8
		want [4]uint8
	}{
		{
			name: "transparent source stays transparent",
			source: [4]uint8{0, 0, 0, 0},
			backdrop: [4]uint8{0, 0, 255, 255},
			want: [4]uint8{0, 0, 0, 0},
		},
		{
			name: "transparent backdrop leaves source unchanged",
			source: [4]uint8{128, 32, 0, 128},
			backdrop: [4]uint8{0, 0, 0, 0},
			want: [4]uint8{128, 32, 0, 128},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := image.NewRGBA(image.Rect(0, 0, 1, 1))
			b := image.NewRGBA(image.Rect(0, 0, 1, 1))
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(a.Pix, tc.source[:])
			copy(b.Pix, tc.backdrop[:])

			blendFilterSurfacesNoComposite(dst, a, b, "screen")
			for channel, want := range tc.want {
				if got := dst.Pix[channel]; got != want {
					t.Errorf("channel %d = %d, want %d (pixel %v)", channel, got, want, dst.Pix)
				}
			}
		})
	}
}

func TestSVGBlendInvalidNoCompositeValueUsesSourceOver(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="blend-invalid-no-composite" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="blue" flood-opacity="0.5" x="1" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="invalid"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#blend-invalid-no-composite)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 5, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	want := [4]uint8{64, 0, 64, 191}
	values := [4]uint8{got.R, got.G, got.B, got.A}
	for channel := range values {
		delta := int(values[channel]) - int(want[channel])
		if delta < 0 {
			delta = -delta
		}
		if delta > 4 {
			t.Errorf("channel %d = %d, want %d ± 4 (pixel %#v)", channel, values[channel], want[channel], got)
		}
	}
}
