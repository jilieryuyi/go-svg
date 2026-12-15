package svg2image

import (
	"bytes"
	"testing"
)

// SVG Pattern x and y default to zero. Exercise each omitted coordinate
// independently through both Marker context-paint channels.
func TestMarkerContextPaintPatternOriginDefaultsToZero(t *testing.T) {
	channels := []struct {
		name  string
		paint string
	}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width="2"`},
	}
	cases := []struct {
		name          string
		omittedOrigin string
		explicitZero  string
	}{
		{
			name:          "x defaults to zero",
			omittedOrigin: `y=".25"`,
			explicitZero:  `x="0" y=".25"`,
		},
		{
			name:          "y defaults to zero",
			omittedOrigin: `x=".25"`,
			explicitZero:  `x=".25" y="0"`,
		},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				makePattern := func(origin string) string {
					return `<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" ` + origin + ` width=".5" height=".5">
						<rect x=".1" y=".1" width=".8" height=".8" fill="red"/>
					</pattern>`
				}
				omitted := renderMultiHostMarkerPatternFixture(t, makePattern(tc.omittedOrigin), channel.paint)
				explicit := renderMultiHostMarkerPatternFixture(t, makePattern(tc.explicitZero), channel.paint)
				if !bytes.Equal(omitted, explicit) {
					t.Fatalf("omitted Pattern origin coordinate does not match zero default (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, omitted, 255, 0, 0, channel.name+" Pattern origin default")
			})
		}
	}
}
