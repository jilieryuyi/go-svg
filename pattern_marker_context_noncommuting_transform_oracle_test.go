package svg2image

import "testing"

// The host rectangle starts at (1,1), so pixel (0,0) is outside the host
// geometry and can only be painted by its marker. The marker's auto-oriented
// triangle covers that pixel. A narrow user-space Pattern stripe makes the
// two non-commuting transform orders distinguishable at this exact sample:
// scale(2 1) translate(.5 0) maps the sample back to x=1.75 (modulo
// the 2-unit tile), while translate(.5 0) scale(2 1) maps it back to x=0.
func TestMarkerContextFillPatternUsesNonCommutingTransformOrder(t *testing.T) {
	render := func(transform string) []byte {
		t.Helper()
		return renderMarkerPatternContextFixture(t,
			`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" width="2" height="2">
				<rect width=".25" height="2" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base" patternTransform="`+transform+`"/>`,
			`fill="url(#derived)" stroke="none"`)
	}

	scaleThenTranslate := render("scale(2 1) translate(.5 0)")
	translateThenScale := render("translate(.5 0) scale(2 1)")
	const pixel = 0 // (0,0), RGBA byte offset
	if len(scaleThenTranslate) < pixel+4 || len(translateThenScale) < pixel+4 {
		t.Fatal("rendered pixel buffer is too small")
	}
	got := scaleThenTranslate[pixel : pixel+4]
	if got[3] != 0 {
		t.Fatalf("scale-then-translate marker sample at (0,0) = RGBA%v, want transparent", got)
	}
	got = translateThenScale[pixel : pixel+4]
	if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
		t.Fatalf("translate-then-scale marker sample at (0,0) = RGBA%v, want opaque red", got)
	}
}
