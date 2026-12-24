package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseSVGRejectsStructuralLimits(t *testing.T) {
	t.Run("depth", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<svg>")
		for i:=0;i<maxSVGElementDepth;i++ { b.WriteString("<g>") }
		for i:=0;i<maxSVGElementDepth;i++ { b.WriteString("</g>") }
		b.WriteString("</svg>")
		_,err:=parseSVG(strings.NewReader(b.String()))
		if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("error = %v, want ErrDocumentTooComplex",err) }
	})
	t.Run("element count", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<svg>")
		for i:=0;i<maxSVGElementCount;i++ { b.WriteString("<g/>") }
		b.WriteString("</svg>")
		_,err:=parseSVG(strings.NewReader(b.String()))
		if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("error = %v, want ErrDocumentTooComplex",err) }
	})
	t.Run("attributes", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<svg")
		for i:=0;i<=maxSVGAttributesPerElement;i++ { fmt.Fprintf(&b," a%d=%q",i,"v") }
		b.WriteString("/>")
		_,err:=parseSVG(strings.NewReader(b.String()))
		if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("error = %v, want ErrDocumentTooComplex",err) }
	})
}

func TestParseSVGAcceptsStructuralLimits(t *testing.T) {
	t.Run("depth",func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<svg>")
		for i:=0;i<maxSVGElementDepth-1;i++ { b.WriteString("<g>") }
		for i:=0;i<maxSVGElementDepth-1;i++ { b.WriteString("</g>") }
		b.WriteString("</svg>")
		if _,err:=parseSVG(strings.NewReader(b.String()));err!=nil { t.Fatalf("valid boundary document rejected: %v",err) }
	})
	t.Run("element count",func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<svg>")
		for i:=0;i<maxSVGElementCount-1;i++ { b.WriteString("<g/>") }
		b.WriteString("</svg>")
		if _,err:=parseSVG(strings.NewReader(b.String()));err!=nil { t.Fatalf("valid boundary document rejected: %v",err) }
	})
	t.Run("attributes",func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<svg")
		for i:=0;i<maxSVGAttributesPerElement;i++ { fmt.Fprintf(&b," a%d=%q",i,"v") }
		b.WriteString("/>")
		if _,err:=parseSVG(strings.NewReader(b.String()));err!=nil { t.Fatalf("valid boundary document rejected: %v",err) }
	})
}

func TestParseSVGComplexityErrorIsStable(t *testing.T) {
	_,err:=parseSVG(bytes.NewBufferString("<svg>"+strings.Repeat("<g>",maxSVGElementDepth)+"</svg>"))
	if !errors.Is(err,ErrDocumentTooComplex) { t.Fatalf("error = %v, want ErrDocumentTooComplex",err) }
}

func TestCSSFlatClassSpecificityFastPathBudgetBoundaries(t *testing.T) {
	t.Run("exact budget", func(t *testing.T) {
		const selector = ".a.b.c"
		budget := len(selector)
		classes, handled, ok := cssFlatClassSpecificityWithinBudget(selector, &budget)
		if !handled || !ok || classes != 3 {
			t.Fatalf("specificity = (%d, handled=%v, ok=%v), want 3 classes", classes, handled, ok)
		}
		if budget != 0 {
			t.Fatalf("remaining budget = %d, want 0", budget)
		}
	})

	t.Run("oversized identifier defers to bounded parser", func(t *testing.T) {
		selector := "." + strings.Repeat("a", 1<<20)
		budget := 32
		classes, handled, ok := cssFlatClassSpecificityWithinBudget(selector, &budget)
		if handled || ok || classes != 0 {
			t.Fatalf("fast path = (%d, handled=%v, ok=%v), want unhandled", classes, handled, ok)
		}
		if budget != 32 {
			t.Fatalf("fast path consumed budget before fallback: remaining = %d, want 32", budget)
		}

		ids, classes, types, ok := cssSpecificityWithinBudget(selector, &budget)
		if ok || ids != 0 || classes != 0 || types != 0 {
			t.Fatalf("specificity = (%d,%d,%d,%v), want rejected selector", ids, classes, types, ok)
		}
		if budget != 0 {
			t.Fatalf("general parser remaining budget = %d, want 0", budget)
		}
	})
}
