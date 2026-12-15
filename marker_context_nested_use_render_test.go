package svg2image

import (
	"image/color"
	"testing"
)

func TestMarkerContextFillSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<path id="context-shape" d="M0 -1 L3 0 L0 1 Z" fill="context-fill"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<use href="#nested-instance"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="red" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("nested-use marker context-fill pixel = %#v, want opaque red", got)
	}
}

func TestMarkerContextStrokeSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<path id="context-shape" d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0">
				<use href="#nested-instance"/>
			</marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="blue" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested-use marker context-stroke pixel = %#v, want opaque blue", got)
	}
}


func TestPatternMarkerContextFillSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="2" height="2" fill="red"/></pattern>
			<path id="context-shape" d="M0 -1 L3 0 L0 1 Z" fill="context-fill"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><use href="#nested-instance"/></marker>
		</defs>
		<path d="M1 2 L4 2" fill="url(#paint)" stroke="none" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("nested-use Pattern context-fill pixel = %#v, want opaque red", got)
	}
}

func TestPatternMarkerContextStrokeSurvivesNestedUseInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" width="2" height="2"><rect width="2" height="2" fill="blue"/></pattern>
			<path id="context-shape" d="M0 -1 L3 0 L0 1 Z" fill="context-stroke"/>
			<g id="nested-instance"><use href="#context-shape"/></g>
			<marker id="tip" markerUnits="userSpaceOnUse" orient="auto" refX="0" refY="0"><use href="#nested-instance"/></marker>
		</defs>
		<path d="M1 2 L4 2" fill="none" stroke="url(#paint)" marker-end="url(#tip)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(5, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("nested-use Pattern context-stroke pixel = %#v, want opaque blue", got)
	}
}


func TestUseContextFillUsesComputedUsePaint(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs><rect id="shape" width="2" height="2" fill="context-fill"/></defs>
		<use href="#shape" x="1" y="1" fill="red"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 4, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 || got.A < 240 {
		t.Fatalf("use context-fill pixel = %#v, want opaque red", got)
	}
}

func TestUseContextStrokeUsesComputedUsePaintThroughNestedUse(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<path id="shape" d="M0 1 L4 1" fill="none" stroke="context-stroke" stroke-width="2"/>
			<g id="nested"><use href="#shape"/></g>
		</defs>
		<use href="#nested" x="1" y="1" stroke="blue" fill="none"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 6, 4
	img, err := Render(src, opts)
	if err != nil { t.Fatalf("Render() error = %v", err) }
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 || got.A < 240 {
		t.Fatalf("nested use context-stroke pixel = %#v, want opaque blue", got)
	}
}


func TestUseContextPaintIsIsolatedAcrossSiblingInstances(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><rect id="shape" width="3" height="2" fill="context-fill"/></defs>
		<g>
			<use href="#shape" x="0" y="1" fill="red"/>
			<use href="#shape" x="4" y="1" fill="blue"/>
		</g>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	red := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if red.R < 240 || red.G > 10 || red.B > 10 || red.A < 240 {
		t.Fatalf("first use context-fill pixel = %#v, want opaque red", red)
	}
	blue := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if blue.B < 240 || blue.R > 10 || blue.G > 10 || blue.A < 240 {
		t.Fatalf("second use context-fill pixel = %#v, want opaque blue", blue)
	}
}


func TestUseContextFillPreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="context-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="4" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<rect id="shape" width="4" height="2" fill="context-fill"/>
		</defs>
		<use href="#shape" x="1" y="1" fill="url(#context-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(4, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left context-gradient pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right context-gradient pixel = %#v, want opaque blue-dominant", right)
	}
}

func TestUseContextStrokePreservesGradientPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="context-gradient" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="4" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<path id="shape" d="M0 1 L4 1" fill="none" stroke="context-stroke" stroke-width="2"/>
		</defs>
		<use href="#shape" x="1" y="1" stroke="url(#context-gradient)" />
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(4, 2)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left context-stroke gradient pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right context-stroke gradient pixel = %#v, want opaque blue-dominant", right)
	}
}


func TestUseContextFillObjectBoundingBoxGradientUsesWholeInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="2">
		<defs>
			<linearGradient id="instance-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="multi-shape">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#multi-shape" fill="url(#instance-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 2
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left instance-context gradient pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right instance-context gradient pixel = %#v, want opaque blue-dominant", right)
	}
}


func TestUseContextFillObjectBoundingBoxGradientIncludesReferencedRootTransform(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="2">
		<defs>
			<linearGradient id="transformed-instance-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="transformed-shapes" transform="translate(1 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#transformed-shapes" fill="url(#transformed-instance-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 2
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(2, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left transformed context pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right transformed context pixel = %#v, want opaque blue-dominant", right)
	}
}

func TestUseContextStrokeObjectBoundingBoxGradientUsesWholeInstanceBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="3">
		<defs>
			<linearGradient id="stroke-instance-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="outlined-shapes">
				<rect x="0" y="0" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="0" width="2" height="2" fill="none" stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#outlined-shapes" stroke="url(#stroke-instance-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 8, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(0, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 200 {
		t.Fatalf("left context-stroke pixel = %#v, want red-dominant stroke", left)
	}
	if right.B <= right.R || right.A < 200 {
		t.Fatalf("right context-stroke pixel = %#v, want blue-dominant stroke", right)
	}
}


