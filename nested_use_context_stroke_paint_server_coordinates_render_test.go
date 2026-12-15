package svg2image

import (
	"image/color"
	"testing"
)

// context-stroke forwarded through a nested use must retain the original
// use-element userSpaceOnUse Gradient coordinate frame.
func TestNestedUseContextStrokeUserSpaceGradientKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<linearGradient id="nested-use-context-stroke-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-use-context-stroke-leaf" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-use-context-stroke-wrapper">
				<use href="#nested-use-context-stroke-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-use-context-stroke-wrapper" stroke="url(#nested-use-context-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 200 {
		t.Fatalf("nested context-stroke userSpace Gradient pixel = %#v, want blue from outer-use coordinates", got)
	}
}

// The nested context-stroke Pattern phase is defined by the outer use
// context; the leaf's translation must not shift that phase.
func TestNestedUseContextStrokeUserSpacePatternKeepsOuterUseCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="nested-use-context-stroke-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="3" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="nested-use-context-stroke-pattern-leaf" transform="translate(4 0)">
				<rect x="0" y="1.5" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="nested-use-context-stroke-pattern-wrapper">
				<use href="#nested-use-context-stroke-pattern-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-use-context-stroke-pattern-wrapper" stroke="url(#nested-use-context-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// Outer-use x=5 is in the transparent phase; a leaf-relative shift
	// would incorrectly map it to the red stripe.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.A > 20 {
		t.Fatalf("nested context-stroke userSpace Pattern pixel = %#v, want transparent phase", got)
	}
}
