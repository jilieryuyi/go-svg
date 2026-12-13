package svg2image

import "testing"

func TestSVGFilterConvolveMatrixHonorsLinearRGB(t *testing.T) {
	render := func(colorSpace string) uint8 {
		attribute := ""
		if colorSpace != "" {
			attribute = ` color-interpolation-filters="` + colorSpace + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
			<defs><filter id="f"` + attribute + `><feConvolveMatrix order="3" kernelMatrix="0 0 0 0 0.5 0.5 0 0 0" divisor="1"/></filter></defs>
			<g filter="url(#f)"` + attribute + `>
				<rect width="6" height="4" fill="black"/>
				<rect x="2" y="1" width="1" height="2" fill="white"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 6, 4
		img, err := Render(src, opts)
		if err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(2, 1).R
	}

	linear := render("")
	srgb := render("sRGB")
	if linear < 180 || linear > 195 {
		t.Fatalf("default linearRGB convolution red = %d, want approximately 188", linear)
	}
	if srgb < 120 || srgb > 136 {
		t.Fatalf("sRGB convolution red = %d, want approximately 128", srgb)
	}
	if linear <= srgb+40 {
		t.Fatalf("linearRGB result %d is too close to sRGB result %d", linear, srgb)
	}
}
