# Development plan addendum

This file records incremental plan entries that are appended without rewriting the large historical DEVELOPMENT_PLAN.md. The active branch remains main. CI results are ignored; a test is marked passed only after local execution.

## Current priority snapshot

## DEV-730 — Align bilinear image fuzz inputs with absolute source coordinates (2026-12-24)

- **Reported failures:** `FuzzBilinearImageColorNonZeroBounds` failed all three seed cases when the generated source image had negative/non-zero `Bounds().Min`; the fuzz loop passed local pixel offsets (0,0), (1,0), etc. to `bilinearImageColor`.
- **Contract audit:** `bilinearImageColor` explicitly accepts absolute source-image coordinates and converts them to bounds-relative coordinates internally. The production draw path also supplies absolute coordinates through `svgImageSampleCoordinates`; `TestBilinearImageColorUsesAbsoluteBoundsCoordinates` independently asserts this contract.
- **Correction:** Updated the existing grouped tests in `image_element_test.go` to pass `originX+x` / `originY+y` for integer pixel centers and to offset interpolation probes by the generated origin. Corrected adjacent non-zero-bounds and premultiplied-alpha test calls to use absolute coordinates as well. No production sampler change is warranted; changing it to accept local coordinates would contradict its established callers and absolute-coordinate regression.
- **Scope:** Test-contract correction only; no new test file and no production behavior change.
- **Additional evidence (2026-12-24):** The subsequent user report still shows the old failure signature: sampling local (0,0) with a negative-origin source produces the last-edge pixel, which is exactly what the pre-correction call `bilinearImageColor(src, float64(x), float64(y))` would do after subtracting Bounds.Min. The current main test source passes absolute coordinates. This report therefore does not validate the corrected source; synchronize the checkout before interpreting the result as a remaining production defect.
- **Additional regression:** Added deterministic `TestBilinearImageColorUsesNegativeBoundsOrigin` in the existing `image_element_test.go`, and expanded the fuzz failure diagnostic to print both local and absolute coordinates.
- **Status:** source corrections committed; focused local execution on the synchronized main checkout still pending. The 1683 failures remain unclassified until rerun against this exact source.
- **Next commands:** `go test -run '^FuzzBilinearImageColorNonZeroBounds
| Priority | Workstream | Status | Progress | Next focus |
|---|---|---|---:|---|
| P0 | CSS selector parsing, nesting bounds, specificity | In progress | 75% | Continue selector-list, pseudo-class and namespace boundary audit |
| P0 | SVG path parsing, command semantics and complexity budgets | In progress | 88% | Reconcile post-close implicit-subpath budget regression on exact main HEAD; then continue numeric grammar and marker tangent boundaries |
| P0 | CSS selector lists, pseudo-classes and namespaces | In progress | 60% | Continue functional selector-list and namespace resolution |
| P0 | CSS declaration parsing and cascade | In progress | 69% | Verify normal/important, shorthand/longhand and rollback boundaries |
| P1 | SVG document structure, namespaces and references | In progress | 62% | Continue use/nested viewport/reference boundary coverage |
| P1 | SVG geometry, transforms, clipping and markers | In progress | 62% | Verify matrix, viewport clip, marker and stroke bounds |
| P1 | SVG painting, opacity, filters and compositing | In progress | 56% | Continue filter graph, backdrop inputs and temporary-surface limits |
| P1 | SVG gradients, patterns, colors and paint servers | In progress | 68% | Continue coordinate systems, interpolation and contextual cache isolation |
| P2 | SVG text, fonts and foreignObject | In progress | 47% | Continue layout, font metrics, bidi/whitespace and XHTML integration |
| P2 | SVG animation, interaction and extensions | Not started | 0% | Define static-renderer scope and explicit unsupported behavior |
| P2 | Protocol coverage matrix and final acceptance | Not started | 0% | Reconcile clause ledger and establish evidence-based acceptance |

Progress values are workstream estimates, not percentages of the SVG specification.


## DEV-735 — CSS math percentages for transformed nested `<use>` coordinates (2026-12-24)

- **Protocol gap addressed:** `<use>` x/y accept SVG length-percentage values; CSS math functions must resolve percentage terms against the containing nested viewport's corresponding axis before the host and viewport transforms are composed.
- **Regression added:** `TestUsePercentagePositionCSSMathComposesWithNestedSVGTransform` in the existing `use_test.go`. It compares `x="calc(75% + 1px)"` with the equivalent resolved user-space coordinate `x="13"` inside a non-zero-viewBox nested SVG with both ancestor and nested-viewport transforms.
- **Implementation review:** current `svgViewportCoordinate` delegates to `svgViewportLength` / `svgCSSMathLength` and intentionally does not add the active viewBox origin; the viewBox translation is already represented by the viewport matrix. No production change was justified by source inspection.
- **Commit:** `c661919f751b8b9bdeef5d5ca42b53a074c65ff4`.
- **Validation:** Go tests were not executable in this GitHub editing workflow. Focused and adjacent `<use>`/nested viewport tests remain pending; no pass claimed. CI ignored.
- **Next:** run `go test -run '^(TestUsePercentagePositionCSSMathComposesWithNestedSVGTransform|TestUsePercentagePositionComposesWithNestedSVGTransform|TestUsePercentagePositionComposesWithRotateAndSkewTransforms|TestUsePercentagePositionWithNonZeroNestedViewBoxOrigin|TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport) Reconcile post-close curve point-budget regression (2026-12-24)

- **Reported symptom:** The focused TestParsePathImplicitCurveStartCountsTowardPointBudget run returned "path data must begin with moveto command" instead of ErrDocumentTooComplex.
- **Exact-main source audit:** path_parser_test.go on current main constructs every case with the explicit prefix M0 0 Z; path.go sets hasMoveTo = true when parsing M, and intentionally keeps that document-level state across Z. The post-close C/S/Q/T branches each create and charge the implicit restored start point before flattening the curve. The test remains grouped in the existing path_parser_test.go.
- **Triage decision:** No speculative production-code change was made because the current source state already contains the required initial-moveto and post-close accounting paths. The reported error is inconsistent with the fetched exact-main source and must be reproduced against the current branch head before changing parser semantics.
- **Required verification:** Sync the local checkout to current main, then run go test -run '^TestParsePathImplicitCurveStartCountsTowardPointBudget$' -count=1 -timeout=60s -v . If it still fails, retain the complete failing subtest name and exact checked-out HEAD SHA; inspect tokenizer output and the first command token before modifying the guard.
- **Status:** Source audit complete; regression reproduction unresolved; no test pass claimed. CI ignored.
- **Progress:** source audit 100%; exact-head reproduction 0%; production correction 0%; local Go execution 0%.

## DEV-721 — Overflow-safe path marker tangents (2026-12-24)

- **Goal:** Keep marker-start/mid/end tangent vectors finite when path endpoints are finite but their direct float64 difference overflows.
- **Root cause:** Line, horizontal/vertical, curve-control, closepath and zero-radius-arc tangent calculations directly subtracted endpoint coordinates. Finite endpoints such as -1e308 and +1e308 can produce an infinite difference.
- **Change:** Added pathDirection. It preserves direct differences when representable and falls back to a coordinate-normalized direction only when subtraction overflows. Applied it to L/H/V, C/S/Q/T, closepath and zero-radius A tangent calculations. Path geometry coordinates are unchanged.
- **Regression:** Added TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates to the existing path_parser_test.go; it covers L/H/V/C/S/Q/T, closepath and zero-radius A. No new test file.
- **Commits:** 464a47e09e9e90049948892b2ac334feae01f8ea (implementation), 649cc4900e407f342b043a12df281d0ada690bc1 (initial test), cbd59b1f1e1ead93117ce02f039cef61d8990cca (cleanup), 475db96a74b3423940eed1ddeff1fabc64885717 (closepath regression).
- **Status:** Code and regression test committed to main; local Go execution pending. No pass is claimed. CI ignored.
- **Progress:** root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-724 — CSS Form Feed whitespace in selector tokenization (2026-12-24)

- **Gap:** CSS Syntax whitespace consists of SPACE, TAB, LF, CR, and FORM FEED. `cssTrimWhitespace` already recognized all five, but `cssWhitespaceFields` omitted FORM FEED.
- **Impact:** Class-token matching, `[attr~=value]`, attribute-selector flags, and `:nth-child(... of ...)` clause splitting could treat form feed as part of a token instead of a separator.
- **Fix:** `cssWhitespaceFields` now splits on `\f`. XML whitespace handling remains unchanged because FORM FEED is not an XML 1.0 whitespace character.
- **Tests:** Extended `TestCSSNthOfClauseWhitespace` and `TestCSSAttributeSelectorFlagParsing`; added `TestCSSWhitespaceFieldsIncludeFormFeed` in existing `color_test.go`, including class-token and `~=` matching. No new test file.
- **Commits:** implementation `56ccf2bda0f4ceb244aef5faf23c8842be76d384`; tests `75d9dd77f2ae7e05053202b68cd9a8bedcf965ce`.
- **Status:** Source and regression tests committed to main. Go tests not executed in the GitHub connector environment; no pass claimed. CI ignored.
- **Acceptance:** `go test -run '^(TestCSSNthOfClauseWhitespace|TestCSSWhitespaceFieldsIncludeFormFeed|TestCSSAttributeSelectorFlagParsing)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-724 — Preserve source compatibility for internal Background filter helpers (2026-12-24)

- **Follow-up to DEV-723:** The user reran a build that still contains pre-update direct test calls (three-argument BackgroundAlpha helper and compositor without the final flag), despite current main background_test.go already containing the corrected calls in commit c20f54291ce8171b8089e6a0b1868b1336f4f3a2.
- **Compatibility hardening:** Changed makeBackgroundAlphaRasterSurface to accept zero or one optional *backgroundContext. Omitted context preserves the old unrestricted sampling behavior; production BackgroundAlpha invocation continues to pass its frame explicitly. More than one context returns a clear error.
- **Compositor compatibility:** Changed compositeSVGFilterRasterSurface's final replaceBackdrop flag to an optional variadic bool. Omitted flag preserves the historical false behavior; current production callers can still pass true/false explicitly. More than one flag returns an error.
- **Scope:** Only internal helper signatures changed; raster semantics for current production callers remain unchanged. No tests or production behavior weakened.
- **Validation:** Static source audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Sync main and rerun the full build. If the same errors persist, confirm the checked-out HEAD and whether background_test.go is locally modified; the current helper signatures now accept both call forms.

## DEV-725 — Restore compatibility for nested SVG and filter device helpers (2026-12-24)

- **Reported blocker:** Full-package compilation reported stale calls to foreignNestedSVGFixedViewport, compositeSVGFilterDeviceSurface, and an invalid image.RGBA.NRGBAAt test accessor.
- **Nested SVG viewport:** Added a typed optional foreignNestedSVGViewportContext. The renderer supplies its containing-block dimensions and font metrics explicitly; legacy direct calls remain compilable. Without a context, percentage dimensions remain explicitly unsupported, and oversized numeric dimensions return ErrUnsupportedElement as required by existing regression tests.
- **Filter compositor:** Made replaceBackdrop an optional variadic bool, defaulting to false, preserving historical five-argument direct calls while retaining explicit production behavior.
- **Filter test accessor:** Replaced the nonexistent image.RGBA.NRGBAAt call with color.NRGBAModel.Convert(img.At(...)), preserving the test's intent to inspect straight-alpha channels.
- **Test organization:** Kept changes in existing engine_viewport_test.go/filter_test.go; no new test files.
- **Validation:** Static source edits and signature audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Run go test ./... -json -timeout=300s against latest main. Resolve any newly exposed build diagnostics, then resume focused filter and foreignObject nested-SVG conformance cases.

## DEV-726 — Repeated build log is from a pre-compatibility checkout (2026-12-24)

- **User rerun:** The reported diagnostics exactly repeat the pre-DEV-725 signatures: foreignNestedSVGFixedViewport requires four fixed arguments; compositeSVGFilterDeviceSurface requires a fixed final bool; filter_test.go calls image.RGBA.NRGBAAt.
- **Remote main audit:** Current main contains the variadic foreignNestedSVGFixedViewport(node, ...foreignNestedSVGViewportContext), variadic compositeSVGFilterDeviceSurface(..., ...bool), and the filter test no longer calls NRGBAAt. Existing old-arity direct calls in engine_viewport_test.go and filter_test.go are intentionally valid against these updated signatures.
- **Latest main commit:** 17d80e2c157d29afe5af4ca4256ba75d928726f5.
- **Conclusion:** This exact diagnostic set cannot be produced by compiling the current remote main source files together. It indicates the tested worktree/module cache/alternate checkout has not incorporated the latest source, or the command is being run from another checkout. No additional source edits are justified until the tested HEAD is identified.
- **Next diagnostic:** Run git remote -v; git status --short --branch; git fetch origin; git rev-parse HEAD; git rev-parse origin/main; git log -1 --oneline; then inspect the actual signatures in engine.go and filter.go. If origin/main is the intended branch and the worktree is clean, git pull --ff-only origin main, then rerun go test ./... -json -timeout=300s.
- **Validation:** Remote source and commit history audited; no local Go execution available. No test pass claimed. CI ignored.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.
 -count=1 -timeout=60s -v .`, followed by the CSS selector regression group.
- **Progress:** Root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.

## DEV-727 — Preserve the legacy SVG image drawing helper (2026-12-24)

- **Reported build failure:** Existing image_element_test.go calls use the historical five-argument drawSVGImage(dst, node, transform, opacity, budget), while the helper had been expanded to require clip, font metrics, and custom-property scope arguments.
- **Change:** Restored drawSVGImage with its original five-argument internal signature as a compatibility wrapper. It delegates to drawSVGImageWithContext using the prior neutral defaults (empty clip, 16px font/root font, nil custom-property fallback). Production rendering now calls drawSVGImageWithContext and continues to pass the full inherited context; no production context is discarded.
- **Test organization:** Kept existing image element tests in image_element_test.go; no new test file.
- **Validation:** Source changes committed to main. Go tests were not run in this environment; no passing result claimed. CI results remain out of scope.

## DEV-728 — Marker helper API compatibility and transformed Mask bounds (2026-12-24)

- **Reported build failures:** Legacy marker tests call computedMarkerReferenceCoordinate without rootFontSize, renderMarkers without the newly introduced objectBounds argument, and markerUserSpaceMaskRegionBounds with a transform.
- **Changes:** Made rootFontSize optional with a 16px default; restored the prior renderMarkers signature as a wrapper that derives object bounds from marker paths and delegates to renderMarkersWithBounds; production engine calls the explicit-bounds implementation. Restored optional transform handling for markerUserSpaceMaskRegionBounds and apply the affine transform to the region AABB when supplied. The production path can continue requesting local coordinates without a transform.
- **Tests:** Existing marker tests remain in marker_test.go; no additional test files.
- **Validation:** Source commits completed. No Go test execution available here; test pass not claimed. CI ignored.

## DEV-729 — Enforce CSS angle dimension token boundaries (2026-12-24)

