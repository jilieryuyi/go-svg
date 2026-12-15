package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestBackgroundAlphaCompositeInMultipliesSourceAndBackdropAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="1">
		<defs>
			<filter id="multiply-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="1" fill="red" opacity="0.5"/>
			<rect width="2" height="1" fill="blue" opacity="0.5"
				filter="url(#multiply-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha source/backdrop alpha multiplication: %v", err)
	}

	for x := 0; x < 2; x++ {
		got := dst.RGBAAt(x, 0)
		if got.A < 62 || got.A > 66 {
			t.Errorf("pixel (%d,0) alpha = %d, want approximately 64 from 0.5 source alpha × 0.5 backdrop alpha", x, got.A)
		}
		if got.B <= got.R {
			t.Errorf("pixel (%d,0) = %#v, want blue filtered source contribution", x, got)
		}
	}
}
