# SVG 1.1 / SVG 2 Feature Coverage Inventory

This inventory tracks implementation evidence, not a claim of complete SVG conformance. A feature is marked **covered (targeted)** only when the named tests exercise the listed behavior. It does not imply complete coverage of the corresponding specification chapter. **Not inventoried** means that a systematic implementation audit has not yet been completed.

## Reference and XML foundation

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| XML namespace scope and prefix shadowing | Covered (targeted) | `xml_namespace_scope_test.go`, `xml_namespace_render_test.go` | Expand malformed namespace declaration and XML Namespaces conformance cases |
| Reserved XML / XMLNS namespace bindings | Covered (targeted) | `xml_namespace_reserved_scope_test.go` | Audit all Namespaces in XML 1.0 edge conditions |
| QName lexical validation and closing-tag matching | Covered (targeted) | `xml_raw_namespace_prefix_test.go` | Compare parser behavior systematically with XML 1.0 Name productions |
| XLink href namespace identity and alternate prefixes | Covered (targeted) | `reference_href_namespace_matrix_test.go`, `xlink_href_namespace_test.go` | Add feImage/use consumer-level prefix rebinding cases |
| SVG 2 href versus XLink fallback precedence | Covered (targeted) | `use_href_empty_precedence_test.go`, `gradient_href_precedence_test.go`, `pattern_href_precedence_test.go`, `filter_href_attribute_precedence_test.go` | Expand consumer matrix to all href-bearing elements |
| CSS URL tokenization and escapes | Covered (targeted) | `url_reference_tokenizer_test.go`, `url_reference_css_unicode_escape_test.go` | Continue with comments, escaped delimiters, bad strings, and full CSS Syntax conformance |
| CSS URL consumer resolution | Covered (targeted) | `url_reference_marker_render_test.go`, `url_reference_clip_render_test.go`, `url_reference_mask_render_test.go`, `url_reference_filter_render_test.go`, `url_reference_css_unicode_consumer_render_test.go` | Expand malformed-reference behavior to each consumer |
| URI percent-encoded fragment identifiers | Covered (targeted) | `url_reference_tokenizer_test.go`, `filter_feimage_percent_encoded_fragment_render_test.go` | Add consumer-level malformed-percent and normalization matrix |
| feImage fragment and href behavior | Covered (targeted) | `filter_feimage_fragment_uri_test.go`, `filter_feimage_reference_target_type_test.go`, `filter_feimage_empty_href_precedence_render_test.go` | Audit external resources, data URLs, and complete SVG image source semantics |

## CSS selector syntax and matching — targeted increments

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| CSS Syntax whitespace tokenization for class tokens, `[attr~=value]`, attribute flags, and `:nth-child(... of ...)` | Regression authored; unverified | `engine.go` — `cssWhitespaceFields`; `color_test.go` — `TestCSSWhitespaceFieldsIncludeFormFeed`, `TestCSSNthOfClauseWhitespace`, `TestCSSAttributeSelectorFlagParsing` | Execute focused and full CSS selector tests; continue the complete selector grammar and namespace audit |

## Not yet inventoried

The following SVG feature families have not yet been systematically compared against SVG 1.1 and SVG 2. No completeness percentage is assigned until each family has a traceable feature list and test evidence.

- Shapes, paths, path data grammar, and geometry edge cases
- Coordinate systems, viewports, viewBox, and preserveAspectRatio
- Painting, stroke geometry, markers, and paint order
- Gradients, patterns, clipping paths, and masks beyond reference parsing
- Text layout, fonts, text anchoring, and text-on-path
- Filters and individual filter primitives
- Embedded and external images
- CSS presentation attributes, stylesheets, selectors, and inheritance
- Animation and declarative interaction
- Scripting, linking, metadata, and accessibility-related elements
- SVG 2 additions and changed processing rules

## Coverage policy

1. Keep specification support distinct from implementation behavior and test coverage.
2. Use **covered (targeted)** only for a bounded behavior with a named regression test.
3. Use **partial** when a feature is implemented but known syntax or semantics remain untested or unsupported.
4. Use **unsupported** only after checking the implementation, not merely because no test was found.
5. Do not calculate a percentage from test count. Build a finite, referenced feature checklist first, then report both feature-level and test-level coverage.


