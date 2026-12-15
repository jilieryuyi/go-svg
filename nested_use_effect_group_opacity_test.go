package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseFilterMaskClipComposeGroupOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="16" viewBox="0 0 24 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="16">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red" opacity="0.5"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper" opacity="0.5"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" x="4" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(6, 7)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 {
		t.Fatalf("composited pixel = %#v, want red", got)
	}
	if got.A < 55 || got.A > 75 {
		t.Errorf("composited alpha = %d, want approximately 64 (element opacity 0.5 composed with group opacity 0.5)", got.A)
	}
	for _, point := range [][2]int{{10, 7}, {3, 7}, {15, 7}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("masked/clipped/outside pixel %v = %#v, want transparent", point, pixel)
		}
	}
}
