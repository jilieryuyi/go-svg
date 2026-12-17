# SVG Conformance Phase L43 — Viewport overflow and test consolidation

Date: 2026-12-16

## Development constraints

- Work directly on `main`; do not create branches or pull requests.
- Keep the runtime dependency set within the Go standard library and preserve the public API.
- Treat GitHub Actions runner-allocation failures as infrastructure noise during this development window; never describe an unexecuted check as passing.
- Keep tests for the same implementation module together in one descriptive `*_test.go` file. Add cases to the existing module test file instead of creating one-file-per-regression tests.
- When consolidating historical tests, preserve every test and helper, merge imports, check for duplicate declarations, and remove the donor file only after the consolidated file is written.

## Completed in this slice

The following legacy test files have been folded into their owning module suites without intentionally changing test logic:

| Destination | Consolidated file |
|---|---|
| `path_parser_test.go` | `arc_test.go` |
| `geometry_bounds_test.go` | `cubic_bounds_regression_test.go` |
| `stroke_test.go` | `dash_array_limits_test.go` |
| `paint_test.go` | `current_color_test.go` |
| `group_opacity_test.go` | `root_opacity_test.go`, `opacity_percent_test.go` |
| `viewbox_parser_test.go` | `preserve_aspect_ratio_parser_test.go` |
| `reference_test.go` | `url_reference_tokenizer_test.go` |

This removes eight standalone test files while retaining their cases in the module-level suites. The additional merges group root/group opacity and opacity percentage cases, viewBox/preserveAspectRatio parsing, and fragment-reference/tokenizer behavior. The Go test suite has not been executed in this environment; this change is source consolidation, not a test-pass claim.

## L43 — SVG viewport overflow and clipping audit

The current SVG 2 editor's draft activity includes clarifications around overflow behavior for nested `svg`, `symbol`, and `marker` viewports. The next implementation slice is to audit the renderer's viewport establishment and clipping boundaries against the SVG 2 viewport/overflow rules, while keeping SVG 1.1 behavior separately traceable.

### Work order

1. Trace root and nested `svg` viewport creation, `viewBox` mapping, and overflow clipping.
2. Trace `symbol` instantiation through `use`, including viewport dimensions, `preserveAspectRatio`, and clipping.
3. Trace marker viewport clipping independently from marker geometry and host clipping.
4. Add a compact table-driven pixel matrix for default overflow, explicit `visible`, and clipping values where the selected SVG edition defines them; include nested transforms and non-zero `viewBox` origins.
5. Add malformed/degenerate viewport and extreme-coordinate cases to preserve bounded behavior.
6. Compare canonical fixtures with an independent renderer when available; keep authored, executed, and reference-compared evidence separate.

### Acceptance criteria

- Each case is linked to the applicable SVG 1.1 or SVG 2 clause.
- Viewport clipping is applied at the correct coordinate-space boundary and composes with ancestor clips, masks, and group opacity.
- No viewport or marker surface is allocated outside existing render/pixel budgets.
- Tests are grouped in the existing viewport/marker module test files; do not create a separate file for each case.
- Run focused and full `go test ./...` plus `go vet ./...` when a compatible Go environment is available.
- Do not publish a global SVG coverage percentage until the S0 clause-level denominator and explicit static-rendering exclusions are fixed.

## Following slices

After L43, continue the S0 clause inventory and close the existing unverified acceptance gates in Pattern, Filter Lighting, and Background inputs. Then audit text/font support and explicitly classify interactive, animated, scripted, accessibility-only, and external-resource-dependent behavior as excluded or separately scoped. A 100% target applies only to a clearly defined static-rendering profile, not all of SVG 1.1/2.


### L519 — Marker reference cycles and stack isolation (2026-12-16)

- Planned focused coverage in the existing marker_test.go: self-reference, mutual A↔B reference cycles, and independent sibling hosts after cycle traversal.
- The new pixel fixtures require each host to retain its own context-stroke (red versus blue), while recursive re-entry terminates safely.
- No new test file and no production-code change in this slice. The cases are source-authored and committed; Go execution, full-suite validation, and independent renderer comparison remain pending.
- Follow-up still required: explicit maximum-depth boundary and error-path cleanup through nested <use> plus Marker references. Do not treat the cycle fixtures as proof of full SVG reference-depth conformance.


#### L519 implementation — shared reference-depth accounting

- Production change: Marker traversal now consults the common active reference-depth counter, including active `<use>`, `<clipPath>`, Mask, and Filter reference stacks, instead of counting only the shared use/Marker map.
- Regression: a Marker chain nested under `<clipPath>` must fail at the aggregate depth limit with `ErrDocumentTooComplex`; temporary pixel allocations and mask/filter stacks must unwind.
- Test remains consolidated in `marker_test.go`. The source is committed but not yet executed; full-suite and independent reference-renderer checks remain outstanding.


#### L519 — Marker plus nested `<use>` depth

- Added a regression in `marker_test.go` where Marker content instantiates a chain of `<use>` references. The Marker entry and use entries must share the global reference-depth budget and fail with `ErrDocumentTooComplex` at the limit.
- The test also checks temporary surface release and mask/filter stack cleanup. It is authored but not yet executed; pixel output and independent renderer comparison are still pending.


#### L519 — Mixed reference-stack boundary regressions

- Added Marker → nested `<use>` chain coverage to prove Marker and `<use>` share the same depth budget.
- Added direct Marker admission tests with the Mask stack or Filter stack already at the configured depth limit. Both must reject the new Marker with `ErrDocumentTooComplex` and leave the pre-existing stack unchanged.
- Tests are consolidated in `marker_test.go`. No claim of runtime pass: Go test/vet and independent renderer checks are still pending.


#### L519 — Marker stack cleanup on error returns

- Added two failure-path regressions: malformed Marker `viewBox` after reference admission, and temporary-surface allocation exhaustion after admission.
- Both assert the active Marker ID is removed from `useStack`; the allocation case also asserts the pixel budget is unchanged.
- Production code already explicitly unwinds these branches; this test locks the behavior. Runtime tests and independent renderer comparison remain pending.


#### L519 follow-up — Marker descendant failure cleanup

- Added `TestMarkerReferenceStackAndSurfaceAreRestoredAfterChildRenderError` to exercise a child transform parse failure after temporary Marker surface allocation.
- The regression asserts the original transform error class, empty Marker reference stack, and full release of temporary pixel accounting.
- Together with early `viewBox` and allocation-exhaustion cases, this now exercises three distinct error-unwind stages. Runtime tests remain pending.


