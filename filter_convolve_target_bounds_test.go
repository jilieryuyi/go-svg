package svg2image

import "testing"

func TestParseConvolveMatrixTargetBounds(t *testing.T) {
	tests := []struct {
		name    string
		attrs   map[string]string
		wantX   int
		wantY   int
		wantErr bool
	}{
		{
			name:  "top left corner",
			attrs: map[string]string{"order": "4 2", "kernelMatrix": "1 1 1 1 1 1 1 1", "targetX": "0", "targetY": "0"},
			wantX: 0, wantY: 0,
		},
		{
			name:  "bottom right corner",
			attrs: map[string]string{"order": "4 2", "kernelMatrix": "1 1 1 1 1 1 1 1", "targetX": "3", "targetY": "1"},
			wantX: 3, wantY: 1,
		},
		{
			name:  "asymmetric default target uses integer center",
			attrs: map[string]string{"order": "4 3", "kernelMatrix": "1 1 1 1 1 1 1 1 1 1 1 1"},
			wantX: 2, wantY: 1,
		},
		{
			name:    "negative target x",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "-1"},
			wantErr: true,
		},
		{
			name:    "target x equals column count",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "3"},
			wantErr: true,
		},
		{
			name:    "negative target y",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "-1"},
			wantErr: true,
		},
		{
			name:    "target y equals row count",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "2"},
			wantErr: true,
		},
		{
			name:    "fractional target",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetX": "1.5"},
			wantErr: true,
		},
		{
			name:    "target with trailing text",
			attrs:   map[string]string{"order": "3 2", "kernelMatrix": "1 1 1 1 1 1", "targetY": "1px"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: tc.attrs}
			_, _, _, _, _, targetX, targetY, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatal("parseConvolveMatrix() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if targetX != tc.wantX || targetY != tc.wantY {
				t.Errorf("target = (%d,%d), want (%d,%d)", targetX, targetY, tc.wantX, tc.wantY)
			}
		})
	}
}
