package svg2image

import (
	"bytes"
	"testing"
)

// renderMarkerFractionalPatternOrigin renders contextual Pattern paint through
// a Marker. The two origins used below differ by exactly one tile period.
func renderMarkerFractionalPatternOrigin(t *testing.T, hostPaint, markerPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="` + origin + `" y="0" width="2.5" height="4">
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
		t.Fatalf("Render(fractional Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertEquivalentFractionalPatternOrigins(t *testing.T, hostPaint, markerPaint, label string) {
	t.Helper()
	negativeOrigin := renderMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "-1.8")
	onePeriodShift := renderMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "0.7")
	if !bytes.Equal(negativeOrigin, onePeriodShift) {
		t.Fatalf("%s: Pattern origins separated by exactly one 2.5-unit period produced different pixel buffers", label)
	}
	hasPaint := false
	for i := 3; i < len(negativeOrigin); i += 4 {
		if negativeOrigin[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Fatalf("%s: equivalent-origin Pattern render produced no visible pixels", label)
	}
}

func TestMarkerContextFillPatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentFractionalPatternOrigins(t, `fill="url(#phase)" stroke="none"`, "context-fill", "context-fill")
}

func TestMarkerContextStrokePatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentFractionalPatternOrigins(t, `fill="none" stroke="url(#phase)" stroke-width="0.2"`, "context-stroke", "context-stroke")
}