#### L520 — Context paint through multiple nested `<use>` instances

- Added `TestMarkerContextPaintIsolatedAcrossMultipleNestedUses` in the existing `marker_test.go` module test file.
- The Marker references an outer reusable group, which references a second reusable group containing the painted rectangle. `context-fill` and `context-stroke` are checked against two sibling hosts with different paints.
- This extends the existing one-level Marker→`<use>` coverage to a two-level instance chain. Runtime/pixel verification is pending.


#### L520 follow-up — Gradient context through nested Marker instances

- Added `TestMarkerNestedUseContextFillPreservesHostGradient` in `marker_test.go`.
- A Marker traverses two nested `<use>` references before painting with `context-fill`; sibling hosts provide distinct `userSpaceOnUse` gradients.
- The test checks opaque, distinct output samples to catch paint-server context loss or cross-host leakage. Runtime and reference-renderer verification remain pending.


#### L520 follow-up — Context paint with nested use transforms

- Added `TestMarkerNestedUseTransformsPreserveHostContextFill` to `marker_test.go`.
- Nested reusable groups apply translation and scaling at different `<use>` levels inside a Marker.
- Pixel-region assertions require the transformed marker instances to retain the red and blue `context-fill` supplied by their respective hosts. Runtime verification remains pending.


#### L520 follow-up — Transformed context-stroke and nested-use error cleanup

- `TestMarkerNestedUseTransformsPreserveHostContextStroke` checks host-specific red/blue `context-stroke` through nested translated/scaled `<use>` instances in Marker content.
- `TestMarkerNestedUseErrorRestoresReferenceStacksAndSurface` exercises an invalid descendant transform reached through a Marker child `<use>`, asserting the shared reference stack and temporary surface budget are restored.
- These are static regression additions; runtime/pixel validation remains pending.


#### L520 follow-up — Pattern context and reference-stack assertion precision

- `TestMarkerNestedUseContextFillPreservesHostPattern` verifies red/blue host Pattern paints remain distinct through a two-level nested `<use>` chain inside Marker content.
- Corrected `TestMarkerNestedUseErrorRestoresReferenceStacksAndSurface` to inspect the actual shared use-reference stack (which tracks both Marker and `<use>` references) and the separate clip stack. The assertions now reflect the renderer's parameter semantics rather than treating Marker references as a separate stack.
- Runtime and pixel verification remain pending.


#### L521 — Pattern context-stroke through nested Marker/use content

- Added `TestMarkerNestedUseContextStrokePreservesHostPattern` to the existing `marker_test.go`.
- Two sibling hosts supply distinct red/blue user-space Pattern strokes. Marker content passes `context-stroke` through two nested `<use>` references before painting a rectangle outline.
- Disjoint pixel-region assertions require each Marker instance to retain its own host Pattern paint, complementing L520's context-fill Pattern case.
- No new test file or production change. Local Go execution and independent browser/reference-renderer comparison remain pending; status is authored / unverified.


### L522 — Nested SVG overflow value matrix (2026-12-16)

- Added TestNestedSVGOverflowClippingValueMatrix to the existing engine_viewport_test.go; no new test file.
- The table covers the nested viewport's initial behavior, explicit hidden, clip, scroll, and visible.
- Each case uses a translated nested viewport, a non-zero viewBox origin, and content extending beyond the viewport. It asserts one interior pixel and one exterior pixel so the test distinguishes viewport clipping from viewBox mapping.
- This is authored source-level coverage only. Local Go execution, full-suite/vet, and independent renderer comparison remain pending; no pass is claimed.

## Next implementation plan — L523

1. Extend the viewport matrix to symbol instances created by use, covering omitted and explicit width/height, preserveAspectRatio meet/slice/none, and overflow clipping at the symbol viewport boundary.
2. Verify nested SVG clipping composition with ancestor clipPath, Mask, group opacity, and nested transforms; keep each cross-feature fixture in engine_viewport_test.go unless an existing owning module suite is more appropriate.
3. Audit invalid, zero, negative, percentage, and very large viewport dimensions against SVG 1.1/SVG 2 rules; distinguish ignored invalid overrides from rendering-disabled zero extents.
4. Add only cases that expose a missing normative behavior or a real implementation defect. Then update the clause inventory and continue S0 static-rendering feature enumeration.
5. Run focused and full Go tests/vet when an executable Go environment is available; keep authored, executed, and reference-rendered evidence separate.

L523 remains a planned slice; do not mark L43 complete until its viewport, symbol, marker, and acceptance checks have evidence.


### L523 — Symbol viewport overflow and aspect-ratio parity (2026-12-16)

- Added TestUseSymbolViewportOverflowAndAspectRatioParity to the existing use_test.go; kept symbol/use behavior with the existing use-module tests rather than creating another file.
- Compares a directly nested SVG viewport with an equivalent symbol instantiated through use, pixel-by-pixel, for preserveAspectRatio meet, slice, and none.
- Exercises symbol overflow hidden, visible, clip, and scroll; for the none mapping, also checks that visible paints beyond the viewport while the clipping values do not.
- This is source-authored regression coverage. Test execution and independent browser/reference-renderer comparison remain pending.

## Next implementation plan — L524

1. Add symbol/use viewport dimension override cases: omitted dimensions, valid absolute and percentage overrides, zero, negative, malformed, and non-finite values. Assert the exact SVG 2 fallback or non-rendering behavior for each.
2. Verify that symbol overflow is computed from the symbol's own presentation/style cascade and that use-instance dimensions do not leak between sibling instances.
3. Add one focused composition fixture for symbol viewport clipping combined with ancestor clipPath, mask, and group opacity; avoid duplicating existing independent feature tests.
4. Audit symbol child percentage lengths against the instantiated symbol viewBox and containing viewport, including sibling instance isolation.
5. Run focused use/viewport tests, full go test, and go vet when executable repository access is available; record each evidence level separately.

L43 remains open until symbol viewport dimensions, overflow, and cross-feature composition have been verified.


### L524 — Symbol/use viewport dimension overrides (2026-12-16)

- Added TestUseSymbolViewportDimensionOverrideMatrix to the existing use_test.go.
- Invalid negative and malformed use width/height overrides are compared pixel-for-pixel with the symbol's declared dimensions, ensuring the invalid override is ignored rather than corrupting the template dimensions.
- Added zero-dimension non-rendering checks, an absolute override expansion check, and a percentage override check against the root containing viewport.
- These are source-authored tests; runtime execution and independent reference-renderer validation remain pending.

