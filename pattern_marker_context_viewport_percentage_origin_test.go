package svg2image

import (
	"bytes"
	"testing"
)

// userSpaceOnUse Pattern percentages resolve against the active SVG viewport
// extent (24 by 12 in renderMultiHostMarkerPatternFixture). Compare each
// percentage coordinate with its equivalent user-space length through Marker
// context-fill and context-stroke.
func TestMarkerContextPaintUserSpacePatternPercentageOrigin(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name       string
		percentage string
		absolute   string
	}{
		{
			name:       "x percentage uses viewport width",
			percentage: `x="25%" y="0"`,
			absolute:   `x="6" y="0"`,
		},
		{
			name:       "y percentage uses viewport height",
			percentage: `x="0" y="50%"`,
			absolute:   `x="0" y="6"`,
		},
		{
			name:       "both percentage coordinates",
			percentage: `x="25%" y="50%"`,
			absolute:   `x="6" y="6"`,
		},
	}
	makePattern := func(origin string) string {
		return `<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + origin + ` width="4" height="4">
			<rect width="2" height="2" fill="red"/>
		</pattern>`
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderMultiHostMarkerPatternFixture(t, makePattern(tc.percentage), channel.paint)
				absolute := renderMultiHostMarkerPatternFixture(t, makePattern(tc.absolute), channel.paint)
				if !bytes.Equal(percentage, absolute) {
					t.Fatalf("userSpaceOnUse Pattern percentage origin differs from viewport-resolved coordinate (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" viewport-percentage Pattern")
			})
		}
	}
}
