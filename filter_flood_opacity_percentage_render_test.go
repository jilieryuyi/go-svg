package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFeFloodOpacityAcceptsPercentage(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="50%"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render percentage flood-opacity: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 250 || got.G > 5 || got.B > 5 || got.A < 126 || got.A > 129 {
		t.Fatalf("center pixel = %#v, want red with 50%% alpha", got)
	}
}

func TestSVGFeFloodInlineStyleOverridesPercentagePresentationAttribute(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" flood-opacity="100%" style="flood-color: blue; flood-opacity: 25%"/>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render inline flood style: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.B < 250 || got.R > 5 || got.G > 5 || got.A < 63 || got.A > 65 {
		t.Fatalf("center pixel = %#v, want blue with 25%% alpha from inline style", got)
	}
}
