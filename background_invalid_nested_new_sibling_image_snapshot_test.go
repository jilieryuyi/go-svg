package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackgroundImageFilter(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-image">
				<feComposite in="BackgroundImage" in2="SourceGraphic" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
			</g>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-image)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested invalid new BackgroundImage fixture: %v", err)
	}

	// The completed nested group must be published to the outer new scope
	// before the following sibling reads BackgroundImage. The captured
	// backdrop has approximately 192 alpha; compositing that filtered result
	// over the same backdrop yields approximately 239. Without publication,
	// the output would retain only the original half-alpha red backdrop.
	if got := dst.RGBAAt(0, 0).A; got < 237 || got > 241 {
		t.Fatalf("following sibling alpha = %d, want approximately 239 after nested group BackgroundImage publication", got)
	}
}
