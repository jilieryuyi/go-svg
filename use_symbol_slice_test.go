package svg2image

import (
	"image/color"
	"testing"
)

func TestUseSymbolSliceClipsToViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<symbol id="wide" viewBox="0 0 4 2" preserveAspectRatio="xMidYMid slice">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
				<rect x="1" y="0" width="2" height="2" fill="green"/>
				<rect x="3" y="0" width="1" height="2" fill="blue"/>
			</symbol>
		</defs>
		<use href="#wide" x="2" y="1" width="2" height="2"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// A square viewport displays the center of the 2:1 viewBox when using
	// xMidYMid slice, so only the central green region should remain visible.
	for _, point := range [][2]int{{2, 1}, {3, 1}, {2, 2}, {3, 2}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.G < 100 || got.R > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("slice center pixel %v = %#v, want opaque green", point, got)
		}
	}
	for _, point := range [][2]int{{1, 1}, {4, 1}, {2, 0}, {2, 3}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("slice overflow pixel %v = %#v, want transparent outside use viewport", point, got)
		}
	}
}
