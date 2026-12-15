package svg2image

import "testing"

func TestSVGFilterDuplicateResultNameUsesClosestPrecedingPrimitive(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="lime" result="shared"/>
			<feComposite in="shared" in2="SourceGraphic" operator="in" result="earlier"/>
			<feFlood flood-color="blue" result="shared"/>
			<feComposite in="shared" in2="earlier" operator="arithmetic"
				k1="0" k2="1" k3="1" k4="0"/>
		</filter></defs>
		<rect width="3" height="3" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R < 8 || got.G < 240 || got.B < 240 || got.A < 240 {
		t.Fatalf("duplicate result lookup pixel = %#v, want opaque cyan from latest shared result (blue) plus earlier alias (green)", got)
	}
}
