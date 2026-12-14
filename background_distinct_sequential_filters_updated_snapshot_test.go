package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestDistinctSequentialFiltersObserveUpdatedBackgroundInputs(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="alpha-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="image-mask">
			<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#alpha-mask)"/>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#image-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render distinct sequential background filters: %v", err)
	}

	// The first filter masks opaque blue with the original 128-alpha red
	// backdrop, then composites that result to produce an approximately
	// 192-alpha backdrop. The second, distinct filter must read this updated
	// BackgroundImage rather than a stale frame from the first evaluation.
	// Its opaque green source is masked to approximately 192 alpha, and
	// compositing that over the 192-alpha backdrop yields approximately 240.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.A < 239 || got.A > 241 {
				t.Errorf("pixel (%d,%d) alpha after distinct sequential filters = %d, want approximately 240", x, y, got.A)
			}
			if got.G < 190 || got.G > 193 {
				t.Errorf("pixel (%d,%d) green after second BackgroundImage filter = %d, want approximately 192", x, y, got.G)
			}
		}
	}
}
