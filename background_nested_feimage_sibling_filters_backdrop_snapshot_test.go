package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageSiblingFiltersKeepBackdropSnapshotConsistent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="read-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="read-image">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="compare-references">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#read-alpha)"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#read-image)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#compare-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage sibling-filter fixture: %v", err)
	}

	// The nested target has two independent child filters: the first reads
	// BackgroundAlpha and the second reads BackgroundImage. Both repeated
	// feImage evaluations must observe the same target-scope backdrop state.
	// Their identical outputs cancel through XOR, without publishing either
	// nested rendering into the caller's half-alpha red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated sibling-filter feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}
