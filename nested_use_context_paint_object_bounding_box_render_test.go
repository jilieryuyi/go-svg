package svg2image

import (
	"image/color"
	"testing"
)

// objectBoundingBox context-fill must keep the outer use instance bounds
// when the paint is forwarded through an intermediate nested use.
func TestNestedUseContextFillObjectBoundingBoxPatternUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<pattern id="nested-context-fill-bbox-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="nested-context-fill-bbox-leaf">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-context-fill-bbox-wrapper">
				<use href="#nested-context-fill-bbox-leaf" fill="context-fill"/>
			</g>
		</defs>
		<use href="#nested-context-fill-bbox-wrapper" fill="url(#nested-context-fill-bbox-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 240 {
		t.Fatalf("nested context-fill objectBoundingBox left pixel = %#v, want opaque red", left)
	}
	if right.A > 20 {
		t.Fatalf("nested context-fill objectBoundingBox right pixel = %#v, want transparent shared-frame region", right)
	}
}

// objectBoundingBox context-stroke must use the outer use's whole-instance
// bounds even when stroke is recursively forwarded by a nested use.
func TestNestedUseContextStrokeObjectBoundingBoxPatternUsesOuterInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<pattern id="nested-context-stroke-bbox-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="nested-context-stroke-bbox-leaf">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
			<g id="nested-context-stroke-bbox-wrapper">
				<use href="#nested-context-stroke-bbox-leaf" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#nested-context-stroke-bbox-wrapper" stroke="url(#nested-context-stroke-bbox-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 0)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 200 {
		t.Fatalf("nested context-stroke objectBoundingBox left pixel = %#v, want red-dominant stroke", left)
	}
	if right.A > 20 {
		t.Fatalf("nested context-stroke objectBoundingBox right pixel = %#v, want transparent shared-frame region", right)
	}
}
