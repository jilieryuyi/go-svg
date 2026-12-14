package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundAlphaAndImageRegionWithIndependentMaskAndClip(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<mask id="left-area" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="2" y="2" width="4" height="4">
				<rect x="2" y="2" width="4" height="4" fill="white"/>
			</mask>
			<clipPath id="right-area" clipPathUnits="userSpaceOnUse">
				<rect x="3" y="2" width="4" height="4"/>
			</clipPath>
			<filter id="read-both-background-inputs" filterUnits="userSpaceOnUse"
				x="2" y="2" width="4" height="4">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="image-blend"/>
				<feComposite in="image-blend" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 2 2 4 4">
			<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="8" height="8" fill="blue"
				filter="url(#read-both-background-inputs)"
				mask="url(#left-area)" clip-path="url(#right-area)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined BackgroundAlpha/BackgroundImage/Mask/ClipPath fixture: %v", err)
	}

	// The Background capture/filter region and alpha Mask cover [2,6)x[2,6),
	// while the independent ClipPath covers [3,7)x[2,6). Only their
	// intersection may receive the Filter output. The BackgroundImage blend
	// and BackgroundAlpha composite are both exercised inside that area.
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 3 && x < 6 && y >= 2 && y < 6 {
				if got.A < 188 || got.A > 196 || got.R != 0 || got.G != 0 {
					t.Errorf("intersection pixel (%d,%d) = %#v, want alpha near 192 with blue-filter contribution", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 255, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}
