package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

func TestPatternCSSInlineTransformAcceptsImportant(t *testing.T) {
	render := func(priority string) []color.NRGBA {
		t.Helper()
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs>
				<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2"
					patternTransform="translate(0 0)" style="transform:translate(1px, 0px) PRIORITY">
					<rect width="1" height="2" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="4" fill="url(#p)"/>
		</svg>`)
		src = []byte(strings.ReplaceAll(string(src), "PRIORITY", priority))
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 4
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(priority=%q) error = %v", priority, err)
		}
		pixels := make([]color.NRGBA, 0, 8*4)
		for y := 0; y < 4; y++ {
			for x := 0; x < 8; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	want := render("")
	for _, priority := range []string{"!important", "! IMPORTANT", "!  ImPoRtAnT  "} {
		got := render(priority)
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("pixel %d differs with priority %q: got %#v, want %#v", i, priority, got[i], want[i])
			}
		}
	}
}
