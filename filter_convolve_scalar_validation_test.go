package svg2image

import "testing"

func TestParseConvolveMatrixRejectsNonFiniteAndMalformedScalars(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "divisor nan", key: "divisor", value: "NaN"},
		{name: "divisor positive infinity", key: "divisor", value: "Infinity"},
		{name: "divisor negative infinity", key: "divisor", value: "-Infinity"},
		{name: "divisor overflow", key: "divisor", value: "1e9999"},
		{name: "divisor trailing unit", key: "divisor", value: "2px"},
		{name: "bias nan", key: "bias", value: "NaN"},
		{name: "bias positive infinity", key: "bias", value: "Infinity"},
		{name: "bias negative infinity", key: "bias", value: "-Infinity"},
		{name: "bias overflow", key: "bias", value: "1e9999"},
		{name: "bias trailing unit", key: "bias", value: "0.25px"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": "1",
				"kernelMatrix": "1",
				tc.key: tc.value,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatalf("parseConvolveMatrix() accepted %s=%q, want error", tc.key, tc.value)
			}
		})
	}
}

func TestParseConvolveMatrixAcceptsSignedExponentScalars(t *testing.T) {
	node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
		"order": "1",
		"kernelMatrix": "1",
		"divisor": "+2.5e+1",
		"bias": "-2.5e-1",
	}}
	_, _, _, divisor, bias, _, _, _, _, err := parseConvolveMatrix(node)
	if err != nil {
		t.Fatalf("parseConvolveMatrix() error = %v", err)
	}
	if divisor != 25 {
		t.Errorf("divisor = %v, want 25", divisor)
	}
	if bias != -0.25 {
		t.Errorf("bias = %v, want -0.25", bias)
	}
}