## Next implementation plan — L525

1. Audit percentage width/height resolution for nested use inside transformed and nested SVG viewports; confirm the reference viewport is the nearest established viewport, not the raster output dimensions.
2. Verify sibling symbol instances with different dimensions and presentation properties do not mutate or leak cloned attributes/style state.
3. Add one composition test for symbol viewport clipping with ancestor clipPath, mask, and group opacity, reusing existing fixture helpers where possible.
4. Review symbol width/height attribute parsing and use overrides for CSS units (px, em, physical units) and malformed numeric syntax; document unsupported units separately from SVG protocol behavior.
5. Run focused tests and the complete Go test/vet suite when executable access is available; update clause evidence before declaring L43 complete.

L43 remains open pending percentage reference-viewport and instance-isolation evidence.


### L525 — Percentage viewport and sibling-instance isolation (2026-12-16)

- Added TestUseSymbolSiblingViewportDimensionIsolation to verify that three instances of one symbol with different viewport dimensions render independently and do not leak dimensions into adjacent instances.
- Added TestUseSymbolPercentageDimensionsUseNearestViewport to verify percentage width/height on use resolve against a nested SVG viewport rather than the full output surface.
- Source review confirmed symbol instantiation clones the symbol node and its attributes before applying valid use-level dimension overrides; each render invocation therefore receives its own SVG viewport setup.
- Tests are authored only. Local execution and independent browser/reference-renderer checks remain pending.

## Next implementation plan — L526

1. Add cross-feature symbol viewport tests combining symbol overflow clipping with ancestor clipPath and mask, and verify group opacity is composited once for the complete use instance.
2. Audit viewport percentages when nested SVGs are transformed, including rotation/skew and viewBox origins, to detect fallback to raster bounds.
3. Verify CSS length units and invalid/non-finite values for symbol and use dimensions; keep parser limitations distinct from normative SVG behavior.
4. Consolidate SVG 2 clause-to-test inventory for symbol/use viewport sizing, clipping, and percentage reference rules.
5. Execute focused and full tests/vet when Go execution is available; do not mark unexecuted tests as passing.

L43 remains open.


### L526 — Symbol viewport clipping and ancestor compositing (2026-12-16)

- Added TestUseSymbolViewportClipMaskAndGroupOpacityComposition in use_test.go.
- One fixture combines symbol overflow hidden, an ancestor user-space clipPath, an ancestor user-space mask, and group opacity.
- The overlapping symbol children assert that group opacity is applied once to the completed instance (approximately 50% alpha), rather than independently to each child paint; additional pixels assert mask and clip exclusion.
- Test source is authored but has not been executed; renderer parity remains unverified.

## Next implementation plan — L527

1. Add transformed nested-viewport percentage tests with rotation, skew, and non-zero viewBox origins; verify width/height references remain in the nearest SVG viewport coordinate space.
2. Audit percentage width/height and CSS absolute units for symbol/use, including em/ex and physical units where the parser supports them.
3. Add explicit malformed, non-finite, and overflow-sized numeric cases without conflating unsupported CSS syntax with normative SVG requirements.
4. Review symbol overflow defaults and computed style inheritance in combination with use presentation attributes and stylesheet rules.
5. Consolidate SVG 2 clause coverage/evidence and run focused/full Go tests and vet when executable access is available.

L43 remains open; no completion claim is made.


### L527 — Transformed nested viewBox percentage parity (2026-12-16)

- Added TestUseSymbolPercentageDimensionsUnderTransformedViewBoxParity in use_test.go.
- The fixture combines a non-zero viewBox origin with nested skew and rotation. It compares percentage dimensions (50% × 100%) against the equivalent resolved absolute dimensions (20 × 20) pixel-for-pixel.
- This isolates viewport percentage resolution from the affine transform: the transform changes placement/orientation, not the established local viewport dimensions.
- Test source is authored; execution and independent browser/reference-renderer validation remain pending.

## Next implementation plan — L528

1. Exercise percentage dimensions in nested viewports with rotation-only and skew-only transforms independently, retaining a combined-transform regression.
2. Audit em/ex and physical CSS length units on use/symbol dimensions against the supported length parser; add tests only for explicitly supported units and document unsupported forms.
3. Verify stylesheet-computed symbol overflow and presentation-attribute cascade for use instances.
4. Add finite-value and extreme-dimension guard tests around use/symbol viewport allocation and ensure errors remain deterministic and bounded.
5. Build a clause-to-test evidence table for SVG 2 symbol/use viewport sizing, clipping, and percentage resolution; run focused/full tests and vet when Go execution is available.

L43 remains open.


### L528 — Physical CSS lengths for use viewports (2026-12-16)

- Updated nestedSVGLength to use the shared SVG number/length parser for non-percentage values, enabling its existing absolute-unit conversions for px, in, cm, mm, q, pt, and pc in nested SVG and use viewport dimensions/coordinates.
- Added TestUseSymbolPhysicalLengthViewportDimensionParity in use_test.go. It compares six physical-unit spellings against an equivalent px viewport pixel-for-pixel.
- em/ex/rem are not included: they require element computed-font context and are not safely resolvable by the current context-free nestedSVGLength helper. They remain explicit follow-up work.
- Test source is authored; Go execution and independent browser/reference-renderer validation remain pending.

## Next implementation plan — L529

1. Introduce computed-font-aware SVG length resolution for em/ex/rem without changing percentage reference semantics.
2. Test rotation-only and skew-only percentage viewport cases separately, alongside the combined transform regression.
3. Verify stylesheet-computed symbol overflow and presentation-attribute cascade for use instances.
4. Add deterministic tests for non-finite, negative, and extreme viewport dimensions and allocation bounds.
5. Build a clause-to-test evidence table for SVG 2 symbol/use viewport sizing, clipping, and percentage resolution; run focused/full tests and vet when Go execution is available.

L43 remains open.


### L529 — Font-relative use viewport dimensions (2026-12-16)

- Added a font-aware nested SVG length resolver for em/ex/rem while preserving percentage and absolute-unit resolution.
- renderNodeContent computes the element style before resolving nested SVG viewport dimensions. use x/y and symbol width/height overrides use the computed font context of the use element.
- Added TestUseSymbolFontRelativeViewportDimensionParity for em/ex/rem dimensions.
- ex currently uses the renderer's existing font-size × 0.5 approximation, not measured font metrics; exact font-metric conformance remains open.
- Test source is authored; Go execution and independent browser/reference-renderer validation remain pending.

