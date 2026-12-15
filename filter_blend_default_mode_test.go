package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGBlendDefaultsToNormalMode(t *testing.T) {
	render := func(mode string) []byte {
		modeAttribute := ""
		if mode != "" {
			modeAttribute = ` mode="` + mode + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="blend-default" x="0" y="0" width="4" height="2" filterUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="#e04020" result="bottom"/>
					<feFlood flood-color="#2040e0" result="top"/>
					<feBlend in="bottom" in2="top"` + modeAttribute + `/>
				</filter>
			</defs>
			<rect width="4" height="2" fill="white" filter="url(#blend-default)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 4, Height: 2})
		if err != nil {
			t.Fatalf("Render(mode=%q): %v", mode, err)
		}
		return append([]byte(nil), img.Pix...)
	}

	implicit := render("")
	explicit := render("normal")
	if !bytes.Equal(implicit, explicit) {
		t.Fatal("feBlend without mode must behave exactly like mode=\"normal\"")
	}
}
