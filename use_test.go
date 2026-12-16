package svg2image

import (
	"image/color"
	"testing"
)

func TestUseRendersReferencedElementWithTranslation(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="30" height="20" viewBox="0 0 30 20">
	<defs><rect id="tile" width="8" height="8" fill="red"/></defs>
	<use href="#tile" x="10" y="5"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=30;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(13,8)).(color.NRGBA)
	if got.R<200||got.G>30 {t.Fatalf("referenced rectangle pixel = %#v, want red",got)}
	outside:=color.NRGBAModel.Convert(img.At(3,3)).(color.NRGBA)
	if outside.A!=0 {t.Fatalf("unexpected paint outside use instance: %#v",outside)}
}

func TestUseInheritsPresentationFromUseElement(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20">
	<defs><circle id="dot" cx="5" cy="5" r="4"/></defs>
	<use href="#dot" fill="blue" x="5"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=20;opts.Height=20
	img,err:=Render(src,opts);if err!=nil{t.Fatal(err)}
	got:=color.NRGBAModel.Convert(img.At(10,5)).(color.NRGBA)
	if got.B<200||got.R>30 {t.Fatalf("use inherited fill = %#v, want blue",got)}
}

func TestUseReferenceCycleIsBounded(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	<defs><g id="a"><use href="#b"/></g><g id="b"><use href="#a"/></g></defs>
	<use href="#a"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width=10;opts.Height=10
	if _,err:=Render(src,opts);err!=nil{t.Fatalf("cyclic use should be safely bounded, got %v",err)}
}


func TestUseInstantiatesSymbolViewport(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<symbol id="icon" viewBox="0 0 2 2" preserveAspectRatio="none">
				<rect width="2" height="2" fill="red"/>
			</symbol>
		</defs>
		<use href="#icon" x="3" y="2" width="4" height="4"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range [][2]int{{3, 2}, {6, 5}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("symbol viewport pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{2, 2}, {7, 5}, {3, 6}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent outside symbol viewport", point, got)
		}
	}
}

func TestSymbolIsNotPaintedOutsideUse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
		<symbol id="icon" viewBox="0 0 2 2"><rect width="2" height="2" fill="red"/></symbol>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 10
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.A != 0 {
		t.Fatalf("uninstantiated symbol pixel = %#v, want transparent", got)
	}
}


func TestUsePrefersSVG2HrefWheneverPresent(t *testing.T) {
	tests := []struct {
		name string
		href string
		xlinkHref string
		want string
	}{
		{name: "SVG 2 href wins", href: "#red", xlinkHref: "#blue", want: "red"},
		{name: "empty SVG 2 href remains authoritative", href: "", xlinkHref: "#blue", want: "transparent"},
		{name: "missing non-empty SVG 2 target does not fall back", href: "#missing", xlinkHref: "#blue", want: "transparent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="10" height="10" viewBox="0 0 10 10">
				<defs>
					<rect id="red" width="5" height="5" fill="red"/>
					<rect id="blue" width="5" height="5" fill="blue"/>
				</defs>
				<use href="` + tt.href + `" xlink:href="` + tt.xlinkHref + `"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 10, 10
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}

			got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
			switch tt.want {
			case "red":
				if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
					t.Fatalf("use pixel = %#v, want opaque red (SVG 2 href target)", got)
				}
			case "blue":
				if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
					t.Fatalf("use pixel = %#v, want opaque blue (XLink fallback target)", got)
				}
			case "transparent":
				if got.A != 0 {
					t.Fatalf("use pixel = %#v, want transparent when SVG 2 href is empty or unresolved", got)
				}
			}
		})
	}
}


func buildUseReferenceChainSVG(referenceCount int) []byte {
	var source strings.Builder
	source.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2" viewBox="0 0 2 2"><defs>`)
	for i := 0; i < referenceCount; i++ {
		fmt.Fprintf(&source, `<g id="node-%d">`, i)
		if i+1 < referenceCount {
			fmt.Fprintf(&source, `<use href="#node-%d"/>`, i+1)
		} else {
			source.WriteString(`<rect width="2" height="2" fill="red"/>`)
		}
		source.WriteString(`</g>`)
	}
	source.WriteString(`</defs><use href="#node-0"/></svg>`)
	return []byte(source.String())
}

func TestUseReferenceDepthAcceptsExactLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(buildUseReferenceChainSVG(maxSVGReferenceDepth), opts); err != nil {
		t.Fatalf("Render() at exact reference-depth limit returned error: %v", err)
	}
}

func TestUseReferenceDepthRejectsOneOverLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 2, 2
	if _, err := Render(buildUseReferenceChainSVG(maxSVGReferenceDepth+1), opts); !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("Render() one over reference-depth limit error = %v, want ErrDocumentTooComplex", err)
	}
}


func TestUseAllowsSiblingInstancesOfSameReference(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs><rect id="tile" width="3" height="3" fill="red"/></defs>
		<use href="#tile" x="1"/>
		<use href="#tile" x="8"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, point := range [][2]int{{2, 1}, {9, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
			t.Errorf("sibling use pixel %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range [][2]int{{5, 1}, {11, 1}} {
		got := color.NRGBAModel.Convert(img.At(point[0], point[1])).(color.NRGBA)
		if got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent between/outside instances", point, got)
		}
	}
}


func TestUseResolvesPercentEncodedFragmentIdentifiers(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<rect id="shape-one" width="3" height="3" fill="red"/>
			<rect id="✓" x="4" width="3" height="3" fill="blue"/>
		</defs>
		<use href="#shape%2Done"/>
		<use href="#%E2%9C%93"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, tc := range []struct {
		point [2]int
		want string
	}{
		{point: [2]int{1, 1}, want: "red"},
		{point: [2]int{5, 1}, want: "blue"},
	} {
		got := color.NRGBAModel.Convert(img.At(tc.point[0], tc.point[1])).(color.NRGBA)
		switch tc.want {
		case "red":
			if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque red", tc.point, got)
			}
		case "blue":
			if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque blue", tc.point, got)
			}
		}
	}
}
