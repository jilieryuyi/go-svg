package svg2image

import (
	"image/color"
	"testing"
)

func TestOverlappingNestedUseInstancesIsolateEffectsAndOpacity(t *testing.T) {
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
		<use href="#effect-wrapper" x="4" y="3" opacity="0.5"/>
		<use href="#effect-wrapper" x="6" y="3" opacity="0.25"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	checkAlpha := func(point [2]int, min, max uint8) {
		t.Helper()
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 {
			t.Errorf("pixel %v = %#v, want red", point, got)
		}
		if got.A < min || got.A > max {
			t.Errorf("pixel %v alpha = %d, want [%d,%d]", point, got.A, min, max)
		}
	}

	// First-only: 0.5; overlap: 0.5 + 0.25*(1-0.5) = 0.625;
	// second-only: 0.25. These distinct values expose cross-instance
	// intermediate-surface or opacity reuse.
	checkAlpha([2]int{5, 7}, 120, 136)
	checkAlpha([2]int{7, 7}, 150, 168)
	checkAlpha([2]int{10, 7}, 55, 72)

	for _, point := range [][2]int{{12, 7}, {16, 7}, {2, 7}, {7, 14}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("masked/clipped/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