- **Gap:** `parseMarkerAngle` trimmed whitespace between a numeric value and its `deg`, `grad`, `rad`, or `turn` suffix. CSS angle dimensions are single dimension tokens, so forms such as `90 deg` are invalid rather than equivalent to `90deg`.
- **Change:** Preserve the numeric component exactly after removing the recognized unit suffix; `strconv.ParseFloat` now rejects intervening whitespace instead of silently accepting it.
- **Regression:** Extended the existing invalid-angle table in `marker_test.go` with spaced `deg`, `rad`, `turn`, and `grad` values. No new test file.
- **Validation:** Source and regression commits are on `main`. Tests were not executed in this environment; no pass or coverage increase is claimed. CI ignored.
 -count=1 -timeout=60s -v .`; then `go test ./... -json -timeout=300s`.
- **Progress:** contract audit 100%; regression correction 100%; local verification 0%; SVG conformance acceptance unchanged. CI ignored.


| Priority | Workstream | Status | Progress | Next focus |
|---|---|---|---:|---|
| P0 | CSS selector parsing, nesting bounds, specificity | In progress | 75% | Continue selector-list, pseudo-class and namespace boundary audit |
| P0 | SVG path parsing, command semantics and complexity budgets | In progress | 88% | Reconcile post-close implicit-subpath budget regression on exact main HEAD; then continue numeric grammar and marker tangent boundaries |
| P0 | CSS selector lists, pseudo-classes and namespaces | In progress | 60% | Continue functional selector-list and namespace resolution |
| P0 | CSS declaration parsing and cascade | In progress | 69% | Verify normal/important, shorthand/longhand and rollback boundaries |
| P1 | SVG document structure, namespaces and references | In progress | 62% | Continue use/nested viewport/reference boundary coverage |
| P1 | SVG geometry, transforms, clipping and markers | In progress | 62% | Verify matrix, viewport clip, marker and stroke bounds |
| P1 | SVG painting, opacity, filters and compositing | In progress | 56% | Continue filter graph, backdrop inputs and temporary-surface limits |
| P1 | SVG gradients, patterns, colors and paint servers | In progress | 68% | Continue coordinate systems, interpolation and contextual cache isolation |
| P2 | SVG text, fonts and foreignObject | In progress | 47% | Continue layout, font metrics, bidi/whitespace and XHTML integration |
| P2 | SVG animation, interaction and extensions | Not started | 0% | Define static-renderer scope and explicit unsupported behavior |
| P2 | Protocol coverage matrix and final acceptance | Not started | 0% | Reconcile clause ledger and establish evidence-based acceptance |

Progress values are workstream estimates, not percentages of the SVG specification.

## DEV-722 — Reconcile post-close curve point-budget regression (2026-12-24)

- **Reported symptom:** The focused TestParsePathImplicitCurveStartCountsTowardPointBudget run returned "path data must begin with moveto command" instead of ErrDocumentTooComplex.
- **Exact-main source audit:** path_parser_test.go on current main constructs every case with the explicit prefix M0 0 Z; path.go sets hasMoveTo = true when parsing M, and intentionally keeps that document-level state across Z. The post-close C/S/Q/T branches each create and charge the implicit restored start point before flattening the curve. The test remains grouped in the existing path_parser_test.go.
- **Triage decision:** No speculative production-code change was made because the current source state already contains the required initial-moveto and post-close accounting paths. The reported error is inconsistent with the fetched exact-main source and must be reproduced against the current branch head before changing parser semantics.
- **Required verification:** Sync the local checkout to current main, then run go test -run '^TestParsePathImplicitCurveStartCountsTowardPointBudget$' -count=1 -timeout=60s -v . If it still fails, retain the complete failing subtest name and exact checked-out HEAD SHA; inspect tokenizer output and the first command token before modifying the guard.
- **Status:** Source audit complete; regression reproduction unresolved; no test pass claimed. CI ignored.
- **Progress:** source audit 100%; exact-head reproduction 0%; production correction 0%; local Go execution 0%.

## DEV-721 — Overflow-safe path marker tangents (2026-12-24)

- **Goal:** Keep marker-start/mid/end tangent vectors finite when path endpoints are finite but their direct float64 difference overflows.
- **Root cause:** Line, horizontal/vertical, curve-control, closepath and zero-radius-arc tangent calculations directly subtracted endpoint coordinates. Finite endpoints such as -1e308 and +1e308 can produce an infinite difference.
- **Change:** Added pathDirection. It preserves direct differences when representable and falls back to a coordinate-normalized direction only when subtraction overflows. Applied it to L/H/V, C/S/Q/T, closepath and zero-radius A tangent calculations. Path geometry coordinates are unchanged.
- **Regression:** Added TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates to the existing path_parser_test.go; it covers L/H/V/C/S/Q/T, closepath and zero-radius A. No new test file.
- **Commits:** 464a47e09e9e90049948892b2ac334feae01f8ea (implementation), 649cc4900e407f342b043a12df281d0ada690bc1 (initial test), cbd59b1f1e1ead93117ce02f039cef61d8990cca (cleanup), 475db96a74b3423940eed1ddeff1fabc64885717 (closepath regression).
- **Status:** Code and regression test committed to main; local Go execution pending. No pass is claimed. CI ignored.
- **Progress:** root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-724 — CSS Form Feed whitespace in selector tokenization (2026-12-24)

- **Gap:** CSS Syntax whitespace consists of SPACE, TAB, LF, CR, and FORM FEED. `cssTrimWhitespace` already recognized all five, but `cssWhitespaceFields` omitted FORM FEED.
- **Impact:** Class-token matching, `[attr~=value]`, attribute-selector flags, and `:nth-child(... of ...)` clause splitting could treat form feed as part of a token instead of a separator.
- **Fix:** `cssWhitespaceFields` now splits on `\f`. XML whitespace handling remains unchanged because FORM FEED is not an XML 1.0 whitespace character.
- **Tests:** Extended `TestCSSNthOfClauseWhitespace` and `TestCSSAttributeSelectorFlagParsing`; added `TestCSSWhitespaceFieldsIncludeFormFeed` in existing `color_test.go`, including class-token and `~=` matching. No new test file.
- **Commits:** implementation `56ccf2bda0f4ceb244aef5faf23c8842be76d384`; tests `75d9dd77f2ae7e05053202b68cd9a8bedcf965ce`.
- **Status:** Source and regression tests committed to main. Go tests not executed in the GitHub connector environment; no pass claimed. CI ignored.
- **Acceptance:** `go test -run '^(TestCSSNthOfClauseWhitespace|TestCSSWhitespaceFieldsIncludeFormFeed|TestCSSAttributeSelectorFlagParsing)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-724 — Preserve source compatibility for internal Background filter helpers (2026-12-24)

- **Follow-up to DEV-723:** The user reran a build that still contains pre-update direct test calls (three-argument BackgroundAlpha helper and compositor without the final flag), despite current main background_test.go already containing the corrected calls in commit c20f54291ce8171b8089e6a0b1868b1336f4f3a2.
- **Compatibility hardening:** Changed makeBackgroundAlphaRasterSurface to accept zero or one optional *backgroundContext. Omitted context preserves the old unrestricted sampling behavior; production BackgroundAlpha invocation continues to pass its frame explicitly. More than one context returns a clear error.
- **Compositor compatibility:** Changed compositeSVGFilterRasterSurface's final replaceBackdrop flag to an optional variadic bool. Omitted flag preserves the historical false behavior; current production callers can still pass true/false explicitly. More than one flag returns an error.
- **Scope:** Only internal helper signatures changed; raster semantics for current production callers remain unchanged. No tests or production behavior weakened.
- **Validation:** Static source audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Sync main and rerun the full build. If the same errors persist, confirm the checked-out HEAD and whether background_test.go is locally modified; the current helper signatures now accept both call forms.

## DEV-725 — Restore compatibility for nested SVG and filter device helpers (2026-12-24)

- **Reported blocker:** Full-package compilation reported stale calls to foreignNestedSVGFixedViewport, compositeSVGFilterDeviceSurface, and an invalid image.RGBA.NRGBAAt test accessor.
- **Nested SVG viewport:** Added a typed optional foreignNestedSVGViewportContext. The renderer supplies its containing-block dimensions and font metrics explicitly; legacy direct calls remain compilable. Without a context, percentage dimensions remain explicitly unsupported, and oversized numeric dimensions return ErrUnsupportedElement as required by existing regression tests.
- **Filter compositor:** Made replaceBackdrop an optional variadic bool, defaulting to false, preserving historical five-argument direct calls while retaining explicit production behavior.
- **Filter test accessor:** Replaced the nonexistent image.RGBA.NRGBAAt call with color.NRGBAModel.Convert(img.At(...)), preserving the test's intent to inspect straight-alpha channels.
- **Test organization:** Kept changes in existing engine_viewport_test.go/filter_test.go; no new test files.
- **Validation:** Static source edits and signature audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Run go test ./... -json -timeout=300s against latest main. Resolve any newly exposed build diagnostics, then resume focused filter and foreignObject nested-SVG conformance cases.

## DEV-726 — Repeated build log is from a pre-compatibility checkout (2026-12-24)

- **User rerun:** The reported diagnostics exactly repeat the pre-DEV-725 signatures: foreignNestedSVGFixedViewport requires four fixed arguments; compositeSVGFilterDeviceSurface requires a fixed final bool; filter_test.go calls image.RGBA.NRGBAAt.
- **Remote main audit:** Current main contains the variadic foreignNestedSVGFixedViewport(node, ...foreignNestedSVGViewportContext), variadic compositeSVGFilterDeviceSurface(..., ...bool), and the filter test no longer calls NRGBAAt. Existing old-arity direct calls in engine_viewport_test.go and filter_test.go are intentionally valid against these updated signatures.
- **Latest main commit:** 17d80e2c157d29afe5af4ca4256ba75d928726f5.
- **Conclusion:** This exact diagnostic set cannot be produced by compiling the current remote main source files together. It indicates the tested worktree/module cache/alternate checkout has not incorporated the latest source, or the command is being run from another checkout. No additional source edits are justified until the tested HEAD is identified.
- **Next diagnostic:** Run git remote -v; git status --short --branch; git fetch origin; git rev-parse HEAD; git rev-parse origin/main; git log -1 --oneline; then inspect the actual signatures in engine.go and filter.go. If origin/main is the intended branch and the worktree is clean, git pull --ff-only origin main, then rerun go test ./... -json -timeout=300s.
- **Validation:** Remote source and commit history audited; no local Go execution available. No test pass claimed. CI ignored.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.
 -count=1 -timeout=60s -v .`, followed by the CSS selector regression group.
- **Progress:** Root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.

## DEV-727 — Preserve the legacy SVG image drawing helper (2026-12-24)

- **Reported build failure:** Existing image_element_test.go calls use the historical five-argument drawSVGImage(dst, node, transform, opacity, budget), while the helper had been expanded to require clip, font metrics, and custom-property scope arguments.
- **Change:** Restored drawSVGImage with its original five-argument internal signature as a compatibility wrapper. It delegates to drawSVGImageWithContext using the prior neutral defaults (empty clip, 16px font/root font, nil custom-property fallback). Production rendering now calls drawSVGImageWithContext and continues to pass the full inherited context; no production context is discarded.
- **Test organization:** Kept existing image element tests in image_element_test.go; no new test file.
- **Validation:** Source changes committed to main. Go tests were not run in this environment; no passing result claimed. CI results remain out of scope.

## DEV-728 — Marker helper API compatibility and transformed Mask bounds (2026-12-24)

- **Reported build failures:** Legacy marker tests call computedMarkerReferenceCoordinate without rootFontSize, renderMarkers without the newly introduced objectBounds argument, and markerUserSpaceMaskRegionBounds with a transform.
- **Changes:** Made rootFontSize optional with a 16px default; restored the prior renderMarkers signature as a wrapper that derives object bounds from marker paths and delegates to renderMarkersWithBounds; production engine calls the explicit-bounds implementation. Restored optional transform handling for markerUserSpaceMaskRegionBounds and apply the affine transform to the region AABB when supplied. The production path can continue requesting local coordinates without a transform.
- **Tests:** Existing marker tests remain in marker_test.go; no additional test files.
- **Validation:** Source commits completed. No Go test execution available here; test pass not claimed. CI ignored.

## DEV-729 — Enforce CSS angle dimension token boundaries (2026-12-24)

- **Gap:** `parseMarkerAngle` trimmed whitespace between a numeric value and its `deg`, `grad`, `rad`, or `turn` suffix. CSS angle dimensions are single dimension tokens, so forms such as `90 deg` are invalid rather than equivalent to `90deg`.
- **Change:** Preserve the numeric component exactly after removing the recognized unit suffix; `strconv.ParseFloat` now rejects intervening whitespace instead of silently accepting it.
- **Regression:** Extended the existing invalid-angle table in `marker_test.go` with spaced `deg`, `rad`, `turn`, and `grad` values. No new test file.
- **Validation:** Source and regression commits are on `main`. Tests were not executed in this environment; no pass or coverage increase is claimed. CI ignored.

## DEV-731 — Correct remaining non-zero-bounds bilinear test coordinates (2026-12-24)

- **Audit finding:** A repository-wide scan of every direct `bilinearImageColor` test call found two additional callers still supplying local coordinates despite non-zero/negative source bounds. `TestBilinearImageColorInterpolatesFourPixelNeighborhood` used (0.5,0.5) for bounds (-3,11)-(-1,13), and `TestBilinearImageColorPreservesRGBA64PrecisionAndNonZeroBounds` used (0,0) for bounds (-7,11)-(-5,13).
- **Correction:** Changed the four-pixel midpoint to absolute coordinate (-2.5,11.5), and the RGBA64 pixel-center sample to (-7,11). Updated the diagnostic to say absolute origin. No production code change; no new test file.
- **Commit:** 1c73643ce870ea035172f0c097ecff0c010041cb.
- **Validation:** Static call-site audit only; Go tests have not been executed here. Do not infer that the reported 1683 failures are resolved. Rerun the focused bilinear test group on synchronized main, then the full suite. CI ignored.

## DEV-732 — Use absolute coordinates in bilinear edge-clamping cases (2026-12-24)

- **Audit finding:** The extreme-coordinate cases in `TestBilinearImageColorClampsExtremeCoordinatesSafely` also encoded local-coordinate expectations for a source with bounds (5,7)-(7,9). The four infinity cases used y=0/1 and x=0/1, causing the expected edge pixel to depend on a local-origin assumption.
- **Correction:** Rebased finite companion coordinates onto the absolute source bounds: negative-infinity x uses y=7; positive-infinity x uses y=8; negative-infinity y uses x=6; positive-infinity y uses x=5. Expected edge pixels remain unchanged. No production change and no new test file.
- **Commit:** dcb506b1417c6c52c18c1804ba98acfed42602f1.
- **Validation:** Static test-fixture audit only; Go execution pending. Do not claim the full-suite failure count is resolved until focused tests run on synchronized main. CI ignored.

## DEV-733 — Include <use> x/y in userSpaceOnUse clipPath transform (2026-12-24)

- **Failures:** `TestNestedUseReferencedSVGViewportOverflowAndExplicitClipIntersection` reported a missing pixel at (30,11); `TestNestedUseNegativeViewportPlacementPartialVisibilityAndClipIntersection` reported an extra pixel at (3,4).
- **Root cause:** In the `renderNode` clipPath branch, the `userSpaceOnUse` clip base for a `<use>` host composed the host transform property but intentionally omitted the SVG 2 supplemental x/y placement. The referenced instance was translated by x/y while its host clip remained at the unshifted origin. The explicit-reference fixtures use a translated `<g>`, whose clipPath follows the group transform; the use and explicit forms therefore diverged.
- **Fix:** Resolve `svgUsePlacementWithViewportOrigin` using the active viewport, origin, and computed font metrics, then compose it after the host transform into `clipBase`. The `objectBoundingBox` branch remains unchanged because it builds its clip frame from the instance's geometry bounds.
- **Commit:** bd5902b6a98ea9ba260669d9e5b60a08cb22b685.
- **XML test correction:** `TestParseSVGDoesNotExposeNamespaceDeclarationsAsAttributes` expected one map entry while also requiring both expanded `xml:lang` and canonical `xml:lang` aliases. The parser intentionally retains both for namespace-aware selectors and language inheritance. The test now requires exactly those two keys and rejects namespace declarations/other keys. Commit: 87576de6e2dfabf6f7e6a3e4559f922a4dd66af8.
- **Validation:** Source-level reasoning and static inspection only; local Go execution pending. No test pass claimed. CI ignored.

## DEV-734 — Reject stale validation report for nested-use clip and XML namespace fixes (2026-12-24)

- The latest user-supplied test output still reports the pre-fix XML assertion text `want only xml:lang`. The current `main` version of `xml_test.go` instead requires exactly two accepted keys (expanded XML namespace lang plus canonical alias), so the reported test was not executed from the current main source.
- The same report cannot validate the nested-use clip fix: current `engine.go` composes `svgUsePlacementWithViewportOrigin` into the userSpaceOnUse clip base, matching the use-instance placement path. The reported pixels are from a run that does not establish this code was present.
- No further production changes made based on this stale report; changing geometry again without running the committed fix would risk compounding an unverified patch.
- **Required validation:** synchronize to the latest main commit, verify the exact source snippets, run the two nested-use tests and XML test individually, then run the package/full suite. Local execution is unavailable in this workflow; CI remains ignored.
- **Status:** code and tests committed; user-side synchronized validation pending. The reported 1676 failures are not counted as resolved.

## DEV-735 — Confirm stale test binary/source using exact line evidence (2026-12-24)

- Rechecked the latest `main` source after the repeated report. In `xml_test.go`, line 34 is a comment describing the canonical `xml:lang` alias; the assertion at line 38 says `want expanded xml:lang and its canonical alias`. The reported failure says `xml_test.go:34` and `want only xml:lang`, which cannot be emitted by this source revision.
- The two use-test failure locations also align with the same current test bodies, but line numbers alone do not establish that the test binary was rebuilt from current source. The identical pixel results are therefore not sufficient to justify another matrix change.
- Static review confirms both instance rendering and host userSpaceOnUse clip construction call `svgUsePlacementWithViewportOrigin`; clip construction additionally composes the host transform list. No production change made without a current-source reproduction.
- **Gate:** user-side test output must include the current `xml_test.go` assertion wording (or at minimum the synchronized `HEAD`/ `origin/main` SHAs and a fresh targeted test run). The reported 1672 failures remain unresolved/unverified. CI ignored.

## DEV-736 — ClipPath cycles and invalid indirect use references (2026-12-24)

- Fixed resource-level clipPath cycles so only the repeated dependency edge is ignored. The clipPath's own child silhouettes remain available; mutual cycles retain the non-cyclic geometry intersection. This covers self-cycle and mutual-cycle behavior in `TestUseCircularClipPathReferencesAreIgnored`.
- Changed invalid indirect `<use>` references inside clipPath from document-fatal errors to an unavailable clip resource. The referencing graphics element is rendered without that invalid clip, matching `TestUseClipPathRejectsIndirectUseReferences`.
- Removed the obsolete document-wide preflight that rejected indirect clipPath use references before rendering. Runtime resource validation still enforces the reference-depth limit.
- Relevant implementation commits: `19413dd`, `3f26450`, `a772f1e`, `4bdbb0c`, `cde78e4`.
- **Verification:** source reviewed on `main`; Go tests cannot be executed in this GitHub editing workflow. No pass claimed. Focused user-side validation pending; CI ignored.

## DEV-737 — Preserve clip geometry at repeated resource edges (2026-12-24)

- Follow-up review found a remaining raster-time guard in `renderNode`: when a clip-path edge repeated while `parent.clipGeometry` was true, it returned an empty contribution. This contradicted DEV-736's intended edge-local cycle semantics and erased the self-cycle silhouette.
- Removed the special empty return. A repeated edge now skips only the recursive clip application and continues rendering the current node's own geometry. This preserves the self-cycle shape; in a mutual cycle, the nested resource's own shape is retained and naturally intersects the outer shape.
- Implementation commit: `f60316180e7ecf445eb1511e72e08c7736ad02b1`.
- The reported indirect-`use` error text is absent from current `engine.go` and `svg2image.go`; current renderer branches return the host content for an invalid clip resource. The unchanged log therefore still does not establish execution of current main. Search-index inspection also found no matching source text.
- **Verification:** static source change only; Go tests not executable in this GitHub editing workflow. Focused test execution remains pending. CI ignored.


## DEV-738 — Restore inline-style precedence for referenced SVG viewport properties (2026-12-24)

- **Reported regressions:** inline `overflow:hidden` must override a stylesheet `overflow:visible`, and inline `overflow:visible` must override stylesheet `overflow:hidden`, including when the SVG is instantiated through `<use>`.
- **Root cause:** two manually constructed `cssCascadeCandidate` values in `styleProperty` and `nestedSVGOverflowDeclarationIsInherit` omitted `layerRank`. Their zero-value rank incorrectly allowed an unlayered stylesheet candidate (rank `1<<30` for normal declarations) to outrank an inline declaration before the inline-specificity tie-breaker was considered.
- **Fix:** assign inline candidates the same unlayered rank used by `cssCascadeCandidates`: `1<<30` for normal declarations and `-1` for important declarations. This keeps the shared cascade comparator consistent in both property resolution and the overflow-inheritance fast path.
- **Regression coverage:** the existing four-case matrix in `use_test.go`, `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG`, already covers stylesheet-vs-presentation and stylesheet-vs-inline precedence. No additional test file or duplicate test was added.
- **Still open in this report:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` reports geometry bounds `[14,12]-[34,22]` instead of `[10,10]-[50,30]`. The raster viewport sizing path and analytical `nodeGeometryBoundsForUseInstance` path still need a focused parity audit; no speculative bounds change is included in this increment.
- **Validation:** source change committed as `5f4a3ebabd9e18b1f7a60b39f8a65c1fced4047b`. This GitHub editing workflow cannot execute the Go test binary. Focused tests and the package suite remain pending user-side execution; no test pass or reduction in the 1667 reported failures is claimed. CI ignored.
- **Status:** inline cascade implementation committed; runtime verification pending. Nested-use viewport geometry remains open.


