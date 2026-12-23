package svg2image

import (
	"encoding/base64"
	"errors"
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

func TestDecodeEmbeddedSVGImageAcceptsParameterizedCaseInsensitiveMIMEType(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1" fill="blue"/></svg>`
	payload := base64.StdEncoding.EncodeToString([]byte(markup))
	uri := "data:IMAGE/SVG+XML;charset=utf-8;BASE64," + payload
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if err != nil {
		t.Fatalf("decode parameterized SVG data URI: %v", err)
	}
	if img == nil || release == nil {
		t.Fatalf("decoded image=%T release=%v, want image and release callback", img, release != nil)
	}
	if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 {
		t.Fatalf("source accounting after decode: bytes=%d depth=%d", budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth)
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
	}
}

func TestDecodeEmbeddedSVGImageRejectsMalformedBase64WithoutLeakingAccounting(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	img, release, err := decodeEmbeddedSVGImage("data:image/svg+xml;base64,%%%not-base64%%%", budget, 1, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid embedded SVG data URI") {
		t.Fatalf("decode malformed base64 error = %v", err)
	}
	if img != nil || release != nil {
		t.Fatalf("malformed base64 returned image=%T release=%v", img, release != nil)
	}
	if budget.usedEmbeddedSVGBytes != 0 || budget.usedPixels != 0 {
		t.Fatalf("resource accounting after malformed base64: bytes=%d pixels=%d", budget.usedEmbeddedSVGBytes, budget.usedPixels)
	}
	if budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
		t.Fatalf("reference stack after malformed base64: depth=%d stack=%v", budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
}

func TestDecodeEmbeddedSVGImageAcceptsPercentEncodedSVGDataURI(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	uri := "data:image/svg+xml,%3Csvg%20xmlns%3D%22http%3A%2F%2Fwww.w3.org/2000/svg%22%20width%3D%221%22%20height%3D%221%22/%3E"
	img, release, err := decodeEmbeddedSVGImage(uri, budget, 1, 1)
	if err != nil {
		t.Fatalf("decode percent-encoded SVG data URI: %v", err)
	}
	if img == nil || release == nil {
		t.Fatalf("decoded image=%T release=%v, want image and release callback", img, release != nil)
	}
	if budget.usedEmbeddedSVGBytes != 0 || budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
		t.Fatalf("source/reference accounting after decode: bytes=%d depth=%d stack=%v",
			budget.usedEmbeddedSVGBytes, budget.embeddedSVGDepth, budget.embeddedSVGStack)
	}
	if budget.usedPixels == 0 {
		t.Fatal("decoded SVG did not reserve raster pixels")
	}
	release()
	if budget.usedPixels != 0 {
		t.Fatalf("pixels after release = %d, want 0", budget.usedPixels)
	}
}


// L564: reject encoded SVG payloads that exceed the configured byte ceiling
// before decoding or reserving resource accounting, for both RFC 2397 forms.
func TestDecodeEmbeddedSVGDocumentRejectsOversizedPayloadsBeforeAccounting(t *testing.T) {
	tests := []struct {
		name          string
		payload       string
		base64Encoded bool
	}{
		{
			name:          "percent encoded payload over encoded input ceiling",
			payload:       strings.Repeat("A", int(maxEmbeddedSVGResourceBytes*3)+1),
			base64Encoded: false,
		},
		{
			name:          "Base64 payload over encoded input ceiling",
			payload:       strings.Repeat("A", base64.StdEncoding.EncodedLen(int(maxEmbeddedSVGResourceBytes))+1),
			base64Encoded: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{}
			img, release, err := decodeEmbeddedSVGDocument(tc.payload, tc.base64Encoded, budget, 1, 1)
			if !errors.Is(err, ErrInputTooLarge) {
				t.Fatalf("decodeEmbeddedSVGDocument() error = %v, want ErrInputTooLarge", err)
			}
			if img != nil || release != nil {
				t.Fatalf("oversized payload returned image=%T release=%v", img, release != nil)
			}
			if budget.usedEmbeddedSVGBytes != 0 || budget.usedPixels != 0 ||
				budget.embeddedSVGDepth != 0 || len(budget.embeddedSVGStack) != 0 {
				t.Fatalf("accounting leaked after oversized payload: bytes=%d pixels=%d depth=%d stack=%v",
					budget.usedEmbeddedSVGBytes, budget.usedPixels, budget.embeddedSVGDepth, budget.embeddedSVGStack)
			}
		})
	}
}
