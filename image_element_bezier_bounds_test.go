package svg2image

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
)

// cubicCoordinateBounds returns the exact axis-aligned bounds of one cubic
// Bezier coordinate, including interior derivative roots.
func cubicCoordinateBounds(p0, p1, p2, p3 float64) (float64, float64) {
	value := func(t float64) float64 {
		u := 1 - t
		return u*u*u*p0 + 3*u*u*t*p1 + 3*u*t*t*p2 + t*t*t*p3
	}
	minValue, maxValue := math.Min(p0, p3), math.Max(p0, p3)
	a := -p0 + 3*p1 - 3*p2 + p3
	b := 2 * (p0 - 2*p1 + p2)
	c := p1 - p0
	roots := []float64{}
	if math.Abs(a) < 1e-14 {
		if math.Abs(b) >= 1e-14 {
			roots = append(roots, -c/b)
		}
	} else {
		d := b*b - 4*a*c
		if d >= 0 {
			s := math.Sqrt(d)
			roots = append(roots, (-b-s)/(2*a), (-b+s)/(2*a))
		}
	}
	for _, t := range roots {
		if t > 0 && t < 1 {
			v := value(t)
			minValue = math.Min(minValue, v)
			maxValue = math.Max(maxValue, v)
		}
	}
	return minValue, maxValue
}

