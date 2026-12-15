package svg2image

import (
	"bytes"
	"testing"
)

// For objectBoundingBox Pattern units, percentage x/y values are fractions of
// the target's object bounding box. Compare percentage syntax with the
// equivalent unit-interval numbers for both Marker context-paint channels.
func TestMarkerContextPaintObjectBoundingBoxPatternPercentageOrigin(t *testing.T) {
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
		fraction   string
	}{
		{
			name:       "x percentage",
			percentage: `x="25%" y="0"`,
			fraction:   `x=".25" y="0"`,
		},
		{
			name:       "y percentage",
			percentage: `x="0" y="50%"`,
			fraction:   `x="0" y=".5"`,
		},
		{
			name:       "both percentage coordinates",
			percentage: `x="25%" y="50%"`,
			fraction:   `x=".25" y=".5"`,
		},
	}
	makePattern := func(origin string) string {
		return `<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" ` + origin + ` width=".5" height=".5">
			<rect x=".1" y=".1" width=".8" height=".8" fill="red"/>
		</pattern>`
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderMultiHostMarkerPatternFixture(t, makePattern(tc.percentage), channel.paint)
				fraction := renderMultiHostMarkerPatternFixture(t, makePattern(tc.fraction), channel.paint)
				if !bytes.Equal(percentage, fraction) {
					t.Fatalf("objectBoundingBox Pattern percentage origin differs from equivalent fraction (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" percentage-origin Pattern")
			})
		}
	}
}