## Next implementation plan — L530

1. Correct and expand font-relative test baselines; exercise root rem, inherited em, and font-size on use itself.
2. Test rotation-only and skew-only percentage viewport behavior independently.
3. Verify symbol overflow defaults, stylesheet rules, and use presentation-attribute cascade.
4. Add malformed/non-finite/negative/extreme viewport dimension tests and allocation guards.
5. Build the SVG 2 clause-to-test evidence table; run focused/full tests and vet when Go execution is available.

L43 remains open.


### L530 — Isolated transforms and use style inheritance (2026-12-16)

- Added TestUseSymbolPercentageDimensionsUnderIndividualTransforms with independent rotate-only and skew-only cases, each compared against equivalent absolute viewport dimensions.
- Added TestUseSymbolPresentationStyleInheritance for use presentation attributes, inline style, and stylesheet-computed fill inherited by symbol descendants.
- This is source-level coverage only; test execution and reference-renderer comparison remain pending.

## Next implementation plan — L531

1. Audit font-relative length semantics and correct ex/rem test baselines against computed root and element font sizes.
2. Verify stylesheet cascade precedence and CSS overflow behavior for symbol and use instances, including default overflow clipping.
3. Add malformed, non-finite, negative, zero, and extreme use/symbol viewport dimension tests; review allocation limits.
4. Inspect nested SVG viewport overflow clipping under transforms and non-zero viewBox origins.
5. Build the SVG 2 clause-to-test evidence table and run focused/full Go tests plus vet when execution is available.

L43 remains open.


### L531 — Invalid viewport override hardening (2026-12-16)

- Extended TestUseSymbolViewportDimensionOverrideMatrix with NaN, positive/negative infinity, and numeric-overflow inputs. Each invalid override must be ignored and preserve the symbol template's intrinsic viewport dimensions.
- Existing consolidated tests already cover default/visible/hidden symbol overflow, nested SVG overflow, negative/malformed dimensions, and zero-sized use instances; L531 extends the existing regression matrix rather than duplicating those suites.
- Source-level assertions only; execution and reference-renderer comparison remain pending.

## Next implementation plan — L532

1. Audit computed font-size resolution for root rem, inherited em, and font-size specified directly on use; correct parity fixtures where needed.
2. Verify symbol overflow default semantics against SVG 2 and stylesheet cascade, including overflow on the instantiated viewport.
3. Exercise extreme but finite viewport dimensions and confirm graceful errors without integer/allocation overflow.
4. Inspect nested SVG clipping with rotation/skew and non-zero viewBox origins, checking hidden and visible overflow.
5. Add a traceable SVG 2 clause-to-test evidence table, separating implemented, partially supported, unsupported, and unverified behaviors.

L43 remains open.

### L532 — Root and use-instance font-relative viewport baselines (2026-12-17)

- Audited the current computed-font path for root `rem`, inherited `em`, and `font-size` specified directly on the `<use>` element. The existing resolver already uses the initial 16 CSS px basis for a root `rem` declaration and the computed `<use>` font size for its viewport overrides; no production-code change was justified by this audit.
- Added `TestUseSymbolFontRelativeViewportUsesRootAndUseComputedFonts` to the existing `use_test.go` module suite. It compares root-relative `rem`, inherited `em`, absolute `font-size` on `<use>`, and inherited-relative `font-size` on `<use>` against an equivalent 30px × 15px viewport.
- Kept the regression in the existing use test file; no new test file was introduced.
- Status: **Implemented — unverified**. The test source is committed, but focused/full Go execution and independent browser/reference-renderer comparison have not been run. The `ex` unit still uses the renderer's documented half-em approximation and is not claimed to match font metrics.

## Next implementation plan — L533

1. Add boundary coverage for extremely large but finite `<use>`/`<symbol>` viewport dimensions, including derived matrix overflow and output/resource-budget behavior.
2. Verify malformed and non-finite override handling consistently in both geometry measurement and raster rendering.
3. Exercise symbol and referenced-SVG overflow clipping with stylesheet-computed `overflow`, including transformed instances and non-zero `viewBox` origins.
4. Consolidate the SVG 2 `<use>`/symbol viewport evidence into a clause-to-test table, explicitly separating implemented, partially supported, unsupported, and unverified behavior.
5. Run focused use/viewport tests, `go test ./...`, and `go vet ./...` when a compatible local Go environment is available; compare representative fixtures with an independent browser renderer.

L43 remains open.

### L533 — Finite use viewport values with overflowing derived transforms (2026-12-17)

- Added `TestUseSymbolFiniteViewportOverrideRejectsDerivedMatrixOverflow` to the existing `use_test.go` suite. It supplies finite `1e308` viewport overrides against a `1e-308` symbol viewBox, forcing the derived scale to overflow.
- The regression requires both `nodeGeometryBoundsForUseInstance` and `Render` to return `ErrUnsupportedTransform`, preventing geometry measurement and raster rendering from disagreeing about a non-finite instance matrix.
- No new test file was created. This is a source-level regression; Go execution and independent renderer comparison remain pending.
- Status: **Implemented — unverified**. No claim of full viewport-overflow acceptance is made; broader finite-extreme and allocation-budget boundaries remain open.

## Next implementation plan — L534

1. Add finite-extreme viewport cases whose derived transforms remain representable, checking clipping to the destination and bounded raster work.
2. Extend malformed/non-finite/negative override parity checks across both geometry measurement and raster rendering, including custom-property computed values.
3. Cover stylesheet-computed `overflow` on symbol and referenced SVG instances under translation, rotation, and skew, with non-zero `viewBox` origins.
4. Begin the clause-to-test evidence table for SVG 2 `<use>` and symbol viewport sizing, transform order, overflow, and percentage resolution.
5. Run the focused use/viewport tests, full Go tests, vet, and representative independent-renderer comparisons when execution environments are available.

L43 remains open.
### L534 — Invalid custom-property symbol viewport dimensions (2026-12-17)

- Added `TestUseSymbolInvalidCustomPropertyDimensionsMatchInitialViewport` to `use_test.go`. Missing and cyclic custom-property values invalidate the winning CSS width/height declarations even when presentation attributes provide numeric fallback values.
- The rendered instance is compared pixel-for-pixel with an explicit 100% viewport, and `nodeGeometryBoundsForUseInstance` is checked against the same 80px × 40px extent.
- Kept the test with the existing `<use>` viewport matrix; no new test file was created.
- Status: **Implemented — unverified**. Local Go execution and independent renderer comparison remain pending.

