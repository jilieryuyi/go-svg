package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterMorphologyUsesConfiguredColorInterpolation(t *testing.T) {
	render := func(interpolation string) color.RGBA {
		filterAttrs := ""
		if interpolation != "" {
			filterAttrs = ` color-interpolation-filters="` + interpolation + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
			<defs><filter id="f"` + filterAttrs + `>
				<feMorphology operator="erode" radius="1 0"/>
			</filter></defs>
			<g filter="url(#f)">
				<rect width="1" height="1" fill="#333333"/>
				<rect x="1" width="2" height="1" fill="#cccccc" fill-opacity="0.1"/>
			</g>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 3, 1
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(%q): %v", interpolation, err)
		}
		return img.RGBAAt(1, 0)
	}

	linear := render("")
	srgb := render("sRGB")
	if linear.R+3 >= srgb.R {
		t.Fatalf("default linearRGB morphology red = %d, sRGB = %d; expected distinct extrema after linear-light conversion", linear.R, srgb.R)
	}
	if linear.A == 0 || srgb.A == 0 {
		t.Fatalf("morphology unexpectedly cleared alpha: linearRGB=%d sRGB=%d", linear.A, srgb.A)
	}
}
