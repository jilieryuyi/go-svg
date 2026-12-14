package svg2image

import (
	"image"
	"strings"
	"testing"
)

// A contextual Pattern sampled after a nested new viewport exits must see
// the completed contribution published to the ancestor Background frame.
// The same Pattern definition and target geometry are used in both renders;
// only the nested viewport's contribution changes.
func TestPatternAfterNestedViewportExitUsesRestoredOuterBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="outer-context-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.5"/>
				<svg x="0" y="0" width="2" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="2" height="2" fill="` + nestedColor + `" opacity="0.75"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#outer-context-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render outer-scope Pattern after nested viewport (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")

	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, want := redNested.RGBAAt(x, y), blueNested.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with its backdrop color: red=%#v blue=%#v", x, y, got, want)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("outer-scope Pattern Filter did not observe the nested viewport's completed BackgroundImage contribution")
	}
}

 
// Reversing non-overlapping nested viewport traversal must not change the
// outer Pattern's contextual result. Each viewport publishes a different
// contribution, but the final outer snapshot is determined by the completed
// backdrop rather than by a stale per-sibling Pattern cache entry.
func TestOuterPatternSnapshotIsStableAcrossNestedViewportSiblingOrder(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<svg x="0" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.65"/>
		</svg>`
		right := `<svg x="2" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="2" y="0" width="2" height="2" fill="blue" opacity="0.8"/>
		</svg>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-sibling-backdrop">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="sibling-order-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-sibling-backdrop)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.4"/>
				` + left + right + `
				<rect x="0" y="0" width="4" height="2" fill="url(#sibling-order-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport sibling order (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	forward := render(t, false)
	reversed := render(t, true)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got, want := forward.RGBAAt(x, y), reversed.RGBAAt(x, y)
			if got != want {
				t.Errorf("pixel (%d,%d) depends on nested viewport sibling order: forward=%#v reversed=%#v", x, y, got, want)
			}
			if got.A == 0 {
				t.Errorf("outer Pattern output at (%d,%d) is unexpectedly transparent", x, y)
			}
		}
	}
}


// Paint the same Pattern target before and after a nested viewport publishes
// its contribution. The target bounds and transform are identical, so the
// only cache-key input expected to change is the ancestor Background generation.
func TestOuterPatternRebuildsContextTileAfterNestedViewportContribution(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-changing-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="changing-outer-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-changing-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.25"/>
				<rect x="0" y="0" width="4" height="2" fill="url(#changing-outer-pattern)"/>
				<svg x="0" y="0" width="4" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="4" height="2" fill="` + nestedColor + `" opacity="0.6"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#changing-outer-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render repeated outer Pattern samples around nested contribution (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("second same-geometry Pattern sample did not observe the nested viewport's updated ancestor Background snapshot")
	}
}
