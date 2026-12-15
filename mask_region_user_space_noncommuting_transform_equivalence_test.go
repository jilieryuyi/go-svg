package svg2image

import (
	"bytes"
	"fmt"
	"testing"
)

func TestSVGMaskRegionNonCommutingNestedTransformsMatchComposedMatrix(t *testing.T) {
	parent, err := parseTransformList("translate(4 2) rotate(30)")
	if err != nil { t.Fatal(err) }
	child, err := parseTransformList("skewX(20)")
	if err != nil { t.Fatal(err) }
	composed, err := multiplyFiniteMatrices(parent, child)
	if err != nil { t.Fatal(err) }
	matrixText := fmt.Sprintf("matrix(%.15g %.15g %.15g %.15g %.15g %.15g)",
		composed.a, composed.b, composed.c, composed.d, composed.e, composed.f)
	defs := `<defs><mask id="m" maskUnits="userSpaceOnUse" x="0" y="0" width="10" height="7" maskContentUnits="userSpaceOnUse"><rect x="-30" y="-30" width="80" height="80" fill="white"/></mask></defs>`
	nested := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18">` + defs +
		`<g transform="translate(4 2) rotate(30)"><rect x="0" y="0" width="10" height="7" transform="skewX(20)" fill="red" mask="url(#m)"/></g></svg>`)
	flat := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18">` + defs +
		`<rect x="0" y="0" width="10" height="7" transform="` + matrixText + `" fill="red" mask="url(#m)"/></svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 24, 18
	gotNested, err := Render(nested, opts)
	if err != nil { t.Fatalf("Render nested non-commuting transforms: %v", err) }
	gotFlat, err := Render(flat, opts)
	if err != nil { t.Fatalf("Render equivalent composed matrix: %v", err) }
	if !bytes.Equal(gotNested.Pix, gotFlat.Pix) {
		t.Fatal("nested translate/rotate + skew transforms differ from equivalent composed matrix")
	}
}
