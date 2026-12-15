package svg2image

import (
	"bytes"
	"testing"
)

func renderMultiHostMarkerPatternFixture(t *testing.T, patternDefinition, paintAttribute string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
		<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}


func assertPatternPixelsHaveColor(t *testing.T, pixels []byte, red, green, blue uint8, label string) {
	t.Helper()
	found := false
	for i := 0; i+3 < len(pixels); i += 4 {
		r, g, b, a := pixels[i], pixels[i+1], pixels[i+2], pixels[i+3]
		if a > 0 && r == red && g == green && b == blue {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("%s: expected at least one opaque pixel with RGBA(%d,%d,%d,255)", label, red, green, blue)
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "context-fill derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 255, 0, 0, "context-fill explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "context-stroke derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 0, 0, 255, "context-stroke explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-stroke)")
	}
}


func TestObjectBoundingBoxPatternMarkerContextFillCanResetInheritedTransform(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="none"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "context-fill reset-transform derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 255, 0, 0, "context-fill reset-transform explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern did not reset the inherited transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeCanResetInheritedTransform(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="none"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "context-stroke reset-transform derived Pattern")
	assertPatternPixelsHaveColor(t, explicit, 0, 0, 255, "context-stroke reset-transform explicit Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern did not reset the inherited transform (context-stroke)")
	}
}



func TestObjectBoundingBoxPatternMarkerContextFillTransformOverrideChangesOutput(t *testing.T) {
	override := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("derived patternTransform override produced the same pixels as inherited base transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeTransformOverrideChangesOutput(t *testing.T) {
	override := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.1 .1)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("derived patternTransform override produced the same pixels as inherited base transform (context-stroke)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillNoneResetChangesOutput(t *testing.T) {
	reset := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(reset, inherited) {
		t.Fatal("patternTransform=none did not change pixels relative to inherited base transform (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeNoneResetChangesOutput(t *testing.T) {
	reset := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="none"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5" patternTransform="translate(.25 .25)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(reset, inherited) {
		t.Fatal("patternTransform=none did not change pixels relative to inherited base transform (context-stroke)")
	}
}



func renderTransformedMultiHostUserSpacePatternFixture(t *testing.T, patternDefinition, paintAttribute string) []byte {
	return renderTransformedMultiHostUserSpacePatternFixtureOrder(t, patternDefinition, paintAttribute, false)
}

func renderTransformedMultiHostUserSpacePatternFixtureOrder(t *testing.T, patternDefinition, paintAttribute string, reverseHosts bool) []byte {
	t.Helper()
	hosts := `<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
			<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>`
	if reverseHosts {
		hosts = `<path d="M12 1 L20 1 L20 9 L12 9 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>
			<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + paintAttribute + ` marker-end="url(#tip)"/>`
	}
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<g transform="translate(2 1) scale(1.2)">` + hosts + `</g>
	</svg>`)
	img, err := Render(src, Options{Width: 24, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestUserSpacePatternMarkerContextFillKeepsTransformedHostFrame(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(1 0)"><rect width="1.5" height="2" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "userSpaceOnUse transformed context-fill derived Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived userSpaceOnUse Pattern changed transformed multi-host marker context-fill output")
	}
}

func TestUserSpacePatternMarkerContextStrokeKeepsTransformedHostFrame(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(1 0)"><rect width="1.5" height="2" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "userSpaceOnUse transformed context-stroke derived Pattern")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived userSpaceOnUse Pattern changed transformed multi-host marker context-stroke output")
	}
}



func TestUserSpacePatternMarkerContextFillTransformOverrideIsObservableUnderHostTransform(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("userSpaceOnUse derived Pattern transform override was not observable under transformed marker hosts (context-fill)")
	}
}

func TestUserSpacePatternMarkerContextStrokeTransformOverrideIsObservableUnderHostTransform(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="-.5" y=".25" width="3" height="2" patternTransform="translate(.5 0)"><rect width="1.5" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if bytes.Equal(override, inherited) {
		t.Fatal("userSpaceOnUse derived Pattern transform override was not observable under transformed marker hosts (context-stroke)")
	}
}



func TestMixedUnitPatternMarkerContextFillUserSpaceTileObjectBoundingBoxContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(1 0)"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "mixed-unit userSpace tile/objectBoundingBox content context-fill")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-fill output")
	}
}

func TestMixedUnitPatternMarkerContextStrokeUserSpaceTileObjectBoundingBoxContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(1 0)"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "mixed-unit userSpace tile/objectBoundingBox content context-stroke")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-stroke output")
	}
}

func TestMixedUnitPatternMarkerContextFillObjectBoundingBoxTileUserSpaceContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width="1" height="1" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, derived, 255, 0, 0, "mixed-unit objectBoundingBox tile/userSpace content context-fill")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-fill output")
	}
}

func TestMixedUnitPatternMarkerContextStrokeObjectBoundingBoxTileUserSpaceContent(t *testing.T) {
	derived := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.2 0)"><rect width="1" height="1" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, derived, 0, 0, 255, "mixed-unit objectBoundingBox tile/userSpace content context-stroke")
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived mixed-unit Pattern changed transformed marker context-stroke output")
	}
}



