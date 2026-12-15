package svg2image

import (
	"bytes"
	"testing"
)

// renderMarkerContextPatternViewportClip paints an oversized marker child with
// the host's Pattern paint. The marker viewBox is the clipping viewport; the
// painted child extends two units beyond each horizontal edge.
func renderMarkerContextPatternViewportClip(t *testing.T, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestMarkerContextFillPatternIsClippedToMarkerViewBox(t *testing.T) {
	defaultOverflow := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", "")
	explicitHidden := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	if !bytes.Equal(defaultOverflow, explicitHidden) {
		t.Fatal("default Marker overflow does not match explicit overflow=hidden for context-fill Pattern")
	}
	foundRed := false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			o := (y*12 + x) * 4
			if defaultOverflow[o] > 240 && defaultOverflow[o+1] < 20 && defaultOverflow[o+2] < 20 && defaultOverflow[o+3] > 240 {
				foundRed = true
			}
		}
	}
	if !foundRed {
		t.Fatal("context-fill Pattern produced no red pixels inside the Marker viewBox")
	}
	for _, p := range [][2]int{{2, 3}, {7, 3}, {6, 2}, {6, 7}} {
		o := (p[1]*12 + p[0]) * 4
		if defaultOverflow[o+3] != 0 {
			t.Fatalf("context-fill Pattern leaked beyond Marker viewBox at (%d,%d): alpha=%d", p[0], p[1], defaultOverflow[o+3])
		}
	}
}

func TestMarkerContextStrokePatternIsClippedToMarkerViewBox(t *testing.T) {
	defaultOverflow := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", "")
	explicitHidden := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	if !bytes.Equal(defaultOverflow, explicitHidden) {
		t.Fatal("default Marker overflow does not match explicit overflow=hidden for context-stroke Pattern")
	}
	foundRed := false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			o := (y*12 + x) * 4
			if defaultOverflow[o] > 240 && defaultOverflow[o+1] < 20 && defaultOverflow[o+2] < 20 && defaultOverflow[o+3] > 240 {
				foundRed = true
			}
		}
	}
	if !foundRed {
		t.Fatal("context-stroke Pattern produced no red pixels inside the Marker viewBox")
	}
	for _, p := range [][2]int{{2, 3}, {7, 3}, {6, 2}, {6, 7}} {
		o := (p[1]*12 + p[0]) * 4
		if defaultOverflow[o+3] != 0 {
			t.Fatalf("context-stroke Pattern leaked beyond Marker viewBox at (%d,%d): alpha=%d", p[0], p[1], defaultOverflow[o+3])
		}
	}
}

func TestMarkerContextFillPatternOverflowVisibleExposesChildOutsideViewBox(t *testing.T) {
	hidden := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	visible := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="visible"`)
	// Pixel (2,3) lies outside the marker viewport but inside the oversized
	// child. The Pattern's 2-unit period makes this sample part of its red band.
	o := (3*12 + 2) * 4
	if hidden[o+3] != 0 {
		t.Fatalf("overflow=hidden exterior control at (2,3) alpha=%d, want 0", hidden[o+3])
	}
	if visible[o] < 240 || visible[o+1] > 20 || visible[o+2] > 20 || visible[o+3] < 240 {
		t.Fatalf("overflow=visible exterior sample at (2,3) = RGBA%v, want opaque red", visible[o:o+4])
	}
}

func TestMarkerContextStrokePatternOverflowVisibleExposesChildOutsideViewBox(t *testing.T) {
	hidden := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	visible := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="visible"`)
	o := (3*12 + 2) * 4
	if hidden[o+3] != 0 {
		t.Fatalf("overflow=hidden exterior control at (2,3) alpha=%d, want 0", hidden[o+3])
	}
	if visible[o] < 240 || visible[o+1] > 20 || visible[o+2] > 20 || visible[o+3] < 240 {
		t.Fatalf("overflow=visible exterior sample at (2,3) = RGBA%v, want opaque red", visible[o:o+4])
	}
}

