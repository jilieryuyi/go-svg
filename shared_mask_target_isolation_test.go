package svg2image

import (
	"image/color"
	"testing"
)

func TestSharedObjectBoundingBoxMaskUsesEachTargetBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">
		<defs>
			<mask id="shared" mask-type="alpha" maskContentUnits="objectBoundingBox">
				<rect width="0.5" height="1" fill="white"/>
			</mask>
		</defs>
		<rect x="0" y="2" width="10" height="12" fill="red" mask="url(#shared)"/>
		<rect x="20" y="2" width="16" height="12" fill="blue" mask="url(#shared)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 20
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	cases := []struct {
		name  string
		point [2]int
		want  string
	}{
		{name: "small target interior", point: [2]int{2, 8}, want: "red"},
		{name: "small target masked half", point: [2]int{7, 8}, want: "transparent"},
		{name: "large target interior", point: [2]int{23, 8}, want: "blue"},
		{name: "large target masked half", point: [2]int{31, 8}, want: "transparent"},
		{name: "gap between targets", point: [2]int{15, 8}, want: "transparent"},
	}
	for _, tc := range cases {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 200 || got.A < 200 {
				t.Errorf("%s at %v should be red: %#v", tc.name, tc.point, got)
			}
		case "blue":
			if got.B < 200 || got.A < 200 {
				t.Errorf("%s at %v should be blue: %#v", tc.name, tc.point, got)
			}
		case "transparent":
			if got.A != 0 {
				t.Errorf("%s at %v should be transparent: %#v", tc.name, tc.point, got)
			}
		}
	}
}
