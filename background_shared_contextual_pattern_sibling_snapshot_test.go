package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedContextualPatternReadsEachSiblingBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<filter id="pattern-backdrop-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<pattern id="shared-contextual-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
				<rect width="1" height="1" fill="blue" filter="url(#pattern-backdrop-alpha)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.25"/>
			<rect width="2" height="2" fill="url(#shared-contextual-pattern)"/>
		</g>
		<g enable-background="new">
			<rect x="2" width="2" height="2" fill="red" opacity="0.75"/>
			<rect x="2" width="2" height="2" fill="url(#shared-contextual-pattern)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render shared contextual Pattern in sibling Background scopes: %v", err)
	}

	// Both groups reuse the same Pattern definition and have identical target
	// dimensions. Their only relevant difference is the alpha already present
	// in their respective Background snapshots.
	left := dst.RGBAAt(0, 0)
	right := dst.RGBAAt(2, 0)
	if left == right {
		t.Fatalf("shared Pattern reused one sibling's BackgroundAlpha snapshot: left=%#v right=%#v", left, right)
	}
	if left.A < 40 || left.A > 90 {
		t.Errorf("first sibling alpha=%d, want a value reflecting its 0.25 backdrop", left.A)
	}
	if right.A < 150 || right.A > 210 {
		t.Errorf("second sibling alpha=%d, want a value reflecting its 0.75 backdrop", right.A)
	}
}
