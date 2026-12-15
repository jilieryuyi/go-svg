package svg2image

import (
	"image/color"
	"testing"
)

func TestOverlappingNestedUseInstancesKeepSharedFilterSourceGraphicLocal(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<filter id="shared-offset" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="12">
				<feOffset dx="2" dy="0"/>
			</filter>
			<g id="filtered-shape">
				<rect width="6" height="6" filter="url(#shared-offset)"/>
			</g>
			<g id="nested-instance"><use href="#filtered-shape"/></g>
		</defs>
		<use href="#nested-instance" x="2" y="2" fill="red" opacity="0.5"/>
		<use href="#nested-instance" x="2" y="2" fill="blue" opacity="0.5"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	// Two independent 50%-opaque filtered instances overlap. The second
	// (blue) is composited over the first (red), giving alpha 0.75 and a
	// premultiplied red:blue contribution ratio of 1:2.
	got := color.NRGBAModel.Convert(img.At(5, 4)).(color.NRGBA)
	if got.A < 185 || got.A > 198 || got.R < 75 || got.R > 95 ||
		got.G > 20 || got.B < 155 || got.B > 180 {
		t.Fatalf("overlap pixel = %#v, want source-over red/blue blend near (85,0,170,191)", got)
	}

	// Both instances are shifted by the Filter; no source pixels may remain
	// at their unfiltered positions or escape the target geometry.
	for _, point := range [][2]int{{2, 4}, {3, 4}, {10, 4}, {5, 9}, {14, 4}} {
		pixel := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if pixel.A != 0 {
			t.Errorf("unfiltered/outside pixel %v = %#v, want transparent", point, pixel)
		}
	}
}
