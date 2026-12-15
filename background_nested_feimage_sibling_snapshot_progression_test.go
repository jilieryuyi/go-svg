package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageSiblingFiltersObservePublishedBackdropProgression(t *testing.T) {
	render := func(t *testing.T, includeFirstSibling bool) uint8 {
		t.Helper()
		first := ""
		if includeFirstSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#read-alpha)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="read-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="white" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-alpha)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with first sibling=%t: %v", includeFirstSibling, err)
		}
		return dst.RGBAAt(0, 0).A
	}

	withoutFirst := render(t, false)
	withFirst := render(t, true)
	if withFirst <= withoutFirst+30 {
		t.Fatalf("second nested sibling Filter did not observe the first sibling's published backdrop: without first=%d with first=%d", withoutFirst, withFirst)
	}
	if withoutFirst < 185 || withoutFirst > 200 {
		t.Fatalf("single-sibling nested backdrop alpha = %d, want approximately 192", withoutFirst)
	}
	if withFirst < 225 {
		t.Fatalf("two-sibling nested backdrop alpha = %d, want at least 225", withFirst)
	}
}
