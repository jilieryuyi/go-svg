package svg2image

import "testing"

func TestSVGDisplacementMapColorInterpolationAppliesToIn2(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4"
				color-interpolation-filters="` + colorSpace + `">
				<feFlood flood-color="#808080" x="0" y="0" width="8" height="4" result="map"/>
				<feDisplacementMap in="SourceGraphic" in2="map" scale="4"
					xChannelSelector="R" yChannelSelector="G"/>
			</filter></defs>
			<g filter="url(#f)">
				<rect x="0" y="0" width="2" height="4" fill="#ff0000"/>
				<rect x="2" y="0" width="2" height="4" fill="#00ff00"/>
				<rect x="4" y="0" width="2" height="4" fill="#0000ff"/>
				<rect x="6" y="0" width="2" height="4" fill="#ffffff"/>
			</g>
		</svg>`)
		img, err := Render(source, Options{Width: 8, Height: 4})
		if err != nil {
			t.Fatalf("Render(%s): %v", colorSpace, err)
		}
		return append([]byte(nil), img.(*image.RGBA).Pix...)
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
		t.Fatal("mid-gray displacement map should produce different sampling under sRGB and linearRGB because only in2 is converted")
	}
}
