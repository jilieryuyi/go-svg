package svg2image

import (
	"image/color"
	"testing"
)

// The host rectangles are disjoint and end at (1,1) and (12,1). Their
// end-marker triangles extend into the row above the host geometry. Samples
// at (1,0) and (12,0) are therefore independent marker-only probes: checking
// both prevents a correct first instance from hiding a missing or incorrectly
// contextualized second instance.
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
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
			<rect width="1" height="1" fill="red"/>
		</pattern>`,
		`fill="url(#paint)" stroke="none"`)
	assertOpaqueRedMarkerSample(t, pixels, 24, 1, 0, "first host context-fill")
	assertOpaqueRedMarkerSample(t, pixels, 24, 12, 0, "second host context-fill")
}

func TestObjectBoundingBoxPatternContextStrokeHasIndependentMarkerSamplesPerHost(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
			<rect width="1" height="1" fill="red"/>
		</pattern>`,
		`fill="none" stroke="url(#paint)" stroke-width="2"`)
	assertOpaqueRedMarkerSample(t, pixels, 24, 1, 0, "first host context-stroke")
	assertOpaqueRedMarkerSample(t, pixels, 24, 12, 0, "second host context-stroke")
}
