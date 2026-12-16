package svg2image

import "testing"

func TestNestedUseContextFillAndContextStrokeUseNearestInstance(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<g id="leaf"><rect x="0" y="0" width="4" height="4" fill="context-fill" stroke="context-stroke" stroke-width="1"/></g>
			<g id="branch"><use href="#leaf" x="1"/></g>
		</defs>
		<use href="#branch" x="1" y="1" fill="red" stroke="blue"/>
		<use href="#branch" x="9" y="1" fill="lime" stroke="purple"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		point [2]int
		fill string
	}{
		{point: [2]int{3, 2}, fill: "red"},
		{point: [2]int{11, 2}, fill: "lime"},
	} {
		got := img.RGBAAt(tc.point[0], tc.point[1])
		switch tc.fill {
		case "red":
			if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
				t.Errorf("nested use context-fill at %v = %#v, want opaque red", tc.point, got)
			}
		case "lime":
			if got.G < 240 || got.R > 10 || got.B > 10 || got.A < 240 {
				t.Errorf("nested use context-fill at %v = %#v, want opaque lime", tc.point, got)
			}
		}
	}
	for _, tc := range []struct {
		point [2]int
		want string
	}{
		{point: [2]int{3, 1}, want: "blue"},
		{point: [2]int{11, 1}, want: "purple"},
	} {
		got := img.RGBAAt(tc.point[0], tc.point[1])
		if got.A < 240 {
			t.Errorf("nested use context-stroke at %v = %#v, want opaque %s stroke", tc.point, got, tc.want)
		}
		if tc.want == "blue" && (got.B < 200 || got.R > 30 || got.G > 30) {
			t.Errorf("nested use context-stroke at %v = %#v, want blue", tc.point, got)
		}
		if tc.want == "purple" && (got.R < 100 || got.B < 100) {
			t.Errorf("nested use context-stroke at %v = %#v, want purple", tc.point, got)
		}
	}
}
