package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestBackgroundAlphaFilterOutputRespectsMaskAndClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<mask id="left-three" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="3" height="2">
				<rect x="0" y="0" width="3" height="2" fill="white"/>
			</mask>
			<clipPath id="right-three" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="3" height="2"/>
			</clipPath>
			<filter id="background-alpha-in">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="red" opacity="0.5"/>
			<rect width="4" height="2" fill="blue" filter="url(#background-alpha-in)"
				mask="url(#left-three)" clip-path="url(#right-three)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha filter with mask and clip intersection: %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := dst.RGBAAt(x, y)
			if x == 1 || x == 2 {
				if got.A < 126 || got.A > 130 {
					t.Errorf("pixel (%d,%d) alpha = %d, want approximately 128 inside mask/clip intersection", x, y, got.A)
				}
				if got.B <= got.R {
					t.Errorf("pixel (%d,%d) = %#v, want blue filtered content inside intersection", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel (%d,%d) alpha = %d, want 0 outside mask/clip intersection", x, y, got.A)
			}
		}
	}
}
