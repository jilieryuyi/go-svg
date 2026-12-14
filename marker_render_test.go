package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerEndAutoOrientationRendersReferencedGeometry(t *testing.T) {
	src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts:=DefaultOptions();opts.Width,opts.Height=8,4
	img,err:=Render(src,opts);if err!=nil{t.Fatalf("Render() error = %v",err)}
	got:=color.NRGBAModel.Convert(img.At(5,2)).(color.NRGBA)
	if got.R<200 || got.G>30 || got.B>30 || got.A<240 {t.Fatalf("marker tip pixel = %#v, want opaque red",got)}
}

func TestMarkerStartAutoStartReversePointsAgainstPathDirection(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="black" marker-start="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("auto-start-reverse marker pixel = %#v, want visible red marker extending before the path start", got)
	}
}

func TestMarkerMidRendersAtIntermediatePathVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="9" height="4" viewBox="0 0 9 4">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2 L7 2" fill="none" stroke="black" marker-mid="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 9, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 2)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("marker-mid tip pixel = %#v, want visible red marker at the intermediate vertex", got)
	}
}

func TestMarkerEndOnClosedPathRendersAlongClosingSegment(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M5 5 L9 5 L9 9 Z" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("closed-path marker-end pixel = %#v, want visible red marker along closing segment", got)
	}
}

func TestMarkerStartOnClosedPathRendersBeforeFirstVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M5 5 L9 5 L9 9 Z" fill="none" stroke="black" marker-start="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(4, 7)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("closed-path marker-start pixel = %#v, want visible red marker before first vertex", got)
	}
}

func TestMarkerMidOnClosedPathSkipsFirstAndLastVertices(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M5 5 L9 5 L9 9 Z" fill="none" stroke="black" marker-mid="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(7, 4)).(color.NRGBA)
	if got.R > 50 && got.G < 50 && got.B < 50 && got.A > 100 {
		t.Fatalf("closed-path marker-mid unexpectedly painted at the coincident first/last vertex: %#v", got)
	}
}

func TestMarkersStartAndEndOnlyAtPathDataExtremes(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="8" viewBox="0 0 24 8">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto-start-reverse" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M2 3 L6 3 M14 3 L18 3" fill="none" stroke="black"
			marker-start="url(#tip)" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 8
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	isRed := func(x, y int) bool {
		got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
		return got.R > 180 && got.G < 50 && got.B < 50 && got.A > 100
	}
	if !isRed(0, 3) {
		t.Fatal("marker-start missing at the first subpath's first vertex")
	}
	if isRed(12, 3) {
		t.Fatal("marker-start incorrectly rendered at the second subpath's first vertex")
	}
	if isRed(8, 3) {
		t.Fatal("marker-end incorrectly rendered at the first subpath's last vertex")
	}
	if !isRed(20, 3) {
		t.Fatal("marker-end missing at the final subpath's last vertex")
	}
}

func TestPolygonMarkerEndUsesClosingVertex(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 14 14">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<polygon points="5,5 9,5 9,9" fill="none" stroke="black" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 14
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(6, 3)).(color.NRGBA)
	if got.R < 180 || got.G > 50 || got.B > 50 || got.A < 100 {
		t.Fatalf("polygon marker-end pixel = %#v, want visible red marker at the closing first vertex", got)
	}
}
