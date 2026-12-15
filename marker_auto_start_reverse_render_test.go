package svg2image

import (
	"bytes"
	"testing"
)

func renderMarkerStartOrientationFixture(t *testing.T, orient string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 12 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="2" orient="` + orient + `">
				<path d="M0 0 L4 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M3 6 L7 6" fill="none" stroke="none" marker-start="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render(orient=%q) error = %v", orient, err)
	}
	return append([]byte(nil), img.Pix...)
}

// For a start vertex whose outgoing tangent points along +x, SVG
// auto-start-reverse is equivalent to an explicit 180-degree marker angle.
func TestMarkerAutoStartReverseMatchesExplicitStartAngle(t *testing.T) {
	got := renderMarkerStartOrientationFixture(t, "auto-start-reverse")
	want := renderMarkerStartOrientationFixture(t, "180deg")
	if !bytes.Equal(got, want) {
		t.Fatal("auto-start-reverse start-marker raster differs from explicit 180-degree orientation")
	}
}
