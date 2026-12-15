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

func TestObjectBoundingBoxPatternMarkerContextFillKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="url(#derived)" stroke="none"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="red"/></pattern>`,
		`fill="url(#derived)" stroke="none"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-fill)")
	}
}

func TestObjectBoundingBoxPatternMarkerContextStrokeKeepsHostInstanceBounds(t *testing.T) {
	derived := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>
		 <pattern id="derived" href="#base"/>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	explicit := renderMultiHostMarkerPatternFixture(t,
		`<pattern id="derived" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox" width=".5" height=".5"><rect width=".5" height=".5" fill="blue"/></pattern>`,
		`fill="none" stroke="url(#derived)" stroke-width="2"`)
	if !bytes.Equal(derived, explicit) {
		t.Fatal("href-derived objectBoundingBox Pattern leaked host bounds across marker instances (context-stroke)")
	}
}
