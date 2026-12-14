package svg2image

import "testing"

func TestSVGFilterMorphologyDilateUsesIndependentHorizontalAndVerticalRadii(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
		<defs>
			<filter id="morph" x="0" y="0" width="7" height="7" filterUnits="userSpaceOnUse">
				<feMorphology operator="dilate" radius="1 2"/>
			</filter>
		</defs>
		<rect x="3" y="3" width="1" height="1" fill="red" filter="url(#morph)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 7, 7
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }

	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			wantAlpha := uint8(0)
			if x >= 2 && x <= 4 && y >= 1 && y <= 5 { wantAlpha = 255 }
			if got := img.RGBAAt(x, y); got.A != wantAlpha {
				t.Errorf("dilate pixel at (%d,%d) = %#v, want alpha %d for radius 1 2", x, y, got, wantAlpha)
			}
		}
	}
}
