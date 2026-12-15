package svg2image

import (
	"encoding/base64"
	"strings"
	"testing"
)

func embeddedSVGDataURI(markup string) string {
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(markup))
}

func TestEmbeddedSVGResourceAccountingUnwindsOnFailure(t *testing.T) {
	tests := []struct {
		name   string
		markup string
		seed   func(*temporarySurfaceBudget)
		want   string
	}{
		{
			name:   "malformed child document",
			markup: "<svg><rect></svg>",
			want:   "parse embedded SVG document",
		},
		{
			name:   "nested image is rejected before rasterization",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,AA==" width="1" height="1"/></svg>`,
			want:   "nested image references are disabled",
		},
		{
			name:   "nested feImage is rejected before rasterization",
			markup: `<svg xmlns="http://www.w3.org/2000/svg"><filter id="f"><feImage href="data:image/png;base64,AA=="/></filter></svg>`,
			want:   "nested image references are disabled",
		},
		{
			name:   "raster pixel budget failure",
			markup: `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1" fill="red"/></svg>`,
			seed: func(b *temporarySurfaceBudget) {
				b.usedPixels = maxTemporarySurfacePixels - 1
			},
			want: "temporary pixel budget",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			if tc.seed != nil {
				tc.seed(budget)
			}
			initialPixels := budget.usedPixels
			img, release, err := decodeEmbeddedSVGImage(
				embeddedSVGDataURI(tc.markup), budget, 10, 10,
			)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("decodeEmbeddedSVGImage() error = %v, want substring %q", err, tc.want)
			}
			if img != nil || release != nil {
				t.Fatalf("failed decode returned image=%T release=%v", img, release != nil)
			}
			if budget.usedEmbeddedSVGBytes != 0 {
				t.Fatalf("embedded source bytes after failure = %d, want 0", budget.usedEmbeddedSVGBytes)
			}
			if budget.usedPixels != initialPixels {
				t.Fatalf("temporary pixels after failure = %d, want original %d", budget.usedPixels, initialPixels)
			}
			if budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
				t.Fatalf("embedded reference stack leaked after failure: depth=%d stack=%v", budget.embeddedSVGDepth, budget.embeddedSVGStack)
			}
		})
	}
}

func TestEmbeddedSVGResourceAccountingReleaseAfterSuccessfulDecode(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1" fill="red"/></svg>`
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(embeddedSVGDataURI(markup), budget, 1, 1)
	if err != nil {
		t.Fatalf("decodeEmbeddedSVGImage() error = %v", err)
	}
	if img == nil || release == nil {
		t.Fatalf("successful decode returned image=%T release=%v", img, release != nil)
	}
	if budget.usedEmbeddedSVGBytes != 0 {
		t.Fatalf("embedded source bytes retained after decode = %d, want 0", budget.usedEmbeddedSVGBytes)
	}
	if budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
		t.Fatalf("embedded reference stack retained after decode: depth=%d stack=%v", budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
	if budget.usedPixels == 0 {
		t.Fatal("successful decode did not retain its raster pixel reservation")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after release = %d, want 0", budget.usedPixels)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after repeated release = %d, want 0", budget.usedPixels)
	}
}
