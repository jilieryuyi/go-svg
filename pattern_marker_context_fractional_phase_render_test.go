package svg2image

import "testing"

// renderMarkerFractionalPatternPhase renders a Marker whose contextual paint is
// a userSpaceOnUse Pattern with a negative fractional origin and a fractional
// tile period. The Marker viewport is translated to the host path endpoint.
func renderMarkerFractionalPatternPhase(t *testing.T, hostPaint, markerPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="-1.8" y="0" width="2.5" height="4">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render(fractional Marker Pattern) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertFractionalMarkerPatternPhase(t *testing.T, pixels []byte, label string) {
	t.Helper()
	// The marker viewport occupies [3,7) in the output. Pixel centers at
	// x=3.5 and 6.5 lie in the Pattern's painted intervals [3.2,4.2) and
	// [5.7,6.7); x=4.5 and 5.5 lie in the intervening transparent gaps.
	for _, sample := range []struct {
		x       int
		painted bool
	}{
		{x: 3, painted: true},
		{x: 4, painted: false},
		{x: 5, painted: false},
		{x: 6, painted: true},
	} {
		offset := (4*12 + sample.x) * 4
		got := pixels[offset : offset+4]
		if sample.painted {
			if got[0] < 240 || got[1] > 20 || got[2] > 20 || got[3] < 240 {
				t.Errorf("%s sample (%d,4) = RGBA%v, want opaque red", label, sample.x, got)
			}
		} else if got[3] != 0 {
			t.Errorf("%s sample (%d,4) = RGBA%v, want transparent Pattern gap", label, sample.x, got)
		}
	}
}

func TestMarkerContextFillPatternPreservesNegativeFractionalPhase(t *testing.T) {
	pixels := renderMarkerFractionalPatternPhase(t, `fill="url(#phase)" stroke="none"`, "context-fill")
	assertFractionalMarkerPatternPhase(t, pixels, "context-fill")
}

func TestMarkerContextStrokePatternPreservesNegativeFractionalPhase(t *testing.T) {
	pixels := renderMarkerFractionalPatternPhase(t, `fill="none" stroke="url(#phase)" stroke-width="0.2"`, "context-stroke")
	assertFractionalMarkerPatternPhase(t, pixels, "context-stroke")
}
