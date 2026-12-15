package svg2image

import (
	"image/color"
	"testing"
)

func TestUseInstancesKeepSharedObjectBoundingBoxMaskIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="shared-mask" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<rect id="masked-shape" width="10" height="10" fill="red" mask="url(#shared-mask)"/>
		</defs>
		<use href="#masked-shape" x="2" y="3"/>
		<use href="#masked-shape" x="22" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{4, 7}, {24, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("visible use instance pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{9, 7}, {29, 7}, {17, 7}, {37, 7}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("masked/outside use instance pixel %v = %#v, want transparent", point, got)
		}
	}
}
