package svg2image

import (
	"strings"
	"testing"
)

func TestIsXMLNCName(t *testing.T) {
	tests := []struct {
		name string
		value string
		want bool
	}{
		{name: "ASCII name", value: "svgElement", want: true},
		{name: "underscore start", value: "_private", want: true},
		{name: "hyphen and period after start", value: "svg-icon.v2", want: true},
		{name: "digits after start", value: "path2", want: true},
		{name: "Unicode start", value: "图形", want: true},
		{name: "combining mark after start", value: "a\u0301", want: true},
		{name: "empty", value: "", want: false},
		{name: "leading digit", value: "2path", want: false},
		{name: "leading hyphen", value: "-path", want: false},
		{name: "colon", value: "a:b", want: false},
		{name: "space", value: "a b", want: false},
		{name: "invalid punctuation", value: "a@b", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isXMLNCName(tt.value); got != tt.want {
				t.Fatalf("isXMLNCName(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestParseSVGRejectsMalformedQualifiedNames(t *testing.T) {
	tests := []struct {
		name string
		source string
	}{
		{name: "multiple colons in element name", source: "<a:b:c/>"},
		{name: "multiple colons in attribute name", source: "<svg a:b:c=\"value\"/>"},
		{name: "digit-leading namespace prefix", source: "<1bad:svg xmlns:1bad=\"urn:test\"/>"},
		{name: "digit-leading local element name", source: "<svg><p:1bad xmlns:p=\"urn:test\"/></svg>"},
		{name: "colon in local attribute name", source: "<svg xmlns:p=\"urn:test\" p:a:b=\"value\"/>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseSVG(strings.NewReader(tt.source)); err == nil {
				t.Fatalf("parseSVG() accepted malformed qualified name: %s", tt.source)
			}
		})
	}
}

func TestParseSVGAcceptsceptsUnicodeQualifiedNames(t *testing.T) {
	source := "<svg xmlns:图形=\"urn:shapes\"><图形:路径 图形:编号=\"1\"/></svg>"
	if _, err := parseSVG(strings.NewReader(source)); err != nil {
		t.Fatalf("parseSVG() rejected legal Unicode qualified names: %v", err)
	}
}
