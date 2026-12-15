package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageSiblingFeMergePublishesBackdropForFollowingFilter(t *testing.T) {
	render := func(t *testing.T, includeMergeSibling bool) [4]uint8 {
		t.Helper()
		first := ""
		if includeMergeSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#publish-merge)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="publish-merge">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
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
			t.Fatalf("render nested feImage with feMerge sibling=%t: %v", includeMergeSibling, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	withoutMerge := render(t, false)
	withMerge := render(t, true)
	if withMerge[3] <= withoutMerge[3]+50 {
		t.Fatalf("following sibling Filter did not observe feMerge-published backdrop alpha: without merge=%v with merge=%v", withoutMerge, withMerge)
	}
	if withMerge[1] <= withoutMerge[1]+50 {
		t.Fatalf("following sibling Filter did not observe feMerge-published BackgroundImage: without merge=%v with merge=%v", withoutMerge, withMerge)
	}
}
