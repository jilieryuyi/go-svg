package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeMergePreservesNestedFeImageAndBackgroundImageOrder(t *testing.T) {
	render := func(t *testing.T, first, second string) (uint8, uint8, uint8, uint8) {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="inner-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="outer-merge">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
					<feMerge>
						<feMergeNode in="` + first + `"/>
						<feMergeNode in="` + second + `"/>
					</feMerge>
				</filter>
				<rect id="nested-target" width="2" height="2" fill="lime" filter="url(#inner-alpha)"/>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="blue" filter="url(#outer-merge)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage feMerge inputs %s then %s: %v", first, second, err)
		}
		got := dst.RGBAAt(0, 0)
		return got.R, got.G, got.B, got.A
	}

	// The referenced lime element is rendered in an isolated feImage surface.
	// Its inner filter consumes the caller's BackgroundAlpha snapshot, but
	// must not publish its intermediate surface into the caller's backdrop.
	nestedOverBackdrop := render(t, "BackgroundImage", "nested-image")
	backdropOverNested := render(t, "nested-image", "BackgroundImage")

	if nestedOverBackdrop.3 < 185 || nestedOverBackdrop.3 > 200 {
		t.Fatalf("nested feImage over BackgroundImage alpha = %d, want approximately 192", nestedOverBackdrop.3)
	}
	if backdropOverNested.3 < 185 || backdropOverNested.3 > 200 {
		t.Fatalf("BackgroundImage over nested feImage alpha = %d, want approximately 192", backdropOverNested.3)
	}
	if nestedOverBackdrop.1 <= nestedOverBackdrop.0 {
		t.Fatalf("nested lime feImage should dominate green when painted last: RGBA=(%d,%d,%d,%d)", nestedOverBackdrop.0, nestedOverBackdrop.1, nestedOverBackdrop.2, nestedOverBackdrop.3)
	}
	if backdropOverNested.0 <= backdropOverNested.1 {
		t.Fatalf("red BackgroundImage should dominate red when painted last: RGBA=(%d,%d,%d,%d)", backdropOverNested.0, backdropOverNested.1, backdropOverNested.2, backdropOverNested.3)
	}
}
