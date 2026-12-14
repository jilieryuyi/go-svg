package svg2image

import (
	"image/color"
	"testing"
)

func TestPatternTransformComposesWithTransformedMarkerPlacement(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
		<defs>
			<pattern id="stripe" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="2"
				patternTransform="translate(1 0)">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="2"
				viewBox="0 0 4 2" preserveAspectRatio="none" refX="0" refY="0" orient="0">
				<rect x="0" y="0" width="4" height="2" fill="url(#stripe)"/>
			</marker>
		</defs>
		<path d="M2 3 L3 3" transform="translate(1 0)" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 6
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := func(x int) bool {
		got := color.NRGBAModel.Convert(img.At(x, 3)).(color.NRGBA)
		return got.R > 200 && got.G < 30 && got.B < 30 && got.A > 240
	}
	if red(4) {
		t.Fatal("Pattern stripe unexpectedly remained at its untransformed marker-local x coordinate")
	}
	if !red(5) {
		t.Fatal("Pattern stripe did not compose with the transformed marker placement")
	}
}
