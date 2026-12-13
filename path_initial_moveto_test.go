package svg2image

import (
	"strings"
	"testing"
)

func TestPathParsersRequireInitialMoveTo(t *testing.T) {
	for _, command := range []string{
		"L10 10",
		"l10 10",
		"H10",
		"v10",
		"C1 2 3 4 5 6",
		"S1 2 3 4",
		"Q1 2 3 4",
		"T3 4",
		"A5 5 0 0 1 10 10",
		"Z",
		"z",
	} {
		t.Run(command, func(t *testing.T) {
			if _, err := parsePath(command); err == nil || !strings.Contains(err.Error(), "moveto") {
				t.Fatalf("parsePath(%q) error = %v, want initial moveto error", command, err)
			}
			if _, err := exactPathBounds(command); err == nil || !strings.Contains(err.Error(), "moveto") {
				t.Fatalf("exactPathBounds(%q) error = %v, want initial moveto error", command, err)
			}
		})
	}
}

func TestPathParsersAcceptInitialMoveToAndFollowingCommands(t *testing.T) {
	for _, data := range []string{
		"M0 0 L10 10",
		"m1 2 l3 4 z",
		"M0 0 10 10 20 20",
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
