package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedSVGViewportFilterBackgroundAlphaRemainsScoped(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG BackgroundAlpha fixture: %v", err)
	}

	// Inside the nested viewport, the inner filter composites a half-alpha
	// red contribution over a half-alpha lime backdrop (alpha ~= 192).
	// The ancestor then consumes that completed nested contribution through
	// BackgroundAlpha once more, producing alpha ~= 239.
	if got := dst.RGBAAt(0, 0).A; got < 238 || got > 240 {
		t.Fatalf("pixel inside nested SVG viewport alpha = %d, want approximately 239", got)
	}
	// The nested SVG viewport clips both its visible contribution and the
	// backdrop published to the ancestor.
	if got := dst.RGBAAt(3, 0).A; got != 0 {
		t.Fatalf("pixel outside nested SVG viewport alpha = %d, want 0", got)
	}
}
