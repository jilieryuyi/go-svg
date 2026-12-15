package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestRepeatedNestedFeImageDualBackdropReadsRemainIsolated(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="inner-backdrop">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="compare-references">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.6"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-backdrop)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#compare-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage dual-input isolation fixture: %v", err)
	}

	// Both references must render against equivalent private new-scope
	// snapshots. The inner filter consumes BackgroundAlpha and BackgroundImage;
	// its output must not be accumulated into the caller's backdrop. XOR of
	// the two equivalent feImage results is transparent, leaving only the
	// caller's original half-alpha red backdrop visible.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated isolated dual-input feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}
