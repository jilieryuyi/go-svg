package svg2image

import "testing"

func TestParseConvolveMatrixAcceptsCommaWhitespaceLists(t *testing.T) {
	tests := []struct {
		name  string
		order string
		kernel string
	}{
		{name: "comma followed by whitespace", order: "3, 1", kernel: "1, 0, 0"},
		{name: "whitespace before comma", order: "3 ,1", kernel: "1 , 0 , 0"},
		{name: "whitespace separated order", order: "3 1", kernel: "1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			kernel, columns, rows, _, _, _, _, _, _, err := parseConvolveMatrix(node)
			if err != nil {
				t.Fatalf("parseConvolveMatrix() error = %v", err)
			}
			if columns != 3 || rows != 1 {
				t.Fatalf("parsed order = %dx%d, want 3x1", columns, rows)
			}
			if len(kernel) != 3 || kernel[0] != 1 || kernel[1] != 0 || kernel[2] != 0 {
				t.Fatalf("parsed kernel = %v, want [1 0 0]", kernel)
			}
		})
	}
}

func TestParseConvolveMatrixRejectsMalformedCommaLists(t *testing.T) {
	tests := []struct {
		name   string
		order  string
		kernel string
	}{
		{name: "leading kernel comma", order: "2 1", kernel: ",1 0"},
		{name: "trailing kernel comma", order: "2 1", kernel: "1 0,"},
		{name: "repeated kernel comma", order: "2 1", kernel: "1,,0"},
		{name: "empty order component", order: "3,,1", kernel: "1 0 0"},
		{name: "leading order comma", order: ",3 1", kernel: "1 0 0"},
		{name: "trailing order comma", order: "3 1,", kernel: "1 0 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{
				"order": tc.order, "kernelMatrix": tc.kernel,
			}}
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(node); err == nil {
				t.Fatal("parseConvolveMatrix() accepted malformed comma-separated list")
			}
		})
	}
}
