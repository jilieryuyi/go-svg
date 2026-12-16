package svg2image

import (
	"image"
	"testing"
)

func TestSVGFilterOutputRespectsNestedViewportOverflow(t *testing.T) {
	render := func(overflow string) *image.RGBA {
		t.Helper()
		overflowAttr := ""
		if overflow != "" {
			overflowAttr = ` overflow="` + overflow + `"`
		}
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
			<defs>
				<filter id="f" filterUnits="userSpaceOnUse" x="-2" y="-2" width="14" height="14">
					<feFlood flood-color="red"/>
				</filter>
			</defs>
			<svg x="4" y="2" width="6" height="6" viewBox="0 0 6 6"` + overflowAttr + `>
				<rect x="-2" y="-2" width="10" height="10" filter="url(#f)"/>
			</svg>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 16, 12
		img, err := Render(src, opts)
		if err != nil {
			t.Fatalf("Render(overflow=%q) error = %v", overflow, err)
		}
		return img
	}

	hidden := render("")
	for _, point := range [][2]int{{4, 2}, {7, 5}, {9, 7}} {
		got := hidden.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
			t.Errorf("default-overflow nested viewport interior at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{3, 5}, {10, 5}, {7, 8}} {
		if got := hidden.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("default-overflow nested viewport exterior at %v = %#v, want transparent", point, got)
		}
	}

	visible := render("visible")
	if got := visible.RGBAAt(3, 5); got.R < 240 || got.A < 240 || got.G > 10 || got.B > 10 {
		t.Errorf("overflow=visible exterior pixel = %#v, want opaque red", got)
	}
}
