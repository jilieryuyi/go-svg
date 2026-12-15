package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// Context paint references are recursive: the nested use inherits
// context-stroke from the outer use, and its shadow-tree descendants
// must resolve that value back to the outer use paint.
func TestNestedUseContextStrokeRecursivelyInheritsOuterPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<g id="nested-context-stroke-shapes">
				<rect x="0" y="1" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="2"/>
				<rect x="6" y="1" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="2"/>
			</g>
			<g id="outer-context-stroke-instance">
				<use href="#nested-context-stroke-shapes" stroke="context-stroke"/>
			</g>
		</defs>
		<use href="#outer-context-stroke-instance" stroke="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(1, 0), image.Pt(7, 0)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 200 {
			t.Errorf("nested context-stroke pixel at %v = %#v, want opaque red", point, got)
		}
	}
}
