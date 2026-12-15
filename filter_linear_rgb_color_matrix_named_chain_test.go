package svg2image

import "testing"

func TestSVGFilterLinearRGBColorMatrixNamedResultChainConvertsBetweenPrimitives(t *testing.T) {
	render := func(interpolation string) [4]uint8 {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="f" color-interpolation-filters="` + interpolation + `">
				<feColorMatrix type="matrix" values="
					0.5 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0" result="halfRed"/>
				<feColorMatrix in="halfRed" type="matrix" values="
					0.5 0 0 0 0
					0 1 0 0 0
					0 0 1 0 0
					0 0 0 1 0"/>
			</filter></defs>
			<rect width="8" height="8" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render %s color-matrix chain: %v", interpolation, err)
		}
		got := img.RGBAAt(4, 4)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	linear := render("linearRGB")
	srgb := render("sRGB")

	// The two matrix primitives each halve red. In linearRGB, #80 decodes
	// to about 0.216, so the final 0.054 encodes to about 65. In sRGB,
	// the encoded channel is halved twice, producing about 32.
	if linear[0] < 61 || linear[0] > 69 || linear[1] < 123 || linear[1] > 133 ||
		linear[2] < 123 || linear[2] > 133 || linear[3] < 240 {
		t.Fatalf("linearRGB named color-matrix chain = %v, want approximately [65 128 128 255]", linear)
	}
	if srgb[0] < 29 || srgb[0] > 35 || srgb[1] < 123 || srgb[1] > 133 ||
		srgb[2] < 123 || srgb[2] > 133 || srgb[3] < 240 {
		t.Fatalf("sRGB named color-matrix chain = %v, want approximately [32 128 128 255]", srgb)
	}
	if linear[0] <= srgb[0]+20 {
		t.Fatalf("linearRGB chain should retain a brighter encoded red channel than sRGB: linearRGB=%v sRGB=%v", linear, srgb)
	}
}
