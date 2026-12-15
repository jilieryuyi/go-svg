package svg2image

import (
	"bytes"
	"testing"
)

func renderMarkerPatternContextFixture(t *testing.T, patternDefinition, hostPaint string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			` + patternDefinition + `
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -2 L4 0 L0 2 Z" fill="context-fill" stroke="context-stroke"/>
			</marker>
		</defs>
		<path d="M1 1 L6 1 L6 5 L1 5 Z" ` + hostPaint + ` marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestHrefDerivedPatternTransformFlowsIntoMarkerContextFill(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="red"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" width="2" height="2" patternTransform="translate(1 0)"><rect width="1" height="2" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived Pattern transform changed marker context-fill output")
	}
}

func TestHrefDerivedPatternTransformFlowsIntoMarkerContextStroke(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="1" height="2" fill="blue"/></pattern>
		 <pattern id="derived" href="#base" patternTransform="translate(1 0)"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="userSpaceOnUse" width="2" height="2" patternTransform="translate(1 0)"><rect width="1" height="2" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived Pattern transform changed marker context-stroke output")
	}
}

func TestHrefDerivedObjectBoundingBoxPatternFlowsIntoMarkerContextFill(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern changed marker context-fill output")
	}
}

func TestHrefDerivedObjectBoundingBoxPatternFlowsIntoMarkerContextStroke(t *testing.T) {
	derived := renderMarkerPatternContextFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMarkerPatternContextFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern changed marker context-stroke output")
	}
}
