package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestThreeStageFiltersConsumeRefreshedBackgroundInputs(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="read-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="read-image">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#read-alpha)"/>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#read-image)"/>
		<rect x="0" y="0" width="2" height="2" fill="yellow" filter="url(#read-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render three-stage alternating BackgroundAlpha/BackgroundImage filters: %v", err)
	}

	// The first Filter reads the original ~128-alpha red backdrop and
	// composites a ~128-alpha blue contribution, leaving ~192 alpha.
	// The second, distinct Filter must read that refreshed BackgroundImage
	// and contributes ~192 alpha, leaving ~240. The third Filter reads the
	// refreshed BackgroundAlpha (~240), so the final alpha saturates to 255.
	// A stale snapshot at either transition produces a lower final alpha.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got != 255 {
				t.Errorf("pixel (%d,%d) alpha after three alternating background filters = %d, want 255", x, y, got)
			}
		}
	}
}
