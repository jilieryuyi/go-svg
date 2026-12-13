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
