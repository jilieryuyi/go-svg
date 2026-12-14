package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestInvalidNestedNewPublishesCompletedGroupBeforeFollowingBackdropFilter(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<g enable-background="new 0 0 0 2">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
			</g>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#backdrop-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested invalid new backdrop fixture: %v", err)
	}

	// The completed nested group (green over half-alpha red) must be
	// published to the outer new scope before the blue sibling evaluates
	// BackgroundAlpha. The resulting backdrop alpha is about 192; masking
	// the blue source by it and compositing over that backdrop yields about
	// 239. If the nested group is omitted from the outer snapshot, the result
	// is about 224 instead.
	if got := dst.RGBAAt(0, 0).A; got < 237 || got > 241 {
		t.Fatalf("following sibling alpha = %d, want approximately 239 after nested group publication", got)
	}
}
