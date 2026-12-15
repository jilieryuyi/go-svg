package svg2image

import (
	"image/color"
	"testing"
)

// When a referenced nested SVG omits width and height, its viewport defaults
// to the containing viewport rather than collapsing to an empty surface.
func TestFeImageReferencedNestedSVGOmittedDimensionsUseContainingViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" viewBox="0 0 12 10" preserveAspectRatio="none">
				<rect x="0" y="0" width="12" height="10" fill="teal"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="0" y="0" width="12" height="10" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="10" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	teal := color.NRGBA{G: 128, B: 128, A: 255}
	for _, point := range [][2]int{{0, 0}, {6, 5}, {11, 9}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != teal {
			t.Errorf("omitted-dimension nested SVG pixel at %v = %#v, want %#v", point, got, teal)
		}
	}
}
