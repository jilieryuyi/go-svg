package svg2image

import (
	"bytes"
	"testing"
)

// SVG marker orient accepts an angle value, including deg, grad, rad and turn.
// Compare full raster output so this exercises parsing, matrix construction,
// marker viewport placement and rasterization together (not just the parser).
func renderMarkerAngleUnitFixture(t *testing.T, orient string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L4 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M3 6 L7 6" fill="none" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(orient=%q) error = %v", orient, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerOrientEquivalentAngleUnitsRenderIdentically(t *testing.T) {
	reference := renderMarkerAngleUnitFixture(t, "90")
	for _, orient := range []string{"90deg", "100grad", "1.5707963267948966rad", "0.25turn", "0.25TURN"} {
		t.Run(orient, func(t *testing.T) {
			got := renderMarkerAngleUnitFixture(t, orient)
			if !bytes.Equal(got, reference) {
				t.Fatalf("orient=%q produced a different marker raster from 90 degrees", orient)
			}
		})
	}
}
