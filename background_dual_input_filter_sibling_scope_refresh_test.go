package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestDualBackgroundFilterInputsRefreshAcrossSiblingScopes(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<g enable-background="new">
			<rect x="0" width="2" height="2" fill="#e02020" opacity="0.25"/>
			<rect x="0" width="2" height="2" fill="#2040e0" filter="url(#dual-input-filter)"/>
		</g>`
		right := `<g enable-background="new">
			<rect x="2" width="2" height="2" fill="#20d040" opacity="0.75"/>
			<rect x="2" width="2" height="2" fill="#e0c020" filter="url(#dual-input-filter)"/>
		</g>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="dual-input-filter">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha"
						operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>` + left + right + `</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render dual-input Filter sibling scopes (reverse=%t): %v", reverse, err)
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
		t.Fatalf("same Filter reused an identical backdrop snapshot across distinct sibling scopes: left=%#v right=%#v", left, right)
	}
	if left.A == 0 || right.A == 0 {
		t.Fatalf("dual-input sibling Filter unexpectedly produced transparent output: left alpha=%d right alpha=%d", left.A, right.A)
	}
}
