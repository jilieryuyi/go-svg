package svg2image

import (
	"image/color"
	"testing"
)

func renderOpenMultiHostObjectBBoxMarkerFixture(t *testing.T, paintAttribute string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="0" markerWidth="4" markerHeight="4">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9 L12 9" ` + paintAttribute + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertOpaqueRedMarkerSample(t *testing.T, pixels []byte, width, x, y int, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	got := color.NRGBAModel.Convert(color.NRGBA{
		R: pixels[offset], G: pixels[offset+1], B: pixels[offset+2], A: pixels[offset+3],
	}).(color.NRGBA)
	if got.R < 240 || got.G > 20 || got.B > 20 || got.A < 240 {
		t.Fatalf("%s: marker-only sample (%d,%d) = %#v, want opaque red", label, x, y, got)
	}
}

func TestObjectBoundingBoxPatternContextFillHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="url(#paint)" stroke="none"`)
	// Explicit orient=0 points each end marker along +x. These samples are
	// below the open host outlines, inside the marker triangle, and outside
	// the host fill geometry.
	assertOpaqueRedMarkerSample(t, pixels, 24, 1, 6, "first host context-fill")
	assertOpaqueRedMarkerSample(t, pixels, 24, 12, 10, "second host context-fill")
}

func TestObjectBoundingBoxPatternContextStrokeHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="none" stroke="url(#paint)" stroke-width="2"`)
	// The sample centers lie beyond the butt-ended host stroke and inside
	// the +x-oriented marker triangles.
	assertOpaqueRedMarkerSample(t, pixels, 24, 1, 6, "first host context-stroke")
	assertOpaqueRedMarkerSample(t, pixels, 24, 12, 10, "second host context-stroke")
}
