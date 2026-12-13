package svg2image

import "testing"

func TestTokenizePathAcceptsCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0110 20",
		"M0 0 A10 10 0 0,1,10,20",
		"M0 0 a10 10 0 01 10 20",
	} {
		tokens, err := tokenizePath(input)
		if err != nil {
			t.Fatalf("tokenizePath(%q): %v", input, err)
		}
		paths, err := parsePath(input)
		if err != nil {
			t.Fatalf("parsePath(%q): %v", input, err)
		}
		if len(paths) != 1 || len(paths[0].points) < 2 {
			t.Fatalf("parsePath(%q) returned unexpected geometry: %#v", input, paths)
		}
		if got := paths[0].points[len(paths[0].points)-1]; got != (pathPoint{x: 10, y: 20}) {
			t.Fatalf("parsePath(%q) endpoint = %#v, want (10, 20)", input, got)
		}
		if len(tokens) != 11 {
			t.Fatalf("tokenizePath(%q) token count = %d, want 11", input, len(tokens))
		}
	}
}

func TestTokenizePathRejectsNonBinaryCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0210 20",
		"M0 0 A10 10 0 0x10 20",
	} {
		if _, err := tokenizePath(input); err == nil {
			t.Fatalf("tokenizePath(%q) succeeded, want invalid arc flag error", input)
		}
	}
}
