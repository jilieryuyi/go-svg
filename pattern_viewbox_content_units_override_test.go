package svg2image

import "testing"

func TestPatternViewBoxOverridesObjectBoundingBoxContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="2"
				patternContentUnits="objectBoundingBox" viewBox="0 0 4 2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<rect x="1" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(1, 1); got.R < 240 || got.A < 240 {
		t.Fatalf("viewBox-mapped content missing at first tile pixel: %#v", got)
	}
	if got := img.RGBAAt(2, 1); got.A != 0 {
		t.Fatalf("patternContentUnits unexpectedly scaled content despite viewBox: %#v", got)
	}
	if got := img.RGBAAt(4, 1); got.A != 0 {
		t.Fatalf("viewBox content unexpectedly filled beyond its one-unit width in next tile: %#v", got)
	}
}
