package svg2image

import "testing"

func TestSVGFilterMorphologyDilateUsesIndependentHorizontalAndVerticalRadii(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="5">
		<defs>
			<filter id="morph" x="0" y="0" width="5" height="5" filterUnits="userSpaceOnUse">
				<feMorphology operator="dilate" radius="1 2"/>
			</filter>
		</defs>
		<rect x="2" y="2" width="1" height="1" fill="red" filter="url(#morph)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 5
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }

	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			wantAlpha := uint8(0)
			if x >= 1 && x <= 3 { wantAlpha = 255 }
			if got := img.RGBAAt(x, y); got.A != wantAlpha {
				t.Errorf("dilate pixel at (%d,%d) = %#v, want alpha %d for radius 1 2", x, y, got, wantAlpha)
			}
		}
	}
}
