package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestRepeatedNestedFeImageNewScopeRestoresOuterBackdropSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-mask">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first-image"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second-image"/>
				<feComposite in="second-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage new-scope fixture: %v", err)
	}

	// The referenced target creates its own new backdrop scope and renders
	// twice. Its opaque white backdrop makes the inner BackgroundAlpha mask
	// fully opaque. Once each referenced render returns, the caller must again
	// resolve BackgroundAlpha against only the original half-alpha red outer
	// backdrop. The final source-over result is therefore approximately 192
	// alpha; a leaked nested snapshot changes that value.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got < 191 || got > 193 {
				t.Errorf("pixel (%d,%d) alpha after repeated nested new-scope feImage = %d, want approximately 192 from restored outer half-alpha backdrop", x, y, got)
			}
		}
	}
}
