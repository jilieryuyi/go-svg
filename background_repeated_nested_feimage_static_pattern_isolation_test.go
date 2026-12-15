package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestRepeatedNestedFeImageStaticPatternRemainsIsolated(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="shared-static-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="read-private-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="compare-static-pattern-references">
				<feImage href="#static-pattern-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#static-pattern-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="static-pattern-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#shared-static-pattern)"
					filter="url(#read-private-alpha)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="green"
				filter="url(#compare-static-pattern-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage static-Pattern fixture: %v", err)
	}

	// Both nested references share one pre-rasterized static Pattern
	// definition, but each feImage evaluation has a private Background scope.
	// Equivalent outputs cancel through XOR; neither nested evaluation may
	// mutate the shared Pattern tile or publish into the caller's backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated static-Pattern feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}
