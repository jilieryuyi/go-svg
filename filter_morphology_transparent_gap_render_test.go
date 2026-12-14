package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterMorphologyErodeUsesTransparentAlphaInGap(t *testing.T) {
	img := renderMorphologyTransparentGap(t, "erode")
	for x := 0; x < 5; x++ {
		wantAlpha := uint8(0)
		if x == 0 || x == 4 { wantAlpha = 255 }
		if got := img.RGBAAt(x, 0); got.A != wantAlpha {
			t.Errorf("erode pixel at (%d,0) = %#v, want alpha %d", x, got, wantAlpha)
		}
	}
}

func TestSVGFilterMorphologyDilateFillsTransparentGap(t *testing.T) {
	img := renderMorphologyTransparentGap(t, "dilate")
	for x := 0; x < 5; x++ {
		if got := img.RGBAAt(x, 0); got.A != 255 {
			t.Errorf("dilate pixel at (%d,0) = %#v, want opaque after the one-pixel gap is filled", x, got)
		}
	}
}

func renderMorphologyTransparentGap(t *testing.T, operator string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="1">
		<defs>
			<filter id="morph" x="0" y="0" width="5" height="1" filterUnits="userSpaceOnUse">
				<feMorphology operator="` + operator + `" radius="1 0"/>
			</filter>
		</defs>
		<g filter="url(#morph)">
			<rect x="0" y="0" width="2" height="1" fill="red"/>
			<rect x="3" y="0" width="2" height="1" fill="red"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 5, 1
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}