## DEV-739 — Referenced SVG overflow cascade and viewport-aware use bounds (2026-12-24)

- **Follow-up evidence:** the user reran the package suite after DEV-738 and both inline-overflow subtests still failed; the geometry-bounds mismatch also remained. DEV-738's rank normalization alone was therefore insufficient to close the regression.
- **Overflow change:** `nestedSVGOverflowDeclarationIsInherit` no longer reconstructs a second inline-vs-stylesheet candidate comparison. It now evaluates the canonical `cssCascadeCandidates` stream (which already includes inline declarations and their cascade-layer metadata) through `resolveCSSCascadeCandidates`. This removes the duplicated cascade implementation from the special `inherit` detection path.
- **Bounds change:** when the referenced root is an SVG viewport with computed overflow clipping and a viewBox, the use-instance bounds now include the transformed root viewBox rectangle in addition to descendant bounds. This preserves the explicit XML width/height viewport rectangle for the referenced instance, rather than reporting only the smaller nested child geometry. The viewport contribution is restricted to overflow-clipped referenced SVG roots.
- **Regression coverage:** retained the existing `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` and four-case `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG` matrix in `use_test.go`; no new test file.
- **Implementation commit:** `9bcf9a61caf10eb8fa92eb59c6054b1f56011210`.
- **Validation:** Go tests cannot be executed in this GitHub editing workflow. Focused test and full-suite results are pending user-side execution; no pass is claimed. CI ignored.
- **Status:** source changes committed; runtime verification pending.


## DEV-740 — Referenced SVG viewport bounds coordinate-space correction (2026-12-24)

- **Root-cause refinement:** the prior DEV-739 bounds addition used the referenced root's viewBox rectangle as though it were still in viewBox user coordinates. However, `nodeGeometryBoundsWithViewport` has already mapped descendant bounds through the root nested-viewport matrix before returning. The added rectangle therefore used a different coordinate space from `targetBounds`.
- **Correction:** compute the referenced instance's used viewport width/height and x/y origin against the containing viewport, construct the viewport rectangle in the mapped parent user coordinate space, and then apply the same instance transform used for descendant bounds. This keeps the viewport rectangle aligned with `targetBounds` and avoids adding raw viewBox coordinates after the viewBox mapping.
- **Existing regression:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` in `use_test.go`; no new test file.
- **Implementation commits:** `92d818e9c31226ecceb2035106726d06c42d4ebd` (initial coordinate-space correction), `a986e90af20fd95fb7941e6010e28a86b8f0a6d4` (short-declaration compile correction and explicit containing-viewport origin arguments).
- **Validation:** tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** coordinate-space correction committed; test result pending. The two overflow-cascade pixel failures remain open and must not be marked fixed based only on source inspection.


## DEV-741 — Non-zero viewBox origins in nested viewport percentages (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` compare percentage x/y values with equivalent explicit user-space coordinates. The failing cases use containing viewBoxes with non-zero minima (for example `20 30 ...` and `100 200 ...`).
- **Root cause:** `nestedSVGViewportOriginWithParentOrigin` accepted the active user-space viewport origin but discarded it, returning only the percentage offset. This placed nested SVG viewports at e.g. 30/20 rather than 20+30/30+20, and broke nested use placement under composed affine transforms as well as sibling viewport restoration.
- **Fix:** add the active viewport origin to the resolved percentage offset. Both raster viewport mapping and analytical nested-viewport clipping already pass the active origin into this shared helper, so one correction aligns both paths.
- **Regression coverage:** keep the existing three-level use-chain tests grouped in `use_test.go`; no additional test file.
- **Implementation commit:** `92a276f952629fedd230c5c7799fffedcc04c57c`.
- **Validation:** Go tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** code committed; runtime verification pending. `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` remains open and requires separate bounds-path diagnosis.


## DEV-742 — Nested viewport origin semantics and clipped Use bounds (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported an expanded outer bound instead of the inner clipped viewport. `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice` reported a left bound of 10 instead of 20 for both meet and slice.
- **Root cause confirmed:** the DEV-741 origin adjustment added the active viewBox origin to absolute x/y lengths as well as percentages. Absolute coordinates already belong to the current user coordinate system; only percentage coordinate values need the active origin. In addition, referenced-root viewport expansion must not re-expand geometry when a descendant nested SVG establishes a tighter overflow clip.
- **Fix committed:** route nested viewport x/y through `svgViewportCoordinate`, which adds the active origin only when the coordinate contains a percentage. Guard the referenced-root viewport-bounds expansion with `!svgSubtreeHasClippedNestedViewport(instance)`.
- **Implementation commit:** `5859f7e2f186f862a3cfef6e93313c5867f94be1`.
- **Remaining issue:** the meet/slice bounds mismatch is not yet explained or fixed; the new commit addresses the coordinate-semantics and nested-clip defects, but that specific regression still needs focused diagnosis and user-side verification.
- **Validation:** no Go tests run in this GitHub editing workflow. CI ignored.
- **Status:** partial fix committed; meet/slice bounds remain open.


