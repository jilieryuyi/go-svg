package svg2image

import "testing"

func TestPatternViewBoxTransformValidatesPreserveAspectRatioGrammar(t *testing.T) {
	tests := []struct {
		name string
		value string
		valid bool
	}{
		{name: "omitted uses default", value: "", valid: true},
		{name: "none", value: "none", valid: true},
		{name: "none with defer", value: "defer none", valid: true},
		{name: "deferred alignment", value: "defer xMidYMid meet", valid: true},
		{name: "alignment with default meet", value: "xMaxYMin", valid: true},
		{name: "slice", value: "xMinYMax slice", valid: true},
		{name: "unknown alignment", value: "xCenterYMid", valid: false},
		{name: "unknown mode", value: "xMidYMid stretch", valid: false},
		{name: "none with meet", value: "none meet", valid: false},
		{name: "none with slice", value: "none slice", valid: false},
		{name: "defer without alignment", value: "defer", valid: false},
		{name: "defer with extra token", value: "defer xMidYMid meet extra", valid: false},
		{name: "extra token", value: "xMidYMid meet extra", valid: false},
		{name: "leading defer repeated", value: "defer defer xMidYMid", valid: false},
		{name: "case-sensitive keyword", value: "XMidYMid meet", valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := patternViewBoxTransform("0 0 4 2", tt.value, 8, 8)
			if ok != tt.valid {
				t.Fatalf("patternViewBoxTransform(..., %q, ...) valid = %v, want %v", tt.value, ok, tt.valid)
			}
		})
	}
}
