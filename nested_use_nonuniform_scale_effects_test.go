package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseNonUniformScaleKeepsFilterMaskClipInInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="32" height="16" viewBox="0 0 32 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="identity" filterUnits="userSpaceOnUse" x="0" y="0" width="32" height="16">
				<feOffset dx="0" dy="0"/>
			</filter>
			<rect id="effect-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#identity)"/>
			<g id="effect-wrapper"><use href="#effect-shape"/></g>
		</defs>
		<use href="#effect-wrapper" transform="translate(5 2) scale(2 1)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 32, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// The outer instance doubles the target width. The normalized mask and
	// clip each retain only its left half in the transformed instance bounds.
	for _, point := range [][2]int{{7, 7}, {12, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("scaled nested-use interior pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{17, 7}, {24, 7}, {4, 7}, {7, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("scaled nested-use masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
