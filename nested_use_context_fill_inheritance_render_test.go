package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// context-fill must recursively resolve through an intermediate nested use.
// The inner use inherits the outer use paint and descendants consume it.
func TestNestedUseContextFillRecursivelyInheritsOuterPaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<g id="nested-context-fill-shapes">
				<rect x="0" y="1" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="1" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="outer-context-fill-instance">
				<use href="#nested-context-fill-shapes" fill="context-fill"/>
			</g>
		</defs>
		<use href="#outer-context-fill-instance" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(1, 1), image.Pt(7, 1)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("nested context-fill pixel at %v = %#v, want opaque red", point, got)
		}
	}
}
