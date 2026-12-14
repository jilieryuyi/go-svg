package svg2image

import (
	"image/color"
	"strings"
	"testing"
)

func TestPatternCSSInlineTransformNoneImportantOverridesPresentationAttribute(t *testing.T) {
	render := func(style string) []color.NRGBA {
		t.Helper()
		svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
			<defs>
				<pattern id="p" patternUnits="userSpaceOnUse" width="2" height="2"
					patternTransform="translate(1 0)" style="STYLE">
					<rect width="1" height="2" fill="red"/>
				</pattern>
			</defs>
			<rect width="8" height="4" fill="url(#p)"/>
		</svg>`)
		svg = []byte(strings.ReplaceAll(string(svg), "STYLE", style))
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 4
		img, err := Render(svg, opts)
		if err != nil {
			t.Fatalf("Render(style=%q) error = %v", style, err)
		}
		pixels := make([]color.NRGBA, 0, 8*4)
		for y := 0; y < 4; y++ {
			for x := 0; x < 8; x++ {
				pixels = append(pixels, color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA))
			}
		}
		return pixels
	}

	want := render("transform:none")
	got := render("transform:none ! IMPORTANT")
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pixel %d differs with important transform:none: got %#v, want %#v", i, got[i], want[i])
		}
	}
}