## DEV-743 — Transform nested viewport clips into viewBox user space (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported bounds `[20,10]-[120,60]` instead of the nested physical viewport's clipped bounds `[25,15]-[75,45]`.
- **Root cause:** `nodeGeometryBoundsWithViewport` intersected descendant bounds (which are in the nested SVG's viewBox user space) with the physical x/y/width/height rectangle (which is in the containing user space). This only works when the viewport mapping is identity; non-zero viewBox origins and scaling put the two rectangles in different coordinate spaces.
- **Fix:** map all four corners of the physical viewport rectangle through the inverse of the complete nested viewport transform, form the local clip AABB, intersect child geometry in that coordinate space, and let the existing forward mapping transform the clipped bounds afterward. Singular/non-finite mapping fails closed with `ErrUnsupportedTransform`.
- **Regression coverage:** existing `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` in `use_test.go`; no new test file.
- **Implementation commit:** `76a9c4c1ed13f22f1e2513416b4f9c002e75a59d`.
- **Open failures:** the two three-level use-chain raster equivalence tests still fail after DEV-742. Their percentage origin propagation needs a separate render-path trace; do not mark them fixed based on analytical-bounds changes.
- **Validation:** Go tests not executed in the GitHub editing workflow. CI ignored.
- **Status:** clip coordinate-space fix committed; three-level render-origin issue remains open.


## DEV-744 — Diagnose non-zero-origin three-level use-chain raster mismatches (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` still report raster inequality after DEV-742. The current failure output does not identify whether the mismatch is confined to the nested viewport, the following sibling, or both.
- **Change:** added a shared diagnostic helper in the existing `use_test.go` module group. On failure it reports mismatch count, bounding extent, first differing pixel and RGBA values, and image bounds. Both existing tests now use it; no new test file.
- **Implementation commit:** `ee62be03771bb8a087700902dd6af39ef48d092e`.
- **Next step:** use the first-pixel/extent report to isolate the responsible viewport transition before changing production coordinate logic. Avoid speculative origin changes.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** diagnostic instrumentation committed; underlying raster mismatch remains open.


## DEV-745 — Restore nested viewport clip coordinate-space consistency (2026-12-24)

- **Failure evidence:** after DEV-743, `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` returned invalid bounds and `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds/zero-css` leaked beyond the use viewport.
- **Correction:** the geometry traversal maps child bounds through `nestedViewport` before applying `intersectFloatBounds`. Therefore the physical viewport clip must remain in the containing-user coordinate system. DEV-743's inverse mapping put the clip in viewBox coordinates and mixed spaces at the intersection; removed that inverse mapping and restored the parent-space clip rectangle.
- **Implementation commit:** `70c2b643a22c8f66d57fe9cc058122ad2466ab56`.
- **Still open:** `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice/slice` previously showed minX 20 vs explicit expansion minX 15. This needs separate path comparison; no speculative adjustment included.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** coordinate-space regression correction committed; all three user-reported cases await rerun.


## DEV-746 — Instrument referenced viewport bounds divergence (2026-12-24)

- **Scope:** investigate remaining `<use>` viewport geometry discrepancies without introducing speculative renderer changes.
- **CSS sizing diagnostic:** the zero-CSS case now reports the `<use>` XML width/height, resolved XML geometry values, CSS cascade width/height, and the referenced SVG's un-overridden viewport size when the assertion fails. This distinguishes CSS declarations that must not apply to `<use>` from XML viewport overrides.
- **meet/slice diagnostic:** the failing bounds comparison now reports the referenced SVG viewport matrix and the equivalent explicit nested SVG viewport matrix, plus the `<use>` and explicit SVG attributes. This isolates placement, sizing, and preserveAspectRatio mapping differences.
- **Commits:** `a7e18bd` (diagnostics), `4459326` (diagnostic target correction).
- **Validation:** tests not run here; diagnostics require the user's focused Go test run. CI ignored.
- **Status:** diagnostic instrumentation committed; root causes remain open pending values.


## DEV-747 — Align `<use>` analytical placement with active viewport origin (2026-12-24)

- **Implementation:** `nodeGeometryBoundsForUseInstance` now resolves `<use>` x/y with `svgViewportCoordinate`, matching the renderer's `svgUsePlacementWithViewportOrigin`. Percentage positions inside non-zero-origin viewBoxes therefore include the active viewport origin in geometry bounds too.
- **Commit:** `d6e8b232b645c98415817ef647b4b5436baddb0a`.
- **Diagnostics:** focused failure assertions now include the resolved XML/CSS sizing values, viewport parent/overflow state, and referenced-vs-expanded viewport matrices. Commit: `6c7bd4fc2b93085d3bb50090a541ee32c91002b8`.
- **Open failures:** zero-css viewport size leakage, nested non-zero-origin clip bounds returning invalid, and slice minX mismatch remain unverified/root causes not yet fully isolated. The placement change directly addresses percentage `<use>` x/y in non-zero-origin viewports, not the absolute-x slice fixture.
- **Validation:** Go tests not executed here; CI ignored.
- **Status:** implementation fix and diagnostics committed; focused rerun required.


## DEV-748 — Reconcile referenced-SVG use sizing and clipPath-cycle regressions (2026-12-24)

- **Branch/base:** `main`; source HEAD before this documentation checkpoint: `2f66c1205114734856bd94086904f9c916ba2507`.
- **Scope:** Continue the P1 document/reference and geometry/clipping workstreams. Keep all regressions in `use_test.go`.
- **Current focused cases:** `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds` (including `zero-css`), `TestUseCircularClipPathReferencesAreIgnored`, and adjacent `TestUseClipPathRejectsIndirectUseReferences`.
- **Source audit:** `svgGeometryCSSPropertyApplies` intentionally excludes `use` from CSS `width`/`height` applicability; `svgUseViewportDimensionAttribute` therefore reads the XML geometry attributes through `svgGeometryProperty`. The referenced SVG clone applies valid XML `use` viewport overrides before analytical bounds are calculated. The renderer and analytical-bounds paths share the nested viewport overflow policy. This confirms the intended contract, but does not identify the runtime divergence reported by the focused test.
- **Cycle audit:** Current main contains the DEV-736/DEV-737 clipPath repeated-edge handling and grouped regressions. An indirect `use` child in a clipPath is treated as an unavailable clip resource; repeated clipPath edges are ignored without discarding the current node's own silhouette.
- **Decision:** Do not add another speculative transform/clip patch. The current diagnostics in `use_test.go` must provide the exact resolved XML dimensions, CSS cascade values, referenced viewport size, and failing pixel/bounds before changing production semantics. This avoids reintroducing the coordinate-space regression already corrected by DEV-745.
- **Next implementation step:** Reproduce the two focused tests on the synchronized `main` checkout; fix the first demonstrated root cause in `engine.go`, retain the regression in `use_test.go`, then run the adjacent use/clipPath group. If the diagnostics show a stale checkout, synchronize to the current `main` HEAD before editing.
- **Status:** Source audit complete; root cause for the current `zero-css` report not yet isolated; no new production change and no test pass claimed. Local execution is not available in this GitHub editing workflow. CI ignored.
- **Progress:** source-contract audit 100%; runtime reproduction 0%; root-cause isolation 0%; implementation 0%; focused Go validation 0%.


## DEV-749 — Restrict CSS viewport sizing to the outermost SVG (2026-12-24)

- **Normative basis:** SVG 2 §7.8 specifies that CSS width/height size rect, image, foreignObject, and the outermost svg element. Nested svg, use, and symbol retain XML width/height attributes but do not accept same-named CSS sizing properties.
- **Root cause:** `svgGeometryCSSPropertyApplies` treated every `svg` element as accepting CSS width/height. This widened CSS applicability beyond the SVG 2 sizing-property rule and allowed nested viewport dimensions to be changed by stylesheets.
- **Implementation:** added `svgElementHasSVGViewportAncestor`, considering ancestor `svg` and `symbol` viewport elements; CSS width/height now apply to an `svg` only when it has no SVG viewport ancestor. XML geometry attribute resolution remains unchanged.
- **Regression coverage:** added `TestNestedSVGViewportIgnoresCSSWidthAndHeight` to the existing `use_test.go` module group. It compares a nested viewport with stylesheet width/height declarations against the same XML-only viewport and checks the right viewport edge.
- **Commits:** implementation `e1a2667feb808e37acf2eb89cb6906010a910ad4`; regression `715f08fbdf5791e2a5a25dccfee6032221985675`.
- **Validation:** Go tests not executed in the GitHub editing workflow; no pass claimed. CI ignored. Focused command for local verification: `go test -run '^TestNestedSVGViewportIgnoresCSSWidthAndHeight$' -count=1 -timeout=60s -v .`, followed by the nested viewport and use geometry test group.
- **Status:** implementation and regression test committed; local runtime validation pending.
- **Progress:** normative audit 100%; implementation 100%; regression authored 100%; focused Go validation 0%; broader compatibility validation 0%.


## DEV-750 — Isolate Gradient template style scopes and symbol viewport sizing (2026-12-24)

- **Reported regressions:** `TestNestedUseInstancesRecomputeGradientStopsAtNearestHost` painted the outer Use host's red instead of the nearer nested host's blue; `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` resolved an external definition's `var()` from the Use host instead of its local fallback; `TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions` showed stylesheet width/height affecting a symbol's XML viewport dimensions.
- **Gradient root cause:** `svgStyleForUseInstanceNode` deliberately retained an external resource's original DOM-inherited style, but then copied the consuming Use instance's custom-property fallback scopes onto that external resource. That allowed external Gradient definitions to read variables from unrelated Use hosts. It also meant the template's precomputed stop values could be evaluated in the wrong host context before a derived Gradient rebound its inherited stops.
- **Gradient correction:** external resources now retain their original DOM-inherited style without importing the consuming instance's custom-property fallback scopes. Inherited template stops continue to be rebound through the derived Gradient's `{host,targetRoot}` scope, so the nearest derived Gradient host can supply its own inherited style and variables.
- **Symbol sizing correction:** a symbol promoted to an SVG viewport by `<use>` is explicitly kept outside CSS width/height applicability. Its source symbol's XML dimensions remain the sizing attributes, while the referencing `<use>` dimensions still override them when present.
- **Files changed:** `gradient.go` and `engine.go`; regressions remain grouped in existing `use_test.go` (no new test file).
- **Commits:** symbol viewport sizing `c4f051cc885e55ccf5526af12923ed027c7e65e9`; external Gradient style isolation `d036f3b9f9829dc77637afbceaa06193954ea686`.
- **Validation:** Go tests have not been executed in this editing environment. The three reported cases must be rerun on the updated `main` before marking fixed; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** code corrections committed; runtime verification pending.
- **Progress:** source triage 100%; external-resource scope correction 100%; symbol sizing guard 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-751 — Correct nested Use host scope boundaries (2026-12-24)

- **Observed failures:** nested instance Gradient stops select the outer Use host's red custom property instead of the nearer nested host's blue; external Gradient variable fallback is contaminated by the same instance-scope path; symbol viewport CSS sizing regression remains under investigation.
- **Root cause identified:** Use instances are shallow clones. Their child nodes retain parent pointers into the original referenced subtree. The nested-Use custom-property scope incorrectly used the enclosing clone (`instanceRoot`) as `hostBoundary`. Since the nested host and its declarations are not descendants of that detached clone, the boundary check rejected the nested host's own declarations and allowed the outer scope to win.
- **Correction:** use the enclosing scope's original `targetRoot` as the reachable ancestor boundary. This lets the nested host and its original-subtree ancestors participate, while stopping lookup at the referenced source root and preventing leakage into document-level `defs` ancestors.
- **Symbol viewport path:** verified both symbol-to-SVG clone construction paths now carry `useInstanceStyleRoot`; the analytical bounds path and raster path therefore apply the same CSS geometry-property exclusion to promoted symbol viewports.
- **Files changed:** `engine.go`. Existing three reported regression tests remain in `use_test.go`.
- **Commit:** `abcc11115dc48d6832ddd2e92c80dc29304b7cce`.
- **Validation:** tests not executed by the remote editing workflow; the reported three tests must be rerun. No pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** nested scope-boundary correction committed; external Gradient fallback and symbol viewport runtime outcomes remain unverified pending the focused run.
- **Progress:** root-cause isolation for nested-host scope 100%; code correction 100%; external Gradient validation 0%; symbol sizing validation 0%; focused Go validation 0%.


## DEV-752 — Enforce XML-only dimensions for symbol instance viewports (2026-12-24)

- **Follow-up hardening:** although both symbol promotion paths carry the `useInstanceStyleRoot` marker and the generic CSS geometry applicability table rejects CSS sizing on that instance, viewport dimension resolution is now independently guarded as well.
- **Implementation:** `nestedSVGViewportProperty` returns only the promoted symbol instance's XML `width`/`height` attributes (or values explicitly copied from the referencing `<use>`) and validates them as presentation-attribute lengths. Stylesheet declarations matching the source symbol's ID/class cannot resize the instance viewport through this resolver.
- **Commit:** `4b3e7b29f4905e204b6319a87039dffa82974ff0`.
- **Validation:** focused Go tests remain unexecuted here. This is a defense-in-depth correction, not a claimed test pass.
- **Status:** viewport resolver guard committed; runtime confirmation pending.


## DEV-753 — Stop Use-host custom-property lookup at external resource boundaries (2026-12-24)

- **Observed regression:** `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` still produced the consuming Use host's red value instead of the external Gradient stop's `var()` fallback (lime).
- **Root cause:** `resolveCSSCustomPropertiesWithFallbacks` correctly detected that a node outside the active referenced subtree had no local instance boundary, but then unconditionally searched every inherited Use-host scope. This contradicted the resource's original DOM style environment and allowed the referencing element's custom properties to leak into an external paint server.
- **Correction:** compute whether the value's node belongs to the active instance subtree. Only nodes within that subtree may search inherited Use-host scopes. Nodes outside it continue to resolve against their own DOM ancestors and their own `var()` fallback, without consulting the consuming Use host. Template-stop rebinding remains supported because its explicit `{host,targetRoot}` scope makes the template stop part of the active template boundary.
- **Files changed:** `gradient.go`; existing regression remains grouped in `use_test.go`.
- **Commit:** `f0bcd22b970dedf9310dc519940b4e7cc40b1e3f`.
- **Validation:** no Go execution in the remote editing workflow; this is a source-level correction only. CI ignored and no pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** external-resource scope isolation committed; runtime validation pending.
- **Progress:** root-cause isolation 100%; implementation 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-754 — Verify nested Use variable fallback ordering (2026-12-24)

- **Coverage added:** extended the existing nested-Use Gradient regression in `use_test.go` with a second rendering case. The nearer nested `<use>` intentionally omits the custom property; the enclosing `<use>` defines it as red, while the inner host has an unrelated blue `currentColor`. The expected pixel is enclosing-host red.
- **Purpose:** complement the nearest-host-wins case (inner blue) with the next-nearest-scope fallback case (outer red), ensuring the nested boundary change does not merely suppress the outer scope.
- **Maintenance:** removed contradictory comments that described shallow-cloned instance roots as ancestors of original descendant nodes; documented the actual parent-pointer and boundary relationship in `engine.go`. Clarified external Gradient style isolation in `gradient.go`.
- **Files changed:** `use_test.go`, `engine.go`, `gradient.go`.
- **Commits:** `edf63f4adaedadb3fbd26b074e31d84d54bf88ff`, `0b39f7f093ddba5f16950c02f673bbb23acc56c4`, `ebfaab0b040b4493bf08366770982b7578945a52`.
- **Validation:** source edits committed; Go tests have not been executed in this remote editing workflow. CI ignored; no test pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** additional fallback-order regression coverage committed; runtime validation pending.
- **Progress:** nested scope code review 100%; outer-fallback test authored 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-755 — Correct symbol instance bounds, context-paint viewport frame, and cyclic var() fallback (2026-12-24)

- **Reported regressions:** symbol bounds incorrectly expanded to the complete `<use>` viewport; a Pattern supplied as `context-fill` in a non-uniformly scaled symbol was sampled in the wrong coordinate frame; a cyclic custom property failed to use the consuming `var()` fallback.
- **Symbol bounds correction:** the optional viewport-rectangle contribution in `nodeGeometryBoundsForUseInstance` is retained for directly referenced SVG viewport elements, but excluded for promoted Symbol instances. A symbol's `<use>` bounding box describes its painted descendant geometry; the viewport clips that geometry but does not independently enlarge its geometric bounds.
- **Context paint correction:** compose the promoted symbol/referenced-SVG viewBox viewport mapping into `contextFrameTransform`, in the same order as the instance geometry mapping. The computed context bounds and the paint server now share the symbol user-space-to-parent-space transform. The separate `contextUserTransform` remains the use-host user coordinate frame.
- **Custom property correction:** when a winning custom property's own `var()` expansion is cyclic/invalid, the referenced custom property is guaranteed-invalid at computed-value time. The consuming `var()` now uses its explicit fallback rather than returning invalid immediately.
- **Files changed:** `engine.go`, `gradient.go`. Existing focused tests already cover the three reported cases; no new test file was created.
- **Validation:** source-level corrections committed; no Go execution in the remote editing workflow. No pass is claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** three source corrections committed; focused runtime validation pending.
- **Progress:** symbol bounds fix 100%; context paint frame correction 100%; cyclic fallback correction 100%; focused Go validation 0%; broad suite validation 0%.

## DEV-756 — Separate Symbol user-space bounds from instance viewport; restore context-paint frame; detect custom-property cycles (2026-12-24)

- **Symbol geometry:** measure the referenced `<symbol>` subtree in its own viewBox user coordinate system, then apply the instance's preserveAspectRatio viewport mapping exactly once before `<use>` placement. This avoids treating the promoted SVG viewport rectangle as painted geometry and avoids measuring an already-mapped subtree as if it were source user space.
- **Context paint:** removed the previous DEV-755 viewport transform from `contextFrameTransform`. A context-fill supplied on `<use>` is anchored in the `<use>` host's user coordinate system; adding the referenced symbol's viewBox mapping incorrectly rescales/repositions a userSpaceOnUse Pattern. The target geometry and paint server coordinate frames remain separate.
- **Custom property cycles:** added an explicit per-resolution stack keyed by declaration node and custom-property name. A repeated key is a CSS custom-property cycle and becomes guaranteed-invalid immediately, allowing the consuming `var()` fallback to run. The stack is scoped to one property substitution and unwound on return.
- **Files changed:** `engine.go`, `gradient.go`; tests remain grouped in `use_test.go`.
- **Validation:** source corrections committed; Go tests have not been executed in the remote editing workflow. No test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** targeted source paths corrected; runtime validation pending.
- **Progress:** symbol source-space measurement 100%; context paint frame correction 100%; cycle detection 100%; focused validation 0%; broad suite validation 0%.

## DEV-757 — Reuse declaration-graph cycle analysis during scoped var() substitution (2026-12-24)

- **CSS variable resolution:** `resolveCSSCustomPropertiesWithFallbackStack` now consults the existing `cssCustomPropertyHasDependencyCycle` analysis against the winning declaration before expanding a custom property. This makes scoped `var()` substitution share the renderer's declaration-graph cycle semantics instead of relying only on the local expansion stack. A cyclic winning value becomes invalid at computed-value time and the consuming `var()` fallback is eligible.
- **Defensive guard:** retain the per-resolution declaration/name stack for recursive substitution and depth protection.
- **Files changed:** `gradient.go`; existing nested Use coverage remains in `use_test.go`.
- **Validation:** not run in the remote GitHub editing environment. No Go test pass claimed; CI results remain ignored.
- **Focused verification:** `go test -run '^(TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** declaration-graph integration committed; runtime verification pending.
- **Progress:** resolver integration 100%; focused validation 0%; broad suite validation 0%.

## DEV-758 — Map context-paint user-space sampling through referenced viewports (2026-12-24)

- **Context Paint Pattern sampling:** preserve the `<use>` host transform, then compose the referenced `<symbol>` / nested `<svg>` viewport and viewBox mapping into `contextUserTransform`. Contextual `userSpaceOnUse` Gradients and Patterns use this matrix as their sampling CTM; without it, a Pattern declared on `<use>` is sampled in the outer viewport's units instead of the referenced instance's viewBox user units.
- **Coordinate-frame separation:** keep `contextFrameTransform` for the full referenced geometry/object-bounding-box frame, while `contextUserTransform` receives host placement plus the referenced viewport mapping. Pattern-tile raster CTM remains separate.
- **Files changed:** `engine.go`; tests remain grouped in `use_test.go`.
- **Validation:** not run in the remote GitHub editing workflow. This is a source-level correction only; no test pass claimed and CI is ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** viewport sampling mapping committed; runtime verification pending.
- **Progress:** viewport CTM propagation 100%; focused validation 0%; broad suite validation 0%.

## DEV-759 — Align nested SVG and Symbol viewport transform order (2026-12-24)

- **Nested SVG raster CTM:** compose the element transform outside viewport placement/viewBox mapping (`parent × elementTransform × viewportTransform`). The previous order disagreed with analytical bounds traversal and diverged for rotation/skew combined with non-uniform viewBox scaling.
- **Symbol `<use>` geometry:** compose use placement, referenced root transform, then Symbol viewport mapping, matching raster traversal.
- **Context paint frames:** include the referenced root transform and viewport mapping in captured frame/user-space CTMs so Context Paint sampling follows the rendered instance.
- **Files changed:** `engine.go`; regression cases remain grouped in `use_test.go`.
- **Validation:** not run in remote editing workflow; no Go test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects|TestNonCommutingAffineUseMatchesDirectNestedSVGEffects|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale)$' -count=1 -timeout=60s -v .`
- **Status:** transform-order correction committed; runtime verification pending.
- **Progress:** transform-order alignment 100%; focused validation 0%; broad suite validation 0%.## DEV-760 — Isolate nested `<use>` Symbol viewport sizing (2026-12-24)

- **Reported case:** `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`. An outer `<use>` references an inner `<use>`; the inner `<use>` references a Symbol with its own `3×2` instance viewport. The outer host's `8×6` dimensions must not resize the inner Symbol viewport because the outer reference target is a `<use>`, not a `symbol` or `svg` viewport root.
- **Source audit:** the raster path applies `use` width/height overrides only when the direct target is `symbol` or `svg`; the recursive inner `<use>` then resolves its own dimensions. The analytical path separately recurses through `nodeGeometryBoundsForUseInstance`. No production transform or viewport change is justified until these paths are compared using fresh diagnostics.
- **Regression improvement:** extended the existing test in `use_test.go` to assert analytical bounds `[6,3]-[9,5]` independently of raster pixels and to include actual NRGBA values for failed inside/outside samples. No new test file.
- **Commit:** `790d90db69bcbdf86a1752884e3fb72420fb305d`.
- **Validation:** Go tests not executed in the remote GitHub editing workflow; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions$' -count=1 -timeout=60s -v .`, followed by `go test -run '^(TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions|TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport|TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder|TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects)$' -count=1 -timeout=60s -v .`.
- **Status:** diagnostic and analytical regression authored; production root cause remains open pending fresh focused output.
- **Progress:** source audit 100%; bounds regression 100%; pixel diagnostics 100%; production correction 0%; focused Go validation 0%; adjacent Use validation 0%.## DEV-761 — Nested `<use>` raster-footprint diagnostics (2026-12-24)

- **Input evidence:** user reported 1,684 failing tests in the broad run; the three retained failures are `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`, `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport`, and `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`.
- **Version check:** the reported failure strings do not include the NRGBA details already present in the previous `use_test.go` revision. Treat that run as a pre-diagnostic checkout/result; do not infer exact painted coordinates from it.
- **Change:** existing tests now scan the rendered image and log the full bounding rectangle of lime/blue/red painted pixels. No new test files; no production code changed pending this evidence.
- **Commit:** `97b61538737e5e25d0e5c31ab675454a01df57a3`.
- **Validation:** not run in this remote editing workflow; CI ignored. The 1,684 broad-suite failures remain user-reported, not independently reproduced.
- **Next acceptance:** run the three focused tests against the latest `main` HEAD and include `-v` so the painted bounds are visible. Then compare those footprints with the analytical bounds and only patch the diverging stage (viewport sizing, matrix composition, or referenced-node context).
- **Status:** diagnostic instrumentation committed; root cause and production correction open.
- **Progress:** failure classification 100%; source-version discrepancy identified 100%; raster-footprint diagnostics 100%; root-cause isolation 0%; production correction 0%; focused verification 0%.

## DEV-762 — Correct nested-use lime assertion and expose pixel values (2026-12-24)

- **Evidence:** latest user output reports the expected lime pixel `[6,3]` as `color.NRGBA{R:0,G:255,B:0,A:255}`. The test predicate incorrectly required both `G > 220` and `R > 220`, which rejects actual lime green. This is a test-oracle defect, not a renderer failure for that pixel.
- **Change:** corrected the lime predicate to require `R < 40`, and added NRGBA values to the remaining percentage/transform assertion failures. Kept all tests in `use_test.go`.
- **Commit:** `5f1a41ce752bc6edf33601b1c951336ae88383b3`.
- **Validation:** not run here; no claim of test success. CI ignored.
- **Next:** run the three focused tests on latest `main`. The lime case should now progress to its outside-viewport assertions; blue and red output will reveal actual pixel values. Only then decide whether a production rendering fix is required.
- **Status:** lime oracle corrected 100%; percentage and transform diagnosis pending; production code correction pending.
- **Progress:** user evidence analyzed 100%; lime predicate correction 100%; remaining raster root cause 0%; focused verification 0%.

## DEV-763 — Nested-use analytical bounds oracles (2026-12-24)

- Added independent analytical geometry expectations to the existing percentage-sized and transformed nested-use tests.
- Expected percentage case bounds: [6,3.6]-[14,8.4]. Expected transformed case bounds: [7,3]-[9,5].
- Purpose: distinguish errors in geometry/transform composition from errors introduced later by viewport clipping or rasterization. The outer use references an inner use, so its width/height do not override the inner Symbol viewport.
- Commit: 8838d5340d600202986abf8d42a4e43669772009.
- Validation: not run in this remote editing workflow; no test pass claimed. CI ignored.
- Next acceptance: run the three nested-use tests with -v on current main; compare analytical bounds and logged raster footprints before modifying production code.
- Status: analytical assertions authored; focused validation pending.
- Progress: percentage geometry oracle 100%; transform geometry oracle 100%; production correction 0%; focused validation 0%.


## DEV-764 — Nested-use pixel sampling and transform diagnostics (2026-12-24)

- Percentage viewport test: updated pixel-center samples to match continuous bounds [6,3.6]-[14,8.4] and observed raster footprint (6,4)-(14,8). y=3 is outside and y=7 is inside; this was a test-oracle error, not a renderer defect.
- Lime scan now reads RGBAAt directly because the supplied output combined a false scan result with opaque lime at the same sample coordinates, which cannot occur with the current predicate. This also checks whether the reported run used the latest source.
- Transform test now logs the outer and inner use transform matrices. Raster footprint (6,3)-(8,5) differs from analytical bounds [7,3]-[9,5]; root cause remains open pending the new matrix trace.
- Commit: 3970362aa696147c69b459bf0e9a5a7aa76da137.
- Validation: not run remotely; no pass claimed. CI ignored.
- Next acceptance: run the three focused tests and inspect transform matrices; then fix the exact matrix composition path if the mismatch reproduces.
- Progress: percentage pixel oracle corrected 100%; lime scan made deterministic 100%; transform diagnosis instrumentation 100%; production correction 0%; focused validation pending.


## DEV-765 — Nested-use affine fixture corrections (2026-12-24)

The latest user run exposed edge-sampling errors in the new regression fixtures rather than enough evidence for a production renderer patch:

- For `translate(1 0)` on the outer use, `translate(8 2)` placement, and inner `rotate(90)`, the resulting symbol footprint is [6,8]×[3,5]. Updated expected geometry and sample points accordingly.
- Rotate/skew percentage fixture samples moved away from fractional antialiased edges; edge alpha values such as 0x50/0x63 are not evidence of incorrect fill opacity or leakage.
- Nested percentage symbol viewport is 8×4.8. y=7 is inside and y=8 touches the antialiased lower edge; outside sampling now uses y=9.
- No production code changed. Commits: 86b0875f7cac23f89a67c4bea8ea518d25cc2506; b32fc3677162e3742a07b5a1764ddf4cf96c927d.
- Validation pending on user's local Go toolchain; no pass claimed. CI ignored.


## DEV-766 — Resolve percentage geometry without adding viewBox origin (2026-12-24)

- **Failure:** `TestUsePercentagePositionComposesWithNestedSVGTransform` paints no red pixels at the expected nested-viewport coordinates.
- **Root cause:** `svgViewportCoordinate` converted percentages against the active viewport and then added the active viewBox minX/minY. The viewBox origin is already represented by the viewport mapping matrix; adding it to geometry coordinates double-counts the translation.
- **Change:** Removed the origin addition from the shared percentage-coordinate resolver. This applies consistently to geometry properties routed through the helper, including `<use>` x/y and shape/image coordinates.
- **Commit:** `ad7db1d0ea1c92a52b87a24c396860c30cfc22cf`.
- **Validation:** No Go tests executed in the remote GitHub editing workflow; no pass claimed; CI ignored.
- **Next acceptance:** focused nested-SVG percentage-use test, then non-zero-viewBox percentage geometry and Use/viewport regression groups.
- **Status:** production fix committed; local focused verification pending.

 -count=1 -timeout=60s -v .`; then continue auditing percentage coordinates across geometry nodes and image/marker contexts.
- **Progress:** regression authored 100%; source audit 100%; local execution 0%; conformance acceptance 0%.

## DEV-722 — Reconcile post-close curve point-budget regression (2026-12-24)

- **Reported symptom:** The focused TestParsePathImplicitCurveStartCountsTowardPointBudget run returned "path data must begin with moveto command" instead of ErrDocumentTooComplex.
- **Exact-main source audit:** path_parser_test.go on current main constructs every case with the explicit prefix M0 0 Z; path.go sets hasMoveTo = true when parsing M, and intentionally keeps that document-level state across Z. The post-close C/S/Q/T branches each create and charge the implicit restored start point before flattening the curve. The test remains grouped in the existing path_parser_test.go.
- **Triage decision:** No speculative production-code change was made because the current source state already contains the required initial-moveto and post-close accounting paths. The reported error is inconsistent with the fetched exact-main source and must be reproduced against the current branch head before changing parser semantics.
- **Required verification:** Sync the local checkout to current main, then run go test -run '^TestParsePathImplicitCurveStartCountsTowardPointBudget$' -count=1 -timeout=60s -v . If it still fails, retain the complete failing subtest name and exact checked-out HEAD SHA; inspect tokenizer output and the first command token before modifying the guard.
- **Status:** Source audit complete; regression reproduction unresolved; no test pass claimed. CI ignored.
- **Progress:** source audit 100%; exact-head reproduction 0%; production correction 0%; local Go execution 0%.

## DEV-721 — Overflow-safe path marker tangents (2026-12-24)

- **Goal:** Keep marker-start/mid/end tangent vectors finite when path endpoints are finite but their direct float64 difference overflows.
- **Root cause:** Line, horizontal/vertical, curve-control, closepath and zero-radius-arc tangent calculations directly subtracted endpoint coordinates. Finite endpoints such as -1e308 and +1e308 can produce an infinite difference.
- **Change:** Added pathDirection. It preserves direct differences when representable and falls back to a coordinate-normalized direction only when subtraction overflows. Applied it to L/H/V, C/S/Q/T, closepath and zero-radius A tangent calculations. Path geometry coordinates are unchanged.
- **Regression:** Added TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates to the existing path_parser_test.go; it covers L/H/V/C/S/Q/T, closepath and zero-radius A. No new test file.
- **Commits:** 464a47e09e9e90049948892b2ac334feae01f8ea (implementation), 649cc4900e407f342b043a12df281d0ada690bc1 (initial test), cbd59b1f1e1ead93117ce02f039cef61d8990cca (cleanup), 475db96a74b3423940eed1ddeff1fabc64885717 (closepath regression).
- **Status:** Code and regression test committed to main; local Go execution pending. No pass is claimed. CI ignored.
- **Progress:** root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-724 — CSS Form Feed whitespace in selector tokenization (2026-12-24)

- **Gap:** CSS Syntax whitespace consists of SPACE, TAB, LF, CR, and FORM FEED. `cssTrimWhitespace` already recognized all five, but `cssWhitespaceFields` omitted FORM FEED.
- **Impact:** Class-token matching, `[attr~=value]`, attribute-selector flags, and `:nth-child(... of ...)` clause splitting could treat form feed as part of a token instead of a separator.
- **Fix:** `cssWhitespaceFields` now splits on `\f`. XML whitespace handling remains unchanged because FORM FEED is not an XML 1.0 whitespace character.
- **Tests:** Extended `TestCSSNthOfClauseWhitespace` and `TestCSSAttributeSelectorFlagParsing`; added `TestCSSWhitespaceFieldsIncludeFormFeed` in existing `color_test.go`, including class-token and `~=` matching. No new test file.
- **Commits:** implementation `56ccf2bda0f4ceb244aef5faf23c8842be76d384`; tests `75d9dd77f2ae7e05053202b68cd9a8bedcf965ce`.
- **Status:** Source and regression tests committed to main. Go tests not executed in the GitHub connector environment; no pass claimed. CI ignored.
- **Acceptance:** `go test -run '^(TestCSSNthOfClauseWhitespace|TestCSSWhitespaceFieldsIncludeFormFeed|TestCSSAttributeSelectorFlagParsing)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-724 — Preserve source compatibility for internal Background filter helpers (2026-12-24)

- **Follow-up to DEV-723:** The user reran a build that still contains pre-update direct test calls (three-argument BackgroundAlpha helper and compositor without the final flag), despite current main background_test.go already containing the corrected calls in commit c20f54291ce8171b8089e6a0b1868b1336f4f3a2.
- **Compatibility hardening:** Changed makeBackgroundAlphaRasterSurface to accept zero or one optional *backgroundContext. Omitted context preserves the old unrestricted sampling behavior; production BackgroundAlpha invocation continues to pass its frame explicitly. More than one context returns a clear error.
- **Compositor compatibility:** Changed compositeSVGFilterRasterSurface's final replaceBackdrop flag to an optional variadic bool. Omitted flag preserves the historical false behavior; current production callers can still pass true/false explicitly. More than one flag returns an error.
- **Scope:** Only internal helper signatures changed; raster semantics for current production callers remain unchanged. No tests or production behavior weakened.
- **Validation:** Static source audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Sync main and rerun the full build. If the same errors persist, confirm the checked-out HEAD and whether background_test.go is locally modified; the current helper signatures now accept both call forms.

## DEV-725 — Restore compatibility for nested SVG and filter device helpers (2026-12-24)

- **Reported blocker:** Full-package compilation reported stale calls to foreignNestedSVGFixedViewport, compositeSVGFilterDeviceSurface, and an invalid image.RGBA.NRGBAAt test accessor.
- **Nested SVG viewport:** Added a typed optional foreignNestedSVGViewportContext. The renderer supplies its containing-block dimensions and font metrics explicitly; legacy direct calls remain compilable. Without a context, percentage dimensions remain explicitly unsupported, and oversized numeric dimensions return ErrUnsupportedElement as required by existing regression tests.
- **Filter compositor:** Made replaceBackdrop an optional variadic bool, defaulting to false, preserving historical five-argument direct calls while retaining explicit production behavior.
- **Filter test accessor:** Replaced the nonexistent image.RGBA.NRGBAAt call with color.NRGBAModel.Convert(img.At(...)), preserving the test's intent to inspect straight-alpha channels.
- **Test organization:** Kept changes in existing engine_viewport_test.go/filter_test.go; no new test files.
- **Validation:** Static source edits and signature audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Run go test ./... -json -timeout=300s against latest main. Resolve any newly exposed build diagnostics, then resume focused filter and foreignObject nested-SVG conformance cases.

## DEV-726 — Repeated build log is from a pre-compatibility checkout (2026-12-24)

- **User rerun:** The reported diagnostics exactly repeat the pre-DEV-725 signatures: foreignNestedSVGFixedViewport requires four fixed arguments; compositeSVGFilterDeviceSurface requires a fixed final bool; filter_test.go calls image.RGBA.NRGBAAt.
- **Remote main audit:** Current main contains the variadic foreignNestedSVGFixedViewport(node, ...foreignNestedSVGViewportContext), variadic compositeSVGFilterDeviceSurface(..., ...bool), and the filter test no longer calls NRGBAAt. Existing old-arity direct calls in engine_viewport_test.go and filter_test.go are intentionally valid against these updated signatures.
- **Latest main commit:** 17d80e2c157d29afe5af4ca4256ba75d928726f5.
- **Conclusion:** This exact diagnostic set cannot be produced by compiling the current remote main source files together. It indicates the tested worktree/module cache/alternate checkout has not incorporated the latest source, or the command is being run from another checkout. No additional source edits are justified until the tested HEAD is identified.
- **Next diagnostic:** Run git remote -v; git status --short --branch; git fetch origin; git rev-parse HEAD; git rev-parse origin/main; git log -1 --oneline; then inspect the actual signatures in engine.go and filter.go. If origin/main is the intended branch and the worktree is clean, git pull --ff-only origin main, then rerun go test ./... -json -timeout=300s.
- **Validation:** Remote source and commit history audited; no local Go execution available. No test pass claimed. CI ignored.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.
 -count=1 -timeout=60s -v .`, followed by the CSS selector regression group.
- **Progress:** Root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.

## DEV-727 — Preserve the legacy SVG image drawing helper (2026-12-24)

- **Reported build failure:** Existing image_element_test.go calls use the historical five-argument drawSVGImage(dst, node, transform, opacity, budget), while the helper had been expanded to require clip, font metrics, and custom-property scope arguments.
- **Change:** Restored drawSVGImage with its original five-argument internal signature as a compatibility wrapper. It delegates to drawSVGImageWithContext using the prior neutral defaults (empty clip, 16px font/root font, nil custom-property fallback). Production rendering now calls drawSVGImageWithContext and continues to pass the full inherited context; no production context is discarded.
- **Test organization:** Kept existing image element tests in image_element_test.go; no new test file.
- **Validation:** Source changes committed to main. Go tests were not run in this environment; no passing result claimed. CI results remain out of scope.

## DEV-728 — Marker helper API compatibility and transformed Mask bounds (2026-12-24)

- **Reported build failures:** Legacy marker tests call computedMarkerReferenceCoordinate without rootFontSize, renderMarkers without the newly introduced objectBounds argument, and markerUserSpaceMaskRegionBounds with a transform.
- **Changes:** Made rootFontSize optional with a 16px default; restored the prior renderMarkers signature as a wrapper that derives object bounds from marker paths and delegates to renderMarkersWithBounds; production engine calls the explicit-bounds implementation. Restored optional transform handling for markerUserSpaceMaskRegionBounds and apply the affine transform to the region AABB when supplied. The production path can continue requesting local coordinates without a transform.
- **Tests:** Existing marker tests remain in marker_test.go; no additional test files.
- **Validation:** Source commits completed. No Go test execution available here; test pass not claimed. CI ignored.

## DEV-729 — Enforce CSS angle dimension token boundaries (2026-12-24)

- **Gap:** `parseMarkerAngle` trimmed whitespace between a numeric value and its `deg`, `grad`, `rad`, or `turn` suffix. CSS angle dimensions are single dimension tokens, so forms such as `90 deg` are invalid rather than equivalent to `90deg`.
- **Change:** Preserve the numeric component exactly after removing the recognized unit suffix; `strconv.ParseFloat` now rejects intervening whitespace instead of silently accepting it.
- **Regression:** Extended the existing invalid-angle table in `marker_test.go` with spaced `deg`, `rad`, `turn`, and `grad` values. No new test file.
- **Validation:** Source and regression commits are on `main`. Tests were not executed in this environment; no pass or coverage increase is claimed. CI ignored.
 -count=1 -timeout=60s -v .`; then `go test ./... -json -timeout=300s`.
- **Progress:** contract audit 100%; regression correction 100%; local verification 0%; SVG conformance acceptance unchanged. CI ignored.


| Priority | Workstream | Status | Progress | Next focus |
|---|---|---|---:|---|
| P0 | CSS selector parsing, nesting bounds, specificity | In progress | 75% | Continue selector-list, pseudo-class and namespace boundary audit |
| P0 | SVG path parsing, command semantics and complexity budgets | In progress | 88% | Reconcile post-close implicit-subpath budget regression on exact main HEAD; then continue numeric grammar and marker tangent boundaries |
| P0 | CSS selector lists, pseudo-classes and namespaces | In progress | 60% | Continue functional selector-list and namespace resolution |
| P0 | CSS declaration parsing and cascade | In progress | 69% | Verify normal/important, shorthand/longhand and rollback boundaries |
| P1 | SVG document structure, namespaces and references | In progress | 62% | Continue use/nested viewport/reference boundary coverage |
| P1 | SVG geometry, transforms, clipping and markers | In progress | 62% | Verify matrix, viewport clip, marker and stroke bounds |
| P1 | SVG painting, opacity, filters and compositing | In progress | 56% | Continue filter graph, backdrop inputs and temporary-surface limits |
| P1 | SVG gradients, patterns, colors and paint servers | In progress | 68% | Continue coordinate systems, interpolation and contextual cache isolation |
| P2 | SVG text, fonts and foreignObject | In progress | 47% | Continue layout, font metrics, bidi/whitespace and XHTML integration |
| P2 | SVG animation, interaction and extensions | Not started | 0% | Define static-renderer scope and explicit unsupported behavior |
| P2 | Protocol coverage matrix and final acceptance | Not started | 0% | Reconcile clause ledger and establish evidence-based acceptance |

Progress values are workstream estimates, not percentages of the SVG specification.

## DEV-722 — Reconcile post-close curve point-budget regression (2026-12-24)

- **Reported symptom:** The focused TestParsePathImplicitCurveStartCountsTowardPointBudget run returned "path data must begin with moveto command" instead of ErrDocumentTooComplex.
- **Exact-main source audit:** path_parser_test.go on current main constructs every case with the explicit prefix M0 0 Z; path.go sets hasMoveTo = true when parsing M, and intentionally keeps that document-level state across Z. The post-close C/S/Q/T branches each create and charge the implicit restored start point before flattening the curve. The test remains grouped in the existing path_parser_test.go.
- **Triage decision:** No speculative production-code change was made because the current source state already contains the required initial-moveto and post-close accounting paths. The reported error is inconsistent with the fetched exact-main source and must be reproduced against the current branch head before changing parser semantics.
- **Required verification:** Sync the local checkout to current main, then run go test -run '^TestParsePathImplicitCurveStartCountsTowardPointBudget$' -count=1 -timeout=60s -v . If it still fails, retain the complete failing subtest name and exact checked-out HEAD SHA; inspect tokenizer output and the first command token before modifying the guard.
- **Status:** Source audit complete; regression reproduction unresolved; no test pass claimed. CI ignored.
- **Progress:** source audit 100%; exact-head reproduction 0%; production correction 0%; local Go execution 0%.

## DEV-721 — Overflow-safe path marker tangents (2026-12-24)

- **Goal:** Keep marker-start/mid/end tangent vectors finite when path endpoints are finite but their direct float64 difference overflows.
- **Root cause:** Line, horizontal/vertical, curve-control, closepath and zero-radius-arc tangent calculations directly subtracted endpoint coordinates. Finite endpoints such as -1e308 and +1e308 can produce an infinite difference.
- **Change:** Added pathDirection. It preserves direct differences when representable and falls back to a coordinate-normalized direction only when subtraction overflows. Applied it to L/H/V, C/S/Q/T, closepath and zero-radius A tangent calculations. Path geometry coordinates are unchanged.
- **Regression:** Added TestPathMarkerTangentsRemainFiniteForExtremeFiniteCoordinates to the existing path_parser_test.go; it covers L/H/V/C/S/Q/T, closepath and zero-radius A. No new test file.
- **Commits:** 464a47e09e9e90049948892b2ac334feae01f8ea (implementation), 649cc4900e407f342b043a12df281d0ada690bc1 (initial test), cbd59b1f1e1ead93117ce02f039cef61d8990cca (cleanup), 475db96a74b3423940eed1ddeff1fabc64885717 (closepath regression).
- **Status:** Code and regression test committed to main; local Go execution pending. No pass is claimed. CI ignored.
- **Progress:** root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-724 — CSS Form Feed whitespace in selector tokenization (2026-12-24)

- **Gap:** CSS Syntax whitespace consists of SPACE, TAB, LF, CR, and FORM FEED. `cssTrimWhitespace` already recognized all five, but `cssWhitespaceFields` omitted FORM FEED.
- **Impact:** Class-token matching, `[attr~=value]`, attribute-selector flags, and `:nth-child(... of ...)` clause splitting could treat form feed as part of a token instead of a separator.
- **Fix:** `cssWhitespaceFields` now splits on `\f`. XML whitespace handling remains unchanged because FORM FEED is not an XML 1.0 whitespace character.
- **Tests:** Extended `TestCSSNthOfClauseWhitespace` and `TestCSSAttributeSelectorFlagParsing`; added `TestCSSWhitespaceFieldsIncludeFormFeed` in existing `color_test.go`, including class-token and `~=` matching. No new test file.
- **Commits:** implementation `56ccf2bda0f4ceb244aef5faf23c8842be76d384`; tests `75d9dd77f2ae7e05053202b68cd9a8bedcf965ce`.
- **Status:** Source and regression tests committed to main. Go tests not executed in the GitHub connector environment; no pass claimed. CI ignored.
- **Acceptance:** `go test -run '^(TestCSSNthOfClauseWhitespace|TestCSSWhitespaceFieldsIncludeFormFeed|TestCSSAttributeSelectorFlagParsing)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-724 — Preserve source compatibility for internal Background filter helpers (2026-12-24)

- **Follow-up to DEV-723:** The user reran a build that still contains pre-update direct test calls (three-argument BackgroundAlpha helper and compositor without the final flag), despite current main background_test.go already containing the corrected calls in commit c20f54291ce8171b8089e6a0b1868b1336f4f3a2.
- **Compatibility hardening:** Changed makeBackgroundAlphaRasterSurface to accept zero or one optional *backgroundContext. Omitted context preserves the old unrestricted sampling behavior; production BackgroundAlpha invocation continues to pass its frame explicitly. More than one context returns a clear error.
- **Compositor compatibility:** Changed compositeSVGFilterRasterSurface's final replaceBackdrop flag to an optional variadic bool. Omitted flag preserves the historical false behavior; current production callers can still pass true/false explicitly. More than one flag returns an error.
- **Scope:** Only internal helper signatures changed; raster semantics for current production callers remain unchanged. No tests or production behavior weakened.
- **Validation:** Static source audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Sync main and rerun the full build. If the same errors persist, confirm the checked-out HEAD and whether background_test.go is locally modified; the current helper signatures now accept both call forms.

## DEV-725 — Restore compatibility for nested SVG and filter device helpers (2026-12-24)

- **Reported blocker:** Full-package compilation reported stale calls to foreignNestedSVGFixedViewport, compositeSVGFilterDeviceSurface, and an invalid image.RGBA.NRGBAAt test accessor.
- **Nested SVG viewport:** Added a typed optional foreignNestedSVGViewportContext. The renderer supplies its containing-block dimensions and font metrics explicitly; legacy direct calls remain compilable. Without a context, percentage dimensions remain explicitly unsupported, and oversized numeric dimensions return ErrUnsupportedElement as required by existing regression tests.
- **Filter compositor:** Made replaceBackdrop an optional variadic bool, defaulting to false, preserving historical five-argument direct calls while retaining explicit production behavior.
- **Filter test accessor:** Replaced the nonexistent image.RGBA.NRGBAAt call with color.NRGBAModel.Convert(img.At(...)), preserving the test's intent to inspect straight-alpha channels.
- **Test organization:** Kept changes in existing engine_viewport_test.go/filter_test.go; no new test files.
- **Validation:** Static source edits and signature audit only; local Go execution unavailable here. No test pass claimed. CI ignored.
- **Next:** Run go test ./... -json -timeout=300s against latest main. Resolve any newly exposed build diagnostics, then resume focused filter and foreignObject nested-SVG conformance cases.

## DEV-726 — Repeated build log is from a pre-compatibility checkout (2026-12-24)

- **User rerun:** The reported diagnostics exactly repeat the pre-DEV-725 signatures: foreignNestedSVGFixedViewport requires four fixed arguments; compositeSVGFilterDeviceSurface requires a fixed final bool; filter_test.go calls image.RGBA.NRGBAAt.
- **Remote main audit:** Current main contains the variadic foreignNestedSVGFixedViewport(node, ...foreignNestedSVGViewportContext), variadic compositeSVGFilterDeviceSurface(..., ...bool), and the filter test no longer calls NRGBAAt. Existing old-arity direct calls in engine_viewport_test.go and filter_test.go are intentionally valid against these updated signatures.
- **Latest main commit:** 17d80e2c157d29afe5af4ca4256ba75d928726f5.
- **Conclusion:** This exact diagnostic set cannot be produced by compiling the current remote main source files together. It indicates the tested worktree/module cache/alternate checkout has not incorporated the latest source, or the command is being run from another checkout. No additional source edits are justified until the tested HEAD is identified.
- **Next diagnostic:** Run git remote -v; git status --short --branch; git fetch origin; git rev-parse HEAD; git rev-parse origin/main; git log -1 --oneline; then inspect the actual signatures in engine.go and filter.go. If origin/main is the intended branch and the worktree is clean, git pull --ff-only origin main, then rerun go test ./... -json -timeout=300s.
- **Validation:** Remote source and commit history audited; no local Go execution available. No test pass claimed. CI ignored.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.
 -count=1 -timeout=60s -v .`, followed by the CSS selector regression group.
- **Progress:** Root cause 100%; implementation 100%; regression authoring 100%; local validation 0%.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Counts:** Reconciled 8 stale BackgroundAlpha call sites and 1 stale compositor call site(s).
- **Status:** Source/test edits committed to main; local Go execution unavailable in this workflow. No test pass claimed. CI ignored.
- **Next:** User should rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run the focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## DEV-723 — Restore Background filter test API compatibility (2026-12-24)

- **Reported blocker:** The user-provided full-package build reports stale calls in background_test.go after BackgroundAlpha and filter raster compositing APIs gained explicit scope/behavior parameters.
- **Root cause:** makeBackgroundAlphaRasterSurface now accepts a backgroundContext so its resampling respects enableBackground region clipping. Existing direct unit fixtures exercise the unrestricted/no-frame behavior and still used the former three-argument call. compositeSVGFilterRasterSurface now takes a final replaceBackdrop flag; one direct test call retained the former arity.
- **Change:** Updated the affected direct test fixtures to pass nil for the optional background scope (preserving their prior unrestricted fixture semantics), and appended false for replaceBackdrop in the raster compositor fixture. Production behavior and signatures are unchanged.
- **Test organization:** Kept all regressions in the existing background_test.go; no new test file.
- **Status:** Source/test edits committed to main. Local Go execution unavailable in this workflow; no test pass claimed. CI ignored.
- **Next:** Rerun go test ./... -json -timeout=300s. Address any subsequent compile diagnostics first, then run focused BackgroundAlpha/filter raster tests and proceed with SVG protocol gaps.

## Operating rules

- Continue directly on main; do not create a development branch.
- Keep tests for the same module in the existing test file where practical.
- Add new protocol gaps to this addendum and the clause-level coverage ledger; do not infer conformance from authored-but-unexecuted tests.
- Ignore GitHub Actions/CI outcomes as requested.

## DEV-727 — Preserve the legacy SVG image drawing helper (2026-12-24)

- **Reported build failure:** Existing image_element_test.go calls use the historical five-argument drawSVGImage(dst, node, transform, opacity, budget), while the helper had been expanded to require clip, font metrics, and custom-property scope arguments.
- **Change:** Restored drawSVGImage with its original five-argument internal signature as a compatibility wrapper. It delegates to drawSVGImageWithContext using the prior neutral defaults (empty clip, 16px font/root font, nil custom-property fallback). Production rendering now calls drawSVGImageWithContext and continues to pass the full inherited context; no production context is discarded.
- **Test organization:** Kept existing image element tests in image_element_test.go; no new test file.
- **Validation:** Source changes committed to main. Go tests were not run in this environment; no passing result claimed. CI results remain out of scope.

## DEV-728 — Marker helper API compatibility and transformed Mask bounds (2026-12-24)

- **Reported build failures:** Legacy marker tests call computedMarkerReferenceCoordinate without rootFontSize, renderMarkers without the newly introduced objectBounds argument, and markerUserSpaceMaskRegionBounds with a transform.
- **Changes:** Made rootFontSize optional with a 16px default; restored the prior renderMarkers signature as a wrapper that derives object bounds from marker paths and delegates to renderMarkersWithBounds; production engine calls the explicit-bounds implementation. Restored optional transform handling for markerUserSpaceMaskRegionBounds and apply the affine transform to the region AABB when supplied. The production path can continue requesting local coordinates without a transform.
- **Tests:** Existing marker tests remain in marker_test.go; no additional test files.
- **Validation:** Source commits completed. No Go test execution available here; test pass not claimed. CI ignored.

## DEV-729 — Enforce CSS angle dimension token boundaries (2026-12-24)

- **Gap:** `parseMarkerAngle` trimmed whitespace between a numeric value and its `deg`, `grad`, `rad`, or `turn` suffix. CSS angle dimensions are single dimension tokens, so forms such as `90 deg` are invalid rather than equivalent to `90deg`.
- **Change:** Preserve the numeric component exactly after removing the recognized unit suffix; `strconv.ParseFloat` now rejects intervening whitespace instead of silently accepting it.
- **Regression:** Extended the existing invalid-angle table in `marker_test.go` with spaced `deg`, `rad`, `turn`, and `grad` values. No new test file.
- **Validation:** Source and regression commits are on `main`. Tests were not executed in this environment; no pass or coverage increase is claimed. CI ignored.

## DEV-731 — Correct remaining non-zero-bounds bilinear test coordinates (2026-12-24)

- **Audit finding:** A repository-wide scan of every direct `bilinearImageColor` test call found two additional callers still supplying local coordinates despite non-zero/negative source bounds. `TestBilinearImageColorInterpolatesFourPixelNeighborhood` used (0.5,0.5) for bounds (-3,11)-(-1,13), and `TestBilinearImageColorPreservesRGBA64PrecisionAndNonZeroBounds` used (0,0) for bounds (-7,11)-(-5,13).
- **Correction:** Changed the four-pixel midpoint to absolute coordinate (-2.5,11.5), and the RGBA64 pixel-center sample to (-7,11). Updated the diagnostic to say absolute origin. No production code change; no new test file.
- **Commit:** 1c73643ce870ea035172f0c097ecff0c010041cb.
- **Validation:** Static call-site audit only; Go tests have not been executed here. Do not infer that the reported 1683 failures are resolved. Rerun the focused bilinear test group on synchronized main, then the full suite. CI ignored.

## DEV-732 — Use absolute coordinates in bilinear edge-clamping cases (2026-12-24)

- **Audit finding:** The extreme-coordinate cases in `TestBilinearImageColorClampsExtremeCoordinatesSafely` also encoded local-coordinate expectations for a source with bounds (5,7)-(7,9). The four infinity cases used y=0/1 and x=0/1, causing the expected edge pixel to depend on a local-origin assumption.
- **Correction:** Rebased finite companion coordinates onto the absolute source bounds: negative-infinity x uses y=7; positive-infinity x uses y=8; negative-infinity y uses x=6; positive-infinity y uses x=5. Expected edge pixels remain unchanged. No production change and no new test file.
- **Commit:** dcb506b1417c6c52c18c1804ba98acfed42602f1.
- **Validation:** Static test-fixture audit only; Go execution pending. Do not claim the full-suite failure count is resolved until focused tests run on synchronized main. CI ignored.

## DEV-733 — Include <use> x/y in userSpaceOnUse clipPath transform (2026-12-24)

- **Failures:** `TestNestedUseReferencedSVGViewportOverflowAndExplicitClipIntersection` reported a missing pixel at (30,11); `TestNestedUseNegativeViewportPlacementPartialVisibilityAndClipIntersection` reported an extra pixel at (3,4).
- **Root cause:** In the `renderNode` clipPath branch, the `userSpaceOnUse` clip base for a `<use>` host composed the host transform property but intentionally omitted the SVG 2 supplemental x/y placement. The referenced instance was translated by x/y while its host clip remained at the unshifted origin. The explicit-reference fixtures use a translated `<g>`, whose clipPath follows the group transform; the use and explicit forms therefore diverged.
- **Fix:** Resolve `svgUsePlacementWithViewportOrigin` using the active viewport, origin, and computed font metrics, then compose it after the host transform into `clipBase`. The `objectBoundingBox` branch remains unchanged because it builds its clip frame from the instance's geometry bounds.
- **Commit:** bd5902b6a98ea9ba260669d9e5b60a08cb22b685.
- **XML test correction:** `TestParseSVGDoesNotExposeNamespaceDeclarationsAsAttributes` expected one map entry while also requiring both expanded `xml:lang` and canonical `xml:lang` aliases. The parser intentionally retains both for namespace-aware selectors and language inheritance. The test now requires exactly those two keys and rejects namespace declarations/other keys. Commit: 87576de6e2dfabf6f7e6a3e4559f922a4dd66af8.
- **Validation:** Source-level reasoning and static inspection only; local Go execution pending. No test pass claimed. CI ignored.

## DEV-734 — Reject stale validation report for nested-use clip and XML namespace fixes (2026-12-24)

- The latest user-supplied test output still reports the pre-fix XML assertion text `want only xml:lang`. The current `main` version of `xml_test.go` instead requires exactly two accepted keys (expanded XML namespace lang plus canonical alias), so the reported test was not executed from the current main source.
- The same report cannot validate the nested-use clip fix: current `engine.go` composes `svgUsePlacementWithViewportOrigin` into the userSpaceOnUse clip base, matching the use-instance placement path. The reported pixels are from a run that does not establish this code was present.
- No further production changes made based on this stale report; changing geometry again without running the committed fix would risk compounding an unverified patch.
- **Required validation:** synchronize to the latest main commit, verify the exact source snippets, run the two nested-use tests and XML test individually, then run the package/full suite. Local execution is unavailable in this workflow; CI remains ignored.
- **Status:** code and tests committed; user-side synchronized validation pending. The reported 1676 failures are not counted as resolved.

## DEV-735 — Confirm stale test binary/source using exact line evidence (2026-12-24)

- Rechecked the latest `main` source after the repeated report. In `xml_test.go`, line 34 is a comment describing the canonical `xml:lang` alias; the assertion at line 38 says `want expanded xml:lang and its canonical alias`. The reported failure says `xml_test.go:34` and `want only xml:lang`, which cannot be emitted by this source revision.
- The two use-test failure locations also align with the same current test bodies, but line numbers alone do not establish that the test binary was rebuilt from current source. The identical pixel results are therefore not sufficient to justify another matrix change.
- Static review confirms both instance rendering and host userSpaceOnUse clip construction call `svgUsePlacementWithViewportOrigin`; clip construction additionally composes the host transform list. No production change made without a current-source reproduction.
- **Gate:** user-side test output must include the current `xml_test.go` assertion wording (or at minimum the synchronized `HEAD`/ `origin/main` SHAs and a fresh targeted test run). The reported 1672 failures remain unresolved/unverified. CI ignored.

## DEV-736 — ClipPath cycles and invalid indirect use references (2026-12-24)

- Fixed resource-level clipPath cycles so only the repeated dependency edge is ignored. The clipPath's own child silhouettes remain available; mutual cycles retain the non-cyclic geometry intersection. This covers self-cycle and mutual-cycle behavior in `TestUseCircularClipPathReferencesAreIgnored`.
- Changed invalid indirect `<use>` references inside clipPath from document-fatal errors to an unavailable clip resource. The referencing graphics element is rendered without that invalid clip, matching `TestUseClipPathRejectsIndirectUseReferences`.
- Removed the obsolete document-wide preflight that rejected indirect clipPath use references before rendering. Runtime resource validation still enforces the reference-depth limit.
- Relevant implementation commits: `19413dd`, `3f26450`, `a772f1e`, `4bdbb0c`, `cde78e4`.
- **Verification:** source reviewed on `main`; Go tests cannot be executed in this GitHub editing workflow. No pass claimed. Focused user-side validation pending; CI ignored.

## DEV-737 — Preserve clip geometry at repeated resource edges (2026-12-24)

- Follow-up review found a remaining raster-time guard in `renderNode`: when a clip-path edge repeated while `parent.clipGeometry` was true, it returned an empty contribution. This contradicted DEV-736's intended edge-local cycle semantics and erased the self-cycle silhouette.
- Removed the special empty return. A repeated edge now skips only the recursive clip application and continues rendering the current node's own geometry. This preserves the self-cycle shape; in a mutual cycle, the nested resource's own shape is retained and naturally intersects the outer shape.
- Implementation commit: `f60316180e7ecf445eb1511e72e08c7736ad02b1`.
- The reported indirect-`use` error text is absent from current `engine.go` and `svg2image.go`; current renderer branches return the host content for an invalid clip resource. The unchanged log therefore still does not establish execution of current main. Search-index inspection also found no matching source text.
- **Verification:** static source change only; Go tests not executable in this GitHub editing workflow. Focused test execution remains pending. CI ignored.


## DEV-738 — Restore inline-style precedence for referenced SVG viewport properties (2026-12-24)

- **Reported regressions:** inline `overflow:hidden` must override a stylesheet `overflow:visible`, and inline `overflow:visible` must override stylesheet `overflow:hidden`, including when the SVG is instantiated through `<use>`.
- **Root cause:** two manually constructed `cssCascadeCandidate` values in `styleProperty` and `nestedSVGOverflowDeclarationIsInherit` omitted `layerRank`. Their zero-value rank incorrectly allowed an unlayered stylesheet candidate (rank `1<<30` for normal declarations) to outrank an inline declaration before the inline-specificity tie-breaker was considered.
- **Fix:** assign inline candidates the same unlayered rank used by `cssCascadeCandidates`: `1<<30` for normal declarations and `-1` for important declarations. This keeps the shared cascade comparator consistent in both property resolution and the overflow-inheritance fast path.
- **Regression coverage:** the existing four-case matrix in `use_test.go`, `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG`, already covers stylesheet-vs-presentation and stylesheet-vs-inline precedence. No additional test file or duplicate test was added.
- **Still open in this report:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` reports geometry bounds `[14,12]-[34,22]` instead of `[10,10]-[50,30]`. The raster viewport sizing path and analytical `nodeGeometryBoundsForUseInstance` path still need a focused parity audit; no speculative bounds change is included in this increment.
- **Validation:** source change committed as `5f4a3ebabd9e18b1f7a60b39f8a65c1fced4047b`. This GitHub editing workflow cannot execute the Go test binary. Focused tests and the package suite remain pending user-side execution; no test pass or reduction in the 1667 reported failures is claimed. CI ignored.
- **Status:** inline cascade implementation committed; runtime verification pending. Nested-use viewport geometry remains open.


## DEV-739 — Referenced SVG overflow cascade and viewport-aware use bounds (2026-12-24)

- **Follow-up evidence:** the user reran the package suite after DEV-738 and both inline-overflow subtests still failed; the geometry-bounds mismatch also remained. DEV-738's rank normalization alone was therefore insufficient to close the regression.
- **Overflow change:** `nestedSVGOverflowDeclarationIsInherit` no longer reconstructs a second inline-vs-stylesheet candidate comparison. It now evaluates the canonical `cssCascadeCandidates` stream (which already includes inline declarations and their cascade-layer metadata) through `resolveCSSCascadeCandidates`. This removes the duplicated cascade implementation from the special `inherit` detection path.
- **Bounds change:** when the referenced root is an SVG viewport with computed overflow clipping and a viewBox, the use-instance bounds now include the transformed root viewBox rectangle in addition to descendant bounds. This preserves the explicit XML width/height viewport rectangle for the referenced instance, rather than reporting only the smaller nested child geometry. The viewport contribution is restricted to overflow-clipped referenced SVG roots.
- **Regression coverage:** retained the existing `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` and four-case `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG` matrix in `use_test.go`; no new test file.
- **Implementation commit:** `9bcf9a61caf10eb8fa92eb59c6054b1f56011210`.
- **Validation:** Go tests cannot be executed in this GitHub editing workflow. Focused test and full-suite results are pending user-side execution; no pass is claimed. CI ignored.
- **Status:** source changes committed; runtime verification pending.


## DEV-740 — Referenced SVG viewport bounds coordinate-space correction (2026-12-24)

- **Root-cause refinement:** the prior DEV-739 bounds addition used the referenced root's viewBox rectangle as though it were still in viewBox user coordinates. However, `nodeGeometryBoundsWithViewport` has already mapped descendant bounds through the root nested-viewport matrix before returning. The added rectangle therefore used a different coordinate space from `targetBounds`.
- **Correction:** compute the referenced instance's used viewport width/height and x/y origin against the containing viewport, construct the viewport rectangle in the mapped parent user coordinate space, and then apply the same instance transform used for descendant bounds. This keeps the viewport rectangle aligned with `targetBounds` and avoids adding raw viewBox coordinates after the viewBox mapping.
- **Existing regression:** `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` in `use_test.go`; no new test file.
- **Implementation commits:** `92d818e9c31226ecceb2035106726d06c42d4ebd` (initial coordinate-space correction), `a986e90af20fd95fb7941e6010e28a86b8f0a6d4` (short-declaration compile correction and explicit containing-viewport origin arguments).
- **Validation:** tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** coordinate-space correction committed; test result pending. The two overflow-cascade pixel failures remain open and must not be marked fixed based only on source inspection.


## DEV-741 — Non-zero viewBox origins in nested viewport percentages (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` compare percentage x/y values with equivalent explicit user-space coordinates. The failing cases use containing viewBoxes with non-zero minima (for example `20 30 ...` and `100 200 ...`).
- **Root cause:** `nestedSVGViewportOriginWithParentOrigin` accepted the active user-space viewport origin but discarded it, returning only the percentage offset. This placed nested SVG viewports at e.g. 30/20 rather than 20+30/30+20, and broke nested use placement under composed affine transforms as well as sibling viewport restoration.
- **Fix:** add the active viewport origin to the resolved percentage offset. Both raster viewport mapping and analytical nested-viewport clipping already pass the active origin into this shared helper, so one correction aligns both paths.
- **Regression coverage:** keep the existing three-level use-chain tests grouped in `use_test.go`; no additional test file.
- **Implementation commit:** `92a276f952629fedd230c5c7799fffedcc04c57c`.
- **Validation:** Go tests not executable in this GitHub editing workflow; focused user-side verification pending. CI ignored.
- **Status:** code committed; runtime verification pending. `TestUseCSSDimensionsDoNotOverrideNestedUseViewport` remains open and requires separate bounds-path diagnosis.


## DEV-742 — Nested viewport origin semantics and clipped Use bounds (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported an expanded outer bound instead of the inner clipped viewport. `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice` reported a left bound of 10 instead of 20 for both meet and slice.
- **Root cause confirmed:** the DEV-741 origin adjustment added the active viewBox origin to absolute x/y lengths as well as percentages. Absolute coordinates already belong to the current user coordinate system; only percentage coordinate values need the active origin. In addition, referenced-root viewport expansion must not re-expand geometry when a descendant nested SVG establishes a tighter overflow clip.
- **Fix committed:** route nested viewport x/y through `svgViewportCoordinate`, which adds the active origin only when the coordinate contains a percentage. Guard the referenced-root viewport-bounds expansion with `!svgSubtreeHasClippedNestedViewport(instance)`.
- **Implementation commit:** `5859f7e2f186f862a3cfef6e93313c5867f94be1`.
- **Remaining issue:** the meet/slice bounds mismatch is not yet explained or fixed; the new commit addresses the coordinate-semantics and nested-clip defects, but that specific regression still needs focused diagnosis and user-side verification.
- **Validation:** no Go tests run in this GitHub editing workflow. CI ignored.
- **Status:** partial fix committed; meet/slice bounds remain open.


## DEV-743 — Transform nested viewport clips into viewBox user space (2026-12-24)

- **Failure evidence:** `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` reported bounds `[20,10]-[120,60]` instead of the nested physical viewport's clipped bounds `[25,15]-[75,45]`.
- **Root cause:** `nodeGeometryBoundsWithViewport` intersected descendant bounds (which are in the nested SVG's viewBox user space) with the physical x/y/width/height rectangle (which is in the containing user space). This only works when the viewport mapping is identity; non-zero viewBox origins and scaling put the two rectangles in different coordinate spaces.
- **Fix:** map all four corners of the physical viewport rectangle through the inverse of the complete nested viewport transform, form the local clip AABB, intersect child geometry in that coordinate space, and let the existing forward mapping transform the clipped bounds afterward. Singular/non-finite mapping fails closed with `ErrUnsupportedTransform`.
- **Regression coverage:** existing `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` in `use_test.go`; no new test file.
- **Implementation commit:** `76a9c4c1ed13f22f1e2513416b4f9c002e75a59d`.
- **Open failures:** the two three-level use-chain raster equivalence tests still fail after DEV-742. Their percentage origin propagation needs a separate render-path trace; do not mark them fixed based on analytical-bounds changes.
- **Validation:** Go tests not executed in the GitHub editing workflow. CI ignored.
- **Status:** clip coordinate-space fix committed; three-level render-origin issue remains open.


## DEV-744 — Diagnose non-zero-origin three-level use-chain raster mismatches (2026-12-24)

- **Failure evidence:** `TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling` and `TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms` still report raster inequality after DEV-742. The current failure output does not identify whether the mismatch is confined to the nested viewport, the following sibling, or both.
- **Change:** added a shared diagnostic helper in the existing `use_test.go` module group. On failure it reports mismatch count, bounding extent, first differing pixel and RGBA values, and image bounds. Both existing tests now use it; no new test file.
- **Implementation commit:** `ee62be03771bb8a087700902dd6af39ef48d092e`.
- **Next step:** use the first-pixel/extent report to isolate the responsible viewport transition before changing production coordinate logic. Avoid speculative origin changes.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** diagnostic instrumentation committed; underlying raster mismatch remains open.


## DEV-745 — Restore nested viewport clip coordinate-space consistency (2026-12-24)

- **Failure evidence:** after DEV-743, `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` returned invalid bounds and `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds/zero-css` leaked beyond the use viewport.
- **Correction:** the geometry traversal maps child bounds through `nestedViewport` before applying `intersectFloatBounds`. Therefore the physical viewport clip must remain in the containing-user coordinate system. DEV-743's inverse mapping put the clip in viewBox coordinates and mixed spaces at the intersection; removed that inverse mapping and restored the parent-space clip rectangle.
- **Implementation commit:** `70c2b643a22c8f66d57fe9cc058122ad2466ab56`.
- **Still open:** `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice/slice` previously showed minX 20 vs explicit expansion minX 15. This needs separate path comparison; no speculative adjustment included.
- **Validation:** Go tests not executed here. CI ignored.
- **Status:** coordinate-space regression correction committed; all three user-reported cases await rerun.


## DEV-746 — Instrument referenced viewport bounds divergence (2026-12-24)

- **Scope:** investigate remaining `<use>` viewport geometry discrepancies without introducing speculative renderer changes.
- **CSS sizing diagnostic:** the zero-CSS case now reports the `<use>` XML width/height, resolved XML geometry values, CSS cascade width/height, and the referenced SVG's un-overridden viewport size when the assertion fails. This distinguishes CSS declarations that must not apply to `<use>` from XML viewport overrides.
- **meet/slice diagnostic:** the failing bounds comparison now reports the referenced SVG viewport matrix and the equivalent explicit nested SVG viewport matrix, plus the `<use>` and explicit SVG attributes. This isolates placement, sizing, and preserveAspectRatio mapping differences.
- **Commits:** `a7e18bd` (diagnostics), `4459326` (diagnostic target correction).
- **Validation:** tests not run here; diagnostics require the user's focused Go test run. CI ignored.
- **Status:** diagnostic instrumentation committed; root causes remain open pending values.


## DEV-747 — Align `<use>` analytical placement with active viewport origin (2026-12-24)

- **Implementation:** `nodeGeometryBoundsForUseInstance` now resolves `<use>` x/y with `svgViewportCoordinate`, matching the renderer's `svgUsePlacementWithViewportOrigin`. Percentage positions inside non-zero-origin viewBoxes therefore include the active viewport origin in geometry bounds too.
- **Commit:** `d6e8b232b645c98415817ef647b4b5436baddb0a`.
- **Diagnostics:** focused failure assertions now include the resolved XML/CSS sizing values, viewport parent/overflow state, and referenced-vs-expanded viewport matrices. Commit: `6c7bd4fc2b93085d3bb50090a541ee32c91002b8`.
- **Open failures:** zero-css viewport size leakage, nested non-zero-origin clip bounds returning invalid, and slice minX mismatch remain unverified/root causes not yet fully isolated. The placement change directly addresses percentage `<use>` x/y in non-zero-origin viewports, not the absolute-x slice fixture.
- **Validation:** Go tests not executed here; CI ignored.
- **Status:** implementation fix and diagnostics committed; focused rerun required.


## DEV-748 — Reconcile referenced-SVG use sizing and clipPath-cycle regressions (2026-12-24)

- **Branch/base:** `main`; source HEAD before this documentation checkpoint: `2f66c1205114734856bd94086904f9c916ba2507`.
- **Scope:** Continue the P1 document/reference and geometry/clipping workstreams. Keep all regressions in `use_test.go`.
- **Current focused cases:** `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds` (including `zero-css`), `TestUseCircularClipPathReferencesAreIgnored`, and adjacent `TestUseClipPathRejectsIndirectUseReferences`.
- **Source audit:** `svgGeometryCSSPropertyApplies` intentionally excludes `use` from CSS `width`/`height` applicability; `svgUseViewportDimensionAttribute` therefore reads the XML geometry attributes through `svgGeometryProperty`. The referenced SVG clone applies valid XML `use` viewport overrides before analytical bounds are calculated. The renderer and analytical-bounds paths share the nested viewport overflow policy. This confirms the intended contract, but does not identify the runtime divergence reported by the focused test.
- **Cycle audit:** Current main contains the DEV-736/DEV-737 clipPath repeated-edge handling and grouped regressions. An indirect `use` child in a clipPath is treated as an unavailable clip resource; repeated clipPath edges are ignored without discarding the current node's own silhouette.
- **Decision:** Do not add another speculative transform/clip patch. The current diagnostics in `use_test.go` must provide the exact resolved XML dimensions, CSS cascade values, referenced viewport size, and failing pixel/bounds before changing production semantics. This avoids reintroducing the coordinate-space regression already corrected by DEV-745.
- **Next implementation step:** Reproduce the two focused tests on the synchronized `main` checkout; fix the first demonstrated root cause in `engine.go`, retain the regression in `use_test.go`, then run the adjacent use/clipPath group. If the diagnostics show a stale checkout, synchronize to the current `main` HEAD before editing.
- **Status:** Source audit complete; root cause for the current `zero-css` report not yet isolated; no new production change and no test pass claimed. Local execution is not available in this GitHub editing workflow. CI ignored.
- **Progress:** source-contract audit 100%; runtime reproduction 0%; root-cause isolation 0%; implementation 0%; focused Go validation 0%.


## DEV-749 — Restrict CSS viewport sizing to the outermost SVG (2026-12-24)

- **Normative basis:** SVG 2 §7.8 specifies that CSS width/height size rect, image, foreignObject, and the outermost svg element. Nested svg, use, and symbol retain XML width/height attributes but do not accept same-named CSS sizing properties.
- **Root cause:** `svgGeometryCSSPropertyApplies` treated every `svg` element as accepting CSS width/height. This widened CSS applicability beyond the SVG 2 sizing-property rule and allowed nested viewport dimensions to be changed by stylesheets.
- **Implementation:** added `svgElementHasSVGViewportAncestor`, considering ancestor `svg` and `symbol` viewport elements; CSS width/height now apply to an `svg` only when it has no SVG viewport ancestor. XML geometry attribute resolution remains unchanged.
- **Regression coverage:** added `TestNestedSVGViewportIgnoresCSSWidthAndHeight` to the existing `use_test.go` module group. It compares a nested viewport with stylesheet width/height declarations against the same XML-only viewport and checks the right viewport edge.
- **Commits:** implementation `e1a2667feb808e37acf2eb89cb6906010a910ad4`; regression `715f08fbdf5791e2a5a25dccfee6032221985675`.
- **Validation:** Go tests not executed in the GitHub editing workflow; no pass claimed. CI ignored. Focused command for local verification: `go test -run '^TestNestedSVGViewportIgnoresCSSWidthAndHeight$' -count=1 -timeout=60s -v .`, followed by the nested viewport and use geometry test group.
- **Status:** implementation and regression test committed; local runtime validation pending.
- **Progress:** normative audit 100%; implementation 100%; regression authored 100%; focused Go validation 0%; broader compatibility validation 0%.


## DEV-750 — Isolate Gradient template style scopes and symbol viewport sizing (2026-12-24)

- **Reported regressions:** `TestNestedUseInstancesRecomputeGradientStopsAtNearestHost` painted the outer Use host's red instead of the nearer nested host's blue; `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` resolved an external definition's `var()` from the Use host instead of its local fallback; `TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions` showed stylesheet width/height affecting a symbol's XML viewport dimensions.
- **Gradient root cause:** `svgStyleForUseInstanceNode` deliberately retained an external resource's original DOM-inherited style, but then copied the consuming Use instance's custom-property fallback scopes onto that external resource. That allowed external Gradient definitions to read variables from unrelated Use hosts. It also meant the template's precomputed stop values could be evaluated in the wrong host context before a derived Gradient rebound its inherited stops.
- **Gradient correction:** external resources now retain their original DOM-inherited style without importing the consuming instance's custom-property fallback scopes. Inherited template stops continue to be rebound through the derived Gradient's `{host,targetRoot}` scope, so the nearest derived Gradient host can supply its own inherited style and variables.
- **Symbol sizing correction:** a symbol promoted to an SVG viewport by `<use>` is explicitly kept outside CSS width/height applicability. Its source symbol's XML dimensions remain the sizing attributes, while the referencing `<use>` dimensions still override them when present.
- **Files changed:** `gradient.go` and `engine.go`; regressions remain grouped in existing `use_test.go` (no new test file).
- **Commits:** symbol viewport sizing `c4f051cc885e55ccf5526af12923ed027c7e65e9`; external Gradient style isolation `d036f3b9f9829dc77637afbceaa06193954ea686`.
- **Validation:** Go tests have not been executed in this editing environment. The three reported cases must be rerun on the updated `main` before marking fixed; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** code corrections committed; runtime verification pending.
- **Progress:** source triage 100%; external-resource scope correction 100%; symbol sizing guard 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-751 — Correct nested Use host scope boundaries (2026-12-24)

- **Observed failures:** nested instance Gradient stops select the outer Use host's red custom property instead of the nearer nested host's blue; external Gradient variable fallback is contaminated by the same instance-scope path; symbol viewport CSS sizing regression remains under investigation.
- **Root cause identified:** Use instances are shallow clones. Their child nodes retain parent pointers into the original referenced subtree. The nested-Use custom-property scope incorrectly used the enclosing clone (`instanceRoot`) as `hostBoundary`. Since the nested host and its declarations are not descendants of that detached clone, the boundary check rejected the nested host's own declarations and allowed the outer scope to win.
- **Correction:** use the enclosing scope's original `targetRoot` as the reachable ancestor boundary. This lets the nested host and its original-subtree ancestors participate, while stopping lookup at the referenced source root and preventing leakage into document-level `defs` ancestors.
- **Symbol viewport path:** verified both symbol-to-SVG clone construction paths now carry `useInstanceStyleRoot`; the analytical bounds path and raster path therefore apply the same CSS geometry-property exclusion to promoted symbol viewports.
- **Files changed:** `engine.go`. Existing three reported regression tests remain in `use_test.go`.
- **Commit:** `abcc11115dc48d6832ddd2e92c80dc29304b7cce`.
- **Validation:** tests not executed by the remote editing workflow; the reported three tests must be rerun. No pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** nested scope-boundary correction committed; external Gradient fallback and symbol viewport runtime outcomes remain unverified pending the focused run.
- **Progress:** root-cause isolation for nested-host scope 100%; code correction 100%; external Gradient validation 0%; symbol sizing validation 0%; focused Go validation 0%.


## DEV-752 — Enforce XML-only dimensions for symbol instance viewports (2026-12-24)

- **Follow-up hardening:** although both symbol promotion paths carry the `useInstanceStyleRoot` marker and the generic CSS geometry applicability table rejects CSS sizing on that instance, viewport dimension resolution is now independently guarded as well.
- **Implementation:** `nestedSVGViewportProperty` returns only the promoted symbol instance's XML `width`/`height` attributes (or values explicitly copied from the referencing `<use>`) and validates them as presentation-attribute lengths. Stylesheet declarations matching the source symbol's ID/class cannot resize the instance viewport through this resolver.
- **Commit:** `4b3e7b29f4905e204b6319a87039dffa82974ff0`.
- **Validation:** focused Go tests remain unexecuted here. This is a defense-in-depth correction, not a claimed test pass.
- **Status:** viewport resolver guard committed; runtime confirmation pending.


## DEV-753 — Stop Use-host custom-property lookup at external resource boundaries (2026-12-24)

- **Observed regression:** `TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition` still produced the consuming Use host's red value instead of the external Gradient stop's `var()` fallback (lime).
- **Root cause:** `resolveCSSCustomPropertiesWithFallbacks` correctly detected that a node outside the active referenced subtree had no local instance boundary, but then unconditionally searched every inherited Use-host scope. This contradicted the resource's original DOM style environment and allowed the referencing element's custom properties to leak into an external paint server.
- **Correction:** compute whether the value's node belongs to the active instance subtree. Only nodes within that subtree may search inherited Use-host scopes. Nodes outside it continue to resolve against their own DOM ancestors and their own `var()` fallback, without consulting the consuming Use host. Template-stop rebinding remains supported because its explicit `{host,targetRoot}` scope makes the template stop part of the active template boundary.
- **Files changed:** `gradient.go`; existing regression remains grouped in `use_test.go`.
- **Commit:** `f0bcd22b970dedf9310dc519940b4e7cc40b1e3f`.
- **Validation:** no Go execution in the remote editing workflow; this is a source-level correction only. CI ignored and no pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** external-resource scope isolation committed; runtime validation pending.
- **Progress:** root-cause isolation 100%; implementation 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-754 — Verify nested Use variable fallback ordering (2026-12-24)

- **Coverage added:** extended the existing nested-Use Gradient regression in `use_test.go` with a second rendering case. The nearer nested `<use>` intentionally omits the custom property; the enclosing `<use>` defines it as red, while the inner host has an unrelated blue `currentColor`. The expected pixel is enclosing-host red.
- **Purpose:** complement the nearest-host-wins case (inner blue) with the next-nearest-scope fallback case (outer red), ensuring the nested boundary change does not merely suppress the outer scope.
- **Maintenance:** removed contradictory comments that described shallow-cloned instance roots as ancestors of original descendant nodes; documented the actual parent-pointer and boundary relationship in `engine.go`. Clarified external Gradient style isolation in `gradient.go`.
- **Files changed:** `use_test.go`, `engine.go`, `gradient.go`.
- **Commits:** `edf63f4adaedadb3fbd26b074e31d84d54bf88ff`, `0b39f7f093ddba5f16950c02f673bbb23acc56c4`, `ebfaab0b040b4493bf08366770982b7578945a52`.
- **Validation:** source edits committed; Go tests have not been executed in this remote editing workflow. CI ignored; no test pass claimed.
- **Focused verification:** `go test -run '^(TestNestedUseInstancesRecomputeGradientStopsAtNearestHost|TestUseHostStyleDoesNotLeakIntoExternalGradientDefinition|TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions)$' -count=1 -timeout=60s -v .`
- **Status:** additional fallback-order regression coverage committed; runtime validation pending.
- **Progress:** nested scope code review 100%; outer-fallback test authored 100%; focused Go validation 0%; broad suite validation 0%.


## DEV-755 — Correct symbol instance bounds, context-paint viewport frame, and cyclic var() fallback (2026-12-24)

- **Reported regressions:** symbol bounds incorrectly expanded to the complete `<use>` viewport; a Pattern supplied as `context-fill` in a non-uniformly scaled symbol was sampled in the wrong coordinate frame; a cyclic custom property failed to use the consuming `var()` fallback.
- **Symbol bounds correction:** the optional viewport-rectangle contribution in `nodeGeometryBoundsForUseInstance` is retained for directly referenced SVG viewport elements, but excluded for promoted Symbol instances. A symbol's `<use>` bounding box describes its painted descendant geometry; the viewport clips that geometry but does not independently enlarge its geometric bounds.
- **Context paint correction:** compose the promoted symbol/referenced-SVG viewBox viewport mapping into `contextFrameTransform`, in the same order as the instance geometry mapping. The computed context bounds and the paint server now share the symbol user-space-to-parent-space transform. The separate `contextUserTransform` remains the use-host user coordinate frame.
- **Custom property correction:** when a winning custom property's own `var()` expansion is cyclic/invalid, the referenced custom property is guaranteed-invalid at computed-value time. The consuming `var()` now uses its explicit fallback rather than returning invalid immediately.
- **Files changed:** `engine.go`, `gradient.go`. Existing focused tests already cover the three reported cases; no new test file was created.
- **Validation:** source-level corrections committed; no Go execution in the remote editing workflow. No pass is claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** three source corrections committed; focused runtime validation pending.
- **Progress:** symbol bounds fix 100%; context paint frame correction 100%; cyclic fallback correction 100%; focused Go validation 0%; broad suite validation 0%.

## DEV-756 — Separate Symbol user-space bounds from instance viewport; restore context-paint frame; detect custom-property cycles (2026-12-24)

- **Symbol geometry:** measure the referenced `<symbol>` subtree in its own viewBox user coordinate system, then apply the instance's preserveAspectRatio viewport mapping exactly once before `<use>` placement. This avoids treating the promoted SVG viewport rectangle as painted geometry and avoids measuring an already-mapped subtree as if it were source user space.
- **Context paint:** removed the previous DEV-755 viewport transform from `contextFrameTransform`. A context-fill supplied on `<use>` is anchored in the `<use>` host's user coordinate system; adding the referenced symbol's viewBox mapping incorrectly rescales/repositions a userSpaceOnUse Pattern. The target geometry and paint server coordinate frames remain separate.
- **Custom property cycles:** added an explicit per-resolution stack keyed by declaration node and custom-property name. A repeated key is a CSS custom-property cycle and becomes guaranteed-invalid immediately, allowing the consuming `var()` fallback to run. The stack is scoped to one property substitution and unwound on return.
- **Files changed:** `engine.go`, `gradient.go`; tests remain grouped in `use_test.go`.
- **Validation:** source corrections committed; Go tests have not been executed in the remote editing workflow. No test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback)$' -count=1 -timeout=60s -v .`
- **Status:** targeted source paths corrected; runtime validation pending.
- **Progress:** symbol source-space measurement 100%; context paint frame correction 100%; cycle detection 100%; focused validation 0%; broad suite validation 0%.

## DEV-757 — Reuse declaration-graph cycle analysis during scoped var() substitution (2026-12-24)

- **CSS variable resolution:** `resolveCSSCustomPropertiesWithFallbackStack` now consults the existing `cssCustomPropertyHasDependencyCycle` analysis against the winning declaration before expanding a custom property. This makes scoped `var()` substitution share the renderer's declaration-graph cycle semantics instead of relying only on the local expansion stack. A cyclic winning value becomes invalid at computed-value time and the consuming `var()` fallback is eligible.
- **Defensive guard:** retain the per-resolution declaration/name stack for recursive substitution and depth protection.
- **Files changed:** `gradient.go`; existing nested Use coverage remains in `use_test.go`.
- **Validation:** not run in the remote GitHub editing environment. No Go test pass claimed; CI results remain ignored.
- **Focused verification:** `go test -run '^(TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** declaration-graph integration committed; runtime verification pending.
- **Progress:** resolver integration 100%; focused validation 0%; broad suite validation 0%.

## DEV-758 — Map context-paint user-space sampling through referenced viewports (2026-12-24)

- **Context Paint Pattern sampling:** preserve the `<use>` host transform, then compose the referenced `<symbol>` / nested `<svg>` viewport and viewBox mapping into `contextUserTransform`. Contextual `userSpaceOnUse` Gradients and Patterns use this matrix as their sampling CTM; without it, a Pattern declared on `<use>` is sampled in the outer viewport's units instead of the referenced instance's viewBox user units.
- **Coordinate-frame separation:** keep `contextFrameTransform` for the full referenced geometry/object-bounding-box frame, while `contextUserTransform` receives host placement plus the referenced viewport mapping. Pattern-tile raster CTM remains separate.
- **Files changed:** `engine.go`; tests remain grouped in `use_test.go`.
- **Validation:** not run in the remote GitHub editing workflow. This is a source-level correction only; no test pass claimed and CI is ignored.
- **Focused verification:** `go test -run '^(TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestNestedUseCustomPropertyScopeAndVarFallback|TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade)$' -count=1 -timeout=60s -v .`
- **Status:** viewport sampling mapping committed; runtime verification pending.
- **Progress:** viewport CTM propagation 100%; focused validation 0%; broad suite validation 0%.

## DEV-759 — Align nested SVG and Symbol viewport transform order (2026-12-24)

- **Nested SVG raster CTM:** compose the element transform outside viewport placement/viewBox mapping (`parent × elementTransform × viewportTransform`). The previous order disagreed with analytical bounds traversal and diverged for rotation/skew combined with non-uniform viewBox scaling.
- **Symbol `<use>` geometry:** compose use placement, referenced root transform, then Symbol viewport mapping, matching raster traversal.
- **Context paint frames:** include the referenced root transform and viewport mapping in captured frame/user-space CTMs so Context Paint sampling follows the rendered instance.
- **Files changed:** `engine.go`; regression cases remain grouped in `use_test.go`.
- **Validation:** not run in remote editing workflow; no Go test pass claimed; CI ignored.
- **Focused verification:** `go test -run '^(TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects|TestNonCommutingAffineUseMatchesDirectNestedSVGEffects|TestUseSymbolContextPaintBoundsResolvePercentageGeometryInViewport|TestUseSymbolViewportGeometryMatchesNonUniformInstanceScale)$' -count=1 -timeout=60s -v .`
- **Status:** transform-order correction committed; runtime verification pending.
- **Progress:** transform-order alignment 100%; focused validation 0%; broad suite validation 0%.## DEV-760 — Isolate nested `<use>` Symbol viewport sizing (2026-12-24)

- **Reported case:** `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`. An outer `<use>` references an inner `<use>`; the inner `<use>` references a Symbol with its own `3×2` instance viewport. The outer host's `8×6` dimensions must not resize the inner Symbol viewport because the outer reference target is a `<use>`, not a `symbol` or `svg` viewport root.
- **Source audit:** the raster path applies `use` width/height overrides only when the direct target is `symbol` or `svg`; the recursive inner `<use>` then resolves its own dimensions. The analytical path separately recurses through `nodeGeometryBoundsForUseInstance`. No production transform or viewport change is justified until these paths are compared using fresh diagnostics.
- **Regression improvement:** extended the existing test in `use_test.go` to assert analytical bounds `[6,3]-[9,5]` independently of raster pixels and to include actual NRGBA values for failed inside/outside samples. No new test file.
- **Commit:** `790d90db69bcbdf86a1752884e3fb72420fb305d`.
- **Validation:** Go tests not executed in the remote GitHub editing workflow; no pass is claimed. CI ignored.
- **Focused verification:** `go test -run '^TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions$' -count=1 -timeout=60s -v .`, followed by `go test -run '^(TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions|TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport|TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder|TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects)$' -count=1 -timeout=60s -v .`.
- **Status:** diagnostic and analytical regression authored; production root cause remains open pending fresh focused output.
- **Progress:** source audit 100%; bounds regression 100%; pixel diagnostics 100%; production correction 0%; focused Go validation 0%; adjacent Use validation 0%.## DEV-761 — Nested `<use>` raster-footprint diagnostics (2026-12-24)

- **Input evidence:** user reported 1,684 failing tests in the broad run; the three retained failures are `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`, `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport`, and `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`.
- **Version check:** the reported failure strings do not include the NRGBA details already present in the previous `use_test.go` revision. Treat that run as a pre-diagnostic checkout/result; do not infer exact painted coordinates from it.
- **Change:** existing tests now scan the rendered image and log the full bounding rectangle of lime/blue/red painted pixels. No new test files; no production code changed pending this evidence.
- **Commit:** `97b61538737e5e25d0e5c31ab675454a01df57a3`.
- **Validation:** not run in this remote editing workflow; CI ignored. The 1,684 broad-suite failures remain user-reported, not independently reproduced.
- **Next acceptance:** run the three focused tests against the latest `main` HEAD and include `-v` so the painted bounds are visible. Then compare those footprints with the analytical bounds and only patch the diverging stage (viewport sizing, matrix composition, or referenced-node context).
- **Status:** diagnostic instrumentation committed; root cause and production correction open.
- **Progress:** failure classification 100%; source-version discrepancy identified 100%; raster-footprint diagnostics 100%; root-cause isolation 0%; production correction 0%; focused verification 0%.

## DEV-762 — Correct nested-use lime assertion and expose pixel values (2026-12-24)

- **Evidence:** latest user output reports the expected lime pixel `[6,3]` as `color.NRGBA{R:0,G:255,B:0,A:255}`. The test predicate incorrectly required both `G > 220` and `R > 220`, which rejects actual lime green. This is a test-oracle defect, not a renderer failure for that pixel.
- **Change:** corrected the lime predicate to require `R < 40`, and added NRGBA values to the remaining percentage/transform assertion failures. Kept all tests in `use_test.go`.
- **Commit:** `5f1a41ce752bc6edf33601b1c951336ae88383b3`.
- **Validation:** not run here; no claim of test success. CI ignored.
- **Next:** run the three focused tests on latest `main`. The lime case should now progress to its outside-viewport assertions; blue and red output will reveal actual pixel values. Only then decide whether a production rendering fix is required.
- **Status:** lime oracle corrected 100%; percentage and transform diagnosis pending; production code correction pending.
- **Progress:** user evidence analyzed 100%; lime predicate correction 100%; remaining raster root cause 0%; focused verification 0%.

## DEV-763 — Nested-use analytical bounds oracles (2026-12-24)

- Added independent analytical geometry expectations to the existing percentage-sized and transformed nested-use tests.
- Expected percentage case bounds: [6,3.6]-[14,8.4]. Expected transformed case bounds: [7,3]-[9,5].
- Purpose: distinguish errors in geometry/transform composition from errors introduced later by viewport clipping or rasterization. The outer use references an inner use, so its width/height do not override the inner Symbol viewport.
- Commit: 8838d5340d600202986abf8d42a4e43669772009.
- Validation: not run in this remote editing workflow; no test pass claimed. CI ignored.
- Next acceptance: run the three nested-use tests with -v on current main; compare analytical bounds and logged raster footprints before modifying production code.
- Status: analytical assertions authored; focused validation pending.
- Progress: percentage geometry oracle 100%; transform geometry oracle 100%; production correction 0%; focused validation 0%.


## DEV-764 — Nested-use pixel sampling and transform diagnostics (2026-12-24)

- Percentage viewport test: updated pixel-center samples to match continuous bounds [6,3.6]-[14,8.4] and observed raster footprint (6,4)-(14,8). y=3 is outside and y=7 is inside; this was a test-oracle error, not a renderer defect.
- Lime scan now reads RGBAAt directly because the supplied output combined a false scan result with opaque lime at the same sample coordinates, which cannot occur with the current predicate. This also checks whether the reported run used the latest source.
- Transform test now logs the outer and inner use transform matrices. Raster footprint (6,3)-(8,5) differs from analytical bounds [7,3]-[9,5]; root cause remains open pending the new matrix trace.
- Commit: 3970362aa696147c69b459bf0e9a5a7aa76da137.
- Validation: not run remotely; no pass claimed. CI ignored.
- Next acceptance: run the three focused tests and inspect transform matrices; then fix the exact matrix composition path if the mismatch reproduces.
- Progress: percentage pixel oracle corrected 100%; lime scan made deterministic 100%; transform diagnosis instrumentation 100%; production correction 0%; focused validation pending.


## DEV-765 — Nested-use affine fixture corrections (2026-12-24)

The latest user run exposed edge-sampling errors in the new regression fixtures rather than enough evidence for a production renderer patch:

- For `translate(1 0)` on the outer use, `translate(8 2)` placement, and inner `rotate(90)`, the resulting symbol footprint is [6,8]×[3,5]. Updated expected geometry and sample points accordingly.
- Rotate/skew percentage fixture samples moved away from fractional antialiased edges; edge alpha values such as 0x50/0x63 are not evidence of incorrect fill opacity or leakage.
- Nested percentage symbol viewport is 8×4.8. y=7 is inside and y=8 touches the antialiased lower edge; outside sampling now uses y=9.
- No production code changed. Commits: 86b0875f7cac23f89a67c4bea8ea518d25cc2506; b32fc3677162e3742a07b5a1764ddf4cf96c927d.
- Validation pending on user's local Go toolchain; no pass claimed. CI ignored.


## DEV-766 — Resolve percentage geometry without adding viewBox origin (2026-12-24)

- **Failure:** `TestUsePercentagePositionComposesWithNestedSVGTransform` paints no red pixels at the expected nested-viewport coordinates.
- **Root cause:** `svgViewportCoordinate` converted percentages against the active viewport and then added the active viewBox minX/minY. The viewBox origin is already represented by the viewport mapping matrix; adding it to geometry coordinates double-counts the translation.
- **Change:** Removed the origin addition from the shared percentage-coordinate resolver. This applies consistently to geometry properties routed through the helper, including `<use>` x/y and shape/image coordinates.
- **Commit:** `ad7db1d0ea1c92a52b87a24c396860c30cfc22cf`.
- **Validation:** No Go tests executed in the remote GitHub editing workflow; no pass claimed; CI ignored.
- **Next acceptance:** focused nested-SVG percentage-use test, then non-zero-viewBox percentage geometry and Use/viewport regression groups.
- **Status:** production fix committed; local focused verification pending.