## Next implementation plan — L535

1. Add the SVG 2 `<use>`/symbol clause-to-test evidence table, with separate status fields for parser, computed style, geometry, raster output, and cross-feature composition.
2. Extend overflow clipping coverage for stylesheet-computed `overflow` on symbol and referenced SVG instances under translation, rotation, and skew, including non-zero `viewBox` origins.
3. Add finite-extreme but representable viewport dimensions and verify output clipping and bounded raster work.
4. Review the remaining L43 cross-products for duplicate or overly granular tests; consolidate related cases into the existing use/viewport test files.
5. Run focused use/viewport tests, `go test ./...`, and `go vet ./...` when the repository is available in a compatible local Go environment; compare representative cases with an independent renderer.

L43 remains open.

### L535 — Non-zero nested viewBox origins in three-level Use chains (2026-12-17)

- Added `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` to the existing `use_test.go`.
- The fixture uses non-zero origins in both the middle referenced SVG and its nested SVG viewport. Percentage-based nested viewport positions/dimensions and inner Use positions/dimensions are compared against explicit resolved coordinates.
- A following sibling Use verifies that leaving the nested SVG restores the middle referenced SVG's viewBox origin and percentage basis. Two differently sized outer instances exercise the same source subtree.
- No new test file was created. Status: **Implemented — unverified**; local Go execution and independent browser comparison remain pending.

## Next implementation plan — L536

1. Combine non-zero nested viewBox origins with non-uniform scale, rotation, and skew across the three-level Use chain.
2. Verify nested SVG and referenced-SVG overflow clipping at transformed boundaries with inside/outside pixel assertions.
3. Exercise stylesheet-computed percentage viewport dimensions and overflow values, and require geometry measurement and raster rendering to agree.
4. Keep related cases grouped in `use_test.go` and `engine_viewport_test.go`; avoid one-off test files.
5. Run focused Use/viewport tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons when a compatible local Go environment is available.

L43 remains open.


### L536 — Affine transforms over non-zero nested Use viewports (2026-12-17)

- Added `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` to the existing `use_test.go`.
- The percentage and explicit-coordinate variants share the same three-level Use chain, non-zero middle/nested viewBox origins, nested sibling transition, and composed translation, rotation, non-uniform scale, and skew.
- Pixel-for-pixel output comparison checks that percentage resolution remains consistent when the complete instance chain is transformed.
- No new test file was created. Status: **Implemented — unverified**; local Go execution and independent browser comparison remain pending.

## Next implementation plan — L537

1. Add direct inside/outside pixel assertions for nested SVG and referenced-SVG overflow clipping under the L536 affine transform chain.
2. Cover stylesheet-computed overflow and percentage viewport dimensions, including class declarations and custom-property resolution.
3. Check that geometry-bound measurement and raster rendering agree for transformed, non-zero-origin nested instances.
4. Keep cases grouped in `use_test.go` and `engine_viewport_test.go`.
5. Run focused Use/viewport tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons when a compatible local Go environment is available.

L43 remains open.


### L537 — Stylesheet-computed overflow on nested Use viewports (2026-12-17)

- Added `TestNestedUseViewportStylesheetOverflowClipsAndRestoresSibling` to the existing `engine_viewport_test.go`.
- The fixture applies `overflow:hidden` through a class rule on a nested SVG viewport and an ID rule on a referenced SVG definition.
- Pixel assertions cover the viewport interior, exterior, and a following sibling to detect clip leakage or failure to restore the parent scope.
- No new test file was created. Status: **Implemented — unverified**; focused Go execution and independent browser comparison remain pending. Expected pixel boundaries must be confirmed by running the test.

## Next implementation plan — L538

1. Execute and validate the L537 pixel expectations; investigate actual failures before changing expected output.
2. Cover CSS custom properties used by viewport width, height, and overflow, including inheritance and invalid computed values.
3. Add transformed overflow clip-boundary assertions for the L536 non-zero-origin affine Use chain.
4. Compare geometry-bound measurement with raster output for matching nested viewport cases.
5. Keep cases grouped in `engine_viewport_test.go` and `use_test.go`; run focused/full Go tests and vet when local execution is available.

L43 remains open.


### L538 — CSS custom properties in nested SVG viewport geometry (2026-12-17)

- Updated `nestedSVGViewportProperty` in `engine.go` to substitute CSS custom properties in nested SVG `width`/`height` XML geometry attributes at computed-value time.
- Unresolved or cyclic variables invalidate the winning dimension and use the existing nested viewport auto/zero fallback.
- Added `TestNestedSVGViewportCustomPropertiesResolveDimensionsAndOverflow` and `TestNestedSVGViewportInvalidCustomPropertyUsesInitialValues` to the existing `engine_viewport_test.go`.
- Regressions compare variable-driven geometry and stylesheet overflow against explicit-value reference SVGs, including invalid-at-computed-value behavior.
- No new test file was created. Status: **Implemented — unverified**; local focused Go execution and independent browser comparison remain pending.

## Next implementation plan — L539

1. Cover percentage and unitless nested viewport dimensions supplied by custom properties, including inheritance and local overrides.
2. Exercise nested var() fallbacks and cycles across ancestor/descendant scopes.
3. Compare geometry-bound measurement with raster output for identical variable-driven nested viewport fixtures.
4. Add affine-transform and overflow boundary assertions to variable-driven viewports.
5. Keep related tests in `engine_viewport_test.go` and `use_test.go`; execute focused/full tests and vet when local execution is available.

L43 remains open.


### L539 — Percentage values and fallback chains in nested SVG viewports (2026-12-17)

- Added `TestNestedSVGViewportCustomPropertyPercentagesOverridesAndFallbacks` to the existing `engine_viewport_test.go`.
- Covers inherited percentage custom properties, local overrides, nested `var()` fallbacks, and a cyclic custom-property chain recovered by fallback.
- Compares variable-driven nested viewport placement and dimensions against explicit numeric references at the raster level.
- No new test file or production code change was needed for this slice; existing substitution and percentage geometry paths are exercised together.
- Status: **Implemented — unverified**; Go execution and independent browser comparison remain pending.

## Next implementation plan — L540

