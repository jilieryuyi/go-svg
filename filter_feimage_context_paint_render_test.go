package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// A feImage fragment rendered from inside a use instance must retain the
// instance's context paint. The referenced fragment's context-fill is not
// resolved against its original defs ancestry.
func TestFeImageFragmentPreservesNestedUseContextFill(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6">
		<defs>
			<rect id="context-source" x="0" y="0" width="4" height="4" fill="context-fill"/>
			<filter id="fragment-filter" x="0" y="0" width="8" height="6" filterUnits="userSpaceOnUse">
				<feImage href="#context-source" x="0" y="0" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
			<g id="filtered-instance">
				<rect x="0" y="0" width="8" height="6" fill="none" filter="url(#fragment-filter)"/>
			</g>
		</defs>
		<use href="#filtered-instance" x="2" y="1" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(3, 2), image.Pt(5, 3)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.R < 200 || got.G > 40 || got.B > 40 || got.A < 240 {
			t.Errorf("feImage context-fill pixel at %v = %#v, want opaque red", point, got)
		}
	}
}

package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// context-stroke must cross both the filter/feImage fragment boundary and a
// nested use instance, just as context-fill does.
func TestFeImageFragmentPreservesNestedUseContextStroke(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8">
		<defs>
			<rect id="context-source" x="1" y="1" width="3" height="3" fill="none"
				stroke="context-stroke" stroke-width="2"/>
			<filter id="fragment-filter" x="0" y="0" width="8" height="6" filterUnits="userSpaceOnUse">
				<feImage href="#context-source" x="0" y="0" width="6" height="5" preserveAspectRatio="none"/>
			</filter>
			<g id="filtered-instance">
				<rect x="0" y="0" width="8" height="6" fill="none" filter="url(#fragment-filter)"/>
			</g>
		</defs>
		<use href="#filtered-instance" x="2" y="1" stroke="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{image.Pt(3, 3), image.Pt(5, 3)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.B < 200 || got.R > 40 || got.G > 40 || got.A < 240 {
			t.Errorf("feImage context-stroke pixel at %v = %#v, want opaque blue", point, got)
		}
	}
}
