package svg2image

import (
	"bytes"
	"testing"
)

// renderMarkerPatternUnitCombination renders a Marker contextual paint using
// one of the four patternUnits/patternContentUnits combinations. Moving the
// Pattern origin by one complete tile period must preserve the repeated paint.
func renderMarkerPatternUnitCombination(t *testing.T, hostPaint, markerPaint, patternUnits, contentUnits, origin string) []byte {
	t.Helper()
	period := "2.5"
	patternWidth := period
	patternHeight := "4"
	paintWidth := "1"
	paintHeight := "4"
	if patternUnits == "objectBoundingBox" {
		period = "0.5"
		patternWidth = period
		patternHeight = "1"
	}
	if contentUnits == "objectBoundingBox" {
		paintWidth = "0.25"
		paintHeight = "1"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<pattern id="p" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `"
				x="` + origin + `" y="0" width="` + patternWidth + `" height="` + patternHeight + `">
				<rect width="` + paintWidth + `" height="` + paintHeight + `" fill="red"/>
			</pattern>
			<marker id="m" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" overflow="hidden">
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M2 2 L6 2 L6 6 Z" ` + hostPaint + ` marker-end="url(#m)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(%s/%s origin=%s): %v", patternUnits, contentUnits, origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerPatternUnitPeriodicity(t *testing.T, hostPaint, markerPaint, patternUnits, contentUnits, label string) {
	t.Helper()
	origin := "0"
	shifted := "0"
	if patternUnits == "objectBoundingBox" {
		origin = "-0.2"
		shifted = "0.3" // exactly one 0.5-unit tile period
	} else {
		origin = "-1.8"
		shifted = "0.7" // exactly one 2.5-unit tile period
	}
	a := renderMarkerPatternUnitCombination(t, hostPaint, markerPaint, patternUnits, contentUnits, origin)
	b := renderMarkerPatternUnitCombination(t, hostPaint, markerPaint, patternUnits, contentUnits, shifted)
	if !bytes.Equal(a, b) {
		t.Errorf("%s: shifting Pattern origin by one tile period changed the rendered pixels", label)
	}
	hasPaint := false
	for i := 3; i < len(a); i += 4 {
		if a[i] != 0 {
			hasPaint = true
			break
		}
	}
	if !hasPaint {
		t.Errorf("%s: rendered Marker contains no visible paint; periodicity comparison would be vacuous", label)
	}
}

func TestMarkerContextFillPatternAllUnitCombinationsArePeriodic(t *testing.T) {
	for _, units := range []struct {
		pattern string
		content string
	}{
		{"userSpaceOnUse", "userSpaceOnUse"},
		{"userSpaceOnUse", "objectBoundingBox"},
		{"objectBoundingBox", "userSpaceOnUse"},
		{"objectBoundingBox", "objectBoundingBox"},
	} {
		name := units.pattern + "/" + units.content
		t.Run(name, func(t *testing.T) {
			assertMarkerPatternUnitPeriodicity(t, `fill="url(#p)" stroke="none"`, "context-fill", units.pattern, units.content, name)
		})
	}
}

func TestMarkerContextStrokePatternAllUnitCombinationsArePeriodic(t *testing.T) {
	for _, units := range []struct {
		pattern string
		content string
	}{
		{"userSpaceOnUse", "userSpaceOnUse"},
		{"userSpaceOnUse", "objectBoundingBox"},
		{"objectBoundingBox", "userSpaceOnUse"},
		{"objectBoundingBox", "objectBoundingBox"},
	} {
		name := units.pattern + "/" + units.content
		t.Run(name, func(t *testing.T) {
			assertMarkerPatternUnitPeriodicity(t, `fill="none" stroke="url(#p)" stroke-width="0.5"`, "context-stroke", units.pattern, units.content, name)
		})
	}
}