1. Compare geometry-bound measurement with raster output for variable-driven nested viewports and non-zero viewBox origins.
2. Exercise variable-driven dimensions through nested `<use>` instances and sibling scope restoration.
3. Add transformed overflow clip-boundary samples using inherited and locally overridden custom properties.
4. Distinguish unresolved/cyclic variable failures from syntactically valid substitutions that are invalid for a specific dimension property.
5. Keep tests grouped in `engine_viewport_test.go` and `use_test.go`; run focused/full tests and vet when local execution is available.

L43 remains open.


### L540 — Variable-driven nested Use geometry and bounds parity (2026-12-17)

- Added `TestVariableDrivenNestedUseViewportMatchesGeometryBoundsAndRaster` to the existing `use_test.go`.
- CSS custom properties on a Use instance provide the referenced SVG viewport dimensions.
- A nested Use resolves percentage geometry against its referenced SVG viewBox, including a non-zero origin on the inner referenced SVG.
- The test checks `nodeGeometryBoundsForUseInstance`, pixel-for-pixel raster equivalence with explicit dimensions, and interior/exterior pixel samples.
- No new test file or production change was required. Status: **Implemented — unverified**; local Go execution and independent browser comparison remain pending.

## Next implementation plan — L541

1. Cover inherited and local custom-property overflow under composed affine transforms, including exact clip-edge and sibling-restoration samples.
2. Distinguish successful var() substitution from invalid nested SVG width/height tokens at computed-value time.
3. Combine variable-driven nested viewports, non-zero viewBox origins, and nested Use percentage coordinates.
4. Compare geometry bounds and raster extents at fractional viewport boundaries.
5. Keep tests in `engine_viewport_test.go` and `use_test.go`; run focused/full Go tests and vet when execution is available.

L43 remains open.


### L541 — Property-invalid substituted dimensions and affine overflow (2026-12-17)

- Added `TestNestedSVGViewportPropertyInvalidCustomPropertyTokensUseAuto` to distinguish successful variable substitution from invalid nested SVG length tokens; expected output is compared with explicit auto/100% sizing.
- Added `TestNestedSVGCustomPropertyOverflowClipsUnderAffineTransformAndRestoresSibling` for inherited hidden overflow, a local visible custom-property override, composed translate/rotate/non-uniform scale, and sibling isolation.
- Both regressions are grouped in the existing `engine_viewport_test.go`; no production change or new test file was needed.
- Status: **Implemented — unverified**; Go execution and independent browser comparison remain pending.

## Next implementation plan — L542

1. Check nested viewport length-token expectations against SVG 2/CSS sizing rules, including valid length functions and unsupported units.
2. Combine custom-property nested viewport dimensions, non-zero viewBox origins, and transformed nested Use percentage geometry.
3. Add exact clip-edge pixel assertions for inherited, overridden, and invalid overflow values.
4. Compare fractional geometry bounds with raster extents around device-pixel boundaries.
5. Keep regressions in existing viewport and Use test files; run focused/full tests and vet when execution is available.

L43 remains open.


### L542 — Fractional variable-driven nested Use with non-zero origin (2026-12-17)

- Added `TestVariableDrivenNestedUseNonZeroOriginFractionalViewportUnderTransform` to the existing `use_test.go`.
- CSS custom properties supply fractional outer Use viewport dimensions (39.5 × 19.25 CSS px).
- The referenced inner SVG has a non-zero viewBox origin; nested Use percentage geometry is resolved within the outer referenced SVG.
- The instance is rendered under translation, rotation, and non-uniform scale.
- The test checks the Use instance geometry bounds and compares the variable-driven raster pixel-for-pixel with an explicit-dimension reference.
- Status: **Implemented — unverified**; Go execution and browser interoperability checks remain pending.

## Next implementation plan — L543

1. Verify nested SVG dimension attribute and presentation-property grammar for calc(), unitless values, and unsupported units before changing semantics.
2. Cover invalid computed overflow values and CSS-wide keywords with exact clip-edge/sibling checks.
3. Add fractional viewport origins to geometry/raster parity cases.
4. Cover a transform directly on a variable-driven nested Use instance.
5. Keep tests in existing viewport and Use files; run focused/full Go tests and vet when execution is available.

L43 remains open.


### L543 — Invalid overflow and transformed fractional Use instance (2026-12-17)

- Added `TestNestedSVGCustomPropertyOverflowInvalidAndCSSWideKeywords` to `engine_viewport_test.go`. It checks invalid custom-property overflow, `initial`, and `inherit` against explicit computed values, including samples beyond the viewport boundary.
- Added `TestVariableDrivenNestedUseInstanceTransformWithFractionalViewportOrigin` to `use_test.go`. The transform is on the Use instance itself; its width/height XML attributes use custom properties, and its referenced content combines fractional nested SVG origins, non-zero viewBox origin, and percentage Use geometry.
- Normative review confirms SVG 2 distinguishes nested SVG/Use width and height XML attributes from CSS sizing properties, while x/y are length-percentage geometry properties. No implementation behavior was changed based solely on unsupported syntax.
- Status: **Implemented — unverified**; Go execution and browser interoperability checks remain pending.

## Next implementation plan — L544

1. Verify var() substitution on nested SVG and Use XML geometry attributes against SVG 2 grammar and browser behavior.
2. Cover unitless numeric and absolute-unit dimensions plus invalid token fallback.
3. Assert transformed Use geometry bounds with fractional instance x/y.
4. Add exact overflow edge samples at fractional viewport placements.
5. Keep tests in existing viewport and Use files; run focused/full tests and vet when execution is available.

L43 remains open.


### L864 — Execute referenced-SVG overflow and clip intersection regressions (2026-12-17)

- Re-ran the failed GitHub Actions job for commit `85f891a7c18830474f0ba9b74b3d7752db5d74e8` after the raw-string delimiter correction in `use_test.go`.
- The retry completed with **failure**. The workflow job endpoint returned no step summaries, and the job-log download endpoint returned `BlobNotFound`; therefore no failing test, compiler, formatter, or vet diagnostic can be attributed.
- The failure is recorded but is not treated as a development blocker, per the project instruction. It is also not assumed to be unrelated to the source changes.
- L857–L863 remain **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed.

Next L865:
1. Continue source-level SVG protocol work without changing behavior based on an undiagnosed CI failure.
2. Prioritize a focused clipPath conformance slice that complements the current userSpaceOnUse root/host intersection matrix, with objectBoundingBox units and transformed referenced instances.
3. Keep related cases in `use_test.go`; do not create another test file.
4. When an executable Go environment or actionable Actions logs become available, run L857–L865 together, then full tests, gofmt, vet, and browser/WPT comparisons.


