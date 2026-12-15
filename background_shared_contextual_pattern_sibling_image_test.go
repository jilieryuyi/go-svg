package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedContextualPatternReadsEachSiblingBackgroundImage(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<filter id="pattern-backdrop-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>
			<pattern id="shared-contextual-image-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
				<rect width="1" height="1" fill="white" filter="url(#pattern-backdrop-image)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red"/>
			<rect width="2" height="2" fill="url(#shared-contextual-image-pattern)"/>
		</g>
		<g enable-background="new">
			<rect x="2" width="2" height="2" fill="lime"/>
			<rect x="2" width="2" height="2" fill="url(#shared-contextual-image-pattern)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render shared contextual Pattern BackgroundImage in sibling scopes: %v", err)
	}

	left := dst.RGBAAt(0, 0)
	right := dst.RGBAAt(2, 0)
	if left.R <= left.G || right.G <= right.R {
		t.Fatalf("shared Pattern did not observe each sibling's distinct BackgroundImage: left=%#v right=%#v", left, right)
	}
	if left.A < 240 || right.A < 240 {
		t.Fatalf("sibling BackgroundImage results lost backdrop opacity: left alpha=%d right alpha=%d", left.A, right.A)
	}
}
