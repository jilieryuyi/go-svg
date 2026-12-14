package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedSVGMaskDoesNotLeakIntoAncestorBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="white"/>
		</mask>
		<filter id="ancestor-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<svg x="0" y="0" width="2" height="2" overflow="hidden"
			enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="lime"
				mask="url(#left-half)"/>
		</svg>
		<rect x="0" y="0" width="2" height="2" fill="blue"
			filter="url(#ancestor-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG Mask/background snapshot isolation fixture: %v", err)
	}

	// The nested SVG contributes opaque lime only in the left column. Its
	// Mask's white geometry and its private enable-background surface must
	// not leak into the ancestor's published backdrop. The ancestor Filter
	// therefore sees alpha 255 on the left and only the original alpha 128
	// red sibling on the right.
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{B: 255, A: 255}); got != want {
		t.Errorf("ancestor-filtered pixel under visible nested Mask = %#v, want %#v", got, want)
	}
	if got, want := dst.RGBAAt(1, 0), (color.RGBA{R: 85, B: 170, A: 192}); got != want {
		t.Errorf("ancestor-filtered pixel outside nested Mask = %#v, want %#v", got, want)
	}
}
