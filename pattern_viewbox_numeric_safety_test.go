package svg2image

import "testing"

func TestPatternViewBoxTransformRejectsFiniteInputOverflow(t *testing.T) {
	tests := []struct {
		name, viewBox, preserveAspectRatio string
	}{
		{name: "nonuniform scale overflow", viewBox: "0 0 1e-308 1", preserveAspectRatio: "none"},
		{name: "viewBox origin translation overflow", viewBox: "1e308 0 1 1", preserveAspectRatio: "none"},
		{name: "aligned translation overflow", viewBox: "1e308 0 1 1", preserveAspectRatio: "xMidYMid meet"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(tt.viewBox, tt.preserveAspectRatio, 16, 16); ok {
				t.Fatalf("patternViewBoxTransform(%q, %q) = %#v, true; want rejection", tt.viewBox, tt.preserveAspectRatio, got)
			}
		})
	}
}

func TestPatternViewBoxTransformKeepsFiniteMappings(t *testing.T) {
	for _, par := range []string{"none", "xMinYMin meet", "xMaxYMax slice"} {
		got, ok := patternViewBoxTransform("10 20 4 2", par, 16, 16)
		if !ok {
			t.Fatalf("patternViewBoxTransform(%q) rejected valid finite mapping", par)
		}
		if !got.finite() {
			t.Fatalf("patternViewBoxTransform(%q) returned non-finite matrix: %#v", par, got)
		}
	}
}


func TestPatternViewBoxTransformRejectsEmptyCommaSeparatedComponents(t *testing.T) {
	for _, viewBox := range []string{
		",0 0 4 4",
		"0 0 4 4,",
		"0,,0 4 4",
		"0, ,0,4,4",
		"0 , , 0 4 4",
	} {
		t.Run(viewBox, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(viewBox, "none", 16, 16); ok {
				t.Fatalf("malformed viewBox %q unexpectedly produced transform %#v", viewBox, got)
			}
		})
	}
}

func TestPatternViewBoxTransformAcceptsCommaWhitespaceSeparators(t *testing.T) {
	for _, viewBox := range []string{
		"0,0,4,4",
		"0 , 0 , 4 , 4",
		"0 0,4 4",
		"0\t,\t0\n4\r4",
	} {
		t.Run(viewBox, func(t *testing.T) {
			if got, ok := patternViewBoxTransform(viewBox, "none", 16, 16); !ok || !got.finite() {
				t.Fatalf("valid comma-wsp viewBox %q rejected: transform=%#v ok=%v", viewBox, got, ok)
			}
		})
	}
}
