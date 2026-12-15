package svg2image

import (
	"bytes"
	"testing"
)

// This fixture deliberately paints only the first quarter of each half-bbox
// Pattern tile. The marker rectangle covers the sample row for both context
// channels; the thick context-stroke makes its interior sample points part of
// the stroke geometry instead of relying on a thin triangular outline.
func renderPartialObjectBBoxMarkerPattern(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5">
				<rect width=".25" height="1" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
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
	// The marker rectangle spans these sample rows. The first sample in each
	// host is in the painted quarter-tile; the second is in its transparent gap.
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-fill gap")
}

func TestObjectBoundingBoxMarkerContextStrokeUsesPerHostPatternBandAndGap(t *testing.T) {
	// The source path is narrow, while the marker's context-stroke is widened
	// by its own stroke-width so both samples lie inside marker stroke geometry.
	pixels := renderPartialObjectBBoxMarkerPattern(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 22, 9, false, "second host context-stroke gap")
}


// UserSpaceOnUse tile and content coordinates use the host user coordinate
// system. A 2-unit period with a 1-unit painted band gives deterministic
// absolute samples at both marker endpoints without relying on host bounds.
func renderUserSpaceMarkerPatternBandGap(t *testing.T, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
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

func TestUserSpacePatternMarkerContextFillUsesPerHostAbsoluteBandAndGap(t *testing.T) {
	pixels := renderUserSpaceMarkerPatternBandGap(t, `fill="url(#paint)" stroke="none"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host userSpace context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host userSpace context-fill gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host userSpace context-fill band")
	assertMarkerPatternSample(t, pixels, 24, 21, 9, false, "second host userSpace context-fill gap")
}

func TestUserSpacePatternMarkerContextStrokeUsesPerHostAbsoluteBandAndGap(t *testing.T) {
	pixels := renderUserSpaceMarkerPatternBandGap(t, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
	assertMarkerPatternSample(t, pixels, 24, 6, 5, true, "first host userSpace context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 7, 5, false, "first host userSpace context-stroke gap")
	assertMarkerPatternSample(t, pixels, 24, 20, 9, true, "second host userSpace context-stroke band")
	assertMarkerPatternSample(t, pixels, 24, 21, 9, false, "second host userSpace context-stroke gap")
}


// renderMixedUnitMarkerPattern exercises one of the two mixed Pattern
// coordinate systems while keeping both marker instances fully on-canvas.
// The caller selects the context-paint channel through hostPaint.
func renderMixedUnitMarkerPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>
		<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertMarkerRegionHasPaintAndGap(t *testing.T, pixels []byte, width, x0, y0, x1, y1 int, label string) {
	t.Helper()
	painted, transparent := false, false
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			offset := (y*width + x) * 4
			if offset < 0 || offset+4 > len(pixels) {
				continue
			}
			if pixels[offset+3] == 0 {
				transparent = true
			} else if pixels[offset] > 240 && pixels[offset+1] < 20 && pixels[offset+2] < 20 {
				painted = true
			}
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: marker region painted=%v transparent=%v, want both Pattern band and tile gap", label, painted, transparent)
	}
}

func TestMixedPatternUnitsMarkerContextFillHasPerHostPaintAndGap(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels := renderMixedUnitMarkerPattern(t, tt.patternUnits, tt.contentUnits, tt.tile, tt.content, `fill="url(#paint)" stroke="none"`)
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 6, 3, 10, 7, "first host mixed-unit context-fill")
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 18, 7, 22, 11, "second host mixed-unit context-fill")
		})
	}
}

func TestMixedPatternUnitsMarkerContextStrokeHasPerHostPaintAndGap(t *testing.T) {
	tests := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
		{
			name: "objectBoundingBox tile with userSpaceOnUse content",
			patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse",
			tile: `width=".5" height=".5"`, content: `width="1" height="10"`,
		},
		{
			name: "userSpaceOnUse tile with objectBoundingBox content",
			patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			tile: `width="2" height="4"`, content: `width=".25" height="1"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels := renderMixedUnitMarkerPattern(t, tt.patternUnits, tt.contentUnits, tt.tile, tt.content, `fill="none" stroke="url(#paint)" stroke-width=".5"`)
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 6, 3, 10, 7, "first host mixed-unit context-stroke")
			assertMarkerRegionHasPaintAndGap(t, pixels, 24, 18, 7, 22, 11, "second host mixed-unit context-stroke")
		})
	}
}


// renderMixedUnitMarkerPatternOrder keeps two disjoint marker hosts identical
// while allowing their DOM declaration order to be reversed.
func renderMixedUnitMarkerPatternOrder(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string, reverse bool) []byte {
	t.Helper()
	first := `<path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/>`
	second := `<path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/>`
	paths := first + second
	if reverse { paths = second + first }
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>` + paths + `
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil { t.Fatalf("Render() error = %v", err) }
	return append([]byte(nil), img.Pix...)
}

func TestMixedPatternUnitsMarkerContextIsIndependentOfHostDeclarationOrder(t *testing.T) {
	modes := []struct{name, patternUnits, contentUnits, tile, content string}{
		{name: "objectBoundingBox/objectBoundingBox", patternUnits: "objectBoundingBox", contentUnits: "objectBoundingBox", tile: `width=".5" height=".5"`, content: `width=".25" height="1"`},
		{name: "userSpaceOnUse/userSpaceOnUse", patternUnits: "userSpaceOnUse", contentUnits: "userSpaceOnUse", tile: `width="2" height="4"`, content: `width="1" height="4"`},
		{name: "objectBoundingBox/userSpaceOnUse", patternUnits: "objectBoundingBox", contentUnits: "userSpaceOnUse", tile: `width=".5" height=".5"`, content: `width="1" height="10"`},
		{name: "userSpaceOnUse/objectBoundingBox", patternUnits: "userSpaceOnUse", contentUnits: "objectBoundingBox", tile: `width="2" height="4"`, content: `width=".25" height="1"`},
	}
	channels := []struct{name, paint string}{
		{name: "context-fill", paint: `fill="url(#paint)" stroke="none"`},
		{name: "context-stroke", paint: `fill="none" stroke="url(#paint)" stroke-width=".5"`},
	}
	for _, mode := range modes {
		for _, channel := range channels {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				forward := renderMixedUnitMarkerPatternOrder(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, false)
				reversed := renderMixedUnitMarkerPatternOrder(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, true)
				if !bytes.Equal(forward, reversed) { t.Fatalf("%s raster changes when disjoint host declaration order is reversed", channel.name) }
			})
		}
	}
}
