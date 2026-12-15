package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestMultilevelNestedFeImageRetainsSharedStaticPattern(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="multilevel-static-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="leaf-reference">
				<feImage href="#leaf-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<filter id="middle-reference">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<g id="leaf-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="url(#multilevel-static-pattern)"/>
			</g>
			<g id="middle-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" filter="url(#leaf-reference)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="green" filter="url(#middle-reference)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render two-level nested feImage static-Pattern fixture: %v", err)
	}

	// The outer feImage renders the middle target, whose own Filter invokes
	// another feImage to render the leaf target. The leaf paints from the
	// document's shared pre-rasterized static Pattern definition.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.B < 250 || got.A < 250 {
				t.Errorf("pixel (%d,%d) after two-level nested feImage = %#v, want opaque blue from shared static Pattern", x, y, got)
			}
		}
	}
}
