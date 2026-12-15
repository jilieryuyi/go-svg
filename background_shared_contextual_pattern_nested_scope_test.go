package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedContextualPatternUsesNearestNestedBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			<filter id="nested-pattern-backdrop">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>
			<pattern id="shared-nested-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="white" filter="url(#nested-pattern-backdrop)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="4" height="2" fill="gray" opacity="0.25"/>
			<rect width="2" height="2" fill="url(#shared-nested-context-pattern)"/>
			<g enable-background="new">
				<rect x="2" width="2" height="2" fill="lime" opacity="0.75"/>
				<rect x="2" width="2" height="2" fill="url(#shared-nested-context-pattern)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render shared contextual Pattern in nested Background scopes: %v", err)
	}

	outer := dst.RGBAAt(0, 0)
	inner := dst.RGBAAt(2, 0)
	if outer == inner {
		t.Fatalf("shared Pattern reused identical backdrop result across nested scopes: outer=%#v inner=%#v", outer, inner)
	}
	if outer.A < 30 || inner.A < 150 {
		t.Fatalf("Pattern did not observe each scope's BackgroundAlpha snapshot: outer alpha=%d inner alpha=%d", outer.A, inner.A)
	}
	if inner.G <= inner.R {
		t.Fatalf("nested Pattern did not observe its lime BackgroundImage contribution: %#v", inner)
	}
}
