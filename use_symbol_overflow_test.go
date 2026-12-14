package svg2image

import (
	"image/color"
	"testing"
)

func TestUseSymbolViewportOverflowClipping(t *testing.T) {
	tests := []struct {
		name       string
		overflow   string
		wantOutside bool
	}{
		{name: "default clips to symbol viewport"},
		{name: "visible allows overflow", overflow: ` overflow="visible"`, wantOutside: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="2" viewBox="0 0 6 2">
				<defs>
					<symbol id="icon" viewBox="0 0 2 2"` + tt.overflow + `>
						<rect x="-1" y="0" width="4" height="2" fill="red"/>
					</symbol>
				</defs>
				<use href="#icon" x="2" y="0" width="2" height="2"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 6, 2
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			inside := color.NRGBAModel.Convert(img.At(2, 1)).(color.NRGBA)
			if inside.R < 200 || inside.G > 30 || inside.B > 30 || inside.A < 240 {
				t.Fatalf("inside symbol viewport = %#v, want opaque red", inside)
			}

			outside := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
			if tt.wantOutside {
				if outside.R < 200 || outside.G > 30 || outside.B > 30 || outside.A < 240 {
					t.Errorf("overflow-visible pixel = %#v, want opaque red", outside)
				}
			} else if outside.A != 0 {
				t.Errorf("default-overflow pixel = %#v, want transparent outside viewport", outside)
			}
		})
	}
}
