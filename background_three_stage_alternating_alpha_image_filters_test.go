package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestThreeStageSiblingFiltersAlternateBackgroundAlphaAndImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="alpha-first">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="image-second">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<filter id="alpha-third">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="lime" filter="url(#alpha-first)"/>
			<rect width="2" height="2" fill="blue" filter="url(#image-second)"/>
			<rect width="2" height="2" fill="yellow" filter="url(#alpha-third)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render alternating BackgroundAlpha/BackgroundImage sibling chain: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got < 253 {
				t.Errorf("final alpha at (%d,%d) = %d, want >=253 after alternating BackgroundAlpha/BackgroundImage stages", x, y, got)
			}
		}
	}
}
