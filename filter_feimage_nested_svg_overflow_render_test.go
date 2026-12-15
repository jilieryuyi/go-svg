package svg2image

import (
	"image/color"
	"testing"
)

// The referenced SVG fragment's viewport overflow policy must be preserved
// when feImage renders the fragment into its primitive surface.
func TestFeImageReferencedNestedSVGClipsOverflowByDefault(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4">
				<rect x="-2" y="-2" width="8" height="8" fill="red"/>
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
	red := color.NRGBA{R: 255, A: 255}
	for _, point := range [][2]int{{3, 3}, {8, 6}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != red {
			t.Errorf("inside nested SVG viewport at %v = %#v, want %#v", point, got, red)
		}
	}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got.A != 0 {
			t.Errorf("outside nested SVG viewport at %v = %#v, want transparent", point, got)
		}
	}
}

// overflow=visible on the referenced nested SVG must allow its child to paint
// beyond the nested viewport, while remaining inside the feImage surface.
func TestFeImageReferencedNestedSVGOverflowVisible(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="4" height="4" overflow="visible">
				<rect x="-2" y="-2" width="8" height="8" fill="blue"/>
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
	blue := color.NRGBA{B: 255, A: 255}
	for _, point := range [][2]int{{1, 4}, {10, 4}, {5, 1}, {5, 8}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != blue {
			t.Errorf("overflow-visible pixel at %v = %#v, want %#v", point, got, blue)
		}
	}
}
