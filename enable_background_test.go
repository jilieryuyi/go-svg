package svg2image

import "testing"

func TestParseEnableBackground(t *testing.T) {
	tests := []struct {
		name string
		value string
		mode enableBackgroundMode
		region enableBackgroundRegion
		hasRegion bool
		enabled bool
		wantErr bool
	}{
		{name: "empty defaults to accumulate", mode: enableBackgroundAccumulate},
		{name: "accumulate", value: "accumulate", mode: enableBackgroundAccumulate},
		{name: "new without region", value: "new", mode: enableBackgroundNew, enabled: true},
		{name: "new with region", value: "new -2 3 40 50", mode: enableBackgroundNew, region: enableBackgroundRegion{x:-2,y:3,width:40,height:50}, hasRegion:true, enabled:true},
		{name: "new with comma separators", value: "new 1, 2, 30, 40", mode: enableBackgroundNew, region: enableBackgroundRegion{x:1,y:2,width:30,height:40}, hasRegion:true, enabled:true},
		{name: "new zero width disables access", value: "new 0 0 0 10", mode: enableBackgroundNew, region: enableBackgroundRegion{width:0,height:10}, hasRegion:true},
		{name: "new zero height disables access", value: "new 0 0 10 0", mode: enableBackgroundNew, region: enableBackgroundRegion{width:10,height:0}, hasRegion:true},
		{name: "explicit inherit", value: "inherit", mode: enableBackgroundInherit},
		{name: "partial region disables access", value: "new 0 0 10", mode: enableBackgroundNew},
		{name: "negative width rejected", value: "new 0 0 -1 10", wantErr:true},
		{name: "negative height rejected", value: "new 0 0 10 -1", wantErr:true},
		{name: "non finite coordinate rejected", value: "new NaN 0 10 10", wantErr:true},
		{name: "unknown keyword rejected", value: "sometimes", wantErr:true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEnableBackground(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseEnableBackground(%q) error = %v, wantErr %v", tt.value, err, tt.wantErr)
			}
			if err != nil { return }
			if got.mode != tt.mode || got.region != tt.region || got.hasRegion != tt.hasRegion {
				t.Fatalf("parseEnableBackground(%q) = %#v, want mode=%v region=%#v hasRegion=%v", tt.value, got, tt.mode, tt.region, tt.hasRegion)
			}
			if got.enabled() != tt.enabled {
				t.Fatalf("parseEnableBackground(%q).enabled() = %v, want %v", tt.value, got.enabled(), tt.enabled)
			}
		})
	}
}

func TestEnableBackgroundReadsPresentationAttributeAndStyle(t *testing.T) {
	node := &svgNode{name:"g", attrs:map[string]string{"enable-background":"new"}}
	value, ok := styleProperty(node, "enable-background")
	if !ok { t.Fatal("enable-background presentation attribute was not found") }
	parsed, err := parseEnableBackground(value)
	if err != nil || !parsed.enabled() { t.Fatalf("presentation attribute parse = %#v, %v", parsed, err) }

	node.attrs["style"] = "fill:red; enable-background:new 1 2 30 40"
	value, ok = styleProperty(node, "enable-background")
	if !ok { t.Fatal("enable-background style declaration was not found") }
	parsed, err = parseEnableBackground(value)
	if err != nil || !parsed.enabled() || !parsed.hasRegion || parsed.region != (enableBackgroundRegion{x:1,y:2,width:30,height:40}) {
		t.Fatalf("style declaration parse = %#v, %v", parsed, err)
	}
}
