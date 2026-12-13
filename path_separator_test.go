package svg2image

import "testing"

func TestPathTokenizerRejectsMalformedCommaSeparators(t *testing.T) {
	for _, input := range []string{
		"M,0 0",
		"M0,,0",
		"M0 0,",
		"M0 0,L1 1",
		"M0 0, L1 1",
		"M0 0 , L1 1",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := tokenizePath(input); err == nil {
				t.Fatalf("tokenizePath(%q) unexpectedly accepted malformed comma separator", input)
			}
		})
	}
}

func TestPathTokenizerAcceptsValidCommaSeparators(t *testing.T) {
	for _, input := range []string{
		"M0,0 L10,10",
		"M0 0 L10, 10",
		"M0 0 L10 ,10",
		"M0 0L10-10",
		"M0,0,10,10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err != nil {
				t.Fatalf("parsePath(%q) returned error: %v", input, err)
			}
		})
	}
}

func TestPathTokenizerAcceptsWhitespaceAroundComma(t *testing.T) {
	for _, input := range []string{
		"M0,\n0 L10,\t10",
		"M0\r,0 L10,10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err != nil {
				t.Fatalf("parsePath(%q) returned error: %v", input, err)
			}
		})
	}
}


func TestPathTokenizerAcceptsCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0110 10",
		"M0 0 A10 10 0 01 10 10",
		"M0 0 a10 10 0 10-10-10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err != nil {
				t.Fatalf("parsePath(%q) rejected compact arc flags: %v", input, err)
			}
		})
	}
}

func TestPathTokenizerRejectsInvalidCompactArcFlags(t *testing.T) {
	for _, input := range []string{
		"M0 0 A10 10 0 0210 10",
		"M0 0 A10 10 0 0x10 10",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parsePath(input); err == nil {
				t.Fatalf("parsePath(%q) accepted an invalid arc flag", input)
			}
		})
	}
}


func TestPathTokenizerHandlesRepeatedCompactArcParameterGroups(t *testing.T) {
	input := "M0 0 A10 10 0 0110 10 10 10 0 0110 20"
	paths, err := parsePath(input)
	if err != nil {
		t.Fatalf("parsePath(%q): %v", input, err)
	}
	if len(paths) != 1 || len(paths[0].points) < 3 {
		t.Fatalf("parsePath(%q) returned unexpected geometry: %#v", input, paths)
	}
	last := paths[0].points[len(paths[0].points)-1]
	if last.x != 10 || last.y != 20 {
		t.Fatalf("last arc endpoint = %#v, want (10, 20)", last)
	}

	bounds, err := exactPathBounds(input)
	if err != nil {
		t.Fatalf("exactPathBounds(%q): %v", input, err)
	}
	if !bounds.valid || bounds.minX > 0 || bounds.maxX < 10 || bounds.minY > 0 || bounds.maxY < 20 {
		t.Fatalf("exactPathBounds(%q) did not cover both arc segments: %#v", input, bounds)
	}
}
