package svg2image

import (
	"image/color"
	"testing"
)

func TestSVGFilterFeImageRendersInternalFragment(t *testing.T) {
	for _, tc := range []struct {
		name string
		href string
	}{
		{name: "href", href: "href"},
		{name: "xlink href", href: "xlink:href"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<rect id="source" x="1" y="1" width="3" height="3" fill="#ff0000"/>
					<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
						<feImage ` + tc.href + `="#source" x="0" y="0" width="10" height="10" preserveAspectRatio="none"/>
					</filter>
				</defs>
				<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
			</svg>`

			img, err := Render([]byte(source), Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			if got := color.RGBAModel.Convert(img.At(2, 2)).(color.RGBA); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("referenced fragment center pixel = %#v, want opaque red", got)
			}
			if got := color.RGBAModel.Convert(img.At(8, 8)).(color.RGBA); got.A != 0 {
				t.Fatalf("pixel outside referenced fragment = %#v, want transparent filter output", got)
			}
		})
	}
}


func TestSVGFilterFeImageFragmentMapsIntoViewport(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<defs>
			<rect id="source" x="0" y="0" width="10" height="10" fill="#ff0000"/>
			<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
				<feImage href="#source" x="2" y="2" width="4" height="4" preserveAspectRatio="none"/>
			</filter>
		</defs>
		<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 10, Height: 10})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{2, 2}, {5, 5}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("mapped viewport pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{1, 2}, {6, 2}, {2, 6}} {
		got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
		if got.A != 0 {
			t.Errorf("pixel outside feImage viewport %v = %#v, want transparent", point, got)
		}
	}
}


func TestSVGFilterFeImageFragmentPreserveAspectRatio(t *testing.T) {
	for _, tc := range []struct {
		name, preserve string
		redPoints      [][2]int
		clearPoints    [][2]int
	}{
		{
			name: "default meet",
			redPoints: [][2]int{{3, 3}, {3, 4}},
			clearPoints: [][2]int{{2, 3}, {5, 3}, {3, 2}},
		},
		{
			name: "slice",
			preserve: "xMidYMid slice",
			redPoints: [][2]int{{2, 3}, {5, 4}},
			clearPoints: [][2]int{{1, 3}, {6, 3}, {3, 2}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			preserve := ""
			if tc.preserve != "" {
				preserve = ` preserveAspectRatio="` + tc.preserve + `"`
				}
			source := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<rect id="source" x="0" y="0" width="10" height="10" fill="#ff0000"/>
					<filter id="imageFilter" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="10">
						<feImage href="#source" x="2" y="3" width="4" height="2"` + preserve + `/>
					</filter>
				</defs>
				<rect width="10" height="10" fill="#0000ff" filter="url(#imageFilter)"/>
			</svg>`
			img, err := Render([]byte(source), Options{Width: 10, Height: 10})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			for _, point := range tc.redPoints {
				got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("red pixel %v = %#v, want opaque red", point, got)
				}
			}
			for _, point := range tc.clearPoints {
				got := color.RGBAModel.Convert(img.At(point[0], point[1])).(color.RGBA)
				if got.A != 0 {
					t.Errorf("clear pixel %v = %#v, want transparent", point, got)
				}
			}
		})
	}
}
