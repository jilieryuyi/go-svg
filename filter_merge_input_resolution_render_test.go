package svg2image

import "testing"

func TestSVGFilterFeMergeUnresolvedAndForwardInputsFallBackToCurrent(t *testing.T) {
	tests := []struct {
		name string
		filter string
		want [3]uint8
	}{
		{
			name: "unresolved first merge input falls back to source graphic",
			filter: `<feMerge><feMergeNode in="not-produced"/></feMerge>`,
			want: [3]uint8{255, 0, 0},
		},
		{
			name: "forward reference falls back to previous primitive result",
			filter: `<feFlood flood-color="lime"/><feMerge result="merge-result"><feMergeNode in="defined-later"/></feMerge><feFlood flood-color="blue" result="defined-later"/><feMerge><feMergeNode in="merge-result"/></feMerge>`,
			want: [3]uint8{0, 255, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
				<defs><filter id="f" color-interpolation-filters="sRGB">` + tt.filter + `</filter></defs>
				<rect width="3" height="3" fill="red" filter="url(#f)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 3, Height: 3})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := img.RGBAAt(1, 1)
			if got.R != tt.want[0] || got.G != tt.want[1] || got.B != tt.want[2] || got.A != 255 {
				t.Fatalf("center pixel = %#v, want opaque RGB %v", got, tt.want)
			}
		})
	}
}

func TestSVGFilterFeMergeUsesClosestPrecedingDuplicateResult(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" result="layer"/>
			<feFlood flood-color="blue" result="layer"/>
			<feMerge><feMergeNode in="layer"/></feMerge>
		</filter></defs>
		<rect width="3" height="3" fill="lime" filter="url(#f)"/>
	</svg>`
	img, err := Render([]byte(source), Options{Width: 3, Height: 3})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := img.RGBAAt(1, 1)
	if got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
		t.Fatalf("center pixel = %#v, want opaque blue from closest preceding result", got)
	}
}
