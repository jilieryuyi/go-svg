package svg2image

import "testing"

func TestSVGFilterCompositeThenBlendPreservesChainedNamedInputSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="1">
		<defs>
			<filter id="composite-blend-chain" filterUnits="userSpaceOnUse"
				x="0" y="0" width="7" height="1" primitiveUnits="userSpaceOnUse"
				color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="0" y="0" width="2" height="1" result="left"/>
				<feFlood flood-color="blue" x="5" y="0" width="2" height="1" result="right"/>
				<feComposite in="left" in2="right" operator="over" result="combined"/>
				<feBlend in="combined" in2="right" mode="screen"/>
			</filter>
		</defs>
		<rect width="7" height="1" fill="white" filter="url(#composite-blend-chain)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 7, Height: 1})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for x := 0; x < 7; x++ {
		got := img.RGBAAt(x, 0)
		switch {
		case x < 2:
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("left chained input at x=%d = %#v, want opaque red", x, got)
			}
		case x >= 5:
			if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
				t.Errorf("right chained input at x=%d = %#v, want opaque blue", x, got)
			}
		default:
			if got.A != 0 {
				t.Errorf("gap between named input subregions at x=%d = %#v, want transparent", x, got)
			}
		}
	}
}
