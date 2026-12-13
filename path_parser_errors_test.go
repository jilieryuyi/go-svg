package svg2image

import (
	"strings"
	"testing"
)

func TestTokenizePathBoundsMalformedNumberDiagnostics(t *testing.T) {
	for _, input := range []string{
		strings.Repeat("9", 4096),
		strings.Repeat("7", 4096) + "e+",
	} {
		_, err := tokenizePath(input)
		if err == nil {
			t.Fatal("tokenizePath unexpectedly accepted malformed or out-of-range number")
		}
		if got := err.Error(); len(got) > 128 || !strings.Contains(got, "...") {
			t.Fatalf("diagnostic is not bounded: length=%d, error=%q", len(got), got)
		}
	}
}
