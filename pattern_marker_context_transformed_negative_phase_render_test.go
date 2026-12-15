package svg2image

import (
	"bytes"
	"testing"
)

// renderTransformedMarkerFractionalPatternOrigin applies a composed affine
// host transform to a Marker whose context paint is a fractional-origin
// userSpaceOnUse Pattern. Origins separated by one tile period must remain
// visually equivalent after the transform for both context channels.
func renderTransformedMarkerFractionalPatternOrigin(t *testing.T, hostPaint, markerPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18" viewBox="0 0 24 18">
		<defs>
			<pattern id="phase" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
				x="` + origin + `" y="-.65" width="2.5" height="3.25">
				<rect x="0" y="0" width="1" height="3.25" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(23) skewX(17) scale(1.25 .8)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 18})
	if err != nil {
		t.Fatalf("Render(transformed Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertEquivalentTransformedFractionalPatternOrigins(t *testing.T, hostPaint, markerPaint, label string) {
	t.Helper()
	negativeOrigin := renderTransformedMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "-1.8")
	onePeriodShift := renderTransformedMarkerFractionalPatternOrigin(t, hostPaint, markerPaint, "0.7")
	if !bytes.Equal(negativeOrigin, onePeriodShift) {
		t.Fatalf("%s: transformed Pattern origins separated by one 2.5-unit period produced different rasters", label)
	}
	hasPaint := false
	for i := 3; i < len(negativeOrigin); i += 4 {
		if negativeOrigin[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Fatalf("%s: transformed equivalent-origin Pattern render produced no visible pixels", label)
	}
}

func TestTransformedMarkerContextFillPatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentTransformedFractionalPatternOrigins(t, `fill="url(#phase)" stroke="none"`, "context-fill", "transformed context-fill")
}

func TestTransformedMarkerContextStrokePatternPreservesNegativeFractionalPeriodicity(t *testing.T) {
	assertEquivalentTransformedFractionalPatternOrigins(t, `fill="none" stroke="url(#phase)" stroke-width=".2"`, "context-stroke", "transformed context-stroke")
}
