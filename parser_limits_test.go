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
