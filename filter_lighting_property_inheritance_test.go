package svg2image

import "testing"

func TestSVGFilterLightingColorInterpolationInheritance(t *testing.T) {
	validLight := func() *svgNode {
		return &svgNode{name: "feDiffuseLighting", children: []*svgNode{{name: "feDistantLight"}}}
	}
	filter := func(attrs map[string]string) *svgNode {
		return &svgNode{name: "filter", attrs: attrs}
	}
	tests := []struct {
		name string
		primitiveAttrs map[string]string
		filterAttrs map[string]string
		inherited []string
		want string
		wantErr bool
	}{
		{name: "default linearRGB", want: "linearRGB"},
		{name: "filter presentation attribute sRGB", filterAttrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "sRGB"},
		{name: "filter style declaration sRGB", filterAttrs: map[string]string{"style": "color-interpolation-filters: sRGB"}, want: "sRGB"},
		{name: "primitive style overrides filter", primitiveAttrs: map[string]string{"style": "color-interpolation-filters: linearRGB"}, filterAttrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "linearRGB"},
		{name: "primitive initial resets inherited filter", primitiveAttrs: map[string]string{"color-interpolation-filters": "initial"}, filterAttrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "linearRGB"},
		{name: "primitive unset inherits filter", primitiveAttrs: map[string]string{"color-interpolation-filters": "unset"}, filterAttrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "sRGB"},
		{name: "primitive inherit inherits filter", primitiveAttrs: map[string]string{"color-interpolation-filters": "inherit"}, filterAttrs: map[string]string{"color-interpolation-filters": "sRGB"}, want: "sRGB"},
		{name: "filter unset falls through to ancestor", filterAttrs: map[string]string{"color-interpolation-filters": "unset"}, inherited: []string{"sRGB"}, want: "sRGB"},
		{name: "primitive unset inherits ancestor through filter", primitiveAttrs: map[string]string{"color-interpolation-filters": "unset"}, inherited: []string{"sRGB"}, want: "sRGB"},
		{name: "primitive invalid value rejected", primitiveAttrs: map[string]string{"color-interpolation-filters": "display-p3"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			primitive := validLight()
			primitive.attrs = tt.primitiveAttrs
			got, err := filterColorInterpolation(primitive, filter(tt.filterAttrs), tt.inherited...)
			if tt.wantErr {
				if err == nil { t.Fatal("expected invalid color-interpolation-filters to fail") }
				return
			}
			if err != nil { t.Fatalf("filterColorInterpolation() error = %v", err) }
			if got != tt.want { t.Fatalf("filterColorInterpolation() = %q, want %q", got, tt.want) }
		})
	}
}

func TestSVGFilterLightingColorParsing(t *testing.T) {
	tests := []struct {
		name string
		value string
		want string
		wantErr bool
	}{
		{name: "default white", want: "white"},
		{name: "named color", value: "rebeccapurple", want: "rebeccapurple"},
		{name: "six digit hex", value: "#336699", want: "#336699"},
		{name: "eight digit hex alpha", value: "#33669980", want: "#33669980"},
		{name: "invalid color", value: "not-a-color", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attrs := map[string]string{}
			if tt.value != "" { attrs["lighting-color"] = tt.value }
			primitive := &svgNode{
				name: "feDiffuseLighting",
				attrs: attrs,
				children: []*svgNode{{name: "feDistantLight"}},
			}
			got, err := parseSVGFilterLighting(primitive)
			if tt.wantErr {
				if err == nil { t.Fatal("expected invalid lighting-color to fail") }
				return
			}
			if err != nil { t.Fatalf("parseSVGFilterLighting() error = %v", err) }
			if got.lightingColor != tt.want { t.Fatalf("lightingColor = %q, want %q", got.lightingColor, tt.want) }
		})
	}
}
