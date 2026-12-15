package svg2image

import (
	"bytes"
	"testing"
)

// Keep each omitted attribute independent: a combined omitted-vs-explicit
// comparison alone cannot identify which Pattern default was exercised.
func TestMarkerContextPaintPatternUnitDefaultsIndependently(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name             string
		omittedUnits     string
		explicitUnits    string
	}{
		{
			name:          "patternUnits defaults to objectBoundingBox",
			omittedUnits:  `patternContentUnits="userSpaceOnUse"`,
			explicitUnits: `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		},
		{
			name:          "patternContentUnits defaults to userSpaceOnUse",
			omittedUnits:  `patternUnits="objectBoundingBox"`,
			explicitUnits: `patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"`,
		},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				omitted := renderDefaultUnitMarkerPattern(t, tc.omittedUnits, channel.paint)
				explicit := renderDefaultUnitMarkerPattern(t, tc.explicitUnits, channel.paint)
				if !bytes.Equal(omitted, explicit) {
					t.Fatalf("omitted Pattern attribute does not match its SVG default (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, channel.name+" individual Pattern default")
			})
		}
	}
}
