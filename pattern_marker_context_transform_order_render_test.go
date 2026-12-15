package svg2image

import (
	"bytes"
	"testing"
)

// These cases exercise the non-commuting order of Pattern transforms while a
// paint server is forwarded through Marker context paint. The host group has a
// non-uniform scale and translation, so swapping the transform-list order
// changes the sampled Pattern phase.
func renderMarkerContextPatternTransformOrder(t *testing.T, paintAttribute, patternTransform string) []byte {
	t.Helper()
	definition := `<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="3" patternTransform="` + patternTransform + `"><rect width="2" height="3" fill="red"/></pattern>
		<pattern id="derived" href="#base"/>`
	return renderTransformedMultiHostUserSpacePatternFixture(t, definition, paintAttribute)
}

func TestMarkerContextFillPatternTransformListOrderIsObservable(t *testing.T) {
	translateThenScale := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "translate(1 0) scale(2 1)")
	scaleThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "scale(2 1) translate(1 0)")
	assertPatternPixelsHaveColor(t, translateThenScale, 255, 0, 0, "context-fill translate then scale")
	assertPatternPixelsHaveColor(t, scaleThenTranslate, 255, 0, 0, "context-fill scale then translate")
	if bytes.Equal(translateThenScale, scaleThenTranslate) {
		t.Fatal("non-commuting Pattern transform-list orders produced identical Marker context-fill output")
	}
}

func TestMarkerContextStrokePatternTransformListOrderIsObservable(t *testing.T) {
	translateThenScale := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "translate(1 0) scale(2 1)")
	scaleThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "scale(2 1) translate(1 0)")
	assertPatternPixelsHaveColor(t, translateThenScale, 255, 0, 0, "context-stroke translate then scale")
	assertPatternPixelsHaveColor(t, scaleThenTranslate, 255, 0, 0, "context-stroke scale then translate")
	if bytes.Equal(translateThenScale, scaleThenTranslate) {
		t.Fatal("non-commuting Pattern transform-list orders produced identical Marker context-stroke output")
	}
}


func TestMarkerContextFillPatternShearTranslationOrderIsObservable(t *testing.T) {
	shearThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "skewX(25) translate(1 0)")
	translateThenShear := renderMarkerContextPatternTransformOrder(t,
		`fill="url(#derived)" stroke="none"`, "translate(1 0) skewX(25)")
	assertPatternPixelsHaveColor(t, shearThenTranslate, 255, 0, 0, "context-fill skewX then translate")
	assertPatternPixelsHaveColor(t, translateThenShear, 255, 0, 0, "context-fill translate then skewX")
	if bytes.Equal(shearThenTranslate, translateThenShear) {
		t.Fatal("non-commuting skew/translation Pattern transforms produced identical Marker context-fill output")
	}
}

func TestMarkerContextStrokePatternShearTranslationOrderIsObservable(t *testing.T) {
	shearThenTranslate := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "skewX(25) translate(1 0)")
	translateThenShear := renderMarkerContextPatternTransformOrder(t,
		`fill="none" stroke="url(#derived)" stroke-width="2"`, "translate(1 0) skewX(25)")
	assertPatternPixelsHaveColor(t, shearThenTranslate, 255, 0, 0, "context-stroke skewX then translate")
	assertPatternPixelsHaveColor(t, translateThenShear, 255, 0, 0, "context-stroke translate then skewX")
	if bytes.Equal(shearThenTranslate, translateThenShear) {
		t.Fatal("non-commuting skew/translation Pattern transforms produced identical Marker context-stroke output")
	}
}
