package svg2image

import "testing"

func TestSVGFilterMergeConvertsEachInputInSelectedColorSpace(t *testing.T) {
	render := func(colorSpace string) []byte {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3">
			<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="4" height="3"
				color-interpolation-filters="` + colorSpace + `">
				<feFlood flood-color="#ff0000" flood-opacity=".5"
					x="0" y="0" width="4" height="3" result="red"/>
				<feFlood flood-color="#0000ff" flood-opacity=".5"
					x="0" y="0" width="4" height="3" result="blue"/>
				<feMerge>
					<feMergeNode in="red"/>
					<feMergeNode in="blue"/>
				</feMerge>
			</filter></defs>
			<rect x="0" y="0" width="4" height="3" fill="white" filter="url(#f)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 4, Height: 3})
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
		t.Fatal("feMerge of overlapping translucent red and blue inputs should differ between sRGB and linearRGB")
	}
}
