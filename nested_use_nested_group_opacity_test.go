package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseFilterMaskClipComposeNestedGroupOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="28" height="18" viewBox="0 0 28 18">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="28" height="18">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red" opacity="0.5"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="inner-wrapper" opacity="0.5"><use href="#effect-shape"/></g>
			<g id="middle-wrapper" opacity="0.5"><use href="#inner-wrapper"/></g>
			<g id="outer-wrapper" opacity="0.5"><use href="#middle-wrapper"/></g>
		</defs>
		<use href="#outer-wrapper" x="5" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 28, 18
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Element opacity 0.5 and three nested group opacities 0.5
	// compose once each: 255 * 0.5^4 is approximately 16.
	got := color.NRGBAModel.Convert(img.At(7, 7)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 {
		t.Fatalf("composited pixel = %#v, want red", got)
	}
	if got.A < 12 || got.A > 20 {
		t.Errorf("composited alpha = %d, want approximately 16 (element plus three nested group opacity factors)", got.A)
	}
	for _, point := range [][2]int{{12, 7}, {3, 7}, {20, 7}, {7, 15}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("masked/clipped/outside pixel %v = %#v, want transparent", point, pixel)
		}
	}
}
