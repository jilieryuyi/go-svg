package svg2image

import (
	"errors"
	"strings"
	"testing"
)

func TestTokenizePathRejectsExcessiveTokens(t *testing.T) {
	input := strings.Repeat("1 ", maxSVGPathTokens/2+1)
	_, err := tokenizePath(input)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("tokenizePath error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestParsePathRejectsExcessiveFlattenedPoints(t *testing.T) {
	input := "M0 0" + strings.Repeat(" L1 1", maxSVGPathPoints+1)
	_, err := parsePath(input)
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("parsePath error = %v, want ErrDocumentTooComplex", err)
	}
}

func TestTokenizePathWhitespaceDoesNotReserveByInputLength(t *testing.T) {
	input := strings.Repeat(" ", 1<<20)
	tokens, err := tokenizePath(input)
	if err != nil { t.Fatalf("tokenizePath returned error: %v", err) }
	if len(tokens) != 0 { t.Fatalf("token count = %d, want 0", len(tokens)) }
}