### L865 — ObjectBoundingBox clip intersection on referenced Use instances (2026-12-17)

- Added `TestUseObjectBoundingBoxRootAndHostClipPathsIntersectUnderTransform` to the existing `use_test.go`.
- The referenced group root applies an `objectBoundingBox` clip to its left half; the `<use>` host applies a separate `objectBoundingBox` clip to the middle/right half.
- A translated Use instance checks that the two independently scoped clips intersect at the expected global pixel range. Samples outside each individual clip and inside the overlap distinguish intersection from either clip replacing the other.
- No new test file or production behavior change was introduced.
- Status: **Authored — unverified**. Local Go execution, gofmt, compilation, full tests, vet, and browser/WPT comparison remain pending. The recent Actions retry did not expose logs, so this case is not represented as passing.

Next L866:
1. Extend the objectBoundingBox clip matrix to fractional target bounds and a non-uniformly transformed Use host, checking that the normalized clip region follows the correct pre-transform object bounds.
2. Add sibling instances with different target bounds to detect accidental reuse of a prior instance's objectBoundingBox.
3. Keep all related tests in `use_test.go`; avoid a new test file.
4. Do not change production clip mapping without executable evidence or a normative mismatch.


### L866 — Fractional per-instance objectBoundingBox clip bounds (2026-12-17)

- Added `TestUseObjectBoundingBoxClipUsesFractionalPerInstanceBoundsUnderNonUniformTransform` to the existing `use_test.go`.
- The fixture uses fractional target origins, two referenced shapes with different widths, root and host `objectBoundingBox` clips, and a non-uniform `scale(2 1)` on each `<use>` host.
- Pixel probes target the predicted intersection and both exterior sides for each differently sized instance, detecting integer rounding, wrong normalized bounds, and accidental cross-instance reuse.
- No production behavior was changed. Status: **Authored — unverified**; local Go execution, gofmt, compile, full tests, vet, and browser/WPT comparison remain outstanding.

Next L867:
1. Verify L865–L866 against actual Go execution and at least one browser/WPT reference before changing clip mapping.
2. Add CSS cascade and computed geometry cases for clipPathUnits only where the SVG spec or observed browser behavior requires them.
3. Keep use/clipPath cases in `use_test.go`; do not create a new test file.
4. Continue documenting unexecuted tests as unverified and do not claim a global coverage percentage.


L866 GitHub Actions observation: workflow run `50016649617` for the L866 test commit completed with conclusion **failure**. Its only job (`test`) exposed no step summaries; the available job-log endpoint again returned `BlobNotFound`. The cause remains undiagnosed. Per project direction, this does not block continued protocol work, but L866 remains **Authored — unverified** and is not counted as passing.


### L867 — Stylesheet clip-path on referenced roots and Use hosts (2026-12-17)

- Added `TestUseStylesheetClipPathOnReferencedRootAndHostIntersect` to `use_test.go`.
- The stylesheet assigns independent `clip-path` URL declarations to a referenced group root and the `<use>` host. Pixel probes distinguish the expected intersection from either clip being dropped or replacing the other.
- This adds CSS selector/declaration coverage to the existing referenced-root/host clip-scope matrix; no production behavior was changed.
- Status: **Authored — unverified**. Go execution, gofmt, compilation, full tests, vet, and browser/WPT comparison remain outstanding.

Next L868:
1. Verify stylesheet cascade precedence against presentation attributes for clip-path on both referenced roots and Use hosts.
2. Cover invalid and unresolved clip-path URL references and confirm failure/fallback behavior against SVG 2/browser behavior.
3. Keep related tests in `use_test.go`; change production code only for a reproducible or normative mismatch.
4. Continue recording execution and CI diagnostics without treating an undiagnosed failure as a pass or as proof of a source defect.


### L868 — CSS clip-path cascade over presentation attributes (2026-12-17)

- Added `TestUseStylesheetClipPathOverridesPresentationAttributesOnBothScopes` to `use_test.go`.
- The referenced group root and `<use>` host each carry a presentation-attribute clip-path that conflicts with a stylesheet declaration. The stylesheet clips overlap in a distinct region; pixel probes detect either presentation hint incorrectly winning and verify the CSS-computed intersection.
- Status: **Authored — unverified**. No Go test, gofmt, compile, vet, full suite, or browser/WPT comparison is claimed.

Next L869:
1. Add focused unresolved and malformed local clip-path URL cases, separating parse errors from resource-resolution fallback.
2. Confirm behavior against SVG 2 and browser output before changing implementation.
3. Keep Use/clipPath cases in `use_test.go`; avoid redundant test files.
4. Preserve explicit unverified status until executable evidence is available.



L868 CI observation: push workflow run `50017143114` completed with conclusion **failure**. The job summary exposes no step details (`steps: null`) and no log URL, so the failure cause cannot be diagnosed from the available result. L868 remains **Authored — unverified**; this is neither evidence of a source defect nor evidence of passing tests.


### L869 — Invalid clip-path URL references on Use scopes (2026-12-17)

- Added `TestUseInvalidClipPathReferencesDoNotApplyClipping` to the existing `use_test.go`.
- The test covers unresolved local fragments and valid fragments that resolve to a non-`clipPath` element. Both invalid-reference forms are exercised on the referenced root and on the `<use>` host.
- Expected behavior follows CSS Masking Level 1 §5.1: an invalid URI reference applies no clipping. This is deliberately distinct from a valid but empty `<clipPath>`, which clips away all content.
- Normative reference: https://www.w3.org/TR/css-masking/#the-clip-path
- Status: **Authored — unverified**. No local Go execution, gofmt, compilation, full tests, vet, or browser/WPT comparison is claimed.

Next L870:
1. Add a focused empty-but-valid clipPath regression on a referenced root and Use host, ensuring it clips all content rather than behaving like an invalid reference.
2. Check circular clipPath references and nested clipPath references separately against SVG 2 error processing.
3. Keep related cases in `use_test.go`; change renderer code only after a reproducible mismatch.
4. Continue distinguishing normative expectations from tests that have actually executed.



L869 CI observation: push workflow run `50017380921` completed with conclusion **failure**. The job summary provides no step details (`steps: null`) and no log URL, so the failure cause is unavailable. L869 remains **Authored — unverified**; no inference is made about whether the new test or an earlier issue caused the failure.


### L870 — Valid empty clipPath on Use scopes (2026-12-17)

