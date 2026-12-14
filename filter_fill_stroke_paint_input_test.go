package svg2image

import "testing"

func TestSVGFilterFillPaintInputRendersOnlyTargetFill(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="FillPaint" dx="2"/></filter></defs>
		<rect x="1" y="3" width="4" height="4" fill="red" stroke="blue" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(4, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("FillPaint output pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(4, 2); got.A != 0 {
		t.Fatalf("FillPaint must not include target stroke, got %#v", got)
	}
	if got := img.RGBAAt(1, 4); got.A != 0 {
		t.Fatalf("unfiltered source position should remain transparent, got %#v", got)
	}
}

func TestSVGFilterStrokePaintInputRendersOnlyTargetStroke(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs><filter id="paint"><feOffset in="StrokePaint" dx="2"/></filter></defs>
		<rect x="3" y="3" width="4" height="4" fill="blue" stroke="red" stroke-width="2" filter="url(#paint)"/>
	</svg>`)
	options := DefaultOptions()
	options.Width, options.Height = 16, 12
	img, err := Render(source, options)
	if err != nil { t.Fatal(err) }
	if got := img.RGBAAt(6, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("StrokePaint output pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(7, 5); got.A != 0 {
		t.Fatalf("StrokePaint must not include target fill, got %#v", got)
	}
}

func TestSVGFilterPaintOnlyInputsAvoidSourceGraphicAllocation(t *testing.T) {
	cases := []struct {
		name string
		filter *svgNode
		want bool
	}{
		{name: "FillPaint", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}}}, want: false},
		{name: "StrokePaint", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "StrokePaint"}}}}, want: false},
		{name: "later SourceGraphic", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{"in": "FillPaint"}}, {name: "feOffset", attrs: map[string]string{"in": "SourceGraphic"}}}}, want: true},
		{name: "default first input", filter: &svgNode{children: []*svgNode{{name: "feOffset", attrs: map[string]string{}}}}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterNeedsSourceGraphic(tc.filter); got != tc.want {
				t.Fatalf("filterNeedsSourceGraphic() = %v, want %v", got, tc.want)
			}
		})
	}
}
