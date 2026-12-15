package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseRotationKeepsFilterMaskClipAligned(t *testing.T) {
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
		<use href="#effect-wrapper" transform="translate(20 2) rotate(90)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Rotation maps the target's local left half to the upper half of
	// its vertical device-space footprint.
	for _, point := range [][2]int{{15, 4}, {15, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("rotated nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{15, 9}, {15, 12}, {9, 4}, {21, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("rotated nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
