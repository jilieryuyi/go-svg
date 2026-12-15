package svg2image

import "testing"

func TestSVGFilterOffsetIgnoresColorInterpolationFilters(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="2"
				color-interpolation-filters="` + colorSpace + `">
				<feOffset dx="0.5" dy="0"/>
			</filter></defs>
			<rect x="0" y="0" width="2" height="2" fill="#808080" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 4, Height: 2})
		if err != nil {
			t.Fatalf("Render(%s): %v", colorSpace, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	sRGB := render("sRGB")
	linearRGB := render("linearRGB")
	if len(sRGB) != len(linearRGB) {
		t.Fatalf("rendered buffers differ in length: sRGB=%d linearRGB=%d", len(sRGB), len(linearRGB))
	}
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			t.Fatalf("feOffset changed under color-interpolation-filters at byte %d: sRGB=%d linearRGB=%d", i, sRGB[i], linearRGB[i])
		}
	}
}
