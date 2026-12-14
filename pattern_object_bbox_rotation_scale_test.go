package svg2image

import (
	"bytes"
	"testing"
)

func renderObjectBoundingBoxPatternTransform(t *testing.T, transform string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="10" viewBox="0 0 12 10">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="` + transform + `">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="2" width="6" height="5" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 10})
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(nil), img.Pix...)
}

func TestPatternObjectBoundingBoxRotationScaleListMatchesEquivalentMatrix(t *testing.T) {
	got := renderObjectBoundingBoxPatternTransform(t, "rotate(90) scale(2)")
	want := renderObjectBoundingBoxPatternTransform(t, "matrix(0 2 -2 0 0 0)")
	if !bytes.Equal(got, want) {
		t.Fatal("objectBoundingBox Pattern rotate(90) scale(2) differs from its equivalent matrix transform")
	}
}