func renderTransformedMarkerContextOverflow(t *testing.T, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(5 3) rotate(25) scale(1.5 .75)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(transformed marker) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextFillOverflowVisibleChangesViewportClip(t *testing.T) {
	defaultOverflow := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", "")
	hidden := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	visible := renderTransformedMarkerContextOverflow(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="visible"`)
	if !bytes.Equal(defaultOverflow, hidden) {
		t.Fatal("transformed Marker default overflow differs from explicit hidden (context-fill)")
	}
	if bytes.Equal(hidden, visible) {
		t.Fatal("transformed Marker overflow visible produced no pixels beyond the clipped result (context-fill)")
	}
}

func TestTransformedMarkerContextStrokeOverflowVisibleChangesViewportClip(t *testing.T) {
	defaultOverflow := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", "")
	hidden := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	visible := renderTransformedMarkerContextOverflow(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="visible"`)
	if !bytes.Equal(defaultOverflow, hidden) {
		t.Fatal("transformed Marker default overflow differs from explicit hidden (context-stroke)")
	}
	if bytes.Equal(hidden, visible) {
		t.Fatal("transformed Marker overflow visible produced no pixels beyond the clipped result (context-stroke)")
	}
}

func assertMarkerViewportContainsPatternBandAndGap(t *testing.T, pixels []byte, label string) {
	t.Helper()
	painted, gap := false, false
	for y := 3; y < 7; y++ {
		for x := 3; x < 7; x++ {
			offset := (y*12 + x) * 4
			if pixels[offset+3] == 0 {
				gap = true
			} else if pixels[offset] > 240 && pixels[offset+1] < 20 && pixels[offset+2] < 20 {
				painted = true
			}
		}
	}
	if !painted || !gap {
		t.Fatalf("%s: Marker viewport painted=%v tileGap=%v, want both Pattern band and transparent tile gap", label, painted, gap)
	}
}

func TestMarkerContextFillPatternTileGapSurvivesViewportClipping(t *testing.T) {
	pixels := renderMarkerContextPatternViewportClip(t, `fill="url(#paint)" stroke="none"`, "context-fill", `overflow="hidden"`)
	assertMarkerViewportContainsPatternBandAndGap(t, pixels, "context-fill")
}

func TestMarkerContextStrokePatternTileGapSurvivesViewportClipping(t *testing.T) {
	pixels := renderMarkerContextPatternViewportClip(t, `fill="none" stroke="url(#paint)" stroke-width=".2"`, "context-stroke", `overflow="hidden"`)
	assertMarkerViewportContainsPatternBandAndGap(t, pixels, "context-stroke")
}


// renderTransformedMixedUnitHrefMarkerOverflow combines transformed host
// geometry, mixed Pattern coordinate systems, href inheritance, and the
// Marker viewBox overflow switch. The oversized child makes clipping observable
// without depending on a particular transformed exterior pixel coordinate.
func renderTransformedMixedUnitHrefMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, hostPaint, markerPaint, overflow string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			<pattern id="paint" href="#base"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(19) skewX(8) scale(1.2 .9)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed mixed-unit href Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow(t *testing.T) {
	modes := []struct {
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
	for _, mode := range modes {
		for _, channel := range []struct {
			name, hostPaint, markerPaint string
		}{
			{name: "context-fill", hostPaint: `fill="url(#paint)" stroke="none"`, markerPaint: "context-fill"},
			{name: "context-stroke", hostPaint: `fill="none" stroke="url(#paint)" stroke-width=".5"`, markerPaint: "context-stroke"},
		} {
			t.Run(mode.name+"/"+channel.name, func(t *testing.T) {
				defaultOverflow := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, "")
				hidden := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, `overflow="hidden"`)
				visible := renderTransformedMixedUnitHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel.hostPaint, channel.markerPaint, `overflow="visible"`)
				if !bytes.Equal(defaultOverflow, hidden) {
					t.Fatalf("%s: default Marker overflow differs from explicit hidden for mixed-unit href Pattern", channel.name)
				}
				if bytes.Equal(hidden, visible) {
					t.Fatalf("%s: overflow=visible did not change the transformed mixed-unit href Pattern raster", channel.name)
				}
			})
		}
	}
}


