package svg2image

import (
	"image/color"
	"testing"
)

// The referenced nested SVG's transform must compose with the feImage
// placement transform rather than being discarded at the fragment boundary.
func TestFeImageReferencedNestedSVGTransformComposesWithPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4"
				transform="translate(1 0)">
				<rect x="0" y="0" width="4" height="4" fill="purple"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="10" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="6" preserveAspectRatio="none"/>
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
	purple := color.NRGBA{R: 128, B: 128, A: 255}
	for _, point := range [][2]int{{4, 4}, {5, 4}, {9, 7}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != purple {
			t.Errorf("transformed nested SVG pixel at %v = %#v, want %#v", point, got, purple)
		}
	}
	// Without the nested translate(1 0), this left-edge pixel would be
	// painted. Its transparency makes the transform observable.
	if got := color.NRGBAModel.Convert(img.At(3, 4)).(color.NRGBA); got.A != 0 {
		t.Fatalf("pixel before translated fragment = %#v, want transparent", got)
	}
}
