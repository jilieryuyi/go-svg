package svg2image

import (
	"image/color"
	"testing"
)

// A paint server inherited through context-fill on a nested use remains
// anchored to the outer use context, not the referenced group's transform.
func TestNestedUseContextFillUserSpaceGradientKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<linearGradient id="nested-use-context-fill-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-use-context-fill-leaf" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-use-context-fill-wrapper">
				<use href="#nested-use-context-fill-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-use-context-fill-wrapper" fill="url(#nested-use-context-fill-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested context-fill userSpace gradient pixel = %#v, want blue from outer-use coordinates", got)
	}
}

// Pattern phase is likewise inherited from the original context element
// through both nested use levels; the leaf transform must not rebase it.
func TestNestedUseContextFillUserSpacePatternKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<pattern id="nested-use-context-fill-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="nested-use-context-fill-pattern-leaf" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-use-context-fill-pattern-wrapper">
				<use href="#nested-use-context-fill-pattern-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-use-context-fill-pattern-wrapper" fill="url(#nested-use-context-fill-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// At device x=5, the outer-use coordinate has Pattern phase 2 (empty).
	// Rebasing through translate(4 0) would incorrectly select the red phase.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("nested context-fill userSpace Pattern pixel = %#v, want transparent phase", got)
	}
}
