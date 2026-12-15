package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedUseInstancesKeepDistinctFilterOffsetsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="16" viewBox="0 0 40 16">
		<defs>
			<mask id="left-half" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
			<clipPath id="left-clip" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
			<filter id="shift-right" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="2" dy="0"/>
			</filter>
			<filter id="shift-left" filterUnits="userSpaceOnUse" x="0" y="0" width="40" height="16">
				<feOffset dx="-2" dy="0"/>
			</filter>
			<rect id="right-shape" width="10" height="10" fill="red"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#shift-right)"/>
			<rect id="left-shape" width="10" height="10" fill="blue"
				mask="url(#left-half)" clip-path="url(#left-clip)" filter="url(#shift-left)"/>
			<g id="right-wrapper"><use href="#right-shape"/></g>
			<g id="left-wrapper"><use href="#left-shape"/></g>
		</defs>
		<use href="#right-wrapper" x="2" y="3"/>
		<use href="#left-wrapper" x="22" y="3"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 16
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, tc := range []struct {
		point [2]int
		want  color.NRGBA
	}{
		{[2]int{5, 7}, color.NRGBA{R: 255, A: 255}},
		{[2]int{23, 7}, color.NRGBA{B: 255, A: 255}},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B || got.A < 240 {
			t.Errorf("instance pixel %v = %#v, want color %#v with opaque alpha", tc.point, got, tc.want)
		}
	}

	for _, point := range [][2]int{{3, 7}, {9, 7}, {21, 7}, {29, 7}, {16, 7}, {5, 13}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("unshifted/masked/clipped/gap pixel %v = %#v, want transparent", point, got)
		}
	}
}
