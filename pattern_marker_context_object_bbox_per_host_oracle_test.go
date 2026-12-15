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
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<path d="M0 0 L4 2 L0 4 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + paintAttribute + ` marker-end="url(#tip)"/>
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

func assertTransparentSample(t *testing.T, pixels []byte, width, x, y int, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	if got := pixels[offset+3]; got != 0 {
		t.Fatalf("%s: control sample (%d,%d) alpha = %d, want 0", label, x, y, got)
	}
}

func TestObjectBoundingBoxPatternContextFillHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="url(#paint)" stroke="none"`)
	// Each marker-end is explicitly oriented along +x. The sample centers are
	// outside the implicitly closed host fill and inside the marker triangle.
	assertOpaqueRedMarkerSample(t, pixels, 24, 7, 5, "first host context-fill")
	assertOpaqueRedMarkerSample(t, pixels, 24, 21, 9, "second host context-fill")
	assertTransparentSample(t, pixels, 24, 10, 5, "first marker control")
	assertTransparentSample(t, pixels, 24, 23, 9, "second marker control")
}

func TestObjectBoundingBoxPatternContextStrokeHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderOpenMultiHostObjectBBoxMarkerFixture(t, `fill="none" stroke="url(#paint)" stroke-width="2"`)
	// The sample centers are beyond the host stroke endpoint and inside the
	// +x-oriented marker triangles; controls sit beyond the marker viewport.
	assertOpaqueRedMarkerSample(t, pixels, 24, 7, 5, "first host context-stroke")
	assertOpaqueRedMarkerSample(t, pixels, 24, 21, 9, "second host context-stroke")
	assertTransparentSample(t, pixels, 24, 10, 5, "first marker control")
	assertTransparentSample(t, pixels, 24, 23, 9, "second marker control")
}
