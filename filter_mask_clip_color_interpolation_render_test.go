package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterMaskClipCompositionPreservesPartialAlpha(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12">
		<defs>
			<mask id="half" mask-type="alpha">
				<rect width="1" height="1" fill="white" opacity=".5"/>
			</mask>
			<clipPath id="left">
				<rect x="2" y="2" width="8" height="8"/>
			</clipPath>
			<filter id="paint" color-interpolation-filters="sRGB"
				x="0" y="0" width="24" height="12" filterUnits="userSpaceOnUse">
				<feFlood flood-color="#00ff00" flood-opacity=".5"/>
			</filter>
		</defs>
		<rect x="2" y="2" width="8" height="8" fill="#ff0000"
			filter="url(#paint)" mask="url(#half)" clip-path="url(#left)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render(filter + mask + clip): %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.A < 62 || inside.A > 65 {
		t.Fatalf("composed interior pixel = %#v, want approximately 25%% alpha after filter output and mask", inside)
	}
	for _, point := range [][2]int{{1, 5}, {11, 5}, {5, 1}, {5, 11}, {20, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("outside clip/target pixel %v = %#v, want transparent", point, got)
		}
	}
}

func TestSVGFilterColorInterpolationChangesBlurredEdgeButPreservesAlpha(t *testing.T) {
	render := func(mode string) color.NRGBA {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
			<defs><filter id="f" x="0" y="0" width="16" height="8"
				filterUnits="userSpaceOnUse" ` + mode + `>
				<feGaussianBlur stdDeviation="1"/>
			</filter></defs>
			<rect x="4" y="1" width="8" height="6" fill="#808080" filter="url(#f)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(color-interpolation-filters=%q): %v", mode, err)
		}
		return color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	}

	linear := render("")
	srgb := render(`color-interpolation-filters="sRGB"`)
	if linear.A == 0 || srgb.A == 0 {
		t.Fatalf("blurred edge should retain partial coverage: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
	if linear.A != srgb.A {
		t.Fatalf("color interpolation changed blur alpha: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
	if linear.R <= srgb.R {
		t.Fatalf("linearRGB blur edge should be brighter than sRGB: linearRGB=%#v sRGB=%#v", linear, srgb)
	}
}
