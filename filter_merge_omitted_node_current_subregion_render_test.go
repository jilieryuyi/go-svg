package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeMergeOmittedNodeInputUsesPreviousResultInsideSubregion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="white" filter="url(#merge-current)"/>
		</g>
		<defs>
			<filter id="merge-current" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" flood-opacity="0.5" result="blue-layer"/>
				<feMerge x="2" y="1" width="2" height="2">
					<feMergeNode/>
					<feMergeNode in="BackgroundAlpha"/>
				</feMerge>
			</filter>
		</defs>
	</svg>`

	img := image.NewRGBA(image.Rect(0, 0, 6, 4))
	_, _, err := renderDocument(strings.NewReader(source), img)
	if err != nil {
		t.Fatalf("Render feMerge with omitted node input: %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 2 && x < 4 && y >= 1 && y < 3
			if !inside {
				if got.A < 126 || got.A > 130 || got.R <= got.G || got.R <= got.B {
					t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
				}
				continue
			}
			if got.A < 188 || got.A > 194 || got.B <= got.R || got.B <= got.G {
				t.Errorf("feMerge pixel (%d,%d) = %#v, want previous blue result composited with BackgroundAlpha", x, y, got)
			}
		}
	}
}
