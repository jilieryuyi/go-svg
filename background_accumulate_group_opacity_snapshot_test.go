package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestIsolatedAccumulateGroupPublishesOpacityCompositedBackdropBeforeNextSibling(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="accumulate" opacity="0.5">
				<rect x="0" y="0" width="2" height="2" fill="lime"/>
			</g>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render isolated accumulate group backdrop fixture: %v", err)
	}

	// The accumulate group's opacity is applied to its completed group result
	// before it becomes part of the outer backdrop. Half-alpha green over the
	// existing half-alpha red yields ~192 alpha; the following blue sibling
	// masks against that updated snapshot and produces ~239 final alpha.
	if got := dst.RGBAAt(0, 0).A; got < 237 || got > 241 {
		t.Fatalf("following sibling alpha = %d, want approximately 239 after opacity-composited accumulate group", got)
	}
}
