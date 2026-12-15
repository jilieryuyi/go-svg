package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFilterNeedsSourceGraphicForOmittedFirstFeMergeNode(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode"},
		}},
	}}
	if !filterNeedsSourceGraphic(filter) {
		t.Fatal("filterNeedsSourceGraphic() = false, want true for omitted first-primitive feMergeNode input")
	}
}

func TestFilterDoesNotNeedSourceGraphicForBackdropOnlyFirstFeMerge(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feMerge", children: []*svgNode{
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundAlpha"}},
			{name: "feMergeNode", attrs: map[string]string{"in": "BackgroundImage"}},
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("filterNeedsSourceGraphic() = true, want false when first feMerge consumes only backdrop inputs")
	}
}

func TestFeMergeOmittedFirstNodeUsesSourceGraphicAlongsideBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="merge-default-source">
				<feMerge>
					<feMergeNode in="BackgroundAlpha"/>
					<feMergeNode/>
				</feMerge>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#merge-default-source)"/>
		</g>
	</svg>`
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feMerge with omitted first-primitive input: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("merged pixel = %#v, want opaque blue SourceGraphic painted after BackgroundAlpha", got)
	}
}
