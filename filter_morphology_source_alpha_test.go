package svg2image

import "testing"

func TestSVGFilterMorphologyDilatesSourceAlphaWithoutSourceColor(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="alpha-morph" x="0" y="0" width="5" height="1" filterUnits="userSpaceOnUse">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1 0"/>
			</filter>
		</defs>
		<rect x="2" y="0" width="1" height="1" fill="red" filter="url(#alpha-morph)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for x := 0; x < 5; x++ {
		got := img.RGBAAt(x, 0)
		wantAlpha := uint8(0)
		if x >= 1 && x <= 3 {
			wantAlpha = 255
		}
		if got.A != wantAlpha {
			t.Errorf("SourceAlpha dilation at x=%d has alpha %d, want %d", x, got.A, wantAlpha)
		}
		if got.R != 0 || got.G != 0 || got.B != 0 {
			t.Errorf("SourceAlpha dilation at x=%d leaked source color: %#v", x, got)
		}
	}
}
