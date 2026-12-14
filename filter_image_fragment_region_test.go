package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterFeImageFragmentClipsToPrimitiveRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<rect id="source" x="0" y="0" width="8" height="8" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="8" primitiveUnits="userSpaceOnUse">
				<feImage href="#source" x="0" y="0" width="2" height="2" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="8" height="8" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if got := color.RGBAModel.Convert(img.At(1, 1)).(color.RGBA); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("pixel inside feImage primitive region = %#v, want opaque red", got)
	}
	if got := color.RGBAModel.Convert(img.At(5, 5)).(color.RGBA); got.A != 0 {
		t.Fatalf("pixel outside feImage primitive region = %#v, want transparent", got)
	}
}
