package svg2image

import (
	"image"
	"image/color"
	"testing"
)

// A referenced nested svg keeps its own viewBox and preserveAspectRatio
// mapping when feImage places it into the primitive's viewport.
func TestFeImageReferencedNestedSVGViewBoxMeet(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<svg id="fragment" x="0" y="0" width="8" height="8"
				viewBox="0 0 16 8" preserveAspectRatio="xMidYMid meet">
				<rect x="0" y="0" width="16" height="8" fill="lime"/>
			</svg>
			<filter id="fragment-filter" x="0" y="0" width="12" height="12" filterUnits="userSpaceOnUse">
				<feImage href="#fragment" x="2" y="2" width="8" height="8"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="12" height="12" fill="none" filter="url(#fragment-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	inside := color.NRGBAModel.Convert(img.At(5, 5)).(color.NRGBA)
	if inside.G < 200 || inside.R > 40 || inside.B > 40 || inside.A < 240 {
		t.Fatalf("nested SVG viewBox content pixel = %#v, want opaque lime", inside)
	}
	// A 2:1 viewBox fitted with meet into an 8x8 viewport leaves
	// two transparent rows above and below the 8x4 painted content.
	for _, point := range []image.Point{image.Pt(5, 2), image.Pt(5, 9)} {
		got := color.NRGBAModel.Convert(img.At(point.X, point.Y)).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("nested SVG letterbox pixel at %v = %#v, want transparent", point, got)
		}
	}
}
