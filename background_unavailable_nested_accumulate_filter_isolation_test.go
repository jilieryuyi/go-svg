package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestUnavailableNestedNewScopeBlocksAncestorBackdropThroughAccumulate(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="read-both-backdrop-inputs">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<g enable-background="accumulate">
					<rect width="3" height="1" fill="lime" filter="url(#read-both-backdrop-inputs)"/>
				</g>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render unavailable nested new/accumulate backdrop fixture: %v", err)
	}
	for x := 0; x < 3; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want unchanged outer red %#v; accumulate must not bypass the unavailable nearest new scope", x, got, want)
		}
	}
}

func TestUnavailableNestedNewScopeRemainsNearestAcrossAccumulateFrames(t *testing.T) {
	outer := &backgroundContext{mode: enableBackgroundNew, available: true}
	inner := &backgroundContext{parent: outer, mode: enableBackgroundNew, available: false}
	accumulate := &backgroundContext{parent: inner, mode: enableBackgroundAccumulate, available: true}
	budget := &temporarySurfaceBudget{background: accumulate}
	if got := activeBackgroundFrame(budget); got != nil {
		t.Fatalf("activeBackgroundFrame() = %p, want nil for unavailable nearest new scope", got)
	}
	if got := nearestBackgroundNewFrame(budget); got != inner {
		t.Fatalf("nearestBackgroundNewFrame() = %p, want unavailable inner scope %p", got, inner)
	}
}
