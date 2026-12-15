package svg2image

import "testing"

// This fixture deliberately paints only the first quarter of each half-bbox
// Pattern tile. The marker triangle crosses both the painted band and the
// following transparent tile gap, so a full-tile or globally-present-color
// assertion cannot pass vacuously.
func renderPartialObjectBBoxMarkerPattern(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width=".25" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<path d="M0 0 L4 2 L0 4 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L20 4 L20 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerPatternSample(t *testing.T, pixels []byte, width, x, y int, wantRed bool, label string) {
	t.Helper()
	offset := (y*width + x) * 4
	if x < 0 || y < 0 || offset < 0 || offset+4 > len(pixels) {
		t.Fatalf("%s: sample (%d,%d) is outside pixel buffer", label, x, y)
	}
	r, g, b, a := pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3]
	if wantRed {
		if r < 240 || g > 20 || b > 20 || a < 240 {
			t.Fatalf("%s: sample (%d,%d) = RGBA(%d,%d,%d,%d), want opaque red Pattern band", label, x, y, r, g, b, a)
		}
		return
	}
	if a != 0 {
		t.Fatalf("%s: sample (%d,%d) = RGBA(%d,%d,%d,%d), want transparent Pattern tile gap", label, x, y, r, g, b, a)
	}
}

func TestObjectBoundingBoxMarkerContextFillUsesPerHostPatternBandAndGap(t *testing.T) {
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="url(#paint)" stroke="none"`)
	// The samples lie on the marker triangle's centerline. The first sample
	// in each host is in the painted quarter-tile; the second is in its gap.
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-fill gap")
}

func TestObjectBoundingBoxMarkerContextStrokeUsesPerHostPatternBandAndGap(t *testing.T) {
	// A narrow host stroke keeps the marker-only samples separate from the
	// stroked source path while still supplying a Pattern-backed context-stroke.
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-stroke gap")
}
