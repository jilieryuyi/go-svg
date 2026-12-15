package svg2image

import (
	"bytes"
	"testing"
)

// renderTransformedMarkerPatternContext renders two spatially disjoint hosts
// through the same affine transform. Reversing their document order must not
// change either marker's target-specific Pattern tile.
func renderTransformedMarkerPatternContext(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint string, reverse bool) []byte {
	t.Helper()
	first := `<g transform="translate(2 1) scale(1.25 1)"><path d="M1 1 L6 1 L6 5" ` + hostPaint + ` marker-end="url(#tip)"/></g>`
	second := `<g transform="translate(2 1) scale(1.25 1)"><path d="M12 4 L18 4 L18 9" ` + hostPaint + ` marker-end="url(#tip)"/></g>`
	hosts := first + second
	if reverse {
		hosts = second + first
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="18" viewBox="0 0 36 18">
		<defs>
			<pattern id="paint" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="0" refX="0" refY="2" markerWidth="4" markerHeight="4">
				<rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="4"/>
			</marker>
		</defs>` + hosts + `
	</svg>`)
	img, err := Render(src, Options{Width: 36, Height: 18})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func assertTransformedMarkerRegionHasPatternBandAndGap(t *testing.T, pixels []byte, x0, y0, x1, y1 int, label string) {
	t.Helper()
	painted, transparent := false, false
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			offset := (y*36 + x) * 4
			if offset < 0 || offset+4 > len(pixels) {
				t.Fatalf("%s: sample (%d,%d) outside pixel buffer", label, x, y)
			}
			r, g, b, a := pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3]
			if a == 0 {
				transparent = true
			} else if r > 240 && g < 20 && b < 20 {
				painted = true
			}
		}
	}
	if !painted || !transparent {
		t.Fatalf("%s: marker region painted=%v transparent=%v; want both Pattern band and tile gap", label, painted, transparent)
	}
}

func TestTransformedMarkerContextPatternTilesAreHostIsolatedAcrossCoordinateModes(t *testing.T) {
	modes := []struct {
		name, patternUnits, contentUnits, tile, content string
	}{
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
				forward := renderTransformedMarkerPatternContext(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, false)
				reversed := renderTransformedMarkerPatternContext(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.paint, true)
				if !bytes.Equal(forward, reversed) {
					t.Fatal("transformed marker Pattern raster changes when disjoint host declaration order is reversed")
				}
				// The transformed marker viewports are [9.5,13.5)×[4,8)
				// and [24.5,28.5)×[8,12), respectively.
				assertTransformedMarkerRegionHasPatternBandAndGap(t, forward, 10, 4, 14, 8, "first transformed host "+channel.name)
				assertTransformedMarkerRegionHasPatternBandAndGap(t, forward, 25, 8, 29, 12, "second transformed host "+channel.name)
			})
		}
	}
}
