package svg2image

import "testing"

func TestSVGFilterMorphologyErodeUsesTransparentAlphaInGap(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="erode" x="0" y="0" width="5" height="1" filterUnits="userSpaceOnUse">
				<feMorphology operator="erode" radius="1 0"/>
			</filter>
		</defs>
		<g filter="url(#erode)">
			<rect x="0" y="0" width="2" height="1" fill="red"/>
			<rect x="3" y="0" width="2" height="1" fill="red"/>
		</g>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 1
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}

	for x := 0; x < 5; x++ {
		if got := img.RGBAAt(x, 0); got.A != 0 {
			t.Errorf("eroded pixel at (%d,0) = %#v, want transparent because its 3-pixel neighborhood includes a transparent sample", x, got)
		}
	}
}
