package svg2image

import (
	"bytes"
	"testing"
)

func TestPatternObjectBoundingBoxRotationAroundCenterMatchesEquivalentMatrix(t *testing.T) {
	got := renderObjectBoundingBoxPatternTransform(t, "rotate(90 0.5 0.5)")
	want := renderObjectBoundingBoxPatternTransform(t, "matrix(0 1 -1 0 1 0)")
	if !bytes.Equal(got, want) {
		t.Fatal("objectBoundingBox Pattern centered rotation differs from its equivalent affine matrix")
	}
}
