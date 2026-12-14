package svg2image

import "testing"

func TestParseConvolveMatrixOrderNumberOptionalNumberSyntax(t *testing.T) {
	tests := []struct {
		name    string
		order   string
		columns int
		rows    int
		wantErr bool
	}{
		{name: "single dimension", order: "3", columns: 3, rows: 3},
		{name: "whitespace separator", order: "3 2", columns: 3, rows: 2},
			{name: "comma separator", order: "3,2", columns: 3, rows: 2},
		{name: "comma whitespace separator", order: "3 , 2", columns: 3, rows: 2},
		{name: "adjacent positive second dimension", order: "3+2", columns: 3, rows: 2},
		{name: "whitespace and signed second dimension", order: "3 -2", wantErr: true},
		{name: "zero second dimension", order: "3 0", wantErr: true},
		{name: "decimal dimension", order: "3.0 2", wantErr: true},
		{name: "exponent dimension", order: "3e0 2", wantErr: true},
		{name: "trailing comma", order: "3,2,", wantErr: true},
		{name: "repeated comma", order: "3,,2", wantErr: true},
		{name: "three dimensions", order: "3 2 1", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			kernel := "1 1 1 1 1 1"\n\t\t\tif tc.order == "3" {\n\t\t\t\tkernel = "1 1 1 1 1 1 1 1 1"\n\t\t\t}\n\t\t\tnode := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order,
				"kernelMatrix": kernel,
			}}
			_, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseConvolveMatrix(order=%q) error = nil, want error", tc.order)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseConvolveMatrix(order=%q) error = %v", tc.order, err)
			}
			if columns != tc.columns || rows != tc.rows {
				t.Errorf("kernel dimensions = %dx%d, want %dx%d", columns, rows, tc.columns, tc.rows)
			}
		})
	}
}
