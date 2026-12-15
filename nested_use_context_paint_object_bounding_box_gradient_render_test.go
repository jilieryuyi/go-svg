package svg2image

import (
	"image/color"
	"testing"
)

// A nested use forwarding context-fill must retain the outer instance's
// objectBoundingBox Gradient frame rather than rebasing it to each leaf.
func TestNestedUseContextFillObjectBoundingBoxGradientUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<linearGradient id="nested-context-fill-bbox-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-context-fill-gradient-leaf">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-context-fill-gradient-wrapper">
				<use href="#nested-context-fill-gradient-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-context-fill-gradient-wrapper" fill="url(#nested-context-fill-bbox-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox Gradient left pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox Gradient right pixel = %#v, want opaque blue-dominant", right)
	}
}

// The same nested shared-frame requirement applies to context-stroke paints.
func TestNestedUseContextStrokeObjectBoundingBoxGradientUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<linearGradient id="nested-context-stroke-bbox-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-context-stroke-gradient-leaf">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-context-stroke-gradient-wrapper">
				<use href="#nested-context-stroke-gradient-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-context-stroke-gradient-wrapper" stroke="url(#nested-context-stroke-bbox-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(0, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox Gradient left pixel = %#v, want red-dominant stroke", left)
	}
	if right.B <= right.R || right.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox Gradient right pixel = %#v, want blue-dominant stroke", right)
	}
}
