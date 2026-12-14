package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSequentialFilteredSiblingsObserveUpdatedBackdropSnapshots(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="mask"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#mask)"/>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render sequential filtered siblings: %v", err)
	}

	// The first filtered sibling sees the original half-alpha red backdrop.
	// Its output is then part of the backdrop observed by the next sibling.
	// Thus the second mask is based on the updated ~160-alpha backdrop, not
	// the stale ~128-alpha snapshot captured before the first filtered sibling.
	if got := dst.RGBAAt(0, 0).A; got < 218 || got > 222 {
		t.Fatalf("sequential filtered siblings alpha = %d, want approximately 220", got)
	}
}