// L1156: asymmetric interior extrema on both axes must define the
// objectBoundingBox reference box, rather than endpoints or control hull.
func TestDrawSVGImageObjectClipUsesAsymmetricBezierExtrema(t *testing.T) {
	const x, y, width, height = 2.17, 1.23, 6.31, 4.27
	p0 := [2]float64{x + width*0.08, y + height*0.19}
	p1 := [2]float64{x + width*1.70, y + height*1.55}
	p2 := [2]float64{x - width*1.20, y - height*0.85}
	p3 := p0

	minX, maxX := cubicCoordinateBounds(p0[0], p1[0], p2[0], p3[0])
	minY, maxY := cubicCoordinateBounds(p0[1], p1[1], p2[1], p3[1])
	if !(minX < math.Min(p0[0], p3[0]) && maxX > math.Max(p0[0], p3[0]) &&
		minY < math.Min(p0[1], p3[1]) && maxY > math.Max(p0[1], p3[1])) {
		t.Fatal("fixture must have asymmetric interior extrema on both axes")
	}
	boundsWidth, boundsHeight := maxX-minX, maxY-minY
	if boundsWidth <= 0 || boundsHeight <= 0 {
		t.Fatal("invalid computed Bezier bounds")
	}

	shape := fmt.Sprintf("M%.15g %.15g C%.15g %.15g %.15g %.15g %.15g %.15g Z",
		p0[0], p0[1], p1[0], p1[1], p2[0], p2[1], p3[0], p3[1])
	normalizedClip := "M0.13 0.12 L0.87 0.18 L0.78 0.86 L0.21 0.79 Z"
	userClip := fmt.Sprintf("M%.15g %.15g L%.15g %.15g L%.15g %.15g L%.15g %.15g Z",
		minX+boundsWidth*0.13, minY+boundsHeight*0.12,
		minX+boundsWidth*0.87, minY+boundsHeight*0.18,
		minX+boundsWidth*0.78, minY+boundsHeight*0.86,
		minX+boundsWidth*0.21, minY+boundsHeight*0.79)

	build := func(units, clip string) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="12">
			<defs><clipPath id="clip" clipPathUnits="%s"><path d="%s"/></clipPath></defs>
			<path d="%s" fill="#20a040" clip-path="url(#clip)"/>
			<rect x="15.2" y="2" width="2" height="2" fill="#2040e0"/>
		</svg>`, units, clip, shape))
	}
	got, err := Render(build("objectBoundingBox", normalizedClip), Options{Width: 18, Height: 12})
	if err != nil {
		t.Fatalf("Render(objectBoundingBox asymmetric Bezier clip): %v", err)
	}
	want, err := Render(build("userSpaceOnUse", userClip), Options{Width: 18, Height: 12})
	if err != nil {
		t.Fatalf("Render(mapped user-space asymmetric Bezier clip): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("objectBoundingBox clip differs from mapping based on asymmetric interior Bezier extrema")
	}
	partialAlpha := false
	for py := got.Bounds().Min.Y; py < got.Bounds().Max.Y; py++ {
		for px := got.Bounds().Min.X; px < got.Bounds().Max.X; px++ {
			a := color.NRGBAModel.Convert(got.At(px, py)).(color.NRGBA).A
			if a > 0 && a < 255 {
				partialAlpha = true
			}
		}
	}
	if !partialAlpha {
		t.Fatal("asymmetric Bezier clip produced no antialiased edge coverage")
	}
	sibling := color.NRGBAModel.Convert(got.At(16, 3)).(color.NRGBA)
	if sibling.B < 150 || sibling.A < 200 {
		t.Fatalf("clip state leaked into following sibling: %#v", sibling)
	}
}


// quadraticCoordinateBounds returns the exact extrema of a quadratic
// Bezier coordinate, including its single possible interior derivative root.
func quadraticCoordinateBounds(p0, p1, p2 float64) (float64, float64) {
	minValue, maxValue := math.Min(p0, p2), math.Max(p0, p2)
	denominator := p0 - 2*p1 + p2
	if denominator == 0 {
		return minValue, maxValue
	}
	t := (p0 - p1) / denominator
	if t > 0 && t < 1 {
		u := 1 - t
		value := u*u*p0 + 2*u*t*p1 + t*t*p2
		minValue = math.Min(minValue, value)
		maxValue = math.Max(maxValue, value)
	}
	return minValue, maxValue
}

// L1157: the reference box must include the interior extrema of quadratic
// segments as well as cubic segments in one compound path.
func TestDrawSVGImageObjectClipUsesMixedBezierSegmentExtrema(t *testing.T) {
	const x, y, width, height = 1.7, 2.3, 7.1, 5.2
	p0 := [2]float64{x + width*0.12, y + height*0.22}
	c1 := [2]float64{x + width*1.35, y + height*1.18}
	c2 := [2]float64{x - width*0.42, y + height*0.91}
	p3 := [2]float64{x + width*0.76, y + height*0.37}
	q1 := [2]float64{x + width*1.62, y - height*0.93}

	cubicMinX, cubicMaxX := cubicCoordinateBounds(p0[0], c1[0], c2[0], p3[0])
	cubicMinY, cubicMaxY := cubicCoordinateBounds(p0[1], c1[1], c2[1], p3[1])
	quadMinX, quadMaxX := quadraticCoordinateBounds(p3[0], q1[0], p0[0])
	quadMinY, quadMaxY := quadraticCoordinateBounds(p3[1], q1[1], p0[1])
	minX, maxX := math.Min(cubicMinX, quadMinX), math.Max(cubicMaxX, quadMaxX)
	minY, maxY := math.Min(cubicMinY, quadMinY), math.Max(cubicMaxY, quadMaxY)
	if !(quadMinY < cubicMinY && quadMaxX > cubicMaxX) {
		t.Fatal("quadratic segment must extend the combined reference box on distinct axes")
	}
	boundsWidth, boundsHeight := maxX-minX, maxY-minY

	shape := fmt.Sprintf("M%.15g %.15g C%.15g %.15g %.15g %.15g %.15g %.15g Q%.15g %.15g %.15g %.15g Z",
		p0[0], p0[1], c1[0], c1[1], c2[0], c2[1], p3[0], p3[1],
		q1[0], q1[1], p0[0], p0[1])
	normalizedClip := "M0.11 0.16 L0.89 0.09 L0.83 0.88 L0.19 0.81 Z"
	userClip := fmt.Sprintf("M%.15g %.15g L%.15g %.15g L%.15g %.15g L%.15g %.15g Z",
		minX+boundsWidth*0.11, minY+boundsHeight*0.16,
		minX+boundsWidth*0.89, minY+boundsHeight*0.09,
		minX+boundsWidth*0.83, minY+boundsHeight*0.88,
		minX+boundsWidth*0.19, minY+boundsHeight*0.81)

	build := func(units, clip string) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="13">
			<defs><clipPath id="clip" clipPathUnits="%s"><path d="%s"/></clipPath></defs>
			<path d="%s" fill="#20a040" clip-path="url(#clip)"/>
			<rect x="15.2" y="2" width="2" height="2" fill="#2040e0"/>
		</svg>`, units, clip, shape))
	}
	got, err := Render(build("objectBoundingBox", normalizedClip), Options{Width: 18, Height: 13})
	if err != nil {
		t.Fatalf("Render(objectBoundingBox mixed Bezier clip): %v", err)
	}
	want, err := Render(build("userSpaceOnUse", userClip), Options{Width: 18, Height: 13})
	if err != nil {
		t.Fatalf("Render(mapped user-space mixed Bezier clip): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("objectBoundingBox clip differs from mapping based on combined cubic and quadratic extrema")
	}
	sibling := color.NRGBAModel.Convert(got.At(16, 3)).(color.NRGBA)
	if sibling.B < 150 || sibling.A < 200 {
		t.Fatalf("clip state leaked into following sibling: %#v", sibling)
	}
}


