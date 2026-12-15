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
	if got := color.NRGBAModel.Convert(img.At(5, 4)).(color.NRGBA); got != purple {
		t.Fatalf("transformed nested SVG interior pixel = %#v, want %#v", got, purple)
	}
}
