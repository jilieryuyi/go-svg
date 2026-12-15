package svg2image

import (
	"bytes"
	"testing"
)

func TestSVGSingleInputMissingAndForwardReferencesMatchOmittedInput(t *testing.T) {
	inputs := []struct {
		name string
		in   string
	}{
		{name: "omitted", in: ""},
		{name: "unresolved", in: `in="not-defined"`},
		{name: "forward reference", in: `in="defined-later"`},
	}
	var baseline []byte
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			primitive := "<feOffset " + tc.in + ` dx="0" dy="0" result="snapshot"/>`
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" result="base"/>` + primitive + `
					<feFlood flood-color="red" result="defined-later"/>
					<feOffset in="snapshot" dx="0" dy="0"/>
				</filter></defs>
				<rect width="4" height="4" fill="white" filter="url(#f)"/>
			</svg>`)
			img, err := Render(source, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatalf("Render(): %v", err)
			}
			got := img.Pix
			if baseline == nil {
				baseline = append([]byte(nil), got...)
				return
			}
			if !bytes.Equal(got, baseline) {
				t.Fatalf("rendered pixels differ from omitted-input baseline")
			}
		})
	}
}
