package svg2image

import (
	"bytes"
	"testing"
)

// The nested SVG establishes a 12x12 viewBox whose user-space origin is
// (10,20). userSpaceOnUse percentages are compared with lengths resolved from
// the viewBox extent, while the marker paint is inherited from each host.
func renderNestedViewportMarkerPatternPercentage(t *testing.T, origin, paint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<defs>
				<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" ` + origin + ` width="4" height="4">
					<rect width="2" height="2" fill="red"/>
				</pattern>
				<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0" markerWidth="4" markerHeight="4">
					<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
				</marker>
			</defs>
			<path d="M10 20 L16 20 L16 24 L10 24 Z" ` + paint + ` marker-end="url(#tip)"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatalf("Render(nested viewport marker Pattern) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerContextPaintUserSpacePatternPercentagesUseNestedViewBoxExtent(t *testing.T) {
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
		{name: "nested viewBox x percentage", percentage: `x="25%" y="20"`, absolute: `x="3" y="20"`},
		{name: "nested viewBox y percentage", percentage: `x="10" y="50%"`, absolute: `x="10" y="6"`},
		{name: "both nested viewBox percentages", percentage: `x="25%" y="50%"`, absolute: `x="3" y="6"`},
		{name: "negative fractional x percentage", percentage: `x="-10%" y="20"`, absolute: `x="-1.2" y="20"`},
		{name: "fractional y percentage", percentage: `x="10" y="12.5%"`, absolute: `x="10" y="1.5"`},
		{name: "negative and fractional coordinates", percentage: `x="-10%" y="12.5%"`, absolute: `x="-1.2" y="1.5"`},
	}
	for _, channel := range channels {
		for _, tc := range cases {
			t.Run(channel.name+"/"+tc.name, func(t *testing.T) {
				percentage := renderNestedViewportMarkerPatternPercentage(t, tc.percentage, channel.paint)
				absolute := renderNestedViewportMarkerPatternPercentage(t, tc.absolute, channel.paint)
				if !bytes.Equal(percentage, absolute) {
					t.Fatalf("nested-viewBox userSpaceOnUse percentage origin differs from its resolved user-space coordinate (%s)", tc.name)
				}
				assertPatternPixelsHaveColor(t, percentage, 255, 0, 0, channel.name+" nested-viewBox percentage Pattern")
			})
		}
	}
}
