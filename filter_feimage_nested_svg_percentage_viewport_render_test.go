package svg2image

import (
	"image/color"
	"testing"
)

// Percentage dimensions on a referenced nested SVG resolve against the
// containing SVG viewport, independently of the feImage primitive's size.
func TestFeImageReferencedNestedSVGPercentageViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10">
		<defs>
			<svg id="fragment" x="0" y="0" width="50%" height="50%"
				viewBox="0 0 6 5" preserveAspectRatio="none">
				<rect x="0" y="0" width="6" height="5" fill="orange"/>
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
	orange := color.NRGBA{R: 255, G: 165, A: 255}
	// The nested SVG's 50% dimensions resolve to 6x5 user units. Its
	// viewBox therefore maps the full child rectangle without letterboxing.
	for _, point := range [][2]int{{3, 3}, {6, 5}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != orange {
			t.Errorf("percentage nested viewport pixel at %v = %#v, want %#v", point, got, orange)
		}
	}
}
