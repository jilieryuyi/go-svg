package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFilterReusesBackgroundAlphaAcrossPrimitiveGraph(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="twice">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="first-mask"/>
			<feComposite in="first-mask" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#twice)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter with repeated BackgroundAlpha input: %v", err)
	}
	// The two in-graph composites each apply the same half-alpha backdrop.
	// The resulting quarter-alpha blue contribution is then composited over
	// the half-alpha red sibling (approximately 160 total alpha).
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("repeated BackgroundAlpha composite alpha = %d, want approximately 160", got)
	}
}
