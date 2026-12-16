package svg2image

import (
	"image/color"
	"testing"
)

func TestFilterReferenceUsesSharedCSSURLTokenizer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4">
				<feFlood flood-color="red"/>
			</filter>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="blue" filter="URL( '#f' )"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(3, 2)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("filtered pixel = %#v, want visible red flood output", got)
	}
}
