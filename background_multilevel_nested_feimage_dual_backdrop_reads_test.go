package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestMultilevelNestedFeImageDualBackdropReadsRemainIsolated(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="dual-read-static-pattern" x="0" y="0" width="2" height="2"
				patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
			</pattern>
			<filter id="leaf-read-both-backdrops">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="middle-compare-leaves">
				<feImage href="#dual-read-leaf" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#dual-read-leaf" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<filter id="outer-reference-middle">
				<feImage href="#dual-read-middle" x="0" y="0" width="2" height="2"/>
			</filter>
			<g id="dual-read-leaf" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="url(#dual-read-static-pattern)"
					filter="url(#leaf-read-both-backdrops)"/>
			</g>
			<g id="dual-read-middle" enable-background="new">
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
		t.Fatalf("render multi-level nested feImage dual-backdrop fixture: %v", err)
	}

	// The leaf Filter consumes both BackgroundAlpha and BackgroundImage in
	// one primitive chain. Repeated leaf references run beneath a separately
	// nested middle target; XOR must cancel them without changing the outer
	// caller's half-alpha red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after nested dual-backdrop reads = %#v, want unchanged half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}
