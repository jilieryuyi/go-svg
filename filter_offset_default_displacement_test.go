package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGOffsetDefaultsToZeroDisplacement(t *testing.T) {
	render := func(offset string) []byte {
		offsetAttributes := ""
		if offset != "" {
			offsetAttributes = " " + offset
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
			<defs>
				<filter id="offset-default" x="0" y="0" width="6" height="4" filterUnits="userSpaceOnUse">
					<feOffset` + offsetAttributes + `/>
				</filter>
			</defs>
			<rect x="1" y="1" width="3" height="2" fill="#4080c0" filter="url(#offset-default)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 6, Height: 4})
		if err != nil {
			t.Fatalf("Render(offset=%q): %v", offset, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render(`dx="0" dy="0"`)
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feOffset without dx/dy must behave exactly like dx=0 and dy=0")
	}
}
