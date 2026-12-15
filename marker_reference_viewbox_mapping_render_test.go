package svg2image

import (
	"bytes"
	"testing"
)

func renderMarkerReferenceViewBoxFixture(t *testing.T, refX, refY string) []byte {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12" viewBox="0 0 16 12">
		<defs>
			<marker id="tip" markerUnits="userSpaceOnUse" markerWidth="4" markerHeight="4"
				viewBox="0 0 8 4" refX="` + refX + `" refY="` + refY + `" orient="0">
				<path d="M0 0 L8 2 L0 4 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M6 6 L10 6" fill="none" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 12})
	if err != nil {
		t.Fatalf("Render(refX=%q, refY=%q) error = %v", refX, refY, err)
	}
	return append([]byte(nil), img.Pix...)
}

// The non-square viewBox is mapped into a square marker viewport using the
// default xMidYMid meet behavior. refX/refY remain in viewBox user units.
func TestMarkerReferenceCoordinatesUseViewBoxUserSpace(t *testing.T) {
	tests := []struct {
		name, refX, refY, equivalentX, equivalentY string
	}{
		{name: "center", refX: "center", refY: "center", equivalentX: "4", equivalentY: "2"},
		{name: "start edges", refX: "left", refY: "top", equivalentX: "0", equivalentY: "0"},
		{name: "end edges", refX: "right", refY: "bottom", equivalentX: "8", equivalentY: "4"},
		{name: "percentages", refX: "25%", refY: "75%", equivalentX: "2", equivalentY: "3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMarkerReferenceViewBoxFixture(t, tt.refX, tt.refY)
			want := renderMarkerReferenceViewBoxFixture(t, tt.equivalentX, tt.equivalentY)
			if !bytes.Equal(got, want) {
				t.Fatalf("viewBox reference %q/%q differs from numeric user-space coordinates %q/%q",
					tt.refX, tt.refY, tt.equivalentX, tt.equivalentY)
			}
		})
	}
}
