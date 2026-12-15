package svg2image

import (
	"image/color"
	"testing"
)

// Reusing the same same-document fragment in sibling feImage primitives is
// acyclic. The first fragment render must release its active-reference entry
// before the second primitive resolves the same target.
func TestFeImageAllowsRepeatedAcyclicFragmentReferences(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<rect id="shared-fragment" x="0" y="0" width="4" height="4" fill="lime"/>
			<filter id="repeat-filter" x="0" y="0" width="8" height="4" filterUnits="userSpaceOnUse">
				<feImage href="#shared-fragment" x="0" y="0" width="4" height="4" result="left"/>
				<feImage href="#shared-fragment" x="4" y="0" width="4" height="4" result="right"/>
				<feMerge>
					<feMergeNode in="left"/>
					<feMergeNode in="right"/>
				</feMerge>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="none" filter="url(#repeat-filter)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	lime := color.NRGBA{G: 255, A: 255}
	for _, point := range [][2]int{{1, 1}, {6, 1}} {
		if got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA); got != lime {
			t.Errorf("repeated feImage fragment pixel at %v = %#v, want %#v", point, got, lime)
		}
	}
}
