package svg2image

import (
	"bytes"
	"testing"
)

// renderTransformedMarkerWithHrefPattern renders identical Marker context
// paint using either a base Pattern directly or an attribute-free two-level
// href chain. The transformed hosts exercise inherited mixed coordinate modes
// through the actual Marker paint-server path.
func renderTransformedMarkerWithHrefPattern(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "base"
	if useHref {
		patternRef = "leaf"
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	chain := ""
	if useHref {
		chain = `<pattern id="middle" href="#base"/><pattern id="leaf" href="#middle"/>`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>
			<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" ` + tileGeometry + `>
				<rect ` + contentGeometry + ` fill="red"/>
			</pattern>
			` + chain + `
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
		t.Fatalf("Render(transformed Marker with href Pattern, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintInheritsMixedUnitPatternThroughHrefChain(t *testing.T) {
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
				direct := renderTransformedMarkerWithHrefPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithHrefPattern(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: two-level href-derived Pattern raster differs from its base Pattern under transformed Marker context paint", channel)
				}
			})
		}
	}
}


// renderTransformedMarkerWithHrefPatternTransform checks nearest-definition
// patternTransform selection while the Pattern is consumed as Marker context
// paint. The direct fixture represents the effective middle transform; the
// chained fixture must inherit that transform through an attribute-free leaf.
func renderTransformedMarkerWithHrefPatternTransform(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
	t.Helper()
	patternRef := "direct"
	definitions := `<pattern id="direct" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(2 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>`
	if useHref {
		patternRef = "leaf"
		definitions = `<pattern id="base" patternUnits="` + patternUnits + `" patternContentUnits="` + contentUnits + `" x="-.3" y="0" patternTransform="translate(1 0)" ` + tileGeometry + `><rect ` + contentGeometry + ` fill="red"/></pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle"/>`
	}
	hostPaint := `fill="url(#` + patternRef + `)" stroke="none"`
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>` + definitions + `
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
		t.Fatalf("Render(transformed Marker with inherited Pattern transform, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintUsesNearestPatternTransformInHrefChain(t *testing.T) {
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
				direct := renderTransformedMarkerWithHrefPatternTransform(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithHrefPatternTransform(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: href chain did not apply the nearest Pattern patternTransform in transformed Marker context paint", channel)
				}
			})
		}
	}
}


// renderTransformedMarkerWithLeafPatternTransformOverride verifies that the
// leaf's patternTransform takes precedence over both base and middle values.
func renderTransformedMarkerWithLeafPatternTransformOverride(t *testing.T, patternUnits, contentUnits, tileGeometry, contentGeometry, channel string, useHref bool) []byte {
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
	if channel == "context-stroke" {
		hostPaint = `fill="none" stroke="url(#` + patternRef + `)" stroke-width=".5"`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="36" height="24" viewBox="0 0 36 24">
		<defs>` + definitions + `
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
		t.Fatalf("Render(transformed Marker with leaf Pattern transform override, channel %s, href=%v) error = %v", channel, useHref, err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestTransformedMarkerContextPaintUsesLeafPatternTransformOverride(t *testing.T) {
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
				direct := renderTransformedMarkerWithLeafPatternTransformOverride(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, false)
				inherited := renderTransformedMarkerWithLeafPatternTransformOverride(t, mode.patternUnits, mode.contentUnits, mode.tile, mode.content, channel, true)
				if !bytes.Equal(direct, inherited) {
					t.Fatalf("%s: leaf Pattern patternTransform override did not match the equivalent direct Pattern in transformed Marker context paint", channel)
				}
			})
		}
	}
}
