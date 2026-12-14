package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGFilterMorphologyDefaultsToErode(t *testing.T) {
	render := func(operator string) []byte {
		operatorAttribute := ""
		if operator != "" {
			operatorAttribute = ` operator="` + operator + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5" height="3">
			<defs>
				<filter id="morph" x="0" y="0" width="5" height="3" filterUnits="userSpaceOnUse">
					<feMorphology` + operatorAttribute + ` radius="1 1"/>
				</filter>
			</defs>
			<rect x="1" y="0" width="3" height="3" fill="#4080c0" filter="url(#morph)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 5, 3
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(operator=%q): %v", operator, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("erode")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feMorphology without operator must behave like operator=\"erode\"")
	}
}
