package svg2image

import (
	"image/color"
	"testing"
)

func TestSharedFilterKeepsNestedUseSourceGraphicsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="12" viewBox="0 0 24 12">
		<defs>
			<filter id="shared-offset" filterUnits="userSpaceOnUse" x="0" y="0" width="24" height="12">
				<feOffset dx="2" dy="0"/>
			</filter>
			<g id="filtered-shape">
				<rect width="4" height="4" filter="url(#shared-offset)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="2" y="3" fill="red"/>
		<use href="#nested-instance" x="12" y="3" fill="blue"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, tc := range []struct {
		point [2]int
		want  color.NRGBA
	}{
		{[2]int{4, 4}, color.NRGBA{R: 255, A: 255}},
		{[2]int{14, 4}, color.NRGBA{B: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B || got.A < 240 {
			t.Errorf("filtered instance pixel %v = %#v, want %#v with opaque alpha", tc.point, got, tc.want)
		}
	}

	for _, point := range [][2]int{{2, 4}, {12, 4}, {8, 4}, {20, 4}, {4, 9}, {14, 9}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("unfiltered source/gap/outside pixel %v = %#v, want transparent", point, got)
		}
	}
}