func TestNestedUseContextFillEstablishesItsOwnInstanceFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<linearGradient id="nested-instance-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="nested-shapes">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="nested-wrapper">
				<use href="#nested-shapes" fill="url(#nested-instance-gradient)"/>
			</g>
		</defs>
		<use href="#nested-wrapper" x="1" y="0" fill="green"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(2, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(8, 1)).(color.NRGBA)
	if left.R <= left.B || left.A < 240 {
		t.Fatalf("left nested context pixel = %#v, want opaque red-dominant", left)
	}
	if right.B <= right.R || right.A < 240 {
		t.Fatalf("right nested context pixel = %#v, want opaque blue-dominant", right)
	}
}


func TestNestedUseInheritedContextFillRetainsOuterGradientFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="3">
		<defs>
			<linearGradient id="outer-frame-gradient">
				<stop offset="0" stop-color="red"/>
				<stop offset="0.25" stop-color="blue"/>
			</linearGradient>
			<g id="nested-pieces">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
			<g id="outer-instance">
				<rect x="0" y="0" width="2" height="2" fill="none"/>
				<use href="#nested-pieces" x="4" fill="context-fill"/>
			</g>
		</defs>
		<use href="#outer-instance" fill="url(#outer-frame-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 14, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	near := color.NRGBAModel.Convert(img.At(4, 1)).(color.NRGBA)
	far := color.NRGBAModel.Convert(img.At(10, 1)).(color.NRGBA)
	if near.R <= near.B || near.A < 240 {
		t.Fatalf("near inherited context pixel = %#v, want red-dominant", near)
	}
	if far.B <= far.R || far.A < 240 {
		t.Fatalf("far inherited context pixel = %#v, want blue-dominant", far)
	}
}


func TestUseContextFillPreservesObjectBoundingBoxPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="3">
		<defs>
			<pattern id="context-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="pattern-context-shapes">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
				<rect x="6" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#pattern-context-shapes" fill="url(#context-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 1)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 240 {
		t.Fatalf("left context Pattern pixel = %#v, want opaque red", left)
	}
	if right.A > 20 {
		t.Fatalf("right context Pattern pixel = %#v, want transparent area outside the shared-frame tile content", right)
	}
}


func TestUseContextStrokePreservesObjectBoundingBoxPatternPaintServer(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="4">
		<defs>
			<pattern id="context-stroke-pattern" patternUnits="objectBoundingBox"
				patternContentUnits="objectBoundingBox" x="0" y="0"
				width="0.5" height="1">
				<rect x="0" y="0" width="0.25" height="1" fill="red"/>
			</pattern>
			<g id="pattern-context-strokes">
				<rect x="0" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
				<rect x="6" y="1" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#pattern-context-strokes" stroke="url(#context-stroke-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 10, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	left := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA)
	right := color.NRGBAModel.Convert(img.At(7, 0)).(color.NRGBA)
	if left.R < 200 || left.G > 30 || left.B > 30 || left.A < 200 {
		t.Fatalf("left context-stroke Pattern pixel = %#v, want red-dominant stroke", left)
	}
	if right.A > 20 {
		t.Fatalf("right context-stroke Pattern pixel = %#v, want transparent area outside shared-frame tile content", right)
	}
}


func TestUseContextFillUserSpaceGradientUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="3">
		<defs>
			<linearGradient id="use-user-space-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="translated-context-target" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#translated-context-target" fill="url(#use-user-space-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 3
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	// The referenced root's translate moves the geometry, but it must not
	// rebase a userSpaceOnUse context paint away from the <use> context.
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 240 {
		t.Fatalf("translated context userSpace gradient pixel = %#v, want padded blue", got)
	}
}


func TestUseContextStrokeUserSpaceGradientUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<linearGradient id="use-user-space-stroke-gradient" gradientUnits="userSpaceOnUse"
				x1="1" y1="0" x2="3" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<g id="translated-context-stroke-target" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="none"
					stroke="context-stroke" stroke-width="1"/>
			</g>
		</defs>
		<use href="#translated-context-stroke-target" stroke="url(#use-user-space-stroke-gradient)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 0)).(color.NRGBA)
	if got.B < 200 || got.R > 30 || got.G > 30 || got.A < 200 {
		t.Fatalf("translated context userSpace stroke pixel = %#v, want padded blue", got)
	}
}

func TestUseContextFillUserSpacePatternUsesUseCoordinateSystem(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4">
		<defs>
			<pattern id="use-user-space-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="1" y="0" width="2" height="2">
				<rect x="1" y="0" width="1" height="2" fill="red"/>
			</pattern>
			<g id="translated-pattern-target" transform="translate(4 0)">
				<rect x="0" y="0" width="2" height="2" fill="context-fill"/>
			</g>
		</defs>
		<use href="#translated-pattern-target" fill="url(#use-user-space-pattern)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 12, 4
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(5, 1)).(color.NRGBA)
	if got.R < 200 || got.G > 30 || got.B > 30 || got.A < 240 {
		t.Fatalf("translated context userSpace Pattern pixel = %#v, want red", got)
	}
}
