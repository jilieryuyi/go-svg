package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSVGFeMergeFractionalNegativePrimitiveRegionIntersectsFilterClip(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="7">
		<defs>
			<filter id="fractional-negative-merge" filterUnits="userSpaceOnUse"
				x="0.5" y="0.5" width="3" height="3" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" result="red-layer"/>
				<feMerge x="-0.75" y="1.25" width="3.5" height="2.5">
					<feMergeNode in="red-layer"/>
				</feMerge>
			</filter>
		</defs>
		<rect width="8" height="7" fill="black" filter="url(#fractional-negative-merge)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 7))
	_, _, err := renderDocument(strings.NewReader(source), dst)
	if err != nil {
		t.Fatalf("render feMerge with fractional negative primitive region: %v", err)
	}

	visible := false
	for y := 0; y < 7; y++ {
		for x := 0; x < 8; x++ {
			got := dst.RGBAAt(x, y)
			// Primitive [-0.75, 2.75)×[1.25, 3.75) intersects
			// filter [0.5, 3.5)×[0.5, 3.5). Raster bounds are
			// conservatively x=[0,3), y=[1,4).
			inside := x >= 0 && x < 3 && y >= 1 && y < 4
			if inside && got.A != 0 {
				visible = true
				if got.R < 240 || got.G > 15 || got.B > 15 {
					t.Errorf("pixel inside clipped feMerge region at (%d,%d) = %#v, want red", x, y, got)
				}
			}
			if !inside && got.A != 0 {
				t.Errorf("pixel outside clipped feMerge region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if !visible {
		t.Fatal("expected visible feMerge output within fractional primitive/filter intersection")
	}
}
