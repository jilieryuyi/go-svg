package svg2image

import (
	"image/color"
	"testing"
)

func TestOverlappingNestedUseInstancesKeepSharedFilterSourceAlphaLocal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<filter id="shared-alpha-dilate" filterUnits="userSpaceOnUse" x="0" y="0" width="12" height="8">
				<feMorphology in="SourceAlpha" operator="dilate" radius="1 0"/>
			</filter>
			<g id="filtered-shape">
				<rect width="1" height="2" filter="url(#shared-alpha-dilate)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="4" y="3" fill="red" opacity="0.5"/>
		<use href="#nested-instance" x="4" y="3" fill="blue" opacity="0.5"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// SourceAlpha is a black alpha-only image: source RGB must not leak into
	// the dilated result, even when differently colored instances overlap.
	got := color.NRGBAModel.Convert(img.At(4, 3)).(color.NRGBA)
	if got.A < 185 || got.A > 198 || got.R > 8 || got.G > 8 || got.B > 8 {
		t.Fatalf("overlap SourceAlpha pixel = %#v, want black with ~191 alpha", got)
	}
	for _, point := range [][2]int{{2, 3}, {3, 3}, {5, 3}, {6, 3}, {4, 6}, {10, 3}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("SourceAlpha dilation outside expected region at %v = %#v, want transparent", point, pixel)
		}
	}
}
