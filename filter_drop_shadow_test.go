package svg2image

import "testing"

func TestSVGFilterDropShadowOffsetsAndCompositesSource(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8">
		<defs>
			<filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="16" height="8">
				<feDropShadow dx="4" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter>
		</defs>
		<rect x="2" y="2" width="3" height="3" fill="red" filter="url(#shadow)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	source := img.RGBAAt(3, 3)
	if source.R < 240 || source.G > 10 || source.B > 10 || source.A < 240 {
		t.Fatalf("source graphic pixel = %#v, want opaque red over the shadow", source)
	}

	shadow := img.RGBAAt(7, 3)
	if shadow.B < 110 || shadow.R > 10 || shadow.G > 10 || shadow.A < 120 || shadow.A > 136 {
		t.Fatalf("drop shadow pixel = %#v, want half-alpha blue at the offset location", shadow)
	}

	if original := img.RGBAAt(7, 6); original.A != 0 {
		t.Fatalf("pixel outside source and shadow = %#v, want transparent", original)
	}
}

func TestSVGFilterDropShadowBlurProducesSoftAlphaEdge(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="16">
		<defs>
			<filter id="shadow" filterUnits="userSpaceOnUse" x="0" y="0" width="20" height="16">
				<feDropShadow dx="3" dy="0" stdDeviation="1" flood-color="lime"/>
			</filter>
		</defs>
		<rect x="5" y="5" width="4" height="4" fill="red" filter="url(#shadow)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 16

	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	center := img.RGBAAt(10, 6)
	edge := img.RGBAAt(12, 6)
	if center.G < 200 || center.A < 200 {
		t.Fatalf("drop shadow center = %#v, want visible lime shadow", center)
	}
	if edge.A == 0 || edge.A >= center.A {
		t.Fatalf("drop shadow edge alpha = %d, center alpha = %d; want a partially transparent soft edge", edge.A, center.A)
	}
}

func TestSVGFilterDropShadowHonorsColorInterpolation(t *testing.T) {
	render := func(colorInterpolation string) (uint8, uint8, uint8, uint8) {
		src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
			<defs><filter id="shadow" ` + colorInterpolation + `>
				<feDropShadow dx="0" dy="0" stdDeviation="0" flood-color="blue" flood-opacity="0.5"/>
			</filter></defs>
			<rect width="8" height="8" fill="red" fill-opacity="0.5" filter="url(#shadow)"/>
		</svg>`)
		opts := DefaultOptions()
		opts.Width, opts.Height = 8, 8
		img, err := Render(src, opts)
		if err != nil {
			t.Fatal(err)
		}
		got := img.RGBAAt(4, 4)
		return got.R, got.G, got.B, got.A
	}

	linearR, linearG, linearB, linearA := render("")
	srgbR, srgbG, srgbB, srgbA := render(`color-interpolation-filters="sRGB"`)
	if linearA != srgbA {
		t.Fatalf("drop-shadow alpha differs by color space: linearRGB=%d sRGB=%d", linearA, srgbA)
	}
	if linearR <= srgbR || linearB <= srgbB {
		t.Fatalf("default linearRGB drop-shadow composite = (%d,%d,%d,%d), sRGB = (%d,%d,%d,%d); want brighter linear-light channels", linearR, linearG, linearB, linearA, srgbR, srgbG, srgbB, srgbA)
	}
	if linearG != 0 || srgbG != 0 {
		t.Fatalf("unexpected green channel: linearRGB=%d sRGB=%d", linearG, srgbG)
	}
}