// renderTransformedHrefPatternTransformMarkerOverflow combines a three-level
// Pattern href chain and nearest patternTransform override with Marker viewport
// clipping. The direct fixture represents the effective leaf definition.
func renderTransformedHrefPatternTransformMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(3 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle" patternTransform="translate(3 0)"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16" viewBox="0 0 20 16">
		<defs>` + definitions + `
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(7 4) rotate(19) skewX(8) scale(1.2 .9)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 16})
	if err != nil {
		t.Fatalf("Render(transformed href Pattern transform Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow(t *testing.T) {
	modes := []struct {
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
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				render := func(overflow string, useHref bool) []byte {
					return renderTransformedHrefPatternTransformMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, overflow, useHref)
				}
				directHidden := render(`overflow="hidden"`, false)
				inheritedHidden := render(`overflow="hidden"`, true)
				if !bytes.Equal(directHidden, inheritedHidden) {
					t.Fatalf("%s: leaf transform override through href chain changed clipped Marker raster", channel)
				}
				defaultOverflow := render("", true)
				if !bytes.Equal(defaultOverflow, inheritedHidden) {
					t.Fatalf("%s: default overflow differs from explicit hidden for transformed href Pattern", channel)
				}
				visible := render(`overflow="visible"`, true)
				if bytes.Equal(inheritedHidden, visible) {
					t.Fatalf("%s: overflow=visible did not alter transformed href Pattern raster", channel)
				}
			})
		}
	}
}


// renderAxisAlignedTransformedHrefMarkerOverflow keeps the Marker viewport
// axis-aligned after a non-uniform host transform, so clipping can be checked
// in narrow, deterministic exterior strips rather than by whole-raster change.
func renderAxisAlignedTransformedHrefMarkerOverflow(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel, overflow string) []byte {
	t.Helper()
	hostPaint := `fill="url(#leaf)" stroke="none"`
	markerPaint := "context-fill"
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#leaf)" stroke-width=".5"`
		markerPaint = "context-stroke"
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="14" viewBox="0 0 24 14">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base"/>
			<pattern id="leaf" href="#middle"/>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 4 4" preserveAspectRatio="none" refX="0" refY="0" orient="0" ` + overflow + `>
				<rect x="-2" y="-2" width="8" height="8" fill="` + markerPaint + `"/>
			</marker>
		</defs>
		<g transform="translate(4 2) scale(2 1)">
			<path d="M1 3 L3 3" ` + hostPaint + ` marker-end="url(#tip)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 14})
	if err != nil {
		t.Fatalf("Render(axis-aligned transformed href Marker overflow) error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips(t *testing.T) {
	modes := []struct {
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
	for _, mode := range modes {
		for _, channel := range []string{"context-fill", "context-stroke"} {
			t.Run(mode.name+"/"+channel, func(t *testing.T) {
				hidden := renderAxisAlignedTransformedHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="hidden"`)
				visible := renderAxisAlignedTransformedHrefMarkerOverflow(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, `overflow="visible"`)
				// The transformed Marker viewport is [10,18) x [5,9).
				// x=8..9 is inside the oversized child but strictly outside
				// the viewport; x=10..17 is the corresponding interior.
				visibleExteriorPaint := false
				for y := 5; y < 9; y++ {
					for x := 8; x < 10; x++ {
						offset := (y*24 + x) * 4
						if hidden[offset+3] != 0 {
							t.Fatalf("%s: hidden overflow leaked outside viewport at (%d,%d): alpha=%d", channel, x, y, hidden[offset+3])
						}
						if visible[offset+3] > 0 {
							visibleExteriorPaint = true
						}
					}
				}
				if !visibleExteriorPaint {
					t.Fatalf("%s: visible overflow produced no painted samples in the known exterior strip", channel)
				}
				interiorPaint := false
				for y := 5; y < 9; y++ {
					for x := 10; x < 18; x++ {
						offset := (y*24 + x) * 4
						if hidden[offset] > 240 && hidden[offset+1] < 20 && hidden[offset+2] < 20 && hidden[offset+3] > 240 {
							interiorPaint = true
						}
					}
				}
				if !interiorPaint {
					t.Fatalf("%s: hidden overflow has no opaque red Pattern sample inside the transformed Marker viewport", channel)
				}
			})
		}
	}
}
