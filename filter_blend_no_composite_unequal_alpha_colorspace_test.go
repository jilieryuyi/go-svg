package svg2image

import (
	"fmt"
	"testing"
)

func TestSVGBlendNoCompositeUnequalAlphaAcrossFilterColorSpaces(t *testing.T) {
	render := func(colorSpace string) [3][4]uint8 {
		t.Helper()
		source := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="3" primitiveUnits="userSpaceOnUse" color-interpolation-filters="%s">
				<feFlood flood-color="#80C040" flood-opacity="0.25" x="1" y="1" width="2" height="1" result="source"/>
				<feFlood flood-color="#C080E0" flood-opacity="0.75" x="2" y="1" width="2" height="1" result="backdrop"/>
				<feBlend in="source" in2="backdrop" mode="multiply" no-composite="no-composite"/>
			</filter>
		</defs>
		<rect width="5" height="3" fill="white" filter="url(#f)"/>
	</svg>`, colorSpace)
		img, err := Render([]byte(source), Options{Width: 5, Height: 3})
		if err != nil {
			t.Fatalf("Render(%s) error = %v", colorSpace, err)
		}
		pixels := [3][4]uint8{}
		for i, x := range []int{1, 2, 3} {
			got := img.RGBAAt(x, 1)
			pixels[i] = [4]uint8{got.R, got.G, got.B, got.A}
		}
		return pixels
	}

	srgb := render("sRGB")
	linear := render("linearRGB")
	for name, pixels := range map[string][3][4]uint8{"sRGB": srgb, "linearRGB": linear} {
		if got := pixels[0][3]; got < 63 || got > 65 {
			t.Errorf("%s source-only alpha = %d, want approximately 64", name, got)
		}
		if got := pixels[1][3]; got < 63 || got > 65 {
			t.Errorf("%s overlap alpha = %d, want source alpha approximately 64 (no-composite)", name, got)
		}
		if pixels[2][3] != 0 {
			t.Errorf("%s backdrop-only pixel = %v, want transparent output", name, pixels[2])
		}
		for _, index := range []int{0, 1} {
			pixel := pixels[index]
			if pixel[0] > pixel[3] || pixel[1] > pixel[3] || pixel[2] > pixel[3] {
				t.Errorf("%s pixel %d is not premultiplied: %v", name, index, pixel)
			}
		}
	}
	if srgb[1] == linear[1] {
		t.Errorf("overlap pixel is identical in sRGB and linearRGB: %v", srgb[1])
	}
}
