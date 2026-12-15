package svg2image

import "testing"

// The open host path ends at (1,0.5) and approaches from the right, so
// orient="auto" points the marker along -x. Pixel (0,0) has center (0.5,0.5):
// it is 0.5 user units behind the endpoint on the marker centerline. The
// host's butt-ended stroke is only 0.2 units wide, so this pixel is marker-only.
// refY=2 maps the centerline to pattern y=2.
//
// At this sample, marker-local pattern x is 0.5. Inverting
// scale(2 1) translate(.5 0) gives x=1.75 modulo the 2-unit tile (transparent);
// inverting translate(.5 0) scale(2 1) gives x=0 (opaque red).
func TestMarkerContextStrokePatternUsesNonCommutingTransformOrder(t *testing.T) {
	render := func(transform string) []byte {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
					<rect width=".25" height="2" fill="red"/>
				</pattern>
				<pattern id="derived" href="#base" patternTransform="`+transform+`"/>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="2" markerWidth="4" markerHeight="4">
					<path d="M0 0 L4 2 L0 4 Z" fill="context-stroke" stroke="none"/>
				</marker>
			</defs>
			<path d="M2 .5 L1 .5" fill="none" stroke="url(#derived)" stroke-width=".2" marker-end="url(#tip)"/>
		</svg>`)
		img, err := Render(src, Options{Width: 12, Height: 8})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return append([]byte(nil), img.Pix...)
	}

	scaleThenTranslate := render("scale(2 1) translate(.5 0)")
	translateThenScale := render("translate(.5 0) scale(2 1)")
	const pixel = 0 // RGBA sample at (0,0), marker-only region
	if len(scaleThenTranslate) < pixel+4 || len(translateThenScale) < pixel+4 {
		t.Fatal("rendered pixel buffer is too small")
	}
	got := scaleThenTranslate[pixel : pixel+4]
	if got[3] != 0 {
		t.Fatalf("scale-then-translate context-stroke sample at (0,0) = RGBA%v, want transparent", got)
	}
	got = translateThenScale[pixel : pixel+4]
	if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
		t.Fatalf("translate-then-scale context-stroke sample at (0,0) = RGBA%v, want opaque red", got)
	}
}
