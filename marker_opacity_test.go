package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerOpacityCompositesOverlappingChildrenOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<marker id="layered" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				refX="0" refY="0" orient="0" opacity="0.5">
				<rect x="0" y="0" width="4" height="4" fill="red"/>
				<rect x="1" y="0" width="3" height="4" fill="blue"/>
			</marker>
		</defs>
		<path d="M2 4 L3 4" fill="none" stroke="black" marker-end="url(#layered)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	overlap := color.NRGBAModel.Convert(img.At(4, 4)).(color.NRGBA)
	single := color.NRGBAModel.Convert(img.At(6, 4)).(color.NRGBA)
	for name, got := range map[string]color.NRGBA{"overlap": overlap, "single child": single} {
		if got.A < 120 || got.A > 136 {
			t.Errorf("%s alpha = %d, want about 128 (marker opacity applied once)", name, got.A)
		}
	}
	if overlap.B < 200 || overlap.R > 30 {
		t.Errorf("overlapping marker child should remain blue: %#v", overlap)
	}
}
