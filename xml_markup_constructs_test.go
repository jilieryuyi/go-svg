package svg2image

import (
	"strings"
	"testing"
)

func TestParseSVGAcceptsValidCommentsAndCDATA(t *testing.T) {
	source := "<!--before--><svg><!--inside--><![CDATA[<path data-x='1'> & text]]></svg><!--after-->"
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected valid comments or CDATA: %v", err)
	}
}

func TestParseSVGRejectsMalformedCommentsAndCDATA(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "double hyphen in comment", source: "<svg><!--bad--comment--></svg>"},
		{name: "hyphen immediately before comment close", source: "<svg><!--bad---></svg>"},
		{name: "unterminated comment", source: "<svg><!--unfinished</svg>"},
		{name: "unterminated CDATA", source: "<svg><![CDATA[unfinished</svg>"},
		{name: "CDATA terminator outside CDATA", source: "<svg>text]]></svg>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed XML markup: %s", tt.source)
			}
		})
	}
}

func TestParseSVGRejectsXMLDeclarationAfterMarkup(t *testing.T) {
	tests := []string{
		"<!--leading comment--><?xml version=\"1.0\"?><svg/>",
		"<?build ready?><?xml version=\"1.0\"?><svg/>",
		"<svg/><?xml version=\"1.0\"?>",
		"<?XML version=\"1.0\"?><svg/>",
	}
	for _, source := range tests {
		t.Run(source, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(source)); err == nil {
				t.Fatalf("parseSVG() accepted misplaced or incorrectly cased XML declaration: %s", source)
			}
		})
	}
}
