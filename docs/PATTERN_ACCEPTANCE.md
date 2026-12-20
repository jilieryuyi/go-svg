# Pattern Paint Server Acceptance Matrix

This document is a test-coverage and review checklist for Phase 1 of `docs/ROADMAP.md`. A checked item means the source tree contains focused regression coverage for the behavior; it does **not** claim that the full SVG specification is implemented or that the tests have been executed in the current environment.

## Coverage matrix

| Area | Current evidence | Status |
|---|---|---|
| Tile coordinate systems | `userSpaceOnUse`, `objectBoundingBox`, both mixed tile/content unit combinations | Regression coverage present |
| Tile geometry | x/y/width/height, non-positive dimensions, non-square and tall/wide targets, tile clipping | Regression coverage present |
| Content mapping | target object bounds, offset raster origins, non-uniform transforms, rotation and skew | Regression coverage present |
| Pattern transforms | translation, both axes, rotation, non-uniform scale, affine matrix, shear, negative coordinates, half-open tile edges, multi-level `href` inheritance and nearest-definition overrides | Regression coverage present |
| ViewBox mapping | viewBox transforms, preserveAspectRatio none/meet/slice, horizontal and vertical alignment positions, dedicated left/right/top/bottom Pattern tile-edge clipping (`TestPatternViewBoxSliceClipsAtLeftTileEdge`, `TestPatternViewBoxRightAlignedSliceClipsAtTileEdge`, `TestPatternViewBoxSliceClipsAtTopTileEdge`, `TestPatternViewBoxVerticalSliceClipsAtTileEdge`), malformed values and overflow | Regression coverage present; execution pending |
| Viewport percentages | root and nested viewports, non-zero viewBox origins, transformed nested viewport, boundary and overflow values | Regression coverage present |
| href inheritance | href/xlink precedence (XLink fallback only when unprefixed href is absent), empty/whitespace href precedence, SVG 2 template-attribute allowlist (excluding template presentation/style attributes), multi-level shadow-content inheritance from the leaf Pattern host (including currentColor and explicit child overrides), attribute overrides (including multi-level `patternUnits` / `patternContentUnits` overrides), multilevel chains, descriptive-only children, cycles, invalid references and depth limits (invalid optional templates stop inheritance without discarding local drawable content) | Regression coverage present |
| Paint composition | fill/stroke and currentColor inheritance from Pattern element and definition ancestors into tile children (without inheriting from the referencing target or ancestor group opacity), Pattern opacity, nested Pattern, gradients in Pattern content | Regression coverage present |
| Filter / Mask / ClipPath | individual combinations and a single target combining Pattern + Filter + alpha Mask + ClipPath | Regression coverage present |
| Contextual tile cache | cache key isolation by bounds and affine transform, immutable reuse, render lifetime and close | Regression coverage present |
| Failure and budget recovery | contextual cache-builder panic unwinding (regression tested), deferred cleanup for shared tile rendering and previously built tiles if a later build panics, nested Mask/ClipPath failures, temporary pixel budget exhaustion, retry and release; nested contextual sampling rejection for unsupported tile/content units, non-positive dimensions, malformed viewport percentages, and non-invertible transforms with same-context repair/retry | Regression coverage present |
| Adversarial numeric input | malformed coordinates, non-finite and overflowing matrices/bounds, empty raster bounds | Regression coverage present |

## Acceptance gates still required

These gates are deliberately separate from the regression-coverage inventory:

- [ ] Execute `go test ./...` in a working Go environment and resolve every failure.
- [ ] Execute `go vet ./...` and resolve or document findings.
- [ ] Review the implementation against the exact SVG 1.1 / SVG 2 clauses the project intends to support; record intentional unsupported behavior rather than implying full conformance.
- [ ] Add external reference-renderer comparisons for representative Pattern fixtures, especially mixed coordinate modes, viewBox/preserveAspectRatio, nested viewports, and transformed targets.
- [ ] Confirm resource limits and cache behavior under repeated renders and large but valid inputs; include race testing if the package's supported usage permits concurrent renders.
- [ ] Keep the CI release gate active; verify the current exact-main-head Actions run recorded in the latest acceptance checkpoint; historical run #17234 is not the current gate.

## Known scope boundaries

- The matrix records tested behavior, not universal SVG conformance.
- Unsupported or partially implemented SVG features must continue to fail safely and must not be silently represented as supported.
- GitHub Actions is an active validation gate. the exact-main-head run #18265 for `a018ec36ff1a06b4fc027685d6319715d52f33a8` is pending with no jobs assigned; queued or no-job status is not a passing result.
- Local Go test and vet execution have not been performed as part of the remote-only GitHub editing workflow.

## Phase exit decision

**Phase 1 status: implementation and regression inventory substantially complete; acceptance is pending the gates above.**

Do not start broad Pattern feature expansion solely to increase test count. Fix concrete defects found by local execution, specification review, or reference-renderer comparison. In parallel, the next planned feature phase is Text layout and font abstraction, as outlined in `docs/ROADMAP.md`.


## Next execution slice (2026-12-14)

The regression inventory is broad enough that adding more similar href or pixel fixtures without new evidence has diminishing value. The next work is acceptance-oriented:

1. Run the complete local Go suite and static analysis in a working Go environment; classify failures as product defects, environment failures, or existing unrelated failures. The current remote-only editing path cannot execute these commands, so their status remains **not run**.
2. Perform a clause-by-clause review of the implemented Pattern subset against SVG 2 paint-server and paint-server inheritance requirements. Record each supported rule, intentional deviation, and corresponding test path here; do not infer conformance from test names.
3. Create a small deterministic fixture corpus for mixed coordinate modes, nested viewport percentages, viewBox/preserveAspectRatio, href templating, and Filter/Mask/ClipPath composition. Render the exact same fixtures with an independent reference renderer and record pixel/geometry differences, renderer/version, and any justified tolerance.
4. Exercise repeated renders and cache/resource cleanup; add race coverage only after confirming the package's concurrency contract.
5. Fix only concrete defects revealed by these checks. Keep GitHub Actions enabled and monitor the queued run; do not weaken workflow definitions or report queued/skipped checks as passing.

### Exit decision

Phase 1 remains **open**. Regression coverage is present for the listed areas, but test execution, specification review, and external-renderer comparison are still evidence gaps. The earlier CLI package-loading defect was corrected in `cmd/svg2image/main.go`; run #17234 is historical and does not validate the current main head. Phase 2 text production work remains gated; the existing Text Layout plan is the next feature design, not permission to bypass Pattern acceptance.


## SVG 2 specification review — first pass (2026-12-14)

