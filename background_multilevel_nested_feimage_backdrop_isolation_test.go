package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestMultilevelNestedFeImageBackdropScopesRemainIsolated(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="nested-scope-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="leaf-read-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="middle-compare-leaves">
				<feImage href="#leaf-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#leaf-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<filter id="outer-reference-middle">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<g id="leaf-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#nested-scope-pattern)"
					filter="url(#leaf-read-alpha)"/>
			</g>
			<g id="middle-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="green"
					filter="url(#middle-compare-leaves)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue"
				filter="url(#outer-reference-middle)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render multi-level nested feImage backdrop-isolation fixture: %v", err)
	}

	// The outer feImage enters the middle target; its Filter then evaluates
	// the same leaf target twice. Each leaf render reads BackgroundAlpha from
	// its own new scope and paints from the shared static Pattern. The XOR
	// must cancel, and neither nested level may alter the caller backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after multi-level nested feImage = %#v, want unchanged half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}
