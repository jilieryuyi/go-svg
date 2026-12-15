package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedContextualPatternRefreshesBothBackdropInputsAcrossSiblings(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<g enable-background="new">
			<rect x="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="0" width="2" height="2" fill="url(#shared-dual-backdrop-pattern)"/>
		</g>`
		right := `<g enable-background="new">
			<rect x="2" width="2" height="2" fill="lime" opacity="0.75"/>
			<rect x="2" width="2" height="2" fill="url(#shared-dual-backdrop-pattern)"/>
		</g>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="pattern-dual-backdrop-filter">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="shared-dual-backdrop-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="2" height="2">
					<rect width="1" height="1" fill="white" filter="url(#pattern-dual-backdrop-filter)"/>
				</pattern>
			</defs>` + left + right + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared contextual Pattern with dual backdrop inputs (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	forward := render(t, false)
	reversed := render(t, true)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if got, want := forward.RGBAAt(x, y), reversed.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) depends on sibling traversal order: forward=%#v reversed=%#v", x, y, got, want)
			}
		}
	}
	left, right := forward.RGBAAt(0, 0), forward.RGBAAt(2, 0)
	if left == right {
		t.Fatalf("shared Pattern did not distinguish sibling BackgroundImage/BackgroundAlpha snapshots: left=%#v right=%#v", left, right)
	}
	if left.A < 40 || left.A > 150 || right.A < 150 || right.A > 255 {
		t.Fatalf("unexpected dual-input sibling alpha results: left=%d right=%d", left.A, right.A)
	}
}
