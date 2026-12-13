package svg2image

import "testing"

func TestTokenizePathCompactNumberSeparators(t *testing.T) {
	for _, data := range []string{
		"M.5.6L1e2-3e1",
		"M+1-2L3. 4.",
		"M1e-3,2E+2",
	} {
		if _, err := tokenizePath(data); err != nil {
			t.Errorf("tokenizePath(%q): %v", data, err)
		}
	}
}

func TestTokenizePathCompactArcFlags(t *testing.T) {
	data := "M0 0 A10 10 0 0110 20"
	paths, err := parsePath(data)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", data, err)
	}
	if len(paths) != 1 || len(paths[0].points) < 2 {
		t.Fatalf("unexpected parsed arc: %#v", paths)
	}
	if got, want := paths[0].points[len(paths[0].points)-1], (pathPoint{x: 10, y: 20}); got != want {
		t.Fatalf("arc endpoint = %#v, want %#v", got, want)
	}
	if _, err := exactPathBounds(data); err != nil {
		t.Fatalf("exactPathBounds(%q): %v", data, err)
	}
}

func TestTokenizePathRejectsInvalidCommaAndArcFlags(t *testing.T) {
	for _, data := range []string{
		"M,1 2",
		"M1,,2",
		"M1, 2,",
		"M1 2,L3 4",
		"M0 0 A10 10 0 2 0 20 20",
		"M0 0 A10 10 0 0 3 20 20",
		"M0 0 A10 10 0 .0 1 20 20",
	} {
		if _, err := tokenizePath(data); err == nil {
			t.Errorf("tokenizePath(%q) unexpectedly succeeded", data)
		}
	}
}
