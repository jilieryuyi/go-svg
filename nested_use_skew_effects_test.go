package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseSkewXKeepsFilterMaskClipAligned(t *testing.T) {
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
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(4 1) skewX(45)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At device y=6, skewX(45) maps the local left half [0,5]
	// to x=[9,14], while the un-clipped target extends to x=19.
	for _, point := range [][2]int{{10, 6}, {12, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("skewX nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{16, 6}, {20, 6}, {3, 6}, {10, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("skewX nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

func TestNestedUseSkewYKeepsFilterMaskClipAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="20" viewBox="0 0 16 20">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="20">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(1 1) skewY(45)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// At device x=3, the local left half maps to y=[4,14];
	// the target's un-clipped lower edge reaches y=14.
	for _, point := range [][2]int{{3, 6}, {3, 10}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("skewY nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 15}, {3, 17}, {8, 6}, {3, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("skewY nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
