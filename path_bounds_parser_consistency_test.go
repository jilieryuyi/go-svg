package svg2image

import "testing"

// exactPathBounds is a second path-data walker used for clipping and sizing.
// It must reject command tokens embedded in a parameter group just like
// parsePath does; otherwise malformed input can produce misleading bounds.
func TestExactPathBoundsRejectsCommandInsideParameterGroup(t *testing.T) {
	for _, data := range []string{
		"M0 0 L10 Z 20 30",
		"M0 0 C1 2 L3 4 5 6 7",
		"M0 0 A10 10 0 0 Z 20 20",
		"M0 0 Q10 20 M30 40 50 60",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err == nil {
				t.Fatalf("parsePath(%q) unexpectedly accepted malformed parameter group", data)
			}
			if _, err := exactPathBounds(data); err == nil {
				t.Fatalf("exactPathBounds(%q) unexpectedly accepted malformed parameter group", data)
			}
		})
	}
}

func TestExactPathBoundsAcceptsCompleteParameterGroups(t *testing.T) {
	for _, data := range []string{
		"M0 0 L10 20",
		"M0 0 C1 2 3 4 5 6",
		"M0 0 A10 10 0 0 1 20 20",
		"M0 0 Q10 20 30 40",
	} {
		t.Run(data, func(t *testing.T) {
			if _, err := parsePath(data); err != nil {
				t.Fatalf("parsePath(%q): %v", data, err)
			}
			if _, err := exactPathBounds(data); err != nil {
				t.Fatalf("exactPathBounds(%q): %v", data, err)
			}
		})
	}
}
