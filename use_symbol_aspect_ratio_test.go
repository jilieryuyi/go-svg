package svg2image

import (
	"image/color"
	"testing"
)

func TestUseSymbolPreserveAspectRatioMeetLetterboxes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<symbol id="icon" viewBox="0 0 2 2">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="1" y="1" width="8" height="4"/>
	</svg>`)

	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{3, 2}, {6, 4}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("symbol content pixel %v = %#v, want opaque red", point, got)
		}
	}

	for _, point := range [][2]int{{1, 2}, {2, 2}, {7, 2}, {8, 2}, {4, 0}, {4, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("letterbox or outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
