				t.Fatalf("parseGradientReference(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestMarkerPercentEncodedUnicodeIDResolvesAtRenderTime(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<marker id="tipé" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<path d="M0 -1 L3 0 L0 1 Z" fill="red"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="none" marker-end="url(#tip%C3%A9)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	// Sample well inside the triangle. At x=5 the pixel center lies exactly
	// on the lower diagonal edge (y=2.5), so antialiasing correctly produces
	// partial coverage there and cannot establish full-opacity rendering.
	got := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("percent-encoded Marker reference interior pixel = %#v, want opaque red", got)
	}