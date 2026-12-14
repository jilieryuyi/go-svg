package svg2image

import (
	"image/color"
	"testing"
)

func TestUseSymbolPreserveAspectRatioMaxAlignmentWithViewBoxOrigin(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<symbol id="icon" viewBox="10 20 2 2" preserveAspectRatio="xMaxYMax">
				<rect x="10" y="20" width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="2" y="1" width="8" height="4"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(9, 4)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("max-aligned symbol pixel = %#v, want opaque red", got)
	}

	for _, point := range [][2]int{{5, 4}, {6, 0}, {11, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent", point, got)
		}
	}
}
