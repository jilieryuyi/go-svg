package svg2image

import "testing"

func TestSVGDropShadowCompositesSourceAndShadowInSelectedColorSpace(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
				color-interpolation-filters="` + colorSpace + `">
				<feDropShadow dx="2" dy="1" stdDeviation="0"
					flood-color="#00ff00" flood-opacity=".5"/>
			</filter></defs>
			<rect x="2" y="2" width="3" height="3" fill="#ff0000" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 8})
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
	different := false
	for i := range sRGB {
		if sRGB[i] != linearRGB[i] {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("feDropShadow source/shadow compositing should differ between sRGB and linearRGB")
	}
}