Reference: [W3C SVG 2, Paint Servers](https://www.w3.org/TR/SVG2/pservers.html), especially §§14.1, 14.1.1, 14.3.1 and 14.3.2. This is a source-level review, not a conformance certification or a substitute for executed render comparisons.

| Normative behavior | Source-level implementation evidence | Review result / remaining boundary |
|---|---|---|
| `patternUnits` initial value is `objectBoundingBox`; `patternContentUnits` initial value is `userSpaceOnUse` | `buildPatternTile` defaults and `contentTransformForTarget` / `contentTransformForTile` in `pattern.go`; `pattern_mixed_coordinate_modes_test.go`, `pattern_href_multilevel_coordinate_units_test.go` | Defaults and both coordinate systems are represented. Test execution and reference-renderer comparison remain outstanding. |
| `patternContentUnits` has no effect when `viewBox` is specified | `buildPatternTile` sets `hasViewBox`; the viewBox mapping is selected for tile content | Source path applies viewBox mapping instead of content-unit mapping. `TestPatternViewBoxOverridesPatternContentUnits` in `pattern_test.go` directly exercises a non-default `objectBoundingBox` content-unit value alongside a viewBox. |
| User-space tile percentages are relative to the active SVG viewport; object-bounding-box percentages are relative to the target box | `parsePatternCoordinateInViewport`, dynamic viewport resolution in `sampleWithBounds`; `pattern_nested_viewport_test.go`, `pattern_nested_viewport_xy_percent_test.go`, `pattern_multiple_nested_viewport_cache_test.go` | Root/nested viewport context is represented and regression fixtures exist. Execution and cross-renderer checks remain outstanding. |
| `patternTransform` is post-multiplied after the implicit object-bounding-box-to-user-space mapping | `sampleWithBounds` composes target mapping and `p.transform`; `pattern_transform` coverage is recorded in the roadmap and Pattern tests | Matrix order is explicit in source. Validate against an independent renderer, especially combined non-uniform object-box scaling and skew/rotation. |
| Pattern template `href` targets a different Pattern; only the enumerated geometry/content-coordinate attributes are copied | `resolvePatternDefinition`; `pattern_href_geometry_test.go`, `pattern_href_precedence_test.go`, `pattern_href_invalid_reference_test.go`, `pattern_href_multilevel_attribute_overrides_test.go` | Local-only references are intentionally supported. External-resource references are rejected; this is a documented security/scope limitation, not full SVG 2 template support. |
| Template child content is cloned when the current Pattern has no children other than descriptive elements | `hasPatternContentChildren` and `resolvePatternDefinition`; `pattern_href_descriptive_children_inheritance_test.go` | Descriptive-only versus drawable-child replacement has focused pixel coverage. Shadow-tree style behavior has additional multi-level tests. |
| Properties inherit into a paint server from its ancestors, not from the referencing painted element | `buildPatterns` captures definition ancestor style; `patternContentBaseStyle`; `pattern_href_style_inheritance_test.go` | The implemented fill/currentColor inheritance boundary is tested. Broader CSS cascade and inherited-property coverage is not implied. |
| Pattern tiles are clipped to the tile rectangle by the SVG user-agent default `overflow:hidden` | Bounded tile raster surfaces in `buildPatternTile`; transparent-gap and tile-edge tests including `pattern_mixed_coordinate_modes_test.go` | The default hidden-overflow behavior is represented by bounded rasterization. `overflow:visible` is not implemented; SVG 2 currently describes its rendering behavior as undefined. |
| Paint servers are not directly rendered, but remain referenceable even when hidden by `display:none` | Pattern indexing in `buildPatterns` walks definitions independently of ordinary visible-node rendering | `TestPatternDefinitionUnderDisplayNoneAncestorRemainsReferenceable` in `pattern_test.go` now checks a referenced Pattern beneath a `display:none` ancestor. |

### Concrete compatibility gaps identified by source review

1. **CSS transform cascade:** SVG 2 defines `patternTransform` as a presentation attribute for the CSS `transform` property. `buildPatternTile` currently reads `node.attrs["patternTransform"]` directly and does not resolve `transform` from the inline `style` declaration. The renderer also does not currently provide a general CSS transform cascade. Do not patch this as a Pattern-only alias without defining transform-origin / transform-box and shared SVG transform behavior. Track this as a cross-renderer CSS transform feature gap.
2. **External template references:** `resolvePatternDefinition` intentionally accepts only local fragment references. SVG 2's general paint-server templating model can cover external resources; supporting them would require a separate resource-loading and security design. Keep fail-closed behavior.
3. **CSS cascade scope:** the current style parser supports a bounded set of inline presentation properties; this review does not establish stylesheet selector, inheritance, or full computed-style conformance.
4. **Overflow visible:** the implementation clips content to tile bounds. This matches the default hidden behavior but does not expose overflow; the SVG 2 text currently describes visible overflow as undefined, so this is a scope note rather than a required conformance fix.
5. **Validation evidence:** no source inspection can substitute for running Go tests, vet, race checks, or pixel comparisons against a named/versioned independent renderer. Those gates remain open.

### Next defect-driven implementation slice

Before starting Text Layout, prioritize the missing explicit regression for `viewBox` overriding `patternContentUnits`, the hidden-definition referenceability case if it is intended to be supported, and a documented cross-feature design for CSS `transform`. Implement CSS transforms only after the renderer has a coherent shared cascade/transform model; otherwise keep the limitation explicit. Then execute the local test/vet gates and build the reference-renderer fixture corpus. Phase 1 remains open.


### First-pass review follow-up (2026-12-14)

- Confirmed that the existing `TestPatternViewBoxOverridesPatternContentUnits` already covers the viewBox/content-unit precedence rule; the review matrix now points to that concrete fixture rather than leaving it as a speculative test request.
- Added `TestPatternDefinitionUnderDisplayNoneAncestorRemainsReferenceable` to pin the SVG paint-server rule that a definition remains available for reference when an ancestor is `display:none`. The regression is committed; local execution is still pending.
- No production behavior was changed in this slice. The CSS transform cascade gap and external-template resource limitation remain explicit and are not papered over with a Pattern-only approximation.


### Execution environment check (2026-12-14)

- A Go 1.23.2 toolchain is present in the available shell.
- Attempted a shallow checkout of `main` to run the suite, but Git could not resolve `github.com` (`Could not resolve host: github.com`). The repository source was therefore unavailable in that shell; `go test ./...` and `go vet ./...` were **not run**.
- This is a checkout/network limitation, not a test result. No runner-allocation waiver has been authorized by the user. GitHub Actions pending/no-job/cancelled states remain unverified and do not satisfy the acceptance gate.


### CSS transform property precedence follow-up (2026-12-14)

SVG 2 styling §6.6 maps the `patternTransform` presentation attribute to the CSS `transform` property on `<pattern>` and specifies that presentation attributes participate in the cascade. The renderer now checks the inline `style` declaration for `transform` before using the `patternTransform` attribute. `transform:none` resets the Pattern transform to identity; supported inline 2D CSS transforms are parsed with CSS `px` translations and `deg`/`rad`/`grad`/`turn` angles. `TestPatternCSSInlineTransformNoneOverridesPatternTransform`, `TestPatternCSSInlineTransformOverridesPresentationAttribute`, and `TestParseCSSPatternTransformSupports2DUnits` pin precedence and unit handling.

**Scope remains deliberately partial:** the Pattern-specific CSS parser currently supports a bounded 2D subset: `matrix`, `translate`/`translateX`/`translateY` with `px` (or unitless zero), `scale`/`scaleX`/`scaleY`, `rotate`, and `skew`/`skewX`/`skewY` with explicit `deg`/`rad`/`grad`/`turn` angles (or zero). It rejects percentages, font-relative lengths, 3D functions, `transform-origin`, `transform-box`, external stylesheets, and full computed-style cascade/inheritance. Parser complexity is bounded by the shared transform-function limit. This is not complete CSS Transforms conformance.


### Bounded CSS 2D transform parser (2026-12-14)

- Inline Pattern `style="transform:…"` now uses a dedicated CSS 2D parser rather than passing CSS values to the SVG attribute parser. Supported functions are `matrix`, `translate`/`translateX`/`translateY`, `scale`/`scaleX`/`scaleY`, `rotate`, and `skew`/`skewX`/`skewY`.
- Translation lengths accept `px` and unitless zero only; angle and length unit suffixes and transform function names are matched case-insensitively. Angles accept `deg`, `rad`, `grad`, `turn`, and unitless zero only. Percentages, `em`/`rem`, 3D transforms, and reference-box-dependent behavior are rejected explicitly. CSS `matrix()` comma-separated arguments are covered.
- Added parser coverage for CSS units, transform-list composition, unsupported units, and malformed/over-budget inputs; Pattern pixel coverage checks inline CSS precedence over the presentation attribute.
- These source/test additions have not been run locally; they must pass `go test ./...` and `go vet ./...` before acceptance.

- Additional parser regressions cover mixed-case function/unit spelling and CSS `matrix()` arguments. These tests are committed but remain unexecuted pending a working local checkout.

- CSS `skew(ax, ay)` is converted directly to its 2D shear matrix (rather than multiplying independent X/Y shear matrices); a regression test checks the off-diagonal coefficients and axis translations.

- The CSS transform tokenizer also accepts form-feed as CSS whitespace, alongside spaces, tabs, line feeds, and carriage returns; a parser regression covers whitespace both within function arguments and between functions.

- CSS transform argument tokenization now rejects empty comma-separated arguments even when whitespace appears between commas; regression cases cover leading, trailing, doubled, and whitespace-separated empty arguments. A direct matrix assertion also pins transform-list multiplication order (`translate(...) scale(...)`).

- CSS transform function arguments now follow the comma-separated grammar: empty arguments and whitespace-only multi-argument lists are rejected rather than silently normalized. Tests cover `translate`, `matrix`, and `skew` malformed separators, plus an explicit transform-list matrix-order assertion.

- Added end-to-end href-template coverage for the distinction between template attributes and inline CSS: a referenced Pattern's `style="transform: …"` is not copied to the referencing Pattern, while the referencing Pattern's own inline CSS transform overrides an inherited `patternTransform` presentation attribute. These pixel assertions are committed but remain pending execution.

- Added rendered-pixel integration cases for both the `patternTransform` presentation attribute and inline CSS `transform`, using the ordered list `translate(2, 0) scale(2)`. The assertions check the transformed tile origin, scaled content width, and repeat period, complementing parser-only matrix tests. These tests are committed but have not yet been executed locally.

- Added rendered-pixel integration coverage proving that `patternTransform` changes tile placement without being folded into the child-content mapping, both when `viewBox` establishes the content coordinate system and when `patternContentUnits="objectBoundingBox"` maps content against target bounds. The tests are committed but remain unexecuted pending an available Go test environment.

- Added a contextual-cache integration test that reuses one Pattern definition across different object bounds and target CTMs. It verifies target-bound-dependent objectBoundingBox content extents, distinct cache entries for exact CTM contexts, correct reuse when returning to prior contexts, and release of all cached temporary pixels. The test is committed but has not been executed.


### Repeated-render determinism follow-up (2026-12-14)

- Added `TestPatternRepeatedRendersRemainDeterministic` in `pattern_repeated_render_test.go`. The end-to-end fixture uses mixed `userSpaceOnUse` / `objectBoundingBox` coordinates, verifies painted tile content and transparent gaps, then renders the same document repeatedly and compares the complete pixel buffers with the first render.
- This checks that render-scoped contextual Pattern state does not leak across sequential public `Render` calls. The test is committed directly to `main`; local execution remains pending and is not reported as passing.


### Local validation retry (2026-12-14)

- Confirmed the available toolchain is Go 1.23.2.
- Retried `git clone --depth 1 https://github.com/jilieryuyi/go-svg.git` to obtain the current `main` source. The attempt again failed before checkout with DNS resolution error `Could not resolve host: github.com`.
- Consequently, `go test ./...` and `go vet ./...` could not be started. This is an environment/network limitation; neither command has a passing or failing result for the current commits.


### External comparison fixture corpus (2026-12-14)

- Added three standalone SVG inputs under `testdata/pattern-reference/`: mixed coordinate modes; viewBox with meet/slice alignment; and href inheritance combined with Pattern transforms, transformed targets, and stroke paint.
- Added `testdata/pattern-reference/README.md` defining the comparison protocol: renderer/version provenance, intrinsic-size renders, alpha and per-channel pixel metrics, tolerance justification, and explicit reporting of unsupported behavior.
- These are comparison inputs, not golden outputs. No independent renderer has been run and no pixel-equivalence claim is made. The fixture corpus therefore improves reproducibility but does not close the external-renderer acceptance gate.


- Added `TestPatternContextCacheBuilderPanicReleasesReservationAndAllowsRetry`: if contextual tile construction panics, the cache's deferred cleanup must release the temporary pixel reservation, publish no partial entry, preserve panic propagation, and allow a subsequent build for the same key. This adds regression coverage for an exceptional render exit path; execution remains pending in the unavailable local checkout.


### Concurrent render isolation follow-up (2026-12-14)

- Added `TestPatternConcurrentRendersRemainIsolatedAndDeterministic`. It renders a mixed-coordinate Pattern document once as a sequential baseline, then runs 12 concurrent workers with four renders each. Each worker uses a distinct output viewport size, and every complete pixel buffer is compared with its matching sequential baseline. This exercises independent render-scoped Pattern caches and temporary-surface budgets under concurrent public `Render` calls.
- The regression is committed directly to `main`. It has not yet been executed, and `go test -race ./...` remains an acceptance task rather than a claimed result.

- Added `cmd/pngdiff`, a standard-library PNG comparator with exact RGBA comparison by default, per-channel tolerance, dimension checks, alpha mismatch counts, maximum channel errors, bounded coordinate samples, JSON output, and distinct match/mismatch/input-error exit codes. Unit tests cover exact/transparent RGB differences, tolerance accounting, alpha differences, dimension mismatch, CLI exit codes, JSON result fields, text output, and invalid/non-PNG input diagnostics. The source and tests are committed; execution is still pending and no passing test result is claimed.

- Comparator correctness follow-up: `cmd/pngdiff` reads `image.NRGBA` and `image.NRGBA64` directly before generic color conversion, preserving RGB values under fully transparent pixels. A PNG encode/decode regression test covers this behavior.
- Sixteen-bit image handling: `cmd/pngdiff` scales `NRGBA64` channels to 8-bit using rounded full-range conversion instead of truncating the high byte. Unit coverage checks the conversion and a PNG encode/decode integration test checks the decoded pixel. The comparator test suite has not yet been executed in this environment.

### Independent renderer comparison harness (2026-12-14)

- Added `scripts/compare-pattern-reference.sh`. It builds the project renderer and `pngdiff`, renders the three committed Pattern fixtures with `rsvg-convert` and the project renderer at the declared intrinsic dimensions, and compares outputs with exact (zero-tolerance) RGBA comparison.
- The script preserves reference/candidate PNGs, per-fixture JSON reports, and a manifest containing the librsvg and Go toolchain versions. The output directory can be supplied as the first argument.
- This makes the comparison procedure reproducible, but does not close the external-renderer acceptance gate. The script has not been executed in this environment; no renderer version, pixel result, or pass is claimed.


### Pattern coordinate parser fuzz coverage (2026-12-14)

- Added `FuzzParsePatternCoordinateStrict` for the strict coordinate grammar and `FuzzParsePatternCoordinateInViewportFinite` for viewport-relative percentage resolution. Seed cases cover physical units, object-bounding-box percentages, malformed suffixes/exponents, non-finite spellings, overflow-scale values, and unknown unit modes.
- Both fuzz targets assert that every accepted result is finite; the strict parser target also verifies that unknown coordinate-unit modes are never accepted. Input lengths are bounded within the test to keep fuzzing focused on parser behavior.
- This is regression/fuzz coverage only. Run `go test .` for seed execution and `go test . -run=^$ -fuzz=FuzzParsePatternCoordinateStrict` / `FuzzParsePatternCoordinateInViewportFinite` when Go 1.27 is available. No execution result is claimed.


### Pattern href graph fuzz coverage (2026-12-14)

- Added `FuzzResolvePatternDefinitionTerminatesAndCleansVisiting`. It constructs bounded local Pattern-reference graphs from fuzz input, including self-cycles, multi-node cycles, chains, and converging/cross-linked graphs.
- The target verifies that resolution always returns a consistent success/result pair, that the recursion guard's visiting set is empty after both success and failure, and that repeating resolution with the same visiting map produces the same outcome. Input graph size is bounded by twice the configured SVG reference depth.
- This complements deterministic exact-depth and invalid-intermediate-reference tests. The fuzz target is committed but not executed here; run `go test .` for seed execution and `go test . -run=^$ -fuzz=FuzzResolvePatternDefinitionTerminatesAndCleansVisiting` with Go 1.27. It does not close the Pattern acceptance gate.


### Pattern viewBox separator validation (2026-12-14)

- Hardened the Pattern `viewBox` number-list parser to reject empty comma-separated components before whitespace normalization. Previously, normalization through `strings.Fields` could silently accept malformed leading, trailing, doubled, or whitespace-separated repeated commas.
- Added regression cases for malformed separators and valid comma-wsp forms (including mixed whitespace). Numeric overflow and finite-matrix checks remain in place.
- The implementation and regression tests are committed directly to `main`; execution is pending the required Go 1.27 toolchain. No test pass is claimed.


### Pattern href viewBox inheritance regression coverage (2026-12-14)

- Added direct resolver regressions proving `viewBox` and `preserveAspectRatio` inherit from a base Pattern through `href` chains, and that the nearest referencing definition overrides each independently.
- This closes a focused coverage gap in the existing multi-level inheritance tests; no production behavior was changed because the resolver already copies these template attributes.
- Tests are committed but not executed here. Run the focused test and full suite with the module-required Go 1.27 toolchain; no test-pass claim is made.


### Contextual Pattern + Filter + Mask + ClipPath composition coverage (2026-12-14)

- Added an integration regression combining a mixed-coordinate/contextual Pattern, an offset filter, an objectBoundingBox ClipPath, and a userSpaceOnUse alpha Mask on the same target.
- The test asserts the expected visible intersection and transparent pixels outside it, extending the existing separate composition checks to the combined pipeline.
- Test execution remains pending the repository-required Go 1.27 toolchain; this is coverage added, not a claim of a passing run.


### Contextual Pattern isolation across target bounds (2026-12-14)

- Added a same-definition/two-target regression: one user-space Pattern with objectBoundingBox content paints two differently sized target rectangles.
- Pixel assertions verify the content occupies 25% of each target independently, catching accidental reuse of a contextual tile built for another target's bounds.
- Test execution remains pending Go 1.27; this records coverage, not a passing test run.


### Sibling nested viewport origin isolation (2026-12-14)

- Added a render regression where one percentage-based user-space Pattern is referenced from two sibling nested SVG viewports with identical dimensions but different viewport origins.
- Pixel assertions check each viewport's independently resolved percentage x/width, ensure no cross-sibling paint leakage, and verify root viewport percentage coordinates are restored after both nested scopes exit.
- The test is committed but not executed here; validate with the required Go 1.27 toolchain before treating this scenario as passing.


### Mixed-success contextual cache failure isolation (2026-12-14)

- Added a cache lifecycle regression with one completed Pattern tile followed by an independent contextual tile build failure.
- The test verifies the failed build releases only its own temporary pixel reservation, does not evict or mutate the already-published tile, remains retryable under the same key, and that final cache close releases both successful allocations.
- The test is committed but has not been executed in this environment.


### Definition-level contextual recursion guard across target bounds (2026-12-14)

- Added a focused regression that simulates an outer contextual Pattern definition build and attempts a nested lookup of the same definition using different object bounds.
- Verifies the definition-level guard rejects the nested lookup even when the exact context key differs, preserves the outer invocation's guard marker, allocates/publishes no partial tile, and allows a valid build after the outer invocation unwinds.
- The test is committed but has not been executed in this environment.


### Recursion-guard cross-context regression (2026-12-14)

- The latest regression, `TestContextualPatternCycleGuardRejectsDifferentTargetBoundsAndAllowsRetry`, exercises a nested request for the same Pattern definition with different target bounds while the outer contextual tile is being built.
- The expected behavior is fail-closed recursion termination before a second allocation or cache publication; the outer in-progress marker must remain intact until its own deferred cleanup, and a later non-recursive request must be allowed to build.
- This closes the specific gap where exact-context cache keys alone cannot detect a definition cycle whose nested target bounds change. It does not replace end-to-end self-reference/mutual-reference fixtures or the cache failure/retry tests.
- The regression is committed on `main`, but has not been executed. It is coverage evidence only; Phase 1 acceptance remains open pending Go 1.27 test/vet execution and independent renderer comparison.


### Contextual Pattern + Gradient opacity composition (2026-12-14)

- Added `TestContextualPatternOpacityComposesWithGradientStopOpacity` for a mixed-coordinate Pattern whose child rectangle is painted by a Gradient with 50% stop opacity, while the Pattern itself has 50% opacity.
- The pixel assertion checks approximately 25% final alpha and verifies that unused contextual tile space remains transparent. This specifically extends the existing non-contextual Pattern/Gradient opacity test to the target-specific contextual tile path.
- The regression is committed directly to `main`; it has not been executed with the module-required Go 1.27 toolchain and is coverage evidence only.


### Contextual Pattern href style inheritance (2026-12-14)

- Added `TestContextualPatternHrefContentUsesDerivedHostStyles`. The referenced template defines mixed `userSpaceOnUse` / `objectBoundingBox` coordinates and an unstyled child; derived Patterns verify that cloned content inherits the referencing Pattern host's ancestor fill, while a fill declared on the derived Pattern overrides that inherited value.
- Pixel assertions also check independently repeated target-local content and transparent gaps. This extends href style-inheritance coverage into the contextual tile path; it is committed but not executed with Go 1.27, so it is not runtime-verified.


### Contextual Pattern child Gradient href (2026-12-14)

- Added `TestContextualPatternResolvesGradientHrefContent`. A child rectangle inside a mixed-coordinate contextual Pattern paints through a derived `linearGradient` that references a base Gradient via `href`.
- Pixel checks verify inherited Gradient stops produce opaque red content at each repeated tile origin and that the remaining contextual tile area stays transparent. This adds an end-to-end Gradient-template reference case inside contextual Pattern rasterization.
- The test is committed directly to `main` but has not been executed with Go 1.27; it is not yet runtime-verified.


### Nested Pattern paint server inside contextual Pattern content (2026-12-14)

- Added `TestContextualPatternContentCanUseIndependentNestedPattern`. A mixed-coordinate contextual Pattern paints its child rectangle using a separate user-space Pattern paint server.
- Pixel assertions cover the nested Pattern's alternating painted/transparent stripes across repeated outer tiles, including transparent regions where the outer child has no coverage.
- This exercises a non-recursive nested paint-server dependency inside contextual tile rasterization, complementing the existing recursive-cycle rejection tests. The test is committed but not executed with Go 1.27; runtime behavior remains to be verified.



### Href-derived nested Pattern inside contextual content (2026-12-14)

- Added `TestContextualPatternContentCanUseHrefDerivedNestedPattern`. A mixed-coordinate contextual outer Pattern paints a child rectangle through a derived user-space Pattern that references a base Pattern by `href`.
- The derived nested Pattern overrides its tile width while inheriting the base drawable rectangle. Pixel assertions require opaque blue content at the expected repeated origins and transparent pixels across the inherited content/tile gaps.
- This covers the combined path of contextual tile construction, nested paint-server sampling, and Pattern href child inheritance. It is regression coverage only: the test has not been executed with Go 1.27 and does not close the Phase 1 acceptance gate.



### Nested contextual Pattern inside contextual Pattern content (2026-12-14)

- Added `TestContextualPatternContentCanUseNestedContextualPattern`. Both the outer and inner Pattern use mixed `userSpaceOnUse` / `objectBoundingBox` coordinate modes, so the inner Pattern must build a target-specific content tile for a child rendered inside the outer contextual tile.
- Pixel assertions check blue paint at the expected repeated outer origins and transparent pixels in the inner content remainder and outer tile gaps.
- This exercises nested contextual cache construction and target-local bounds propagation across two Pattern rasterization levels. It is regression coverage only; Go 1.27 execution and resource-accounting verification remain outstanding.



### Three-level contextual Pattern chain (2026-12-14)

- Added `TestThreeLevelContextualPatternContentKeepsNestedBoundsIsolated`. Three successive Patterns use mixed `userSpaceOnUse` tile units and `objectBoundingBox` content units; each level paints through the next nested paint server.
- Pixel assertions cover all three outer tile origins and the transparent remainder at each nested level. This adds depth-three coverage beyond the existing single- and double-level contextual cases.
- This is a regression fixture only. Its runtime result, nested cache/resource accounting, and reference-renderer equivalence remain unverified until Go 1.27 and the Phase 1 acceptance workflow are run.



### Nested contextual Pattern build-depth limit (2026-12-14)

- Contextual Pattern construction now applies `maxSVGReferenceDepth` to the active definition-build stack, in addition to rejecting repeated definition IDs. This bounds acyclic chains whose every nested Pattern has a distinct ID.
- Added `TestContextualPatternBuildDepthIsBounded`: the final permitted nested level must build and release normally; the next level must be rejected without allocation, cache publication, or mutation of ancestor build markers.
- This is source and regression-test coverage only. Go 1.27 execution and an end-to-end SVG chain comparison remain pending.



### End-to-end deep acyclic contextual Pattern recovery (2026-12-14)

- Added `TestContextualPatternDeepAcyclicChainDoesNotBlockIndependentPattern`. It generates a distinct-ID nested contextual Pattern chain longer than `maxSVGReferenceDepth`, then paints an independent contextual Pattern elsewhere in the same SVG.
- The over-depth chain must fail closed (transparent output) without aborting document rendering or poisoning the independent Pattern's cache/build state.
- This complements the direct boundary/accounting test with an actual SVG traversal. Runtime execution and resource profiling remain pending.



### Nested contextual Pattern failure propagation and outer-cache retry (2026-12-14)

- Added a render-budget failure generation for contextual Pattern builds. When a nested contextual Pattern fails, an enclosing tile build detects the generation change and aborts instead of publishing a partially rendered/transparent tile.
- Added `TestOuterContextualPatternDoesNotCacheFailedNestedPatternAndCanRetry`: an inner Pattern first fails during child Filter validation; neither inner nor outer tile may be published, all build markers and temporary pixels must be released, then repairing the inner child and retrying the same outer Pattern/context must publish both tiles and paint non-transparent pixels.
- This closes a cache-poisoning path where paint sampling represented a failed nested Pattern as transparent and the enclosing `renderNode` otherwise returned success. Runtime Go 1.27 execution remains pending.



### Invalid nested contextual Pattern sampling recovery (2026-12-14)

- Extended failure propagation to contextual Pattern sampling paths that reject a definition before tile construction, including invalid viewport coordinates, non-positive dimensions, unsupported tile units, non-finite transforms, and non-invertible transforms.
- Added table-driven `TestInvalidNestedContextualPatternSamplingAbortsOuterCache` cases for unsupported tile units, non-positive tile dimensions, malformed viewport percentages, unsupported content units, and non-invertible transforms. Every case verifies that failed inner sampling prevents outer cache publication, then repairs the same inner Pattern and retries the identical outer context to confirm both levels render and cache successfully.
- The viewport-percentage retry fixture explicitly supplies both width and height percentages; otherwise its intentionally omitted height would correctly remain zero and the retry would continue failing.
- This complements the child-render-error case by covering failures that previously returned transparent paint before `contextualTile` could report a build failure. Go runtime execution remains pending.


### Pattern viewBox preserveAspectRatio grammar (2026-12-14)

- Added direct parser coverage for omitted/default alignment, `none`, `defer`, all supported token-shape categories, and invalid alignment/mode/extra-token combinations.
- Invalid values must be rejected rather than silently mapped to a default transform. This is parser-level regression coverage; SVG rendering and runtime test execution remain pending Go 1.27.


### Pattern viewBox alignment geometry and number-list validation (2026-12-14)

- Added geometry assertions for all nine `xMin/xMid/xMax` × `YMin/YMid/YMax` alignment keywords, including horizontal-offset cases, plus explicit `slice` cropping and non-uniform `none` scaling.
- Added accepted/rejected viewBox comma-separator forms and a non-finite transform-result guard.
- These tests validate the transform parser/math contract, not browser-equivalent rendered pixels. They are committed coverage only; Go 1.27 execution and independent renderer comparison remain outstanding.


### Pattern viewBox and patternTransform integration (2026-12-14)

- Added end-to-end SVG fixtures combining a Pattern `viewBox` with `patternTransform`, verifying the tile placement moves while the viewBox-mapped content and transparent half-tile remain intact across repeats.
- Added a CSS cascade case proving inline `style="transform: ..."` overrides the presentation attribute and composes with the viewBox content mapping.
- These are renderer-level regression assertions in source; runtime execution and independent browser pixel comparison remain pending.


### Pattern tile overflow clipping (2026-12-14)

- SVG 2 defines the Pattern user-agent default as `overflow: hidden`, clipping content outside the rectangular tile; `overflow: visible` has explicitly undefined rendering behavior in the current specification. <https://www.w3.org/TR/SVG/2026/CR-SVG2-20261006/pservers.html#PatternNotes>
- Added `TestPatternContentIsClippedToTileByDefault` with both omitted overflow and explicit `overflow="hidden"`. Content crossing the tile's right edge must paint only the in-tile portion and must not leak into the following repeated tile.
- No assertion is made for `overflow="visible"` because the specification leaves that behavior undefined. Runtime execution and independent renderer comparison remain pending.


### Pattern viewBox overrides patternContentUnits (2026-12-14)

- SVG 2 states that `patternContentUnits` has no effect when the Pattern has a `viewBox`; the viewBox establishes the Pattern content coordinate system instead. <https://www.w3.org/TR/SVG2/pservers.html#PatternElementPatternContentUnitsAttribute>
- Added `TestPatternViewBoxOverridesObjectBoundingBoxContentUnits`: a Pattern explicitly declares `patternContentUnits="objectBoundingBox"` alongside a viewBox. The fixture asserts the child geometry follows viewBox coordinates rather than being scaled by the painted target's object bounding box.
- The current construction path selects the viewBox transform for tile content, independently of patternContentUnits. This test records that precedence as a renderer regression contract. Runtime execution and browser pixel comparison remain pending.


### objectBoundingBox Pattern transform placement (2026-12-14)

- Added `TestPatternObjectBoundingBoxTransformMovesTileInTargetSpace` for a Pattern whose tile and content both use `objectBoundingBox`, with a fractional tile width and `patternTransform="translate(0.25 0)"`.
- The pixel assertions check that the implicit target-bounds mapping and explicit Pattern transform compose in target space: tile content shifts by one target-space unit and repeats at the transformed tile interval, without painting at the untransformed origin.
- This is a regression fixture for the transform/implicit-coordinate-system composition. It has not yet been executed in a Go 1.27 environment or compared against a browser reference renderer.


### objectBoundingBox Pattern scale transform (2026-12-14)

- SVG 2 specifies that `patternTransform` is post-multiplied after the implicit objectBoundingBox-to-user-space transform, and that the transform applies to the Pattern coordinate system. See <https://www.w3.org/TR/SVG2/pservers.html#PatternElementPatternTransformAttribute> and <https://www.w3.org/TR/SVG2/coords.html#ObjectBoundingBox>.
- Added `TestPatternObjectBoundingBoxScaleTransformsTileAndContentTogether`: with both Pattern coordinate modes set to `objectBoundingBox`, `scale(2)` doubles the tile interval and the child-content extent together. Pixel assertions distinguish the scaled tile from the untransformed repeat interval.
- This supplements the fractional-translation case in `pattern_object_bbox_transform_test.go`. Both tests are regression specifications only; Go 1.27 execution and independent browser pixel comparison remain pending.


### objectBoundingBox transform-list order (2026-12-14)

- Added `TestPatternObjectBoundingBoxTransformOrderWithTranslateThenScale` to cover a non-commutative transform list on a Pattern whose tile and content coordinates both use `objectBoundingBox`.
- The fixture uses `patternTransform="translate(0.25 0) scale(2)"`. Its expected pixel interval distinguishes the specified transform-list multiplication order from the reversed order; it also checks that the transformed tile interval spans the target as expected.
- This is an additional regression contract, not an executed result. Go 1.27 tests and browser/reference-renderer comparison remain pending.


### objectBoundingBox Pattern skew transform (2026-12-14)

- Added `TestPatternObjectBoundingBoxSkewTransformsTileAndContentTogether` in `pattern_object_bbox_skew_test.go`. The fixture uses `patternUnits="objectBoundingBox"`, `patternContentUnits="objectBoundingBox"`, and `patternTransform="skewX(45)"`; red and transparent pixel assertions across two rows check that tile placement and child content share the transformed coordinate basis.
- This is committed regression coverage only. It has not been executed with the required Go toolchain or compared against an independent SVG renderer, so it does not close either acceptance gate.


### objectBoundingBox Pattern rotation transform (2026-12-14)

- Added `TestPatternObjectBoundingBoxRotationTransformsTileAndContentTogether` in `pattern_object_bbox_rotation_test.go`. A square target and `patternTransform="rotate(90)"` make the fractional Pattern x interval appear as alternating vertical-space bands; assertions check painted and transparent rows.
- This is regression specification only. It has not been executed with the required Go toolchain or compared with an independent renderer; neither acceptance gate is closed.


### objectBoundingBox Pattern rotation-scale composition (2026-12-14)

- Added `TestPatternObjectBoundingBoxRotationScaleListMatchesEquivalentMatrix` in `pattern_object_bbox_rotation_scale_test.go`. It compares the complete rendered pixel buffers for `patternTransform="rotate(90) scale(2)"` and the equivalent affine matrix `matrix(0 2 -2 0 0 0)`.
- This checks transform-list composition against an explicit matrix on the Pattern paint-server path. It is not an executed test result; Go runtime and independent renderer comparison remain pending.


### objectBoundingBox Pattern rotation around a non-origin center (2026-12-14)

- Added `TestPatternObjectBoundingBoxRotationAroundCenterMatchesEquivalentMatrix` in `pattern_object_bbox_rotation_center_test.go`.
- The test compares the full rendered pixel buffers for `patternTransform="rotate(90 0.5 0.5)"` and `matrix(0 1 -1 0 1 0)`, covering the translate-rotate-translate composition implied by a specified rotation center.
- This remains an unexecuted regression specification; Go 1.27 execution and independent renderer comparison are still pending.


### Shared Pattern definition across different target bounds (2026-12-14)

- Added `TestSharedPatternDefinitionRendersContentAgainstEachTargetBounds` in `pattern_shared_definition_different_target_sizes_test.go`.
- The same `userSpaceOnUse` tile / `objectBoundingBox` content Pattern is applied to two rectangles of different widths. The pixel assertions verify that the 25% child content scales independently with each target's bounding box, while the four-unit tile period remains fixed.
- Unlike cache-key-only checks, this fixture validates the visible result of painting multiple targets with one shared definition. Go test execution and independent renderer comparison remain pending.


### Shared Pattern definition across equal-size targets at different origins (2026-12-14)

- Added `TestSharedPatternDefinitionSeparatesSameSizeTargetsAtDifferentOrigins` in `pattern_shared_definition_same_size_different_origins_test.go`.
- Both target rectangles are 8×4, but their objectBoundingBox origins differ. The shared Pattern uses a four-unit user-space tile and objectBoundingBox content covering 25% of each target width. Assertions check the painted intervals and transparent gaps at both positions.
- This isolates target-origin handling from target-size handling. The test is committed but has not yet been run; independent renderer comparison also remains pending.


### Shared nested contextual Patterns across different targets (2026-12-14)

- Added `TestSharedNestedContextualPatternRendersForDifferentTargets` in `pattern_shared_nested_context_different_targets_test.go`.
- A shared outer Pattern uses `objectBoundingBox` content coordinates and references a second Pattern that also uses contextual content coordinates. The same outer definition paints two target rectangles with different widths. The test verifies nested blue paint reaches both target regions and does not leak into the gap between them.
- This adds end-to-end nested-context coverage to the existing independent nested-Pattern tests. Go test execution and independent renderer comparison remain pending; this does not close Pattern acceptance.


### Shared Pattern definition across identical bounds under distinct CTMs (2026-12-14)

- Added `TestSharedPatternDefinitionSeparatesSameBoundsAcrossCTMs` in `pattern_shared_definition_same_bounds_different_ctm_test.go`.
- Two identical 8×4 local target boxes share a `userSpaceOnUse` tile / `objectBoundingBox` content Pattern. One target uses the identity CTM and the other a translated parent CTM. Pixel assertions check that the 25%-width content bands and transparent gaps are preserved at both translated positions, and that the space between targets stays transparent.
- This complements cache-key tests for affine transforms with visible-output coverage for a shared definition under distinct CTMs. Go test execution and independent renderer comparison remain pending; Pattern acceptance remains open.


### SVG 2 source-review correction — inline CSS transform support (2026-12-14)

The earlier first-pass item describing the absence of inline `style` transform handling is superseded by the later implementation recorded under “CSS transform property precedence follow-up” and “Bounded CSS 2D transform parser” above. Current `buildPatternTile` behavior is:

- Read the presentation attribute `patternTransform` by default.
- If the Pattern's inline `style` contains a `transform` declaration, parse that value with `parseCSSPatternTransform` and let it override the presentation attribute.
- Treat inline `transform:none` as the identity transform.
- Keep the CSS transform subset bounded; this is not a full CSS cascade implementation.

The remaining CSS gap is specifically stylesheet selectors, external stylesheets, full computed-style inheritance/cascade, and reference-box-dependent CSS transform behavior such as `transform-origin` / `transform-box`. The previous first-pass statement that inline `style` is not read must not be used as a description of current `main`.

### SVG 2 clause review — clarified implementation boundaries (2026-12-14)

The current source review confirms these distinctions:

| SVG 2 requirement / rule | Current implementation boundary |
|---|---|
| `x`, `y`, `width`, `height` are geometry attributes, not presentation attributes | Read from Pattern attributes; they are not taken from inline CSS declarations. |
| `patternUnits` initial value is `objectBoundingBox`; `patternContentUnits` initial value is `userSpaceOnUse` | Defaults are applied during Pattern construction. |
| A Pattern `viewBox` supersedes `patternContentUnits` | ViewBox content mapping is selected instead of the content-unit mapping. |
| `patternTransform` is a presentation attribute mapped to CSS `transform`; the transform is post-multiplied after implicit object-box conversion | SVG transform attribute path and supported inline CSS `transform` declaration are composed in the Pattern sampling path. The CSS parser is intentionally a bounded 2D subset. |
| `href` template copies only the Pattern geometry and coordinate-system attribute allowlist | Local fragment references and indirect local chains are supported; external resource URLs remain intentionally rejected. |
| Pattern contents use a new coordinate system; without `viewBox`, the content origin is tied to the tile origin | Contextual content mapping and tile-local pixel mapping are implemented separately; representative cases still require reference-renderer comparison. |
| Default Pattern overflow is hidden | Tile raster bounds clip content. `overflow:visible` is not claimed as supported. |
| Pattern template content replaces descriptive-only host content | `hasPatternContentChildren` selects inherited content when the host has no non-descriptive children. |

This is a source-level traceability update, not a claim of complete SVG 2 conformance. In particular, SVG animation of Pattern attributes, external template resources, full CSS cascade, and all legal SVG child-element behavior are not established by this matrix. Runtime execution and independent renderer comparison remain acceptance gates.


### SVG 2 Pattern animation and content-model scope (2026-12-14)

The current renderer produces a static image. SVG 2 marks the Pattern geometry and coordinate attributes (`x`, `y`, `width`, `height`, `patternUnits`, `patternContentUnits`), `patternTransform`, and `href` as animatable. Parsing and rendering their static base values does **not** implement SMIL animation, animated attribute sampling, timeline evaluation, or animation event processing. These capabilities are outside the current Pattern phase and must not be counted as covered by the static regression matrix.

The SVG 2 `pattern` content model also permits animation elements (`animate`, `animateMotion`, `animateTransform`, `set`) alongside descriptive, paint-server, shape, and structural elements. Static child rendering coverage is not evidence that those animation elements execute. The implementation remains a bounded static SVG renderer; unsupported animation children must not be described as supported Pattern content.

Reference: [W3C SVG 2, §14.3 Patterns](https://www.w3.org/TR/2026/CR-SVG2-20261006/pservers.html#Patterns), including §14.3.1 attribute tables and the `pattern` content model. The source-level review is based on the 2026-10-06 Candidate Recommendation snapshot; it is not a claim of conformance.

| Scope item | Status |
|---|---|
| Static Pattern geometry and coordinate values | Regression coverage present; execution pending |
| Static `patternTransform` and inline supported 2D CSS transform | Bounded implementation and regression coverage present; execution pending |
| SMIL animation of Pattern attributes | Not implemented / outside current phase |
| Animation children inside Pattern (`animate`, `animateTransform`, `set`, etc.) | Not implemented / outside current phase |
| Pattern event processing | Not implemented; Pattern is processed for rendering aspects only |

This boundary should remain visible in future SVG coverage reporting: the project's percentage, if reported, must be scoped to static supported behavior rather than all SVG 2 features or all animatable Pattern attributes.

### Legacy xlink Pattern template comparison fixture (2026-12-14)

- Added `testdata/pattern-reference/xlink-href-template.svg` as an independent-renderer input for a Pattern that uses only the legacy `xlink:href` attribute to inherit drawable children and coordinate mode from a base Pattern, while overriding the tile width.
- The fixture places the derived Pattern beside a direct base-Pattern control at the same intrinsic canvas size, making inherited content and the changed repeat period visually distinguishable.
- The comparison harness includes the new 96×48 fixture. This is corpus coverage only: neither project rendering nor librsvg comparison has been executed, and no pass is claimed.

### Pattern `href` / `xlink:href` precedence regression (2026-12-14)

- Added `TestPatternHrefTakesPrecedenceOverXLinkHref`: when both attributes are present and valid, the unqualified SVG 2 `href` selects the template, even when `xlink:href` points to a different Pattern.
- Added `TestInvalidPatternHrefDoesNotFallBackToXLinkHref`: when the unqualified `href` is present but cannot be resolved as a supported local fragment, the implementation rejects that template rather than silently falling back to a valid `xlink:href`.
- These tests pin the implementation's precedence/fallback contract and complement the existing xlink-only inheritance test. They are committed but not executed in this environment; runtime and independent-renderer gates remain pending.

### Multi-level Pattern template inheritance (2026-12-14)

- Added `TestPatternMultiLevelHrefInheritsAttributesAndContent` for a three-node template chain (base → middle → derived).
- The base supplies the drawable child and `patternUnits`; the middle overrides the tile width; the final node overrides it again. Pixel assertions verify inherited drawable content, final-node attribute precedence, and transparent gaps across repeated tiles.
- This is a committed regression test only. It has not been executed in the current environment; Go and independent-renderer gates remain pending.

### Pattern content and presentation-style inheritance boundaries (2026-12-14)

- Added `TestPatternDescriptiveChildrenDoNotBlockTemplateContentInheritance`: a derived Pattern containing only `title` and `desc` still inherits the referenced Pattern's drawable children.
- Added `TestPatternTemplateDoesNotInheritReferencedPresentationStyle`: the derived Pattern's presentation style applies to inherited content; presentation style from the referenced Pattern is not copied as a template attribute.
- These tests are committed but have not been executed in this environment. Go test, race, vet, and independent renderer comparison remain pending.

### Pattern metadata-only template inheritance (2026-12-14)

- Added `TestPatternMetadataChildDoesNotBlockTemplateContentInheritance`: a derived Pattern containing only a `metadata` child still inherits the referenced Pattern's drawable content.
- This complements the existing `title` / `desc` descriptive-only case and exercises all three non-rendering child categories ignored by the content-child check.
- The regression is committed but not executed in this environment; Go test, race, vet, and independent renderer comparison remain pending.

### Invalid nested Pattern reference isolation (2026-12-14)

- Added `TestInvalidNestedPatternReferenceDoesNotAffectIndependentPattern`.
- The fixture places a Pattern with a missing local template target beside an independent valid Pattern. It verifies that the invalid reference paints transparently while the valid sibling Pattern remains usable for multiple targets.
- This regression is committed but has not been executed in this environment. Go test, race, vet, and independent renderer comparison remain pending.

### Duplicate Pattern ID recovery behavior (2026-12-14)

- Added `TestDuplicatePatternIDLastDefinitionWinsForDirectAndHrefReferences`.
- Duplicate IDs are invalid SVG; this test documents the renderer's deterministic recovery behavior rather than asserting a standards-conforming duplicate-ID interpretation.
- The last document-order Pattern with a duplicated ID must be selected consistently by both the global ID index (used by `href`) and the Pattern definition registry (used for direct paint-server lookup). Direct and templated references are both checked.
- The regression is committed but has not been executed in this environment. Go test, race, vet, and independent renderer comparison remain pending.

### Duplicate-ID paint-server consistency (2026-12-14)

- The document-wide ID index uses the last document-order element for a duplicated ID. Pattern collection now registers a Pattern only when that exact node wins the global ID index.
- Added `TestDuplicateIDWonByNonPatternDoesNotRemainPaintServer`: a later non-Pattern element shadows an earlier Pattern, so neither direct `url(#id)` paint nor a Pattern template `href` may resolve to the shadowed Pattern.
- Together with `TestDuplicatePatternIDLastDefinitionWinsForDirectAndHrefReferences`, this keeps the recovery behavior consistent for duplicate Pattern IDs and cross-element duplicate IDs. Duplicate IDs remain invalid SVG; these tests describe deterministic recovery only.
- Tests are committed but not executed in this environment. Go test, race, vet, and independent renderer comparison remain pending.

- Added `TestDuplicateIDShadowedPatternDoesNotResolveThroughCSSURL` to verify that inline CSS `style="fill:url(#id)"` uses the same winning global ID node as presentation-attribute paint. A later non-Pattern node with the same ID must prevent the earlier Pattern from being resolved.

### Pattern paint server on stroke (2026-12-14)

- Added `TestPatternPaintServerCanBeUsedForStroke`.
- Verifies that a Pattern paint server is sampled for SVG stroke paint, not only fill paint. The fixture checks repeated painted stripes, transparent tile gaps, and pixels outside the stroked path.
- This regression is committed but has not been executed in this environment. Go test, race, vet, and independent renderer comparison remain pending.

### Pattern stroke dash and opacity composition (2026-12-14)

- Added `TestPatternStrokeComposesWithDashArrayAndOpacity`.
- Verifies that a Pattern-backed stroke retains its paint while applying `stroke-dasharray` gaps and `stroke-opacity`. The fixture checks painted dash segments at approximately half alpha and transparent dash gaps.
- This regression is committed but has not been executed in this environment. Go test, race, vet, and independent renderer comparison remain pending.


### Pattern stroke with non-scaling vector effect (2026-12-14)

- Added `TestPatternStrokePreservesNonScalingStrokeGeometry` in `pattern_stroke_vector_effect_test.go`.
- The fixture paints a transformed path with a Pattern paint server and `vector-effect="non-scaling-stroke"`. It checks that the Pattern color remains present inside the host-space stroke width and that the parent scale does not expand the stroke.
- This extends the Pattern stroke matrix beyond dash segmentation and opacity into the interaction with vector-effect geometry. The regression is committed but has not been executed; local Go tests, vet, and independent-renderer comparison remain pending.


### Pattern stroke vector-effect inheritance boundary (2026-12-14)

- Added `TestPatternStrokeDoesNotInheritNonScalingVectorEffect` in `pattern_stroke_vector_effect_inheritance_test.go`.
- A parent group declares `vector-effect="non-scaling-stroke"`, while its child path inherits a Pattern-backed stroke. The pixel assertion checks that the child retains ordinary transformed stroke geometry because `vector-effect` is not inherited.
- Together with `TestPatternStrokePreservesNonScalingStrokeGeometry`, this covers both an explicitly specified non-scaling Pattern stroke and the non-inheritance boundary. The test is committed but unexecuted; Go tests, vet, and reference-renderer comparison remain pending.


### Pattern stroke line-cap and line-join composition (2026-12-14)

- Added `TestPatternStrokeMatchesSolidPaintForLineCapsAndJoins` in `pattern_stroke_cap_join_test.go`.
- The regression renders identical open two-segment geometry once with a solid red stroke and once with a fully opaque solid-red Pattern paint server. Pixel buffers must match for butt/square/round caps and miter/bevel/round joins, including mixed cap/join combinations.
- This is a paint-composition parity check: it verifies Pattern sampling does not alter stroke outline geometry. The test is committed but not executed; Go test, vet, and independent-renderer comparison remain pending.


### Pattern stroke on closed paths with dash patterns (2026-12-14)

- Added `TestPatternStrokeClosedPathMatchesSolidPaintWithDash` in `pattern_stroke_closed_path_test.go`.
- Compares complete pixel buffers for Pattern-backed and solid-red strokes on a closed rectangular path, with continuous, separated-run, and near-seam dash patterns. Round caps and joins are held constant.
- The parity assertion checks that Pattern paint does not change closed-path dash splitting, seam handling, caps, or joins. The test is committed but not executed; local Go test and independent renderer comparison remain pending.


### Pattern stroke as marker context-stroke (2026-12-14)

- Added `TestPatternStrokeFlowsIntoMarkerContextStroke` in `pattern_marker_context_stroke_test.go`.
- The host path uses a Pattern paint server for its stroke; its end marker paints geometry with `fill="context-stroke"`.
- The assertion checks that the marker receives and renders the host's Pattern-backed stroke paint as opaque red. The test is committed but not executed; runtime and cross-renderer verification remain pending.


### Pattern fill as marker context-fill (2026-12-14)

- Added `TestPatternFillFlowsIntoMarkerContextFill` in `pattern_marker_context_fill_test.go`.
- The host path supplies a Pattern paint server as its fill; its end marker paints geometry with `fill="context-fill"`.
- The pixel assertion verifies the marker receives and renders the host's Pattern-backed fill. The test is committed but not executed; local runtime and independent renderer verification remain pending.


### Pattern paint server referenced inside marker geometry (2026-12-14)

- Added `TestMarkerGeometryUsesReferencedPatternFill` in `pattern_marker_paint_server_test.go`.
- The marker's own path directly references a user-space Pattern paint server, independently of host `context-fill` / `context-stroke` propagation.
- The marker tip pixel is checked for the expected opaque red output. The test is committed but not executed; local runtime and reference-renderer verification remain pending.


### Pattern paint under marker viewBox mapping (2026-12-14)

- Added `TestPatternPaintInMarkerRespectsMarkerViewBoxTransform` in `pattern_marker_viewbox_test.go`.
- A marker establishes a non-uniform viewBox-to-viewport mapping while its child geometry is painted by a user-space Pattern.
- The test checks an interior marker pixel and verifies that marker viewport clipping still excludes overflow. The test is committed but not executed; local runtime and reference-renderer verification remain pending.


### Pattern transform composed with transformed marker placement (2026-12-14)

- Added `TestPatternTransformComposesWithTransformedMarkerPlacement` in `pattern_marker_transform_test.go`.
- The referenced path is translated before marker placement, while the Pattern used by marker child geometry has its own `patternTransform`.
- Pixel assertions distinguish the untransformed and translated stripe positions, targeting composition of the target CTM, marker placement, and Pattern transform. The test is committed but not executed; local runtime and reference-renderer verification remain pending.


### Multi-level href-derived Pattern inside marker geometry (2026-12-14)

- Added `TestMarkerGeometryUsesMultiLevelHrefDerivedPattern` in `pattern_marker_href_inheritance_test.go`.
- Marker child geometry references a leaf Pattern whose attributes and content are inherited through a middle Pattern from a base Pattern.
- The middle Pattern overrides tile width; pixel checks distinguish inherited base content from the nearest-definition width override. The test is committed but not executed; local runtime and reference-renderer verification remain pending.


### Pattern opacity composed with marker opacity (2026-12-14)

- Added `TestPatternOpacityComposesWithMarkerOpacity` in `pattern_marker_opacity_test.go`.
- A marker child is painted by a Pattern with opacity 0.5, and the containing Marker also has opacity 0.5.
- The pixel assertion expects red output with alpha near 64, checking multiplicative composition across the completed Pattern sample and Marker layer. The test is committed but not executed; local runtime and reference-renderer verification remain pending.


### Pattern paint in marker coordinate systems (2026-12-14)

- Added `TestPatternPaintUsesMarkerUnitsStrokeWidthScale` in `pattern_marker_units_test.go`.
- The fixture compares the full raster for a `markerUnits="strokeWidth"` marker (host stroke width 2) with an equivalent `markerUnits="userSpaceOnUse"` marker whose marker geometry and user-space Pattern tile dimensions are doubled. The comparison is intended to detect a mismatch where marker geometry scales but Pattern sampling does not.
- This extends the marker integration inventory alongside marker viewBox mapping, transformed marker placement, context-fill/context-stroke, href-derived Pattern content, and marker opacity composition. The test is committed but not executed; it does not yet establish SVG 2 conformance or independent-renderer parity.


### Inline CSS transform priority annotation (2026-12-14)

- Updated Pattern inline-style transform handling to strip a trailing case-insensitive `!important` annotation before passing the value to the bounded CSS 2D transform parser. Cascade selection remains intentionally limited: the inline declaration overrides the SVG presentation attribute; this change does not implement stylesheet rules or a general CSS cascade.
- Added `TestPatternCSSInlineTransformAcceptsImportant` in `pattern_css_transform_important_test.go`. It compares the complete raster from an inline transform with and without `!important`, while a conflicting `patternTransform` attribute verifies that the inline declaration remains the selected value.
- The production fix and regression are committed directly to `main`. Runtime execution and independent-renderer comparison remain pending.


### CSS declaration priority whitespace and casing (2026-12-14)

- Refined trailing `!important` removal to accept CSS whitespace between the `!` delimiter and the `important` identifier, and to compare the identifier case-insensitively.
- Expanded `TestPatternCSSInlineTransformAcceptsImportant` to compare full raster output for `!important`, `! IMPORTANT`, and mixed-case / extra-whitespace spellings against the unannotated declaration.
- This only normalizes the priority annotation before the existing bounded 2D transform parser; it does not broaden CSS cascade support. Runtime execution remains pending.


### Inline CSS `transform:none !important` override (2026-12-14)

- Added `TestPatternCSSInlineTransformNoneImportantOverridesPresentationAttribute` in `pattern_css_transform_none_important_test.go`.
- The fixture gives the Pattern a non-identity `patternTransform` presentation attribute, then compares the complete raster for inline `transform:none` with `transform:none ! IMPORTANT`. Matching output verifies that the inline declaration wins and the priority annotation does not prevent the `none` keyword from selecting the identity transform.
- Runtime execution and independent-renderer comparison remain pending.


### CSS comments in inline declarations (2026-12-14)

- Updated the shared inline declaration parser to remove CSS comments while preserving quoted strings. Comments are replaced with whitespace so tokens on either side cannot be accidentally concatenated; comment contents containing semicolons or colons no longer fragment declarations.
- Added `TestCSSDeclarationsIgnoreCommentsWithoutSplittingQuotedContent` in `engine_css_declarations_test.go`, covering comment punctuation, a comment between the `!` delimiter and `important`, and comment-like text inside a quoted value.
- This is lexical handling for inline declarations only; it does not implement full CSS tokenization, nested stylesheet parsing, or computed styles. Runtime tests remain pending.


### Nested and quoted separators in inline declarations (2026-12-14)

- Replaced naive semicolon splitting and first-colon splitting with bounded scanners that track quoted strings, escapes, and parenthesis/bracket nesting.
- Semicolons inside function arguments or strings no longer start a new declaration; colons inside nested values or strings no longer split the property/value pair.
- Added `TestCSSDeclarationsRespectNestedAndQuotedSeparators` alongside the existing comment regression. This remains a bounded inline-style declaration parser, not a full CSS Syntax implementation; malformed-token recovery and full Go test execution remain pending.


### Malformed inline declaration recovery (2026-12-14)

- Declaration scanning now tracks matching parenthesis/bracket types rather than a single nesting counter.
- A mismatched closing delimiter resets the declaration-boundary scanner so the next top-level semicolon can recover subsequent declarations; the malformed declaration itself is rejected by the property/value scanner.
- Unmatched closing delimiters, mismatched delimiter types, unterminated strings, and unclosed nested blocks are rejected rather than accepted as partial values.
- Added regression coverage for recovery after malformed delimiters and for unterminated quoted values. An unterminated quote consumes the remainder because semicolons within a quoted string cannot safely be treated as declaration boundaries.


### `!important` token boundaries (2026-12-14)

- Inline declaration priority detection now recognizes a trailing top-level `!important` token (case-insensitive, with optional whitespace) only when the marker is outside quoted strings and balanced nested functions/blocks.
- Literal `!important` text in quoted content, URLs, or nested values is preserved. Regression tests cover literal text and valid top-level variants.
- This remains a bounded declaration parser; full CSS escape/tokenization and standards-complete error recovery are outside this increment.


### Escaped inline property identifiers (2026-12-14)

- Inline style property names now decode CSS simple escapes and one-to-six-digit hexadecimal escapes, including the optional whitespace terminator.
- Ordinary property names are normalized case-insensitively. Custom properties beginning with `--` retain case-sensitive identity.
- Invalid unescaped identifier starts, whitespace/control characters, malformed trailing escapes, and declaration delimiters in raw identifiers are rejected. This is a bounded identifier decoder, not a full CSS tokenizer or custom-property substitution implementation.
- Regression coverage includes escaped `fill`, an escaped leading digit, invalid identifiers, and case-sensitive custom property names.


### Escaped delimiters in inline declarations (2026-12-14)

- Declaration boundary and property/value scanning now skip escaped characters outside quoted strings, so escaped semicolons and colons are not treated as structural delimiters.
- Comment stripping preserves escaped comment-opening characters instead of treating them as the start of a comment.
- Trailing `!important` detection also ignores escaped exclamation marks, preventing escaped literal text from being mistaken for declaration priority.
- Regression tests cover escaped semicolon and colon property identifiers, escaped semicolons in values, escaped comment openers, and escaped priority markers. Full CSS tokenization and complete escape normalization remain outside this bounded parser.


## Next execution slice — 2026-12-15: Pattern reference precedence and acceptance evidence

The CSS inline-declaration scanner hardening slice is closed. Work now returns to Pattern Phase 1 acceptance. The next focused regression is the negative precedence boundary for dual-reference attributes: when a non-empty unprefixed `href` is present but cannot resolve to a local Pattern, a valid `xlink:href` must not be used as a fallback. This complements the existing positive test where a valid unprefixed `href` wins over a different valid `xlink:href`.

Acceptance evidence must continue to distinguish three categories:

- **Source-reviewed:** a normative rule has been traced to implementation code and a named test.
- **Regression-authored:** a deterministic test or fixture exists in the repository, but has not necessarily been executed.
- **Runtime/reference-verified:** local Go checks or an independent renderer comparison actually ran, with toolchain/renderer versions and results recorded.

Current status: source and regression inventory are available remotely; local Go tests and vet have not been executed in the remote-only editing environment; no independent renderer/version comparison is recorded. Do not mark these as passed. Keep production Text Layout gated until all Phase 1 acceptance gates are met.


### Pattern href negative-precedence regression expansion (2026-12-15)

- Expanded `TestPatternInvalidHrefDoesNotFallBackToXLinkHref` in `pattern_href_invalid_precedence_test.go` from the missing-ID case to a table covering missing local targets, wrong element types, and external URIs, each paired with a valid `xlink:href` target.
- The full output surface is asserted transparent for every invalid unprefixed reference. This complements `TestPatternHrefTakesPrecedenceOverXLinkHref`, which checks that a valid unprefixed href wins over a different valid legacy href.
- Status: regression-authored; not runtime-verified. Continue with specification traceability and independent-renderer fixture evidence; do not infer acceptance from the new tests alone.


### Empty Pattern href precedence (2026-12-15)

- In `resolvePatternDefinition` (`pattern.go`), reference selection now checks whether the `href` attribute exists instead of treating an empty trimmed value as absence. `xlink:href` is selected only when the unprefixed attribute is absent.
- `TestPatternInvalidHrefDoesNotFallBackToXLinkHref` now covers empty and whitespace-only `href` values in addition to missing targets, wrong element types, and external URIs, always with a valid `xlink:href` target present.
- Expected behavior: an explicitly present but empty `href` does not inherit from the legacy reference; the resulting Pattern remains transparent in this fixture. Status: source-reviewed and regression-authored, not runtime-verified.


### Pattern XLink fallback compatibility boundary (2026-12-15)

- SVG 2 Linking §16.1.7 states that legacy `xlink:href` is processed only if no corresponding unprefixed `href` attribute exists. This is attribute-presence semantics, not non-empty-string fallback semantics.
- Updated `pattern_href_whitespace_fallback_test.go`: `TestPatternWhitespaceHrefDoesNotFallBackToXLinkHref` now expects transparency when a whitespace-only `href` is present, and `TestPatternUsesXLinkHrefWhenHrefAttributeIsAbsent` verifies that a legacy-only reference still resolves.
- Together with `TestPatternInvalidHrefDoesNotFallBackToXLinkHref` and `TestPatternHrefTakesPrecedenceOverXLinkHref`, coverage now distinguishes absent, valid, empty/whitespace, and invalid unprefixed references. Status: source-reviewed and regression-authored; not runtime-verified.


### Conditional Pattern template URL resolution (2026-12-15)

- SVG 2 §14.1.1 (Using paint servers as templates) says the URL is processed only if a specified template attribute is missing or the current element has no child elements other than descriptive elements. Pattern §14.3.1 lists the copied attributes: `x`, `y`, `width`, `height`, `viewBox`, `preserveAspectRatio`, `patternTransform`, `patternUnits`, and `patternContentUnits`.
- `resolvePatternDefinition` now checks those conditions before attempting to resolve the selected href. If a fully specified Pattern has drawable local content, its optional invalid/external href is not processed and does not disable its own paint content. This does not permit fallback from a present unprefixed `href` to `xlink:href`.
- Added `TestSelfContainedPatternDoesNotRequireHrefResolution` with missing-local, wrong-element-type, and external references, all nine template attributes, and a local red rectangle.
- Status: source-reviewed and regression-authored; not runtime-verified. Keep local Go checks and independent-renderer validation pending.


### Multi-level template resolution boundary cases (2026-12-15)

- `TestPatternHrefMultiLevelAttributeResolutionPreservesLeafContent` checks independent nearest-definition lookup for `x`, `y`, `width`, `height`, `patternUnits`, and `patternContentUnits` across three levels. The leaf's drawable child remains authoritative instead of cloning base content.
- `TestPatternInvalidOptionalHrefKeepsOwnContentWhenAttributesAreMissing` checks that a missing local template target does not invalidate local drawable content, and that an unspecified attribute remains absent so the normal initial value applies.
- These are source-reviewed regression cases, not yet runtime-verified. SVG 2 §14.1.1 defines the independent attribute and shadow-content rules; §14.3.1 defines the Pattern template attribute list.

### Invalid and over-depth optional template references

- Updated `TestPatternHrefThreeNodeCyclePreservesOwnContentAndIndependentPattern` and `TestPatternHrefInvalidIntermediateReferencePreservesOwnContentAndIndependentPattern` to assert that a broken optional template chain does not erase the referencing Pattern's own drawable content.
- Updated `TestPatternHrefReferenceDepthAcceptsLimitAndStopsInheritanceBeyondLimit` so a chain beyond the resolver's safety bound stops attribute inheritance while leaving the local Pattern definition resolvable; missing attributes remain eligible for their initial values.
- This distinguishes rejecting an unsafe reference traversal from rejecting the paint-server element itself. Regression-authored, not runtime-verified.


### Pattern initial values after template-chain exhaustion

- SVG 2 §14.1.1 says initial values are substituted only after all valid template references are exhausted. Pattern §14.3.1 defines `patternUnits` initial value `objectBoundingBox`, `patternContentUnits` initial value `userSpaceOnUse`, `x/y/width/height` initial value `0`, and `patternTransform` initial value identity. `viewBox` is initially as if not specified; `preserveAspectRatio` uses `xMidYMid meet` when a viewBox is present.
- Added `TestPatternHrefInvalidTailUsesPatternInitialValues`: a two-node chain where the base supplies width/height but its own missing href exhausts the chain. Rendered pixel expectations distinguish default object-bounding-box tile coordinates from default user-space content coordinates.
- Source-reviewed against SVG 2 §14.1.1 and §14.3.1. Test has not been executed locally; reference-renderer comparison remains outstanding.


### Multi-level Pattern shadow-content source selection

- Added `TestPatternHrefMultiLevelShadowContentUsesNearestNonDescriptiveTemplate` to verify recursive shadow-tree source selection.
- A middle Pattern containing only `title` and `metadata` must not replace the base drawing; a derived leaf therefore uses the base's source content through the middle Pattern's own template chain. Conversely, a middle Pattern with a drawable rectangle becomes the nearest source, and the leaf must clone that content rather than the base rectangle.
- The fixture also confirms template definitions remain independently paintable. This covers the two source-selection branches in SVG 2 §14.1.1; test authored but not runtime-verified.


### Multi-level viewBox and preserveAspectRatio rendering

- Added `TestPatternHrefMultiLevelViewBoxAndPreserveAspectRatioRender` as a rendered-pixel regression, complementing the resolver-only multi-level attribute tests.
- The base template provides tile geometry and `viewBox` with `preserveAspectRatio="none"`; the middle template overrides only `preserveAspectRatio="xMidYMid meet"`; the leaf inherits both values through the chain. The expected vertical transparent margins verify that the nearest template's aspect-ratio value is applied with the inherited viewBox.
- SVG 2 specifies that `patternContentUnits` has no effect when `viewBox` is specified. This case exercises the resulting viewBox coordinate-system path. Runtime execution remains pending.


### Multi-level viewBox overriding inherited patternContentUnits

- Added `TestPatternHrefMultiLevelViewBoxOverridesInheritedContentUnits` to cover attributes supplied by different template levels: the base contributes `patternContentUnits="objectBoundingBox"`, the middle contributes `viewBox`, and the leaf inherits both.
- Pixel expectations distinguish viewBox coordinates from object-bounding-box scaling: the inherited child remains one user unit wide within each tile. SVG 2 specifies that `patternContentUnits` has no effect when `viewBox` is specified.
- Test authored but not runtime-verified; independent renderer comparison remains outstanding.


### Multi-level patternTransform and viewBox composition

- Added `TestPatternHrefMultiLevelTransformComposesWithInheritedViewBox` to exercise a template chain where the base contributes `viewBox` and the middle contributes `patternTransform`.
- The leaf inherits both values. Rendered pixels verify that the viewBox maps child coordinates inside the tile while patternTransform changes tile placement, rather than being folded into the child-content mapping.
- Test authored but not runtime-verified; independent renderer comparison remains outstanding.


### Rendered viewBox slice clipping

- Added `TestPatternViewBoxSliceCropsContentToTileViewport` to move beyond parser/transform-matrix checks and assert rendered pixels for `preserveAspectRatio="xMinYMid slice"`.
- A 2:1 viewBox fills a square tile; the expected pixels verify the scaled child appears in the visible slice and does not leak across tile boundaries. Regression-authored, not runtime-verified; reference-renderer comparison remains outstanding.


### Pattern slice four-edge clipping inventory (2026-12-15)

The dedicated tile-edge regressions now cover all four boundaries:

| Tile edge | Regression | Oracle |
|---|---|---|
| Left | `TestPatternViewBoxSliceClipsAtLeftTileEdge` in `pattern_viewbox_slice_left_top_edges_test.go` | Child crosses the left edge; only the in-tile column is painted in each repeated tile. |
| Right | `TestPatternViewBoxRightAlignedSliceClipsAtTileEdge` in `pattern_viewbox_slice_alignment_clip_test.go` | Right-aligned content crosses the right edge; visible columns repeat without painting into the next tile's transparent area. |
| Top | `TestPatternViewBoxSliceClipsAtTopTileEdge` in `pattern_viewbox_slice_left_top_edges_test.go` | Child crosses the top edge; only the in-tile row is painted at each tile origin. |
| Bottom | `TestPatternViewBoxVerticalSliceClipsAtTileEdge` in `pattern_viewbox_vertical_slice_clip_test.go` | Bottom-aligned content crosses the bottom edge; only the final in-tile row is painted. |

The fixture inventory is complete at source level, not runtime-verified. Next acceptance work is to run these focused tests and the full Go suite when a checkout-capable environment is available, then compare the deterministic slice/Mask/Filter fixtures with a named independent renderer. No renderer parity or Phase 1 acceptance is claimed by this inventory update.


### Pattern implementation source traceability audit (2026-12-15)

This table maps the current implementation path to the relevant SVG 2 Pattern behavior. It is a source-level trace, not proof of complete specification conformance.

| Concern | Implementation entry point | Current behavior / boundary | Existing focused evidence |
|---|---|---|---|
| Pattern template attributes and shadow content | `resolvePatternDefinition` (`pattern.go`) | Independently copies the nine SVG Pattern template attributes from the nearest valid local Pattern; own drawable children take precedence, descriptive-only children permit recursive shadow-content inheritance. | `pattern_href_multilevel_inheritance_test.go`, `pattern_href_multilevel_attribute_overrides_test.go`, `pattern_href_descriptive_children_inheritance_test.go` |
| href precedence and safe traversal | `resolvePatternDefinition` | Unprefixed `href` is authoritative when present; XLink is fallback only when it is absent. Local Pattern references are depth- and cycle-bounded. External/non-local references are not fetched. | `pattern_href_precedence_test.go`, `pattern_href_whitespace_fallback_test.go`, `pattern_href_reference_depth_test.go`, `pattern_href_three_node_cycle_test.go` |
| Pattern initial coordinate modes | `buildPatternTile` | Missing `patternUnits` defaults to `objectBoundingBox`; missing `patternContentUnits` defaults to `userSpaceOnUse`; missing x/y/width/height resolve to zero and zero-size tiles are rejected. | `pattern_href_initial_values_test.go`, `pattern_href_invalid_reference_test.go` |
| Tile/content coordinate separation | `contentTransformForTarget`, `contentTransformForTile`, `sampleWithBounds` | Tile units and content units are mapped separately; object-bounding-box mappings require finite, positive target bounds. Pattern transform participates in tile sampling, not child-content coordinate mapping. | `pattern_context_transform_test.go`, `pattern_transform_coordinate_system_test.go`, `pattern_object_bbox_transform_order_test.go` |
| viewBox and preserveAspectRatio | `patternViewBoxTransform`, `buildPatternTile` | Validates a four-number positive viewBox and alignment/mode grammar; computes meet/slice/none mapping and rejects non-finite matrices. A specified viewBox overrides patternContentUnits for content mapping. | `pattern_viewbox_geometry_test.go`, `pattern_viewbox_preserve_aspect_ratio_test.go`, `pattern_viewbox_content_units_override_test.go`, `pattern_href_multilevel_viewbox_render_test.go` |
| Pattern transform and bounded inline CSS | `buildPatternTile`, `sampleWithBounds` | Parses presentation `patternTransform` or inline `style` transform; inline style is handled as a higher-priority declaration in the implemented bounded cascade. This is not a general CSS cascade engine. | `pattern_transform_composition_test.go`, `pattern_css_transform_important_test.go`, `pattern_href_css_transform_test.go` |
| Percentage tile geometry | `parsePatternCoordinateInViewport`, `sampleWithBounds` | User-space percentage coordinates can be deferred to the active viewport during sampling. | `pattern_nested_viewport_xy_percent_test.go`, `pattern_multi_use_viewport_test.go` |
| Tile clipping and resource lifecycle | `buildPatternTile`, contextual tile builders, `patternContextCache` | Raster surfaces are budgeted; tile/context cache ownership has explicit release paths. Four-edge Slice fixtures and composition fixtures exist, but runtime and renderer parity evidence is pending. | `pattern_tile_overflow_clip_test.go`, `pattern_context_cache_lifetime_test.go`, `pattern_viewbox_slice_clip_path_composition_test.go`, `pattern_viewbox_slice_mask_composition_test.go`, `pattern_viewbox_slice_filter_composition_test.go` |

#### Explicit compatibility boundaries

- Template lookup is local-fragment-only; no network retrieval or external document loading is implemented.
- The inline CSS handling described above is a bounded transform-specific path, not full CSS parsing, selector matching, inheritance, cascade layers, or computed-style conformance.
- Source inspection and authored regressions do not establish pixel equivalence with browsers or other SVG renderers.
- SVG feature support outside the mapped Pattern paths must be assessed independently; this table does not imply complete SVG 1.1 or SVG 2 conformance.

#### New coordinate-origin regression

- Added `TestPatternViewBoxTransformAccountsForNonZeroViewBoxOrigin` to `pattern_viewbox_geometry_test.go`.
- The test checks exact affine matrices for non-zero viewBox minX/minY under meet alignment, slice alignment, and `preserveAspectRatio="none"`. This isolates source-origin subtraction from alignment offsets and independent axis scaling.
- Regression authored and source-reviewed; execution remains pending.


#### Rendered non-zero viewBox origin with Pattern transform

- Added `TestPatternViewBoxNonZeroOriginComposesWithPatternTransform` in `pattern_viewbox_nonzero_origin_render_test.go`.
- The fixture uses `viewBox="10 20 4 2"`, places child geometry relative to that non-zero source origin, and translates the Pattern tile lattice. Exact pixel assertions check that viewBox content mapping and Pattern tile placement remain separate coordinate operations.
- Regression-authored and source-reviewed; runtime execution and independent renderer comparison remain pending.


#### Viewport percentage resolution boundaries (2026-12-15; corrected after SVG 2 coordinate review)

- `parsePatternCoordinateInViewport` now resolves userSpaceOnUse x/width percentages from the active viewport's viewBox width and y/height percentages from its viewBox height. The resulting percentage is already a user-coordinate value; the viewBox minimum is applied by the viewport transform and must not be added again.
- Removed the previous positional-coordinate origin addition, which incorrectly shifted Pattern x/y percentages for non-zero viewBox origins.
- Updated `pattern_viewport_percentage_resolution_test.go` to assert extent-only resolution for both positional coordinates and lengths, including negative and fractional percentages, independent horizontal/vertical extents, and invalid-context/syntax rejection.
- Updated nested viewport, transformed, skewed, and meet/slice rendered fixtures to use the corrected non-zero-origin coordinate mapping.
- Basis: SVG 2 Coordinates §8.9 states that x/width percentages use the viewport's viewBox width in user units and y/height percentages use its viewBox height; it does not add the viewBox minimum to the resulting coordinate. See https://www.w3.org/TR/SVG/coords.html#Units.
- Code and expected pixels are updated, but Go execution and independent renderer comparison remain pending.


#### Percentages under transformed nested SVG viewports (2026-12-15)

- Added `pattern_transformed_nested_viewport_percent_render_test.go` with `TestPatternPercentagesResolveBeforeAncestorViewportTransform`.
- The fixture combines non-zero nested viewBox origin, percentage x/y/width/height, user-space Pattern content, and ancestor translation plus non-uniform-free scale. Exact pixel assertions check the repeated tile origins and content gaps after the viewport transform; full edge scans verify clipping remains in transformed device bounds.
- Regression authored and source-reviewed; runtime execution and independent-renderer comparison remain pending.


#### Skewed nested viewport percentage rendering (2026-12-15)

- Added `pattern_skewed_nested_viewport_percent_render_test.go` with `TestPatternPercentagesRenderInsideSkewedNestedViewport`.
- The fixture combines non-zero nested viewBox origin, percentage Pattern tile geometry, user-space content, and an ancestor `skewX(15)` transform. It checks repeated mark interiors, tile gaps, and pixels outside the transformed viewport parallelogram.
- Regression authored and documented; execution and reference-renderer parity remain pending.


#### Nested viewBox meet/slice percentage rendering (2026-12-15)

- Added `pattern_nested_viewport_percent_meet_slice_render_test.go` with `TestPatternPercentagesWithNestedViewBoxMeetAndSlice`.
- The paired render fixtures use a non-zero-origin 16x8 viewBox in a 16x12 nested viewport and percentage-based Pattern tile geometry. `xMidYMid meet` checks the vertical letterbox mapping; `xMidYMid slice` checks the centered horizontal crop and scaled tile period.
- Both cases assert mark interiors, tile gaps, and that Pattern paint remains inside the nested SVG viewport. Tests are authored but have not been executed; independent renderer comparison remains pending.


#### Related viewport percentage consumer audit (2026-12-15)

- Reviewed `nestedSVGLength` and `markerReferenceCoordinate`: both convert percentages from the relevant extent without adding a non-zero source/viewBox origin. No matching double-origin defect was found in those paths.
- Added `nested_svg_percentage_nonzero_parent_viewbox_test.go` with `TestNestedSVGPercentageOriginDoesNotAddParentViewBoxMinimum` to lock the nested-SVG x/y percentage behavior under a non-zero parent viewBox.
- The mask userSpaceOnUse percentage path uses target bounds as its base and was not changed; it needs a separate specification and behavior review rather than being folded into this Pattern correction.
- Runtime execution remains pending.


#### Related userSpaceOnUse mask percentage audit (2026-12-15)

- Corrected an adjacent mask-region issue found during viewport percentage review: explicit x/width and y/height percentages now resolve against the active viewport extents, not the painted target bounds.
- Corrected the default userSpaceOnUse mask region to use the active viewport's -10%/-10%/120%/120% defaults.
- Added `mask_user_space_percentage_region_test.go` for explicit, default, and nested non-zero-viewBox region behavior. This is adjacent SVG viewport coverage and does not change the Pattern feature matrix.
- Source and regression files are committed; execution and reference-renderer comparison remain pending.


#### Related Filter Effects viewport coordinate audit (2026-12-15)

- Corrected `filterUnits="userSpaceOnUse"` region percentages and defaults to use the active viewport coordinate system. x/y percentages no longer add the non-zero viewBox minimum; width/height use the corresponding viewport extent.
- Preserved `objectBoundingBox` region behavior.
- Added `filter_user_space_region_percentage_test.go` for non-zero viewBox transform, viewport-relative default region, and objectBoundingBox regression coverage.
- This is adjacent SVG filter correctness work and does not change the Pattern feature matrix. Runtime and independent-renderer verification remain pending.


#### Filter primitive percentage coordinate follow-up (2026-12-15)

- Corrected explicit `primitiveUnits="userSpaceOnUse"` percentages to use active viewport width/height extents, without adding target bounds minima to x/y. `objectBoundingBox` behavior remains target-relative.
- Added `filter_primitive_user_space_percentage_test.go` with non-zero viewBox transform and objectBoundingBox regression cases.
- Primitive subregion default propagation is not yet implemented: it requires tracking the subregions of referenced inputs and the Filter Effects §9.4 special cases. This work remains open and is not included as completed Pattern coverage.
- Go runtime tests and independent renderer comparison remain pending.


#### Filter primitive input-subregion tracking (2026-12-15)

- Added tracking for current and named-result subregions during filter execution.
- Added input-subregion union/default selection for named inputs, SourceGraphic/SourceAlpha, multi-input primitives, feMerge nodes, input-independent primitives, and feTile.
- Fully omitted primitive region attributes now use the derived input subregion instead of always using the filter region.
- Added `filter_primitive_input_subregion_test.go` with six focused cases.
- Partial explicit primitive region attributes still need coordinate-space-aware per-component defaults. Runtime Go tests and independent renderer comparisons remain pending; this adjacent Filter work does not complete Pattern acceptance.


### Minimum toolchain update (2026-12-15)

- The module minimum has been lowered from Go 1.27.0 to Go 1.23.0 by project decision. The Actions workflow derives its version from `go.mod`.
- Earlier Go 1.27 references in this checklist are historical notes; current test execution should use Go 1.23.0 or newer.
- Run the Pattern focused suite and fuzz seed corpus with Go 1.23.2, then complete the full-suite and independent-renderer gates. Coverage entries remain unverified until executed.


### Go 1.23 compatibility inventory follow-up (2026-12-15)

- Current repository tree contains 553 Go files: 16 production files and 537 test files. All 16 production files were reviewed for known post-1.23 APIs; targeted repository searches for Go 1.24+ standard-library and testing additions returned no matches.
- CI setup is version-file based (`go-version-file: go.mod`) and therefore follows the new Go 1.23.0 minimum.
- This is not a compile result for the 537 test files. Go 1.23.2 test execution, vet, race checks, and independent renderer comparisons remain unexecuted due to unavailable repository checkout/network access.


#### Transformed Marker host Pattern context isolation (2026-12-15)

- Added `pattern_marker_context_transformed_host_render_test.go`.
- Exercises two disjoint Marker hosts under translation plus non-uniform x-scale, all four Pattern tile/content coordinate combinations, and both `context-fill` and `context-stroke`.
- Reverses host declaration order and compares the complete output raster; separately checks each transformed Marker viewport for painted Pattern samples and transparent tile gaps.
- This is transformed-host/cache-isolation coverage, not yet an absolute phase oracle for the mixed-unit combinations. Focused/full Go execution, vet, and independent-renderer comparison remain required. Status: regression-authored — unverified.


#### Absolute affine Pattern phase sampler oracle (2026-12-15)

- Added `pattern_marker_context_absolute_phase_test.go`.
- Tests exact opaque-band and transparent-gap sample locations for `userSpaceOnUse` and `objectBoundingBox` coordinate modes.
- Composes a rotated/sheared, non-uniform host transform with a non-commuting Pattern transform; the object-bounding-box case also uses a non-origin target bounding box.
- These tests directly verify Pattern sampler coordinate inversion and phase. They are not end-to-end Marker context-paint tests; rendered Marker fixtures for mixed units and both context channels remain required. Focused/full Go execution, vet, and independent renderer comparison remain pending. Status: regression-authored — unverified.


#### Transformed negative fractional Marker Pattern periodicity (2026-12-15)

- Added `pattern_marker_context_transformed_negative_phase_render_test.go`.
- Covers both `context-fill` and `context-stroke` with negative fractional Pattern origins, fractional tile dimensions, and composed translate/rotate/skew/non-uniform-scale host transforms.
- Asserts byte-identical output when the Pattern origin shifts by exactly one tile period, and rejects an all-transparent fixture.
- This is a periodicity invariant, not an absolute mixed-unit tile-phase oracle. Focused/full Go execution, vet, race checks, and independent renderer comparison remain pending. Status: regression-authored — unverified.


#### Transformed mixed-unit Marker Pattern periodicity (2026-12-15)

- Added `pattern_marker_context_transformed_mixed_unit_phase_render_test.go`.
- Covers both mixed `patternUnits`/`patternContentUnits` combinations, both context-paint channels, and composed affine host transforms.
- Asserts byte-identical complete rasters for origins exactly one tile period apart and confirms visible red Pattern paint exists.
- Limitation: this remains a periodicity invariant rather than an absolute per-host phase oracle; the transparent-pixel scan is global and can include the exterior canvas. Exact transformed viewport band/gap coordinates and focused/full Go execution, vet, and independent renderer comparison remain pending. Status: regression-authored — unverified.


#### Transformed Marker context paint with mixed-unit Pattern href chains (2026-12-15)

- Added `pattern_marker_context_transformed_href_mixed_units_render_test.go`.
- Covers both mixed Pattern coordinate modes, `context-fill` and `context-stroke`, negative fractional Pattern origin, and composed affine host transforms.
- Compares full pixel buffers for direct base Pattern references against equivalent two-level attribute-free href chains.
- This validates href inheritance equivalence in transformed Marker context paint, but does not establish absolute per-host tile phase or clipping behavior. Focused/full Go execution, vet, race checks, and independent renderer comparison remain pending. Status: regression-authored — unverified.


#### Nearest Pattern transform inheritance through transformed Marker context paint (2026-12-15)

- Extended `pattern_marker_context_transformed_href_mixed_units_render_test.go`.
- Base Pattern uses `patternTransform="translate(1 0)"`; the middle href node overrides it with `translate(2 0)`; the leaf inherits the nearest value.
- Both mixed coordinate modes and both `context-fill` / `context-stroke` channels compare complete rasters against a direct Pattern with the effective transform.
- This covers nearest-definition transform override propagation in transformed Marker context paint, not absolute phase or clipping-edge behavior. Go execution, vet, race, and independent-renderer comparison remain pending. Status: regression-authored — unverified.


#### Leaf-level Pattern transform override through transformed Marker context paint (2026-12-15)

- Extended `pattern_marker_context_transformed_href_mixed_units_render_test.go`.
- Three-level chain declares `translate(1 0)` at base, `translate(2 0)` at middle, and `translate(3 0)` at leaf.
- Tests both mixed Pattern coordinate modes and both Marker context-paint channels; complete rasters are compared against a direct Pattern with the effective leaf transform.
- Together with the middle-level override case, covers nearest-definition transform precedence at two inheritance depths. Absolute per-host phase samples, viewport clipping-edge controls, Go execution, vet, race, and independent-renderer comparison remain pending. Status: regression-authored — unverified.


#### Transformed mixed-unit href Pattern paint and Marker viewport overflow (2026-12-15)

- Added `TestTransformedMixedUnitHrefPatternContextPaintRespectsMarkerOverflow` in `pattern_marker_context_viewport_clip_render_test.go`.
- Covers both mixed coordinate modes, `context-fill` and `context-stroke`, an attribute-free href-derived Pattern, and a composed translate/rotate/skew/non-uniform-scale host transform.
- Requires default Marker overflow to match explicit `hidden`; requires `visible` to change the complete raster.
- This is an integration-level clipping control, not an exact exterior-edge pixel oracle. Absolute transformed phase samples and runtime/reference-renderer verification remain pending. Status: regression-authored — unverified.


#### Pattern transform href precedence under transformed Marker clipping (2026-12-15)

- Added `TestTransformedMarkerHrefPatternTransformOverrideRespectsViewportOverflow`.
- Combines two mixed Pattern coordinate modes, both context-paint channels, base/middle/leaf `patternTransform` precedence, transformed Marker host geometry, and an oversized Marker child.
- Requires direct effective-transform and href-chain renders to match with hidden overflow; default must match hidden; visible must change the raster.
- This is an integration equivalence/control test, not an absolute phase or exact exterior-edge pixel oracle. Go execution, vet, race, and independent-renderer comparison remain pending. Status: regression-authored — unverified.


#### Axis-aligned transformed Marker exterior-strip oracle (2026-12-15)

- Added `TestAxisAlignedTransformedHrefMarkerClipsExactExteriorStrips`.
- Exercises both mixed Pattern coordinate modes and both context-paint channels through a two-level href chain.
- Under a non-uniform host x-scale, the expected Marker viewport is `[10,18) × [5,9)`; every pixel in the known exterior strip `[8,10) × [5,9)` must remain transparent with hidden overflow.
- The same strip must contain painted pixels with visible overflow, while the viewport interior must contain opaque red Pattern paint.
- This is an exact-coordinate clipping check, not yet an absolute alternating tile band/gap phase oracle. Go execution, vet, race, and independent-renderer comparison remain pending. Status: regression-authored — unverified.


#### Pattern SVG 1.1 clip cascade raster matrix (2026-12-18)

- Added TestPatternSVG11ClipCascade to the existing pattern_test.go.
- Covers presentation-attribute clip, stylesheet override, inline-style precedence, and custom-property substitution.
- Checks interior and exterior pixels on the same Pattern tile to distinguish the clipped and un-clipped right half.
- Source path audit confirms the Pattern computed clip value is applied after child rendering in both contextual cached-tile and ordinary tile construction paths.
- Runtime execution and independent SVG renderer comparison remain pending. Status: regression-authored / source-reviewed / unverified.


#### Pattern clip CSS-wide cascade and viewBox coordinates (2026-12-18)

- Extended TestPatternSVG11ClipCascade in the existing pattern_test.go.
- initial, unset, and revert cases assert that Pattern clip returns to the un-clipped auto behavior rather than retaining the presentation attribute.
- revert-layer with no lower author-layer value asserts fallback to the presentation attribute.
- A viewBox case checks that clip bounds are evaluated in Pattern content user coordinates and transformed into tile pixels.
- All cases use the existing raster pixel oracle and remain in the existing test file.
- Go execution and independent renderer comparison remain pending. Status: regression-authored / unverified.


#### Pattern clip preserveAspectRatio and patternTransform regressions (2026-12-18)

- Added a non-square viewBox plus xMinYMin meet case to TestPatternSVG11ClipCascade, checking clip mapping after viewBox alignment.
- Added a translated patternTransform case to check tile placement separately from content-coordinate clipping.
- Both cases remain grouped in the existing pattern_test.go file and use the existing raster pixel oracle.
- The transformed tile phase expectation is authored but not runtime-verified; do not treat it as a passing conformance result until executed. Independent renderer comparison remains pending.


#### Pattern clip slice/none and contextual tile coverage (2026-12-18)

- Added `preserveAspectRatio="slice"` coverage for clip masking after viewBox overflow alignment.
- Added `preserveAspectRatio="none"` coverage for independent horizontal and vertical viewBox scaling.
- Extended the existing fixture with tile/content unit overrides and added a contextual Pattern clip case (`objectBoundingBox` / `userSpaceOnUse`).
- All scenarios remain in `TestPatternSVG11ClipCascade` in `pattern_test.go`.
- Runtime execution and independent SVG renderer comparison remain pending; the contextual and transform-phase pixel expectations are not yet verified.


#### Pattern href geometry and transform inheritance (2026-12-18)

- Confirmed the template attribute list contains `viewBox`, `preserveAspectRatio`, and `patternTransform`.
- Extended the existing multi-level resolver test to assert nearest-definition selection across these properties in one chain.
- Kept the test in `pattern_test.go`; no new test file added.
- Execution, formatting, and independent SVG renderer comparison remain pending.


#### Empty SVG 2 href suppresses XLink fallback (2026-12-18)

- Added a multi-namespace resolver regression: `href=""` coexists with `xlink:href="#base"`.
- Asserted no template width is inherited and the local drawable child remains selected.
- Added to existing `pattern_test.go`; no new test file.
- Runtime execution and independent SVG conformance comparison remain pending.


#### Self-contained Pattern with cyclic optional href (2026-12-18)

- Added a test where every template attribute and local drawable child is present while `href` participates in a two-node cycle.
- Asserted local attributes and child identity survive resolution; the optional cycle must not invalidate a self-contained definition.
- Kept the test in `pattern_test.go`.
- Runtime execution and external conformance comparison remain pending.



#### Pattern computed opacity cascade (2026-12-19)

- Source audit found that Pattern opacity was read directly from the presentation attribute even though the shared style system already resolves the CSS opacity cascade. This bypassed stylesheet, inline-style, CSS-wide keyword, and custom-property declarations for the Pattern paint server.
- Updated `patternContentBaseStyle` to preserve the computed Pattern opacity separately while resetting child opacity to the non-inherited initial value. `buildPatternTile` now applies that computed value once to the completed paint server.
- Added `TestPatternOpacityUsesComputedCSSCascade` to existing `pattern_test.go`, covering presentation-attribute baseline, inline override, stylesheet override, and custom-property percentage value. No new test file.
- **Status:** source change and regression committed; gofmt, focused/full Go execution, vet, race, and independent renderer comparison pending. Regression-authored / runtime-unverified; not accepted.



#### Pattern opacity CSS-wide keywords and importance (2026-12-19)

- Extended `TestPatternOpacityUsesComputedCSSCascade` in existing `pattern_test.go` with important stylesheet versus normal inline declaration, `initial`, non-inherited `unset`, and `revert-layer` falling back to the presentation attribute.
- This validates that the newly connected computed opacity path retains the generic CSS cascade's winner/rollback semantics; all new cases are authored but unexecuted.
- **Status:** regression inventory extended; runtime, vet, race, and reference-renderer checks pending. Not Accepted.



#### Explicit inherited Pattern opacity (2026-12-19)

- A follow-up source audit found that the Pattern-definition collector reset each ancestor's computed opacity before descending. That is correct for ordinary non-inherited opacity behavior, but it erased the parent computed value needed by an explicit `opacity: inherit` on a referenced Pattern.
- Removed that premature reset from the definition-collection context. `styleFor` continues to reset opacity for ordinary descendants and only copies the parent value for an explicit `inherit` keyword.
- Added `TestPatternOpacityExplicitInheritUsesDefinitionParent` to existing `pattern_test.go`, using a Pattern under `defs opacity="0.5"` and asserting approximately 50% alpha.
- **Status:** source and regression committed; execution, vet, race, and independent renderer comparison pending. Not Accepted.



#### Pattern opacity immediate-parent inheritance (2026-12-19)

- Audited existing Pattern tests before adding more coverage: the suite already contains nested Pattern opacity composition, Pattern opacity combined with ancestor Group opacity, and href-derived Pattern opacity inheritance/override. These were retained rather than duplicated.
- Added `TestPatternOpacityInheritUsesImmediateDefinitionParent` to existing `pattern_test.go`: a Pattern nested under an opacity-0.5 `defs` and an ordinary Group explicitly inherits from that immediate Group. Since Group opacity is non-inherited and the Group has no declaration, the Pattern must compute to initial opacity (1), not 0.5.
- This complements `TestPatternOpacityExplicitInheritUsesDefinitionParent` and guards against accidentally propagating opacity through intermediate ancestors.
- **Status:** regression committed; runtime, vet, race, and independent renderer checks pending. Not Accepted.



#### href-derived Pattern CSS opacity (2026-12-19)

- Source review confirmed SVG Pattern href templating copies only the defined template attributes; presentation attributes and style declarations on the derived Pattern remain its own declarations.
- Added `TestPatternHrefDerivedOpacityUsesComputedCSSCascade` to existing `pattern_test.go`, covering both derived inline style and a stylesheet ID selector overriding a template Pattern's 50% opacity with 25%.
- This guards against accidentally taking opacity from the template Pattern or bypassing the derived Pattern's computed style. Regression is committed but unexecuted; not Accepted.



#### href-derived Pattern custom-property opacity (2026-12-19)

- Extended `TestPatternHrefDerivedOpacityUsesComputedCSSCascade` in existing `pattern_test.go` with a stylesheet custom property declared on `:root` and consumed by the derived Pattern's ID selector.
- The case ensures custom-property substitution is resolved in the derived Pattern's own style context rather than inherited from the template's opacity. Expected final alpha is approximately 64 (25%).
- Regression source committed; execution and independent renderer comparison remain pending. Not Accepted.



#### href-derived Pattern opacity invalid-variable behavior (2026-12-19)

- Extended the existing derived Pattern opacity cascade table with two computed-value cases: a defined custom property whose token is invalid for opacity (expected initial opacity 1), and a missing custom property with a valid `var()` fallback (expected 25%).
- These cases distinguish invalid-at-computed-value handling from valid fallback substitution on a derived paint server.
- Test source committed; runtime validation remains pending. Not Accepted.



#### href-derived Pattern CSS-wide rollback (2026-12-19)

- Extended `TestPatternHrefDerivedOpacityUsesComputedCSSCascade` with CSS-wide rollback cases on the derived Pattern: `revert-layer` exposes the derived Pattern's own presentation opacity (25%), while `revert` returns to the initial opacity (100%).
- Fixtures deliberately use the derived Pattern's `opacity` presentation attribute rather than inline style, so the rollback expectations match cascade precedence.
- **Status:** test source committed; execution and reference-renderer checks pending. Not Accepted.


## Current-main acceptance checkpoint — 2026-12-20 (HEAD bfd84f5)

- Current branch inventory contains only `main`; inspected HEAD is `bfd84f5e37e46c32ae32bfb0953647b638c98a8b`.
- Exact-head Actions push run #17747 (ID `50537426829`) is pending and exposes zero jobs. Commit status reports pending with zero checks. The preceding docs runs #17745 and #17746 were cancelled with empty job lists; no Test/Vet step began.
- The active workflow retains `go test ./...` and `go vet ./...`; concurrency is configured with `cancel-in-progress: false`. No repository-side cause for runner allocation/cancellation has been established. No workflow dispatch or retry is claimed.
- This is an infrastructure execution gap, not a passing CI result and not a reproduced source failure. Local Go execution and independent-renderer comparisons are unavailable in this remote-only session.
- **Phase 1 remains OPEN.** Regression inventory is not runtime acceptance. Keep every affected Pattern clause unaccepted until focused and full tests, vet/race where applicable, clause review, and named/versioned independent-renderer comparisons are recorded.
- Supersedes stale references in earlier entries to run #17234 as the current queued gate. Historical run notes remain historical evidence only.


## Current-main acceptance checkpoint — 2026-12-20 (HEAD a3743f7)

- Branch inventory contains only `main`; current HEAD is `a3743f703d9c7d4b65b561d65f1e12181d17df0d`.
- Exact-head push Actions run #17751 (ID `50537653952`) is pending and exposes zero jobs. Commit status is pending with zero reported checks. No Test/Vet step has started.
- The active workflow still defines `go test ./...` and `go vet ./...`, with `cancel-in-progress: false`. The recent exact-head history shows #17747–#17750 pending/cancelled without jobs; no step log exists to identify a code defect.
- No manual dispatch or rerun is claimed. The available GitHub action surface in this session does not expose workflow dispatch; the absence of jobs is an execution/infrastructure gap, not passing evidence.
- All regression inventory rows remain authored/source-level evidence until executed. Pattern Phase 1 remains **OPEN**; no SVG 1.1 clause is newly accepted and no global coverage percentage is claimed.
- Supersedes the old #17234 / #17747 current-gate wording above; those run references remain historical only.


## Exact-main CI checkpoint — 2026-12-20 (HEAD ed6a0f4)

- Current main HEAD: `ed6a0f41c14432087e4da5956e3be0940cefb5be`; branch inventory contains only `main`.
- Exact-head push run #17754 (ID `50537760327`) is pending with zero jobs and zero reported commit checks. Recent #17747–#17753 runs were cancelled without jobs. No Test/Vet log exists.
- The workflow still defines `go test ./...` and `go vet ./...`; no workflow dispatch operation is available in this session. No dispatch/retry is claimed.
- Pattern Phase 1 remains **OPEN**. Implementation and regression inventory are not acceptance evidence until tests execute, normative review completes, resource/race checks pass, and independent-renderer comparison is recorded.
- This checkpoint supersedes earlier current-run references in this document; historical run IDs remain historical. No SVG 1.1 coverage percentage is increased.


## Exact-main checkpoint — XML Base / IRI audit (2026-12-20)

- Current main HEAD: `abea51bb9450ec932dacf9c5122e06744b08e1c8`; only branch is `main`. Exact-head Actions #17758 (ID `50537993273`) remains pending with zero jobs and zero commit checks.
- Source review confirms parser preservation of per-element `xml:base`, but no effective inherited base-URI computation. Local references use document IDs; relative/external paint IRIs remain unresolved and SVG 2 fallback paint is retained. No generic external SVG document loader was found in the audited consumers.
- This is not a passing validation result. No Go tests, vet, race, or independent renderer comparison executed. Pattern Phase 1 remains **OPEN**; SVG Text remains gated; no clause acceptance or coverage percentage is increased.
- Next: specify URI/base-resolution and resource-loader security boundaries before implementation. Keep external loading disabled by default.

## L2350 — XML Base implementation and test-inventory correction (2026-12-20)

- Re-inspected `uri.go` and `svg2image.go`: `assignEffectiveBaseURIs` is already called after parsing, inherits and resolves per-element `xml:base`, preserves the input document identity, and does not perform I/O. URI consumers classify same-document fragments separately from external references.
- Corrected the earlier source-audit conclusion: inherited effective-base computation is implemented; the remaining boundary is external resource loading (intentionally disabled), not absence of XML Base support.
- Added direct tree-level tests to the existing `reference_test.go` for absolute document base plus nested relative bases, relative bases without a document identity, and malformed whitespace-bearing `xml:base` values.
- Added end-to-end `Render` regressions using `Options.BaseURI`: a same-document relative XML Base still resolves `<use href="#shape">`, while a different effective resource base must not incorrectly resolve the fragment against the current document's ID map.
- **Evidence status:** tests authored only. No local Go execution is available in this remote editing workflow; exact-main Actions is still pending/no jobs. Do not mark these tests as passed or advance conformance percentages.
- **Security boundary:** external URI references remain classified but are not fetched. Any future loader requires an explicit policy for schemes, origins, redirects, size/time budgets, decompression, recursion, and data URI limits before implementation.
