package svg2image

import "testing"

func TestComputedEnableBackground(t *testing.T) {
	parentNew := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 2, y: 3, width: 40, height: 50},
		hasRegion: true,
		regionValid: true,
	}
	parentAccumulate := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}

	tests := []struct {
		name string
		attrs map[string]string
		parent enableBackground
		want enableBackground
		wantErr bool
	}{
		{
			name: "absent declaration uses initial accumulate, not parent",
			attrs: map[string]string{},
			parent: parentNew,
			want: parentAccumulate,
		},
		{
			name: "explicit inherit copies parent new region",
			attrs: map[string]string{"enable-background": "inherit"},
			parent: parentNew,
			want: parentNew,
		},
		{
			name: "explicit inherit copies parent accumulate",
			attrs: map[string]string{"style": "enable-background: inherit"},
			parent: parentAccumulate,
			want: parentAccumulate,
		},
		{
			name: "explicit new overrides parent",
			attrs: map[string]string{"enable-background": "new"},
			parent: parentNew,
			want: enableBackground{mode: enableBackgroundNew, regionValid: true},
		},
		{
			name: "invalid declaration is rejected",
			attrs: map[string]string{"enable-background": "new 0 0 -1 10"},
			parent: parentAccumulate,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := computedEnableBackground(&svgNode{name: "g", attrs: tt.attrs}, tt.parent)
			if (err != nil) != tt.wantErr {
				t.Fatalf("computedEnableBackground() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("computedEnableBackground() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
