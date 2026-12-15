package svg2image

import (
	"bytes"
	"testing"
)

// renderTransformedMixedUnitMarkerPattern renders a transformed Marker host
// with one of the mixed Pattern coordinate systems. The Pattern origin is
// parameterized so equivalent origins one tile period apart can be compared.
func renderTransformedMixedUnitMarkerPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint, origin string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="` + origin + `" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<g transform="translate(8 5) rotate(13) skewX(9) scale(1.2 .85)">
			<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
			<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 24})
	if err != nil {
		t.Fatalf("Render(transformed mixed-unit Marker Pattern origin %s) error = %v", origin, err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertTransformedMixedUnitMarkerPatternHasBandAndGap(t *testing.T, pixels []byte, label string) {
	t.Helper()
	painted, transparent := false, false
	for i := 0; i+3 < len(pixels); i += 4 {
		if pixels[i+3] == 0 {
			transparent = true
		} else if pixels[i] > 240 && pixels[i+1] < 20 && pixels[i+2] < 20 {
			painted = true
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: painted=%v transparent=%v; want visible Pattern band and transparent tile gap", label, painted, transparent)
	}
}

func TestTransformedMixedUnitMarkerPatternPreservesAbsolutePeriodicity(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content, origin, shifted string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
			origin: "-.3", shifted: ".2",
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
			origin: "-1", shifted: "1",
		},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				original := renderTransformedMixedUnitMarkerPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, mode.origin)
				shifted := renderTransformedMixedUnitMarkerPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, mode.shifted)
				if !bytes.Equal(original, shifted) {
					t.Fatal("mixed-unit Pattern origins separated by exactly one tile period produced different transformed Marker rasters")
				}
				assertTransformedMixedUnitMarkerPatternHasBandAndGap(t, original, channel.name)
			})
		}
	}
}
