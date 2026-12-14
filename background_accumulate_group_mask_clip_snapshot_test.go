package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestAccumulateGroupPublishesMaskedClippedOpacityResultBeforeBackdropSibling(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="left-three" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2">
				<rect x="0" y="0" width="3" height="2" fill="white"/>
			</mask>
			<clipPath id="right-three" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="3" height="2"/>
			</clipPath>
			<filter id="read-updated-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<g enable-background="accumulate" opacity="0.5"
				mask="url(#left-three)" clip-path="url(#right-three)">
				<rect x="0" y="0" width="4" height="2" fill="lime"/>
			</g>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#read-updated-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render masked/clipped accumulate backdrop fixture: %v", err)
	}

	// The mask covers columns 0..2 and the ClipPath covers columns 1..3.
	// Their intersection is the only area where the half-opacity green group
	// contributes. The following sibling must read the completed masked,
	// clipped, opacity-composited backdrop (alpha ~191), not the raw group
	// source. Outside the intersection it sees only the original half-alpha
	// red sibling (alpha 128).
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y).A
			wantLow, wantHigh := uint8(188), uint8(194)
			if x == 1 || x == 2 {
				wantLow, wantHigh = 236, 242
			}
			if got < wantLow || got > wantHigh {
				t.Errorf("pixel (%d,%d) alpha = %d, want [%d,%d] after completed group publication", x, y, got, wantLow, wantHigh)
			}
		}
	}
}
