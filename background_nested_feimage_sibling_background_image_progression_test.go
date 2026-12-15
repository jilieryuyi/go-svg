package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageSiblingFilterReadsUpdatedBackgroundImage(t *testing.T) {
	render := func(t *testing.T, includeFirstSibling bool) [4]uint8 {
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
				<filter id="read-image">
					<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="red" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-image)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with first sibling=%t: %v", includeFirstSibling, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	withoutFirst := render(t, false)
	withFirst := render(t, true)
	if withFirst[3] <= withoutFirst[3]+25 {
		t.Fatalf("nested sibling BackgroundImage did not include the first sibling's published contribution: without first=%v with first=%v", withoutFirst, withFirst)
	}
	if withFirst[1] <= withoutFirst[1]+25 {
		t.Fatalf("nested sibling BackgroundImage green contribution did not advance: without first=%v with first=%v", withoutFirst, withFirst)
	}
}