- Added `TestUseEmptyClipPathClipsReferencedAndHostScopes` to the existing `use_test.go`.
- A valid `<clipPath>` with no children is applied once to the referenced group root and once to the `<use>` host. Both paint probes must remain transparent because the valid clip region is empty.
- This explicitly contrasts L869: an unresolved or wrong-type URL applies no clipping, while a successfully resolved empty clipPath clips all paint.
- Status: **Authored — unverified**. No local Go execution, gofmt, compilation, full tests, vet, or browser/WPT comparison is claimed.

Next L871:
1. Cover mixed root/host combinations: empty root with non-empty host, and non-empty root with empty host, using paired visible/transparent probes.
2. Inspect cyclic and nested clipPath references against SVG 2/CSS Masking error processing before asserting fallback.
3. Keep related cases in `use_test.go`; modify production code only for a reproduced or normative discrepancy.
4. Keep authored tests explicitly unverified until executable evidence is available.



L870 CI observation: push workflow run `50017580385` completed with conclusion **failure**. The job summary contains no step details (`steps: null`) and no log URL, so the failure cannot be diagnosed. L870 remains **Authored — unverified**; no conclusion is drawn about the cause.


### L871 — Empty/non-empty clipPath intersection across Use scopes (2026-12-17)

- Added `TestUseEmptyClipPathIntersectsNonEmptyClipAcrossScopes` to the existing `use_test.go`.
- Case one applies a valid empty clipPath to the referenced root and a non-empty clipPath to the Use host. Case two reverses the scopes. Both expected intersections are empty, so both paint probes must be transparent.
- This checks that an empty clip is retained in the root/host intersection and is not accidentally replaced by the other scope's non-empty clip.
- Status: **Authored — unverified**. No local Go execution, gofmt, compilation, full tests, vet, or browser/WPT comparison is claimed.

Next L872:
1. Inspect cyclic clipPath references and define expected error handling from SVG 2/CSS Masking before writing assertions.
2. Inspect nested clipPath usage and distinguish clipPath children from references made by clip-path properties.
3. Keep related tests in `use_test.go`; only change production code after executable or normative evidence.
4. Run the accumulated L869–L871 matrix when actionable Go diagnostics are available.



L871 CI observation: push workflow run `50017788957` completed with conclusion **failure**. The job summary exposes no step details (`steps: null`) and no log URL. The cause is therefore undiagnosed; L871 remains **Authored — unverified**.


### L872 — Circular clipPath URL references (2026-12-17)

- Added `TestUseCircularClipPathReferencesAreIgnored` to `use_test.go`.
- The fixture covers a clipPath with a direct self-reference and a pair of clipPaths referencing each other. Both are applied to content rendered through `<use>`.
- Pixel probes assert that the invalid circular reference does not cause unbounded recursion or erase the valid child geometry: paint remains inside the defining clip geometry and remains absent outside it.
- Normative basis: SVG 2 Linking defines direct and indirect self-references as invalid circular references; CSS Masking Level 1 §5.1 says an invalid URI reference applies no clipping. References: https://www.w3.org/TR/2026/CR-SVG2-20261006/linking.html and https://www.w3.org/TR/css-masking/#the-clip-path
- Status: **Authored — unverified**. No local Go execution, gofmt, compilation, full tests, vet, or browser/WPT comparison is claimed. Exact cycle fallback behavior still requires executable conformance confirmation.

Next L873:
1. Cover a clipPath child that uses `<use>` to indirectly reference another element, checking the explicit direct-reference content-model restriction.
2. Cover a clipPath child whose own `clip-path` references another clipPath, which CSS Masking permits and intersects before OR'ing child silhouettes.
3. Keep these cases in `use_test.go`; avoid conflating prohibited indirect `<use>` content with valid nested clip-path property references.
4. Compare with browser/WPT when executable diagnostics are available.



L872 CI observation: push workflow run `50018055774` completed with conclusion **failure**. The job summary exposes no step details (`steps: null`) and no log URL. The failure is undiagnosed; L872 remains **Authored — unverified**.


### L873 — clipPath content-model and nested clip-path property (2026-12-17)

- Added `TestUseClipPathRejectsIndirectUseReferences`: a `<use>` inside `<clipPath>` points to a container that contains a rectangle. The CSS Masking content model says the `<use>` must directly reference a path, text, or basic shape; indirect references are an error and the entire clipPath must be ignored. Pixel probes expect the target's paint to remain unclipped.
- Added `TestUseNestedClipPathPropertyIntersectsClipRegions`: a clipPath with its own `clip-path` property intersects its child silhouette with the referenced clip region. Pixel probes check inside, outside-inner, and outside-outer positions.
- Normative source: https://www.w3.org/TR/css-masking/#the-clip-path
- Status: **Authored — unverified**. No local Go execution, formatting, compilation, full test, vet, or browser/WPT result is claimed.

Next L874:
1. Cover clip-path on an individual child of clipPath and verify it is intersected before child silhouettes are OR-combined.
2. Use two children where one is clipped and one is not, so the test detects accidental clipping of the entire clipPath or accidental union-before-intersection.
3. Continue in `use_test.go`; do not increase verified coverage until executable results are available.



L873 CI observation: push workflow run `50018287206` completed with conclusion **failure**. Its job summary provides no step details (`steps: null`) and no log URL. The failure remains undiagnosed; L873 is **Authored — unverified**.


### L874 — per-child clip-path before clipPath silhouette union (2026-12-17)

- Added `TestUseClipPathChildClippingPrecedesSilhouetteUnion` to `use_test.go`.
- The first child rectangle is clipped by a smaller clipPath; a second sibling rectangle is intentionally unclipped. Pixel probes check the clipped portion, the excluded gap, the independent sibling, and the exterior.
- The test distinguishes per-child clipping followed by OR-combination from applying the child clip to the whole clipPath or unioning unprocessed child silhouettes.
- Status: **Authored — unverified**. No local Go execution, gofmt, compilation, full test, vet, or browser/WPT result is claimed.

Next L875:
1. Add a sibling-order permutation of the same mixed clipped/unclipped children to detect accidental order-dependent accumulation.
2. Add overlapping child silhouettes to ensure OR semantics preserve the overlap and do not subtract one child from another.
3. If CI remains opaque, inspect repository execution options and record a reproducible local validation path rather than inferring a pass.



L874 CI observation: push workflow run `50018577734` completed with conclusion **failure**. The job summary has no step details (`steps: null`) and no log URL. The cause is undiagnosed; L874 remains **Authored — unverified**.
