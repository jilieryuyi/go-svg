package svg2image

import (
	"bytes"
	"testing"
)

// Pattern defaults are patternUnits="objectBoundingBox" and
// patternContentUnits="userSpaceOnUse". Compare omitted attributes with
// explicit defaults through each Marker contextual paint channel.
func renderDefaultUnitMarkerPattern(t *testing.T, units string, hostPaint string) []byte {
	t.Helper()
	pattern := `<pattern id="paint" ` + units + ` width=".5" height=".5">
		<rect x=".1" y=".1" width=".8" height=".8" fill="red"/>
	</pattern>`
	return renderMultiHostMarkerPatternFixture(t, pattern, hostPaint)
}

func TestMarkerContextFillPatternOmittedUnitsUseSVGDefaults(t *testing.T) {
	omitted := renderDefaultUnitMarkerPattern(t, "", `fill="url(#paint)" stroke="none"`)
	explicit := renderDefaultUnitMarkerPattern(t,
		`patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		`fill="url(#paint)" stroke="none"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted Pattern unit attributes do not match the SVG defaults for Marker context-fill")
	}
	assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, "default-unit context-fill Pattern")
}

func TestMarkerContextStrokePatternOmittedUnitsUseSVGDefaults(t *testing.T) {
	omitted := renderDefaultUnitMarkerPattern(t, "", `fill="none" stroke="url(#paint)" stroke-width="2"`)
	explicit := renderDefaultUnitMarkerPattern(t,
		`patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		`fill="none" stroke="url(#paint)" stroke-width="2"`)
	if !bytes.Equal(omitted, explicit) {
		t.Fatal("omitted Pattern unit attributes do not match the SVG defaults for Marker context-stroke")
	}
	assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, "default-unit context-stroke Pattern")
}
