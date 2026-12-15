package svg2image

import "testing"

func TestSVGFilterNamedResultPropagatesDefaultPrimitiveSubregion(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="2">
		<defs>
			<filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="5" height="2" primitiveUnits="userSpaceOnUse">
				<feFlood flood-color="red" x="2" y="0" width="1" height="2" result="narrow"/>
				<feColorMatrix in="narrow" type="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 1 0"/>
			</filter>
		</defs>
		<rect width="5" height="2" fill="white" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 5, Height: 2})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			got := img.RGBAAt(x, y)
			if x == 2 {
				if got.R < 240 || got.G > 8 || got.B > 8 || got.A < 240 {
					t.Errorf("named-result pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside inherited primitive subregion (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}
