package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundImageRegionWithIndependentPostFilterMask(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="right-half" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="1" y="0" width="2" height="2">
				<rect x="1" y="0" width="2" height="2" fill="white"/>
			</mask>
			<filter id="blend-background-image" filterUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 2 2">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#blend-background-image)" mask="url(#right-half)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundImage region with independent alpha Mask: %v", err)
	}

	// The filter output region follows the 2x2 BackgroundImage capture region,
	// while the independent Mask covers columns 1-2. Only column 1 is in both.
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 {
				if got.A < 188 || got.A > 196 || got.R != 0 || got.G != 0 {
					t.Errorf("intersection pixel (%d,%d) = %#v, want opaque-range multiply result", x, y, got)
				}
				continue
			}
			if got != (color.RGBA{R: 255, A: 128}) {
				t.Errorf("excluded pixel (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
}