## Filter dependency and region analysis

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter/primitive region intersection and producer subregion propagation | Covered (targeted) | `filter_dependency_plan_test.go`, `filter_primitive_required_input_bounds_test.go` | Execute tests; compare nested viewport/transform behavior with renderer output |
| Reverse input dependency bounds for offset, blur, morphology, convolution, displacement, and drop shadow | Covered (targeted) | `filter_primitive_required_input_bounds_test.go`, `filter_dependency_plan_test.go` | Complete unsupported/global dependency and secondary-input matrix; retain full-region fallback where unproven |
| Enclosing plus target-local affine transform composition in region analysis | Covered (targeted) | `filter_dependency_plan_test.go` | Add nested SVG viewport, group, and use Render parity fixtures |
| Global dependency fallback for feTile producer chains | Covered (targeted) | `filter_dependency_plan_test.go` | Audit all primitives and secondary input slots; do not integrate allocation until proven |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter output clipped by nested SVG viewport overflow | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add transformed viewport and use-instance parity cases |
| Filter output with nested SVG `overflow="visible"` | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Verify transformed overflow-visible behavior and outer viewport clipping |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter output clipped by translated nested SVG viewport | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add rotated/skewed and non-commuting transform cases |
| Filter output with translated nested SVG `overflow="visible"` | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Verify `use`-instantiated viewports and combined Mask/clipPath ordering |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter output clipped by rotated nested SVG viewport | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add transformed-ancestor, skew, and arbitrary-angle cases |
| Filter output with rotated nested SVG `overflow="visible"` | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Verify combined Mask/clipPath ordering and `use`-instantiated viewports |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter output through rotated nested viewport under translated parent | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; cover non-commuting parent/child transforms and Mask/clipPath composition |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter output through nested viewport with parent rotation and child translation | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add Filter + Mask + clipPath composition and direct-versus-`use` parity |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter output constrained by Mask, clipPath, and nested SVG viewport | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add transformed Mask/clip coordinate mapping and direct-versus-`use` parity |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter + Mask + clipPath + nested viewport under translated ancestor | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add rotated ancestor and transformed mask-content coordinate cases |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Filter + Mask + clipPath + nested viewport under rotated ancestor | Covered (targeted) | `filter_nested_svg_viewport_render_test.go` | Execute test; add direct-versus-`use` parity and broader mask coordinate-unit matrix |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Direct versus symbol-`use` nested SVG Filter + Mask + clipPath pixel parity | Covered (targeted) | `use_transformed_nested_svg_filter_clip_render_test.go` | Execute test; add transformed `<use>`, alternate viewBox scaling, and mask/clip unit variants |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Transformed symbol-`use` with non-1:1 viewBox mapping and Filter + Mask + clipPath parity | Covered (authored; unexecuted) | `use_nested_svg_nondefault_viewbox_effect_parity_render_test.go` | Execute test; add non-commuting affine transforms, slice/edge alignment, symbol geometry overrides, and mask/clip unit variants |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Non-commuting rotate + skew + translate transform list in direct versus symbol-`use` nested SVG parity | Covered (authored; unexecuted) | `use_nested_svg_nondefault_viewbox_effect_parity_render_test.go` — `TestNonCommutingAffineUseMatchesDirectNestedSVGEffects` | Execute and review transform order/pixel mapping; add reflection, non-uniform scale, transform-origin, slice alignment, and symbol geometry overrides |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Direct versus symbol-`use` parity for `preserveAspectRatio="xMaxYMax slice"` with Filter + Mask + clipPath | Covered (authored; unexecuted) | `use_nested_svg_nondefault_viewbox_effect_parity_render_test.go` — `TestUseSymbolViewBoxSliceAlignmentMatchesDirectNestedSVGEffects` | Execute; add remaining slice alignments, meet/none matrix, transformed slice, and symbol width/height overrides |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Symbol width/height geometry defaults with explicit use width/height override | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUseSymbolGeometrySizeDefaultsAndUseOverrides` | Execute; add width-only/height-only, percentage, zero/negative, CSS/XML attribute precedence, and viewBox alignment cases |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Single-axis use width or height override while retaining the other symbol geometry dimension | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUseSymbolGeometrySingleAxisOverridesPreserveOtherSymbolDimension` | Execute; add percentage, zero/negative, CSS/XML precedence, and viewBox alignment variants |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Symbol percentage width/height defaults resolved against the containing SVG viewport | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUseSymbolPercentageGeometryDefaultsResolveAgainstContainingViewport` | Execute and verify percentage basis; add percentage use overrides, nested viewport bases, and zero/negative dimensions |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Zero width or height on a symbol use instance suppresses that instance only | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUseSymbolZeroWidthOrHeightDisablesInstanceRendering` | Execute; add negative-value ignored/fallback tests and verify independent instance rendering |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Negative use width/height values are ignored and referenced symbol dimensions remain effective | Implemented; regression test authored (unexecuted) | `engine.go` — `validUseViewportDimensionOverride`; `use_symbol_geometry_size_override_test.go` — `TestUseSymbolNegativeDimensionsAreIgnoredAndSymbolDefaultsRemain` | Execute; verify malformed and unit-bearing values, negative percentages, and nested symbol viewport behavior |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Percentage width/height on symbol use overrides resolve once against the containing viewport; negative percentages are ignored | Implemented; regression test authored (unexecuted) | `engine.go` — single-pass nested viewport dimensions; `use_symbol_geometry_size_override_test.go` — `TestUseSymbolPercentageOverridesResolveOnceAndNegativePercentagesAreIgnored` | Execute symbol/use and nested-SVG suites; cover percentage offsets, nested viewport bases, CSS geometry interactions, and additional supported length units |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `<use>` percentage x/y positions resolve against the containing viewport | Implemented; regression test authored (unexecuted) | `engine.go` — use instance translation from active viewport dimensions; `use_symbol_geometry_size_override_test.go` — `TestUseSymbolPercentageXAndYResolveAgainstContainingViewport` | Execute; verify nearest ancestral viewport with nested SVG/viewBox, CSS geometry properties, and transforms/effects |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `<use>` percentage x/y resolves in the nearest nested SVG viewport user coordinate system | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUsePercentagePositionUsesNearestNestedSVGViewBox` | Execute; add non-zero viewBox origins, transformed nested viewports, and CSS geometry-property interactions |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `<use>` percentage x/y inside nested SVG with non-zero viewBox origin uses viewBox width/height as percentage basis and applies viewBox translation | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUsePercentagePositionWithNonZeroNestedViewBoxOrigin` | Execute; test transformed ancestor/nested viewport combinations, clipping, and CSS geometry properties |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Percentage `<use>` positioning composes with nested SVG and ancestor translations | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUsePercentagePositionComposesWithNestedSVGTransform` | Execute; add rotate/skew and clipping-edge cases; test ordinary referenced SVG width/height semantics |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Percentage `<use>` x/y positioning composes with ancestor rotate and skew transforms | Covered (authored; unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestUsePercentagePositionComposesWithRotateAndSkewTransforms` | Execute; verify matrix/raster boundaries, nested viewport clipping, and ordinary referenced graphics-element width/height semantics |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested SVG viewport clips descendant overflow by default; `overflow="visible"` disables the clip | Regression test authored (unexecuted); implementation path exists | `engine.go` — `compositeNestedSVGViewport`; `use_symbol_geometry_size_override_test.go` — `TestNestedSVGViewportClipsOverflowByDefaultAndHonorsVisible` | Execute; cover transformed edges, explicit hidden/scroll, and root SVG overflow distinction |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `<use>` width/height do not resize an ordinary referenced graphics element | Regression test authored (unexecuted); current dispatch appears to preserve native geometry | `engine.go` — width/height override is scoped to `target.name == "symbol"`; `use_symbol_geometry_size_override_test.go` — `TestUseWidthAndHeightDoNotResizeReferencedGraphicsElement` | Execute; test CSS geometry properties, zero/negative dimensions, and nested use chains |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` referencing another `<use>` preserves the inner symbol viewport and ignores outer width/height | Regression test authored (unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions` | Execute; cover percentage dimensions, transforms, and inherited context styles/paints |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested-use percentage x/y and symbol width/height resolve against containing viewport | Regression test authored (unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport` | Execute; cover transforms and inherited context paint/style through nested references |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` transform and x/y matrices compose through an inner `<use>` into a symbol instance | Regression test authored (unexecuted) | `use_symbol_geometry_size_override_test.go` — `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder` | Execute; cover context-fill/context-stroke and computed style inheritance |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` propagates inherited computed fill/stroke to descendant `context-fill`/`context-stroke` | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestNestedUseInheritsComputedPaintForContextFillAndContextStroke` | Execute; cover nearest-use override, explicit inner paints, paint-server references, and other inherited properties |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` context paints resolve from the nearest use with explicit computed fill/stroke | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestNestedUseContextPaintUsesNearestExplicitUsePaint` | Execute; cover paint-server references, opacity, CSS cascade, and context-frame transforms |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `<use>` context-fill preserves a referenced linearGradient paint server | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestNestedUseContextFillPreservesGradientPaintServer` | Execute; cover context-stroke, userSpaceOnUse transforms, inherited gradients, and nested instances |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `<use>` context-stroke preserves a referenced linearGradient paint server | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestNestedUseContextStrokePreservesGradientPaintServer` | Execute; verify userSpaceOnUse frames, transformed instances, and gradient inheritance |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `context-fill` with `gradientUnits="userSpaceOnUse"` through translated `<use>` | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestUseContextFillUserSpaceGradientTracksUseTranslation` | Execute; cover nested use, rotation/scale, and context-stroke |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` preserves outer userSpaceOnUse context-fill transform under translation and scaling | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestNestedUseContextFillUserSpaceGradientPreservesOuterTransform` | Execute; cover rotation and context-stroke; verify coordinate semantics against SVG 2 |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `context-fill` userSpaceOnUse gradient follows rotated `<use>` transform | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestUseContextFillUserSpaceGradientFollowsRotation` | Execute; confirm sampling/orientation; add rotated context-stroke and Pattern cases |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `context-stroke` userSpaceOnUse gradient follows rotated `<use>` transform | Regression test authored (unexecuted) | `nested_use_context_paint_inheritance_test.go` — `TestUseContextStrokeUserSpaceGradientFollowsRotation` | Execute; verify stroke coverage and gradient orientation; add Pattern context-fill/context-stroke cases |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` preserves Pattern paint server through `context-fill` | Regression test authored (unexecuted) | `use_context_paint_pattern_fill_stroke_render_test.go` — `TestNestedUseContextFillPreservesPatternPaintServer` | Execute; add nested context-stroke and transformed Pattern coordinate-frame cases |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` preserves Pattern paint server through `context-stroke` | Regression test authored (unexecuted) | `use_context_paint_pattern_fill_stroke_render_test.go` — `TestNestedUseContextStrokePreservesPatternPaintServer` | Execute; cover translated/rotated instances and Pattern `patternTransform` composition |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Translated nested `<use>` preserves userSpaceOnUse Pattern phase through `context-fill` | Regression test authored (unexecuted) | `use_context_paint_pattern_fill_stroke_render_test.go` — `TestNestedUseContextFillPatternTracksTranslatedInstance` | Execute; add rotated context-stroke Pattern and non-commuting transform composition |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Rotated nested `<use>` preserves userSpaceOnUse Pattern phase through `context-stroke` | Regression test authored (unexecuted) | `use_context_paint_pattern_fill_stroke_render_test.go` — `TestNestedUseContextStrokePatternTracksRotatedInstance` | Execute; verify raster coverage and add non-commuting `patternTransform`/instance transform cases |

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested context-fill Pattern combines `patternTransform`, nested-use scale, and outer-use translation | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestNestedUseContextFillPatternComposesPatternAndUseTransforms` | Execute; verify sample mapping; add non-commuting rotation/skew and context-stroke counterpart |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Nested `<use>` context-fill/context-stroke Pattern paint matches direct paint under non-commuting Pattern and instance transforms | Regression tests authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestNestedUseContextFillPatternNonCommutingTransformsMatchDirectPaint`, `TestNestedUseContextStrokePatternNonCommutingTransformsMatchDirectPaint` | Execute exact pixel-parity comparisons; audit patternTransform list order, nested viewports, and renderer parity |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Pattern `patternTransform` inheritance and local override through `href` | Regression tests authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefInheritsPatternTransformFromReferencedPattern`, `TestPatternHrefLocalPatternTransformOverridesReferencedValue` | Execute; audit transform-list parsing/order and inherited attributes across Pattern reference chains |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Multi-hop Pattern `href` inherits tile geometry, content children, and `patternTransform` | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefMultiHopInheritsTransformGeometryAndChildren` | Execute; add intermediate/leaf override precedence and compare with SVG 2/reference renderer |
| Mutual Pattern `href` cycles terminate without recursive rendering or partial paint | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefCycleTerminatesWithoutPainting` | Execute; verify self-cycle, longer cycles, depth boundary, and invalid/external references |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Pattern href intermediate node overrides inherited width and patternTransform | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefIntermediateNodeOverridesInheritedAttributes` | Execute; test each Pattern attribute independently and compare reference output |
| Pattern href leaf patternTransform overrides values from all ancestors | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefLeafOverridesIntermediatePatternTransform` | Execute; verify transform-list parsing and attribute-presence semantics |
| Pattern href leaf children replace inherited Pattern content | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefLeafChildrenReplaceInheritedPatternContent` | Execute; cover multiple children and non-graphics children |
| Pattern href intermediate children replace base content and flow to empty leaf | Regression test authored (unexecuted) | `use_context_paint_pattern_transform_nested_href_render_test.go` — `TestPatternHrefMiddleChildrenReplaceBasePatternContent` | Execute; verify content selection at every chain depth |


| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| Pattern href `patternUnits` independent override | Regression test authored (unexecuted) | `TestPatternHrefPatternUnitsOverridesIndependently` | Execute with mixed units and objectBoundingBox targets |
| Pattern href `patternContentUnits` independent override | Regression test authored (unexecuted) | `TestPatternHrefPatternContentUnitsOverridesIndependently` | Execute with viewBox and mixed coordinate systems |
| Pattern href independent `x` override | Regression test authored (unexecuted) | `TestPatternHrefXOverrideDoesNotChangeOtherGeometry` | Execute; add percentage and invalid values |
| Pattern href independent `y` override | Regression test authored (unexecuted) | `TestPatternHrefYOverrideDoesNotChangeOtherGeometry` | Execute; add percentage and invalid values |
| Pattern href independent `width` override | Regression test authored (unexecuted) | `TestPatternHrefWidthOverrideDoesNotChangeOtherGeometry` | Execute; cover zero, negative, and malformed lengths |
| Pattern href independent `height` override | Regression test authored (unexecuted) | `TestPatternHrefHeightOverrideDoesNotChangeOtherGeometry` | Execute; cover zero, negative, and malformed lengths |


### L313 — Pattern units and geometry inheritance (2026-12-16)

The six rows immediately above this heading record independent href override regressions for `patternUnits`, `patternContentUnits`, `x`, `y`, `width`, and `height`. All are authored but unexecuted; no pass status or conformance percentage is inferred from their presence.


### L314 — Pattern multi-hop and coordinate-system boundary coverage

| Area | Status | Evidence | Remaining work |
|---|---|---|---|
| Mixed per-hop Pattern attribute overrides | Regression test authored (unexecuted) | `TestPatternHrefMultiHopMixedAttributeOverrides` | Execute and compare against a reference renderer |
| Inherited Pattern viewBox with leaf patternContentUnits override | Regression test authored (unexecuted) | `TestPatternHrefInheritedViewBoxOverridesPatternContentUnits` | Execute viewBox/PAR matrix |
| userSpaceOnUse percentage geometry through href | Regression test authored (unexecuted) | `TestPatternHrefUserSpacePercentGeometryInheritsAndResolvesInViewport` | Execute with nested viewports and non-zero viewBox origins |
| Self-contained Pattern with external href | Regression test authored (unexecuted) | `TestPatternHrefExternalReferenceDoesNotDisableSelfContainedPattern` | Verify external resource policy and fail-closed cases |


### L315 — Pattern href fallback and failure boundaries

| Area | Status | Evidence | Remaining work |
|---|---|---|---|
| Missing local Pattern target preserves own drawable content | Regression test authored (unexecuted) | `TestPatternHrefMissingLocalTargetPreservesOwnContent` | Execute and verify fallback semantics |
| Self-referential self-contained Pattern | Regression test authored (unexecuted) | `TestPatternHrefSelfReferencePreservesOwnContent` | Execute with partially templated self-reference |
| Legacy XLink href fallback | Regression test authored (unexecuted) | `TestPatternHrefLegacyXLinkUsedWhenSVG2HrefAbsent` | Verify namespace parsing and reference behavior |
| Explicit empty SVG 2 href precedence | Regression test authored (unexecuted) | `TestPatternHrefEmptySVG2HrefDoesNotFallBackToXLink` | Execute with href presence/absence matrix |


### L316 — Pattern geometry boundaries

| Conformance case | Status | Regression |
|---|---|---|
| objectBoundingBox percentages equal corresponding fractions | Authored, unexecuted | `TestPatternObjectBoundingBoxPercentagesMatchFractions` |
| Negative objectBoundingBox x offset is permitted | Authored, unexecuted | `TestPatternNegativeObjectBoundingBoxOffsetIsAllowed` |
| Zero tile width disables painting | Authored, unexecuted | `TestPatternZeroWidthDisablesPainting` |
| Negative tile height invalidates Pattern | Authored, unexecuted | `TestPatternNegativeHeightDisablesInvalidPattern` |


### L317 — Href-inherited viewport-relative Pattern geometry

| Case | Status | Evidence |
|---|---|---|
| One href-inherited percentage Pattern reused across different nested viewBox extents | Authored, unexecuted | `TestPatternHrefInheritedPercentagesResolvePerNestedViewport` |
| Non-zero viewBox origin, meet/slice, transformed nested viewport | Existing targeted tests | `pattern_nested_viewport_xy_percent_test.go`, `pattern_nested_viewport_percent_meet_slice_render_test.go`, `pattern_transformed_nested_viewport_percent_render_test.go` |
| Multi-level viewBox and preserveAspectRatio inheritance | Existing targeted tests | `pattern_href_multilevel_viewbox_render_test.go`, `pattern_href_multilevel_viewbox_content_units_test.go` |


### L318 — Reverse-order Pattern viewBox inheritance

| Case | Status | Evidence |
|---|---|---|
| Base content + middle viewBox override + leaf preserveAspectRatio override | Authored, unexecuted | `TestPatternHrefLeafPreserveAspectRatioOverridesMiddleViewBox` |
| Base viewBox + middle preserveAspectRatio override across multi-hop href | Existing targeted test | `TestPatternHrefMultiLevelViewBoxAndPreserveAspectRatioRender` |


### L319 — Negative Pattern viewBox fallback

| Case | Status | Evidence |
|---|---|---|
| Negative viewBox width treated as absent | Authored, unexecuted | `TestPatternNegativeViewBoxExtentActsAsUnspecified/negative_width` |
| Negative viewBox height treated as absent | Authored, unexecuted | `TestPatternNegativeViewBoxExtentActsAsUnspecified/negative_height` |
| Contextual patternContentUnits restored when negative viewBox is ignored | Authored, unexecuted | `TestPatternNegativeViewBoxExtentFallsBackToContextualContentUnits` |
| Zero viewBox width/height still disables rendering | Existing behavior retained in `patternViewBoxTransform`; no behavior change in this increment | |


### L320 — Pattern preserveAspectRatio grammar

| Case | Status | Evidence |
|---|---|---|
| Removed `defer` keyword falls back to initial value | Authored, unexecuted | `TestPatternInvalidPreserveAspectRatioUsesInitialValue/removed_defer_keyword` |
| Invalid mode falls back to initial value | Authored, unexecuted | `TestPatternInvalidPreserveAspectRatioUsesInitialValue/invalid_meet-or-slice_keyword` |
| Extra tokens fall back to initial value | Authored, unexecuted | `TestPatternInvalidPreserveAspectRatioUsesInitialValue/too_many_tokens` |
| `none slice` behaves like `none` | Authored, unexecuted | `TestPatternPreserveAspectRatioNoneIgnoresMeetOrSlice` |


### Test organization — Pattern href files

| Consolidated file | Former files merged | Scope |
|---|---:|---|
| `pattern_href_inheritance_test.go` | 7 | Attribute/style/content inheritance and coordinate modes |
| `pattern_href_references_test.go` | 9 | Reference validity, precedence, cycles, depth and fallback |
| `pattern_href_transforms_test.go` | 3 | CSS and multi-level transforms |
| `pattern_href_multilevel_viewbox_render_test.go` | 1 absorbed | viewBox, preserveAspectRatio, content units and recent edge cases |

Twenty-one original small files are reduced to four cohesive test files. Test cases were moved, not intentionally deleted. Compilation and test execution remain pending.


### Test organization — Pattern viewBox slice files

| Consolidated file | Former files merged | Scope |
|---|---:|---|
| `pattern_viewbox_slice_geometry_test.go` | 8 | Alignment, clipping, mask/filter/clipPath composition, nested content transform |
| `pattern_viewbox_slice_render_test.go` | 8 | Slice rendering, tile geometry, scale, nested transforms, rotated/skewed targets |

Pattern href + viewBox slice cleanup now groups 37 formerly fragmented files into 6 cohesive files. Tests remain unexecuted.

## S0 normative inventory seed — paths and basic shapes (L407, 2026-12-16)

Bounded source audit against SVG 1.1 Second Edition Chapter 8 (Paths) and Chapter 9 (Basic Shapes), with SVG 2 Geometry Properties tracked as a separate delta. Existing implementation traces are in `engine.go`; current focused test evidence is grouped in `path_parser_test.go` and `geometry_bounds_test.go`.

| Feature slice | Status | Evidence | Remaining normative gap |
|---|---|---|---|
| Path command families M/L/H/V/C/S/Q/T/A/Z | Partial | `path_parser_test.go`, `geometry_bounds_test.go` | Arc flags, repeated groups, separators, close-path state, degenerate segments |
| Rect geometry | Partial | `geometry_bounds_test.go` and `renderNodeContent` | Radius clamping, percentage lengths, rendered geometry / analytical bounds parity |
| Circle / ellipse geometry | Partial | `geometry_bounds_test.go` | Percentage basis, zero radii, negative-value handling and raster edge cases |
| Line geometry | Partial | `geometry_bounds_test.go` | Zero-length cap and marker interactions |
| Polyline / polygon geometry | Partial | `geometry_bounds_test.go` | Points grammar, malformed pairs, implicit closure and fill semantics |

These are clause inventory rows, not acceptance claims. Full test execution and independent-renderer comparison remain outstanding.


## L408 — Coordinate systems / viewBox / transforms (2026-12-16)

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| viewBox syntax and finite four-number parsing | Partial | `parseViewBox`; `viewbox_parser_test.go` | Full normative invalid-value behavior and root/nested rendering integration |
| preserveAspectRatio alignment keywords | Partial | `parsePreserveAspectRatio`; `viewbox_parser_test.go` | `defer` applicability and element-specific behavior |
| preserveAspectRatio meet/slice/none mapping | Partial | New all-nine-alignment matrix cases in `viewbox_parser_test.go` | Clipping and integration behavior across all destination bounds |
| Nested SVG viewport size/origin | Partial | `nestedSVGViewportSizeInParent`; `nestedSVGViewportOrigin` | Unit suffixes, negative/malformed dimensions, transformed parent percentage basis |
| Transform list composition | Partial | `transform_test.go` | SVG 2 transform property/origin and full rendering interactions |

No overall SVG coverage percentage is inferred from these bounded rows.



## L409 — Nested SVG length resolution

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Absolute CSS/SVG length units in nested viewport helpers | Implemented in source; new regression coverage | `number`; `nestedSVGLength`; `engine_viewport_test.go` | Test execution and integration across all geometry consumers |
| Nested viewport percentage width/height and x/y | Partial | `nestedSVGViewportSizeInParent`; `nestedSVGViewportOrigin` | Rotated/skewed containing block basis and integration-level clipping |
| Context-dependent CSS units (`em`, `rem`, `vw`, `vh`) | Unsupported in this helper | `nestedSVGLength` fallback behavior | Requires font-size / CSS viewport context |
| `preserveAspectRatio defer` | Legacy syntax extension | `parsePreserveAspectRatio`; `viewbox_parser_test.go` | Strict SVG 2 mode/version policy; SVG 2 removes `defer` |

Do not count new unexecuted regression cases as verified runtime conformance.



## L410 — Nested SVG clipping integration

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Nested SVG viewport clipping under rotation | Regression added; unverified | `compositeNestedSVGViewport`; `engine_viewport_test.go` L410 | Test execution; skew/reflection and nested transform combinations |
| `overflow="visible"` bypasses viewport clipping | Regression added; unverified | `renderNode` clipping condition; `engine_viewport_test.go` L410 | Verify all opacity/filter/layer paths |
| Missing viewport-context fallback under affine parent | Partial / known gap | `nestedSVGParentViewportSize` | Reconstructing containing viewport from destination bounds is not reliable for rotation/skew; propagate viewport context instead |

Do not count these unexecuted integration tests as verified conformance.



## L411 — `<use>` viewport coordinate integration

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| `<use>` x/y percentage against active viewport | Regression added; unverified | `renderNodeContent` use branch; `engine_viewport_test.go` L411 | Nested viewport and nested `<use>` chains |
| `<use>` x/y absolute unit conversion | Regression added; unverified | `nestedSVGLength`; `engine_viewport_test.go` L411 | Additional units and invalid-value behavior at rendering boundary |
| `<use>` node transform composition | Regression added; unverified | `multiplyFiniteMatrices`; `engine_viewport_test.go` L411 | Transform ordering across symbol viewports and nested SVG |
| Missing viewport-context fallback under skew | Partial / known gap | `nestedSVGParentViewportSize` | Propagate explicit viewport context instead of inferring from destination bounds |

Do not count these unexecuted integration tests as verified conformance.



## L412 — `<use>`-instantiated symbol viewport

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Absolute `use` width/height overrides for symbol | Regression added; unverified | `engine.go` symbol clone path; `engine_viewport_test.go` L412 | Intrinsic symbol dimension defaults and invalid overrides |
| Percentage `use` width/height against containing viewport | Regression added; unverified | `validUseViewportDimensionOverride`; `nestedSVGLength`; L412 test | Nested `<use>` / nested viewport references |
| Symbol `viewBox` meet alignment in use instance | Regression added; unverified | Symbol clone to `svg`; `nestedSVGViewportMatrix`; L412 test | `slice`, `none`, preserveAspectRatio variants and clipping integration |

These unexecuted tests are evidence targets, not verified conformance. The affine missing-context fallback remains Partial.



## L413 — Nested use context and override validation

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Nested `<use>` percentage coordinates inside symbol viewBox | Regression added; unverified | `TestNestedUseSymbolViewportContextRestores` | Additional nested viewport and transformed parent combinations |
| Viewport context restoration after symbol instance | Regression added; unverified | Same test; `pushViewport` scoped restore | Error-path and referenced-document boundary tests |
| Use width/height override validation | Helper regression added; unverified | `TestUseViewportDimensionOverrideValidation` | Exact SVG 2 normative algorithm and intrinsic symbol dimension defaults |
| Zero viewport override rendering | Existing viewport path; unverified | `nestedSVGViewportMatrix` zero-size suppression | Spec-level distinction between invalid value and valid zero-sized viewport |

The new tests are unexecuted and must not be counted as verified protocol conformance. The missing-context affine fallback under skew remains Partial.



## L414 — SVG path arc degeneracy

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Zero x/y radius converts an elliptical arc to a line for every flag combination | Regression added; unverified | TestSVGArcDegenerateRenderingMatchesLineAndNoOp in path_parser_test.go | Execute focused/full Go tests; compare pixel output with an independent renderer |
| Coincident arc endpoints contribute no segment for every flag combination | Regression added; unverified | Same consolidated render-equivalence test | Execute and verify marker behavior at coincident endpoints |

These are authored regressions only; no runtime pass or global SVG coverage percentage is claimed.


## L415 — Compact SVG path arc flags

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Adjacent large-arc and sweep flags | Regression added; unverified | TestSVGArcCompactFlagTokenization in path_parser_test.go | Execute focused/full Go tests |
| Flag immediately followed by positive or signed coordinate | Regression added; unverified | Same test, compact-vs-expanded geometry | Additional comma/whitespace boundary cases |
| Relative and repeated arc parameter groups | Regression added; unverified | Same test | Independent renderer comparison |

These tests protect existing tokenizer behavior; they do not establish complete elliptical-arc conformance.


## L416 — Negative elliptical-arc radii

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative rx uses absolute value | Implementation + regression added; unverified | A/a parser no longer rejects sign; TestSVGArcNegativeRadiiUseAbsoluteValues | Execute Go tests and renderer comparison |
| Negative ry uses absolute value | Implementation + regression added; unverified | Same grouped test | Execute Go tests and renderer comparison |
| Both radii negative | Implementation + regression added; unverified | Same grouped test | Execute Go tests and renderer comparison |

Normative basis: SVG 1.1 Appendix F.6.2 and SVG 2 §9.5.1. This is a targeted arc-parameter correction, not complete Path conformance.


## L417 — Zero-length subpath line caps

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Zero-length subpath with butt cap | Regression added; unverified | TestSVGZeroLengthSubpathLineCapRendering | Execute tests; closed subpath case |
| Zero-length subpath with round cap | Implementation + regression added; unverified | affineStrokeSolid all-zero branch paints disk | Execute tests; transformed/paint-server cases |
| Zero-length subpath with square cap | Implementation + regression added; unverified | affineStrokeSolid all-zero branch paints centered square | Execute tests; tangent from adjacent non-zero segments |

Normative basis: SVG 2 §9.4 and §9.5.3. This slice addresses wholly zero-length subpaths only; it does not establish complete zero-length segment, marker, or stroke conformance.


## L418 — Closed single-point zero-length subpaths

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| `M x y Z` with butt cap | Regression added; unverified | TestSVGClosedZeroLengthSubpathLineCapRendering | Execute tests |
| `M x y Z` with round cap | Implementation + regression added; unverified | One-point closed path now reaches all-zero round geometry | Execute tests; dashed stroke |
| `M x y Z` with square cap | Implementation + regression added; unverified | One-point closed path now reaches all-zero square geometry | Execute tests; dashed stroke |

This is a focused correction to L417, not full zero-length segment or marker conformance.


## L419 — Zero-length segment marker orientation

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Leading zero-length segment | Regression added; unverified | TestMarkerAutoOrientationAcrossZeroLengthSegmentRuns | Execute tests; render marker |
| Trailing zero-length segment | Regression added; unverified | TestMarkerAutoOrientationAcrossZeroLengthSegmentRuns | Execute tests; render marker |
| Zero segment between perpendicular tangents | Regression added; unverified | Bisector expectation of 45 degrees | Execute tests |
| Consecutive zero-length segment run | Regression added; unverified | Both intermediate vertices inherit nearest non-zero tangents | Execute tests; render marker count |
| Entirely zero-length path | Regression added; unverified | Positive-X fallback test | Execute tests; repeated moveto marker placement |

This slice expands marker direction evidence; it does not establish complete marker rendering conformance.


## L420 — Marker rendering at zero-length and moveto vertices

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| marker-mid at a zero-length line vertex | Rendering regression added; unverified | TestMarkerMidRendersAtZeroLengthSegmentVertex | Execute test; test repeated-marker overlap |
| marker-mid at intermediate consecutive moveto vertex | Rendering regression added; unverified | TestMarkerMidRendersAtIntermediateMovetoOnlySubpath | Execute test; verify start/end on single-point subpaths |

This adds rendered-output coverage for two SVG 2 marker cases. It does not claim complete marker conformance.


## L421 — Boundary markers on single-point subpaths

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| marker-start on first moveto-only single-point subpath | Rendering regression added; unverified | TestMarkerStartAndEndRenderOnSinglePointBoundarySubpaths (red marker) | Execute test |
| marker-end on final moveto-only single-point subpath | Rendering regression added; unverified | Same test (blue marker) | Execute test |
| auto-start-reverse at single-point first vertex | Rendering regression added; unverified | Red marker points against the default +X tangent | Execute test; additional orientation cases |

This slice covers start/end placement at the extremes of multi-subpath path data. It does not claim full marker conformance.


## L422 — Markers around zero-length closing segments

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| marker-mid at repeated coordinate immediately before Z | Rendering regression added; unverified | TestMarkersRenderAtVerticesAroundZeroLengthClosingSegment | Execute test |
| marker-end at explicit closing vertex from Z | Rendering regression added; unverified | Same table-driven test | Execute test |
| Distinct path-data vertices at identical coordinates | Partial regression coverage | Path `M1 2 L6 2 L1 2 Z` | Verify overlap/stacking and orientation |

This slice does not claim complete closed-path marker conformance.


## L423 — Coincident marker paint order

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| start → mid → end paint order at one coordinate | Rendering regression added; unverified | TestCoincidentStartMidEndMarkersUseSVGPaintOrder | Execute test |
| Overlap of three marker instances at one vertex | Partial regression coverage | All-zero three-vertex path with distinct marker colors | Verify opacity, clipping, and complex marker content |



## L424 — Closed-path endpoint marker orientation

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Start marker wraps to closing tangent at closed path start | Unit regression added; unverified | TestClosedPathMarkerOrientationWrapsAcrossZeroLengthClose | Execute test |
| End marker wraps to opening tangent at explicit closing vertex | Unit regression added; unverified | Same table-driven test | Execute test |
| auto-start-reverse on closed zero-length close | Unit regression added; unverified | Same table-driven test | Execute test |
| Bisector at non-degenerate closed corner | Unit regression added; unverified | Same table-driven test | Execute test |



## L425 — All-zero closed path marker orientation

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| All-zero closed line path tangent fallback | Unit regression added; unverified | TestClosedAllZeroLengthPathMarkerOrientationFallback | Execute test |
| Fully degenerate cubic curve tangent fallback | Unit regression added; unverified | Same test | Execute test |
| auto-start-reverse on all-zero closed path | Unit regression added; unverified | Same test | Execute test |



## L426 — Closed-path marker tangent wrap across a leading zero-length segment

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Closed-path start tangent wraps to the closing segment when the first segment is zero-length | Regression test authored; unverified | `marker_test.go` — `TestClosedPathMarkerOrientationWrapsAcrossLeadingZeroLengthSegment` | Execute; broaden to trailing/consecutive zero-length segments and compare against a reference renderer |
| A leading zero-length marker vertex inherits the nearest non-zero closing tangent | Regression test authored; unverified | Same table-driven test | Execute; verify all marker positions and closed-path endpoint duplication |
| `auto-start-reverse` reverses the wrapped closed-path start angle | Regression test authored; unverified | Same table-driven test | Execute and compare with SVG 2 reference behavior |


## L427 — Consecutive leading zero-length segments in closed marker paths

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Consecutive leading zero-length segments retain distinct marker vertices while inheriting the wrapped closing tangent | Regression test authored; unverified | `marker_test.go` — `TestClosedPathMarkerOrientationAcrossConsecutiveLeadingZeroLengthSegments` | Execute; verify pixel placement and trailing/consecutive zero-length variants |


## L428 — Trailing and interior zero-length runs in closed marker paths

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Trailing zero-length vertex inherits incoming direction and wraps outgoing lookup across closepath | Regression test authored; unverified | `marker_test.go` — `TestClosedPathMarkerOrientationAcrossTrailingAndInteriorZeroLengthRuns` | Execute and compare against SVG 2 reference behavior |
| Interior consecutive zero-length vertices inherit nearest non-zero directions on both sides | Regression test authored; unverified | Same table-driven test | Execute; add rendered marker placement checks |


## L429 — Degenerate quadratic and arc marker tangent fallback

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Fully degenerate quadratic curve in a closed path uses positive-X fallback | Regression case added; unverified | `marker_test.go` — `TestClosedAllZeroLengthPathMarkerOrientationFallback` | Execute parser and marker tests |
| Zero-radius, coincident-endpoint arc in a closed path uses positive-X fallback | Regression case added; unverified | Same table-driven test | Execute; verify arc degeneracy follows the SVG path-data rules |

## L430 — Marker tangent continuation after closepath without moveto

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Closed-subpath start and closing vertices inherit the first non-zero outgoing direction from a following implicit continuation subpath | Implementation + unit and pixel-parity regressions added; unverified | path.go marker tangent metadata propagation; marker_test.go — TestClosedPathMarkerOrientationUsesImplicitFollowingSubpathDirection and TestClosedContinuationMarkerStartMatchesExplicitOrientation | Execute focused tests; compare closed-boundary marker rendering with independent SVG renderers |
| Zero-length initial continuation segments are skipped when selecting the outgoing tangent | Regression added; unverified | Same table-driven test | Execute and compare marker pixel placement |
| An explicit following moveto prevents tangent propagation across the subpath boundary | Regression added; unverified | Same table-driven test | Execute and verify multiple chained subpaths |

## L431 — Marker direction from implicit continuation curves

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| A closed subpath inherits the outgoing tangent from a following cubic or quadratic continuation segment | Regression added; unverified | marker_test.go — TestClosedPathMarkerOrientationUsesFollowingCurveTangent | Execute focused tests and compare reference renderer output |
| A zero-length quadratic at the start of the continuation does not hide the next usable curve tangent | Regression added; unverified | Same table-driven test | Execute focused tests; include zero-length arc continuation cases |
| Chained closed subpaths each inherit the first segment direction of their own immediate continuation | Regression added; unverified | marker_test.go — TestClosedPathMarkerOrientationChainsImplicitContinuations | Execute tests and verify marker-mid raster placement across chained boundaries |

## L432 — Marker bisector for near-reversal tangents

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| An incoming/outgoing tangent sum falls back to the incoming direction only when the normalized vector sum is exactly zero | Implementation + regression added; unverified | marker.go markerOrientation; marker_test.go — TestMarkerOrientationUsesIncomingFallbackOnlyForExactReversal | Execute focused tests; compare near-cusp rendering against SVG reference renderers |
| Nearly opposite tangents with a non-zero sum retain their actual angle bisector rather than being collapsed by an arbitrary epsilon | Direct-vector and parsed-path regressions added; unverified | Same test, positive and negative near-reversal cases plus parsed near-reversal line geometry | Compare cusp rendering against SVG reference renderers |

## L433 — marker-mid across mixed subpaths

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| marker-mid is emitted at interior vertices across open and closed subpaths, including both boundaries of an intermediate closed subpath | Render regression added; unverified | marker_test.go — TestMarkerMidTargetsInteriorVerticesAcrossMixedSubpaths | Execute focused test; add independent renderer pixel comparison |
| marker-mid is excluded from only the first and final vertices of the complete path data, not each individual subpath | Render regression added; unverified | Same test, first/final exclusion pixel checks | Verify closepath duplicate-vertex behavior with SVG conformance fixtures |

## L434 — auto-start-reverse on implicit continuation

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| `auto-start-reverse` reverses the resolved automatic tangent by 180 degrees at the start marker of a closed subpath whose following path data implicitly continues it | Render regression added; unverified | marker_test.go — TestClosedContinuationAutoStartReverseMatchesResolvedAngle | Execute focused test; compare with SVG conformance renderers |
| Zero-length continuation segments are skipped while resolving the inherited outgoing tangent; explicit moveto still isolates the preceding closed subpath | Render regression added; unverified | Same test: zero-length and explicit-moveto cases | Expand to degenerate arc continuation and transformed geometry |

## L435 — analytic elliptical-arc marker tangents

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Arc marker-start and marker-end directions use analytic endpoint derivatives rather than tessellated chord approximations | Implementation and regression tests added; unverified | path.go — arcEndpointTangents; marker_test.go — TestArcMarkerTangentsUseAnalyticEndpointDerivatives | Execute focused tests and compare rotated elliptical arcs against SVG reference renderers |
| Arc tangent normalization follows SVG endpoint-to-center conversion, including absolute radii and zero-radius line fallback | Regression cases added; unverified | Same test: quarter circle, reverse sweep, negative radii, zero radius | Add rotated ellipse, large-arc, and both sweep-direction fixtures |
| A closed subpath followed by an implicit arc continuation inherits the analytic arc start tangent | Regression test added; unverified | marker_test.go — TestClosedPathMarkerOrientationUsesFollowingArcTangent | Verify rendered marker pixels and degenerate same-endpoint arc continuation |

## L436 — rotated and large elliptical arc tangents

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker endpoint derivatives account for ellipse-axis rotation | Regression added; unverified | marker_test.go — TestRotatedEllipticalArcMarkerTangentsRespectArcParameters | Execute tests and compare numerical tangent directions with an independent SVG implementation |
| `large-arc-flag` selects the appropriate arc center and changes endpoint tangent orientation | Regression added; unverified | Same test: rotated small-arc and large-arc cases | Add exact reference vectors for both flags and both sweep values |
| Sweep reversal and axis rotation produce distinct endpoint tangent directions | Regression added; unverified | Same test: reverse-sweep and unrotated comparison | Expand to endpoint radii-correction and near-degenerate ellipses |

## L437 — independent ellipse derivative and radii-correction checks

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rotated small/large elliptical arc endpoint tangents match independently parameterized ellipse derivatives | Regression added; unverified | marker_test.go — TestArcMarkerTangentsMatchParameterizedEllipseDerivatives | Execute tests in Go environment and add implementation-level differential checks |
| Reverse-sweep endpoint tangents match the negative parameter derivative | Regression added; unverified | Same test: rotated reverse small arc | Add additional rotations and endpoint angles near quadrant boundaries |
| Automatic SVG radii correction preserves the corrected ellipse tangent directions | Regression added; unverified | marker_test.go — TestArcMarkerTangentsAfterAutomaticRadiiCorrection | Cover extreme radii ratios and nearly coincident endpoints |


## L491 — Basic-shape marker orientation parity

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Automatic marker-start/mid/end orientation on line, polyline, polygon, rect, circle, and ellipse matches equivalent Path geometry | Render-equivalence regression authored; unverified | `marker_test.go` — `TestRenderSVGBasicShapeMarkerOrientationMatchesEquivalentPath` | Execute focused/full Go tests; compare with an independent SVG renderer; add auto-start-reverse and explicit-angle parity |


## L492 — Basic-shape auto-start-reverse and fixed-angle orientation

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Basic-shape marker orientation parity for `auto-start-reverse`, `90deg`, and `0.25turn` across marker-start/mid/end | Render-equivalence regression authored; unverified | `marker_test.go` — `TestRenderSVGBasicShapeMarkerOrientationsMatchEquivalentPath` | Execute focused/full Go tests and compare with an independent SVG renderer; add degenerate basic-shape cases |


## L493 — Degenerate basic-shape marker semantics

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Degenerate line/polyline/polygon/rect/circle/ellipse marker output matches equivalent degenerate Path geometry | Differential render regressions authored; unverified | `marker_test.go` — `TestRenderDegenerateSVGBasicShapeMarkersMatchEquivalentPath` | Execute focused/full Go tests; confirm normative degenerate geometry behavior and compare reference renderer |


## L494 — Rounded-rectangle marker endpoint parity

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rounded rect marker-start/end parity for independent radii, inherited radii, and clamped radii | Cubic-path differential tests authored; unverified | `marker_test.go` — `TestRenderRoundedRectMarkerEndpointsMatchEquivalentPath` | Execute focused tests; validate cubic control points and confirm behavior against a reference renderer |


## L495 — Rounded-rectangle marker-mid parity

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rounded-rectangle intermediate marker vertices match equivalent cubic Path geometry for auto, auto-start-reverse, and fixed-angle orientation | Differential regressions authored; unverified | `marker_test.go` — `TestRenderRoundedRectMarkerMidMatchesEquivalentCubicPath` | Execute focused/full tests; verify cubic flattening and marker tangents against a reference renderer |


## L496 — Invalid negative geometry with markers

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative rect width/height and negative circle/ellipse radii do not proceed to marker rendering | Error-contract regression authored; unverified | `marker_test.go` — `TestRenderMarkersOnInvalidNegativeBasicShapesReturnsGeometryError` | Execute tests; compare invalid-value handling against SVG conformance/reference behavior |


## L497 — Marker dispatch for rect, circle, and ellipse

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rect/circle/ellipse dispatch generated geometry to Marker placement | Implemented; unverified | `engine.go` basic-shape branches now call `renderMarkers` with closed geometry | Run regression suite; validate orientation and closed-seam behavior |
| Rect marker-start/mid/end under nested affine transforms match equivalent Path | Regression authored; unverified | `marker_test.go` — `TestRenderBasicShapeMarkersUnderNestedTransformsMatchEquivalentPath` | Execute tests and fix any geometry/tangent mismatch |


## L498 — Visible Marker paint on all six basic shapes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker-start/end produce visible output on line, polyline, polygon, rect, circle, and ellipse | Regression authored; unverified | `marker_test.go` — `TestRenderMarkersAreVisibleAtExpectedVerticesOnAllBasicShapes` | Execute test; assert per-shape marker locations and orientation, not only nonzero red pixels |


## L499–L501 — Marker viewport overflow and placement

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Omitted marker overflow clips like explicit hidden under composed affine transforms | Regression authored; unverified | `marker_test.go` — `TestRenderMarkerOverflowDefaultsToHiddenUnderAffineTransforms` | Execute locally and confirm viewport clipping under the renderer's transform composition. |
| Explicit marker overflow auto behaves like visible; scroll behaves like hidden | Production fix and regression authored; unverified | `marker.go` marker viewport compositing; L499 regression | Verify CSS cascade/presentation-attribute precedence and execute focused tests. |
| Marker-start/end paint at expected vertices on all six SVG basic shapes; marker-mid at known vertices | Regression authored; unverified | `marker_test.go` — `TestRenderMarkersAreVisibleAtExpectedVerticesOnAllBasicShapes` | Execute locally; validate closed-shape seam semantics and curve marker locations against SVG 2/reference output. |


## L502 — Nested-transform parity fixture correction

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rect vs equivalent Path under nested affine transforms with start/mid/end markers | Fixture corrected; unverified | `marker_test.go` — `TestRenderBasicShapeMarkersUnderNestedTransformsMatchEquivalentPath` | Execute test and verify pixel parity; continue with closed-shape seam orientation |
| Basic-shape marker visibility and expected vertices | Regression retained; unverified | `TestRenderMarkersAreVisibleAtExpectedVerticesOnAllBasicShapes` | Confirm direction/orientation at closed seams and generated ellipse vertices |


## L503 — Closed basic-shape Marker seam

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rect/circle/ellipse marker-end uses the exact closed-path start vertex | Production fix and regression authored; unverified | `engine.go`; `marker_test.go` — `TestRenderClosedBasicShapeMarkerEndUsesStartSeam` | Execute tests; verify auto-start-reverse direction and rounded-rect seam tangents |
| Polygon closed seam placement | Existing implementation retained; added to seam parity regression | Same L503 test | Execute and validate against reference renderer |


## L504 — Marker orientation and overflow cascade regressions

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Closed basic-shape seam: auto-start-reverse versus auto | Regression authored; unverified | `TestRenderClosedBasicShapeMarkerEndUsesStartSeam` | Execute; compare against a reference renderer and inspect asymmetric marker direction |
| Marker overflow inline CSS overrides presentation attribute in both directions | Regression authored; unverified | `TestRenderMarkerOverflowDefaultsToHiddenUnderAffineTransforms` | Execute; add stylesheet selector cascade coverage |


## L505 — Marker seam normalization and stylesheet overflow

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Rounded-rectangle closed seam does not duplicate an existing final cubic endpoint | Production fix committed; unverified | `engine.go` rect Marker point construction | Execute rounded-rectangle start/end/mid parity tests |
| Stylesheet `marker { overflow }` overrides presentation attribute in both directions | Regression authored; unverified | `TestRenderMarkerOverflowDefaultsToHiddenUnderAffineTransforms` | Execute; add selector specificity and `!important` cases |


## L506 — Marker curve vertices and overflow cascade priority

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker-mid semantics on rounded-rectangle curve segments versus explicit Path vertices | Planned | `marker_test.go` (existing consolidated Marker suite) | Establish semantic vertex behavior; avoid treating flattening samples as SVG vertices; add differential cases only where valid |
| Marker overflow cascade selector specificity, equal-specificity source order, and `!important` | Planned | `marker_test.go` — extend `TestRenderMarkerOverflowDefaultsToHiddenUnderAffineTransforms` | Audit shared cascade resolver, add compact regression matrix, execute focused tests and compare reference renderer |


L506 implementation evidence: `marker_test.go` now includes `TestRenderMarkerMidIgnoresCurveSubdivisionSamples`, confirming a single cubic path segment has no interior marker-mid vertex, and `TestRenderMarkerOverflowCascadeSpecificityAndImportant`, covering type/class/ID specificity, source order, and `!important`. Status: authored, unexecuted; no production change. Remaining: audit rounded-rectangle generated semantic vertices, execute focused Marker tests, and compare against an independent SVG renderer.


L506 implementation update: `rounded_rect.go` adds `roundedRectMarkerVertices`; `engine.go` now sends semantic rounded-rectangle vertices to Marker placement instead of the flattened paint outline. This prevents `marker-mid` at rasterization-only curve samples. Evidence: existing `TestRenderRoundedRectMarkerMidMatchesEquivalentCubicPath` plus new L506 regressions in `marker_test.go`. CSS cascade specificity/`!important` and single-cubic marker-mid regressions are also authored in `marker_test.go`. Status: implementation and tests authored, runtime unverified. Next gap: circle/ellipse semantic marker-mid vertices; execute focused and full Go tests and compare with an independent SVG renderer.


## L507 — Circle/ellipse marker semantic vertices

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Circle/ellipse marker vertices versus adaptive raster tessellation | Planned | `engine.go` circle/ellipse branch; consolidated `marker_test.go` | Establish SVG equivalent-path segmentation, add implicit-vs-explicit path parity and prevent tessellation-only mid markers |
| Circle/ellipse marker-start/mid/end orientation and closed seam | Planned | Existing `TestRenderClosedBasicShapeMarkerEndUsesStartSeam` | Extend to semantic vertex parity and orient modes; run focused tests/reference renderer |


L507 implementation update: circle and ellipse Marker placement now uses SVG 2's four-quarter-arc equivalent path, with semantic vertices and analytic tangents; adaptive tessellation remains for raster paint only. Evidence: `ellipseMarkerGeometry` in `rounded_rect.go`, circle/ellipse branch in `engine.go`, and `TestRenderCircleEllipseMarkersMatchEquivalentArcPaths` in consolidated `marker_test.go`. Covers start/mid/end and auto, auto-start-reverse, fixed orientation against explicit arc paths. Status: implementation/tests authored, runtime unverified. Remaining: run focused/full tests and independent SVG renderer comparison.

## L508 — Basic-shape markers, shorthand, and painting order

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Equivalent-path semantic vertices across all basic shapes | Planned | `engine.go`, `marker_test.go` | Audit line, polygon, polyline, rect, circle, ellipse including degenerate geometry |
| Marker shorthand, inheritance, CSS cascade, and coincident-vertex paint order | Planned | `marker_test.go` | Add compact cases and verify style resolver behavior |
| Marker tangent parity under affine and non-scaling-stroke transforms | Planned | Existing transformed Marker tests | Extend differential cases and run reference renderer |


L508 implementation update: marker longhands now resolve through the SVG `marker` shorthand and inherited ancestor values (`markerProperty` in `marker.go`). Evidence: `TestRenderMarkerShorthandAndInheritance` in `marker_test.go` covers presentation shorthand, stylesheet shorthand inherited from a group, child longhand override, and child shorthand override. Status: implementation/tests authored, runtime unverified. Remaining: same-element shorthand/longhand cascade ordering, coincident marker paint order, nested `<use>` inheritance, and transformed tangent parity.

## L509 — Marker declaration cascade and coincident vertex ordering

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker shorthand and inherited longhand resolution | Authored, unverified | `marker.go` `markerProperty`; `TestRenderMarkerShorthandAndInheritance` | Validate runtime and same-element cascade order |
| Coincident start/mid/end marker painting order | Planned | `marker.go` `renderMarkers`; `marker_test.go` | Add overlap tests at closed seams and repeated vertices |
| Inherited markers through nested `<use>` | Planned | `marker.go`, `engine.go` | Verify reference-instance inheritance and add regression |


L509 implementation update: computed marker longhands now live in `svgStyle` and flow through descendant and `<use>` rendering contexts. `renderMarkers` consumes computed marker values. Evidence: `computedMarkerProperty` in `marker.go`, `styleFor` in `engine.go`, `TestRenderMarkerInheritanceThroughUseInstance`, and `TestRenderMarkerPaintingOrderAtCoincidentVertices` in `marker_test.go`. Pixel-level test expects marker-end to paint above coincident start/mid markers. Status: authored, runtime unverified. Remaining: same-element shorthand/longhand cascade order and zero-size basic-shape marker suppression.

## L510 — Marker shorthand cascade and degenerate basic shapes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Same-element shorthand/longhand cascade precedence | Planned | `styleProperty`, `computedMarkerProperty` | Test declaration order, selector specificity, `!important`, inline style |
| Marker inheritance through `<use>` | Authored, unverified | `TestRenderMarkerInheritanceThroughUseInstance` | Run tests; extend nested use cases |
| Coincident marker painting order | Authored, unverified | `TestRenderMarkerPaintingOrderAtCoincidentVertices` | Run pixel-level tests and compare reference renderer |
| Zero-size basic shapes do not emit markers | Planned | `engine.go` circle/ellipse/rect branches | Add zero-radius and zero-dimension marker regressions |


L510 implementation update: zero-size basic shapes no longer emit marker artwork. Evidence: early exits in `engine.go` rect/circle/ellipse branches and `TestRenderZeroSizeBasicShapesDoNotRenderMarkers` in `marker_test.go`. Circle/ellipse semantic geometry helper is now located in `marker.go`. Status: authored, runtime unverified. Remaining: same-element shorthand/longhand declaration-order cascade.

## L511 — Marker shorthand declaration ordering and reference edge cases

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Zero-size basic shapes suppress marker rendering | Authored, unverified | `TestRenderZeroSizeBasicShapesDoNotRenderMarkers` | Run focused tests/reference renderer |
| Same-element marker shorthand/longhand cascade | Planned | `computedMarkerProperty`, `styleProperty` | Preserve declaration order across stylesheet and inline declarations |
| Invalid, unresolved, and cyclic marker references | Planned | `renderMarkers` | Add compact reference edge-case matrix |


L511 implementation update: marker shorthand and longhands now participate in a single declaration-order-aware cascade through `markerCascadeProperty` in `engine.go`. Stylesheet rules retain per-declaration order; presentation attributes, stylesheet specificity/source order, `!important`, and inline declarations are compared together. Evidence: `TestRenderMarkerShorthandLonghandCascadeOrder` and `TestRenderInvalidAndRecursiveMarkerReferences` in `marker_test.go`. Status: implementation/tests authored, runtime unverified.

## L512 — Marker viewport and reference-instance edge cases

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Shorthand/longhand declaration-order cascade | Authored, unverified | `markerCascadeProperty`; `TestRenderMarkerShorthandLonghandCascadeOrder` | Run tests and compare browser behavior |
| Missing, none, and recursive marker references | Authored, unverified | `TestRenderInvalidAndRecursiveMarkerReferences` | Run tests; validate cycle handling against reference renderer |
| Marker viewport overflow, viewBox, preserveAspectRatio, refX/refY | Planned | `renderMarkers` | Expand geometry/viewport conformance matrix |


L512 implementation update: marker viewport mapping and clipping already have coverage for viewBox, preserveAspectRatio meet/slice/none, overflow, percentage dimensions, nested transforms, and descendant filters/masks/clip paths. `markerReferenceCoordinate` now converts absolute CSS units (`px`, `in`, `cm`, `mm`, `pt`, `pc`) to CSS reference pixels before viewBox mapping. Existing consolidated test `TestMarkerReferenceCoordinateSupportsSVG2Keywords` now includes unit cases. Status: code and test cases authored; runtime unverified. Font-relative `em`/`ex` remain unsupported pending computed font-size handling.

## L513 — Marker computed lengths and inherited context

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker viewport/viewBox/preserveAspectRatio/clipping | Existing test coverage | `TestMarkerViewBoxMapsAndClipsViewport`, `TestRenderMarkerViewBoxSliceAndNoneHaveDistinctFootprints`, `TestRenderMarkerViewportClippingUnderRotatedSkewedAncestor` | Run tests and browser comparison |
| Absolute refX/refY CSS length units | Authored, unverified | `markerReferenceCoordinate`; `TestMarkerReferenceCoordinateSupportsSVG2Keywords` | Font-relative em/ex and computed CSS values |
| Context paint through nested references | Existing test coverage | Marker and nested-use context paint tests in `marker_test.go` | Broader computed-style/currentColor audit |


L513 implementation update: computed font size is now carried in `svgStyle`; marker reference coordinates support `em`, `ex`, and `rem` as well as absolute CSS lengths. Tests cover unit conversion, computed font sizing, and rendered `1em`/numeric equivalence. Status: implemented, test cases authored, runtime unverified. Known approximations: `ex` is treated as 0.5em (not actual font x-height), and `rem` uses a 16px root-size assumption.

## L514 — Marker CSS property semantics and font metric correctness

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| `font-size` inherited/computed lengths | Partial, unverified | `computedFontSize`; tests in `marker_test.go` | broader CSS font-size cascade and root metrics |
| Marker `refX/refY` em/ex/rem | Partial, unverified | `markerReferenceCoordinateWithFontSize`; rendered equivalence test | actual x-height and computed root font size |
| Marker invalid values and context paint inheritance | Audit planned | `renderMarkers`, `styleFor` | compare SVG2 behavior and add regressions |


L514 implementation update: `rem` now uses computed root font size for `font-size` and marker reference coordinates. `refX`/`refY` resolve CSS-wide `inherit`, `initial`, and `unset`; invalid `markerUnits` falls back to `strokeWidth`. Added tests for root-relative rem rendering, inherited reference lengths, and invalid markerUnits. Status: implemented, tests authored, runtime unverified. `ex` remains approximate (0.5em) because no font x-height metrics are currently available.

## L515 — Marker viewport validation and context paint

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Root-relative `rem` | Implemented, unverified | `rootComputedFontSize`; marker rendering equivalence test | broader CSS font shorthand/cascade |
| `refX/refY` CSS-wide keywords | Implemented, unverified | `computedMarkerReferenceCoordinate`; consolidated unit test | `revert` / `revert-layer` unsupported globally |
| Invalid `markerUnits` | Implemented, unverified | fallback to `strokeWidth`; rendering comparison test | edge-case validation |
| Marker viewport invalid dimensions | Audit planned | `nestedSVGLength` and viewport setup | confirm negative/zero/malformed SVG2 behavior |
| Nested context paint | Audit planned | marker context setup and `styleFor` | deep `<use>`/nested marker regressions |


## L748 — Mask CSS-wide keywords after `var()` substitution

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| `mask-type` custom-property substitution before CSS-wide keyword interpretation | Implemented — unverified | `styleFor` in `engine.go`; `TestSVGMaskTypeCSSWideKeywordsAfterCustomPropertySubstitution` in `mask_test.go` | Execute focused/full Go tests and compare with an independent SVG renderer |
| `mask-type` invalid-at-computed-value handling | Implemented — unverified | Same implementation and grouped test; invalid values compute as `unset` for this inherited property | Verify reference behavior and ensure resource/Use fallback contexts remain correct |

L748 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.

## L749 — Marker CSS-wide keywords after var() substitution

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker reference initial after var() fallback | Implemented — unverified | computedMarkerProperty in marker.go; TestMarkerPropertiesResolveCSSWideKeywordsAfterCustomProperties in marker_test.go | Execute focused/full Go tests and compare with an independent SVG renderer |
| Marker reference inherit / unset after var() fallback | Implemented — unverified | Same implementation and grouped regression | Verify inherited computed values through nested resource and Use contexts |
| Invalid Marker reference after custom-property substitution | Implemented — unverified | Same implementation and grouped regression | Verify all cascade origins/layers and fallback scopes |

L749 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L750 — Pattern transform custom-property computed values

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Pattern transform valid custom-property substitution | Implemented — unverified | patternComputedTransformValue in pattern.go; TestPatternTransformCustomPropertyComputedValues in pattern_test.go | Execute focused/full Go tests and compare with an independent SVG renderer |
| Pattern transform CSS-wide fallback values | Implemented — unverified | Same implementation and grouped test for initial, unset, and inherit | Verify resource ancestry and Use fallback scopes in render-level cases |
| Invalid winning transform declaration | Implemented — unverified | Same implementation and grouped test; no fallback to patternTransform presentation hint | Verify complete cascade behavior for layers, revert, and invalid syntax |

L750 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L751 — Gradient transform CSS computed values

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| SVG 2 CSS transform mapping to gradientTransform | Implemented — unverified | computedGradientTransform in gradient.go; grouped test in gradient_test.go | Execute focused/full Go tests and compare with browser |
| href-template transform inheritance when local value is absent | Implemented — unverified | Gradient template copy plus computed local override | Verify cross-type template chains and cyclic references |
| Custom-property and CSS-wide computed values | Implemented — unverified | Shared styleProperty and resolveCSSCustomPropertiesWithFallbacks path | Verify nested Use scopes and unsupported CSS transform syntax |
| Invalid winning transform value | Implemented — unverified | Invalid-at-computed-value maps to identity | Verify stylesheet cascade/layers and all transform grammar edge cases |

L751 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L752 — Gradient resource attribute values and href inheritance

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| gradientUnits valid values and initial value | Implemented — unverified | gradientUnitsValue in gradient.go | Execute tests and browser comparison |
| spreadMethod valid values and initial value | Implemented — unverified | gradientSpreadMethodValue in gradient.go | Execute tests and browser comparison |
| href template inheritance for these attributes | Implemented — unverified | Existing template copy plus validated local overrides | Verify indirect and cross-type template chains |
| Invalid local attribute values | Implemented — unverified | Invalid values use initial values | Compare invalid enum behavior across browsers |

L752 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L753 — Gradient stop template shadow-tree inheritance

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Recompute href-inherited stop content in the derived Gradient host context | Implemented — unverified | stopNodes/stopSourceRoot and per-host stop recomputation in gradient.go; base → middle → derived Render test | Execute focused/full tests and compare against browser rendering |
| currentColor and custom-property fallback for cloned stop content | Implemented — unverified | styleFor with source-root-bounded fallback scopes; nested var() and opacity regression | Dedicated nested Use shadow-tree boundary fixture |
| stop-color non-inherited initial/unset behavior | Implemented — unverified | computedGradientStopColor / computedGradientStopRGBA and ancestor declaration regression | Verify explicit inherit and invalid-at-computed-value edge matrix in browser |

L753 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L754 — Gradient style inheritance in Use shadow trees

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Per-Use-instance Gradient computed-style overlay | Implemented — unverified | style-aware parser path and instance-local Gradient map in engine.go/gradient.go | Execute focused/full tests; verify viewport and resource lookup edge cases |
| Host-specific currentColor and custom-property scopes | Implemented — unverified | Two-instance symbol Render matrix in use_test.go | Compare nested and cyclic Use cases against browser |
| Nested Use nearest-host precedence | Implemented — unverified | Nested Use Gradient Render regression in use_test.go | Broader nested scope/fallback matrix |
| stop-color / stop-opacity explicit inherit across template boundary | Implemented — unverified | Derived-host property inheritance Render regression | Verify CSS-wide keywords and invalid var() cases |
| External Gradient definition isolation | Implemented — unverified | Use host does not leak into external Gradient regression | Duplicate IDs and nested viewport percentages |

L754 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L755 — External Gradient resources in Use viewports

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| External Gradient referenced directly by fill/stroke in a Use subtree | Implemented — unverified | External paint-server collection in gradientTemplateFallbackNodes | Stylesheet-only URL references and complex CSS cascade cases |
| External resource definition-ancestor style isolation | Implemented — unverified | External nodes outside styleRoot use their original computed style ancestry; L754 regression retained | More custom-property and inherited-style combinations |
| userSpaceOnUse percentage coordinates in symbol/svg viewBox | Implemented — unverified | Instance overlay rebuilt using referenced viewBox dimensions; use_test.go Render regression | Nested svg viewport chains and viewBox edge cases |
| External Gradient href fallback chain in a Use instance | Partially covered — unverified | External href templates are collected recursively | Duplicate IDs and multiple Use instances with divergent chains |

L755 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L756 — Stylesheet paint-server references in Use instances

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| External Gradient referenced only by a CSS stylesheet selector inside Use | Implemented — unverified | TestUseExternalGradientReferencedByStylesheet in use_test.go; existing styleProperty cascade is used by external-resource collection | Execute focused/full tests |
| Stylesheet cascade source precedence for fill/stroke resource discovery | Existing implementation reused — unverified | styleProperty resolves stylesheet, inline declarations and presentation hints | CSS fallback paint syntax and !important edge cases |
| Nested svg viewport-specific Gradient percentages | Not yet implemented | — | L757 |
| CSS paint fallback tokens after url() | Not yet implemented | — | L757 |

L756 adds regression evidence only; it does not change a global SVG coverage percentage. Authored tests are not executed conformance evidence.


## L757 — Nested SVG viewport Gradients and SVG2 paint fallbacks

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| External Gradient URL with valid SVG2 fallback paint | Implemented — unverified | Use-scoped collector validates paint syntax and extracts local fragment; use_test.go stylesheet + inline regression | Fallback color semantics when resource is unresolved, malformed values |
| External Gradient referenced below nested svg | Implemented — unverified | Nested SVG render scope uses style-aware parser and external resource collector | viewBox/preserveAspectRatio matrix combinations |
| Nested viewport userSpaceOnUse percentages | Implemented — unverified | use_test.go nested viewport Render regression | Nested chains and transformed viewBox edge cases |
| Duplicate IDs and multi-instance Gradient href chains | Not yet covered | — | L758 |

L757 does not change a global SVG coverage percentage. Authored regression tests are not executed conformance evidence.


## L758 — CSS transforms on nested SVG viewport clipping

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| CSS transform-origin applied to nested SVG viewport clip | Implemented — unverified | L838 raster regression in engine_viewport_test.go | Execute focused test and compare browser output |
| transform-box:view-box reference for clip transform | Implemented — unverified | L838 asymmetric nested viewport fixture | fill-box/stroke-box and stylesheet cascade variants |
| Clip follows transformed viewport rather than original axis-aligned rectangle | Implemented — unverified | Inside/outside raster probes in L838 | More rotated-corner and non-zero viewBox origin cases |

L758 does not change a global SVG coverage percentage. Authored tests are not executed conformance evidence.


## L759 — Nested SVG stylesheet transforms and transform-box references

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Stylesheet transform declarations on nested SVG viewport | Implemented — unverified | L839 stylesheet-vs-inline raster comparison in engine_viewport_test.go | Specificity, !important, cascade layer permutations |
| fill-box vs view-box transform reference | Implemented — unverified | L839 asymmetric geometry output comparison | Confirm exact reference geometry against browser |
| stroke-box transform reference | Not yet covered | — | Add stroked asymmetric child fixture |
| Non-zero viewBox origin with meet/slice | Not yet covered | — | L840 |

L759 does not change a global SVG coverage percentage. Authored tests are not executed conformance evidence.


## L760 — Nested SVG stroke-box and viewBox alignment matrix

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| stroke-box includes visible stroke in transform reference bounds | Implemented — unverified | L840 stroked asymmetric fixture | Browser comparison and stroke geometry variants |
| Non-zero viewBox origin | Implemented — unverified | L840 viewBox="10 20 30 20" fixture | Negative origins and fractional origins |
| preserveAspectRatio meet vs slice | Implemented — unverified | L840 non-matching viewport/viewBox ratio comparison | Exact clipping and edge pixel parity |
| Nine x/y alignment combinations | Implemented — unverified | L840 raster uniqueness matrix | Validate against browser and nested viewport chains |

L760 does not change a global SVG coverage percentage. Authored tests are not executed conformance evidence.


## L761 — Nested SVG slice alignment and fractional origins

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative fractional ViewBox origin | Implemented — unverified | L841 viewBox="-3.5 2.25 30 20" | Negative extents and fractional scaling edge pixels |
| Slice horizontal alignment | Implemented — unverified | L841 xMin/xMid/xMax slice raster comparisons | Browser pixel parity |
| Slice vertical alignment without vertical overflow | Implemented — unverified | L841 YMin/YMid/YMax equivalence assertion | Cases with vertical overflow |

Authored coverage is not executed conformance evidence. Do not increase the global SVG coverage percentage on this basis.


## L762 — Nested SVG slice vertical alignment

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Slice vertical overflow with negative fractional ViewBox origin | Implemented — unverified | L842 tall viewBox fixture | Runtime test and browser parity |
| YMin/YMid/YMax slice alignment | Implemented — unverified | L842 vertical raster comparisons | Pixel-level reference comparison |
| X alignment with no horizontal overflow | Implemented — unverified | L842 XMin/XMid/XMax equivalence | Additional viewport chains |

Do not count authored tests as executed protocol conformance or adjust global coverage percentages.


## L763 — Nested SVG meet alignment with fractional origins

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Meet alignment with negative fractional ViewBox origin | Implemented — unverified | L843 | Runtime execution and browser parity |
| YMin/YMid/YMax placement in meet slack | Implemented — unverified | L843 raster distinction assertions | Exact pixel comparison |
| X alignment without horizontal meet slack | Implemented — unverified | L843 XMin/XMid/XMax equivalence | Nested viewport chains |

Do not increase global SVG coverage percentages from authored, unexecuted tests.


## L764 — Root and nested viewport mapping parity

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Root/nested raster equivalence for matching viewport dimensions | Implemented — unverified | L844 per-pixel crop comparison | Execute Go test and compare with browser |
| `none`, `meet`, and `slice` mapping parity | Implemented — unverified | L844 representative mapping modes | Broader WPT/reference coverage |

Do not treat internal parity as proof of full SVG protocol conformance or adjust global coverage percentages.


## L765 — Nested SVG overflow defaults

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Default nested viewport overflow clipping | Implemented — unverified | L845 outside-pixel assertion | Execute and compare with browser |
| Explicit `overflow:hidden` | Implemented — unverified | L845 hidden control case | Browser parity |
| Explicit `overflow:visible` override | Implemented — unverified | L845 visible outside-pixel assertion | Browser parity |

Authored assertions do not establish global SVG protocol coverage.


## L766 — Nested SVG overflow computed-value semantics

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Omitted nested SVG overflow uses UA hidden default | Implemented — unverified | L845 default-vs-hidden raster assertion | Browser/WPT parity |
| Explicit overflow visible | Implemented — unverified | L845 outside-viewport paint assertion | Browser/WPT parity |
| Explicit overflow hidden | Implemented — unverified | L845 outside-viewport clipping assertion | Browser/WPT parity |
| overflow:auto in a renderer without scroll UI | Planned | L846 raster matrix | Implement and execute; must not clip |
| overflow:clip and scroll fallback | Planned | L846 raster matrix | Browser/WPT behavior comparison |
| CSS-wide, invalid computed values, var(), declaration precedence | Planned | L846 raster matrix | Cascade and computed-value validation |

Authored tests do not establish executed conformance. Do not adjust any global SVG coverage percentage from this ledger entry.


## L766 implementation update — Nested SVG overflow computed-value semantics

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| overflow:auto with no scrolling mechanism | Implemented — unverified | L846 grouped raster matrix | Execute and compare with browser/WPT |
| overflow:clip | Implemented — unverified | L846 grouped raster matrix | Execute and compare with browser/WPT |
| overflow:scroll fallback | Implemented — unverified | L846 grouped raster matrix | Confirm allowed SVG UA behavior in browser |
| initial/unset and explicit inherit | Implemented — unverified | L846 grouped raster matrix | Execute and compare computed-value behavior |
| invalid var() fallback and custom-property auto | Implemented — unverified | L846 grouped raster matrix | Execute and compare computed-value behavior |
| CSS property over presentation attribute | Implemented — unverified | L846 precedence matrix | Stylesheet layers and !important permutations |

No global SVG coverage percentage is claimed; the new assertions have not been executed.


## L866 — Fractional objectBoundingBox clip bounds per instance

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Fractional target origins with objectBoundingBox root and host clips | Implemented — unverified | L866 pixel assertions in `use_test.go` | Run Go test and compare with browser/WPT |
| Different target widths across sibling use instances | Implemented — unverified | L866 red/blue instance probes | Execute to verify instance-local bounds |
| Non-uniform use-host scale | Implemented — unverified | L866 `scale(2 1)` fixture | Confirm transform/clip order against browser |

Do not update the global SVG protocol coverage percentage from authored, unexecuted assertions.


## L867 — Stylesheet clip-path declarations on Use scopes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Stylesheet clip-path on referenced group root | Implemented — unverified | L867 root selector and pixel assertions in `use_test.go` | Execute and compare with browser/WPT |
| Stylesheet clip-path on Use host | Implemented — unverified | L867 host class and pixel assertions | Execute and compare with browser/WPT |
| Intersection of both stylesheet-driven clip scopes | Implemented — unverified | L867 inside/outside intersection probes | Confirm cascade and resource resolution |

Do not update the global SVG coverage percentage from authored, unexecuted assertions.


## L868 — CSS clip-path cascade precedence on Use scopes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Stylesheet clip-path overrides presentation attribute on referenced root | Implemented — unverified | L868 conflicting root declarations and raster probes in `use_test.go` | Execute and compare with browser/WPT |
| Stylesheet clip-path overrides presentation attribute on Use host | Implemented — unverified | L868 conflicting host declarations and raster probes | Execute and compare with browser/WPT |
| Computed CSS clips intersect across both scopes | Implemented — unverified | L868 distinct CSS intersection region | Verify resource resolution and computed-value behavior |

Do not update the global SVG protocol coverage percentage from authored, unexecuted assertions.



## L869 — Invalid clip-path references on Use scopes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Unresolved local clip-path fragment on referenced root | Implemented — unverified | L869 root-missing pixel assertion | Execute and compare with browser/WPT |
| Existing non-clipPath target on referenced root | Implemented — unverified | L869 wrong-target root assertion | Execute and compare with browser/WPT |
| Unresolved local clip-path fragment on Use host | Implemented — unverified | L869 host-missing pixel assertion | Execute and compare with browser/WPT |
| Existing non-clipPath target on Use host | Implemented — unverified | L869 wrong-target host assertion | Execute and compare with browser/WPT |

Normative expectation: invalid URI references apply no clipping (CSS Masking Level 1 §5.1). This must not be conflated with a valid empty clipPath. Do not update the global SVG coverage percentage from authored, unexecuted assertions.



## L870 — Valid empty clipPath on Use scopes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Empty valid clipPath on referenced root | Implemented — unverified | L870 root-scope transparent pixel assertion | Execute and compare with browser/WPT |
| Empty valid clipPath on Use host | Implemented — unverified | L870 host-scope transparent pixel assertion | Execute and compare with browser/WPT |

Interpretation: valid empty clipPath clips all paint; invalid/unresolved references from L869 apply no clipping. These cases are authored but not executed, so do not increase any verified coverage percentage.



## L871 — Empty/non-empty clipPath combinations across Use scopes

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Empty referenced-root clip intersected with non-empty host clip | Implemented — unverified | L871 root-empty case | Execute and compare with browser/WPT |
| Non-empty referenced-root clip intersected with empty host clip | Implemented — unverified | L871 host-empty case | Execute and compare with browser/WPT |

Both combinations should yield an empty intersection. These are authored assertions, not verified coverage; do not increase the verified SVG coverage percentage.



## L872 — Circular clipPath references

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Direct self-reference on clipPath | Implemented — unverified | L872 self-cycle pixel probes | Execute and compare with browser/WPT |
| Two-node mutual clipPath reference cycle | Implemented — unverified | L872 cycle-a/cycle-b pixel probes | Execute and compare with browser/WPT |
| Circular reference does not erase valid child geometry | Implemented — unverified | L872 inside/outside pixel assertions | Confirm exact invalid-edge fallback in implementations |

SVG 2 classifies circular URL references as invalid. These authored tests are not verified coverage and must not increase the verified coverage percentage.



## L873 — clipPath content-model and nested clip-path property

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Indirect `<use>` reference inside clipPath causes clipPath to be ignored | Implemented — unverified | L873 unclipped target pixel probes | Execute and compare with browser/WPT |
| clip-path property on clipPath intersects its child silhouette | Implemented — unverified | L873 nested inner/outer intersection probes | Execute and compare with browser/WPT |

These authored cases do not count as verified coverage. CSS Masking Level 1 §5 defines both the direct-reference content-model restriction and nested clip-path intersection behavior.



## L874 — per-child clipping before clipPath child union

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| clip-path applied to an individual clipPath child | Implemented — unverified | L874 first-child inside/outside probes | Execute and compare with browser/WPT |
| Independent sibling remains in OR-combined clip silhouette | Implemented — unverified | L874 second-child visibility probe | Add sibling-order permutation and overlap case |

These authored assertions are not verified coverage and do not increase the verified coverage percentage.



## L1022 — nested SVG CSS geometry percentages under transformed parents

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| CSS x/y/width/height percentages resolve on the immediate parent viewport axes | Authored — unverified | Consolidated Render comparison in `engine_viewport_test.go` | Execute focused test and compare against browser/WPT |
| Inline CSS geometry overrides stylesheet declarations | Authored — unverified | Conflicting class rule and inline declarations in L1022 fixture | Verify full cascade permutations and !important |
| Nested SVG CSS geometry matches equivalent explicit attributes under a transformed ancestor | Authored — unverified | Pixel-buffer equality plus non-empty red-pixel assertion | Execute and verify transformed viewport reference behavior |

Do not advance global SVG protocol coverage from this authored, unexecuted regression.


## L1023 — nested SVG geometry computed-value semantics

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Nested SVG CSS geometry CSS-wide keywords | Authored — unverified | L1023 grouped resolver matrix in `engine_viewport_test.go` | Execute focused test and verify cascade behavior |
| Valid, unresolved, and cyclic custom-property substitution | Authored — unverified | L1023 `var()` fallback cases | Execute and compare with browser/WPT |
| Invalid computed CSS x does not fall back to XML x attribute | Authored — unverified | L1023 Render pixel-buffer equivalence and origin pixel | Execute and verify reference renderer behavior |

These authored assertions do not increase verified SVG protocol coverage.


## L1024 — SVG 2 geometry-property host applicability matrix

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| CSS geometry host matrix for viewport, shape, image, foreignObject, and use elements | Authored — unverified | L1024 table-driven test in `engine_viewport_test.go` | Execute and compare against SVG 2/WPT |
| Negative CSS geometry hosts including symbol and generic graphics containers | Authored — unverified | L1024 negative host rows | Execute and verify all host/property pairs |
| XML presentation-attribute matrix remains broader for symbol | Authored — unverified | L1024 separate XML/CSS expectation maps | Execute and verify XML parsing/rendering behavior |
| Foreign namespace geometry host rejection | Authored — unverified | L1024 foreign-namespace controls | Execute and verify |

Do not increase verified protocol coverage from this unexecuted host matrix.


## L1025 — SVG 2 CSS corner-radius geometry properties

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| CSS rx/ry percentages on rect and ellipse | Authored — unverified | L1025 CSS-vs-attribute Render pixel-buffer comparison | Execute and compare with browser/WPT |
| Percentage radius resolution on horizontal/vertical viewport axes | Authored — unverified | L1025 25% radius fixture on 80×40 viewport | Execute and add transformed/nested viewport references |
| Rect rx:auto copies the specified ry value | Authored — unverified | L1025 CSS auto case compared with explicit equal radii | Execute and verify invalid/negative and CSS-wide keyword behavior |

Do not advance verified SVG protocol coverage from these unexecuted assertions.


L1024 implementation correction (2026-12-18): the host-matrix audit exposed a duplicated `case "rx", "ry"` clause in `svgPresentationAttributeApplies`. Removed the duplicate clause while retaining the intended rect/ellipse applicability. This is a source-level correction only; focused/full Go tests and vet have not run, so the L1024 matrix remains **Authored — unverified**.


## L1026 — negative rx/ry computed values and used-value mapping

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative CSS rx treated as initial auto for rect | Authored — unverified | L1026 Render equivalence with explicit auto | Execute focused test and compare browser/WPT |
| Negative CSS ry treated as initial auto for rect | Authored — unverified | L1026 Render equivalence with explicit auto | Execute focused test and compare browser/WPT |
| Negative CSS rx/ry auto mapping for ellipse | Authored — unverified | L1026 Render equivalence for each direction and both-negative case | Execute focused test and compare browser/WPT |
| Both radii auto produce zero used radii | Authored — unverified | L1026 rect and ellipse both-negative cases | Execute and verify no fill/stroke/marker output |

These assertions do not increase verified SVG protocol coverage.


## L1027 — invalid negative CSS radii and cascade fallback

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative CSS rx/ry literal is rejected for inline declarations | Authored — unverified | L1027 Render fallback to positive presentation attributes | Execute focused test and compare browser/WPT |
| Negative CSS rx/ry literal is rejected in stylesheets | Authored — unverified | L1027 stylesheet-to-presentation fallback | Execute focused test and compare browser/WPT |
| Invalid inline declaration does not mask valid stylesheet declaration | Authored — unverified | L1027 normal and important cascade cases | Execute and verify specificity/layer permutations |
| Invalid negative CSS value does not mask positive XML presentation hint | Authored — unverified | L1027 rect and ellipse pixel-buffer comparisons | Execute and verify reference rendering |

Do not advance verified SVG protocol coverage from this authored, unexecuted regression.


## L1028 — negative radius values after computed-value substitution (planned)

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative custom-property substitution into rx/ry | Planned | L1028 plan | Add Render regression and verify computed-value fallback |
| Negative nested var() substitution and fallback branches | Planned | L1028 plan | Audit resolver behavior and add tests |
| Negative calc/min/max/clamp results | Planned | L1028 plan | Confirm supported math grammar before adding cases |
| Invalid-at-computed-value does not resurrect XML presentation attribute | Planned | L1028 plan | Add pixel-buffer reference cases |



## L1028 — negative radius values after computed-value substitution

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative calc() rx/ry computes to initial auto behavior | Authored — unverified | L1028 Render equivalence with the other radius copied | Execute and compare with browser/WPT |
| Negative var() custom-property substitution | Authored — unverified | L1028 negative custom property case | Execute and verify computed-value behavior |
| Nested var() fallback resolving to negative radius | Authored — unverified | L1028 nested custom-property fallback case | Execute and compare with reference |
| Positive calc/min/max/clamp radius expressions | Authored — unverified | L1028 equivalent explicit-length Render comparisons | Execute and verify supported math grammar |
| Negative computed ellipse radius uses auto-copy behavior | Authored — unverified | L1028 ellipse Render comparison | Execute and compare with browser/WPT |

These authored assertions do not increase verified SVG protocol coverage.

## L1029 — circle r negative-value semantics (planned)

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative literal CSS r is rejected before cascade | Planned | L1029 plan | Add stylesheet/inline and XML fallback regressions |
| Negative r after var()/math substitution uses initial value zero | Planned | L1029 plan | Add computed-value tests |
| Circle does not paint when computed r is zero | Planned | L1029 plan | Add Render pixel and stroke/marker controls |


## L1029 — circle r negative-value semantics

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Negative literal inline CSS r is discarded before cascade | Authored — unverified | L1029 Render comparison with positive presentation attribute | Execute and compare browser/WPT |
| Negative stylesheet and important CSS r declarations are discarded | Authored — unverified | L1029 stylesheet cascade cases | Execute and verify origin/priority cases |
| Negative calc()/var() computed r uses initial zero | Authored — unverified | L1029 Render comparison with omitted r | Execute and compare computed-value behavior |
| Positive calc/min/max/clamp circle radius | Authored — unverified | L1029 explicit-radius pixel comparisons | Execute and compare browser/WPT |
| Zero-radius circle emits no stroke or marker artwork | Authored — unverified | L1029 stroke and marker regression | Execute and verify paint behavior |

These authored assertions do not increase verified SVG protocol coverage.

## L1030 — circle radius percentage and relative-unit bases (planned)

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Circle r percentage uses normalized viewport diagonal | Planned | L1030 plan | Add root and nested viewport render cases |
| Percentage terms in CSS math use the same normalized diagonal | Planned | L1030 plan | Add calc/min/max percentage tests |
| Relative font units resolve consistently for circle r | Planned | L1030 plan | Audit em/rem/ex and computed font inheritance |
| Nested SVG viewport changes r percentage reference | Planned | L1030 plan | Add nested viewport regression |



## L1030 — circle radius percentage and relative-unit bases

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Root viewport r percentage uses normalized diagonal | Authored — unverified | L1030 explicit-pixel Render comparison | Execute and compare browser/WPT |
| Percentage terms in CSS math use normalized diagonal | Authored — unverified | L1030 calc(5% + 5%) comparison | Execute and verify mixed length-percentage math |
| Nested SVG viewport supplies r percentage basis | Authored — unverified | L1030 nested viewport Render comparison | Execute and verify viewport propagation |
| em/ex/rem radius units | Authored — unverified | L1030 font-relative Render comparisons | Execute and verify inherited/root font-size behavior |

These authored assertions do not increase verified SVG protocol coverage.

## L1031 — circle and ellipse center coordinates (planned)

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| cx percentage uses viewport width | Planned | L1031 plan | Add root/nested viewport cases |
| cy percentage uses viewport height | Planned | L1031 plan | Add root/nested viewport cases |
| cx/cy CSS math and var() computed values | Planned | L1031 plan | Audit parsing and add Render regressions |
| CSS geometry properties override presentation attributes consistently | Planned | L1031 plan | Add cascade and invalid-computed-value tests |



## Image sizing — L1050 (authored, unverified)

| Feature | Status | Evidence | Remaining work |
|---|---|---|---|
| SVG 2 image CSS width/height cascade over XML presentation attributes | Authored — unverified | image_element_test.go — TestImageSizingCascadeAndConstraintRendering | Execute tests; compare with browser/WPT output |
| Image min/max constraints with stylesheet and inline declarations | Authored — unverified | image_element_test.go — TestImageSizingCascadeAndConstraintRendering; TestImageInlineCascadeInheritedConstraintsAndVariables | Execute tests; add nested transformed viewport parity |
| CSS-wide keywords and inherited custom-property sizing inputs | Authored — unverified | image_element_test.go — TestImageInlineCascadeInheritedConstraintsAndVariables | Verify full cascade/layer matrix and browser parity |
| Invalid-at-computed-value geometry and negative min/max constraints | Authored — unverified | image_element_test.go — TestImageInlineCascadeInheritedConstraintsAndVariables; TestImageInvalidAndNegativeMinMaxConstraints | Execute tests; confirm invalid-value behavior against CSS sizing rules |
| Intrinsic-ratio versus no-ratio min/max constraint behavior | Authored — unverified | image_element_test.go — TestImageInvalidAndNegativeMinMaxConstraints; existing L1046–L1049 sizing matrix | Complete nested viewport, preserveAspectRatio, and embedded-SVG metadata audit (L1051) |

The L1050 source audit did not justify a production-code change. These rows record authored regression coverage only; they are not executed or reference-compared evidence.


## Image sizing — L1051 transformed viewport (authored, unverified)

| Feature | Status | Evidence | Remaining work |
|---|---|---|---|
| Min/max-constrained auto image under nested non-zero-origin viewBox and non-uniform viewport mapping | Authored — unverified | image_element_test.go — TestImageNestedTransformedViewportMinMaxRasterParity | Execute; compare with browser/WPT |
| Nested meet/slice/none mapping under translated, rotated, and skewed ancestor transforms | Authored — unverified | image_element_test.go — TestImageNestedTransformedViewportMinMaxRasterParity | Execute; add overflow/clipping and mixed min/max cases |


## Image sizing — L1051 embedded SVG intrinsic metadata (authored, unverified)

| Feature | Status | Evidence | Remaining work |
|---|---|---|---|
| Absolute root width/height define intrinsic dimensions and ratio | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingCSSAndPercentageMetadataMatrix | Execute; compare with browser/WPT |
| CSS absolute sizing overrides XML presentation dimensions | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingCSSAndPercentageMetadataMatrix | Add stylesheet selector and cascade-priority permutations |
| Percentage/auto/CSS-wide dimensions are excluded from intrinsic dimensions | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingCSSAndPercentageMetadataMatrix | Execute and verify invalid computed-value cases |
| ViewBox ratio remains available when root dimensions are percentages | Authored — unverified | image_element_test.go — TestEmbeddedSVGImagePercentageRootDimensionsUseViewBoxRatioNotPercentages | Execute geometry/raster parity and browser comparison |
| Custom-property absolute root dimensions contribute intrinsic metadata | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingCSSAndPercentageMetadataMatrix | Execute and test stylesheet custom-property cascade |


| Stylesheet absolute/percentage root dimensions and invalid winning var() | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingStylesheetAndInvalidVariables | Execute; verify full CSS cascade and computed-value behavior |


| Stylesheet cascade and invalid winning custom-property metadata | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingStylesheetAndInvalidVariables | Execute; verify selector/cascade and invalid-at-computed-value handling |


## Image sizing — L1051 extreme intrinsic ratio (authored, unverified)

| Feature | Status | Evidence | Remaining work |
|---|---|---|---|
| Finite ratio producing overflow while deriving missing height | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingExtremeFiniteRatioDoesNotOverflow | Execute and verify fallback behavior |
| Finite ratio producing underflow-to-zero while deriving missing height | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingExtremeFiniteRatioDoesNotOverflow | Execute and verify fallback behavior |
| Finite ratio producing overflow/underflow while deriving missing width | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingExtremeFiniteRatioDoesNotOverflow | Execute and verify fallback behavior |
| Representable extreme derived dimensions remain intact | Authored — unverified | image_element_test.go — TestEmbeddedSVGIntrinsicSizingExtremeFiniteRatioDoesNotOverflow | Execute and compare with reference implementation |


## Clipping paths — geometric bounds at extreme finite magnitudes (L1163–L1164)

| Area | Status | Current evidence | Remaining work |
|---|---|---|---|
| `objectBoundingBox` clipping rejects a finite-endpoint geometry whose derived span overflows float64 | Covered (targeted; authored, unverified) | `clip_test.go` — `TestClipPathObjectBoundingBoxRejectsUnrepresentableGeometrySpan` | Execute focused test; audit related transformed/stroked/reference geometry paths |
| `objectBoundingBox` clipping preserves a large but representable span mapped through a large-origin `viewBox` | Covered (targeted; authored, unverified) | `clip_test.go` — `TestClipPathObjectBoundingBoxPreservesLargeRepresentableGeometrySpan` | Execute test; compare raster output with an independent SVG renderer |

These rows describe two bounded edge cases only. They do not imply complete coverage of SVG 1.1 Chapter 14 clipping semantics or a protocol coverage percentage.


## ClipPath normative-scope reconciliation — L1165

The L1163–L1164 extreme-span cases map to SVG 1.1 Second Edition §14.3.2 (`clipPath` / `clipPathUnits`) and §7.7 (`viewBox`). The float64 overflow rejection and `ErrUnsupportedTransform` expectation are implementation robustness behavior, not normative SVG error semantics.

| Bounded behavior | Status | Evidence | Not established |
|---|---|---|---|
| Object-bounding-box clip mapping with an unrepresentable finite-endpoint span is rejected safely | Authored — unverified | `clip_test.go` — `TestClipPathObjectBoundingBoxRejectsUnrepresentableGeometrySpan` | General transformed/stroked/reference bounds or normative error value |
| Large representable object-bounds span maps through a large-origin root viewBox into a bounded viewport | Authored — unverified | `clip_test.go` — `TestClipPathObjectBoundingBoxPreservesLargeRepresentableGeometrySpan` | All viewBox alignments, nested viewports, degenerate bounds, or allocation limits |

Do not infer chapter-wide clipping coverage or a numeric protocol coverage percentage from these cases.


## L1286 — conditional-processing attributes on referenced paint-server roots

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Mask root ignores requiredFeatures/requiredExtensions/systemLanguage for reference applicability | Authored — unverified | mask_test.go — TestMaskConditionalAttributesDoNotDisableReference | Execute focused test and compare with SVG 1.1 / SVG 2 reference behavior |
| Mask descendant graphics still apply conditional-processing tests | Authored — unverified | Same test: unsupported full-size child is skipped; eligible half-size child defines mask | Execute and verify mask alpha |
| Pattern root ignores requiredFeatures/requiredExtensions/systemLanguage for reference applicability | Authored — unverified | pattern_test.go — TestPatternConditionalAttributesDoNotDisableReference | Execute focused test and compare with reference renderer |
| Pattern descendant graphics still apply conditional-processing tests | Authored — unverified | Same test: unsupported full-tile child is skipped | Execute and verify tile repetition |
| LinearGradient root remains usable when all three conditional attributes are present | Authored — unverified | gradient_test.go — TestGradientConditionalAttributesDoNotDisableReference | Execute focused test and compare stop interpolation |
| RadialGradient root conditional-attribute applicability | Planned | L1286 resource-root audit; shared gradient resolver | Add radial-specific regression if the shared parser path does not adequately establish parity |

These assertions are authored evidence only. They do not increase verified SVG protocol coverage until execution and reference comparison are complete.


L1286 addendum: radialGradient root applicability is now **Authored — unverified**, evidenced by `gradient_test.go — TestRadialGradientConditionalAttributesDoNotDisableReference`. Execute and compare the center/edge interpolation before treating this slice as covered.


## L1287 — conditional-processing attributes on referenced Marker and Filter roots

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Marker root ignores requiredFeatures/requiredExtensions/systemLanguage for reference applicability | Authored — unverified | marker_test.go — TestMarkerConditionalAttributesDoNotDisableReference | Execute and compare marker viewport/paint result |
| Marker descendant graphics retain conditional processing | Authored — unverified | Same test: unsupported child path skipped, eligible rectangle painted | Execute and verify marker child traversal |
| Filter root ignores requiredFeatures/requiredExtensions/systemLanguage for reference applicability | Authored — unverified | filter_test.go — TestFilterConditionalAttributesDoNotDisableReference | Execute and compare filter output |
| Filter primitive conditional-processing attributes | Planned | L1287 source audit: filter primitives are consumed directly in applySVGFilter | Determine normative behavior and implement/test per primitive |
| Structured Filter descendants conditional processing | Planned | L1287 source audit: feMergeNode and lighting/component-transfer child lists use specialized parsers | Audit nested child applicability and add grouped tests |

These entries do not increase verified protocol coverage until the tests are executed and compared with a reference implementation.


## L1288 — conditional processing on top-level Filter primitives

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Ineligible Filter primitive is omitted from active primitive graph | Implemented — unverified | filter.go — shallow active Filter view in applySVGFilter | Execute focused test and verify default-input behavior |
| All filter preflight and execution paths use the same eligible primitive list | Implemented — unverified | applySVGFilter passes filtered resource to validation/dependency/execution helpers | Execute focused and full tests |
| feDropShadow participates in conditional primitive classification | Implemented — unverified | engine.go — svgFilterPrimitiveElement | Add a focused feDropShadow conditional case if needed |
| Structured Filter child conditional processing | Planned | L1289 | Audit feMergeNode, feFunc*, and lighting child semantics |

Do not count this implementation as verified SVG protocol coverage until tests execute and reference behavior is confirmed.


## L1277–L1282 — SVG 1.1 ClipPath content-model audit

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Image child | Rejected by renderer — unverified | `clip_test.go` — `TestClipPathImageChildIsRejectedBySVG11ContentModel` | Keep out of SVG 1.1 child set; verify error handling |
| Nested svg child | Rejected by renderer — unverified | `clip_test.go` — `TestClipPathNestedSVGChildIsRejectedBySVG11ContentModel` | Track any extension separately from SVG 1.1 |
| switch child | Rejected by renderer — unverified | `clip_test.go` — `TestClipPathSwitchChildIsRejectedBySVG11ContentModel` | Conditional processing belongs on clipPath resource |
| clipPath resource conditional attributes | Implemented — unverified | `TestClipPathConditionalAttributesDoNotDisableReference` | Verify requiredFeatures, requiredExtensions, and systemLanguage do not disable a referenced clipPath per SVG 1.1 §5.8.6 |
| use directly references a basic shape | Implemented — unverified | `TestClipPathUseRequiresDirectGeometryReference` | Execute positive path/shape and negative indirect-reference cases |
| use references group or another use | Rejected by renderer — unverified | Same grouped use-reference test | Verify error behavior against SVG 1.1 error processing |

Text and positive-size foreignObject remain unsupported renderer capabilities. The SVG 1.1 content model is the denominator; do not count unsupported elements or invalid content as positive coverage.


## L1283 — non-geometry ClipPath children

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Descriptive children title/desc/metadata | Implemented — unverified | `engine.go`; `TestClipPathDescriptiveAndAnimationChildrenDoNotContributeGeometry` | Execute equivalence test; verify parser handles all metadata forms |
| Animation children in static rendering | Ignored as non-geometry — unverified | Same grouped equivalence test | Audit full SVG 1.1 animation element set and static-profile behavior |


## L1284 — ClipPath use reference URI matrix

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| SVG2 href direct local geometry target | Covered (targeted) — unverified | `clip_test.go`: `TestClipPathUseReferenceHrefVariants` | Execute positive raster assertions |
| Legacy XLink href fallback | Covered (targeted) — unverified | Same grouped test | Execute namespace-aware parser/render case |
| Percent-encoded local fragment | Covered (targeted) — unverified | Same grouped test | Execute decoded identifier case |
| Empty href precedence, missing target, external IRI, foreign namespace, indirect group | Rejected by current renderer — unverified | Same grouped test | Separate renderer limitations from normative errors; audit partial-document error behavior |


## L1285 — ClipPath child visibility and union

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Multiple visible child silhouettes use logical OR | Covered (targeted) — unverified | `clip_test.go`: `TestClipPathVisibleChildrenAreUnionedAndInvisibleChildrenSkipped` | Execute two-lobe pixel checks |
| display:none child excluded | Covered (targeted) — unverified | Same grouped test | Execute |
| visibility:hidden child excluded | Covered (targeted) — unverified | Same grouped test | Execute inherited visibility and child override matrix |


## L1286 — child-level nested clipping

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| clip-path on an individual ClipPath child | Covered (targeted) — unverified | `clip_test.go`: `TestClipPathChildClipPathIntersectsBeforeSiblingUnion` | Execute full-pixel parity test |
| clip-path on the ClipPath resource itself | Unsupported gap — audited | No positive regression yet | Implement aggregate-silhouette intersection without changing the referenced coordinate system |


## L1287 — resource-level ClipPath intersection

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Resource-level clip-path intersection with userSpaceOnUse | Implemented — unverified | `engine.go`; `clip_test.go`: `TestClipPathResourceClipPathIntersectsAggregateSilhouette` | Execute pixel parity test |
| Resource-level clip-path intersection with objectBoundingBox | Implemented — unverified | Same grouped test | Execute and audit aggregate bounds with multiple child shapes |


## L1288 — multi-child resource intersection and CSS

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Resource clip-path intersects aggregate multi-child union | Implemented — unverified | `clip_test.go`: `TestClipPathResourceClipPathIntersectsMultiChildUnion` | Execute pixel parity test |
| CSS style declaration on clipPath resource | Implemented — unverified | Same grouped test | Execute and verify CSS-vs-presentation precedence |


## L1289 — resource transform composition

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| clipPath translation with resource-level clip-path | Covered — unverified | `clip_test.go`: `TestClipPathResourceClipPathTransformOrdering` | Execute exact pixel span assertions |
| clipPath non-uniform scaling with resource-level clip-path | Covered — unverified | Same grouped test | Execute; add rotation/skew |
## L1290 — recursive resource references

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Self-referential resource-level clip-path | Terminates — unverified | `clip_test.go`: `TestClipPathResourceClipPathCyclesTerminate` | Execute; confirm error semantics |
| Mutually-referential resource-level clip-path | Terminates — unverified | Same grouped test | Execute; add mixed child/resource cycle and depth limit |


## L1291 — clipPathUnits default and invalid values

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Omitted clipPathUnits defaults to userSpaceOnUse | Covered — unverified | `clip_test.go`: `TestClipPathUnitsDefaultAndInvalidValue` | Execute full-pixel equivalence |
| Invalid clipPathUnits enumeration | Rejected by renderer — unverified | Same grouped test | Confirm exact SVG 1.1 error recovery |
| Degenerate objectBoundingBox target | Existing targeted coverage | `TestClipPathObjectBoundingBoxDegenerateTargetBoundsFailClosed` | Re-run with nested resource-level intersection |


## L1292 — transformed resource objectBoundingBox intersection

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Resource-level objectBoundingBox clip with rotated ClipPath | Added — unverified | `clip_test.go`: `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew` | Execute inside/outside probes; compare reference render |
| Resource-level objectBoundingBox clip with skewed ClipPath | Added — unverified | Same grouped test | Execute; add skewY and compound transform |
| Target translation composed with resource transform | Added — unverified | Same grouped test | Execute exact pixel assertions |


## L1293 — mixed ClipPath cycles

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Child references containing ClipPath | Added — unverified | `clip_test.go`: `TestClipPathMixedChildAndResourceCyclesTerminate` | Execute; confirm error recovery |
| Child-level reference reaches resource-level cycle | Added — unverified | Same grouped test | Execute; test reference-depth boundary |


## L1294 — resource reference-depth boundary

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Exactly maxSVGReferenceDepth resource references | Added — unverified | `clip_test.go`: `TestClipPathResourceReferenceDepthBoundary` | Execute exact-limit case |
| One resource reference beyond the limit | Added — unverified | Same grouped test | Execute and verify ErrDocumentTooComplex |
| Deferred intermediate surface release on depth error | Source-reviewed | `engine.go`: deferred release callbacks for layer/mask/intersection surfaces | Add direct budget-accounting assertion if stable |


## L1295 — mixed use/ClipPath reference-depth budget

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Alternating use + ClipPath chain at combined limit | Added — unverified | `clip_test.go`: `TestClipPathMixedUseReferenceDepthBoundary` | Execute exact-limit case |
| One alternating reference pair beyond combined limit | Added — unverified | Same grouped test | Execute and verify ErrDocumentTooComplex |
| Cross-kind budget includes mask/filter/pattern scopes | Source-reviewed | `engine.go`: `activeSVGReferenceDepth` | Add cross-kind tests where practical |


## L1296 — resource-level intersection allocation failure

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Nested intersection surface budget exhaustion | Added — unverified | `clip_test.go`: `TestClipPathResourceIntersectionBudgetFailureRestoresState` | Run test and verify intended allocation boundary |
| ClipPath recursion stack unwind | Added — unverified | Same test | Runtime assertion |
| Pixel reservation preserved on failure and reusable after release | Added — unverified | Same test | Runtime assertion |
| Retry after restoring pixel budget | Added — unverified | Same test | Runtime assertion |


## L1297 — invalid nested resource values

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Malformed resource-level clip URL | Added — unverified | `clip_test.go`: `TestClipPathResourceInvalidIRILeavesResourceGeometryUnclipped` | Normative behavior cross-check |
| Unresolved local resource fragment | Added — unverified | Same test | Normative behavior cross-check |
| External resource IRI | Added — unverified | Same test | Normative behavior cross-check |
| Nested invalid clipPathUnits error unwind and retry | Added — unverified | `clip_test.go`: `TestClipPathNestedInvalidUnitsRestoresBudgetAndStack` | Execute test and classify explicit error as renderer policy |


## L1298 — skewY resource transform

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Resource-level objectBoundingBox intersection under skewY | Added — unverified | `clip_test.go`: `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew` | Run pixel probes; independent renderer comparison |


## L1298b — compound transform composition

| Feature slice | Status | Evidence | Remaining gap |
|---|---|---|---|
| Translation plus skewY on resource-level objectBoundingBox intersection | Added — unverified | `clip_test.go`: `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew/translated_skewY_resource` | Validate expected pixels and transform-list order with runtime/independent renderer |


### CSS cascade-layer resource failure atomicity (L1799)

Budget-exhausted style elements no longer leak partial layer registrations into subsequent style elements. The stylesheet's emitted rules and layer registry are rolled back as one unit. Automated regression coverage is authored; runtime and independent-browser validation remain pending.


### CSS layer-order statements at top-level and nested scopes (L1800)

Grouped regression coverage now checks source-order registration for top-level and nested comma-separated layer-order statements, independently of subsequent block encounter order. Runtime and independent-renderer validation remain pending.


### Important and unlayered CSS layer cascade precedence (L1801)

Grouped tests cover normal unlayered precedence and reversed important-layer ordering, including comparison against unlayered stylesheet and inline important declarations. Runtime/browser validation remains pending.


### Nested parent/child CSS layer cascade ordering (L1802)

Grouped tests cover normal precedence of a parent's implicit sublayer over its nested child and the reversed important precedence, where the nested child wins. The existing iterative flattening implementation is retained. Runtime/browser validation remains pending.


### Dotted nested-layer identity and innermost revert-layer (L1803)

Grouped regressions cover canonical identity/order shared by dotted and block-nested declarations, plus three-level `revert-layer` rollback that exposes the parent layer's value. Runtime and independent-renderer validation remain pending.


### Anonymous nested-layer isolation and cross-stylesheet ordering (L1804)

Grouped regressions cover independent anonymous nested-layer identity, rollback isolation, and document-wide layer ordering across multiple style elements. Runtime and independent-browser validation remain pending.


### Important revert-layer in nested and anonymous layers (L1805)

Grouped tests cover nested important rollback scope and reversed important ordering across independent anonymous layers. Runtime and independent-browser validation remain pending.


### CSS layer syntax recovery (L1806)

Added coverage for recovery after malformed layer paths and invalid layer-order lists, ensuring later valid layer rules remain discoverable. Runtime and browser validation remain pending.


### Cascade layer count limit (L1807)

Added coverage for maximum layer count, overflow rejection, atomic stylesheet rollback, and clean registration in the next stylesheet. Runtime validation remains pending.


### Anonymous cascade-layer count boundary (L1808)

Added coverage for the maximum number of anonymous layers, one-over-limit rejection, atomic rollback, and recovery of layer registration in the next stylesheet. Empty blocks isolate count accounting from scan-budget exhaustion. Runtime validation remains pending.
