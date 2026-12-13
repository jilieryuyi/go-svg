package svg2image

import "testing"

func TestFilterAppliesElementOpacityAfterPrimitives(t *testing.T) {
	for _, opacity := range []string{`opacity="0.5"`, `style="opacity:0.5"`} {
		t.Run(opacity, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
				<defs><filter id="f"><feFlood flood-color="red"/></filter></defs>
				<rect width="8" height="8" fill="blue" filter="url(#f)" ` + opacity + `/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 8, 8
			img, err := Render(src, opts)
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(4, 4)
			if got.R < 240 || got.B > 10 || got.A < 126 || got.A > 129 {
				t.Fatalf("filtered element opacity pixel = %#v, want half-alpha red", got)
			}
		})
	}
}

func TestFilteredGroupOpacityIsAppliedAfterFilter(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs><filter id="f"><feFlood flood-color="lime"/></filter></defs>
		<g filter="url(#f)" opacity="0.5">
			<rect width="8" height="8" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	got := img.RGBAAt(4, 4)
	if got.G < 240 || got.R > 10 || got.A < 126 || got.A > 129 {
		t.Fatalf("filtered group opacity pixel = %#v, want half-alpha lime", got)
	}
}