// L1158: objectBoundingBox reference-box mapping is evaluated in the
// clipped element's local user coordinate system; nested transforms and a
// non-zero viewBox origin must then affect both equivalent clip forms alike.
func TestDrawSVGImageObjectClipPreservesBoundsThroughNestedTransformsAndViewBox(t *testing.T) {
	const x, y, width, height = 3.4, 2.6, 6.7, 4.9
	p0 := [2]float64{x + width*0.09, y + height*0.17}
	p1 := [2]float64{x + width*1.48, y + height*1.36}
	p2 := [2]float64{x - width*0.63, y - height*0.74}
	p3 := [2]float64{x + width*0.88, y + height*0.31}
	minX, maxX := cubicCoordinateBounds(p0[0], p1[0], p2[0], p3[0])
	minY, maxY := cubicCoordinateBounds(p0[1], p1[1], p2[1], p3[1])
	boundsWidth, boundsHeight := maxX-minX, maxY-minY
	if boundsWidth <= 0 || boundsHeight <= 0 {
		t.Fatal("invalid cubic reference box")
	}

	shape := fmt.Sprintf("M%.15g %.15g C%.15g %.15g %.15g %.15g %.15g %.15g Z",
		p0[0], p0[1], p1[0], p1[1], p2[0], p2[1], p3[0], p3[1])
	normalizedClip := "M0.14 0.11 L0.86 0.19 L0.79 0.87 L0.18 0.76 Z"
	userClip := fmt.Sprintf("M%.15g %.15g L%.15g %.15g L%.15g %.15g L%.15g %.15g Z",
		minX+boundsWidth*0.14, minY+boundsHeight*0.11,
		minX+boundsWidth*0.86, minY+boundsHeight*0.19,
		minX+boundsWidth*0.79, minY+boundsHeight*0.87,
		minX+boundsWidth*0.18, minY+boundsHeight*0.76)

	build := func(units, clip string) []byte {
		return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18" viewBox="-5 1 24 18">
			<defs><clipPath id="clip" clipPathUnits="%s"><path d="%s"/></clipPath></defs>
			<g transform="translate(1.7 -0.8)">
				<g transform="rotate(13 5 4) scale(1.08 0.91)">
					<path d="%s" fill="#20a040" clip-path="url(#clip)"/>
				</g>
			</g>
			<rect x="15.2" y="3" width="2" height="2" fill="#2040e0"/>
		</svg>`, units, clip, shape))
	}
	got, err := Render(build("objectBoundingBox", normalizedClip), Options{Width: 24, Height: 18})
	if err != nil {
		t.Fatalf("Render(objectBoundingBox nested-transform clip): %v", err)
	}
	want, err := Render(build("userSpaceOnUse", userClip), Options{Width: 24, Height: 18})
	if err != nil {
		t.Fatalf("Render(userSpaceOnUse nested-transform clip): %v", err)
	}
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("objectBoundingBox clip differs from equivalent user-space clip under nested transforms and non-zero viewBox origin")
	}
	// The root viewBox has y-origin 1, so the sibling's device-space
	// bounds are y=[2,4). Sample row 3 rather than the outside row 4.
	sibling := color.NRGBAModel.Convert(got.At(21, 3)).(color.NRGBA)
	if sibling.B < 150 || sibling.A < 200 {
		t.Fatalf("nested clip state leaked into following sibling: %#v", sibling)
	}
}



 
 // L1159: negative coordinates and very small, but non-zero, curve bounds
 // must remain finite and produce equivalent clip mappings in both spaces.
func TestDrawSVGImageObjectClipHandlesNegativeAndNearDegenerateBezierBounds(t *testing.T) {
	tests := []struct {
		name string
		path string
		viewBox string
		minX, minY, maxX, maxY float64
	}{
		{
			name: "negative-coordinate-cubic-and-quadratic",
			path: "M-8 -6 C-2 -13 4 -1 9 -8 Q1 -3 -8 -6 Z",
			viewBox: "-12 -15 26 22",
			minX: -8, minY: -8.282472940106443, maxX: 9, maxY: -4.875,
		},
		{
			name: "near-degenerate-quadratic-height",
			path: "M0 0 Q2 0.000000015 4 0 Z",
			viewBox: "0 -0.000000002 4 0.00000002",
			minX: 0, minY: 0, maxX: 4, maxY: 0.0000000075,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, h := tc.maxX-tc.minX, tc.maxY-tc.minY
			if !(w > 0 && h > 0 && !math.IsInf(w, 0) && !math.IsInf(h, 0) && !math.IsNaN(w) && !math.IsNaN(h)) {
				t.Fatalf("invalid finite reference box: %g x %g", w, h)
			}
			norm := [][2]float64{{0.12, 0.18}, {0.88, 0.18}, {0.88, 0.82}, {0.12, 0.82}}
			points := make([]string, len(norm))
			for i, p := range norm {
				prefix := "L"
				if i == 0 { prefix = "M" }
				points[i] = fmt.Sprintf("%s%.15g %.15g", prefix, tc.minX+w*p[0], tc.minY+h*p[1])
			}
			userClip := fmt.Sprintf("%s %s %s %s Z", points[0], points[1], points[2], points[3])
			build := func(units, clip string) []byte {
				return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="18" viewBox="%s">
					<defs><clipPath id="c" clipPathUnits="%s"><path d="%s"/></clipPath></defs>
					<path d="%s" fill="#20a040" clip-path="url(#c)"/>
				</svg>`, tc.viewBox, units, clip, tc.path))
			}
			normalizedClip := "M0.12 0.18 L0.88 0.18 L0.88 0.82 L0.12 0.82 Z"
			got, err := Render(build("objectBoundingBox", normalizedClip), Options{Width: 24, Height: 18})
			if err != nil { t.Fatalf("Render(objectBoundingBox): %v", err) }
			want, err := Render(build("userSpaceOnUse", userClip), Options{Width: 24, Height: 18})
			if err != nil { t.Fatalf("Render(userSpaceOnUse): %v", err) }
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("objectBoundingBox and equivalent userSpaceOnUse clips differ for negative or near-degenerate curve bounds")
			}
		})
	}
}
