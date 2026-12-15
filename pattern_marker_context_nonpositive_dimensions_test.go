package svg2image

import (
	"bytes"
	"testing"
)

// Pattern width and height have an initial value of zero and must be positive
// to establish a paintable tile. Exercise missing, zero, and negative values
// through Marker context-fill and context-stroke.
func TestMarkerContextPaintPatternRequiresPositiveTileDimensions(t *testing.T) {
	channels := []struct {
		name       string
		paint      string
		transparent string
	}{
		{
			name:        "context-fill",
			paint:       `fill="url(#paint)" stroke="none"`,
			transparent: `fill="none" stroke="none"`,
		},
		{
			name:        "context-stroke",
			paint:       `fill="none" stroke="url(#paint)" stroke-width="2"`,
			transparent: `fill="none" stroke="none"`,
		},
	}
	cases := []struct {
		name       string
		dimensions string
	}{
		{name: "omitted width defaults to zero", dimensions: `height="4"`},
		{name: "zero width", dimensions: `width="0" height="4"`},
		{name: "negative width", dimensions: `width="-1" height="4"`},
		{name: "omitted height defaults to zero", dimensions: `width="4"`},
		{name: "zero height", dimensions: `width="4" height="0"`},
		{name: "negative height", dimensions: `width="4" height="-1"`},
	}
	render := func(t *testing.T, dimensions, paint string) []byte {
		t.Helper()
		pattern := `<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + dimensions + `>
			<rect width="4" height="4" fill="red"/>
		</pattern>`
		return renderMultiHostMarkerPatternFixture(t, pattern, paint)
	}

	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				got := render(t, tc.dimensions, channel.paint)
				transparent := render(t, `width="4" height="4"`, channel.transparent)
				if !bytes.Equal(got, transparent) {
					t.Fatalf("Pattern with %s unexpectedly differs from a non-painting Marker control", tc.name)
				}
			})
		}
	}
}