func TestMixedUnitPatternMarkerContextFillHasNoHostOrderLeakage(t *testing.T) {
	definition := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" x="0" y="0" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern>
		<pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`
	forward := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="url(#derived)" stroke="none"`, false)
	reversed := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="url(#derived)" stroke="none"`, true)
	assertPatternPixelsHaveColor(t, forward, 255, 0, 0, "mixed-unit context-fill forward host order")
	if !bytes.Equal(forward, reversed) {
		t.Fatal("mixed-unit Pattern context-fill output depends on host declaration order")
	}
}

func TestMixedUnitPatternMarkerContextStrokeHasNoHostOrderLeakage(t *testing.T) {
	definition := `<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" x=".1" y=".1" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern>
		<pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`
	forward := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="none" stroke="url(#derived)" stroke-width="2"`, false)
	reversed := renderTransformedMultiHostUserSpacePatternFixtureOrder(t, definition, `fill="none" stroke="url(#derived)" stroke-width="2"`, true)
	assertPatternPixelsHaveColor(t, forward, 0, 0, 255, "mixed-unit context-stroke forward host order")
	if !bytes.Equal(forward, reversed) {
		t.Fatal("mixed-unit Pattern context-stroke output depends on host declaration order")
	}
}

func TestMixedUnitPatternMarkerContextFillTransformOverrideIsObservable(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern><pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="3" height="2" patternTransform="translate(.5 0)"><rect width=".5" height=".5" fill="red"/></pattern><pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	assertPatternPixelsHaveColor(t, override, 255, 0, 0, "mixed-unit context-fill transform override")
	if bytes.Equal(override, inherited) {
		t.Fatal("mixed-unit context-fill derived Pattern transform override had no observable effect")
	}
}

func TestMixedUnitPatternMarkerContextStrokeTransformOverrideIsObservable(t *testing.T) {
	override := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern><pattern id="derived" href="#base" patternTransform="translate(.2 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	inherited := renderTransformedMultiHostUserSpacePatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width=".5" height=".5" patternTransform="translate(.1 0)"><rect width="1" height="1" fill="blue"/></pattern><pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	assertPatternPixelsHaveColor(t, override, 0, 0, 255, "mixed-unit context-stroke transform override")
	if bytes.Equal(override, inherited) {
		t.Fatal("mixed-unit context-stroke derived Pattern transform override had no observable effect")
	}
}


// Marker glyphs for the two hosts occupy disjoint output regions: the first
// marker is anchored at (6,1), the second at (20,9). Checking each region
// separately prevents a single stray context-paint pixel from satisfying a
// global color-presence assertion for both host instances.
func assertPatternColorInRegion(t *testing.T, pixels []byte, imageWidth, imageHeight, x0, y0, x1, y1 int, red, green, blue uint8, label string) {
	t.Helper()
	found := false
	for y := y0; y < y1 && y < imageHeight; y++ {
		for x := x0; x < x1 && x < imageWidth; x++ {
			i := (y*imageWidth + x) * 4
			if i+3 >= len(pixels) || i < 0 {
				continue
			}
			if pixels[i+3] > 0 && pixels[i] == red && pixels[i+1] == green && pixels[i+2] == blue {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatalf("%s: expected opaque RGBA(%d,%d,%d,255) within region [%d,%d)-[%d,%d)", label, red, green, blue, x0, y0, x1, y1)
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillPaintsEachHostMarkerRegion(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#p)" stroke="none"`)
	assertPatternColorInRegion(t, pixels, 24, 12, 6, 0, 11, 4, 255, 0, 0, "first host marker context-fill")
	assertPatternColorInRegion(t, pixels, 24, 12, 20, 7, 24, 12, 255, 0, 0, "second host marker context-fill")
}

func TestObjectBoundingBoxPatternMarkerContextStrokePaintsEachHostMarkerRegion(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#p)" stroke-width="2"`)
	assertPatternColorInRegion(t, pixels, 24, 12, 6, 0, 11, 4, 0, 0, 255, "first host marker context-stroke")
	assertPatternColorInRegion(t, pixels, 24, 12, 20, 7, 24, 12, 0, 0, 255, "second host marker context-stroke")
}


// These control samples sit outside both host geometry and the marker glyphs.
// They ensure the region-scoped positive assertions do not pass because the
// paint server leaks or paints an unexpectedly enlarged marker viewport.
func assertPatternPixelTransparent(t *testing.T, pixels []byte, imageWidth, imageHeight, x, y int, label string) {
	t.Helper()
	if x < 0 || y < 0 || x >= imageWidth || y >= imageHeight {
		t.Fatalf("%s: control sample (%d,%d) is outside %dx%d image", label, x, y, imageWidth, imageHeight)
	}
	i := (y*imageWidth + x) * 4
	if i+3 >= len(pixels) {
		t.Fatalf("%s: pixel buffer is too short for (%d,%d)", label, x, y)
	}
	if pixels[i+3] != 0 {
		t.Fatalf("%s: control sample (%d,%d) = RGBA(%d,%d,%d,%d), want transparent outside host/marker geometry", label, x, y, pixels[i], pixels[i+1], pixels[i+2], pixels[i+3])
	}
}

func TestObjectBoundingBoxPatternMarkerContextFillDoesNotLeakOutsideHostMarkers(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#p)" stroke="none"`)
	assertPatternPixelTransparent(t, pixels, 24, 12, 11, 3, "context-fill first marker exterior control")
	assertPatternPixelTransparent(t, pixels, 24, 12, 23, 6, "context-fill second marker exterior control")
}

func TestObjectBoundingBoxPatternMarkerContextStrokeDoesNotLeakOutsideHostMarkers(t *testing.T) {
	pixels := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#p)" stroke-width="2"`)
	assertPatternPixelTransparent(t, pixels, 24, 12, 11, 3, "context-stroke first marker exterior control")
	assertPatternPixelTransparent(t, pixels, 24, 12, 23, 6, "context-stroke second marker exterior control")
}
