package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseTranslateRotateScaleKeepsEffectsAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="24">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(16 2) rotate(90) scale(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// With the transform list's composed mapping, local (2,4) lands at
	// device (12,6), inside the normalized left-half mask and clip.
	for _, point := range [][2]int{{12, 6}, {10, 10}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("mixed-transform nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	// The local right half is excluded after the complete transform, and
	// samples outside the transformed instance must remain transparent.
	for _, point := range [][2]int{{12, 16}, {12, 20}, {3, 6}, {20, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("mixed-transform nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}

func TestNestedUseRotateSkewScaleKeepsEffectsAligned(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="24" viewBox="0 0 32 24">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="32" height="24">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(8 2) rotate(90) skewX(20) scale(1.5 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 24
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Sample points are chosen within the transformed local left half;
	// the corresponding right-half and exterior samples must be clear.
	for _, point := range [][2]int{{5, 7}, {2, 10}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("rotate/skew/scale nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{-1, 7}, {18, 7}, {5, 20}, {30, 10}} {
		if point[0] < 0 || point[0] >= opts.Width || point[1] < 0 || point[1] >= opts.Height {
			continue
		}
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotate/skew/scale nested-use outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
