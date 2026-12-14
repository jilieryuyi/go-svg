package svg2image

import "testing"

func TestSVGFilterObjectBoundingBoxPartialDefaultsRenderWithTargetTransform(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">
		<defs>
			<filter id="object-box-partial-region" filterUnits="userSpaceOnUse" x="-10" y="-10" width="30" height="30" primitiveUnits="objectBoundingBox" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="0" width="1" height="1" result="small"/>
				<feOffset in="small" dx="0" dy="0" x="50%"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="4" height="2" transform="scale(2 3)" fill="white" filter="url(#object-box-partial-region)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 12, Height: 12})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			got := img.RGBAAt(x, y)
			if x >= 6 && x < 10 && y >= 3 && y < 9 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("pixel at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside objectBoundingBox partial region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
