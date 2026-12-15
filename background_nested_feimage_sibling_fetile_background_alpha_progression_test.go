package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageSiblingFeTileReadsPublishedBackgroundAlpha(t *testing.T) {
	render := func(t *testing.T, includePublisher bool) [4]uint8 {
		t.Helper()
		publisher := ""
		if includePublisher {
			publisher = `<rect width="4" height="4" fill="blue" filter="url(#publish)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs>
				<filter id="publish">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
				</filter>
				<filter id="tile-alpha" x="0" y="0" width="4" height="4"
					filterUnits="userSpaceOnUse">
					<feTile in="BackgroundAlpha" result="tiled-alpha"/>
					<feComposite in="SourceGraphic" in2="tiled-alpha" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="4" height="4"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="4" height="4" fill="red" opacity="0.5"/>
					` + publisher + `
					<rect width="4" height="4" fill="lime" filter="url(#tile-alpha)"/>
				</g>
			</defs>
			<rect width="4" height="4" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage BackgroundAlpha feTile publisher=%t: %v", includePublisher, err)
		}
		got := dst.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	before := render(t, false)
	after := render(t, true)
	if after[3] <= before[3]+40 {
		t.Fatalf("feTile BackgroundAlpha did not observe the preceding sibling's published alpha: before=%v after=%v", before, after)
	}
	if after[1] <= before[1]+40 {
		t.Fatalf("following composite did not apply the tiled updated alpha to green SourceGraphic: before=%v after=%v", before, after)
	}
}
