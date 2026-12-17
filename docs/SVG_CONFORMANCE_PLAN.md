# SVG Specification Coverage Plan

This plan defines an evidence-driven path toward broad SVG 1.1 and SVG 2 coverage. It is a planning and audit document, not a claim of conformance. “100%” is a long-term target for the explicitly selected static-rendering profile; interactive, animated, script-driven, external-resource-dependent, and other out-of-profile features must be listed as deliberate exclusions rather than silently counted as supported.

## Scope and conformance rules

- Primary baseline: SVG 1.1 Second Edition rendering behavior, with SVG 2 additions tracked separately.
- Target profile: deterministic, static SVG rendering to raster images using Go standard library only.
- Preserve the public Go API and existing fail-closed behavior for unsupported or unsafe input.
- Do not fetch external documents, images, fonts, stylesheets, or entities implicitly. Any future external-resource support requires explicit limits and policy.
- A feature is not covered merely because a parser accepts its syntax. Each matrix row needs implementation traceability, focused positive and negative tests, resource-boundary tests where applicable, and pixel/reference evidence where rendering semantics are involved.
- Keep authored tests, executed tests, and independent-renderer parity as separate evidence states.

## Coverage status vocabulary

| Status | Meaning |
|---|---|
| Not audited | No clause-level implementation review has been recorded. |
| Planned | Work is scoped but no implementation evidence is claimed. |
| Implemented — unverified | Source and regression fixtures exist; local execution is outstanding. |
| Executed | Focused and full Go checks have actually run successfully. |
| Reference-compared | Canonical fixtures were compared with a named renderer/version and documented tolerances. |
| Accepted | Normative review, tests, resource limits, and reference comparison are complete for the stated scope. |
| Excluded | Explicitly outside the static renderer profile, with a documented reason and deterministic behavior. |

## Workstreams and sequence

### S0 — Build the normative feature inventory

1. Create a clause/feature matrix from SVG 1.1 chapters and relevant SVG 2 chapters.
2. Map each element, attribute family, presentation property, coordinate rule, paint server, clipping/masking/filtering rule, and reference mechanism to source entry points and tests.
3. Distinguish parser support, computed-value support, geometry support, raster behavior, and composition behavior.
4. Record unsupported, partially supported, and intentionally excluded items; do not infer coverage from README summaries.
5. Add a reproducible report format so coverage changes can be reviewed commit-by-commit.

**Exit criteria:** every in-scope normative feature has a row, an evidence pointer or an explicit gap, and an owner workstream. No percentage is published until the denominator and exclusions are defined.

### S1 — Core document, geometry, and coordinate semantics

Audit XML/document handling, root viewport sizing, viewBox, preserveAspectRatio, nested svg, lengths/units/percentages, transforms, path grammar, shape geometry, fill rules, stroke geometry, markers, and use shadow-tree behavior.

Priority gaps: cross-feature coordinate interactions, malformed numeric input, reference-depth boundaries, zero/degenerate geometry, transformed clipping, and consistency between analytical bounds and raster bounds.

**Exit criteria:** clause-linked positive/negative tests, bounded parser behavior, transformed/nested viewport pixel fixtures, and reference comparison for canonical geometry cases.

### S2 — Styling and paint model

Audit presentation attributes, inline style parsing, inheritance, currentColor, CSS-wide keywords, paint order, fill/stroke opacity, group opacity, color interpolation, gradients, patterns, and context paints.

Priority gaps: clearly document the supported CSS subset; test cascade precedence only where implemented; cover paint-server inheritance, invalid references, cycles, and composition with markers, masks, clips, and filters.

**Exit criteria:** each supported property has a computed-value and rendered-output test; unsupported stylesheet features fail or are ignored only where the specification requires, with behavior documented.

### S3 — Text and font subsystem

Use docs/TEXT_LAYOUT_PLAN.md as the implementation plan. Audit text content, whitespace processing, positioning lists, text anchoring, baseline behavior, text paths, glyph advances, font selection, and missing-glyph behavior. Keep font loading deterministic and bounded; do not add a third-party runtime dependency without an explicit design decision.

**Exit criteria:** documented font abstraction, deterministic fallback policy, text-layout fixtures, and independent renderer comparisons for the supported font profile.

### S4 — Clipping, masking, markers, and compositing

Audit clipPath, clip-rule, mask region/content units, mask type, marker geometry/orientation/units, isolated groups, opacity, and effect ordering. Cross-product tests should cover nested transforms/viewports and failure rollback without exploding into an unbounded test matrix.

**Exit criteria:** normative coordinate mapping and compositing order reviewed; resource budgets and cleanup tested on success and failure; representative combined-effect fixtures reference-compared.

### S5 — Filter Effects and SVG 1.1 background inputs

Continue the open work in docs/ENABLE_BACKGROUND_ACCEPTANCE.md and the Filter Effects sections of docs/ROADMAP.md. Track every primitive separately, including input subregions, primitive subregions, units, color spaces, named results, invalid inputs, and allocation limits. Keep DiffuseLighting/SpecularLighting reference results distinct from source-level fixtures.

**Exit criteria:** each implemented primitive has a complete input/region/color-space matrix, executed Go validation, and named reference-renderer comparisons. BackgroundImage/BackgroundAlpha remain a separately gated SVG 1.1 compatibility slice.

### S6 — Embedded images, external resources, and security profile

Audit image, feImage, data URIs, MIME sniffing, decoded dimensions, byte/pixel budgets, fragment references, and external-resource rejection. Document the intentional absence of network loading and external document resolution.

**Exit criteria:** accepted formats and failure modes are explicit; malformed and oversized payloads are bounded; internal fragment rendering preserves caller scope and cache isolation.

### S7 — Animation, interaction, accessibility, and non-rendering semantics

Classify SVG features that cannot be represented by a single static raster output, including animation, scripting, event handling, links, cursor behavior, and accessibility metadata. Mark them as excluded from the static-rendering profile unless a separately scoped deterministic interpretation is designed.

**Exit criteria:** every exclusion is explicit and tested for deterministic handling; no unsupported active content is executed.

## Immediate execution order

1. Keep the current Pattern acceptance and Lighting/Background-input tracks open until their documented execution and reference-renderer gates are met; fixture inventory alone is not acceptance.
2. Start S0 with a machine-reviewable feature inventory based on the actual parser and renderer dispatch paths, not README claims.
3. For each uncovered feature, choose the smallest normative slice that can be implemented end-to-end with tests in one or more independently reviewable commits.
4. Update this plan and the roadmap after each accepted slice. Do not report a global coverage percentage until S0 establishes a stable denominator.

## Validation policy

- Work directly on main; do not create development branches or pull requests.
- Prefer the Go standard library and preserve the public API.
- Add regression tests before or alongside behavior changes.
- Run go test ./..., go vet ./..., and focused fuzz/race checks when a compatible Go environment is available. Record only checks actually executed.
- Temporarily ignore GitHub Actions runner-allocation failures as requested; do not modify workflows to conceal them.
- A source-level commit is not a test pass, and an authored fixture is not independent-renderer evidence.


## L36 — Filter primitive contract matrix (2026-12-15)

L35 source-level lighting parser coverage is in place, but no execution or reference-renderer acceptance is claimed. L36 begins the next normative slice: audit SVG 1.1 Filter Effects primitives individually, beginning with default-value equivalence for feBlend (omitted mode versus mode="normal"). The regression is in filter_blend_default_mode_test.go.

Acceptance for each primitive row requires: normative clause/reference; parsed defaults and required attributes; input/result ordering and defaulting; primitive/filter region and unit behavior; color-interpolation behavior; invalid and unsupported input handling; bounded resource behavior; focused positive/negative/render tests; successful local Go execution; and independent renderer comparison where pixel semantics apply.

The next sequence is feComposite and feOffset defaults, then flood/color-matrix/blur/morphology/convolution/displacement/turbulence/tile/image/merge contracts, followed by lighting and cross-primitive interactions. This sequence is an implementation queue, not a claim that the listed primitives are fully audited. The global coverage denominator remains deferred to S0.


L36 progress (2026-12-15): authored render-equivalence regressions for two default contracts: feBlend omitted mode versus mode="normal", and feOffset omitted dx/dy versus explicit zero displacement. Both remain Implemented — unverified until focused/full Go checks run; independent renderer comparisons are also outstanding. Next implement feComposite default operator/coefficients and then continue through the primitive matrix.


## L37 — feComposite default contract (2026-12-15)

Normative contract slice: SVG 1.1 Filter Effects defines the default `feComposite` operator as `over`; for `operator="arithmetic"`, omitted `k1`, `k2`, `k3`, and `k4` each default to zero. The implementation already normalizes these defaults in both validation and execution. Added `filter_composite_default_test.go` with two render-equivalence regressions:
- omitted operator versus explicit `operator="over"`;
- omitted arithmetic coefficients versus explicit `k1="0" k2="0" k3="0" k4="0"`.

Status: Implemented — unverified. The tests have been committed to `main`, but local execution and independent-renderer comparison remain outstanding. This is one default-contract row, not full feComposite acceptance. Next audit the primitive's omitted `in` behavior, required `in2`, input naming/order, coefficient validation, subregion and color-space behavior, and bounded failure paths before marking the primitive complete. Continue with the next smallest normative default/input slice; do not publish a global percentage until S0 defines the denominator and exclusions.

L37 follow-up (2026-12-15): extended the feComposite matrix with (a) omitted first-primitive `in` versus explicit `SourceGraphic`, and (b) rejection when required `in2` is absent. Both tests are in `filter_composite_default_test.go`. Status remains Implemented — unverified; no Go execution or independent-renderer comparison is claimed. Next test the omitted `in` default after a preceding primitive, which must select the immediately previous primitive result, then continue with region propagation and arithmetic coefficient boundary/error cases.

L37 follow-up (2026-12-15): added previous-result default coverage: omitted `in` on the feComposite following an feFlood is compared pixel-for-pixel with explicit `in="backdrop"`. Current authored feComposite contract cases cover default `over`, zero arithmetic coefficients, first-primitive `SourceGraphic`, subsequent previous-result input, and required `in2`. They remain Implemented — unverified. Next audit primitive subregion inheritance and arithmetic coefficient validation/bounds; execution and reference comparison are still required for acceptance.

L37 continued (2026-12-15): corrected the first-primitive omitted-`in` fixture: it now contains feComposite as the actual first filter primitive and uses a valid `in2="SourceGraphic"`. Removed the non-normative `abs(k) > 16` restriction from both feComposite validation and execution. SVG 1.1 defines the arithmetic expression and clamps result components, but does not impose this coefficient cap; the parser still rejects invalid/non-finite numbers. Added tests for acceptance of finite `k4="20"` and rejection of `NaN`, `Inf`, and `-Inf`. These changes are Implemented — unverified pending local Go tests and independent renderer comparison. Next audit the primitive subregion union/extent behavior and arithmetic channel-clamping semantics.

L37 continued (2026-12-15): added `filter_composite_region_test.go` to directly verify default subregion calculation for feComposite: union of both explicit input result regions, inclusion of the current previous-result region when `in` is omitted, and clipping of the union to the filter region. This verifies the helper-level extent contract only; rendered primitive-region integration and cross-primitive output bounds remain to be checked. Current feComposite source coverage includes default operator/coefficients, first/subsequent input defaults, required `in2`, finite coefficient acceptance and non-finite rejection, and default input-region union. Status remains Implemented — unverified until Go execution and independent renderer comparison. Next audit arithmetic channel clamping/premultiplication and run focused filter tests.

L37 continued (2026-12-15): added `filter_composite_pixel_test.go` with deterministic 1×1 premultiplied-alpha inputs and expected byte outputs for all five Porter-Duff operations: over, in, out, atop, xor. Added arithmetic coefficient test confirming output channels clamp at the upper bound. References: SVG Filters feComposite formula and SVG Compositing premultiplied component constraints. Status: authored, not executed. Follow-up: include transparent/opaque edge cases, partially transparent non-overlapping regions, and lower-bound arithmetic clamping; compare output against a reference renderer before acceptance.

L37 continued (2026-12-15): expanded pixel-level tests with non-overlapping input rectangles for `over` (both disjoint pixels must survive in the union output extent) and negative arithmetic output clamping to zero. The pixel matrix now covers five Porter-Duff operators, disjoint over bounds, and arithmetic upper/lower component clamping. Status remains authored — unverified pending Go execution and independent reference-renderer comparison. Next audit transparent/opaque boundary combinations and compare color-space behavior.

L37 — arithmetic channel semantics and Porter-Duff boundaries (2026-12-15):
- Fixed `compositeFilterSurfaces`: the unconditional post-operation RGB<=alpha clamp was incompatible with the component-wise arithmetic definition. For `operator="arithmetic"`, each RGBA component is now independently clamped to [0,255]; the extra premultiplied RGB<=alpha clamp remains only for Porter-Duff operators.
- Added a targeted regression demonstrating arithmetic RGB values greater than output alpha, and ten transparent-source/opaque-destination plus opaque-source/transparent-destination boundary cases covering over/in/out/atop/xor.
- Rationale: Filter Effects specifies arithmetic per component and clamps results to [0,1] (https://www.w3.org/TR/filter-effects-1/#feCompositeElement); W3C discussion records historical concerns about invalid premultiplied pixels (https://lists.w3.org/Archives/Public/www-svg/2012Feb/0033.html). Do not silently change this to RGB<=alpha without an explicit compatibility decision and renderer evidence.
- Verification status: source and tests committed; not executed locally. Independent renderer comparison remains required, particularly for downstream primitives consuming arithmetic output.

SVG 2 coverage increment — `feComposite operator="lighter"` (2026-12-15):
- Added `lighter` to both feComposite operator validation paths and mapped it to premultiplied source-plus-destination for RGBA channels, saturating each output channel at 1.
- Added direct pixel tests for unsaturated and saturated addition, plus an SVG-level Render acceptance test.
- This keyword belongs to the Filter Effects/SVG 2 operator set; it is an extension beyond the SVG 1.1 five Porter-Duff operators and arithmetic. Keep the distinction explicit in conformance reporting.
- Arithmetic component-wise clamp correction and transparent/opaque edge tests are also committed.
- Status: source/tests authored, not executed. Verify with Go tests and a reference renderer before marking conformant. In particular compare `lighter` behavior and arithmetic outputs in both sRGB and linearRGB.

Correction — actual `compositeFilterSurfaces` path (2026-12-15): a source audit showed the earlier conditional clamp was not present in the helper used by the feComposite renderer. The actual helper has now been corrected: arithmetic skips the additional RGB<=alpha clamp; Porter-Duff operators retain it. The existing pixel regression `TestSVGFilterCompositeArithmeticClampsChannelsIndependently` exercises this helper. Status: source-level correction committed, test execution and reference-renderer verification pending.

Implementation audit correction (2026-12-15): restored the ordinary premultiplied-alpha clamp in `blendFilterSurfaces`; the arithmetic-specific exception is scoped exclusively to `compositeFilterSurfaces`. This ensures feBlend does not inherit feComposite-specific handling. Verify with the full Go suite when execution is available.

L37 — preserve arithmetic output through color-space conversion (2026-12-15):- The default `linearRGB` path converts feComposite inputs to linear light and converts the result back to sRGB. The shared conversion helper had two extra clamps (unassociated channel <= 1 and converted premultiplied channel <= alpha) that erased arithmetic output components greater than alpha.- Removed those extra clamps while retaining lower-bound and byte-range clamping. For ordinary premultiplied-valid input, unassociated channels are already within [0,1], so behavior is unchanged; the change preserves valid component-wise arithmetic outputs.- Added `TestFilterColorSpaceConversionPreservesArithmeticRGBAboveAlpha`, verifying above-alpha output survives linearRGB-to-sRGB conversion, alpha remains unchanged, and a round trip approximately recovers the source channel.- Normative basis: Filter Effects requires premultiplied RGBA inputs, component-wise arithmetic with [0,1] result clamping, and linearRGB as the initial filter interpolation space. See https://www.w3.org/TR/filter-effects-1/#feCompositeElement and https://www.w3.org/TR/filter-effects-1/#ColorInterpolationFiltersProperty.
- Status: source and regression test committed, not executed. Independent renderer comparison remains required; inspect zero-alpha/nonzero-color arithmetic behavior separately before sign-off.

L37 — preserve zero-alpha arithmetic channels across color-space conversion (2026-12-15):
- A component-wise arithmetic result may have RGB > 0 while alpha = 0. The former conversion helper cleared the whole pixel, losing data that a subsequent feComposite arithmetic operation can consume.
- For alpha-zero samples, use the stored premultiplied component as the unassociated component for transfer-function conversion; do not multiply by alpha (which is zero). Preserve alpha exactly.
- Added `TestFilterColorSpaceConversionPreservesZeroAlphaArithmeticRGB` to verify sRGB-to-linear conversion and round-trip recovery of RGB while alpha remains zero.
- Related references: Filter Effects describes premultiplied filter inputs and component-wise arithmetic ([Filter Effects 1](https://www.w3.org/TR/filter-effects-1/#feCompositeElement)); CSS Color 4 describes zero-alpha unpremultiplication by retaining the premultiplied value ([CSS Color 4 §13.4](https://www.w3.org/TR/css-color-4/#interpolating-with-alpha)).
- Status: source and regression test committed, not executed. The exact interaction with chained SVG filter primitives must still be compared with independent renderers before conformance sign-off.

L37 — chained feComposite arithmetic data-flow coverage (2026-12-15):
- Added `TestSVGFilterCompositeArithmeticPreservesZeroAlphaRGBForNextPrimitive`, an end-to-end SVG test with two arithmetic primitives.
- Primitive 1 produces nonzero red with zero alpha; primitive 2 reads the named result and makes the preserved red visible by adding a constant. Assertions cover final alpha and red-vs-green separation.
- Exercises named result lookup, intermediate surface retention, default linearRGB conversion in both directions, and subsequent primitive consumption—not just the color conversion helper in isolation.
- CSS Color 4 §13.4 specifies that un-premultiplication of a zero-alpha premultiplied value yields the premultiplied value itself (https://www.w3.org/TR/css-color-4/#interpolating-with-alpha); use this as supporting color-space handling guidance, while SVG Filter Effects remains the primary source for feComposite arithmetic semantics.
- Status: integration test authored and committed, not executed. Verify actual pixel output and compare at least one independent SVG renderer before conformance sign-off.

L38 — feMerge preservation of zero-alpha arithmetic data (2026-12-15):
- Added `TestSVGFilterCompositeArithmeticPreservesZeroAlphaRGBThroughMerge`.
- The SVG fixture creates nonzero red with zero alpha using feComposite arithmetic, passes the named result through a one-node feMerge, then consumes the named merge result in a later arithmetic primitive.
- This exercises feMerge input conversion to linearRGB, source-over accumulation into the merge output, conversion back to sRGB, result registration, and downstream primitive consumption.
- Status: regression test authored and committed, not executed. Confirm expected pixels and compare with an independent renderer before claiming conformance.

L39 — feBlend formula and premultiplied-boundary tests (2026-12-15):
- Added `filter_blend_pixel_test.go` with direct expected-pixel coverage for normal, multiply, screen, darken, and lighten using valid premultiplied RGBA samples.
- Added a pixel-by-pixel assertion that normal feBlend is equivalent to feComposite operator="over".
- Added a regression assertion that normal blending retains the premultiplied RGB <= alpha output bound.
- Important scope distinction: feComposite arithmetic computes channels independently and can create RGB > alpha values, but Filter Effects 1's general model assumes filter primitive inputs are premultiplied RGBA. Do not use invalid premultiplied samples as evidence that feBlend must preserve arithmetic's out-of-bound channels. Any behavior for that cross-primitive edge case needs specification and independent-renderer evidence before changing implementation.
- Reference: [Filter Effects 1, filter primitive model and feBlend](https://www.w3.org/TR/filter-effects-1/#feBlendElement).
- Status: tests and docs committed, not executed. Independent renderer comparison remains pending.


L39 corrective follow-up (2026-12-15): corrected the premultiplied-boundary fixture so every feBlend test input satisfies the filter primitive premultiplied-RGBA input model. The earlier boundary test used red=255 with alpha=32, which was an invalid premultiplied sample and therefore could not establish normative feBlend behavior. Replaced it with a five-mode matrix over transparent, opaque, partially transparent, and disjoint-alpha valid samples; each output is checked for RGB <= alpha. This is a test-quality correction, not a renderer behavior change. Focused/full Go execution and independent-renderer comparison remain pending.

## L40 — feBlend input, region, and color-space contract (2026-12-15)

Next narrow Filter Effects contract slice:
- Verify omitted primary `in` defaults to SourceGraphic for the first primitive and to the immediately preceding primitive result thereafter; verify required `in2` rejection and named-result resolution.
- Audit default primitive subregion behavior against both input extents and filter-region clipping, including disjoint input bounds.
- Exercise `color-interpolation-filters` default linearRGB and explicit sRGB with independent expected-pixel calculations; keep blend-mode formula tests distinct from color-space conversion tests.
- Add SVG-level integration cases for named results and chained feBlend operations, plus malformed/unsupported input and bounded allocation paths.
- Compare canonical outputs with an independent renderer, recording renderer version and pixel/alpha tolerances.

Acceptance remains blocked until focused and full Go tests are actually executed and reference-renderer differences are reviewed. Do not infer acceptance from fixture presence. Keep the SVG 1.1 five-mode set distinct from any future SVG 2 blend-mode extensions.


L40 progress update (2026-12-15): added `filter_blend_contract_test.go` with render-equivalence checks for omitted `in` on the first feBlend (SourceGraphic) and after a prior primitive (the previous result), plus rejection of missing required `in2`. Added direct default-subregion tests proving feBlend unions both named input regions and includes the current previous-result region when `in` is omitted, clipping the union to the filter region. These fixtures are authored and committed but have not been executed. Explicit color-interpolation coverage, end-to-end disjoint-region pixel checks, and independent-renderer comparisons remain open; L40 is not accepted.


## L41 — feBlend color-interpolation contract (2026-12-15)

Added `filter_blend_color_interpolation_test.go` with render-level assertions for the Filter Effects default `linearRGB`, equivalence between omitted and explicit `linearRGB`, explicit `sRGB` producing a distinct result for translucent red/blue inputs, and primitive-level `linearRGB` overriding filter-level `sRGB`.

Status: **Implemented — unverified**. The regression is committed to `main`; focused/full Go execution and independent-renderer comparison remain outstanding. This closes one L40 source-level test-inventory gap, not the full feBlend acceptance matrix. Next: add rendered disjoint-input/subregion clipping cases and continue cross-primitive named-result/color-space interactions.

L42 follow-up (2026-12-15): confirmed and recorded `filter_blend_default_input_region_render_test.go`, which exercises omitted primary `in` after a preceding `feFlood`, an explicit named `in2`, and the rendered union of disjoint primitive input regions. It asserts that both input regions survive and pixels outside their union remain transparent. Status: **Implemented — unverified**; focused/full Go execution and independent-renderer comparison remain pending.

L43 — feBlend explicit primitive-subregion clipping (2026-12-15)

Added `filter_blend_explicit_subregion_render_test.go`: two full-filter-region named inputs are blended through an explicit primitive subregion (`x=2,y=1,width=4,height=2`). The render assertion checks the expected blended pixels inside that rectangle and transparent pixels outside it, exercising the hard-clip rule for primitive results.

Normative basis: Filter Effects §9.4 states that the primitive subregion is a hard clip on the primitive result, and §9.5 defines feBlend. See https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion and https://www.w3.org/TR/filter-effects-1/#feBlendElement.

Status: **Implemented — unverified**. The regression is committed to `main`; focused/full Go execution and independent-renderer comparison remain outstanding.

L44 — feBlend non-positive primitive subregions (2026-12-15)

Added `filter_blend_nonpositive_subregion_test.go` with render-level cases for zero and negative width and height. Each fixture uses otherwise valid named inputs and verifies the primitive contributes transparent output when its declared subregion is disabled.

Normative basis: Filter Effects §9.2 and §9.4: a negative or zero primitive-subregion width or height disables the primitive effect, producing transparent black; see https://www.w3.org/TR/filter-effects-1/#CommonAttributes.

Status: **Implemented — unverified**. The test is committed to `main`; focused/full Go execution and reference-renderer comparison remain pending. Next: test intersection of primitive and filter regions, including boundary pixels.

L46 — feBlend primitive/filter region intersection (2026-12-15)

Added `filter_blend_filter_region_intersection_test.go`. The filter region is a 4×2 rectangle inside the 8×4 viewport while the feBlend primitive subregion spans the full viewport. The render assertion verifies that output is retained only in the intersection and is transparent outside it.

Normative basis: Filter Effects §8 and §9.4 specify that the filter region clips primitive inputs and that intermediate surfaces are bounded by the intersection of filter and primitive subregions. See https://www.w3.org/TR/filter-effects-1/#FilterRegion and https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion.

Status: **Implemented — unverified**. Test execution and independent renderer comparison remain outstanding. Next: exercise partial-overlap inputs and pixel-edge rounding at the intersection boundary.

L47 — feBlend partially overlapping input regions (2026-12-15)

Added `filter_blend_partial_input_overlap_render_test.go`. Two named feFlood inputs occupy partially overlapping horizontal regions. The test checks the normal-mode source-over result in the first-input region, the second input where the first is transparent, and transparent pixels outside the union. This exercises the default primitive subregion derived from the union of referenced input subregions.

Normative basis: Filter Effects §9.4 defines the default primitive subregion as the union of referenced input subregions; §9.5 defines `in` as source and `in2` as backdrop, with normal mode combined with Source Over. See https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion and https://www.w3.org/TR/filter-effects-1/#feBlendElement.

Status: **Implemented — unverified**. Test execution and independent renderer comparison remain pending. Next: add translucent partial-overlap cases to validate premultiplied alpha at the shared boundary.

L48 — feBlend translucent partial-overlap alpha (2026-12-15)

Added `filter_blend_translucent_partial_overlap_render_test.go`. Two half-opacity flood inputs partially overlap. The test checks premultiplied RGBA samples in the source-only area, shared area, and backdrop-only area. In the overlap, half-alpha red source over half-alpha blue backdrop should yield premultiplied red 0.5, blue 0.25, and alpha 0.75 (approximately RGBA 128,0,64,191).

Normative basis: Filter Effects §9.1 requires premultiplied RGBA filter samples; §9.5 defines normal mode as Source Over when `no-composite` is absent. See https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveOverview and https://www.w3.org/TR/filter-effects-1/#feBlendElement.

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain pending. Next: test fully disjoint translucent inputs and verify each input's alpha is preserved outside the overlap.

L49 — feBlend unequal-alpha overlap (2026-12-15)

Added `filter_blend_unequal_alpha_overlap_render_test.go`. The test blends a 25%-opacity red source with a 75%-opacity blue backdrop over partially overlapping regions. It checks premultiplied output in source-only, overlap, and backdrop-only areas. In the overlap, Source Over yields approximately RGBA (64, 0, 143, 207).

Normative basis: Filter Effects §9.5 defines the normal blend result as source-over compositing; §9.1 specifies premultiplied RGBA filter samples. See https://drafts.csswg.org/filter-effects-1/#feBlendElement and https://drafts.csswg.org/filter-effects-1/#FilterPrimitiveOverview.

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain pending. Next: extend unequal-alpha overlap coverage to multiply, screen, darken, and lighten.


L50 — feBlend disjoint translucent inputs (2026-12-15)

Added `filter_blend_disjoint_translucent_inputs_render_test.go`. Two named flood inputs occupy disjoint regions with 25% source opacity and 75% backdrop opacity. The test verifies that source-only pixels retain premultiplied RGBA approximately (64, 0, 0, 64), backdrop-only pixels retain (0, 0, 191, 191), and all pixels outside both regions remain transparent.

Normative basis: Filter Effects §9.4 defines the default primitive subregion from the union of input subregions; §9.5 defines normal mode compositing. See https://drafts.csswg.org/filter-effects-1/#FilterPrimitiveSubRegion and https://drafts.csswg.org/filter-effects-1/#feBlendElement.

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain pending. Next: extend unequal-alpha overlap coverage to the non-normal blend modes.


L51 — feBlend mode formulas with unequal alpha (2026-12-15)

Added `filter_blend_unequal_alpha_pixel_test.go`. The pixel-level test exercises normal, multiply, screen, darken, and lighten with distinct premultiplied input colors and approximately 25%/75% alpha. It asserts the independently calculated output channels and shared output alpha for every currently supported mode.

Status: **Implemented — unverified**. Go execution remains pending. Next: add render-level unequal-alpha overlap coverage for non-normal modes and investigate the SVG `no-composite` option before implementation.


L52 — feBlend no-composite mixing (2026-12-15)

Implemented the `no-composite` attribute for `feBlend`. When present, the renderer applies the CSS Compositing and Blending mixing step without Source Over: it unpremultiplies source/backdrop colors, mixes the source color toward the selected blend function according to backdrop alpha, then premultiplies using the original source alpha. The output alpha therefore remains the source alpha, and backdrop-only pixels do not become output pixels.

Added `filter_blend_no_composite_test.go`, covering all five currently supported modes at the pixel level and a render-level normal-mode fixture checking source-alpha preservation and the source region boundary.

Normative basis: Filter Effects §9.5 defines `no-composite` as blending without alpha compositing; Compositing and Blending §6 defines the in-place mixing formula. See https://drafts.csswg.org/filter-effects-1/#feBlendElement and https://drafts.csswg.org/compositing-1/#generalformula.

Status: **Implemented — unverified**. Go execution and independent browser comparison remain pending. Next: add render-level no-composite cases for non-normal modes, transparent backdrops, and partially overlapping unequal-alpha inputs.


L53 — feBlend no-composite render modes (2026-12-15)

Added `filter_blend_no_composite_modes_render_test.go`. The SVG-level fixture runs normal, multiply, screen, darken, and lighten through the filter pipeline with half-alpha red source and half-alpha blue backdrop. It checks source-only pixels, overlap pixels for each mode, source-alpha preservation, and that backdrop-only pixels are omitted.

Status: **Implemented — unverified**. Go execution and independent browser comparison remain pending. Next: add no-composite edge cases for fully transparent backdrops and source samples, then compare representative outputs with a browser reference.


L54 — feBlend no-composite keyword and alpha edges (2026-12-15)

Corrected `no-composite` activation to require the normative keyword value `no-composite`, rather than treating any present attribute (including an empty or invalid value) as enabled. Updated earlier SVG fixtures to use the specified keyword.

Added `filter_blend_no_composite_alpha_edge_test.go`: transparent source must remain transparent even over an opaque backdrop; a transparent backdrop must leave the source unchanged; and an invalid keyword must follow the normal Source Over path. The normative definition specifies the exact `no-composite` keyword and requires skipping alpha compositing when it is present with that value.

Normative basis: Filter Effects §9.5 and Compositing and Blending §6/§10. See https://www.w3.org/TR/filter-effects-1/#feBlendElement and https://www.w3.org/TR/compositing-1/#generalformula.
Status: **Implemented — unverified**. Go execution and independent browser comparison remain pending. Next: extend no-composite coverage to unequal alpha and linearRGB, then begin adding the remaining CSS blend modes.
## L42 — Special filter primitive input defaults and region boundaries (2026-12-15)
The source-level input-default matrix now includes `feTile`, `feDiffuseLighting`, `feSpecularLighting`, and `feDropShadow` at both first and later primitive positions. `feImage` is separately verified to use its `href` resource rather than the `in` slot. These cases remain **Implemented — unverified** until Go execution and independent-renderer comparison are recorded.
Next acceptance work:
1. Exercise `feTile` reference-region selection independently from the primitive output subregion, including disjoint and partial-overlap cases.
2. Compare SourceGraphic filter-region inputs with named results whose primitive subregions are smaller or offset, for both Lighting primitives and `feTile`.
3. Verify that omitted input defaults, input-region unions, and hard primitive/filter clipping agree at fractional and transformed boundaries.
4. Continue the clause-linked Filter Effects inventory for `feTurbulence`, `feImage`, and `feDropShadow`, including defaults, malformed values, and allocation limits.
5. Run focused/full Go tests, vet/race checks, and the reference corpus when a provisioned environment is available. Do not claim acceptance from authored tests alone.

## L43 — Special input and primitive subregion interaction (2026-12-15)

Added render-level implicit-versus-explicit input comparisons for:
1. `feTile` with a small named input region and a separate, larger offset output subregion.
2. `feDiffuseLighting` and `feSpecularLighting` with named height-map inputs whose primitive subregions differ from the lighting output subregions.

Acceptance status: **Implemented — unverified**. These fixtures target omitted-input selection and preservation of named-result subregions; they do not yet establish all region-union or clipping clauses.

Next acceptance criteria:
- `feTile`: disjoint, partial-overlap, and fractional input/reference regions; compare SourceGraphic and named-result behavior.
- Lighting: disjoint, partial-overlap, and larger-than-output input regions; fractional transformed primitive bounds.
- Cross-primitive matrix: verify input-region unions, default primitive subregions, filter-region clipping, and primitive clipping consistently.
- Continue attribute/default/resource validation for `feTurbulence`, `feImage`, and `feDropShadow`.
- Execute focused/full Go tests and independent browser comparisons before marking these clauses verified. Keep GitHub CI workflow files unchanged during the requested CI waiver.

## L44 — feTile disjoint and partially clipped named input regions (2026-12-15)

Added SVG-level regressions for:
1. A named `feFlood` result whose declared region lies wholly outside the filter region; tiling it must produce a transparent result.
2. A named result whose region crosses the filter boundary; tiling must use the available clipped overlap and preserve transparent rows outside it.

These cases extend existing empty-input, transparent-gap, clipped-source, repeat-phase, and partial-output-region coverage.

Acceptance status: **Implemented — unverified**. Run the focused tile suite and compare equivalent fixtures with a browser renderer before treating the region semantics as verified.

Next acceptance criteria:
- Fractional named-input bounds, including negative fractional origins and fractional width/height, with explicit raster-bound and repeat-phase expectations.
- Independent reference comparison for disjoint and partially clipped named input regions.
- Lighting inputs that are disjoint from, partially overlap, and extend beyond the primitive output subregion.
- Keep CI workflows unchanged during the requested temporary CI waiver.

## L45 — feTile fractional named-input bounds (2026-12-15)

Added `filter_tile_fractional_named_input_render_test.go`. Two `feFlood` primitives use fractional origins and fractional dimensions; their merged named result forms a sparse three-pixel raster pattern that is repeated by `feTile`. Assertions verify red/transparent/blue phase across the rendered output.

Acceptance status: **Implemented — unverified**. The fixture documents the renderer's expected rasterized bounds but has not been executed or compared with an independent browser. Do not treat its rounding expectations as normative confirmation until that comparison is complete.

Next acceptance criteria:
- Negative fractional origins and fractional vertical extents, including filter-region clipping.
- Transformed fractional bounds and stable repeat phase.
- Lighting input regions disjoint from, partially overlapping, and larger than primitive output regions.
- Preserve CI workflow files unchanged during the temporary CI waiver.

## L46 — lighting with disjoint input and output subregions (2026-12-15)

Added `filter_lighting_disjoint_input_region_render_test.go` for both `feDiffuseLighting` and `feSpecularLighting`. A named `feFlood` height-map result occupies a left-side region; the lighting primitive's explicitly declared output subregion is on the right and does not intersect it.

The fixture verifies:
- The generated lighting output is confined to the primitive output region, not expanded to the input bounds.
- Samples outside the named input region are treated as transparent height-field values.
- A flat zero-height field under an upward distant light produces opaque light within the primitive output region.

Acceptance status: **Implemented — unverified**. The focused Go suite and independent browser comparison have not been run; validate the flat-field expectation against a reference renderer before treating it as normative.

Next acceptance criteria:
- Partial overlap between input and output regions.
- Input region larger than output region, with output clipping preserved.
- Negative/fractional and transformed input-region boundaries.
- Keep CI workflow files unchanged during the temporary CI waiver.

## L47 — lighting input larger than primitive output region (2026-12-15)

Added `filter_lighting_larger_input_region_render_test.go` for both diffuse and specular lighting. The named `feFlood` height-map covers the complete filter region, while the lighting primitive's explicit output subregion is only a small central rectangle.

Acceptance assertions:
- The flat opaque height field yields opaque lighting within the declared output region.
- Pixels outside the primitive output remain transparent.
- The larger input region must not widen the primitive's output bounds.

Acceptance status: **Implemented — unverified**. Focused Go tests and independent browser-reference comparisons remain outstanding.

Next acceptance criteria:
- Partial input/output overlap.
- Negative/fractional and transformed input-region boundaries.
- Boundary sample comparisons for the height field.
- Keep CI workflows unchanged during the temporary CI waiver.

## L48 — partial overlap of lighting input and output regions (2026-12-15)

Added `filter_lighting_partial_overlap_region_render_test.go` for diffuse and specular lighting. The named height-map occupies an offset rectangle that intersects only part of the lighting primitive's declared output rectangle.

Acceptance assertions:
- The primitive output remains clipped to its own declared subregion.
- Partial overlap with the named input does not silently replace the output subregion with the geometric intersection.
- Pixels outside the output subregion remain transparent.

Acceptance status: **Implemented — unverified**. The focused Go test and independent browser comparison have not been run; verify boundary alpha and lighting values against a reference renderer.

Next acceptance criteria:
- Input extends beyond each side of the output region.
- Negative/fractional and transformed input-region boundaries.
- Compare height-field edge sampling and alpha behavior with browser output.
- Keep CI workflow files unchanged during the temporary CI waiver.

## L49 — directional overlap at lighting output edges (2026-12-15)

Added `filter_lighting_directional_overlap_region_render_test.go` for diffuse and specular lighting. The fixture matrix covers input regions extending past the output's left/top edges and right/bottom edges.

Acceptance assertions:
- Lighting output alpha remains opaque throughout the declared output subregion.
- No pixels outside the primitive output subregion become non-transparent.
- Input bounds extending across individual output edges do not redefine the primitive output rectangle.

Acceptance status: **Implemented — unverified**. Run focused Go tests and compare edge behavior with an independent browser renderer before claiming conformance.

Next acceptance criteria:
- Negative/fractional input origins and extents.
- Transformed input bounds and edge sampling.
- Keep CI workflow files unchanged during the temporary CI waiver.

## L50 — negative fractional named-input bounds for lighting (2026-12-15)

Added `filter_lighting_negative_fractional_input_origin_render_test.go` for diffuse and specular lighting. Cases cover negative fractional x, negative fractional y, and both origins negative, with fractional width and height.

Acceptance assertions:
- The primitive's explicit positive output subregion remains the output clip.
- Negative/fractional named-input bounds do not expand the lighting output outside that subregion.
- The cases exercise clipping where the source input begins outside the filter region.

Acceptance status: **Implemented — unverified**. Run focused Go tests and compare clipped edge samples and alpha against an independent browser renderer before treating the expectations as normative.

Next acceptance criteria:
- Fractional input/output overlap boundaries.
- Transforms on the input-producing primitive, not only the filtered target.
- Height-field edge sampling comparisons.
- Keep CI workflow files unchanged during the temporary CI waiver.

## L51 — fractional named-input/output overlap for lighting (2026-12-15)

Added `filter_lighting_fractional_input_output_overlap_render_test.go` for diffuse and specular lighting. Fractional named-input bounds extend across the output's left/top edges, right/bottom edges, and all four sides.

Acceptance assertions:
- Output alpha remains constrained to the explicit primitive subregion.
- Fractional input bounds do not replace or enlarge the declared primitive output rectangle.
- Exact fractional height-field edge sampling is intentionally not asserted until browser-reference pixels are available.
Acceptance status: **Implemented — unverified**. Run focused Go tests and compare with an independent browser renderer.

Next acceptance criteria:- Transform the input-producing source and verify transformed named-result bounds.
- Compare height-field samples at clipped fractional edges.
- Keep CI workflow files unchanged during the temporary CI waiver.
## L52 — rotated named-input bounds inherited by lighting (2026-12-15)
Added `filter_lighting_rotated_named_input_region_render_test.go` for diffuse and specular lighting. A fractional objectBoundingBox height-map is produced and consumed by a lighting primitive with its output region omitted; the filtered target is translated and rotated.

Acceptance assertions:
- The inherited lighting output follows the transformed named-input bounds.
- Output alpha is confined to the expected device-space rectangle.
- Pixels outside the inherited region remain transparent.

Acceptance status: **Implemented — unverified**. Execute the focused Go test and compare the transformed bounds with an independent browser renderer.

Next acceptance criteria:
- Fractional target transforms and non-axis-aligned clipped edges.
- Compare height-field sampling around transformed boundaries.
- Keep CI workflow files unchanged during the temporary CI waiver.

## L53 — inherited lighting bounds under fractional and non-uniform transforms (2026-12-15)

Added `filter_lighting_fractional_transform_inherited_input_region_render_test.go` for diffuse and specular lighting. A named objectBoundingBox input is consumed by a lighting primitive with omitted region attributes; the filtered target uses fractional translation and non-uniform scaling.

Acceptance assertions:
- The inherited primitive output follows the transformed named-input bounds.
- Output alpha is confined to the expected device-space rectangle.
- Pixels outside that rectangle remain transparent.

Acceptance status: **Implemented — unverified**. Run focused tests and compare transformed clipping with an independent browser renderer.

Next acceptance criteria:
- Sheared inherited input bounds and conservative device-space clipping.
- Height-field samples at fractional transformed edges.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L54 — sheared named-input bounds inherited by lighting (2026-12-15)

Added `filter_lighting_sheared_named_input_region_render_test.go` for both `feDiffuseLighting` and `feSpecularLighting`. A fractional objectBoundingBox height-map is consumed by a lighting primitive with omitted region attributes; the filtered target uses a non-axis-aligned shear matrix.

Acceptance assertions:
- Transform all four corners of the named input region and use its conservative device-space axis-aligned bounds.
- Output alpha is confined to the conservative transformed rectangle; pixels outside it remain transparent.
- Exercise both diffuse and specular lighting through the full SVG Render pipeline.

Acceptance status: **Implemented — unverified**. Local Go execution and independent browser comparison remain outstanding; the fixture's pixel-edge rounding must not be treated as normative until reference-compared.

Next acceptance criteria:
- Compare fractional height-field samples at sheared edges against a browser renderer.
- Add a transform on the input-producing primitive itself, independently of the filtered target transform.
- Continue filter primitive subregion, color-space, invalid-input, and resource-boundary coverage.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L55 — composed ancestor and element transforms for Lighting inputs (2026-12-15)

Added `filter_lighting_composed_ancestor_element_transform_render_test.go` for both `feDiffuseLighting` and `feSpecularLighting`. The named objectBoundingBox height-map is inherited by a Lighting primitive with omitted region attributes. The filtered target has a fractional element translation nested inside an ancestor shear transform.

Acceptance assertions:
- Element and ancestor transform matrices compose in the correct order.
- The inherited named-input bounds are mapped to device space using the composed transform.
- Output alpha is confined to the conservative device-space rectangle, with transparent pixels outside.
- Both Lighting primitive variants are exercised through the full SVG Render pipeline.

Acceptance status: **Implemented — unverified**. Local Go execution and independent browser comparison remain outstanding; verify transform composition and edge rounding before accepting the expected pixel rectangle.

Next acceptance criteria:
- Compare fractional height-field samples at sheared and composed-transform edges against a browser renderer.
- Add transformed source-content cases where the input surface is produced from transformed geometry, without relying on non-standard transform attributes on filter primitives.
- Continue filter primitive subregion, color-space, invalid-input, and resource-boundary coverage.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L56 — composed transform matrix equivalence for Lighting (2026-12-15)

Added `filter_lighting_composed_transform_matrix_equivalence_test.go` for both `feDiffuseLighting` and `feSpecularLighting`. It renders equivalent fixtures using (a) a fractional translation on the filtered element nested inside an ancestor shear matrix and (b) the mathematically composed single matrix.

Acceptance assertions:
- Nested transform-list composition matches the equivalent flattened affine matrix.
- The full filter graph, named height-map result, inherited Lighting region, and raster output are compared byte-for-byte.
- Both diffuse and specular Lighting paths are covered.

Acceptance status: **Implemented — unverified**. Execute focused Go tests and compare the canonical nested/flattened fixtures with an independent browser renderer before acceptance.

Next acceptance criteria:
- Compare fractional height-field samples at sheared and composed-transform edges against a browser renderer.
- Add transformed source-content cases where the input surface is produced from transformed geometry, without relying on non-standard transform attributes on filter primitives.
- Continue filter primitive subregion, color-space, invalid-input, and resource-boundary coverage.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L57 — Lighting height-field source-channel independence (2026-12-15)

Added `filter_lighting_alpha_height_rgb_independence_render_test.go` for both `feDiffuseLighting` and `feSpecularLighting`. Two non-zero-origin source surfaces carry identical, non-flat alpha height fields but deliberately different RGB channels. Lighting is rendered with anisotropic kernel units and a point light.

Acceptance assertions:
- The computed surface height/normal field depends on source alpha, not source RGB.
- Diffuse and specular outputs are byte-identical for equivalent alpha fields even when all source RGB channels differ.
- Comparisons avoid the outermost pixels so this test isolates channel selection from edge sampling policy.

Acceptance status: **Implemented — unverified**. Run the focused Go test and full package tests; compare a representative fixture against a browser renderer before treating it as protocol-conformance evidence.

Next acceptance criteria:
- Add fractional kernel-unit sampling cases and verify the height-field gradient against independent reference values.
- Cover edge sampling policies at all four image boundaries and with non-zero image origins.
- Continue Lighting primitive parameter/default validation, color-space behavior, filter subregion clipping, and resource-boundary coverage.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L58 — fractional Lighting height samples at all image boundaries (2026-12-15)

Added `filter_lighting_fractional_edge_height_sampling_test.go` to exercise `svgFilterAlphaHeightAt` using a non-zero-origin 2×2 alpha height field. The fixture checks fractional positions along the top, right, bottom, and left edges, all four corners, a two-axis fractional interior sample, and samples outside the source.

Acceptance assertions:
- Bilinear interpolation uses pixel-center coordinates consistently.
- Samples outside the source contribute transparent black rather than clamping to the nearest edge pixel.
- Fractional edge/corner values preserve the expected alpha weights and surfaceScale.
- Non-zero image origins do not shift the sampling footprint.

Acceptance status: **Implemented — unverified**. The expected values are hand-derived from the four alpha samples, but the Go test has not been executed and the edge behavior has not yet been compared with an independent browser renderer.

Next acceptance criteria:
- Verify the Sobel normal stencil at fractional anisotropic kernel distances on each edge and corner using independently derived planar and non-planar fields.
- Add transformed fractional-edge cases that distinguish user-space kernel spacing from device-space raster sampling.
- Audit Lighting color-interpolation and input-subregion interactions, then continue primitive parameter/default and resource-boundary coverage.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L59 — fractional anisotropic Lighting normal kernels (2026-12-15)

Added `filter_lighting_fractional_anisotropic_kernel_normal_test.go`. A non-zero-origin planar alpha height field is sampled at all four corners, all four edges, and an interior point. Each location compares the surface normal produced by fractional anisotropic kernel units (0.65, 1.35) with the unit-kernel result.

Acceptance assertions:
- Bilinear sampling at fractional kernel offsets preserves the constant gradient of a planar alpha field.
- Different X/Y kernel distances do not introduce a spurious normal component.
- The same invariant holds at corners, edges, and interior positions.
- Non-zero image origins do not affect the sampling footprint.

Acceptance status: **Implemented — unverified**. This is a metamorphic numerical regression, not an independent browser conformance result. Execute the focused Go test and compare representative edge/corner fixtures with a browser renderer.

Next acceptance criteria:
- Add non-planar height fields with independently computed fractional bilinear samples and expected normals.
- Exercise fractional anisotropic kernels under rotation, non-uniform scale, and shear; verify inverse-transpose normal mapping.
- Audit Lighting color-interpolation and input-subregion interactions, then continue primitive parameter/default and resource-boundary coverage.
- Keep CI workflow files unchanged during the temporary CI waiver.


## L60 — non-planar fractional anisotropic Lighting normals under transforms (2026-12-15)

Added `filter_lighting_nonplanar_fractional_anisotropic_reference_test.go`. The test constructs a non-planar, quantized alpha height field with a cross term, independently evaluates pixel-center bilinear samples, applies the interior Sobel X/Y stencils, and derives the expected inverse-transpose normal.

The same independent reference procedure is exercised for:
- Identity.
- A 90-degree rotation.
- Non-uniform scaling.
- A shear transform.
- Fractional anisotropic kernel distances (0.65, 1.35) and a non-unit surfaceScale.

Acceptance assertions:
- The non-planar field produces position-dependent gradients rather than relying on planar-gradient invariance.
- Fractional sample coordinates are evaluated from the transformed kernel basis.
- The expected normal is calculated independently from bilinear samples, Sobel coefficients, and the inverse-transpose matrix.
- All sample footprints remain inside the non-zero-origin source surface, isolating interpolation and transform behavior from transparent out-of-bounds policy.

Acceptance status: **Implemented — unverified**. The test has not been executed with Go and has not been compared against an independent browser renderer. Its independent reference arithmetic is not a substitute for execution.

Next acceptance criteria:
- Add transformed fractional-edge cases, including corners and each edge, with expected clipping/sample semantics explicitly established against a reference renderer.
- Check Lighting color-interpolation and named-input subregion behavior across sRGB/linearRGB.
- Continue primitive parameter/default parsing, malformed-value handling, and resource-boundary coverage.
- Keep GitHub CI workflow files unchanged during the temporary CI waiver.


## L61 — Lighting color-interpolation-filters pipeline coverage (2026-12-15)

Added `filter_lighting_color_interpolation_pipeline_test.go` with end-to-end SVG rendering fixtures for both `feDiffuseLighting` and `feSpecularLighting`.

Each primitive is rendered with:
- The property default (linearRGB).
- Explicit filter-level linearRGB.
- Explicit filter-level sRGB.
- A primitive-level linearRGB override over filter-level sRGB.

Acceptance assertions:
- The default output is byte-identical to explicit linearRGB.
- Primitive-level linearRGB overrides filter-level sRGB.
- Explicit sRGB differs from the default linearRGB result for a mid-gray lighting color and fractional lighting coefficient.
- Diffuse lighting remains opaque; specular lighting produces a visible highlight.
- Diffuse output checks expected transfer-curve ranges, while specular output checks the direction of the linear-vs-sRGB brightness difference.

Acceptance status: **Implemented — unverified**. The end-to-end Go tests have not been executed and no browser reference comparison has been performed.

Next acceptance criteria:
- Exercise inherited presentation/style declarations and `initial`/`unset` on the lighting primitive itself, including invalid values and empty primitive regions.
- Verify `lighting-color` parsing and color conversion for named colors, hex alpha, and currentColor where supported by the property model.
- Add named-input and primitive-subregion combinations for both lighting primitives.
- Continue malformed attribute, default-value, and resource-boundary coverage; do not modify CI workflow files during the temporary CI waiver.


## L62 — Lighting property inheritance and color parsing (2026-12-15)

Added `filter_lighting_property_inheritance_test.go`.

Coverage:
- `color-interpolation-filters` default, filter presentation attribute, filter style declaration, and primitive style override.
- Primitive `initial`, `unset`, and `inherit` behavior, plus inherited ancestor values and invalid primitive values.
- Lighting color parsing for the default white value, a named CSS color, six-digit hex, eight-digit hex with alpha, and malformed color input.

The tests exercise the existing property-resolution and Lighting-parameter parsing entry points without asserting unsupported `currentColor` behavior. They complement L61's end-to-end raster pipeline fixtures.

Acceptance status: **Implemented — unverified**. Go tests have not been run and no independent browser-renderer comparison has been recorded.

Next:
- Verify actual raster output for translucent `lighting-color` values in both Lighting primitives, including premultiplication and alpha semantics.
- Test `lighting-color` presentation-style inheritance and determine `currentColor` support from the style/computed-value model before adding expected behavior.
- Add named filter-result input and explicit primitive subregion tests for both Lighting primitives.
- Continue malformed values, zero/empty region behavior, and resource-limit coverage.


## L63 — Lighting-color alpha semantics (2026-12-15)

Added `filter_lighting_color_alpha_semantics_render_test.go` with complete SVG rendering checks for both `feDiffuseLighting` and `feSpecularLighting`.

The fixtures compare opaque `#ff8040` with translucent `#ff804080`:
- Diffuse output must remain opaque and be identical for both lighting-color alpha values.
- Specular output alpha must be derived from the maximum resulting RGB component, and must not be multiplied by the lighting-color alpha.
- Both tests compare the full center-pixel RGBA tuple, not only parsed color values.

This follows the Filter Effects lighting definitions: diffuse lighting produces alpha 1 everywhere, while specular alpha is max(Sr, Sg, Sb); the lighting-color property supplies the light RGB components. References: Filter Effects Module Level 1 sections 9.10, 9.19, and 11.5.

Acceptance status: **Implemented — unverified**. Go tests and browser comparison have not been run.

Next:
- Add end-to-end `currentColor` resolution for `lighting-color` using the primitive's computed `color` value; currentColor support in ordinary paint does not yet establish lighting-property support.
- Verify inherited CSS color declarations, style order, and CSS color function forms on lighting primitives.
- Add named filter-result input and primitive subregion interaction cases with non-uniform/transparent alpha fields, beyond existing flat-field coverage.
- Continue malformed property values, empty-region behavior, and resource-boundary checks.


## L64 — Resolve currentColor for Lighting primitives (2026-12-15)

Implemented end-to-end `currentColor` resolution for `lighting-color`:
- `parseSVGFilterLighting` now accepts the CSS-wide `currentColor` keyword instead of rejecting it as an unknown literal color.
- A resolver obtains the primitive's computed `color` through the existing inherited SVG style chain, including ancestor `color` and inline style declarations, then resolves the value to an RGB color before raster execution.
- Both `feDiffuseLighting` and `feSpecularLighting` use the resolved value in the actual filter pipeline.

Added `filter_lighting_current_color_render_test.go`, comparing currentColor rendering with the equivalent explicit inherited RGB color for both primitives, including an inline style declaration that sets `color` and `lighting-color`.

Commits:
- Production parsing/resolution: `228be294`
- Filter execution integration: `473c0dd0`
- Render regression tests: `7c7a239b`
- Corrected fixture scope so the filter primitive inherits `color` from the ancestor group containing its `<defs>`: `04b5c5e8`

Acceptance status: **Implemented — unverified**. Go tests and browser comparison have not been run.

Next:
- Cover CSS-wide values (`inherit`, `initial`, `unset`) on `lighting-color` and ensure style declaration priority over presentation attributes.
- Verify parent color inheritance through nested `defs`/filter structures and primitive-local `color` overrides.
- Add named filter-result input and non-flat alpha/subregion combinations for both Lighting primitives.
- Continue malformed values, empty-region behavior, and resource-boundary checks.


## L65 — Lighting-color CSS-wide values and cascade (2026-12-15)

Corrected Lighting property computation according to Filter Effects:
- `lighting-color` is non-inherited and has initial value `white`.
- An unspecified value, `initial`, or `unset` computes to white.
- Explicit `inherit` reads the immediate parent's computed `lighting-color`; it does not search arbitrarily up the ancestor chain.
- `currentColor` resolves against the `color` property on the Lighting primitive.
- Inline CSS declarations take precedence over the corresponding presentation attribute through the shared `styleProperty` cascade lookup.

Production change:
- `filter_lighting_parse.go` accepts `inherit`, `initial`, and `unset` during preflight parsing, then resolves the computed value before raster execution.
- Both Lighting primitives use the same computed-value resolver.

Added `filter_lighting_css_wide_keywords_render_test.go`:
- Render comparisons for `inherit`, `initial`, and `unset` on both diffuse and specular Lighting.
- Explicit inherited value supplied by the immediate filter parent.
- CSS declaration overriding a conflicting presentation attribute for both primitives.

Commits:
- Computed-value handling: `70ccf21a`
- CSS-wide keyword and cascade render tests: `b8709582`
- Corrected the inheritance fixture to place the declaration on the immediate filter parent: `300af4e6`

Acceptance status: **Implemented — unverified**. Go tests and browser comparison have not been run.

Next:
- Add named filter-result input cases with non-uniform and transparent alpha height fields for both Lighting primitives.
- Exercise primitive subregion clipping at fractional and partially out-of-bounds edges while using named inputs.
- Verify nested filter/defs style scope and primitive-local `color` overrides for `currentColor`.
- Continue malformed color values, empty regions, and resource-boundary coverage.


## L66 — Non-uniform named Lighting input with primitive clipping (2026-12-15)

Added `filter_lighting_named_nonuniform_height_subregion_render_test.go` to exercise the filter graph rather than only flat-field fixtures:
- `feTurbulence` creates a deterministic, spatially varying RGBA source; Lighting consumes it through the named `height-field` result.
- Both `feDiffuseLighting` and `feSpecularLighting` are tested with explicit primitive subregions.
- Pixels outside the primitive subregion must remain transparent.
- Diffuse output alpha is checked as fully opaque; specular output alpha is checked against max(R,G,B).
- Multiple distinct in-region RGBA values are required to guard against accidentally flattening the alpha-derived height field.

Acceptance status: **Implemented — unverified**. Go tests and browser comparison have not been run.

Next L67:
- Add fractional and partially out-of-filter-bounds primitive subregions over named non-uniform inputs.
- Exercise transparent alpha holes and sharp alpha transitions in the named height field.
- Compare named-result Lighting against equivalent implicit-input pipelines where the graph semantics permit.
- Revisit nested `defs`/filter color scope and primitive-local `color` overrides.


## L67 — Primitive-local currentColor override (2026-12-15)

Extended `filter_lighting_current_color_render_test.go` with a conflicting-color case:
- The ancestor group supplies `color: #12a0e0`.
- The Lighting primitive itself supplies `color: #e04020; lighting-color: currentColor`.
- Both diffuse and specular output are compared against the equivalent literal `lighting-color="#e04020"` rendering.

This verifies that `currentColor` is resolved from the Lighting primitive's own computed `color`, not accidentally captured from an ancestor or the element referencing the filter.

Commit: `f84eb8ff`.

Acceptance status: **Implemented — unverified**. Go tests and browser comparison have not been run.

Next L68:
- Exercise fractional primitive subregions that partially exceed the filter region while consuming named non-uniform height fields.
- Add transparent alpha holes and sharp alpha transitions to the Lighting height input.
- Compare output clipping and edge samples for both diffuse and specular primitives.
- Continue filter style scope and malformed-value coverage.


## L68 — Transparent height holes and clipped Lighting subregions (2026-12-15)

Added `filter_lighting_transparent_height_holes_clipped_region_render_test.go`:
- `feTurbulence` produces a deterministic named source.
- `feComponentTransfer` applies a discrete alpha transfer to create sharp transparent/opaque height-field transitions.
- Both Lighting primitives consume the named `height-cutout` result.
- The explicit primitive subregion begins outside the filter's top-left bounds and is clipped to the filter region.
- Tests check transparent pixels outside the clipped output, diffuse alpha=255, specular alpha=max(R,G,B), and non-uniform in-region RGBA output.

Commit: `6f7671bc`.

Acceptance status: **Implemented — unverified**. Go tests and browser comparison have not been run.

Next L69:
- Add a named-input height-field with a narrow alpha edge crossing a fractional primitive subregion boundary.
- Verify fractional subregion clipping and sampling do not leak into neighboring pixels.
- Add the corresponding diffuse/specular paired cases and inspect edge behavior against existing alpha-height sampling coverage.
- Continue malformed CSS color values and empty filter/primitive regions.


## L70 — Sheared inherited Lighting input bounds (2026-12-15)

Added `filter_lighting_sheared_inherited_input_region_render_test.go`:
- Exercises both `feDiffuseLighting` and `feSpecularLighting` with a named `feFlood` height-map using `objectBoundingBox` primitive units.
- Omits the Lighting primitive's own `x`/`y`/`width`/`height`, so its subregion is inherited from the named input.
- Applies a non-axis-aligned shear to the filtered target and asserts the expected conservative device-space output bounds, transparent pixels outside, and the diffuse/specular alpha contracts.

Status: **Implemented — unverified**. The test is committed on `main`; it has not been executed and has not been compared with an independent renderer. The expected transformed bounds still require runtime and reference validation.

Next:
- Add a non-uniform alpha height field crossing the sheared fractional boundary and assert edge samples, not only output bounds.
- Compare the sheared Lighting fixture with a named independent SVG renderer and record version/tolerance.
- Continue Filter Effects primitive defaults, parameter validation, and region/input-union matrices; do not publish global SVG coverage percentages before S0 defines the denominator.
 

## L71 — Non-uniform alpha height field across sheared fractional bounds (2026-12-15)

Added `filter_lighting_nonuniform_sheared_fractional_height_render_test.go`:
- Exercises diffuse and specular Lighting with a deterministic turbulence source whose alpha is discretized into multiple height levels.
- Routes the source through a named `height-map` result before Lighting.
- Uses fractional primitive subregion coordinates and a fractional translation plus shear on the filtered target.
- Checks transformed-target clipping, diffuse/specular alpha contracts, and that the non-uniform height field produces multiple output colors.

Status: **Implemented — unverified**. The regression is committed on `main`; focused/full Go execution and independent renderer comparison remain pending. It intentionally avoids asserting exact fractional edge pixels until a reference renderer establishes the expected rasterization.

Next L72:
- Add a narrow, hand-authored alpha step crossing a fractional sheared edge so edge samples can be calculated independently of turbulence.
- Establish browser-reference output for the same fixture and document renderer/version and pixel tolerance.
- Continue SVG Filter Effects attribute and region semantics matrix; retain explicit unverified status until execution.


## L72 — Hand-authored alpha step at sheared fractional samples (2026-12-15)

Added `filter_lighting_alpha_step_sheared_fractional_sampling_test.go`:
- Builds a deterministic two-row alpha height map with a sharp transparent-to-opaque step.
- Samples at fractional pixel-edge coordinates that represent positions mapped through an inverse shear.
- Asserts independently calculated bilinear heights on the transparent side, at quarter/mid/three-quarter positions across the discontinuity, and on the opaque side.
- Uses the existing alpha-height sampler directly, keeping this test independent of turbulence and SVG rasterization noise.

Status: **Implemented — unverified**. The test is committed on `main`; no Go execution or independent browser comparison is claimed. It validates the alpha interpolation primitive, not the complete transformed filter pipeline.

Next:
- Add an end-to-end SVG fixture with a narrow alpha step and sheared target, then capture Chromium output for the same source.
- Verify the mapping from device pixel centers to height-field sample coordinates under the full affine inverse transform.
- Keep exact pixel tolerances evidence-based; do not alter implementation rounding from this unit fixture alone.


## L73 — End-to-end SVG alpha step under shear (2026-12-15)

Added `filter_lighting_alpha_step_sheared_svg_render_test.go`:
- Creates a two-level source alpha field from adjacent SVG rectangles with different opacity values.
- Applies diffuse and specular Lighting to `SourceGraphic` under a fractional translation plus shear.
- Checks conservative transformed-target clipping, diffuse/specular output alpha invariants, and distinct lighting responses across the alpha discontinuity.

Status: **Implemented — unverified**. The SVG fixture is committed on `main`; Go execution and browser-reference comparison have not been performed. The current assertions deliberately avoid exact edge-pixel values.

Next:
- Execute focused tests and diagnose fixture/parser issues before adding more assertions.
- Capture the same SVG in a named/versioned independent browser renderer and compare stable interior and edge pixels.
- Verify that the group SourceGraphic alpha is preserved through the filter input pipeline.


## L74 — Lighting SourceGraphic/SourceAlpha height equivalence (2026-12-15)

Added `filter_lighting_source_alpha_equivalence_render_test.go`:
- Renders diffuse Lighting from both `SourceGraphic` and `SourceAlpha` using the same partially transparent geometry.
- Changes only source RGB (red versus blue) while retaining identical alpha and geometry, then compares complete rendered pixel buffers.
- Compares `SourceGraphic` and `SourceAlpha` outputs for the same source, checking the SVG Lighting rule that the input alpha channel supplies the height field.

Status: **Implemented — unverified**. The end-to-end tests are committed on `main`; focused Go execution and independent renderer comparison remain pending.

Next:
- Run the new equivalence tests and investigate any mismatch in SourceAlpha construction or filter input resolution.
- Add the equivalent RGB-independence assertion for specular Lighting and non-sRGB filter color interpolation.
- Continue validating alpha input semantics across named results and primitive subregions.


## L75 — Specular Lighting alpha-only and named-result inputs (2026-12-15)

Added `filter_lighting_specular_alpha_input_equivalence_render_test.go`:
- Verifies `feSpecularLighting` output is invariant when source RGB changes while source alpha and geometry remain fixed.
- Compares `SourceGraphic`, `SourceAlpha`, and a named identity-alpha intermediate produced by `feComponentTransfer`.
- Compares complete output pixel buffers to cover the full rendered primitive region.

Status: **Implemented — unverified**. The fixture is committed on `main`; Go execution and independent browser comparison remain pending.

Next:
- Execute diffuse and specular alpha-input fixtures together and resolve any mismatch in source input construction or named-result handling.
- Extend coverage to non-sRGB filter interpolation and point/spot light input semantics.


## L76 — Point/spot Lighting alpha height inputs (2026-12-15)

Added `filter_lighting_point_spot_alpha_input_render_test.go`:
- Exercises specular Lighting with both `fePointLight` and `feSpotLight`.
- Checks RGB independence for `SourceGraphic` and `SourceAlpha` while preserving identical source alpha.
- Compares complete output buffers for SourceGraphic/SourceAlpha equivalence for each light source.

Status: **Implemented — unverified**. Go test execution and independent renderer comparison remain outstanding.

Next:
- Execute the point/spot fixtures and verify the selected geometry produces non-empty highlights, not merely matching empty output.
- Add named intermediate inputs and transformed light-coordinate cases after confirming baseline output.


## L77 — Point/spot Lighting non-empty and named-alpha checks (2026-12-15)

Extended `filter_lighting_point_spot_alpha_input_render_test.go`:
- Adds a non-empty-output assertion that requires at least one visible specular-highlight pixel for each light source, preventing equivalence checks from passing solely because both outputs are transparent.
- Adds equivalence checks between `SourceAlpha` and a named identity-alpha `feComponentTransfer` result for both point and spot lights.

Status: **Implemented — unverified**. The fixture and assertions are committed on `main`; Go execution and independent renderer comparison remain pending.

Next:
- Run focused Lighting tests and inspect the highlight masks, especially the spot-light cone boundary.
- Add transformed point/spot light coordinate and named-result subregion cases based on verified non-empty baselines.


## L78 — Diffuse Point/Spot Lighting alpha input matrix (2026-12-15)

Added `filter_lighting_point_spot_diffuse_alpha_input_render_test.go` to complement the existing specular light-source matrix:
- Covers `feDiffuseLighting` with `fePointLight` and `feSpotLight`.
- Checks RGB independence for both `SourceGraphic` and `SourceAlpha` inputs.
- Compares complete pixel buffers for SourceGraphic/SourceAlpha equivalence and requires visible output to avoid empty-result false positives.

Status: **Implemented — unverified**. Go execution and independent browser comparison have not been performed.

Next:
- Execute diffuse and specular point/spot cases and verify light-coordinate transforms against an independent renderer.
- Add spot-cone boundary assertions and verify `limitingConeAngle` edge behavior.


## L79 — Point/spot light composed affine transforms (2026-12-15)

Added `filter_lighting_point_spot_composed_transform_render_test.go`:
- Compares nested ancestor-plus-element transforms against the equivalent flattened affine matrix.
- Exercises both `fePointLight` and `feSpotLight` through the Specular Lighting filter pipeline.
- Uses a named flood height-map input so the comparison isolates light-coordinate/transform propagation from source-alpha construction.

Status: **Implemented — unverified**. Go execution and independent browser comparison remain pending.

Next:
- Run focused transform fixtures and verify non-empty point/spot highlights.
- Add direct assertions for transformed spot axis and limiting-cone boundary positions, then compare against a reference renderer.


## L87 — Nested Use and contextual paint integration (2026-12-15)

Planned conformance slice following the L86 SVG2 paint fallback work.

- Context channels: `context-fill` and `context-stroke` must remain associated with the marker host when marker content instantiates local `use` references.
- Instance topology: direct use, nested use, repeated sibling instances, cyclic references, and reference-depth boundary.
- Paint inputs: solid colors, inherited Gradient servers, inherited Pattern servers, unresolved local servers with fallback, and external/relative IRIs with explicit fallback.
- Oracles: compare full RGBA buffers against equivalent marker fixtures that inline the same referenced geometry; check sibling isolation after each instance.
- Boundary: external resource loading is intentionally unsupported; tests must verify deterministic unresolved-reference/fallback handling rather than imply network support.

Acceptance remains pending focused/full Go execution and independent SVG renderer comparison. No global SVG conformance percentage is inferred from this slice.


### L87 regression progress

Added `marker_context_nested_use_render_test.go`:
- `context-fill` and `context-stroke` pass through a marker child `use`, a nested Group, a second `use`, and the referenced path.
- Pattern-backed host fill and stroke paint are included for both context channels.
- Tests use explicit sampled-pixel assertions and are intended to complement the direct marker context-paint tests.

Status: **Regression-authored — unverified**. Go execution, full-suite validation, and independent SVG renderer comparison remain pending. Remaining L87 coverage: Gradient-backed context paints, repeated sibling instance isolation, cyclic/depth-limited references, and external/relative IRI fallback boundaries.


### L87 implementation update

- Updated `engine.go` so each local `use` instance passes a contextual-paint frame derived from the computed fill/stroke of that `use` element, including the associated paint-server references. Nested instances repeat the operation at their own use boundary.
- Added direct `use` and nested `use` tests for `context-fill` / `context-stroke`, plus marker-host solid and Pattern paint propagation through nested use chains.
- Normative basis: SVG 2 defines the context element for elements in a use-instantiated subtree as the corresponding `use` element, and says context paint retains paint-server coordinate-space/bounding-box behavior from that context element. See https://www.w3.org/TR/SVG/latest/painting.html#SpecifyingPaint.
- Status: **Implemented — unverified**. Runtime tests and independent renderer comparisons remain pending. Remaining L87 cases: Gradient paint, sibling-instance isolation, cycles/depth limits, and external/relative IRI fallback boundaries.


### L87 known limitation discovered during source review

The new use-instance frame currently carries the computed context paint value/reference, but does not yet carry the context element's geometry bounding box and coordinate transform. SVG 2 requires context paint server references to use the context element's coordinate space and bounding box. The existing Pattern fixtures use uniform user-space tiles and cannot detect this mismatch. Add objectBoundingBox Gradient/Pattern and non-uniform user-space Pattern fixtures before considering L87 accepted; then extend the style/context representation to preserve context geometry and transform.


### L87 regression progress — sibling instance isolation (2026-12-15)

Added `TestUseContextPaintIsIsolatedAcrossSiblingInstances` to `marker_context_nested_use_render_test.go`. Two sibling `use` instances reference the same geometry with different computed `fill` values (red and blue); the test samples each rendered instance independently. This guards against contextual-paint state leaking between sibling instances.

Status: **Regression-authored — unverified**. The focused test and full Go suite have not been executed in this environment. This test covers value isolation only; it does not close the known SVG 2 paint-server coordinate-space/bounding-box gap. Next: add Gradient-backed context-paint fixtures, then implement and test context-element geometry/transform propagation for objectBoundingBox and transformed userSpaceOnUse servers. Keep L87 open until these semantics, cycle/depth behavior, external-reference fallback, execution, and independent renderer comparisons are addressed.


### L87 regression progress — Gradient-backed context paints (2026-12-15)

Added two rendering regressions to `marker_context_nested_use_render_test.go`: `TestUseContextFillPreservesGradientPaintServer` and `TestUseContextStrokePreservesGradientPaintServer`. Both instantiate referenced geometry with `<use>`, supply a `userSpaceOnUse` linear Gradient as the use element's computed paint, and sample opposite ends of the rendered geometry to ensure the context paint server is retained rather than reduced to a solid fallback.

Status: **Regression-authored — unverified**. These fixtures cover paint-server preservation and directional color sampling in a straightforward translated instance. They do not yet establish correct context-element objectBoundingBox semantics, arbitrary transform composition, or paint-server coordinate inheritance for nested transformed instances. No test execution or independent renderer comparison is claimed. Next: add objectBoundingBox Gradient cases with deliberately different host/context bounds, then determine and implement the context element's geometry/transform frame before extending to transformed Pattern cases.


### L87 regression progress — objectBoundingBox context frame (2026-12-15)

Added `TestUseContextFillObjectBoundingBoxGradientUsesWholeInstanceBounds`. The fixture uses one `use` instance whose referenced group contains two separated rectangles, both painted with `context-fill`; the use element supplies an objectBoundingBox linear Gradient. Sampling near the left and right ends distinguishes a single instance-wide bounding box (red on the left, blue on the right) from incorrectly resolving the Gradient independently against each child rectangle (both child centers become near the midpoint).

Status: **Regression-authored — unverified**. This is the next discriminating fixture for the known L87 gap; it has not been executed here. Implementation work must carry the context element's complete geometry bounds and CTM alongside the context paint reference, without changing ordinary target-local paint bounds. Nested use must preserve or deliberately replace that frame according to the newly established context element. After implementation, run this test plus existing context paint and Gradient/Pattern suites before marking the behavior complete.


### L87 implementation progress — context paint geometry frame (2026-12-15)

Implemented an initial frame-carrying path for `use` context paints:
- `svgStyle` now retains separate context-fill/context-stroke instance bounds and transforms, plus per-fill/per-stroke contextual paint-frame metadata.
- The `use` renderer computes the referenced instance's complete geometry bounds and composes the use transform with the referenced root transform.
- Gradient and Pattern paint-server sampling for descendants using `context-fill` / `context-stroke` is redirected through a contextual paint wrapper. Descendant geometry coverage remains based on the descendant's own paths and bounds.
- Stroke paint resolution transfers the contextual frame when context paint is used as stroke.

Status: **Implementation-authored — unverified**. No Go tests or independent renderer comparison have been executed in this environment. The new objectBoundingBox regression and existing userSpaceOnUse context tests are the first focused validation targets. Follow-up work must cover nested-use context replacement, transformed referenced roots, context stroke with objectBoundingBox paint, Pattern coordinate frames, and invalid/empty geometry behavior. Do not close L87 until those cases are executed and reviewed.


L87 follow-up regression additions (2026-12-15): added `TestUseContextFillObjectBoundingBoxGradientIncludesReferencedRootTransform` and `TestUseContextStrokeObjectBoundingBoxGradientUsesWholeInstanceBounds`. Together with the instance-wide fill test, these exercise referenced-root translation and the stroke paint path. Status remains **Regression-authored — unverified**; test execution and independent renderer comparison remain outstanding.


L87 nested-use follow-up (2026-12-15): added `TestNestedUseContextFillEstablishesItsOwnInstanceFrame` for a nested use with an explicit Gradient, and adjusted context-frame propagation so a computed fill/stroke that is itself context-derived retains its originating frame instead of being unconditionally rebased to the nested instance. This distinction is required when nested use inherits `context-fill` / `context-stroke` from an outer context. Status: **Implementation-authored and regression-authored — unverified**; the focused suite has not been executed. Continue with a discriminating nested inherited-context fixture and Pattern coordinate-space cases before considering this path stable.


L87 nested inherited-frame regression (2026-12-15): added `TestNestedUseInheritedContextFillRetainsOuterGradientFrame`. The fixture deliberately places nested geometry inside a larger referenced instance and uses a sharp Gradient transition so rebasing the inherited context frame changes the expected sample. Status: **regression-authored — unverified**; execution and independent renderer comparison remain outstanding. Pattern-backed context paints and userSpaceOnUse transform semantics remain separate follow-ups.


L87 Pattern context-paint regression (2026-12-15): added `TestUseContextFillPreservesObjectBoundingBoxPatternPaintServer`. The Pattern uses objectBoundingBox for both tile and content units; its partial-width content makes the second separated shape distinguish a shared referenced-instance bbox from per-descendant local bounds. Status: **regression-authored — unverified**; Go execution and independent renderer comparison remain outstanding. This does not yet establish full Pattern/context-paint conformance or settle userSpaceOnUse CTM semantics.


L87 context-stroke Pattern regression (2026-12-15): added `TestUseContextStrokePreservesObjectBoundingBoxPatternPaintServer`, complementing the fill-side Pattern test with two separated stroked shapes and partial-width objectBoundingBox Pattern content. SVG 2 Painting defines context paint server coordinates and bounding boxes as those of the context element, and explicitly requires continuity across elements in a use shadow tree (https://svgwg.org/svg2-draft/painting.html#context-paint). Pattern `userSpaceOnUse` coordinates are likewise defined from the current user coordinate system at the point the Pattern is referenced (https://svgwg.org/svg2-draft/pservers.html#PatternElement). These normative statements expose an outstanding implementation audit: verify that the saved context transform represents the `<use>` context element's CTM, not accidentally the referenced root's own transform. Test remains **authored — unverified**; no conformance claim is made.


L87 coordinate-frame split (2026-12-15): `<use>` context paint now retains two frames: the referenced instance geometry frame for `objectBoundingBox` paint servers, and the `<use>` context element CTM (including its supplemental x/y translation) for `userSpaceOnUse` paint servers. Added `TestUseContextFillUserSpaceGradientUsesUseCoordinateSystem`, which translates the referenced root and samples a user-space gradient where rebasing to that root would produce a different color. This is a targeted regression, not a completed conformance claim. Pattern user-space, context-stroke, nested-use frame propagation, and independent renderer comparison remain open. Test execution status: authored, not executed in this workflow.


L87 follow-up (2026-12-15): code review caught and corrected a malformed `context-stroke` style propagation assignment introduced during the coordinate-frame split; the stroke paint transform is now carried separately from its user-space transform. Added `TestUseContextStrokeUserSpaceGradientUsesUseCoordinateSystem` and `TestUseContextFillUserSpacePatternUsesUseCoordinateSystem` to extend the translated referenced-root regression to context stroke and Pattern. Both tests are authored but not executed. Verify the user-space Pattern tile/content phase against an independent SVG renderer before treating this behavior as conformant. Also audit `context-stroke` user-space Pattern and nested-use inheritance.


L87 completion gate update (2026-12-15): the coordinate-frame implementation now has targeted regressions for objectBoundingBox Gradient/Pattern and userSpaceOnUse Gradient plus context-fill Pattern/context-stroke Gradient. The userSpaceOnUse context-stroke Pattern case is being added separately. L87 remains **open / unverified** until the full matrix (including nested-use frame inheritance and invalid/empty geometry), focused/full Go execution, and independent renderer comparisons are recorded.

## L88 — use-shadow-tree paint-server coordinate continuity (2026-12-15)

Objective: close the remaining SVG 2 context-paint coordinate and inheritance gaps before expanding to another protocol family.

Scope:
- Complete the 2 × 2 context channel / paint-server matrix: context-fill and context-stroke × Gradient and Pattern, for both objectBoundingBox and userSpaceOnUse.
- Distinguish the use context element CTM from transforms on the referenced root and nested referenced descendants; include non-commuting affine transforms and supplemental x/y translation.
- Verify nested use behavior for locally established context paint versus recursively inherited context-fill/context-stroke, including sibling instance isolation.
- Verify paint-server fallback for missing/wrong-type local references and context paint with no context element; external IRIs remain unsupported and must be tested as deterministic unresolved references, not network fetches.
- Preserve the context element's instance-wide object bounding box while keeping descendant geometry bounds for coverage and ordinary paint.

Acceptance:
- Pixel-buffer or discriminating pixel assertions for every matrix cell and transform/inheritance boundary.
- No test is marked passed until focused and full Go suites execute successfully.
- Compare pinned fixtures against an independent SVG renderer; record renderer/version and any intentional implementation boundary.
- Keep status **Implemented — unverified** until both execution and reference comparison are complete.

First task: add the missing userSpaceOnUse context-stroke Pattern phase regression, then add nested-use and fallback cases before changing rendering semantics further.


L88 recursive context-paint follow-up (2026-12-15): added `TestNestedUseContextStrokeRecursivelyInheritsOuterPaint`. An outer `<use>` supplies a solid stroke, an intermediate nested `<use>` specifies `stroke="context-stroke"`, and two descendant shapes consume `context-stroke`. Both instances are sampled to ensure the recursive paint reference reaches the outer context rather than disappearing at the intermediate use. Regression-authored — unverified; run focused/full Go tests and compare with an independent renderer before acceptance.


L88 context-fill recursion follow-up (2026-12-15): added `TestNestedUseContextFillRecursivelyInheritsOuterPaint`, mirroring the stroke-side nested-use regression. An outer `<use>` supplies red fill; an intermediate `<use>` uses `fill="context-fill"`; two descendant rectangles consume `context-fill`. This isolates recursive fill inheritance from stroke geometry and paint-server coordinate behavior. Regression-authored — unverified; execute focused/full Go tests and compare against an independent SVG renderer before acceptance.


L88 nested paint-server coordinate follow-up (2026-12-15): added `TestNestedUseContextFillUserSpaceGradientKeepsOuterUseCoordinates` and `TestNestedUseContextFillUserSpacePatternKeepsOuterUseCoordinates`. Both route the outer use's paint through an intermediate nested use via `fill="context-fill"`, then consume it on transformed leaf geometry. The gradient sample distinguishes outer-use user space from leaf transform rebasing; the Pattern sample distinguishes the expected transparent phase from an incorrectly shifted red phase. Regression-authored — unverified.


L88 nested context-stroke paint-server follow-up (2026-12-15): added `TestNestedUseContextStrokeUserSpaceGradientKeepsOuterUseCoordinates` and `TestNestedUseContextStrokeUserSpacePatternKeepsOuterUseCoordinates`. These mirror the fill-side L125 cases for the stroke channel: an outer `<use>` supplies a userSpaceOnUse paint server, an intermediate `<use>` forwards it through `stroke="context-stroke"`, and transformed leaf geometry consumes it. The Gradient checks the expected blue region; the Pattern checks a transparent phase that would become red if rebased through the leaf transform. Regression-authored — unverified.


L88 nested objectBoundingBox context-paint follow-up (2026-12-15): added `TestNestedUseContextFillObjectBoundingBoxPatternUsesOuterInstanceBounds` and `TestNestedUseContextStrokeObjectBoundingBoxPatternUsesOuterInstanceBounds`. Each uses an outer `<use>` paint-server context forwarded through an intermediate nested `<use>`; two separated leaf shapes distinguish the shared outer-instance object bounding box from per-leaf rebasing. Both cases remain regression-authored — unverified.


L88 nested objectBoundingBox Gradient follow-up (2026-12-15): added paired context-fill/context-stroke regressions in `nested_use_context_paint_object_bounding_box_gradient_render_test.go`. Each forwards a red-to-blue objectBoundingBox Gradient through an intermediate nested `<use>` to two separated leaf shapes; endpoint samples assert that both leaves share the outer instance frame. Regression-authored — unverified.


L88 affine context-paint follow-up (2026-12-15): added `nested_use_context_paint_transform_composition_render_test.go`. The context-fill and context-stroke cases combine `<use x/y>` placement with a non-unit scale on the referencing `<use>`, then forward the paint through an intermediate nested `<use>`. Both remain regression-authored — unverified.


L88 sibling-instance isolation follow-up (2026-12-15): added `sibling_use_context_paint_isolation_render_test.go` with paired sibling `<use>` cases. Each instance forwards its own computed red or blue context paint through a nested `<use>`; the samples assert that one instance cannot inherit the sibling's paint. Regression-authored — unverified.


L88 no-context-element follow-up (2026-12-15): added `context_paint_without_context_element_render_test.go`. The regression places `fill="context-fill"` and `stroke="context-stroke"` directly on ordinary root descendants, outside any `<use>` context, and expects both to paint nothing. Regression-authored — unverified.



L88 fallback regression progress (2026-12-15): added `context_paint_reference_fallback_render_test.go` with two end-to-end cases: a missing Gradient IRI with a solid `fill` fallback forwarded through `context-fill`, and a wrong-type local reference with a solid `stroke` fallback forwarded through `context-stroke`. These cases verify that the computed context paint carries both its paint-server reference and its parsed fallback color into the instantiated subtree. Status: **Regression-authored — unverified**; focused/full Go execution and independent renderer comparison remain outstanding. L88 remains open; next add non-commuting affine transform coverage and then audit invalid/cyclic local paint-server references.



L88 non-commuting affine follow-up (2026-12-15): added `nested_use_context_paint_noncommuting_affine_render_test.go` with paired context-fill/context-stroke cases. A userSpaceOnUse Gradient is forwarded through an intermediate nested `<use>`; the outer instance applies `translate(10 1) rotate(90)`, mapping the gradient axis onto the rendered vertical axis. Endpoint samples distinguish preservation of the outer use coordinate frame from accidental rebasing to leaf-local coordinates. Status: **Regression-authored — unverified**. Focused/full Go execution and independent renderer comparison remain required. Next: add skew/reflection and nested transform-order coverage, then audit invalid/cyclic paint-server references.



L88 skew/reflection follow-up (2026-12-15): added `nested_use_context_paint_skew_reflection_render_test.go` with nested-use regressions for a skewX(30) context-fill Gradient and a reflected scale(-1 1) context-stroke Gradient. The cases sample opposite ends of the userSpaceOnUse gradient in the transformed output to detect accidental coordinate-frame rebasing or loss of orientation. Status: **Regression-authored — unverified**; test execution and reference-renderer comparison remain required. Next: cover nested transform composition order (including transforms on both the wrapper and nested use), then inspect paint-server fallback/cycle resolution.



L88 multilevel transform-order follow-up (2026-12-15): added `nested_use_context_paint_multilevel_transform_order_render_test.go` with paired fill/stroke cases. The outer use rotates and translates the instance; its referenced wrapper adds a skew; an inner use adds a scale before the leaf geometry consumes context paint. Endpoint samples assert that the gradient remains anchored to the outer context element while descendant transforms affect geometry composition only. Status: **Regression-authored — unverified**. Focused/full Go execution and independent renderer comparison remain required. Next: audit cyclic and invalid paint-server references in the Context Paint path and reconcile any unsupported behavior with the SVG paint fallback rules.



L88 cyclic paint-server follow-up (2026-12-15): added `context_paint_cyclic_gradient_fallback_render_test.go` with paired context-fill/context-stroke cases. Both use a two-node cyclic Gradient href chain and assert that the explicit solid fallback is painted through the context-paint channel when the referenced paint server cannot resolve. Status: **Regression-authored — unverified**. Verify focused/full Go tests and compare behavior with a standards-conformant renderer before closing this edge case.



L88 Pattern Context Paint phase (2026-12-15): added `use_context_paint_pattern_fill_stroke_render_test.go` with paired `context-fill` and `context-stroke` tests whose outer `<use>` supplies a userSpaceOnUse Pattern paint server. These regressions cover paint-server type handoff from the Use context into the referenced shadow tree, complementing the Gradient transform/fallback matrix. Status: **Regression-authored — unverified**. Next: cover mixed patternUnits/patternContentUnits, Pattern transform, and nested Pattern href in the Context Paint channel; then verify all tests locally and against an independent renderer.



L88 Pattern transform and nested href follow-up (2026-12-15): added `use_context_paint_pattern_transform_nested_href_render_test.go`. The new cases route a translated/scaled Pattern through both context-fill and context-stroke, then route an href-derived nested Pattern inside another Pattern through context-fill. Pixel checks cover painted stripes and transparent tile gaps. Status: **Regression-authored — unverified**. Mixed Pattern coordinate modes and Pattern content that itself consumes Context Paint remain open; run focused/full Go tests and independent renderer comparisons before acceptance.



L88 mixed Pattern coordinate-mode follow-up (2026-12-15): added `use_context_paint_pattern_mixed_units_render_test.go`. The new regressions cover objectBoundingBox tile units with userSpaceOnUse content through context-fill, and userSpaceOnUse tile units with objectBoundingBox content through context-stroke. Pixel assertions include repeat boundaries and transparent gaps. Status: **Regression-authored — unverified**; exact rendering behavior must be confirmed by running the focused Go tests.



L88 Pattern opacity and Use-instance isolation follow-up (2026-12-15): added `use_context_paint_pattern_opacity_instances_render_test.go`. It checks that Pattern opacity is applied once when the Pattern is passed as context-fill, and that context-stroke Pattern sampling remains isolated across differently transformed Use instances. Status: **Regression-authored — unverified**. Confirm exact alpha and instance bounds with focused Go execution before acceptance.



L88 Pattern/Gradient composition follow-up (2026-12-15): added `use_context_paint_pattern_gradient_content_render_test.go`. The new cases pass a Pattern through context-fill and context-stroke while its tile content paints via an href-derived Gradient. They assert repeated painted stripes and transparent tile gaps. Status: **Regression-authored — unverified**; focused Go execution is still required.



L88 Pattern content Context Paint follow-up (2026-12-15): added `use_context_paint_pattern_content_context_paint_render_test.go`. The two regressions exercise context-stroke inside Pattern content when the Pattern is supplied through context-fill, and context-fill inside Pattern content when the Pattern is supplied through context-stroke. They assert repeated painted stripes and transparent tile gaps. Status: **Regression-authored — unverified**; validate the exact SVG2 context-paint inheritance semantics and execute focused Go tests before acceptance.



L88 Marker Context Paint with inherited Pattern follow-up (2026-12-15): added `pattern_marker_context_href_render_test.go`. Paired marker-end cases use an href-derived Pattern as the host fill or stroke and consume it inside the marker through context-fill/context-stroke. Status: **Regression-authored — unverified**; focused Go execution and reference-renderer comparison remain required.


## S0 continuation — clause-level audit of contextual paint-server coordinate frames (2026-12-15)

The current Pattern/Marker and Pattern/Use context-paint fixture sequence has expanded, but remains **Implemented — unverified**. The next focused audit slice is the coordinate-frame contract when an href-derived Pattern is passed from a marker host into marker content. Keep the host element's paint-server reference, object-bounding-box frame, user-space transform, and marker-local geometry distinct. Do not treat solid-color/Gradient fixtures or a successful parser path as proof of Pattern coordinate conformance.

Acceptance for this slice: paired href-derived versus equivalent explicit Pattern fixtures; both context-fill and context-stroke; Pattern transform inheritance/override; objectBoundingBox and userSpaceOnUse; nontrivial host bounds; complete pixel-buffer comparison; no sibling marker state leakage; focused/full Go execution; and comparison with a named independent SVG renderer. External IRIs remain excluded and must not trigger network access. This work does not establish a global SVG coverage percentage.


L144 progress (2026-12-15): authored paired render regressions for href-derived Pattern transform overrides through marker context-fill and context-stroke. The fixtures compare complete output pixel buffers against equivalent explicit Pattern definitions. This does not yet satisfy the planned objectBoundingBox/multiple-host matrix and has not been executed or reference-compared. Keep L144 open; next add non-degenerate host-bound and objectBoundingBox cases before considering implementation acceptance.


L144 follow-up (2026-12-15): added href-derived objectBoundingBox Pattern cases for both marker context-fill and context-stroke, using a non-degenerate closed host path and full pixel-buffer comparison against explicit Pattern definitions. The remaining planned gap is per-instance isolation across distinct host bounds; tests are still unexecuted and not reference-compared.


L144 multi-instance follow-up (2026-12-15): `pattern_marker_context_instance_bounds_render_test.go` now compares two differently sized host rectangles using one href-derived objectBoundingBox Pattern, for both context-fill and context-stroke. This tests per-host frame consistency across marker instances. The comparison is only derived-versus-explicit equivalence; direct normative pixel expectations, execution, and independent renderer comparison remain mandatory. L144 remains OPEN.


L144 pixel-oracle hardening (2026-12-15): added direct expected-color presence checks for the multi-host objectBoundingBox marker fixtures (red context-fill, blue context-stroke) before derived-versus-explicit full-buffer comparison. This is a non-vacuity check, not a complete coordinate oracle; keep L144 open until tests run and a reference renderer confirms exact spatial behavior.


L144 transform override matrix (2026-12-15): expanded the objectBoundingBox multi-host fixtures to cover href-derived `patternTransform` override (`base: translate(.1 .1)`, derived override: `translate(.2 0)`) for both marker context-fill and context-stroke. The explicit comparison fixture carries only the effective derived transform. Tests remain unexecuted and unverified; exact pixel placement and independent renderer agreement are still acceptance requirements.


L144 acceptance matrix addition (2026-12-15): href-derived Pattern now has two transform override classes in the multi-host objectBoundingBox Marker tests: a non-identity derived transform and an explicit `none` reset of the base transform. Both context-fill and context-stroke have paired explicit-definition comparisons and expected-color presence checks. Still unverified; do not close until Go tests/vet and independent renderer spatial comparison are complete.


L144 transform override negative controls (2026-12-15): four additional tests compare derived Pattern outputs against the same href inheritance with no derived transform override. They require non-identical pixel buffers for non-identity overrides and explicit `none` resets in both context-fill and context-stroke. This verifies observability of the attribute behavior, not its exact normative transform composition. Tests have not been executed; independent renderer and spatial pixel oracle remain mandatory.


L144 userSpaceOnUse transformed-host matrix (2026-12-15): added paired href-derived-versus-explicit Pattern regressions for marker context-fill and context-stroke. Fixtures combine two differently sized host paths, a transformed ancestor group, non-zero user-space Pattern origin, non-square tile dimensions, and a derived transform override. Expected-color presence prevents blank-output equality. Tests are not executed; exact tile placement and independent renderer comparison remain mandatory.


L144 userSpaceOnUse override negative controls (2026-12-15): added context-fill/context-stroke tests that require derived `patternTransform="translate(1 0)"` to differ from inherited base `translate(.5 0)` while both host paths are nested under a non-identity group CTM. This checks attribute observability in the transformed-host case, not the normative matrix order or exact placement. Focused Go execution, per-host pixel coordinates, and independent SVG renderer comparison remain outstanding.


L144 mixed-unit marker Pattern matrix (2026-12-15): added four tests across both mixed coordinate configurations and both context paint channels, using href inheritance, derived `patternTransform` override, transformed ancestor CTM, multiple host geometries, visible-color guard, and derived-versus-explicit pixel equality. This expands coordinate-mode cross coverage but does not establish normative per-instance tile positions or transform multiplication order. Tests remain unexecuted; independent renderer validation is still required.


L144 validation matrix update (2026-12-15): mixed-unit Pattern coverage now includes derived-transform observability (override versus inherited base) for context-fill/context-stroke and host-order isolation (forward versus reversed disjoint host declarations) for both channels. Full-buffer equality checks detect order-dependent leakage but do not prove exact per-host placement. No claim of runtime pass: tests were added but not executed in this environment.

### L144 next execution plan — absolute marker-region oracle and non-commuting matrices (2026-12-15)

Current evidence includes derived-versus-explicit full-buffer equality, visible-color guards, transform override/reset negative controls, mixed-unit combinations, and host-order invariance. These are not absolute conformance oracles: two equally misplaced outputs can still compare equal, and a visible color anywhere in the image does not establish correct marker placement.

Next:
- Identify marker-only sample coordinates separately for each disjoint host instance; assert expected opaque paint and expected transparent tile-gap/control pixels in each host's marker region.
- Calculate expected positions from the marker context element's paint layer. For objectBoundingBox, use the context element's geometric (stroke-excluded) bbox transform; for userSpaceOnUse, use the context element's user coordinate system. Do not substitute marker-child bounds or referenced-root transforms.
- Exercise a genuinely non-commuting composition (e.g. non-uniform scale followed by translation, compared with the reverse order); include a shear/rotation case after the basic oracle is stable. Verify patternTransform's post-multiplication relative to the implicit objectBoundingBox-to-user-space transform as specified by SVG 2 §14.3.1.
- Run the focused L144 tests, full go test ./..., and go vet ./... locally when available; compare the same exact sample coordinates with a named independent renderer and record its version.

Keep L144 **OPEN** until every oracle is executed and the independent renderer agrees. This plan does not claim that current regression-authored tests have passed.
L144 implementation increment (2026-12-15): pattern_object_bbox_transform_order_test.go now includes a non-commuting scale(2 1) translate(.25 0) versus translate(.25 0) scale(2 1) fixture. It asserts the distinct absolute painted/transparent pixel intervals for both orders on a known 8×2 host geometry. This strengthens the Pattern transform oracle, but is not a substitute for marker-only per-host samples; L144 remains OPEN until focused/full tests and an independent renderer comparison are recorded.

## Current incremental conformance note — L144 Marker Pattern context paint (2026-12-15)

The active slice remains L144; it is not accepted. The latest regression increment adds non-commuting Pattern transform-list order checks through both Marker `context-fill` and `context-stroke`. These checks establish that transform order affects output, but they do not establish the absolute normative tile phase at each host.

Next acceptance work remains:
1. Add per-host marker-only painted and transparent pixel coordinates plus a tile-gap control.
2. Exercise all four `patternUnits`/`patternContentUnits` combinations and both contextual paint channels.
3. Record the normative matrix mapping and compare exact samples against a named independent SVG renderer.
4. Run focused and full Go tests plus `go vet ./...` when a local Go environment is available.

Status remains **Regression-authored — unverified**. No coverage percentage or conformance acceptance is claimed.


L144 incremental update (2026-12-15): the transform-order regression set now includes both non-uniform scale/translation and skewX/translation order pairs for Marker context-fill and context-stroke. This adds a shear-based non-commuting case. It does not replace the required per-host absolute RGBA oracle, tile-gap control, four coordinate-unit combinations, or independent renderer comparison. Status remains Regression-authored — unverified; L144 remains OPEN.


L144 incremental coverage update (2026-12-15): added userSpaceOnUse Pattern regressions for negative half-unit origin phase and partial-tile clipping at the right viewport boundary, including explicit painted/tile-gap samples. Remaining acceptance evidence includes transformed clipping, non-integer tile periods, execution of focused/full Go tests and vet, and independent renderer comparison. Status: Regression-authored — unverified; L144 remains OPEN.


L144 incremental update (2026-12-15): fractional userSpaceOnUse tile-period coverage now includes a 2.5-unit period with a 1.5-unit painted span and stable interior pixel samples. The test intentionally avoids tile-edge pixels, leaving fractional-edge antialiasing as a separate conformance item. Execution and independent renderer evidence are still required; status remains Regression-authored — unverified.


L144 incremental update (2026-12-15): Pattern phase coverage now includes a fractional 2.5-unit tile period and a 1.5-unit painted span, checked at interior pixel centers over multiple repeats. Fractional edge antialiasing remains a separate test concern. The regression is unexecuted and needs independent renderer evidence; L144 remains OPEN.


L144 incremental update (2026-12-15): fractional Pattern period coverage now includes `patternTransform="scale(2 1)"`, asserting the scaled 5-unit tile period and 3-unit painted span through multiple repeats. This checks transformed lattice scaling but not rotated/sheared viewport clipping. Test remains unexecuted and requires independent renderer evidence; L144 remains OPEN.


L144 incremental update (2026-12-15): added a 90-degree Pattern transform regression that samples the rotated tile lattice and viewport-clipped painted/gap bands across repeated periods. This is a quarter-turn boundary fixture only; arbitrary-angle transforms, fractional transformed clipping, execution, and independent renderer evidence remain required. Status remains Regression-authored — unverified; L144 remains OPEN.


L144 incremental update (2026-12-15): Pattern transform coverage now includes a `skewX(45)` lattice regression with explicit painted and transparent samples derived from inverse-mapped tile coordinates. This guards against shearing content while leaving repetition axis-aligned. The case is authored but unexecuted; combined affine transforms, independent renderer evidence, and Go test/vet execution remain required. L144 remains OPEN.


L144 incremental update (2026-12-15): added combined affine-shear/fractional-period Pattern coverage (`skewX(45)`, period 2.5, painted span 1.5), with inverse-mapped row samples for painted and transparent regions. This avoids edge pixels but remains authored/unexecuted. Combined rotate+shear clipping, runtime verification, and independent renderer evidence remain required; L144 stays OPEN.


L144 incremental update (2026-12-15): added per-host marker-region color assertions for objectBoundingBox Pattern context-fill/context-stroke. The two marker regions are checked independently, so one host cannot satisfy the other host's assertion. This is an intermediate spatial oracle only; exact painted/transparent phase samples, execution, and independent renderer comparison remain required. L144 remains OPEN.


L144 incremental update (2026-12-15): added explicit alpha-zero exterior controls around both marker instances for objectBoundingBox Pattern context-fill/context-stroke. The controls detect paint escaping the intended marker/host region but must not be mistaken for internal Pattern tile-gap assertions. Tests remain authored/unverified; exact spatial oracle, focused/full execution, and named renderer comparison are still acceptance gates. L144 stays OPEN.




L144 incremental update (2026-12-15): added `pattern_marker_context_fractional_phase_render_test.go` with paired Marker context-fill/context-stroke regressions for a userSpaceOnUse Pattern using a negative fractional origin (`x=-1.8`) and fractional tile period (`width=2.5`). Each case compares the complete pixel buffers against an otherwise identical Pattern whose origin is shifted by exactly one tile period (`x=0.7`). This checks periodic-origin equivalence without assuming an unverified absolute marker-local phase. A non-empty-output guard prevents vacuous equality. These fixtures are **Regression-authored — unverified**: focused Go execution, full-suite/vet checks, and exact-coordinate comparison with a named independent renderer remain outstanding. Keep L144 OPEN; this does not establish the objectBoundingBox mapping or all four Pattern unit combinations.


L144 incremental update (2026-12-15): added `pattern_marker_context_unit_combinations_render_test.go` to exercise all four `patternUnits`/`patternContentUnits` combinations through both Marker `context-fill` and `context-stroke` (eight subtests). Each case uses a bounded host path so objectBoundingBox has a non-degenerate geometric bounding box, then compares complete rendered pixel buffers before and after shifting the Pattern origin by exactly one tile period. A non-empty-alpha guard rejects vacuous comparisons. This is a periodicity/metamorphic regression, not yet an absolute tile-phase oracle: it does not prove the normative transform mapping or per-host pixel placement. Tests are **Regression-authored — unverified**; focused Go execution, full `go test ./...`, `go vet ./...`, and independent renderer comparison remain outstanding. L144 stays OPEN.


L144 incremental update (2026-12-15): added `pattern_marker_context_default_units_render_test.go` to compare omitted Pattern coordinate-unit attributes against their SVG defaults (`patternUnits=objectBoundingBox`, `patternContentUnits=userSpaceOnUse`) through Marker context-fill and context-stroke. Each channel compares complete pixel buffers and includes a visible-red guard. This closes a default-attribute regression gap only; it does not replace explicit absolute marker-region samples or independent renderer validation. Tests remain Regression-authored — unverified; L144 remains OPEN.


L144 incremental update (2026-12-15): added `pattern_marker_context_individual_default_units_test.go`. The test independently omits `patternUnits` while holding `patternContentUnits` explicit, then independently omits `patternContentUnits` while holding `patternUnits` explicit. Both cases run through Marker context-fill and context-stroke and compare full pixel buffers against explicit SVG defaults, with a visible-paint guard. This isolates the two defaulting rules rather than allowing a combined omission test to mask which default was exercised. Regression-authored — unverified; L144 remains OPEN pending focused/full Go execution and independent renderer evidence.


L144 incremental update (2026-12-15): added `pattern_marker_context_default_origin_test.go` to independently verify that omitted Pattern `x` and omitted Pattern `y` each render identically to an explicit zero coordinate. Both omissions are checked separately through Marker context-fill and context-stroke, with full-buffer equality and a visible-paint guard. This covers the default origin coordinates only; it does not establish negative/percentage origin resolution, tile clipping, or the full affine mapping. Regression-authored — unverified; L144 remains OPEN pending Go execution and independent renderer comparison.


L144 incremental update (2026-12-15): added `pattern_marker_context_nonpositive_dimensions_test.go` to verify omitted Pattern `width`/`height` (initial value zero), explicit zero, and negative tile dimensions independently. All six dimension cases are exercised through both Marker context-fill and context-stroke and compared pixel-for-pixel with a non-painting Marker control. This is a regression check for non-paintable tile dimensions, not a full invalid-value grammar or independent-renderer result. Regression-authored — unverified; L144 remains OPEN pending focused/full Go execution and independent renderer comparison.


L144 incremental update (2026-12-15): added `pattern_marker_context_bbox_percentage_origin_test.go`. For Marker context-fill and context-stroke, it independently compares objectBoundingBox Pattern `x="25%"` with `x=".25"`, `y="50%"` with `y=".5"`, and the combined percentage origin with its numeric equivalent. The fixtures contain two differently sized host shapes and require visible Pattern output. This is a syntax-equivalence/metamorphic check; it does not establish absolute tile placement or userSpaceOnUse percentage viewport resolution. Regression-authored — unverified; L144 remains OPEN pending Go execution and independent renderer comparison.


L144 incremental update (2026-12-15): added `pattern_marker_context_viewport_percentage_origin_test.go`. For Marker context-fill and context-stroke, it compares userSpaceOnUse Pattern `x="25%"` with the viewport-resolved `x="6"` (24-unit viewport width), and `y="50%"` with `y="6"` (12-unit viewport height), independently and together. The fixture requires visible output and compares complete pixel buffers. This is a viewport-percentage equivalence regression, not a nested-viewBox absolute placement oracle. Regression-authored — unverified; L144 remains OPEN pending Go execution and independent renderer comparison.


L144 incremental update (2026-12-15): added `pattern_marker_context_nested_viewport_percentage_origin_test.go`. Within a nested SVG using `viewBox="10 20 12 12"`, the test compares userSpaceOnUse Pattern `x="25%"` against the resolved user-space length `x="3"`, and `y="50%"` against `y="6"`, independently and together. Both Marker context-fill and context-stroke are covered with full pixel-buffer comparisons and a visible-paint guard. This isolates nested viewBox extent handling from the root viewport case; it is still a metamorphic equivalence test, not an independent renderer oracle. Regression-authored — unverified; L144 remains OPEN pending Go execution and independent renderer comparison.


L144 incremental update (2026-12-15): extended `pattern_marker_context_nested_viewport_percentage_origin_test.go` with negative and fractional nested-viewBox percentage coordinates: `x="-10%"` versus `x="-1.2"`, `y="12.5%"` versus `y="1.5"`, and their combination. Both context-paint channels remain covered. These cases extend percentage parsing/equivalence coverage but do not establish an absolute device-pixel oracle or independent renderer agreement. Regression-authored — unverified; L144 remains OPEN.


## L55 — feBlend no-composite with unequal alpha and filter color spaces (2026-12-16)

Added `filter_blend_no_composite_unequal_alpha_colorspace_test.go`. The SVG-level regression renders a multiply blend with a quarter-alpha source and three-quarter-alpha backdrop in both `sRGB` and `linearRGB` filter interpolation spaces.

The assertions cover source-only, overlapping, and backdrop-only pixels. In both spaces, no-composite output alpha must remain the source alpha, backdrop-only pixels must not become output, and ordinary premultiplied RGB channels must remain bounded by alpha. The overlap result must differ between sRGB and linearRGB, proving that the selected filter interpolation space reaches the no-composite mixing operation rather than being ignored.

Normative basis: Filter Effects §9.5 defines the `no-composite` behavior for feBlend; Filter Effects §6.1 defines `color-interpolation-filters` and its linearRGB initial value. References: https://www.w3.org/TR/filter-effects-1/#feBlendElement and https://www.w3.org/TR/filter-effects-1/#ColorInterpolationFiltersProperty.

Status: **Implemented — unverified**. The regression is committed to `main`; no Go execution or independent-renderer comparison is claimed. Next: add transparent/opaque unequal-alpha boundaries in both interpolation spaces, then compare the same fixtures with a named browser renderer. Do not mark the feBlend row accepted until execution and reference comparison are recorded.


L55 follow-up — transparent/opaque no-composite boundaries (2026-12-16): added `filter_blend_no_composite_transparent_opaque_boundary_test.go`. The SVG-level matrix covers transparent source over opaque backdrop and opaque source over transparent backdrop in both sRGB and linearRGB. It samples source-only, overlap, and backdrop-only regions, asserting that the no-composite result retains source alpha and does not leak backdrop-only pixels. Status: Implemented — unverified; focused/full Go execution and named reference-renderer comparison remain outstanding. This adds boundary fixtures, not feBlend acceptance.


## L56 — Remaining separable feBlend modes (2026-12-16)

Implemented the six remaining separable modes defined by Compositing and Blending Level 1: `color-dodge`, `color-burn`, `hard-light`, `soft-light`, `difference`, and `exclusion`. The shared `blendSeparableChannel` helper evaluates unpremultiplied normalized channel values and clamps the result to [0,1]. Both ordinary feBlend compositing and the Filter Effects `no-composite` path now dispatch these modes; the feBlend mode validator accepts the six keywords.

Added `filter_blend_separable_modes_test.go` with normative formula vectors, singularity/endpoint cases, and premultiplied-output invariants. Normative references: https://www.w3.org/TR/compositing-1/#blending and https://www.w3.org/TR/filter-effects-1/#feBlendElement.

Status: **Implemented — unverified**. The code and regression tests are committed; Go execution, SVG-level independent renderer comparisons, and linearRGB/sRGB parity checks remain outstanding. Non-separable modes (`hue`, `saturation`, `color`, `luminosity`) remain unsupported and are not included in this acceptance item.


## L57 — Non-separable feBlend modes (2026-12-16)

Implemented the four non-separable blend modes from Compositing and Blending Level 1: `hue`, `saturation`, `color`, and `luminosity`. Added shared RGB helpers for `Lum`, `Sat`, `ClipColor`, `SetLum`, and `SetSat`, operating on unpremultiplied normalized channels. Wired all four modes into regular feBlend compositing and the `no-composite` path, and expanded both primitive validation and execution-time mode validation.

Added `filter_blend_nonseparable_modes_test.go` for normative formula vectors, component-preservation behavior, achromatic and endpoint inputs, premultiplied pixel-path behavior, and SVG-level mode acceptance.

Status: **Implemented — unverified**. Go tests and independent SVG renderer comparisons have not run. Additional acceptance work remains for sRGB/linearRGB parity, broad alpha combinations, and external conformance fixtures.

Normative reference: https://www.w3.org/TR/compositing-1/#blending.


### L57 follow-up — Complete standard blend-mode keyword set

A final keyword audit found that `overlay` was the remaining standard blend mode not yet represented in the implementation. Added the W3C Overlay formula (equivalent to Hard Light with source/backdrop roles exchanged), wired it into both compositing paths and validators, and added formula, pixel-bound, and SVG acceptance coverage. The standard 16-mode feBlend keyword set is now represented in dispatch and validation. Status remains **implemented — unverified** pending Go test execution and independent renderer comparisons.


## L58 — feBlend alpha/color-space matrix and source integrity (2026-12-16)

Removed an accidentally duplicated trailing implementation block from `filter.go`, including the orphaned tail of a second `parseFilterNumber` body and duplicate declarations for 20 filter helpers. Kept the complete first implementation, including the newly added 16-mode blend dispatch. A source-level declaration scan now reports no duplicate function names in `filter.go`.

Added `filter_blend_modes_matrix_test.go`:
- all 16 blend modes across ordinary compositing and `no-composite`;
- source/backdrop alpha combinations covering transparent, half-transparent, and opaque boundaries;
- premultiplied RGB channel bounds and expected output-alpha checks;
- SVG-level integration matrix across `sRGB` and `linearRGB`, three source/backdrop opacity pairs, and both compositing paths.

Status: **Committed — execution unverified**. The GitHub file was re-read and duplicate declarations were checked textually. Go formatting, compilation, and test execution have not been run in this environment.


## L59 — feBlend default-space and no-composite numerical checks (2026-12-16)

Added targeted assertions beyond render-success coverage:
- `no-composite` normal blending preserves the source pixel, while multiply is checked against the source-alpha-retaining mixing equation for unequal source/backdrop alpha;
- non-overlapping source/backdrop bounds are checked independently for ordinary compositing and `no-composite`;
- `color-interpolation-filters` resolution is checked for omitted, `initial`, `auto`, explicit `sRGB`, and explicit `linearRGB` values. The implementation deterministically selects `linearRGB` for `auto`, which is permitted by the specification.

The W3C Filter Effects definition requires `no-composite` to omit alpha compositing while retaining the blend mixing operation; absent an explicit color-interpolation-filters value, the initial value is `linearRGB`. Status: **committed, execution unverified**; no claim of Go test success is made.


## L60 — feComposite Porter–Duff and arithmetic operator matrix (2026-12-16)

Added `filter_composite_operator_matrix_test.go` coverage for all six Porter–Duff-style operators (`over`, `in`, `out`, `atop`, `xor`, `lighter`) with an unequal-alpha input pair, checking each premultiplied RGBA channel against its operator factors. Existing equal-alpha reference vectors remain in place. Added arithmetic-operator vectors for product, weighted component sums, negative lower-bound clamping, and upper-bound clamping; all four channels are evaluated independently using the Filter Effects formula. Added coefficient-parser tests for omitted defaults, signed decimals, exponents, and invalid Go-only/non-number forms.

The current implementation already contains all seven Filter Effects Level 1 operator keywords, defaults missing coefficients to zero, and clamps arithmetic channel outputs through the byte conversion routine. This phase adds regression coverage without changing the implementation. Status: **committed, execution unverified**; Go tests and external renderer comparisons remain outstanding.


## L61 — feComposite arithmetic color-interpolation integration (2026-12-16)

Added an SVG-level pixel regression that composites mid-gray and black with arithmetic coefficients k2=k3=0.5. It compares explicit sRGB, explicit linearRGB, and omitted color-interpolation-filters (the default linearRGB) so the test distinguishes arithmetic performed in encoded sRGB from arithmetic performed in linear-light RGB. The expected channel values are approximately 64 for sRGB and 92 for linearRGB, with alpha remaining opaque.

This closes a gap not covered by the existing coefficient matrix and zero-alpha named-result chain: those tests checked arithmetic channel math, but did not prove that the primitive's selected interpolation space is applied at the SVG integration boundary. Status: **committed, execution unverified**; no Go test or external renderer comparison has been run.


## L62 — filter color-space conversion with arithmetic edge samples (2026-12-16)

Added low-level transfer-function regression tests for two important nonstandard-but-valid intermediate samples that can arise in filter pipelines: transparent pixels retaining nonzero RGB components, and arithmetic `feComposite` pixels whose RGB components exceed alpha. The transparent case verifies sRGB→linearRGB conversion, unchanged zero alpha, and an in-place linearRGB→sRGB round trip. The extended-component case verifies that conversion does not clamp RGB down to alpha and preserves alpha across both directions; its chosen values remain within the 8-bit channel range to avoid conflating alpha preservation with unavoidable byte saturation.

These tests target the conversion boundary used before and after `feComposite` and protect subsequent primitives from silently losing arithmetic output. Status: **committed, execution unverified**; Go tests and external renderer comparisons have not been run.


## L63 — arithmetic transparent-RGB named chain through feColorMatrix (2026-12-16)

Added an SVG-level integration regression that creates a zero-alpha/nonzero-RGB result with arithmetic `feComposite`, passes that named result through an identity `feColorMatrix` under `linearRGB`, then consumes it in a second arithmetic composite. The assertions check that the downstream result remains visible, retains the red contribution, and stays within the primitive region. This complements the L62 helper-level transfer tests by exercising allocation, named-result lookup, color-space conversion, and subsequent primitive consumption together. Status: **committed, execution unverified**.


## L84 — descriptive content model across filter primitives (2026-12-16)

The Filter Effects Level 1 element definitions permit descriptive children (`title`, `desc`, and `metadata`) on filter primitives, not only on the top-level `filter`, `feMerge`, `feComponentTransfer`, and lighting containers. The previous generic preflight rejected every child element for most primitives, even when the child was descriptive and should not affect rendering.

Updated filter preflight to ignore descriptive children on all supported filter primitives while continuing to reject unsupported executable/dynamic children. `metadata` payloads remain opaque, and `feMergeNode` now accepts descriptive children without changing merge-node ordering or the requirement for at least one actual `feMergeNode`.

Added render-level pixel-equivalence regressions for `feFlood`, `feOffset`, and `feGaussianBlur`, plus a negative test proving that an `animate` child remains rejected by this static renderer. Existing component-transfer, merge, and lighting descriptive-child tests remain in place.

Normative reference: [Filter Effects Module Level 1 — filter primitive content models](https://www.w3.org/TR/filter-effects-1/).

Status: **Implemented — unverified**. The source and tests are committed to `main`; no Go test, vet, or independent-renderer result is claimed. Next: complete a per-primitive content-model/attribute audit against the normative inventory, starting with `feImage`, `feMergeNode`, and `feComponentTransfer` child ordering and version-specific differences. Record only concrete mismatches, then execute focused and full Go validation when a Go environment is available.


## L85 — RFC 2397 percent-encoded feImage payloads (2026-12-16)

The existing `feImage` data-URI path accepted only the `;base64` form. RFC 2397 also defines non-Base64 data payloads, where octets outside the safe URL character set are represented with `%xx` escapes. This rejected otherwise valid embedded raster images even when their media type and decoded bytes were supported.

Updated the shared data-URI inspection path to accept both Base64 and percent-encoded payloads for the renderer's supported raster MIME subset (`image/png`, `image/jpeg`, `image/gif`). Percent decoding uses URL path semantics so `+` is not incorrectly converted to a space. The encoded URI is bounded before decoding, the decoded byte limit remains enforced, and the existing image-header format/MIME agreement and pixel-count checks remain shared by preflight and execution. MIME declarations are parsed with the standard library and syntactically valid parameters are accepted; malformed declarations and unsupported media types remain rejected. External-resource loading remains outside the current supported profile.

Added a real one-pixel PNG regression encoded entirely as `%xx`, including pixel equality and temporary-pixel-budget release checks, plus malformed-percent-escape rejection with no retained reservation. Added acceptance tests for valid MIME parameters and rejection coverage for malformed MIME parameters.

Normative reference: [RFC 2397, Sections 2–3](https://www.rfc-editor.org/rfc/rfc2397/), which defines both `data:[<mediatype>][;base64],<data>` and percent-encoded octets when `;base64` is absent.

Status: **Implemented — unverified**. Changes are committed to `main`; Go tests, vet, and independent renderer comparison have not been run. Next: audit `feImage` fragment-resource semantics and remaining data-URI grammar edge cases, then continue `feMergeNode` and `feComponentTransfer` content-model/attribute coverage.


## L86 — feImage same-document URI fragment decoding (2026-12-16)

SVG URL references are URI references: fragment identifiers may contain percent-encoded octets. The previous `feImage` path compared the raw fragment spelling directly with XML `id` values, rejecting references such as `href="#caf%C3%A9"` when the target ID is `café`. It also recognized the `data:` scheme with a case-sensitive prefix check, although URI scheme names are case-insensitive.

Added a shared same-document fragment decoder using URL path-unescape semantics (preserving literal `+`) and routed feImage preflight, rendering, and reference-cycle traversal through it. Invalid percent escapes are rejected. Added a shared case-insensitive data-scheme predicate and used it for both feImage validation and execution. Regression tests cover UTF-8 percent decoding, literal plus preservation, malformed/non-fragment references, cycle detection through an encoded ID, and mixed-case `data:` schemes.

Normative references: [SVG 2 URL reference processing](https://www.w3.org/TR/SVG2/linking.html) describes same-document URL references and fragment processing; [RFC 3986](https://www.rfc-editor.org/rfc/rfc3986) defines URI scheme syntax and case-insensitive scheme comparison.

Status: **Implemented — unverified**. Code and tests are committed to `main`; focused/full Go tests, vet, and independent renderer comparisons remain outstanding. External-document loading and advanced SVG fragment selector forms remain outside the current renderer profile. Next: verify the decoded-fragment behavior with end-to-end feImage rendering and audit `feMergeNode`/`feComponentTransfer` content and attribute semantics.


## L87 — feImage encoded-fragment end-to-end rendering and URI fast-path consistency (2026-12-16)

Extended the L86 helper-level URI coverage through the public `Render` pipeline. New render regressions reference a non-ASCII XML ID through its UTF-8 percent-encoded fragment (`#caf%C3%A9`) and a separate ID containing a literal plus (`#icon+name`), asserting actual output pixels and transparency outside the referenced content. This guards against accidentally using form-decoding semantics for URL fragments.

A follow-up path audit found that the empty-filter-region validation branch still used a case-sensitive `data:` prefix check even though normal feImage preflight and execution had moved to the shared case-insensitive predicate. Replaced that remaining check and changed the corrupt-payload/empty-region regression to use uppercase `DATA:` so the fast path is covered too. The shared decoder already normalizes the header before MIME parsing.

Status: **Implemented — unverified**. Tests and implementation are committed to `main`; no Go test, vet, or independent renderer execution is claimed. Next: complete a broader `feImage` URI/fragment matrix (including malformed and percent-encoded delimiters, duplicate IDs, and same-document target categories), then audit `feMergeNode` and `feComponentTransfer` against normative content models and attribute semantics.


## L88 — Filter primitive script content-model acceptance (2026-12-16)

Filter Effects Level 1 permits `script` elements in the content models of filter primitives, including `feMerge`, `feMergeNode`, `feComponentTransfer`, and transfer-function elements. The previous static renderer rejected these nodes as unsupported children in structured filter containers. Updated validation and execution to accept script nodes as inert non-rendering content, including scripts nested in `feMergeNode` and `feFunc*` elements. Script source is never evaluated; this is deliberate security behavior for a static renderer and does not implement script-driven DOM mutation or animation.

Added public `Render` regressions for script nodes in `feComponentTransfer`, `feFuncR`, `feMerge`, and `feMergeNode`, plus a parser-level test that still rejects an unrelated invalid child element. Normative reference: [Filter Effects Module Level 1 — feComponentTransfer and feMerge content models](https://www.w3.org/TR/filter-effects-1/).

Status: **Implemented — unverified**. The code and tests are committed on `main`; Go tests, vet, and renderer comparisons have not been run. Next: continue `feMergeNode` input-resolution/default and ordered compositing audit, then close remaining `feComponentTransfer` numerical and color-space boundaries.


## L89 — feMerge input resolution and duplicate result names (2026-12-16)

Audited the `feMerge` execution path against Filter Effects Level 1: merge nodes are composited bottom-to-top in document order, omitted inputs use the current previous-primitive image (or SourceGraphic when first), and named results are resolved from the closest preceding result definition. Added end-to-end `Render` regressions for an unresolved first-node input, a forward reference falling back to the preceding primitive, and duplicate result names selecting the closest preceding definition. Existing coverage already exercises ordered alpha compositing, omitted node input, subregion propagation, and linearRGB/sRGB behavior.

Status: **Tests added — unverified**. No implementation change was made because the current lookup/result map and merge loop appear to implement these rules; runtime verification is still required. Next: check `feMergeNode` permitted child content (`animate`/`set` alongside script/descriptive nodes) and audit `feComponentTransfer` function attributes, table boundaries, and alpha handling.


## L90 — feMergeNode and transfer-function animation content (2026-12-16)

The Filter Effects Level 1 content models explicitly allow `animate`, `script`, and `set` children inside `feMergeNode` and transfer-function elements (`feFuncR/G/B/A`), in addition to descriptive elements. The previous shared child validator accepted script/descriptive nodes but rejected the two animation element names. Added a dedicated `isSVGFilterAnimationChildElement` predicate for these nested content models. Animation nodes are accepted but remain inert: this static renderer does not sample a timeline or mutate attributes.

Added end-to-end Render regressions proving `animate` and `set` children are accepted inside `feMergeNode` and `feFuncR`, that static attributes still determine output, and that an unsupported nested filter primitive remains rejected. The `feMerge` and `feComponentTransfer` parent content models remain separately constrained; this change does not broaden their direct children.

Normative reference: [Filter Effects Module Level 1 — feFuncR and feMergeNode content models](https://www.w3.org/TR/filter-effects-1/). Status: **Implemented — unverified**. Go tests, vet, and renderer comparison have not been run. Next: audit animation children on remaining filter primitive content models, then close `feComponentTransfer` numeric overflow, clamping, and transparent-pixel behavior.


## L91 — simple filter primitive animation content (2026-12-16)

The Filter Effects Level 1 content models permit descriptive elements, `animate`, `script`, and `set` as children of ordinary/simple filter primitives (for example `feGaussianBlur`, `feFlood`, and `feTile`). The prior shared structural preflight accepted descriptive/script children but rejected `animate` and `set` on these primitives. Updated preflight to accept these two names only on non-structured primitives. Structured content models remain narrow: `feMerge` does not gain direct `animate`/`set`; `feComponentTransfer` still requires its `feFunc*` children; lighting primitives retain their light-source model. Animation remains inert and static attributes determine output.

Added end-to-end tests for a static `feFlood` with `animate`/`set` children, and negative tests ensuring direct animation children remain rejected on `feMerge` and `feComponentTransfer`. Status: **Implemented — unverified** (Go test/vet and renderer comparison not run). Next: inspect every structured primitive's child model, especially lighting and `feComponentTransfer`, then audit numeric transfer-function edge cases.


## L92 — lighting light-source child content model (2026-12-16)

Filter Effects Level 1 defines `feDistantLight`, `fePointLight`, and `feSpotLight` as accepting descriptive elements plus `animate`, `script`, and `set` children in any order. The lighting primitive itself has a distinct model: descriptive elements, script, and exactly one light-source element. Updated `parseSVGFilterLighting` to accept the permitted inert animation/script children on the light-source node while continuing to reject unknown nested elements. Direct animation children on the lighting primitive remain invalid, and exactly-one-light-source validation remains intact. Added parser regressions for all three light-source kinds, unsupported nested children, and invalid direct animation placement. Status: **Implemented — unverified**; Go tests/vet and renderer comparison not run. Next: audit lighting attribute animation is intentionally static, then review component-transfer numeric clamping/overflow and structured primitive models.


## L93 — feComponentTransfer output range and non-finite containment (2026-12-16)

Audited the existing `feComponentTransfer` path: source channels are converted from premultiplied RGBA to straight RGB, each channel function is applied independently, outputs are clipped to [0,1], and RGB is re-premultiplied using the transformed alpha. Added focused tests for extreme-but-supported linear/gamma parameters and table entries outside [0,1], confirming output clipping at both ends. Added a defensive regression for a non-finite intermediate function result; the existing `filterByte` conversion maps NaN to zero, preventing architecture-dependent uint8 conversion. No rendering algorithm change was needed in this slice. Status: **tests added — unverified**; Go test/vet and external renderer comparison not run. Next: add exact threshold/rounding tests around 0 and 1, alpha-zero and alpha-near-zero behavior, and verify table/discrete endpoint selection against the normative equations.


## L105 — feImage referenced-fragment context and viewport semantics (planned, 2026-12-16)

The next clause-level slice follows the L104 symbol preserveAspectRatio regression. It targets behavior that cannot be inferred from successful fragment lookup alone:

1. Resolve context-fill and context-stroke across the feImage host, referenced fragment, and nested use instance; establish the normative context source and opacity behavior before changing paint resolution.
2. Test referenced svg and symbol viewport geometry independently from the filter primitive subregion: x/y, omitted versus explicit dimensions, viewBox, preserveAspectRatio, overflow clipping, and nested transforms.
3. Exercise combined feImage/use reference chains at and beyond the depth budget, direct/indirect cycles, repeated acyclic references, and stack cleanup on every error/early-return path.
4. Verify inherited presentation properties and host-level non-inherited opacity remain separate; retain single application of opacity to the completed referenced surface.
5. Add malformed viewport and wrong-target-type negatives and verify preflight/execution consistency and temporary-pixel-budget release.

**Status: Planned.** No implementation or conformance credit is claimed by this planning entry. Each behavior must be tied to the applicable SVG 1.1, SVG 2, or Filter Effects normative text, followed by focused tests, full Go tests, go vet, and independent-renderer pixel comparison.

### L105 implementation checkpoint — feImage context paint regression (2026-12-16)

Added `filter_feimage_context_paint_render_test.go` with a public `Render` pixel regression for a same-document `feImage` fragment whose `context-fill` is reached through a nested `use` instance. The test is intended to pin context-paint propagation across the feImage reference boundary and guard against resolving the paint from the referenced node's original `<defs>` ancestry.

**Status: test committed, unverified.** The test has not been executed in this environment. If it fails, inspect the context-fill/context-stroke fields established by `use` instance creation and the `fragmentStyle` passed by the feImage renderer; do not weaken the pixel oracle without checking the applicable SVG context-paint semantics. Next: add the corresponding `context-stroke` case and explicit viewport/overflow fixtures.

### L105 implementation checkpoint — context-stroke regression (2026-12-16)

Extended `filter_feimage_context_paint_render_test.go` with a public `Render` pixel oracle for `context-stroke` crossing a same-document `feImage` reference inside a nested `use` instance. The fixture uses a stroked referenced rectangle and checks opaque blue output at interior stroke pixels. This complements the previously committed context-fill case.

**Status: test committed, unverified.** Neither test has been run in this environment. The tests establish regression intent, not conformance credit. Next inspect execution results locally, then add referenced nested-`svg` viewport cases for explicit/omitted dimensions, viewBox alignment, and overflow clipping.

### L105 implementation checkpoint — referenced nested SVG viewBox (2026-12-16)

Added `filter_feimage_nested_svg_viewport_render_test.go`. The public Render fixture references a nested `svg` fragment with an explicit 8×8 viewport and a 2:1 viewBox using `xMidYMid meet`; it checks painted content in the fitted viewport and transparent letterbox rows. This isolates the referenced fragment's own viewBox mapping from raster-image preserveAspectRatio handling.

**Status: test committed, unverified.** The Go test suite has not been run here. This fixture does not yet cover omitted dimensions, overflow clipping, percentage lengths, or transformed nested viewports. Those remain separate acceptance items.

### L105 implementation checkpoint — feImage nested SVG overflow (2026-12-16)

Added `filter_feimage_nested_svg_overflow_render_test.go` with paired public `Render` pixel oracles. The default-overflow fixture checks that content extending beyond the referenced nested SVG viewport is clipped; the `overflow="visible"` fixture checks that the same geometry can paint outside that viewport while remaining bounded by the feImage/filter surface.

**Status: tests committed, unverified.** These cases have not been executed. They isolate viewport overflow policy from filter primitive region clipping; if a test fails, inspect the nested SVG viewport compositing path before changing renderer behavior.

### L105 implementation checkpoint — feImage percentage viewport (2026-12-16)

Added `filter_feimage_nested_svg_percentage_viewport_render_test.go`. The fixture references a nested SVG whose width and height are 50% of the containing SVG viewport and whose viewBox matches the resulting 6×5 user-space viewport. A public `Render` pixel oracle checks painted content within the referenced fragment. This is a focused percentage-length case; omitted-dimension defaults and non-zero parent viewBox origins remain separate cases.

**Status: test committed, unverified.** The Go test has not been executed here. If the expected placement differs, first inspect the viewport context established around the feImage fragment renderer and the enclosing filter host; do not change global nested SVG defaults based on this single fixture.

### L105 implementation checkpoint — feImage nested SVG transform composition (2026-12-16)

Added `filter_feimage_nested_svg_transform_render_test.go`. The public `Render` fixture applies a translation transform to the referenced nested SVG and checks that its content remains visible after feImage placement. This is an initial composition smoke test; it does not yet assert the complete transformed bounds or distinguish all transform-order permutations.

**Status: test committed, unverified.** The test has not been run. Treat it as a regression candidate, not conformance evidence, until its pixel oracle and expected transform order are checked against the SVG processing model.

### L105 test refinement — observable nested SVG transform bounds (2026-12-16)

Strengthened `filter_feimage_nested_svg_transform_render_test.go` so the pixel oracle checks multiple painted samples and a transparent sample immediately before the translated fragment. The transparent edge distinguishes the nested SVG translation from a fixture that merely checks an interior pixel (which could pass even if the transform were ignored).

**Status: test committed, unverified.** The updated test has not been executed. The sample coordinates and expected clipping/transform interaction still require runtime confirmation.

### L105 implementation checkpoint — omitted nested SVG dimensions through feImage (2026-12-16)

Added `filter_feimage_nested_svg_omitted_dimensions_render_test.go`. The referenced nested SVG omits both width and height, supplies a viewBox, and paints a rectangle across the containing viewport. The public Render oracle samples the top-left, interior, and bottom-right pixels to catch empty or undersized viewport behavior.

**Status: test committed, unverified.** The Go test has not been run. The fixture specifically checks the renderer's containing-viewport fallback; it does not establish all SVG default-sizing cases, especially percentage origins, outermost SVG sizing, or symbol instance sizing.

### L105 implementation checkpoint — mixed feImage/use reference cycle (2026-12-16)

Extended `filter_image_cycle_test.go` with a mixed reference graph: a feImage fragment reaches another node through `<use>`, and that node's feImage points back to the active fragment. The expected result is deterministic cycle rejection during filter-reference validation, rather than unbounded recursive rendering.

**Status: test committed, unverified.** Existing cycle validation tracks active feImage IDs and use IDs together; this fixture records that cross-mechanism contract. The Go test has not been executed.


### L105 implementation checkpoint — repeated acyclic feImage fragment references (2026-12-16)

Added `filter_feimage_repeated_fragment_render_test.go`. Two sibling `feImage` primitives reference the same same-document fragment and are merged at distinct x positions. The public `Render` pixel oracle checks both outputs, guarding against an active-reference entry leaking from the first completed fragment render into the second.

**Status: test committed, unverified.** This checks normal-path reference-stack cleanup and repeated acyclic reuse; it does not replace the separate mixed-chain depth-boundary and error-unwind tests. Go tests, vet, and independent renderer comparison remain outstanding.


### L105 implementation checkpoint — feImage reference-chain depth boundary (2026-12-16)

Added `filter_feimage_reference_depth_test.go`. The fixture programmatically builds a same-document chain of nested `feImage` references one entry beyond `maxSVGReferenceDepth`, then asserts that the public `Render` preflight rejects it with `ErrDocumentTooComplex`. This exercises the actual reference-graph validator rather than only testing the depth-count helper.

**Status: test committed, unverified.** The test has not been executed. It covers the over-limit rejection path; exact-limit acceptance, mixed-mechanism depth composition, and cleanup following a nested render error remain separate checks.


### L105 implementation checkpoint — feImage reference-stack error unwind (2026-12-16)

Added `filter_feimage_reference_stack_test.go` with three focused regressions: a nested render error removes its active reference key, a panic still removes the key through deferred cleanup, and `renderFeImageFragment` releases its temporary surface and reference entry when nested rendering fails.

**Status: tests committed, unverified.** These exercise the shared scope helper and fragment cleanup wrapper directly. They do not yet prove every public-render failure path or resource-budget release behavior; run the focused and full Go suites before treating this checkpoint as validated.


### L105 implementation checkpoint — mixed feImage/use depth accounting (2026-12-16)

Extended `filter_feimage_reference_depth_test.go` with `TestMixedFeImageUseReferenceChainRejectsDepthBeyondLimit`. The generated same-document chain alternates `<use>` and `feImage` references and enters through a filter's `feImage`, asserting that the combined preflight traversal rejects the chain with `ErrDocumentTooComplex`. This specifically guards against either mechanism resetting the shared active-reference depth budget.

**Status: test committed, unverified.** Exact-limit acceptance and runtime rendering-path parity remain outstanding; this test covers only over-limit preflight rejection.

 
### L105 implementation checkpoint — exact mixed-reference depth boundary (2026-12-16)

Added `TestMixedFeImageUseReferenceChainAcceptsExactDepthLimit` to exercise `validateFilterImageReferenceCycles` directly with an alternating `feImage`/`<use>` chain whose active-reference count is exactly `maxSVGReferenceDepth`. This complements the public-`Render` over-limit rejection test: the validator must accept the exact boundary and reject the next reference.

**Status: regression test committed, unverified.** The test has not yet been executed locally; public rendering parity at the exact boundary remains a separate follow-up.

 
### L105 implementation checkpoint — percentage-sized nested viewport with non-zero parent viewBox (2026-12-16)

Added `TestNestedSVGPercentageSizeUsesParentViewBoxDimensions`. It checks percentage-based nested SVG `x`, `y`, `width`, and `height` against a parent `viewBox` with a non-zero minimum, including interior pixels and the right/bottom viewport boundaries. This complements the existing percentage-origin regression, which used absolute nested dimensions.

**Status: regression test committed, unverified.** Pixel assertions still require local execution and reference-renderer comparison.

 
### L105 implementation checkpoint — public-render exact mixed-reference boundary (2026-12-16)

Added `TestMixedFeImageUseReferenceChainRendersAtExactDepthLimit`. This complements the direct validator boundary test by constructing the same alternating `<use>`/`feImage` chain and sending it through public `Render`, asserting success at exactly `maxSVGReferenceDepth`. The over-limit case continues to assert `ErrDocumentTooComplex` through public `Render`.

**Status: regression test committed, unverified.** The exact-boundary public render, over-limit public render, and direct preflight acceptance tests must all be executed together to establish parity.

 
### L105 implementation checkpoint — public Render recovery after nested feImage failure (2026-12-16)

Added `TestRenderRecoversAfterNestedFeImageRenderError` to `filter_feimage_reference_stack_test.go`. The test first renders a same-document `feImage` fragment containing an invalid nested SVG transform and requires an error, then invokes public `Render` again with a valid SVG and checks the resulting pixel. This supplements the lower-level defer/unwind tests with a public API follow-up invocation.

**Status: regression test committed, unverified.** It verifies recovery across public calls; it does not replace the internal reference-stack cleanup tests or prove same-render sibling retry semantics.

 
### L105 implementation checkpoint — nested viewport transform composition (2026-12-16)

Added `TestNestedSVGViewportMatrixComposesParentTransformAndNonzeroViewBox` to `nested_svg_viewport_test.go`. It verifies the viewport matrix when a translated/non-uniformly scaled parent matrix is combined with nested SVG x/y placement, explicit viewport dimensions, and a non-zero-origin `viewBox` under `preserveAspectRatio="none"`. The expected affine matrix is asserted exactly, isolating matrix composition from raster edge sampling.

**Status: regression test committed, unverified.** The helper-level composition case complements existing raster tests for parent translation, nested viewport clipping, and aspect-ratio alignment. A full render case combining the nested element's own `transform` attribute with its viewBox mapping remains outstanding.

 
### L105 implementation checkpoint — nested SVG own transform with viewBox rendering (2026-12-16)

Added `TestNestedSVGOwnTransformComposesWithNonzeroViewBox`. This public-`Render` regression combines a nested SVG's own `translate` transform, x/y placement, a non-zero-origin viewBox, non-uniform viewBox scaling via `preserveAspectRatio="none"`, and viewport clipping. It checks interior pixels and all four viewport edges, complementing the exact helper-level affine matrix assertion.

**Status: regression test committed, unverified.** The test still needs execution and comparison against a conforming reference renderer. The expected bounds are derived from the transform order in the current implementation; runtime verification is outstanding.

 
### L105 implementation checkpoint — nested transform with meet/slice alignment (2026-12-16)

Added `TestNestedSVGOwnTransformComposesWithViewBoxMeet` and `TestNestedSVGOwnTransformComposesWithViewBoxSlice`. Both exercise the public `Render` path with a nested SVG transform, non-square viewport, square viewBox, and centered aspect-ratio alignment. The assertions cover visible content and viewport clipping edges; the `meet` case checks letterbox exclusion while the `slice` case checks cropping of oversized content.

**Status: regression tests committed, unverified.** Pixel expectations have not been executed locally or compared against an independent SVG renderer.

 
### L105 implementation checkpoint — nested transform with meet/slice alignment (2026-12-16)

Added `TestNestedSVGOwnTransformComposesWithViewBoxMeet` and `TestNestedSVGOwnTransformComposesWithViewBoxSlice`. Both exercise public `Render` with a translated nested SVG, a non-square viewport, a square viewBox, and centered aspect-ratio alignment. The `meet` case checks letterbox exclusion; the `slice` case checks cropping of oversized content at the transformed viewport boundary.

**Status: regression tests committed, unverified.** Pixel expectations have not been executed locally or compared against an independent SVG renderer.

 
### L105 implementation checkpoint — full preserveAspectRatio alignment matrix (2026-12-16)

Added `TestNestedSVGViewportMatrixAllPreserveAspectRatioAlignments`, covering all nine legal x/y alignment positions under both `meet` and `slice` for a non-square nested viewport and non-zero viewBox origin. Expected affine matrices are independently derived from scale and alignment offsets, including negative slice offsets.

**Status: test committed, unverified.** The new test has not been executed; this checkpoint does not claim complete SVG conformance.


### L105 implementation checkpoint — public-render preserveAspectRatio edge alignment matrix (2026-12-16)

Added `nested_svg_preserve_aspect_ratio_render_test.go` with public `Render` pixel oracles for all nine legal x/y alignments under both `meet` and `slice`. The off-center rectangle makes alignment observable: `meet` checks left/center/right letterbox placement and viewport edges; `slice` checks top/center/bottom crop boundaries. The fixture uses a non-zero-origin viewBox and a non-square nested viewport.

**Status: test committed, unverified.** The Go suite has not been executed in this environment and no independent renderer comparison is claimed. Next: inspect the remaining nested viewport normative cases (including invalid/degenerate viewBox dimensions, overflow behavior, and transform ordering), then continue feImage reference/resource cleanup coverage.


### L105 follow-up — nested SVG default and degenerate viewport semantics (2026-12-16)

Extended `nested_svg_preserve_aspect_ratio_render_test.go` with public-render equivalence checks for the default `xMidYMid meet` behavior, the rule that `meetOrSlice` is ignored when alignment is `none`, and the rule that `preserveAspectRatio` has no effect when the same element has no `viewBox`. Added zero-width and zero-height nested viewport cases requiring no painted output.

**Status: tests committed, unverified.** These cases are based on SVG 2 Coordinate Systems §§8.6–8.8. Local Go execution and independent-renderer comparison remain outstanding; if a zero-size case fails, inspect the viewport establishment/clip path before changing the shared viewBox transform helper.


### L105 follow-up — nested SVG viewBox invalid and zero dimensions (2026-12-16)

Added public-render regressions for negative and zero `viewBox` width/height. Per SVG 2 Coordinate Systems §8.6, a negative extent makes the `viewBox` invalid and it is treated as absent (so the nested SVG viewport still renders without viewBox mapping); a zero extent disables rendering of the element. The cases exercise both width and height independently.

**Status: tests committed, unverified.** Local Go execution and independent-renderer comparison remain outstanding. Normative reference: https://www.w3.org/TR/SVG/coords.html#ViewBoxAttribute.


### L105 implementation — SVG 2 negative/zero viewBox extent semantics (2026-12-16)

Fixed `parseViewBox` and its root/nested rendering consumers. A negative width or height now makes the viewBox absent rather than returning a fatal parse error; a zero width or height remains a present viewBox and suppresses rendering of the affected root or nested SVG element. Added root-level regressions in `engine_viewport_test.go`; the previously committed nested regressions now exercise the same shared parser and nested viewport path.

**Status: implementation and tests committed, unverified.** The Go test suite has not been executed here. Next: validate default and negative-viewBox fallback with the Go suite, then compare the root/nested behavior with an independent SVG renderer. Keep malformed viewBox syntax as an explicit parse error unless the relevant SVG parsing rule requires recovery.


### L105 follow-up — preserveAspectRatio none optional token (2026-12-16)

Corrected `parsePreserveAspectRatio`: when alignment is `none`, a syntactically valid optional `meet` or `slice` token is accepted and ignored, as required by SVG 2 §8.7. Invalid mode tokens remain errors. The public-render equivalence regressions added earlier for `none`, `none meet`, and `none slice` now directly cover this behavior.

Normative reference: https://www.w3.org/TR/SVG/coords.html#PreserveAspectRatioAttribute. **Status: implementation committed; tests remain unexecuted.**


### L105 follow-up — consistent `none` handling across image, feImage and Pattern (2026-12-16)

The earlier parser correction accepted `none meet` and `none slice` for nested/root SVG, but the image validation/drawing and feImage raster paths still rejected them. This inconsistency is now fixed: `image`, `feImage`, nested/root SVG and Pattern paths accept the optional token and ignore it when alignment is `none`. Added render-equivalence tests for image and feImage, and expanded Pattern valid-form coverage.

Normative reference: SVG 2 §8.7 states that the optional meetOrSlice value is ignored when align is `none`: https://www.w3.org/TR/SVG/coords.html#PreserveAspectRatioAttribute.

**Status: implementation and regressions committed; unverified.** Go tests and independent-renderer comparisons have not run. Next inspect image `defer` compatibility separately: SVG 2 removes `defer`, while SVG 1.1 defines special referenced-content behavior for image elements; do not silently claim that legacy behavior is fully implemented.


### L105 follow-up — legacy `defer` boundary and raster fallback (2026-12-16)

Audited the legacy SVG 1.1 `defer` prefix against SVG 2. SVG 2 removes this keyword; SVG 1.1 gives it special meaning only for an `image` referencing content that itself exposes `preserveAspectRatio`. For raster sources, the referenced resource has no such SVG attribute, so the referencing image's alignment is processed normally with `defer` ignored. For non-image contexts such as `feImage`, SVG 1.1 likewise says the prefix is ignored.

The current embedded-image decoder supports PNG/JPEG/GIF data URIs only; external resources and embedded SVG data are not supported. Therefore the legacy branch where an image inherits `preserveAspectRatio` from a referenced SVG is **not implemented** and is not claimed as covered. Added pixel-buffer equivalence tests proving raster `image` and `feImage` output is unchanged by the legacy prefix.

Normative references: SVG 1.1 §7.8 and image processing https://www.w3.org/TR/SVG11/single-page.html; SVG 2 change record (removal of `defer`) https://www.w3.org/TR/2026/CR-SVG2-20261006/changes.html.

**Status: raster compatibility tests committed; unverified.** Implementing referenced SVG resources requires a separate safe resource/render pipeline and must not be simulated by merely stripping the prefix.


### L105 implementation note — explicit embedded-SVG resource boundary and next-stage design (2026-12-16)

The embedded-image decoder now returns a dedicated, deterministic error for `data:image/svg+xml` rather than classifying it as an undifferentiated unsupported MIME type. A regression verifies that rejection happens before pixel-budget reservation and returns no image/release callback.

This is an intentional safety boundary, not SVG conformance. Supporting embedded SVG must not be implemented by calling the public `Render` function recursively without shared limits: each render currently creates its own temporary-surface budget and reference stacks. A correct implementation needs:
1. one render-scoped resource context shared by nested image and filter references;
2. cumulative input-byte, decoded-pixel, temporary-surface and nesting-depth limits;
3. a per-resource recursion/cycle stack, with guaranteed unwind on every error path;
4. a child SVG document tree and ID namespace isolated from the embedding document;
5. SVG 2 image embedding semantics: ignore the referenced SVG root's own `preserveAspectRatio` (treat as `none`), derive intrinsic aspect ratio from its viewBox/intrinsic sizing, then apply the referencing `image` element's fitting and clipping;
6. explicit tests for self-reference, mutual recursion, deep nesting, budget exhaustion, root viewBox, intrinsic dimensions, and defer legacy compatibility only where SVG 1.1 mode is intentionally supported.

Normative references: SVG 2 Embedded Content and preserveAspectRatio; SVG 1.1 §7.8 for legacy `defer`. https://www.w3.org/TR/2026/CR-SVG2-20261006/embedded.html ; https://www.w3.org/TR/SVG11/REC-SVG11-20110816/.

**Status: explicit rejection behavior committed and regression added; unverified. Embedded SVG rendering remains unsupported.**


### L105 implementation slice — SVG intrinsic aspect-ratio calculation (2026-12-16)

Added svgIntrinsicAspectRatio as a standalone SVG 2 sizing primitive for a parsed embedded SVG root:
- two positive absolute root dimensions take precedence and are converted through the renderer's existing CSS absolute-length unit handling;
- otherwise, a valid positive-extent viewBox supplies the ratio, including when width/height are missing, auto, or percentages;
- zero/negative viewBox extents, malformed viewBox values, absent sizing metadata, and nil roots produce no intrinsic ratio.

This helper is groundwork only: embedded SVG parsing and image rendering remain unsupported, and the helper is not yet wired into drawSVGImage. The behavior follows SVG 2 §8.12. Tests are committed but not executed.


### L105 implementation slice — shared embedded SVG resource guards (2026-12-16)

The existing render-scoped temporary-surface budget now also has groundwork for embedded SVG subresources:
- cumulative embedded source-byte reservation (16 MiB per render), with idempotent release;
- per-resource active-reference tracking for cycle rejection;
- a separate maximum embedded-SVG nesting depth of 16, with idempotent stack unwind.

Unit tests cover aggregate byte exhaustion/release, repeated-resource cycles, depth exhaustion, and cleanup. These guards are not yet called by the image decoder because embedded SVG parsing/rendering remains disabled. Next: introduce an internal render entry point accepting the existing resource budget, then wire byte reservation and reference-stack entry around secure child-document parsing. Keep external network and filesystem resolution disabled.


### L105 implementation slice — isolated document rendering with shared budgets (2026-12-16)

Refactored the root document renderer into `renderTreeWithBudget`. The public internal wrapper preserves the existing standalone behavior, while a caller may now provide an existing render-scoped `temporarySurfaceBudget`. Each document rebuilds its own ID map, gradients, patterns, use/clip stacks, viewport, and background scope; aggregate temporary pixels and embedded-resource accounting remain shared. Parent viewport/background/pattern-cache state is restored on every return path. A regression test checks rendered output, shared counters, and restoration of parent document state. This was the rendering seam before the secure embedded-SVG implementation below; `image/svg+xml` decoding is now enabled for the constrained data-URI case documented in the subsequent L105 increment.


### L105 implementation slice — secure embedded SVG image rasterization (2026-12-16)

`data:image/svg+xml;base64,...` is now parsed as a separate SVG document and rasterized through `renderTreeWithBudget`, sharing the parent render's temporary-pixel budget while keeping document-local IDs, gradients, patterns, viewport, and background state isolated. The child document's intrinsic aspect ratio determines a bounded working raster (maximum side 1024); when no intrinsic ratio exists, the referencing image viewport ratio is used. SVG 2's embedded-document rule is applied by treating the child root `preserveAspectRatio` as `none`.

Security boundary: only base64 data URIs are accepted; decoded source bytes are charged to the 16 MiB aggregate embedded-resource budget; a resource identity is entered in the cycle/depth guard; nested `image` and `feImage` elements are rejected; external URLs/files are not resolved. The XML parser already rejects DTD/directive tokens and applies document structural limits. Raster pixels remain charged until the caller finishes compositing.

Regression tests now cover a successful embedded SVG render, output pixels, root `preserveAspectRatio` being ignored (including a viewBox whose ratio differs from absolute intrinsic dimensions), the `drawSVGImage` integration path, target-viewport fallback sizing when intrinsic dimensions are absent or percentage-based, rejection of nested `image` and `feImage`, malformed XML, budget exhaustion, and resource release. Tests have not been executed in this environment. Next: verify sizing edge cases (missing intrinsic dimensions, percentage dimensions, viewBox precedence), add filter/resource-path negative tests, and inspect SVG 2 secure-mode rules for all remaining reference-bearing elements before declaring this coverage complete.


### L105 follow-up — embedded SVG resource cleanup matrix (2026-12-16)

Added `embedded_svg_resource_cleanup_test.go` to verify render-scoped accounting across the embedded-SVG decode lifecycle. Failure cases cover malformed child XML, rejected nested `image` and `feImage`, and raster allocation failure after source parsing. Each case asserts that temporary pixel reservations return to their prior value, cumulative embedded-source bytes are released, and the active-resource stack/depth unwind to empty. The success case asserts that source bytes and the reference stack are released after decoding while raster pixels remain reserved until the caller invokes the returned release callback; repeated release is also checked.

**Status: tests committed, unverified.** No Go test, vet, fuzz, or independent-renderer run is claimed. This closes a source-level test gap in L105 resource lifecycle coverage, not the L105 stage itself. Next: test SVG image data-URI MIME parameters and malformed base64 boundaries, then continue the secure-reference audit for the parent `feImage` path and nested-document feature policy. Keep the global coverage denominator deferred to S0.


### L105 follow-up — embedded SVG data-URI MIME boundaries (2026-12-16)

Added regressions for case-insensitive `image/svg+xml` media types with MIME parameters before the `;base64` marker, malformed base64 payloads, and percent-encoded (non-base64) SVG data URIs. The tests also assert that rejected payloads do not retain source-byte, pixel, or active-reference reservations. The accepted form remains deliberately constrained to base64 data URIs; this increment does not broaden resource loading.

**Status: tests committed, unverified.** Go execution and independent-renderer comparison remain outstanding.


### L105 implementation — embedded SVG documents as Filter Effects feImage sources (2026-12-16)

The filter image data-URI decoder now recognizes `image/svg+xml` and delegates to the existing isolated embedded-document rasterizer. This enables SVG data-URI sources for `feImage` while retaining the embedded-document security boundary: base64-only source encoding, bounded decoded bytes and raster pixels, independent document state, and rejection of nested `image`/`feImage` references and external resource loading. Validation of invisible filter regions also parses/rasterizes the SVG source before accepting it.

Added `filter_feimage_embedded_svg_test.go` for direct decode/pixel output, resource release, validation acceptance, nested-image rejection, and a full `Render` integration case. Tests are authored but have not been run. Follow-up: ensure the rasterizer's fallback intrinsic ratio uses the actual feImage primitive subregion rather than the current neutral 1:1 decode fallback; then add explicit filter-region sizing and malformed embedded XML tests.


### L105 follow-up — feImage embedded SVG fallback sizing (2026-12-16)

Replaced the fixed 1:1 fallback viewport in the actual `feImage` decode path with the computed primitive subregion dimensions. SVG documents with an intrinsic aspect ratio (absolute width/height or viewBox) continue to retain that ratio; documents without one now derive their raster fallback ratio from the `feImage` primitive region. The original two-argument decoder remains as a compatibility wrapper for validation and direct callers.

Added tests for a no-intrinsic-ratio 8:4 region (expecting a 2:1 working raster), preservation of an explicit 3:2 viewBox ratio, and end-to-end rendering of a ratio-less embedded SVG through `feImage`. Tests are authored but not executed.

### L105 follow-up — feImage preserveAspectRatio modes (2026-12-16)

Added direct regression coverage for `drawFilterRaster`'s default `xMidYMid meet`, centered `slice`, non-uniform `none`, and `xMinYMin meet` alignment behavior, including transparent letterboxing and crop/fill sampling. Added invalid alignment/mode/token rejection cases. These tests exercise raster placement independently of embedded-SVG parsing. Test execution remains pending.

### L105 follow-up — feImage primitive subregion clipping (2026-12-16)

Added focused raster-placement tests for non-origin primitive rectangles, subregions extending beyond the destination viewport, preservation of destination pixels outside the clipped subregion, and empty/zero-area regions. The tests exercise the shared `drawFilterRaster` path used by data-URI and same-document `feImage` sources. Test execution remains pending.

### L106 — feImage objectBoundingBox subregion integration (2026-12-16)

Added an end-to-end embedded-SVG `feImage` render case with `primitiveUnits="objectBoundingBox"` and percentage `x/y/width/height`. The expected pixels verify target-relative placement and clipping to the computed primitive subregion. Execution remains pending; this case must be run before treating the behavior as verified.

### L107 — negative and fractional feImage primitive bounds (2026-12-16)

Added unit coverage for `userSpaceOnUse` `feImage` primitive rectangles with negative coordinates and fractional edges. The cases verify outward floor/ceil rounding, clipping against the filter region, and preservation of negative viewport coordinates when they remain in bounds. The tests have not yet been executed.

### L108 — fractional percentage primitive bounds (2026-12-16)

Added a `userSpaceOnUse` `feImage` region test using fractional percentage values on a non-square viewport with non-round dimensions. It checks axis-specific percentage resolution and outward floor/ceil conversion to pixel bounds. Execution remains pending.

### L109 — transformed objectBoundingBox primitive regions (2026-12-16)

Added a geometry-level regression test for an `objectBoundingBox` `feImage` subregion under a combined non-uniform scale, skew, and translation matrix. The expected device-space bounds verify four-corner transformation and outward pixel rounding. Test execution remains pending.

### L110 — rotation and transformed-bound correction (2026-12-16)

Corrected the expected device-space bounds in the combined non-uniform-scale/skew test after checking all four transformed corners. Added a quarter-turn rotation case for an `objectBoundingBox` `feImage` subregion, including outward rounding. Execution remains pending.


### L111 — feImage objectBoundingBox values outside the unit interval (2026-12-16)

SVG 2 objectBoundingBox coordinates are not clamped to [0,1]: negative fractions and values greater than one are valid. Added an end-to-end feImage regression using x="-25%", y="-50%", width="150%", and height="200%" with primitiveUnits="objectBoundingBox". The test checks the expanded region, source raster placement, and clipping at the filter region boundary.

Status: test authored and committed directly to main; execution and independent renderer comparison remain pending. This closes one value-range gap only; L111 does not claim complete transformed objectBoundingBox or feImage conformance. Next: add transformed end-to-end cases that combine out-of-range values with rotation/skew and verify the final pixel bounds, then continue primitive-default and cross-primitive region interactions.


### L112 — transformed out-of-range objectBoundingBox primitive regions (2026-12-16)

Added `filter_primitive_object_bbox_out_of_range_transform_test.go`. It exercises `svgFilterPrimitiveRegion` with negative x/y and width/height greater than 100% under two exact target transforms: a quarter-turn affine matrix and a skew matrix. Expected device-space rectangles verify that the target transform composes with the normalized object-bounding-box mapping and that the expanded primitive region is transformed as a four-corner region.

Status: geometry-level regression authored and committed directly to `main`; Go execution remains pending. This does not yet verify the full public `Render` path for transformed out-of-range `feImage` pixels. Next: add public-render rotation/skew fixtures, then test partial primitive attributes inheriting transformed input subregions.


### L113 — transformed objectBoundingBox input-subregion defaults (2026-12-16)

Extended `filter_primitive_object_bbox_out_of_range_transform_test.go` with a partial-attribute case: only `x` is explicit, while `y`, `width`, and `height` inherit a device-space input subregion. The target uses a quarter-turn affine transform, and the inherited input region extends beyond the target object box. The expected rectangle checks inverse mapping through both target and objectBoundingBox transforms before applying the explicit component.

Status: geometry-level regression authored and committed directly to `main`; Go execution remains pending. Next: add public-Render pixel fixtures for transformed out-of-range `feImage`, then exercise default-region propagation across named results and multiple filter primitives.


### L114 — public Render coverage for transformed out-of-range feImage (2026-12-16)

Added `filter_feimage_object_bbox_rotated_render_test.go`. This public-`Render` fixture embeds a two-color SVG data URI, applies `primitiveUnits="objectBoundingBox"` with negative offsets and extents above 100%, and rotates the filtered target by a quarter turn. It checks final source-color placement and transparent pixels outside the expanded primitive region.

Status: end-to-end regression authored and committed directly to `main`; Go execution and reference-renderer comparison remain pending. Next: add skew and non-uniform-scale public-render variants, then cover named-result and multi-primitive region propagation.


### L115 — public Render coverage for skewed out-of-range feImage (2026-12-16)

Added `filter_feimage_object_bbox_skew_render_test.go`. The fixture exercises the public renderer with the same out-of-range objectBoundingBox feImage region used by the rotation case, but applies an affine skew to the filtered target. Assertions sample both embedded source colors and transparent pixels outside the transformed primitive region.

Status: regression authored and committed directly to `main`; Go execution and independent-renderer comparison are pending. Follow-up: add non-uniform scaling and verify the sample matrix against executed output before expanding to named-result and multi-primitive region propagation.


### L116 — public Render coverage for non-uniformly scaled out-of-range feImage (2026-12-16)

Added `filter_feimage_object_bbox_nonuniform_scale_render_test.go`. The fixture applies independent x/y scale factors to the filtered target while retaining negative objectBoundingBox offsets and extents greater than 100%. Pixel assertions cover both embedded source colors and transparent samples outside the transformed primitive region.

Status: regression authored and committed directly to `main`; Go execution and independent-renderer comparison remain pending. The affine public-render matrix now includes quarter-turn rotation, skew, and non-uniform scale. Next focus: named result subregion inheritance/redefinition and multi-primitive region propagation.


### L117 — named result redefinition and subregion replacement (2026-12-16)

Added `filter_named_result_redefinition_subregion_render_test.go`. Two `feFlood` primitives deliberately reuse the same `result` identifier with disjoint primitive subregions and different colors. A downstream `feColorMatrix` consumes that identifier; assertions require the latest definition's pixels and subregion to replace the earlier definition. The fixture uses sRGB explicitly to keep the expected color deterministic.

Status: regression authored and committed directly to `main`; execution and independent-renderer comparison remain pending. Next: exercise named results as the two inputs to `feComposite`, `feBlend`, and `feTile`, including distinct source subregions.


### L118 — multi-input primitive default region union (2026-12-16)

Added `filter_composite_named_input_union_subregion_render_test.go`. Two `feFlood` primitives create disjoint named input regions; a downstream `feComposite` with no explicit subregion consumes both. Pixel assertions require both input areas to survive and all pixels outside their union to remain transparent. This exercises the region-union rule for multi-input primitives through the public `Render` API.

Status: regression authored and committed directly to `main`; Go execution and independent-renderer comparison remain pending. Next: repeat the multi-input region matrix for `feBlend` and validate named-source tiling with `feTile`.


### L119 — feBlend multi-input default region union (2026-12-16)

Added `filter_blend_named_input_union_subregion_render_test.go`. Two disjoint named `feFlood` results feed `feBlend` in normal mode; the test checks both colored input areas survive and pixels outside their union remain transparent. This mirrors the multi-input default-region rule already exercised for `feComposite`.

### L120 — feTile named input source subregion (2026-12-16)

Added `filter_tile_named_result_subregion_render_test.go`. A named one-pixel result is deliberately separated from another named result with a different color. `feTile` consumes only the first result; the output must repeat its red source across the filter region, demonstrating that the tile source bounds come from the selected result rather than the most recently produced surface. Test execution and independent-renderer comparison remain pending.

Next: L121 tests `feMerge` input-region union and named result selection; L122 exercises multi-stage region propagation through chains of primitives.


### L121 — feMerge multi-input region union (2026-12-16)

Added `filter_merge_named_input_union_subregion_render_test.go`. Two named `feFlood` results with disjoint bounds are consumed by separate `feMergeNode` children. The public `Render` assertion checks both colors and requires transparency outside the union. This directly exercises the merge-node input enumeration used by the default primitive subregion resolver.

### L122 — chained named-result subregion propagation (2026-12-16)

Added `filter_named_subregion_primitive_chain_render_test.go`. A bounded named flood result passes through two named `feColorMatrix` stages before being combined with a second disjoint named input by `feComposite`. Assertions require the original bounded region to survive the chain and the final output to cover exactly the union. Execution and independent-renderer comparison remain pending.

Next: L123 targets empty and fully transparent named results, distinguishing an empty defined result from an unresolved name; L124 targets displacement-map dual-input bounds.


### L123 — explicitly empty named-result semantics (2026-12-16)

Added `filter_empty_named_result_no_current_fallback_render_test.go`. The filter defines an empty named result, advances `CURRENT` to a separate non-empty region, and then consumes the empty name alongside another named result. The expected pixels contain only the latter named input; this distinguishes an empty defined result from an unresolved/forward result name, which falls back to `CURRENT`.

Next: L124 will exercise `feDisplacementMap`'s two input regions and verify that its default primitive subregion accounts for both the source and displacement-map input. L125 will add mixed empty/non-empty multi-input cases.


### L124 — feDisplacementMap dual-input region union (2026-12-16)

Added `filter_displacement_map_input_union_subregion_test.go`. The tests directly exercise the default-subregion resolver with two disjoint named input rectangles, then with an explicitly empty first named input. They require the non-empty input bounds to be retained and the union to include both inputs. This isolates the geometry rule from displacement pixel sampling; a public-render displacement fixture remains a follow-up.

Next: L125 will cover mixed empty/non-empty inputs across `feBlend`, `feComposite`, and `feMerge`, with public-render checks where observable pixels distinguish region propagation from transparent sampling.


### L125 — mixed empty/non-empty multi-input region coverage (2026-12-16)

Added `filter_multi_input_empty_peer_subregion_test.go`. A table-driven resolver test covers `feBlend`, `feComposite`, `feDisplacementMap`, and `feMerge` with one explicitly empty named input and one non-empty named input. Each must retain the non-empty peer's bounds. A separate case confirms unresolved result names still fall back to `CURRENT`, preserving the distinction established in L123.

### L126 — displacement-map end-to-end sampling

Next, add a public `Render` fixture for `feDisplacementMap` with named source and map inputs, checking deterministic pixel output for zero displacement and a non-zero displacement case. Ensure expected coordinates account for channel normalization and sampling outside the source surface; do not infer region coverage from transparent pixels alone.


### L126 progress — displacement-map public rendering at zero scale (2026-12-16)

Added `filter_displacement_map_zero_scale_render_test.go`. Two disjoint named `feFlood` results feed `feDisplacementMap` with `scale="0"`; the public `Render` assertion requires the source result's red pixels to remain unchanged and all pixels outside that source to remain transparent. This adds observable sampling coverage without relying on ambiguous non-zero displacement coordinate direction. Go execution and independent-renderer comparison remain pending.

Next: L127 will cover a non-zero displacement with a controlled map and explicit channel selectors. Derive expected source sample coordinates from the implementation/spec formula and verify both positive and negative channel offsets before accepting the case.


### L127 — non-zero displacement sampling (2026-12-16)

Added `filter_displacement_map_nonzero_sampling_test.go` with direct pixel-level coverage for positive and negative red-channel displacement and alpha-channel selection. Fixtures use repeated source rows and a one-row map so the orthogonal channel's neutral midpoint does not create an edge-fringe artifact. The assertions verify the SVG sampling direction (destination samples source at destination plus the channel-derived displacement) and transparent output when the sample exits the source bounds. Go execution and independent-renderer comparison remain pending.

Next: extend the matrix to G/B channel selection, partially transparent map pixels (unpremultiplication), and exact neutral-channel behavior; then add a public `Render` fixture for the validated non-zero case.


### L127 follow-up — displacement source color-space conformance (2026-12-16)

W3C Filter Effects Level 1 specifies that `color-interpolation-filters` applies to the `in2` displacement-map input; the displaced `in` source image remains in its current color space. Corrected the `feDisplacementMap` execution path to convert only the map surface to linearRGB when requested, leaving the source surface and output samples untouched. Added `filter_displacement_map_source_color_space_render_test.go`, which checks an sRGB black/white midpoint remains near 128 under `color-interpolation-filters="linearRGB"` (rather than being incorrectly interpolated in linear light and converted back near 188).

Go execution and independent-renderer comparison remain pending. Next: L128 covers all channel selectors, partially transparent map pixels, and public-render sampling behavior.


### L128 — channel-selector and partial-alpha matrix (2026-12-16)

Added `filter_displacement_map_channel_matrix_test.go` covering R/G/B/A as the selected displacement channel and a partially transparent map pixel whose stored premultiplied red channel must be unpremultiplied before calculating displacement. Fixtures keep source rows identical and choose a neutral orthogonal map channel to isolate the selected axis. Go execution and independent-renderer comparison remain pending.

Next: L129 adds public-`Render` fixtures for non-zero displacement with named source/map results, including a partially transparent map and a channel selector other than R. Then validate displacement sampling with the renderer's full filter primitive subregion and color-space pipeline.


### L129 — public-render partial-alpha displacement map (2026-12-16)

Added `filter_displacement_map_partial_alpha_render_test.go`. A half-opacity red flood is used as the named displacement map, with R selected for X and A selected for Y. The test expects the map's premultiplied stored red channel to be unpremultiplied before channel selection: straight red 255 produces +1px horizontal displacement while alpha 128 remains neutral vertically. The public `Render` assertion checks that the left output pixel samples the green source pixel. Go execution and independent-renderer comparison remain pending.

Next: L130 validates the full non-zero displacement matrix end-to-end for positive/negative offsets, edge sampling, and explicit `in`/`in2` named results; then inspect adjacent filter primitives for similar input-color-space conversion mistakes.


### L130 — signed offsets with named inputs (2026-12-16)

Added `filter_displacement_map_named_inputs_render_test.go` with public-`Render` cases for positive and negative X displacement. The source is first assigned a named result via `feOffset`; a separate named `feFlood` result supplies the displacement map; `feDisplacementMap` explicitly references both `in` and `in2`. The center pixel must sample the right-hand blue stripe for positive displacement and the left-hand red stripe for negative displacement. Go execution and independent-renderer comparison remain pending.

Next: L131 review `feDisplacementMap` map sampling outside the map's own subregion, zero-alpha samples, and non-zero Y displacement; ensure the filter's transparent-outside-input behavior matches the SVG primitive input model.


### L131 — vertical alpha-channel displacement (2026-12-16)

Added `filter_displacement_map_vertical_alpha_render_test.go`. A named opaque blue map uses R=128 as the neutral X selector and A=255 as the positive Y selector at scale=2. The public `Render` assertion verifies that the center pixel samples the green source row below it. This complements the direct channel-matrix tests with an end-to-end Y-axis case. Map-subregion edge semantics remain a separate follow-up; Go execution and independent-renderer comparison are pending.

Next: L132 isolates map-subregion clipping from map-image bounds. Cover pixels outside a primitive's declared subregion, verify transparent map samples use zero channel values (including alpha), and compare the resulting displacement against the full filter input region.


### L132 — displacement-map primitive subregion samples (2026-12-16)

Added `filter_displacement_map_map_subregion_render_test.go`. The `feFlood` map result is deliberately restricted to a one-column primitive subregion while the displacement primitive spans the full three-column area. Public-render assertions cover an in-region opaque map sample, transparent map samples outside the map subregion (whose selected zero-valued channels still produce the specified negative half-scale displacement), and source sampling beyond the source bounds. The fixture keeps source colors constant vertically so the transparent map's Y-channel offset cannot obscure the X-axis assertions. Go execution and independent-renderer comparison remain pending.

Next: L133 adds the complementary cases for an explicit displacement primitive subregion smaller than its inputs, both axes non-neutral, and a fully transparent map pixel with zero alpha. Audit the normative wording for transparent map channels and ensure no implementation shortcut treats transparency as a neutral 0.5 channel.


### L133 — displacement primitive region and transparent map pixels (2026-12-16)

Added `filter_displacement_map_primitive_region_render_test.go` with two public-render regressions. The first restricts the displacement primitive's own subregion to one pixel while its source and map cover the full filter region; it verifies that the in-region output uses a simultaneous positive X/Y displacement and that pixels outside the primitive subregion are transparent. The second uses a fully transparent map pixel and selects R for X and A for Y; both channels must be zero, producing the negative one-pixel diagonal sample rather than a neutral offset. These fixtures exercise the renderer's premultiplied RGBA representation: a zero-alpha pixel cannot carry observable non-zero premultiplied color channels. Go execution and independent-renderer comparison remain pending.

Next: L134 audit displacement interpolation at fractional offsets, including half-pixel diagonal sampling, alpha edges, and map/source bounds that do not share the same origin. Compare exact pixel rounding and transparent-edge behavior against the normative Filter Effects algorithm.


### L134 — fractional displacement interpolation and transparent edges (2026-12-16)

Added `filter_displacement_map_fractional_render_test.go` with public-render cases using a map channel value of 191 and scale=2 (approximately +0.5px X displacement). The interior case expects bilinear blending of adjacent green and blue source pixels; the edge case expects the final blue pixel to blend with transparent space, reducing both premultiplied blue and alpha to approximately one half. These tests lock down fractional sampling and transparent-edge interpolation. Go execution and independent-renderer comparison remain pending.

Next: L135 examines non-zero image bounds/origins and mismatched source/map extents, including translated filter inputs and clipping at each input's independent bounds. Also review numerical tolerances and color-space effects for interpolation.


### L135 — displacement inputs with distinct bounds and origins (2026-12-16)

Added `filter_displacement_map_bounds_test.go` with helper-level regressions using non-zero image origins and independently sized source/map rectangles. The cases verify that map lookup uses the destination's absolute coordinate, source sampling uses the displaced absolute coordinate, and samples outside either input's bounds are transparent. A second case offsets the source origin and checks the exact red/green/blue samples across the translated region. The fixtures duplicate source rows so the deliberately near-neutral G=128 channel does not introduce irrelevant vertical interpolation into the horizontal-coordinate assertions. No production change was needed: the current implementation already respects each image's own Bounds and PixOffset. Go execution and independent-renderer comparison remain pending.

Next: L136 adds fractional diagonal displacement coverage and checks interpolation rounding at combined X/Y offsets, including all four source neighbors and transparent corners. Then reassess whether channel rounding and premultiplied-alpha interpolation match the Filter Effects requirements.


### L136 — fractional diagonal displacement and four-neighbor interpolation (2026-12-16)

Added `filter_displacement_map_diagonal_sampling_test.go` with two helper-level regressions. The first selects R/G=255 with scale=1 to create (+0.5,+0.5) displacement and verifies equal bilinear contributions from all four neighboring source pixels, including channel rounding of 127.5 to 128. The second places the sample at the lower-right corner of a source image so only one of the four neighbors is in bounds; it verifies that the other three transparent neighbors reduce both premultiplied red and alpha to one quarter (64). This locks down combined-axis interpolation, rounding, and transparent-corner behavior. Go execution and independent-renderer comparison remain pending.

Next: L137 audits displacement channel extraction precision for partially transparent map pixels and the rounding introduced by Go's 8-bit premultiplied RGBA storage. Add focused tests for low alpha, saturated channels, and channel values near half-step rounding boundaries before deciding whether higher-precision intermediates are needed.


### L137 — displacement channel unpremultiplication precision (2026-12-16)

Added `filter_displacement_map_channel_precision_test.go` for low-alpha premultiplied channel values, saturated channels, zero channels, and preservation of the A selector. The audit found an avoidable early-quantization step: unpremultiplied RGB values were rounded back to uint8 before computing displacement. Updated `displacementMapRGBA` to retain recovered RGB channel values as float64 through displacement-vector calculation, while keeping alpha unchanged for the A selector. A premultiplied channel value of 1 with alpha 2 now remains exactly 127.5 in the intermediate calculation instead of rounding to 128 and introducing a small directional bias. Tests and independent-renderer comparison have not been executed; verify the new precision behavior against the normative interpolation/color model.

Next: L138 examines whether map-image interpolation and filter color-interpolation processing preserve the required precision before channel selection. Cover semi-transparent color values across linearRGB and sRGB paths, then audit the source sampling interpolation color space and alpha handling.


### L138 — displacement-map color-space and alpha precision (2026-12-16)

Extended `filter_displacement_map_channel_precision_test.go` with a focused color-interpolation matrix. The new regression contrasts an sRGB map channel at 128/255 (near-neutral displacement) with the same encoded channel converted to linearRGB (approximately 0.216, producing a measurable negative displacement). It repeats the linearRGB case at opaque and half alpha to verify that map RGB channels are unpremultiplied for channel selection and that alpha does not attenuate the selected RGB displacement value. This specifically exercises the conversion boundary between `convertFilterSurfaceColorSpace` and `displacementMapRGBA`; it does not claim full primitive conformance.

Status: regression authored and committed directly to `main`; Go execution and independent-renderer comparison remain pending. The expected linearRGB sample is an opaque red/green bilinear blend near (145,110), while the sRGB sample remains the near-neutral green pixel. Next: inspect and test the displaced source sampling color-space contract and output re-encoding, especially fractional offsets in linearRGB, then continue auditing adjacent sampling primitives for premature 8-bit quantization.


### L139 — displacement source color-space preservation (2026-12-16)

Added `filter_displacement_map_source_color_space_test.go` with a helper-level regression for the Filter Effects color-space boundary. The test creates equivalent approximately half-pixel displacement vectors from sRGB and linearRGB map inputs, then samples an opaque red/blue source edge. Both paths must return the same near-even sRGB red/blue midpoint. This guards the normative rule that `color-interpolation-filters` applies to `in2`, not `in`: the displacement source remains premultiplied and in its existing color space while the sampling interpolant operates on that source. The test is authored and committed; Go execution and independent-renderer comparison remain pending.

Next: audit the precision and alpha behavior of the bilinear interpolant itself, including exact pixel-center coordinates, fractional values adjacent to 0/1, non-zero source origins, and transparent out-of-bounds neighbors. Keep the source color-space rule explicit and avoid converting `in1` as part of this primitive.


### L140 — bilinear sample centers and transparent edge precision (2026-12-16)

Added `filter_bilinear_sampling_precision_test.go`. The tests exercise exact pixel-center sampling and the immediately adjacent representable float64 coordinates on both sides of a pixel center at a negative, non-zero source origin. They also verify a half-pixel sample just outside a positive source origin, where the in-bounds opaque edge pixel contributes exactly half premultiplied red and half alpha while the out-of-bounds neighbor contributes transparent black. These regressions protect coordinate flooring, subpixel precision, independent source bounds, and premultiplied transparent-edge interpolation. No production change was indicated by this audit. Test execution and independent-renderer comparison remain pending.

Next: broaden the sampling audit to non-unit pixel strides/rectangular bounds, source images with transparent colored texels, and extreme but finite displacement coordinates. Confirm the implementation remains bounded and does not overflow coordinate conversion or PixOffset calculations.


### L141 — bilinear sampling non-finite and extreme coordinate guards (2026-12-16)

Added `filter_bilinear_sampling_bounds_test.go` with NaN, positive/negative infinity, and extreme finite coordinate cases. Each case starts with a non-transparent destination pixel and verifies that the sampler clears it to transparent black without attempting unsafe float-to-int conversion or out-of-bounds pixel access. This protects the defensive boundary around `sampleFilterBilinear`; it does not relax SVG input validation or alter normal interpolation semantics. Test execution and independent-renderer comparison remain pending.

Next: inspect the complete displacement pipeline for scale-to-coordinate overflow and allocation limits, then add public-render regressions for the supported maximum displacement and just-outside-limit rejection.


### L142 — feDisplacementMap scale limits and selector defaults (2026-12-16)

Added `filter_displacement_map_scale_validation_test.go`. The tests cover the positive and negative viewport-derived scale boundary, just-outside-limit rejection, non-finite values, the default zero scale, default A/A channel selectors, and invalid selector rejection on both axes. The viewport fixture makes the accepted limit explicit (four times the larger filter-surface dimension). This protects the parser's resource bound and SVG attribute defaults. Test execution and independent-renderer comparison remain pending.

Next: add public-render checks that distinguish parser acceptance from actual displacement behavior at the maximum supported scale, and verify negative scale reverses both selected displacement vectors. Then continue the Filter Effects audit beyond `feDisplacementMap`.


### L143 — displacement scale direction and viewport-edge behavior (2026-12-16)

Added `filter_displacement_map_scale_render_test.go`. It verifies that changing scale from positive to negative reverses the selected X displacement, and that the maximum viewport-derived scale (12 for a 3×2 surface under the current implementation limit) produces transparent samples when all displaced coordinates lie outside the source. The direction fixture uses repeated rows so the 8-bit approximation of a neutral G channel cannot introduce a vertical color difference. Test execution and independent-renderer comparison remain pending.

Next: complete the displacement-map boundary review, including zero scale, map/source bounds mismatch, and transparent map inputs, then move to Gaussian blur's standard-deviation parsing and edge-kernel behavior.


### L144 — displacement map zero-scale, transparent input, and independent bounds (2026-12-16)

Extended `filter_displacement_map_bounds_test.go` with three regressions: zero scale preserves every source pixel; a smaller `in2` surface is transparent outside its own bounds and therefore selects zero-valued channels there; and a fully transparent map pixel uses zero unpremultiplied RGB/alpha channel values for displacement calculation. The fixtures use repeated rows where needed to isolate the X-axis behavior from 8-bit neutral-channel quantization. Together with L139–L143, this closes the planned displacement-map sampling/scale audit at the helper and parser boundaries. The work remains test-authored only: execution and independent-renderer comparison are pending.

Next phase L145: begin a focused `feGaussianBlur` conformance pass. First inventory `stdDeviation` grammar/defaults, negative and non-finite handling, independent X/Y values, zero-axis behavior, and maximum radius limits. Then cover Gaussian kernel normalization, clipping at filter/image edges, premultiplied alpha, color-interpolation-filters, and non-zero image origins. Do not assume the current implementation's resource caps are normative SVG limits; document deliberate implementation constraints separately.


### L145 — feGaussianBlur deviation grammar and kernel invariants (2026-12-16)

Added `filter_gaussian_blur_conformance_test.go` for empty/default deviation, one- and two-axis values, comma/whitespace separators, signed exponent syntax, negative values, malformed pairs, trailing tokens, and non-finite input. The same file checks that generated Gaussian kernels have positive odd lengths, finite nonnegative weights, symmetry, unit normalization, and the identity kernel at zero deviation. Added `filter_gaussian_blur_sampling_test.go` for zero-deviation identity on non-zero bounds and premultiplied-alpha preservation during convolution, including a sample outside kernel support. Tests are authored and committed; execution and independent-renderer comparison remain pending.

Next: L146 audits `color-interpolation-filters` for Gaussian blur and whether horizontal/vertical intermediate quantization causes avoidable 8-bit loss. Add sRGB/linearRGB fixtures, transparent colored edges, and two-axis convolution comparisons before making any production change.


### L146 — Gaussian blur color-interpolation-filters (2026-12-16)

Added `filter_gaussian_blur_color_space_test.go`. It blurs a hard black/white edge in encoded sRGB and in linear-light RGB (using the same premultiplied surface conversion path as the filter pipeline), then verifies the linearRGB midpoint is brighter while preserving neutral channels and full opacity. This establishes a focused regression for the color-space distinction used by `feGaussianBlur`. The implementation already converts the input surface to linearRGB before convolution and converts the output back afterward; no production change was justified by this audit. Test execution and independent-browser rendering comparison remain pending.

Next: L147 will examine two-axis convolution and intermediate 8-bit quantization, including whether the separable horizontal pass loses precision before the vertical pass. Then exercise transparent colored pixels and filter-region clipping through public SVG rendering.


### L147 — anisotropic two-axis Gaussian convolution precision (2026-12-16)

Added `filter_gaussian_blur_2d_precision_test.go` for an impulse response with different horizontal and vertical standard deviations on a non-zero-origin surface. It compares every output pixel against the separable product of the normalized X/Y kernels, allowing at most one 8-bit level for the intermediate quantization inherent in the current byte-backed temporary surface. It also checks neutral RGB and premultiplied channel/alpha equality for the opaque white impulse. No production change is made until test execution and a reference-render comparison can distinguish implementation defects from expected quantization. Both remain pending.

Next: L148 adds semi-transparent edge and transparent-sample coverage; L149 exercises filter primitive subregion clipping through public SVG rendering and checks that blur does not paint outside the primitive region.


### L148 — transparent and semi-transparent Gaussian blur edges (2026-12-16)

Added `filter_gaussian_blur_transparent_edge_test.go`. The first regression blurs a semi-transparent red impulse on a non-zero-origin surface and verifies that transparent neighboring pixels do not introduce green/blue fringes, and that every output remains premultiplied (`RGB <= alpha`). The second is a defensive storage-invariant case: nonzero RGB bytes beneath zero alpha must not leak into the result. This malformed-storage fixture is explicitly an implementation-hardening test, not a claim that invalid straight-alpha storage is a conforming SVG surface. Execution and browser comparison remain pending.

### L149 — Gaussian blur primitive subregion clipping (2026-12-16)

Added `filter_gaussian_blur_primitive_region_render_test.go`. It renders a full red source through a Gaussian blur whose primitive subregion is exactly one pixel, then verifies only that output pixel survives and all pixels outside the primitive region remain transparent. This exercises the public SVG `Render` path rather than only the internal convolution helper. Test execution and independent renderer comparison remain pending.

Next: L150 adds public-render coverage for filter region versus primitive region interactions, fractional and negative subregion coordinates, and edge pixels; L151 audits standard-deviation/resource-limit behavior and documents implementation caps separately from normative SVG requirements.


### L150 — fractional, negative, and viewport-clipped blur primitive regions (2026-12-16)

Added `filter_gaussian_blur_fractional_region_render_test.go`. The public-render fixture uses a primitive rectangle at `[-1.5, 1.75) × [1.25, 3.75)` in a 6×6 viewport. It asserts the expected floor/ceil rasterization and viewport clipping, with no pixels outside the clipped region. This complements L149's one-pixel integral subregion test. Runtime execution and independent-renderer comparison remain pending.

### L151 — Gaussian blur deviation resource boundary (2026-12-16)

Added `filter_gaussian_blur_deviation_limit_test.go` to exercise the public `Render` boundary: deviation 64 is the current accepted implementation limit, while 64.0001, 65, and a very large finite value must fail with the explicit blur-deviation limit error. This is an implementation resource-safety cap, not an SVG normative maximum. The implementation currently checks each axis independently against 64 before allocating blur surfaces. Runtime execution remains pending.

L148–L151 coverage is now authored. Next L152 consolidates the Gaussian Blur conformance matrix, separating normative behavior, implementation hardening, resource caps, and remaining unverified behavior. After the matrix, proceed to the next SVG filter primitive with the largest uncovered normative surface.


### L152 — Gaussian Blur conformance matrix and next-phase selection (2026-12-16)

The Gaussian Blur workstream now has authored coverage across the following dimensions. “Authored” means a fixture exists; it does not imply the test has been executed or compared with a reference renderer.

| Dimension | Current coverage | Status / qualification |
|---|---|---|
| `stdDeviation` syntax and defaults | empty, one/two values, comma/space separators, exponent, malformed and negative values | Authored |
| Kernel properties | finite nonnegative weights, symmetry, normalization, zero-sigma identity | Authored |
| Sampling | one-axis and anisotropic two-axis impulse responses, non-zero origins, support edges | Authored; two-axis assertion formatting repaired |
| Alpha | premultiplied channels, semi-transparent impulse, transparent-color fringe prevention | Authored; malformed zero-alpha/nonzero-RGB storage is hardening only |
| Color interpolation | sRGB versus linearRGB blur output | Authored |
| Primitive subregion | one-pixel region, fractional/negative bounds, viewport clipping | Authored through public `Render` |
| Resource guard | per-axis deviation 64 accepted, values above 64 rejected | Authored; 64 is an implementation cap, not a normative SVG limit |
| Filter-region interaction | dedicated Gaussian-specific combination matrix | Gap remains |
| Independent implementation comparison | browser/reference-renderer pixel comparison | Not performed |
| Execution | Go test suite | Not run in this work session |

This matrix is a coverage inventory, not a claim of 100% SVG conformance. The next Gaussian-specific closure should cover the filter-level region intersecting an explicit primitive subregion, including disjoint and partially overlapping cases. Then begin L153 on `feConvolveMatrix` edge-mode, kernel-unit-length, and preserveAlpha interactions, selected because the primitive has a broad standards surface and existing focused tests can be extended rather than duplicating already mature Gaussian coverage.



### L153 — Gaussian filter/primitive region intersection closure (2026-12-16)

Added `filter_gaussian_blur_filter_region_intersection_render_test.go` with public-render cases for a primitive region partially outside the filter-level region and for a completely disjoint primitive region. The fixture verifies that the effective output is the intersection and that a disjoint region contributes no pixels. This closes the previously identified Gaussian-specific filter-region × primitive-region gap at the authored-test level; execution and external renderer comparison remain pending.

### L154 — feConvolveMatrix edgeMode × preserveAlpha interaction matrix (2026-12-16)

Added `filter_convolve_edge_mode_preserve_alpha_matrix_test.go`. It exercises all three supported edge modes (`duplicate`, `wrap`, `none`) with both values of `preserveAlpha`, using non-zero image origins and partially transparent premultiplied input. For each edge mode, the preserved-alpha result must retain the original per-pixel alpha while keeping the same convolved RGB as the ordinary result. This complements the existing separate edge-mode and preserve-alpha tests with their cross-product. Runtime execution remains pending.

Next L155: public SVG rendering combinations for `kernelUnitLength` with each `edgeMode`, including fractional sample spacing and viewport edges. L156: validate `preserveAlpha` parsing and behavior with non-square kernels, explicit targets, and non-default divisors. Continue separating normative SVG behavior from implementation resource caps.


### L155 — fractional kernelUnitLength × edgeMode at viewport boundaries (2026-12-16)

Added `filter_convolve_kernel_unit_length_edge_modes_test.go` and `filter_convolve_kernel_unit_length_viewport_render_test.go`. The sampling-level matrix uses a non-zero, negative image origin and fractional horizontal spacing (1.5 units), checking `duplicate`, `wrap`, and `none` at the right edge. The public SVG rendering fixture verifies fractional spacing at the viewport edge for duplicate versus none. These cases complement the existing integer-spacing and edge-mode tests. Execution and independent renderer comparison remain pending.

### L156 — non-square kernel, explicit target, and non-default divisor

Added `filter_convolve_non_square_target_divisor_test.go`. It covers a 3×2 kernel, explicit asymmetric target coordinates, and divisor 1.5 at both the convolution primitive level and through public SVG `Render`. The selected source sample and resulting channel scaling are asserted. Execution remains pending.

Next L157: audit convolution kernel parsing and resource boundaries together (order dimensions, coefficient count, finite coefficients, divisor, bias, and extreme but finite values), with tests proving invalid inputs fail before expensive allocation. Then L158: expand `preserveAlpha` coverage for non-square kernels, explicit targets, and non-default divisors across partially transparent inputs.


### L157 — feConvolveMatrix parser/resource boundaries (2026-12-16)

Added `filter_convolve_resource_preserve_alpha_matrix_test.go` with parser cases for the maximum 9×9 kernel, a maximum 9×8 rectangular kernel, per-axis order overflow, exact and over-limit coefficient magnitudes, coefficient-count mismatches, very small positive divisors, large finite bias, and numeric underflow. The tests document the implementation's current resource policy (maximum 81 coefficients and coefficient magnitude 16) separately from normative SVG syntax. The current parser accepts finite extreme divisor/bias values; channel conversion is expected to saturate safely. Test execution remains pending.

### L158 — preserveAlpha × non-square kernel × target × divisor

The same test file adds a partially-transparent, non-zero-origin 3×2 convolution case with an explicit off-center target and divisor 2. It asserts that RGB comes from the selected neighboring sample and is divided, while output alpha remains the destination pixel's original alpha. Execution and external renderer comparison remain pending.

Next L159: public-render tests for convolution primitive subregions intersecting filter regions, including non-square kernels and edge modes. L160: audit input/output selection and chaining behavior for consecutive filter primitives before expanding to the next SVG filter primitive family.


### L159 — feConvolveMatrix primitive/filter region intersection (2026-12-16)

Added `filter_convolve_filter_region_intersection_render_test.go`. Public `Render` fixtures use explicit `filterUnits=userSpaceOnUse` and `primitiveUnits=userSpaceOnUse` regions to cover a partially overlapping primitive region and a fully disjoint primitive region. The identity convolution isolates clipping semantics from kernel math. Assertions check non-transparent pixels only inside the effective intersection and transparency outside it. Execution and cross-renderer comparison remain pending.

### L160 — feConvolveMatrix named-result chaining (2026-12-16)

Added `filter_convolve_named_result_chain_render_test.go`. A convolution result is named, an intervening `feFlood` changes the current result, and a later convolution explicitly reads the earlier named result. The rendered center pixel must remain red, proving the named convolution surface is reused rather than the intervening blue flood. Execution remains pending.

Next L161: audit SVG Filter Effects primitive input defaults and named-result behavior across every supported single-input primitive, with special attention to `in`, `in2`, omitted inputs, result redefinition, and empty subregions. Then prioritize remaining SVG filter primitives and document unsupported features separately from implemented behavior.


### L161 — repeated filter result names and closest-preceding lookup (2026-12-16)

Added `filter_result_redefinition_render_test.go` using public `Render`. The fixture defines `result="shared"` twice, with an earlier copy retained as `result="earlier"`; a final arithmetic composite combines the latest `shared` output with the retained earlier alias. The expected opaque cyan pixel verifies that repeated result names are legal and resolve to the closest preceding primitive, without invalidating separately named earlier outputs.

Normative basis: Filter Effects Module Level 1, filter primitive `result` attribute. The existing execution loop updates the result-name map as primitives complete, which is consistent with closest-preceding lookup; no production change was warranted by this audit. Status: Implemented — unverified. Go execution and independent renderer comparison have not been performed.

Next L162: cover irrelevant `in2` on single-input primitives, omitted `in` behavior, and unresolved/forward references across representative primitive families. L163: add public-render coverage for explicitly named empty result subregions and downstream clipping.


### L161 audit correction — duplicate result-name behavior already covered

Repository-history review found that L89 already includes an end-to-end regression for repeated `result` names resolving to the closest preceding definition. The redundant test drafted during L161 was removed; it is not part of the conformance evidence. No additional implementation change is claimed for this already-covered behavior.

### L162 — single-input primitive ignores irrelevant in2 during region resolution (2026-12-16)

Added `filter_primitive_input_region_in2_test.go`. A single-input `feOffset` with a narrow named `in` and irrelevant `in2="SourceGraphic"` must retain only the named input region. A `feBlend` control confirms the two real input slots still produce a union. Source inspection found the existing resolver already follows this distinction, so the change is regression-only. Status: Implemented — unverified; Go execution and independent-renderer comparison remain pending.

Next L163: verify through public `Render` that a defined empty named result remains empty when consumed by a single-input primitive, even if an irrelevant `in2` names a non-empty source.


### L163 — empty named result with irrelevant in2 through public rendering (2026-12-16)

Added `filter_single_input_empty_region_in2_render_test.go`. A zero-width named `feFlood` result is followed by a distinct non-empty current result, then consumed by single-input `feOffset` with irrelevant `in2="SourceGraphic"`. Public-render assertions require the entire output to remain transparent. This verifies that a defined empty named input is not confused with a missing result and that an unused secondary input cannot widen the primitive's default region.

Status: Implemented — unverified. Go execution and independent renderer comparison remain outstanding.

Next L164: compare omitted, unresolved, and forward-reference `in` values across representative single-input primitives, checking pixel fallback and region fallback consistency.


### L164 — single-input omitted/unresolved/forward input equivalence (2026-12-16)

Added `filter_single_input_missing_forward_reference_render_test.go`. Public-render metamorphic cases compare omitted `in`, an unresolved result name, and a forward reference for `feOffset`. The output is saved before a later primitive defines the forward-referenced name; the final primitive consumes the saved output. Pixel buffers must match, verifying that missing and forward references use the preceding primitive result at the point of use.

Status: Implemented — unverified. Go tests and independent renderer comparison remain pending.

Next L165: complete the single-input fallback audit across supported primitive families and identify the next normative gap from the source dispatch and conformance inventory.


### L165 — single-input primitive region classification matrix (2026-12-16)

Audited supported filter dispatch against `filterPrimitiveInputRegion`. Added `filter_single_input_primitive_region_matrix_test.go` covering nine single-input primitive families: Gaussian blur, color matrix, component transfer, convolution, morphology, offset, drop shadow, diffuse lighting, and specular lighting. For every family, tests assert that an irrelevant `in2="SourceGraphic"` cannot widen a supplied narrow named input region, and that omitted `in` defaults to CURRENT.

The existing `feBlend` dual-input union control remains in place. No production change was justified by source inspection. Status: Implemented — unverified; Go tests and independent renderer comparison remain pending.

Next L166: matrix-test input-independent and dual-input primitive region behavior, including omitted and explicit input combinations, before proceeding to the next uncovered Filter Effects normative contract.


### L166 — input-independent and dual-input filter region matrix (2026-12-16)

Added `filter_primitive_region_family_matrix_test.go`. Input-independent `feFlood`, `feImage`, `feTurbulence`, and `feTile` are checked to use the filter region regardless of stray `in`/`in2` attributes. Dual-input `feBlend`, `feComposite`, and `feDisplacementMap` are tested with both inputs explicit, either input omitted, and both omitted. The expected default is the union of the effective input regions, with omitted slots resolving to CURRENT.

No production change was warranted by source inspection. Status: Implemented — unverified; Go execution and independent renderer comparison remain pending.

Next L167: audit `feMerge` region aggregation for child-node input defaults, empty named results, and unresolved/forward references, with descriptive or inert children excluded from input aggregation.


### L167 — feMerge child-input region aggregation matrix (2026-12-16)

Added `filter_merge_input_region_matrix_test.go`. The helper-level matrix verifies that `feMerge` derives its default region exclusively from `feMergeNode` inputs. It covers named-input unions, omitted node input, unresolved/forward references, defined empty named results, and empty-plus-nonempty unions. A descriptive `title` child between merge nodes is ignored for region aggregation.

Status: Implemented — unverified. Go execution and independent renderer comparison remain pending.

Next L168: add public-`Render` coverage that validates merge-node subregion aggregation and empty named results through actual compositing, then continue the primitive-by-primitive Filter Effects conformance audit.


### L168 — public-render feMerge empty-node region oracle (2026-12-16)

Added `filter_merge_empty_named_node_region_render_test.go`. The test creates an empty named flood result and a separate non-empty blue result, then merges both by name. Public-render assertions require transparent pixels outside the non-empty node bounds and opaque blue pixels inside. This verifies empty named-result handling and merge-node union/compositing end-to-end.

Status: Implemented — unverified. Go execution and independent renderer comparison remain outstanding.

Next L169: audit explicit primitive subregion defaults and output bounds for blur, convolution, morphology, and displacement-map primitives, then add targeted boundary tests for any uncovered extension/clipping semantics.


### L169 — explicit primitive subregion overrides and zero-width disablement (2026-12-16)

Normative basis: Filter Effects Module Level 1 §9.4. The filter region clips primitive inputs; the primitive subregion clips primitive results. Omitted x/y/width/height components default from the union of referenced input subregions, with special behavior for standard inputs, no-input primitives, and feTile. Zero or negative width/height disables the primitive.

Added `filter_primitive_subregion_override_render_test.go` with public-render coverage for partial x/width overrides (omitted y/height retain defaults) and zero-width disablement. No production change was made because source inspection showed the existing region resolver already implements these rules.

Status: Implemented — unverified; Go execution and independent browser comparison remain pending.

Next L170: add a Gaussian-blur fixture proving natural blur spread is clipped by an explicit primitive subregion, then continue with convolution and morphology boundary semantics.


### L170 — Gaussian blur spread clipped by primitive subregion (2026-12-16)

Added `filter_gaussian_blur_primitive_subregion_render_test.go`. The fixture blurs a narrow SourceGraphic stripe with nonzero standard deviation while constraining the primitive subregion to a two-pixel strip. It asserts that blur contributes inside the strip but no output escapes the primitive subregion.

Status: Implemented — unverified; Go execution and independent browser comparison remain pending.

Next L171: test feConvolveMatrix edge sampling and target offsets at the filter/primitive region boundary for edgeMode none, duplicate, and wrap.


### L171 — feConvolveMatrix edge modes and target-cell semantics (2026-12-16)

Added `filter_convolve_matrix_edge_mode_test.go`. Helper-level cases verify left-edge sampling for `edgeMode=none` (zero outside samples), `duplicate` (clamped edge samples), and `wrap` (opposite-edge samples). A separate case verifies a non-central `targetX` selects the specified kernel origin.

Source review found the current sampler implements these edge modes and target positioning. No production change was justified. Public primitive-result clipping remains covered by L169/L170 region tests; a combined convolution/filter-boundary render fixture is planned next.

Status: Implemented — unverified; Go tests and independent renderer comparison remain pending.

Next L172: combine convolution edge sampling with explicit primitive-subregion clipping through public `Render`, then audit morphology boundary behavior.


### L172 — feConvolveMatrix result clipping (2026-12-16)

Added `filter_convolve_matrix_primitive_subregion_render_test.go`. A public-`Render` fixture applies a two-cell convolution and restricts its primitive subregion to a narrow strip. It checks visible output inside and transparency outside the primitive subregion.

Status: Implemented — unverified; Go execution and browser comparison pending.

### L173–L174 — feMorphology finite-surface edge behavior (2026-12-16)

Added `filter_morphology_edge_behavior_test.go`. Horizontal and vertical cases verify component-wise dilation using available edge samples and erosion to transparent black when the neighborhood extends beyond the finite input surface. The test checks edge and interior pixels on an opaque RGBA source.

The current implementation is explicitly finite-surface based; infinite-extent constant inputs and periodic feTile inputs remain separate conformance cases.

Status: Implemented — unverified; Go execution and browser comparison pending.

Next L175: verify feDisplacementMap samples outside the source surface as transparent and defines behavior when the displacement map is outside its own surface; then cover fractional offsets and low-alpha unpremultiplication.


### L175 — feDisplacementMap source and map boundary sampling (2026-12-16)

Added `filter_displacement_map_boundary_test.go`. Cases verify that displaced source coordinates outside the source surface yield transparent output and that pixels outside the displacement-map surface use transparent-black channel values before computing the displacement.

Source audit confirms map bounds checks, zero-initialized missing map channels, and bilinear source sampling that clears output for out-of-range coordinates. No production change was made.

Status: Implemented — unverified; Go execution and independent browser comparison pending.

Next L176: cover fractional displacement interpolation and low-alpha map channel unpremultiplication, followed by combined filter-region/primitive-subregion tests.


### L176 — feDisplacementMap fractional sampling and low-alpha channels (2026-12-16)

Added `filter_displacement_map_interpolation_test.go`. It checks a fractional horizontal displacement produces a bilinear blend and verifies low-alpha premultiplied map channels are unpremultiplied before channel-selector math, preserving a neutral displacement.

Source audit found the existing helper already uses floating-point sample coordinates and unpremultiplies RGB channels; no production change was made.

Status: Implemented — unverified; Go execution and independent browser comparison pending.

Next L177: combine displacement-map input boundaries with explicit primitive output clipping through public Render, then extend morphology coverage for SourceAlpha and infinite-extent/periodic inputs where supported.


### L177 — feDisplacementMap primitive-result clipping (2026-12-16)

Added `filter_displacement_map_primitive_subregion_render_test.go`. A public-`Render` fixture verifies displacement output remains within an explicit primitive subregion.

Status: Implemented — unverified; Go execution and browser comparison pending.

### L178 — feMorphology SourceAlpha audit (2026-12-16)

Audited and reused existing `filter_morphology_source_alpha_test.go`. The public-`Render` test checks dilation of SourceAlpha expands alpha coverage while keeping RGB black, preventing painted source color from leaking into the alpha-only input.

Status: Existing regression coverage confirmed by source inspection; test execution and browser comparison pending.

### L179 — feTile periodic input-region behavior (2026-12-16)

Extended `filter_tile_input_region_test.go` with pixel-level tests for repeating a selected non-origin input region and clearing output for an empty input region. Sentinel pixels outside the selected tile region detect accidental inclusion of unrelated source pixels.

Status: Implemented — unverified; Go execution and browser comparison pending.

Next L180: add multi-primitive named-result region propagation tests with different subregions, then perform a focused filter conformance gap inventory.


### L180 — multi-primitive named-result region propagation (2026-12-16)

Added `filter_named_result_distinct_subregions_render_test.go`. Two `feFlood` primitives produce named results in disjoint explicit subregions; `feMerge` consumes both. The public-`Render` test checks the two colored regions independently and asserts transparency in the gap and outside the merged results.

Status: Implemented — unverified; Go execution and independent browser comparison pending.

Next L181: inventory Filter Effects conformance by primitive and normative dimension (syntax, input/result resolution, subregions, color space, error handling, and rendered behavior) and prioritize actual gaps.


### L181 — Filter Effects conformance gap inventory (2026-12-16)

Created [FILTER_EFFECTS_GAP_MATRIX.md](FILTER_EFFECTS_GAP_MATRIX.md). The inventory classifies each implemented filter primitive and lighting child by known authored coverage, open normative dimensions, and verification status. It separately tracks cross-cutting input/result resolution, region intersections, color interpolation, SVG 1.1 background inputs, invalid-input handling, and resource safety.

No global coverage percentage is claimed. A defensible denominator and profile, executed Go tests, and independent renderer comparisons remain outstanding.

Next L182: audit color-interpolation-filters per primitive and per input/output surface, then add missing tests based on that matrix.


### L182 — color-interpolation-filters applicability audit: feOffset (2026-12-16)

Filter Effects Module Level 1 §10 explicitly excludes feOffset, feImage, feTile, and feFlood from color-interpolation-filters effects. Source audit found feOffset incorrectly converted fractional-offset inputs to linearRGB before resampling. Removed that conversion; fractional geometric sampling now operates directly on the input channels. Added `filter_offset_ignores_color_interpolation_test.go` to compare public-`Render` output for fractional offsets under sRGB and linearRGB.

Status: Source correction and regression test committed; Go execution and independent renderer comparison pending. The remaining L183 work is the per-primitive applicability matrix, especially feDisplacementMap's in2-only rule and per-input treatment for multi-input primitives.

Next L183: document and test the applicability matrix for color-sensitive operations and all inputs.


### L183 — per-primitive color-interpolation-filters applicability matrix (2026-12-16)

Created [FILTER_COLOR_SPACE_MATRIX.md](FILTER_COLOR_SPACE_MATRIX.md). The matrix records each primitive's selected-space operations, input-specific behavior, output conversion, and known tests. It explicitly separates feDisplacementMap's in2-only conversion rule from its unconverted primary image and records feOffset/feImage/feTile/feFlood as no-effect exceptions.

Status: Source audit documented; focused pixel acceptance remains incomplete and all newly authored tests are still unexecuted. Next L184: public-render regressions for displacement-map in2-only conversion and feMerge input conversion, followed by lighting/drop-shadow color-space audit.


### L184 — feDisplacementMap in2-only color-space regression (2026-12-16)

Added `filter_displacement_map_color_space_test.go`: public Render compares displacement from a mid-gray named feFlood map under sRGB and linearRGB. Source audit confirms only in2 is converted and the primary source remains unchanged.

Status: Authored; execution and independent renderer comparison pending.

### L185 — feMerge per-input color-space regression (2026-12-16)

Added `filter_merge_color_space_inputs_test.go`: public Render compares ordered merging of two overlapping translucent named results under sRGB and linearRGB, covering conversion of each feMergeNode input.

Status: Authored; execution and independent renderer comparison pending.

### L186 — feDropShadow source/shadow color-space regression (2026-12-16)

Added `filter_drop_shadow_color_space_test.go`: public Render compares translucent shadow compositing under sRGB and linearRGB. Source inspection confirms separate source/shadow conversion around compositing.

Status: Authored; execution and independent renderer comparison pending.

Next L187: deterministic feDiffuseLighting and feSpecularLighting color-space pixel oracles. L188: verify no-effect exceptions feOffset, feImage, feTile, and feFlood and refresh the color-space matrix.


### L187 — lighting color-space pixel coverage (2026-12-16)

Strengthened `filter_lighting_color_interpolation_pipeline_test.go` for both lighting primitives with non-gray `#804020` lighting-color fixtures. Assertions cover channel ordering plus diffuse opacity and specular alpha/premultiplication semantics. Source audit confirms height normals use alpha-derived height and geometric light data, while lighting-color channels follow the selected interpolation space.

Status: authored, not executed; independent renderer comparison pending.

### L188 — no-effect color-interpolation exceptions (2026-12-16)

Added `filter_color_interpolation_no_effect_exceptions_test.go`: public Render requires byte-identical output under sRGB and linearRGB for feFlood, feImage internal-fragment input, and feTile. L182 covers feOffset.

Status: authored, not executed; independent renderer comparison pending.

Next L189: audit conversion boundaries, in-place conversions, and temporary-surface lifecycle for every implemented primitive. L190: reconcile the matrix with Filter Effects §10 and record measured status only from executed tests and reference-renderer evidence.


### L189 — color-space conversion boundary and scratch-lifecycle audit (2026-12-16)

Reviewed conversion and ownership paths for single-input, multi-input, displacement, merge, drop-shadow, lighting, and normative no-effect primitives. Found and fixed a feMerge resource-lifecycle defect: when linearRGB scratch-surface allocation fails after output allocation, the output release callback is now invoked. The review is static only; allocation-failure paths and color-space pixel tests remain unexecuted.

Next L190: reconcile the primitive matrix against Filter Effects §10 and distinguish authored, executed, and independently compared coverage.


### L190 — Filter Effects §10 matrix reconciliation (2026-12-16)

Reconciled the applicability matrix against the current Filter Effects Module Level 1 §10 and primitive rules. Removed stale work items for regressions authored in L184–L188. The matrix now explicitly separates source audit, authored tests, executed tests, and independent renderer verification. No numerical SVG coverage claim is made until the conformance denominator is defined and test evidence is executed.

Next L191: build focused public-Render pixel coverage for feBlend modes, feComposite operators, feColorMatrix types, and feComponentTransfer function boundaries, prioritizing independent expected-pixel oracles.


### L191 — feBlend all-mode public-Render pixel matrix (2026-12-16)

Added `filter_blend_public_render_pixel_matrix_test.go`: public Render exercises all 16 blend modes with named opaque source/backdrop results in sRGB and checks fixed expected RGBA output for each mode. Existing formula-level coverage remains complementary, not a substitute for end-to-end pixel verification.

Status: authored, not executed; independent renderer comparison pending.

Next L192: add fixed public-Render pixel oracles for all feComposite operators and arithmetic coefficient combinations, covering translucent overlap and disjoint input regions.


### L192 — feComposite all-operator public-Render pixel matrix (2026-12-16)

Added `filter_composite_public_render_pixel_matrix_test.go`: public Render checks expected RGBA values for over, in, out, atop, xor, lighter, and arithmetic using overlapping half-transparent named inputs. The arithmetic case exercises all four coefficients with a fixed pixel oracle.

Status: authored, not executed; independent renderer comparison pending.

Next L193: add public-Render pixel oracles for feColorMatrix matrix, saturate, hueRotate, and luminanceToAlpha, including alpha and values-list boundary behavior.



### L193 — feColorMatrix all-type public-Render pixel matrix (2026-12-16)

Added `filter_color_matrix_public_render_pixel_matrix_test.go`. Public-Render fixtures check the normative `matrix`, `saturate`, `hueRotate`, and `luminanceToAlpha` types against fixed sRGB RGBA expectations. The matrix case uses comma/whitespace-separated values; a separate public-Render case verifies that changing alpha re-premultiplies RGB rather than exposing unassociated channels. Existing `filter_color_matrix_number_list_test.go` continues to cover valid SVG number-list forms, malformed separators, non-finite values, and type-specific value counts.

Status: authored and committed; Go execution and independent renderer comparison are pending. No feColorMatrix acceptance claim is promoted to executed or reference-compared.

Next L194: add public-Render expected-pixel coverage for feComponentTransfer identity, table, discrete, linear, and gamma functions, including channel-specific functions, boundary values, and alpha premultiplication. Then reconcile the primitive gap matrix and proceed to the next uncovered Filter Effects contract.



### L194 — feComponentTransfer all-function public-Render pixel matrix (2026-12-16)

Added `filter_component_transfer_public_render_pixel_matrix_test.go`. Public-Render fixtures check identity, table, discrete, linear, and gamma transfer functions against fixed sRGB red-channel values. A separate public-Render case verifies that an alpha transfer re-premultiplies RGB after the alpha channel changes. Existing conformance tests continue to cover table interpolation endpoints, discrete bins, empty/single-entry tables, duplicate channel functions, clamping, and near-transparent inputs.

Status: authored and committed; Go execution and independent renderer comparison are pending. No feComponentTransfer acceptance claim is promoted to executed or reference-compared.

Next L195: audit the cross-product of feColorMatrix and feComponentTransfer with color-interpolation-filters, named-result chaining, transparent/partially transparent inputs, and explicit primitive subregions. Add only discriminating public-Render cases for gaps found in that audit, then refresh the Filter Effects gap matrix.



### L195 — color-matrix/component-transfer named-chain subregion intersection (2026-12-16)

Audited existing cross-primitive coverage before adding another regression. `filter_linear_rgb_color_matrix_chain_test.go` and `filter_linear_rgb_color_matrix_named_chain_test.go` already exercise linearRGB processing and named-result conversion between matrix primitives; `filter_component_transfer_integration_test.go` covers independent channel functions and alpha; `filter_primitive_subregion_override_render_test.go` covers generic explicit primitive clipping. The missing discriminating case was the combined path where a color-matrix result is named, clipped by its own primitive subregion, consumed by feComponentTransfer, and clipped again by a second, overlapping subregion.

Added `filter_color_matrix_component_transfer_subregion_render_test.go`. The two explicit subregions overlap at one pixel only. The fixed public-Render pixel oracle checks the linearRGB color-matrix/component-transfer chain at that intersection and requires transparency everywhere else. This simultaneously checks named-result resolution, intermediate surface clipping, per-primitive selected-space conversion, and final subregion clipping.

Status: authored and committed; Go execution and independent renderer comparison pending. Existing color-space and integration tests remain complementary. No test status is promoted to executed or reference-verified.

Next L196: continue the Filter Effects primitive audit with feConvolveMatrix—complete preserveAlpha, targetX/targetY, divisor/bias, edge handling, and kernelUnitLength pixel oracles. First reconcile existing tests against the normative algorithm and add only missing end-to-end cases. Keep SVG 1.1 legacy background inputs as a separately tracked compatibility profile.



### L196 — feConvolveMatrix two-dimensional edge modes through public Render (2026-12-16)

Audited the existing feConvolveMatrix suite before adding coverage. It already includes parser defaults and scalar/list validation; 1D public-Render target/edge cases; direct RGBA tests for non-zero bounds, 2D wrap on both axes, preserveAlpha, bias/divisor, non-square kernels, and fractional kernelUnitLength; plus public-Render subregion and named-result tests. The remaining integration gap was a public-Render oracle for 2D edge sampling across both axes.

Added `filter_convolve_2d_edge_modes_public_render_test.go`. A 2×2 four-color fixture uses a 2D kernel whose selected tap crosses both input boundaries at the top-left output pixel. Fixed expectations distinguish duplicate (top-left source), wrap (opposite bottom-right source), and none (transparent). This verifies XML parsing, kernel target positioning, edge-mode dispatch, 2D coordinate wrapping, and final Render output together.

Status: authored and committed; Go execution and independent renderer comparison pending. The existing preserveAlpha, divisor/bias, target, and kernelUnitLength tests remain complementary; no full feConvolveMatrix acceptance claim is made.

Next L197: audit feMorphology against SVG 1.1 / Filter Effects semantics—operator defaults, radius grammar and zero radius, fractional radii, alpha/channel behavior, edge extension, and primitive subregion clipping. Add public-Render pixel cases for any uncovered normative boundaries.



### L197 — feMorphology explicit primitive-subregion clipping (2026-12-16)

Audited the current morphology suite: it already covers default erode, independent X/Y radii, 2D Render behavior, transparent gaps, SourceAlpha input, image-edge behavior, RGBA reference comparisons over offset bounds, color-space handling, and scratch-allocation failure. The missing focused integration case was explicit primitive-subregion clipping after a morphology operation expands the source.

Added `filter_morphology_primitive_subregion_render_test.go`. A single red source pixel is dilated with radius 2, while the primitive subregion is explicitly restricted to that original 1×1 location. The public-Render pixel oracle requires the center pixel to remain opaque red and every pixel outside the explicit subregion to remain transparent.

Status: authored and committed; Go execution and independent renderer comparison pending. No feMorphology conformance acceptance claim is made.

Next L198: audit feTurbulence against the normative algorithm—seed normalization, stitchTiles, fractalNoise/turbulence sign behavior, octave accumulation, baseFrequency handling, tile seams, and color-space output. Compare existing deterministic tests against the spec and add missing public-Render pixel oracles.



### L198 — feTurbulence ninth-octave support (2026-12-16)

Normative audit against Filter Effects Level 1 §9.21 found that the implementation rejected `numOctaves > 8` and allocated only eight octave configurations. The specification explicitly notes that user agents may clamp `numOctaves` to 9 for 8-bit-per-channel output. This implementation stores 8-bit RGBA, so the previous hard limit of 8 unnecessarily excluded the documented ninth octave.

Updated `filter.go` to accept up to 9 octaves and expanded the fixed octave configuration array to 9. Added `filter_turbulence_nine_octaves_render_test.go`: parser acceptance for nine octaves, a public-Render comparison proving the ninth octave changes pixels relative to eight octaves, and deterministic repeat rendering.

Status: source and tests authored and committed; Go execution and independent renderer comparison pending. The specification says a UA may clamp at 9; this implementation now supports that documented 8-bit ceiling. This does not imply unbounded octave support or full feTurbulence conformance.

Next L199: audit numeric-domain handling for baseFrequency and seed. The current implementation imposes local upper bounds (baseFrequency 4 and absolute seed 1e9) not stated by the normative attribute definitions. Determine safe, deterministic handling for large finite frequencies and seeds without integer overflow or unbounded work, then add boundary and public-Render regression tests. Keep implementation resource limits explicit and separate from SVG syntax validity.



### L199 — feTurbulence numeric-domain compatibility and overflow guards (2026-12-16)

Normative audit against Filter Effects Level 1 §9.21 found that `baseFrequency` is a number-optional-number with negative values unsupported, but no normative upper limit of 4; `seed` is a number that must be truncated toward zero before PRNG normalization, with no normative absolute limit of 1e9. The previous parser rejected both otherwise finite values due to undocumented local caps.

Updated `filter.go`:
- Removed the arbitrary `baseFrequency <= 4` restriction while continuing to reject negative and non-finite values.
- Added a bounds- and octave-aware safe-coordinate guard before the turbulence lattice lookup, preventing float-to-int overflow without imposing a fixed frequency ceiling independent of the actual primitive region.
- Added `normalizeTurbulenceSeed`, which truncates finite values toward zero and applies the SVG seed normalization before converting to int64; large positive values clamp to the PRNG modulus ceiling and large negative values use the specified modulus remainder safely.
- Kept invalid syntax, NaN, infinity, negative frequencies, and coordinate-overflow cases rejected.

Added `filter_turbulence_numeric_domain_test.go` and `filter_turbulence_numeric_domain_render_test.go` for frequency >4, fractional seed truncation, large positive/negative finite seeds, huge finite seed normalization, safe coordinate overflow rejection, public-Render frequency acceptance, and public-Render equivalence of a large seed to its normalized value.

Status: source and tests committed; Go execution and independent renderer comparison pending. The safe-coordinate guard is an implementation representability boundary, not a claimed SVG syntax restriction.

Next L200: add public-Render coverage for feTurbulence omitted-attribute defaults and stitchTiles on the actual parsed filter primitive subregion. Compare default values (baseFrequency 0, numOctaves 1, seed 0, type turbulence, stitchTiles noStitch) with explicit equivalents and verify non-square, non-origin stitch regions. Then audit SVG 1.1 legacy filter behavior and continue the remaining Filter Effects matrix.



### L200 — feTurbulence defaults and parsed stitchTiles region through public Render (2026-12-16)

Added `filter_turbulence_defaults_stitch_render_test.go`. The first public-Render fixture compares omitted attributes against their normative initial values: baseFrequency=0, numOctaves=1, seed=0, type=turbulence, and stitchTiles=noStitch. The second fixture uses a non-square 17×11 primitive subregion at a non-zero origin, non-integral X/Y frequencies, four octaves, and compares stitch against noStitch. It checks deterministic repeated stitched output and transparent pixels outside the primitive subregion.

Status: authored and committed; Go execution and independent renderer comparison pending. This complements the existing direct algorithm tests for per-axis periods, tile-origin wrapping, octave period doubling, and seam equality with an extra boundary row/column.

Next L201: audit feTurbulence color-channel generation and SVG 1.1 reference algorithm against the Filter Effects algorithm, including channel-specific gradient tables, PRNG initialization/shuffle order, interpolation kernel, octave amplitude, alpha premultiplication, and color-interpolation-filters. Add independent reference vectors and public-Render fixtures where current tests rely only on implementation-derived expected values.



### L201 — independent W3C feTurbulence reference oracle (2026-12-16)

Audited the implementation against Filter Effects Level 1 §9.21's published C reference algorithm. The current production path uses Schrage-form Park–Miller arithmetic; existing tests cover the 10,000th sequence value, deterministic tables, channel-specific gradients, selected fixed vectors, and rendered pixels. However, most table/noise expected values were static vectors without a separately executable oracle in the test suite.

Added `filter_turbulence_w3c_reference_test.go`. It independently implements the reference PRNG using direct int64 multiplication/modulus (safe for the Park–Miller state range), reconstructs the four sequential channel gradient tables and shared shuffled lattice selector, and computes reference Perlin noise using the specification's cubic curve and interpolation. It compares every extended lattice and gradient entry plus multiple coordinates for all four channels across seeds 0, 1, 17, 29, and 2147483646.

No production change was made in this slice: source inspection found the current generator, channel stream order, shuffle direction, Perlin interpolation, and channel lookup structure consistent with the published reference algorithm. This is an audit conclusion, not a claim that all feTurbulence details have been independently verified.

Status: independent reference test committed; Go execution and browser/reference-renderer comparison pending.

Next L202: extend the independent oracle to stitched sampling, including non-zero tile origin, non-integral frequencies after normative nearest-relative adjustment, each octave's evolving wrap values, and the right/bottom lattice-edge copy semantics. Then independently compare channel accumulation and final 8-bit premultiplied output for both turbulence and fractalNoise.



### L202 — independent W3C stitchTiles and octave-wrap oracle (2026-12-16)

Extended `filter_turbulence_w3c_reference_test.go` with a separate implementation of the normative nearest-relative base-frequency adjustment and stitched Perlin lattice lookup. The new test uses a non-zero tile origin, non-square tile dimensions, non-integral X/Y frequencies, four independent channels, and five octave periods. It compares production stitched sampling against the independent reference at multiple points, while evolving width, height, and wrap thresholds according to the W3C recurrence after each octave.

Status: reference test committed; Go execution and browser/reference-renderer comparison pending. This verifies the internal lattice sampling path, but not yet final rendered RGBA pixels or browser rasterization behavior.

Next L203: build an independent full-channel octave accumulator and final 8-bit mapping oracle for both turbulence and fractalNoise. Compare unpremultiplied channel values, alpha generation, premultiplied storage, and sRGB/linearRGB conversion through public Render. Keep reference math separate from production helpers.



### L203 — independent octave accumulation and final RGBA output oracle (2026-12-16)

Added `filter_turbulence_output_reference_test.go`. The test independently accumulates five octave samples for each of the four channels using the W3C reference Perlin implementation, applies absolute-value turbulence or signed fractalNoise mapping, clamps/rounds each channel to 8-bit, and applies the required RGB premultiplication by the independently generated alpha channel. It compares every output pixel from `renderTurbulence` on a non-origin image rectangle for both turbulence types.

This closes a gap between the previous L201/L202 internal-noise oracle (which stopped before octave accumulation and RGBA storage) and the final filter primitive surface. Existing public-Render tests already exercise default linearRGB, explicit sRGB, inheritance, and primitive overrides; they remain integration coverage, while this new test provides exact independent math/output comparison at the turbulence renderer boundary.

Status: test committed; Go execution and independent browser/reference-renderer comparison pending.

Next L204: add public-Render fixed-pixel fixtures for both turbulence and fractalNoise with partial-alpha output in sRGB and linearRGB, deriving expected pixels from the independent reference oracle rather than current implementation output. Audit whether the renderer's filter-surface color-space conversion is applied to feTurbulence's generated color values exactly once, and whether conversion preserves the premultiplied-alpha invariant.



### L204 — feTurbulence linearRGB conversion with partial alpha (2026-12-16)

Added `filter_turbulence_colorspace_reference_test.go`. For both turbulence and fractalNoise, it derives every linearRGB RGBA pixel from the independent W3C oracle, then independently applies the sRGB transfer curve to unassociated RGB and re-premultiplies using the unchanged generated alpha. It compares the production linear-to-sRGB filter-surface conversion pixel by pixel, including partial-alpha samples. Existing public-Render integration tests continue to cover default linearRGB, explicit sRGB, inheritance and primitive overrides.

Status: test committed; Go execution and browser/reference-renderer comparison pending.

Next L205: add independent fixed-output checks through public Render, including filter primitive subregion clipping and output compositing. Investigate any renderer integration mismatch before changing production code; preserve the current conversion path unless a reproducible standards discrepancy is demonstrated.



### L205 — feTurbulence public Render pixel oracle (2026-12-16)

Added `filter_turbulence_public_render_reference_test.go`. It renders both turbulence and fractalNoise through the public `Render` API at a fixed 13×9 viewport, with explicit user-space filter/primitive regions, four octaves, a fixed seed and non-integral X/Y base frequencies. Every output pixel is compared against the independent W3C noise/octave/RGBA oracle. Both sRGB and linearRGB are exercised; the linearRGB expected pixels are independently converted to the renderer's sRGB output representation with premultiplied-alpha handling.

Status: test committed; Go execution and browser/reference-renderer comparison pending. The fixture deliberately isolates the turbulence primitive and does not claim general filter-chain compositing coverage.

Next L206: extend independent public-Render fixtures to non-origin primitive subregions and transparent clipping, then verify subsequent filter primitives consume turbulence output with correct premultiplied alpha and interpolation semantics.



### L206 — feTurbulence primitive subregion and named-result composition (2026-12-16)

Added `filter_turbulence_subregion_composite_render_test.go`. The first public-Render fixture checks a non-origin, non-square primitive subregion against the independent fractalNoise pixel oracle and requires transparent output outside the primitive bounds. The second compares a direct turbulence result with the same named result passed through an identity arithmetic feComposite, checking every output byte for unchanged output.

Status: fixtures committed, not executed. Browser/reference-renderer comparison remains pending. The feTurbulence acceptance row remains open until execution, broader normative boundary review, and independent renderer parity are complete.

Next L207: cover filter-region intersection with primitive subregions, including partially out-of-filter bounds and empty intersections, then audit named-result resolution/fallback around turbulence.



### L207 — feTurbulence filter/primitive region intersection (2026-12-16)

Added `filter_turbulence_filter_region_intersection_render_test.go`. The partial-overlap fixture independently checks every public-Render pixel against the turbulence reference over the exact intersection of a non-origin filter region and a separately positioned primitive subregion; all pixels outside the intersection must be transparent. A disjoint-region fixture requires the complete output to remain transparent. Both are end-to-end SVG inputs.

Status: authored and committed, not executed. Reference-renderer comparison remains pending. L207 does not close turbulence acceptance; named-result invalid/forward-reference behavior and broader region boundary cases remain open.

Next L208: test turbulence named-result references including forward/unresolved names and empty named results, and compare the region propagation rules against the normative input-subregion model.



### L208 — turbulence named-result reference and empty-subregion behavior (2026-12-16)

Added `filter_turbulence_named_result_reference_render_test.go`. A public-Render fixture compares a direct fractalNoise result with downstream identity arithmetic composites that reference either a not-yet-defined result (forward reference) or a missing result; both must fall back to the current preceding result. A second fixture creates an explicitly empty named result with a zero-width feFlood and feeds it to feGaussianBlur; the empty input subregion must remain empty rather than widening to the filter region.

Status: committed, not executed. These are regression assertions for the current implementation's reference/subregion model, not a claim of full named-result conformance. Browser/reference-renderer comparison pending.

Next L209: add normative multi-input subregion union cases (including mixed empty/non-empty inputs), and audit result-name whitespace/keyword handling and display:none result propagation.

### L209 — multi-input primitive subregion union and empty-input interaction (2026-12-16)

Added `filter_multi_input_subregion_union_render_test.go` with two public-`Render` pixel fixtures for `feMerge`. Both fixtures deliberately use named results rather than standard inputs, following [Filter Effects Level 1 §9.4](https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion): the primitive subregion defaults to the union of referenced-node subregions, but switches to the full filter region when any input is a standard source such as `SourceGraphic`. The latter would not test the named-input union rule. The merge ordering expectation follows [§9.16](https://www.w3.org/TR/filter-effects-1/#feMergeElement). The first combines two disjoint non-empty `feFlood` results and checks that both painted islands survive while the gap and pixels outside their tight union remain transparent. The second combines an explicitly empty named result with a non-empty named `feFlood` result, checking that the empty input neither erases nor widens the non-empty output region.

Status: test fixtures authored and committed; local Go execution and independent-renderer comparison pending. These tests extend the L208 single-empty-input case to multi-input region union; they do not close the broader Filter Effects named-result/subregion audit.

Next L210: audit `feMerge` input ordering and repeated inputs, including empty inputs interleaved with multiple non-empty results; then review result-name token handling (whitespace, reserved source keywords, duplicate names) and `display:none` propagation against the normative Filter Effects input/result model.

### L210 — feMerge ordering/repeated inputs and display:none result propagation (2026-12-16)

Audited the existing merge regression suite before adding cases. Existing fixtures already cover document-order source-over compositing with partial alpha (`filter_merge_ordered_alpha_subregion_render_test.go`), unresolved and forward references plus closest-preceding duplicate result names (`filter_merge_input_resolution_render_test.go`), empty named nodes, omitted node inputs, and named-input subregion union. The implementation iterates `feMergeNode` children in document order and calls the source-over surface compositor for each node; it does not deduplicate repeated names.

Added two focused public-`Render` tests:

- `filter_merge_repeated_input_render_test.go`: compares one versus two references to the same 50%-alpha named input. The repeated node must composite a second time (alpha approximately 192 rather than 128), proving that input multiplicity is significant.
- `filter_display_none_result_propagation_render_test.go`: places a blue `feFlood display="none"` between a preceding red result and an `feMerge` reference to the hidden result name. The hidden primitive must neither publish a result nor replace the current input; the unresolved reference therefore falls back to the preceding red result.

No production code change was justified by this audit: the current execution path already processes merge nodes sequentially, trims result names at publication, and skips `display:none` primitives before they can update current/result maps. The new tests are regression coverage for those behaviors, not independent proof of all CSS cascade or XML-name lexical rules.

Status: test fixtures authored and committed; local Go execution and independent renderer comparison pending. Existing L209 union fixtures remain complementary; no Filter Effects acceptance claim is made.

Next L211: audit filter primitive result-name lexical constraints and whitespace normalization against the normative XML/SVG attribute definitions; test reserved standard input keywords as result names, empty/duplicate result values, and CSS cascade/inherited display behavior. Then continue the remaining primitive-specific conformance matrix, prioritizing gaps with normative behavior but no public-Render evidence.

### L211 — reserved input keyword precedence and result-name normalization (2026-12-16)

Reviewed the filter input resolver and result publication path. Input names are trimmed before resolution; reserved inputs (`SourceGraphic`, `SourceAlpha`, backdrop and paint inputs) are resolved before the named-result map. Named results are published only for non-empty trimmed `result` values. This means a result cannot shadow a standard input keyword, even if its raw attribute includes surrounding whitespace.

Added `filter_result_reserved_keyword_precedence_render_test.go`: a red flood publishes a result whose value is whitespace-padded `SourceGraphic`; a subsequent merge references whitespace-padded `SourceGraphic` and must receive the target's lime SourceGraphic, not the red named result.

Scope note: this is a behavior test for reserved-input precedence and whitespace normalization, not an assertion that `result` must satisfy XML NCName syntax. The attribute's normative type/lexical constraints must be established from the applicable SVG/Filter Effects specification before adding rejection behavior; do not impose an XML identifier restriction by assumption. Existing tests cover empty result publication and duplicate-name redefinition; additional cascade/display-tree cases remain open.

Status: one public-`Render` regression fixture committed; Go execution and reference-renderer comparison pending. No production code change was warranted by this audit.

Next L212: inspect the normative SVG/CSS rendering-tree behavior for `display:none` on a filter element versus an individual primitive, including stylesheet and inline-style declarations. Add tests for filter-level suppression and primitive-level suppression using both presentation attributes and CSS declarations; verify skipped primitives do not publish result names and that following primitives resolve inputs as specified. Continue the broader Filter Effects primitive matrix afterward.

### L212 — display suppression on referenced filters and primitive inline styles (2026-12-16)

Compared filter display handling with the SVG 2 Rendering Model, especially §3.2.2–§3.2.3 and the graphical-effects rule in §3.2.4 ([SVG 2 Rendering Model](https://www.w3.org/TR/SVG/render.html)). The specification distinguishes a referenced graphical-effect element from its child content: `display:none` on the filter element or an ancestor does not disable the referenced effect, while `display:none` on child content excludes that child from the rendering of the effect. The `display` property is not inherited, so this must not be modeled as blanket inherited suppression.

Added `filter_display_none_css_and_effect_reference_render_test.go`:

- `TestSVGFilterDisplayNoneOnReferencedFilterDoesNotDisableEffect`: a filter element with `display="none"` remains usable through a target's `filter` reference; its red flood still applies.
- `TestSVGFilterPrimitiveInlineStyleDisplayNoneDoesNotPublishResult`: inline CSS `style="display: none"` suppresses a primitive, does not publish its result name, and leaves the previous red result as the fallback for a later unresolved merge input.

The existing L210 presentation-attribute fixture remains coverage for `display="none"` directly on a primitive. Stylesheet selector coverage is not claimed here: the current property resolver handles presentation attributes and inline declarations, and a separate audit is needed before asserting stylesheet cascade behavior.

Status: two public-`Render` fixtures committed. Go execution and independent-renderer comparison pending. No production code change was made; the added cases characterize the existing referenced-effect and primitive-suppression paths.

Next L213: inspect filter primitive child rendering-tree participation for `visibility:hidden` versus `display:none`, then audit stylesheet cascade support for filter primitive presentation properties. Add only cases supported by the implemented CSS selector/cascade model; keep unsupported stylesheet behavior explicit rather than conflating it with inline style.

### L213 — visibility does not suppress filter primitive execution (2026-12-16)

Normative review of SVG 2 Rendering Model §3.2.3 ([Controlling visibility](https://www.w3.org/TR/SVG/render.html#VisibilityAndDisplayProperty)) corrects an important scope distinction: `visibility` directly affects graphics elements, text content elements, and the specified text-child links; it is not a general switch for arbitrary elements. Filter primitives are not graphics elements. Therefore `visibility:hidden` or `visibility:collapse` on a filter primitive must not be treated like `display:none` and must not remove the primitive from filter processing. The inherited nature of `visibility` does not expand the set of element types to which it directly applies.

Added `filter_primitive_visibility_does_not_suppress_rendering_test.go`:

- `TestSVGFilterPrimitiveVisibilityHiddenDoesNotSuppressPrimitive`: presentation attribute `visibility="hidden"` on `feFlood` does not suppress its red result.
- `TestSVGFilterPrimitiveInlineVisibilityCollapseDoesNotSuppressPrimitive`: inline CSS `visibility: collapse` does not suppress its blue result.

This complements L210/L212: `display:none` excludes a filter primitive, while `visibility` does not directly suppress a non-graphics filter primitive. The general SVG renderer already tests inherited visibility on graphics descendants; these tests specifically pin the filter primitive boundary.

CSS stylesheet selectors remain unsupported/unverified in the current style-resolution path: `styleProperty` resolves inline declarations and presentation attributes, and no stylesheet rule matching/cascade stage was found in the renderer entry path. Do not claim stylesheet coverage until a selector/cascade implementation exists and has its own conformance tests.

Status: two public-`Render` regression cases committed; Go tests and reference-renderer comparison pending. No production change was needed because the filter pipeline correctly does not consult primitive visibility when deciding whether to execute it.

Next L214: audit the remaining filter-element and primitive presentation properties against Filter Effects Level 1 property applicability and inheritance, especially `color-interpolation-filters`, `flood-color`, `flood-opacity`, `lighting-color`, `image-rendering`, and `transform` where applicable. Identify incorrect raw-attribute-only reads versus computed-style reads, then add focused inheritance/inline-style regression tests and make production fixes only where normative behavior requires them.

### L214 — filter opacity percentage grammar and property applicability audit (2026-12-16)

Reviewed Filter Effects Level 1 property definitions:

- `flood-opacity` applies to `feFlood` and `feDropShadow`, is non-inherited, and its computed value is clamped to [0,1]. Its alpha-value syntax accepts percentages as well as numbers. See [§9.13.2](https://www.w3.org/TR/filter-effects/#FloodOpacityProperty) and the property index.
- `flood-color` applies only to `feFlood` and `feDropShadow`, is non-inherited, and defaults to black.
- `lighting-color` applies only to `feDiffuseLighting` and `feSpecularLighting`, is non-inherited, and defaults to white.
- `color-interpolation-filters` applies to all filter primitives and is inherited; its initial value is `linearRGB`. It has no effect on `feFlood`, `feOffset`, `feImage`, or `feTile` (the operations that do not perform color interpolation). See [§10](https://www.w3.org/TR/filter-effects/#ColorInterpolationFiltersProperty) and [§11.5](https://www.w3.org/TR/filter-effects/#LightingColorProperty).

The audit found a concrete grammar mismatch: `nodeProperty` already resolves presentation attributes and inline declarations for flood properties, but the numeric parser rejected percentage values such as `50%`. This affected both validation and runtime processing of `feFlood` and `feDropShadow`.

Production fix in `filter.go`:

- Added `parseFilterAlphaValue`, which parses numbers and percentages and converts percentages to the [0,1] interval.
- Routed `flood-opacity` validation and rendering for both `feFlood` and `feDropShadow` through the alpha parser. Existing primitive processing clamps the computed opacity as required.
- Kept the generic filter-number parser unchanged for geometric and other numeric attributes.

Added `filter_flood_opacity_percentage_render_test.go`:

- `TestSVGFeFloodOpacityAcceptsPercentage`: checks a 50% flood opacity at the public Render pixel output.
- `TestSVGFeFloodInlineStyleOverridesPercentagePresentationAttribute`: checks that inline `flood-color` and `flood-opacity` override presentation attributes, including a 25% alpha value.

Other audited properties: `lighting-color` already has dedicated rendering coverage, including alpha semantics and currentColor handling; `color-interpolation-filters` already has dedicated interpolation tests. CSS stylesheet selectors remain outside the current style resolver. `image-rendering` and CSS `transform` applicability need a separate focused pass; they are not claimed as covered by this increment.

Status: production fix, two public-`Render` pixel tests, and this plan update committed directly to `main`. Go tests and external renderer comparison remain unexecuted in this environment.

Next L215: extend the same property audit to `flood-color` color grammar (including currentColor and CSS color forms), `lighting-color` computed color resolution, and inherited `color-interpolation-filters` through ancestor groups. Verify the existing tests against the exact inheritance boundaries before changing code. Then inspect `image-rendering` and transform applicability independently rather than treating every presentation attribute as an active filter operation parameter.

### L215 — currentColor resolution for flood primitives (2026-12-16)

Normative reference: [Filter Effects Level 1 §9.13 and §11.5](https://www.w3.org/TR/filter-effects-1/). The `flood-color` and `lighting-color` properties accept CSS `<color>`, including `currentColor`; `flood-color` applies to `feFlood` and `feDropShadow`, while `lighting-color` applies to the two lighting primitives. Both are non-inherited properties. `currentColor` itself resolves through the computed `color` property on the element where the property is used.

The audit found a concrete implementation gap: flood primitives validated and rendered `flood-color` with `parseColor`, which does not resolve the `currentColor` keyword. The renderer already has `parsePaintColor(value, current)` and `inheritedSVGStyleForNode`; lighting primitives already resolve `currentColor` using the definition-tree style context.

Production fix in `filter.go`:

- Route `feFlood` and `feDropShadow` flood-color validation through `parsePaintColor` using the primitive's computed/inherited `currentColor`.
- Apply the same resolution in the runtime raster paths, not only preflight validation.
- Preserve the default black value when the property is omitted.

Added `filter_flood_current_color_render_test.go`:

- `TestSVGFeFloodResolvesCurrentColor`: compares currentColor with the equivalent inherited literal color.
- `TestSVGFeDropShadowResolvesCurrentColor`: covers the drop-shadow primitive runtime path.
- `TestSVGFeFloodCurrentColorUsesFilterDefinitionTreeNotReferencingElement`: ensures currentColor comes from the filter definition's ancestor style context, not the referencing graphics element's color.

The audit confirms `lighting-color` already has explicit currentColor resolution, CSS-wide keyword handling, inline style override tests, and color-interpolation tests. `color-interpolation-filters` is inherited through the filter/primitive chain and has unit coverage for filter style, primitive override, and ancestor inheritance. Stylesheet selector cascade is still not implemented by the inspected style resolver.

Status: production change, three public-`Render` tests, and this plan entry committed directly to `main`. Go tests and external renderer comparison have not been run in this environment.

Next L216: inspect CSS-wide keyword handling for non-inherited filter color properties (`flood-color` and `lighting-color`), test explicit `inherit` versus `initial`/`unset`, and broaden flood/lighting color parsing against CSS Color 4 forms supported by the renderer. In parallel, audit whether `image-rendering` has any defined effect on filter primitives and whether transform handling is limited to filter geometry/light coordinates rather than primitive style properties.

### L216 — flood-color CSS-wide keywords and computed-value resolution (2026-12-16)

Normative review: [Filter Effects Level 1 §3 and §9.13.1](https://www.w3.org/TR/filter-effects-1/#FloodColorProperty). The module states that all properties it defines accept `inherit`; `flood-color` has initial value black, applies to `feFlood` and `feDropShadow`, and is non-inherited. CSS-wide `initial` and `unset` therefore resolve to black, while explicit `inherit` takes the parent's computed value. The property accepts CSS `<color>`, including `currentColor`.

Audit finding: flood primitive code previously passed the raw property text directly to the color parser. It handled ordinary colors and `currentColor`, but rejected the CSS-wide keywords rather than computing their values.

Production changes:

- Added `computedSVGFilterFloodColor` in `filter_lighting_parse.go` to resolve `inherit`, `initial`, `unset`, `currentColor`, and the initial black value.
- Routed `feFlood` and `feDropShadow` preflight validation and runtime rendering through the computed color resolver.
- Explicit `inherit` follows the definition tree; it does not inherit from the graphics element that references the filter.

Added `filter_flood_css_wide_keywords_render_test.go`:

- `TestSVGFilterFloodColorCSSWideKeywords`: covers inherit/initial/unset for both flood primitive types.
- `TestSVGFilterFloodColorInlineStyleOverridesPresentationAttribute`: verifies inline declaration precedence over the presentation attribute.

Important scope limitation: CSS `revert` and `revert-layer` require cascade-origin/layer information. The current resolver only sees inline declarations and presentation attributes, not a complete stylesheet cascade, so these keywords are not claimed as implemented. This is tracked separately rather than incorrectly treating them as synonyms for `initial`.

Status: production fix, two public-`Render` test functions (with both primitive subcases), and this plan entry committed directly to `main`. Go tests and browser/reference-renderer comparison remain unexecuted.

Next L217: audit and implement the remaining CSS-wide color keywords with source-aware cascade behavior where possible; inspect CSS Color 4 forms supported by `parseColor` (modern `rgb()`, `hsl()`, `hwb()`, Lab/LCH and color spaces) and compare flood/lighting parser coverage. Then inspect `image-rendering` and `transform` only against properties that the Filter Effects and SVG specifications actually define for filter primitives.

### L217 — CSS Color 4 color() parsing and filter property applicability audit (2026-12-16)

Normative review: [CSS Color Module Level 4](https://www.w3.org/TR/css-color-4/) defines `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklab()`, `oklch()`, and `color()` as color-function forms. The current renderer's color parser supports legacy/modern RGB and HSL forms, HWB, and a subset of `color()` spaces (sRGB, linear sRGB, Display-P3, A98 RGB, Rec.2020). It does not yet implement Lab/LCH/OKLab/OKLCH, XYZ, ProPhoto RGB, or all color spaces defined by the specification. CSS Color 4 also defines system colors; those are not currently resolved against a system color scheme.

Audit finding and production fix:

- The `parseColor` implementation in `engine.go` tokenized `color()` as a color-space name plus three channels (four fields), but an earlier generic three-field guard rejected it before reaching its dedicated branch. This made every `color()` declaration invalid despite the subsequent conversion code already being present.
- Corrected the field-count guard so `color()` requires exactly four tokens while the other color functions retain their three-component requirement.
- Existing `TestParseCSSColorFunctionSRGB` already covers sRGB, linear sRGB, Display-P3, A98 RGB, and Rec.2020 conversions. Added public-render regression coverage for `color(srgb 1 0 0)` on `feFlood`, `feDiffuseLighting`, and `feSpecularLighting`.

Applicability audit:

- `image-rendering` is an image/vector resampling quality hint, not a filter-primitive parameter. The Filter Effects primitive definitions expose their own sampling/geometry controls (for example `kernelUnitLength` on lighting/convolution); no blanket `image-rendering` behavior is assigned to filter primitive elements. Do not wire it into all primitive pixel operators merely because it is a presentation property elsewhere in SVG.
- `transform` is not a common filter-primitive attribute. Transform belongs to SVG graphics/container coordinate systems; filter primitive `x/y/width/height` and light-source coordinates are evaluated in their applicable user coordinate system. Do not add a primitive-local transform interpretation absent a normative definition. Existing target/group transforms remain a separate geometry pipeline and should be audited against transformed filter regions and light coordinates.

Scope note: this is not a claim of full CSS Color 4 support. Lab-family functions, additional `color()` spaces, system colors, stylesheet cascade, `revert`, and `revert-layer` remain open items.

Status: parser fix, flood/lighting public-render regression tests, and this plan entry committed directly to `main`. Go tests and browser/reference-renderer comparison have not been run in this environment.

Next L218: implement the next CSS Color 4 family using explicit conversion tests (start with Lab/LCH and OKLab/OKLCH, including alpha and hue edge cases); then extend `color()` to the remaining defined color spaces with reference vectors. Keep color conversion centralized in `parseColor` so fill/stroke, flood, lighting, and paint fallbacks share identical parsing semantics.

### L218 — CSS Color 4 Lab/LCH and OKLab/OKLCH (2026-12-16)

Normative source: [CSS Color Module Level 4 §9.3–9.6](https://www.w3.org/TR/css-color/#specifying-lab-lch), including the function grammars, percentage reference ranges, polar conversion rules, and color-space definitions. The spec defines CIE Lab with D50 white and OKLab with D65 white; these are not interchangeable conversion paths.

Production changes in `engine.go`:

- Added `lab()`, `lch()`, `oklab()`, and `oklch()` parsing to the shared `parseColor` path.
- Implemented Lab → XYZ D50 → linear Bradford D50-to-D65 adaptation → sRGB, and OKLab → linear sRGB conversion.
- Implemented CSS percentage scales: Lab L=0–100, Lab a/b ±125; LCH C=150; OKLab L=0–1, a/b ±0.4; OKLCH C=0.4.
- Implemented polar chroma/hue conversion, CSS hue units through the existing hue parser, slash alpha, and `none` components (resolved to zero for the current concrete-color renderer).
- Clamped lightness to the defined endpoints and negative chroma to zero; L=0/1 or 0/100 resolves to black/white at display output.
- Rejected comma-separated syntax and legacy fourth-argument alpha for these modern functions.

Tests:

- Added `color_lab_oklab_test.go` for Lab/LCH and OKLab/OKLCH reference values, rectangular/polar equivalence, percentage scaling, alpha, endpoint clamping, `none`, and malformed input.
- Added public-render coverage for Lab-family colors in `feFlood`, `feDiffuseLighting`, and `feSpecularLighting`.
- Added the CSS Color 4 Lab/LCH example equivalence vector (Lab and LCH representations resolve to the same sRGB pixel).

Implementation limitation: this renderer currently converts to 8-bit sRGB and clips channels to gamut. It does not yet implement the full CSS gamut-mapping algorithm, preserve wide-gamut intermediate color precision, or maintain missing-component metadata through interpolation. Therefore this increment adds the four color syntaxes but is not a claim of complete CSS Color 4 color management.

Status: parser/conversion code, parser tests, filter public-render tests, and this plan entry committed directly to `main`. Go tests and browser/reference-renderer comparisons have not been executed in this environment.

Next L219: expand `color()` to the remaining CSS Color 4 predefined spaces (`display-p3-linear`, `prophoto-rgb`, `xyz-d50`, `xyz-d65`, and `xyz`), including the correct transfer functions and D50/D65 conversions. Then audit `none` semantics, system colors, and gamut mapping limitations without overstating conformance.


### L219 — CSS Color 4 additional predefined color spaces (2026-12-16)

Normative basis: [CSS Color Module Level 4 §10.1 and §10.5–10.9](https://www.w3.org/TR/css-color-4/#predefined). Expanded the shared `color()` parser with the remaining planned predefined spaces: `display-p3-linear`, `prophoto-rgb`, `xyz-d50`, `xyz-d65`, and the `xyz` alias (D65).

Implementation:
- Added the linear Display-P3 path without applying the encoded sRGB transfer function.
- Added the ProPhoto RGB/ROMM RGB transfer function, including its linear toe and signed extension, and converted linear ProPhoto values through XYZ D50.
- Added XYZ D50 → D65 Bradford adaptation and XYZ D65 → encoded sRGB conversion. `xyz` is treated as the D65 alias.
- Kept conversion centralized in `parseColor`; alpha parsing and final sRGB gamut clipping use the existing shared path.

Regression coverage in `color_css4_additional_spaces_test.go` includes ProPhoto mixed-channel output, linear Display-P3 neutral gray, D50/D65 white-point vectors, the XYZ alias, alpha, transfer-function toe/sign behavior, clipping, malformed values, and unsupported spaces.

Scope limitations: the renderer still reduces parsed colors to 8-bit sRGB and clips out-of-gamut channels. This does not implement CSS Color 4's complete gamut-mapping behavior, preserve wide-gamut precision, or retain missing-component metadata. System colors and full CSS cascade-dependent color resolution remain separate gaps.

Status: production code and tests committed directly to `main`; Go tests, vet, and independent browser/reference-renderer comparison have not been executed in this environment.

Next L220: audit the CSS Color 4 `none` component semantics and system-color handling separately from concrete-color conversion. Add tests that distinguish powerless hue from missing rectangular components, and do not silently claim interpolation/missing-component behavior while the renderer stores only concrete 8-bit colors.


### L220 — CSS Color 4 missing components in concrete rendering (2026-12-16)

Normative basis: [CSS Color Module Level 4 §4.4 and §10.1](https://www.w3.org/TR/2026/CRD-css-color-4-20261207/). The specification permits `none` for modern color-function components, including the slash alpha component. For direct rendering and color conversion (outside interpolation), a missing component behaves as zero in its component's unit. Legacy comma-separated syntax does not permit `none`.

Implementation:
- Extended the shared `color()` component parser so RGB/XYZ `none` components resolve to zero for concrete rendering.
- Extended modern slash-alpha parsing so `/ none` resolves to zero opacity.
- Kept legacy comma-separated alpha parsing unchanged; `rgba(..., none)` remains invalid.
- Added regression cases for missing Display-P3 components, missing XYZ alpha, and rejection of legacy missing alpha.

Scope boundary: the concrete 8-bit color representation discards missing-component metadata after parsing. That is sufficient for direct rendering, but not for CSS Color 4 color interpolation, powerless-component propagation, or serialization that must preserve `none`. System colors also remain unresolved because the renderer has no color-scheme/system-color environment. These are explicit follow-up items, not claimed support.

Status: implementation, regression tests, and plan committed directly to `main`; test execution and browser/WPT comparison remain pending.

Next L221: audit SVG/CSS system color keywords and their environment-dependent resolution. Define a deterministic rendering policy rather than hard-coding platform colors; if no color-scheme context exists, document unsupported values and add fail-closed tests. Then audit the remaining SVG 1.1/SVG 2 color and paint integration gaps.


### L221 — CSS system-color keywords without a color-scheme environment (2026-12-16)

Normative basis: [CSS Color Module Level 4 — CSS system colors](https://www.w3.org/TR/css-color-4/#css-system-colors). System-color keywords are environment-dependent values selected by the user agent and the active color scheme; they are not portable fixed RGB constants. The renderer currently has no explicit color-scheme, forced-colors, or user-agent system-color environment.

Audit decision:
- Do not map system colors to host operating-system colors or hard-code light/dark palette values. Either choice would make output machine-dependent or falsely imply a defined color-scheme policy.
- Keep both the modern CSS Color 4 system-color set and legacy CSS system-color keywords unsupported in this static profile until an explicit deterministic rendering context is designed.
- Pin the current fail-closed parser contract: `parseColor` returns nil for these keywords, including ASCII case variants. This is not a general CSS declaration cascade implementation; invalid-at-computed-value-time inheritance behavior remains governed by the property/style resolver.
- Added `color_css4_system_colors_test.go` covering modern keywords (AccentColor through VisitedText) and legacy system-color names, with case-insensitive rejection.

Status: audit and regression authored and committed directly to `main`; no production code change was needed because the existing named-color parser already rejects these environment-dependent identifiers. Test execution and browser/WPT comparison remain outstanding. System-color support is explicitly not claimed.

Next L222: audit the invalid/unsupported color-value path across `color`, `fill`, `stroke`, SVG2 paint-server fallbacks, `flood-color`, and lighting color consumers. Verify that unsupported system colors do not accidentally become hard-coded colors, bypass fallback semantics, or corrupt inherited computed style; add public-Render regressions for the normative invalid-at-computed-value-time behavior.


### L222 — system-color invalid-value propagation through SVG paint (2026-12-16)

Source audit: `parseColor` rejects environment-dependent system-color keywords; `parsePaintColor` propagates that unsupported result; `styleFor` leaves inherited `color`, `fill`, and `stroke` values unchanged when the declaration cannot produce a computed color. This is consistent with the CSS invalid-at-computed-value-time behavior for these inherited properties. The SVG 2 paint-server parser also rejects an unsupported system-color fallback instead of treating it as a concrete fallback color.

Added `color_css4_system_color_style_test.go`:
- verifies unsupported `color: CanvasText`, `fill: AccentColor`, and `stroke: VisitedText` retain the parent's computed values;
- verifies a system-color value is rejected by `parsePaintColor`;
- verifies `url(#paint) CanvasText` is not accepted as a valid SVG 2 paint-server fallback.

Status: source-audited regression tests committed directly to `main`; no production change was required by this slice. Focused/full Go execution and browser/WPT comparison remain outstanding. This does not establish system-color support or complete CSS cascade conformance.

Next L223: audit the `currentColor` value across fill/stroke, SVG2 paint-server fallback, filter flood colors, lighting colors, and inherited style boundaries. Confirm that it resolves from the element's computed `color` at the correct point in the cascade, and add cross-consumer public-Render tests where coverage is missing.


### L223 — currentColor consistency in SVG 2 paint-server fallbacks (2026-12-16)

Reviewed the existing coverage before adding tests: ordinary fill/stroke, feFlood/feDropShadow, both lighting primitives, inherited filter-definition color, and lighting FillPaint/StrokePaint fallback already have dedicated currentColor regressions. Avoided duplicating those cases.

Added `filter_paint_current_color_fallback_render_test.go` with two public-`Render` pixel-buffer equivalence cases:
- `FillPaint` consumes `fill="url(#missing) currentColor"` and must match the same inherited literal color fallback.
- `StrokePaint` consumes `stroke="url(#missing) currentColor"` and must match the same inherited literal color fallback.

Both fixtures exercise unresolved paint-server fallback through the actual filter input pipeline, with inherited `color` on an ancestor group and a real feOffset consumer.

Status: regression authored and committed directly to `main`; Go execution and independent browser/WPT comparison remain outstanding. No production change was made because source inspection showed the existing `parsePaintColor` / paint-input path already routes the fallback through the computed current color. This is not a claim of complete currentColor conformance.

Next L224: audit currentColor in gradient and pattern content, marker subtrees, mask/clip content, `use` shadow trees, and nested SVG viewport boundaries. Compare computed color inheritance with the corresponding SVG tree/instance tree rules; add only missing public-Render pixel cases and fix production behavior only when a reproducible mismatch is found.


### L224 — currentColor through gradient, pattern, and marker definition trees (2026-12-16)

Source audit found a concrete gap in `gradient.go`: gradient stops parsed `stop-color` with `parseColor` directly, so the valid CSS value `currentColor` fell through to black. The stop's computed `color` was also not evaluated from the gradient definition's ancestor chain or stop-local style.

Production fix:
- Build the computed style of the gradient definition using `inheritedSVGStyleForNode`.
- Resolve each stop's own computed style with `styleFor`, so stop-local `color` overrides and inherited `color` are respected.
- Resolve the winning presentation/CSS `stop-color` through `styleProperty` and `parsePaintColor`, including `currentColor`.
- Preserve existing black initial fallback, opacity handling, stop ordering, and href-inherited stop behavior.

Added:
- `gradient_current_color_render_test.go`: inherited definition-ancestor color and stop-local color override, compared pixel-buffer-wise with equivalent literal stop colors.
- `paint_server_current_color_tree_render_test.go`: currentColor inside pattern content and marker content, compared with equivalent literal colors.

Source audit also confirmed pattern content and marker descendants already receive computed style contexts through `styleFor`; these new public-Render cases pin the relevant definition-tree inheritance paths. Existing `use` coverage was reviewed but no currentColor-specific production divergence was established in this slice.

Status: production fix, regression tests, and documentation committed directly to `main`; Go tests and independent renderer comparisons remain outstanding. Do not mark these tests passed until executed.

Next L225: audit currentColor in `use` instance/shadow trees and nested SVG viewport boundaries, including referenced definition ancestry versus instance ancestry. Add focused expected-pixel tests for the winning inheritance source and correct any source-backed divergence.


### L225 — currentColor across use instances and nested SVG viewports (2026-12-16)

Audited the rendering context in `engine.go`: a `use` instance is rendered with the computed style of the `use` element as the referenced subtree's parent context; nested `svg` descendants continue through the ordinary inherited style path while the viewport state is pushed/restored independently.

Added `use_nested_svg_current_color_render_test.go`:
- A referenced shape is placed under a differently colored definition ancestor, while the `use` instance has its own `color`; the instance's `currentColor` must match the use-element computed color, not leak the referenced source ancestor's color.
- A nested SVG viewport child using `currentColor` must match the equivalent explicit inherited color across the viewport boundary.

Status: source audit and public-Render regressions committed directly to `main`; tests and independent browser/WPT comparison remain unexecuted. This is a targeted inheritance slice, not complete use-shadow-tree or nested-viewport conformance.

Next L226: audit CSS `color` inheritance and currentColor behavior through gradient/pattern href template chains, including a referencing paint host with a different color from the definition tree; verify whether inherited stop/content values are computed at definition time and remain stable across multiple paint hosts. Add multi-host expected-pixel regressions for both linearGradient and pattern templates.


### L226 — currentColor across gradient/pattern href templates and multiple paint hosts (2026-12-16)

Source audit confirmed two distinct inheritance rules that must not be conflated:
- Gradient href inheritance copies the referenced gradient's resolved stops. A stop's `currentColor` is therefore computed in the source gradient definition tree and remains attached to those inherited stop values.
- Pattern href inheritance copies eligible content into the referencing pattern, while presentation/style are not template attributes; cloned content inherits from the referencing pattern's computed style tree. The referencing pattern's `color` therefore controls `currentColor` in inherited content.
- Neither paint server should change its computed definition content merely because different target elements with different `color` values reference it.

Added `paint_server_current_color_href_hosts_render_test.go`:
- Gradient base stop `currentColor` under a red definition ancestor, inherited by a derived gradient under a different color, then sampled by two differently colored hosts; compared with an explicit red stop.
- Pattern base content `currentColor`, inherited into a derived pattern under a green definition ancestor, then sampled by two differently colored hosts; compared with explicit green content.

Status: source-audited semantics and public-Render regression fixtures committed directly to `main`; test execution and independent browser/WPT comparison remain outstanding.

Next L227: audit CSS-wide keywords and currentColor interactions in gradient stop and pattern content style resolution, especially `inherit`, `initial`, `unset`, declaration precedence, and `!important`. Ensure the new computed-color path does not regress stop-color opacity or existing presentation/style cascade semantics.


### L227 — gradient stop currentColor and CSS cascade regression matrix (2026-12-16)

Audited the updated gradient-stop resolution path against the existing CSS declaration parser. `styleProperty` selects the winning inline declaration (including `!important`) before the presentation attribute; stop opacity remains independently resolved from its attribute/style declarations.

Added `gradient_current_color_cascade_render_test.go`:
- `stop-color: currentColor !important` wins over a later non-important `stop-color` declaration and the presentation attribute.
- `stop-color: initial` and `stop-color: unset` resolve to the property's black initial value (stop-color is non-inherited).
- Resolving currentColor does not alter the separate `stop-opacity` cascade.

Status: source audit and regression tests committed directly to `main`; no additional production change was indicated. Go execution and independent browser/WPT comparison remain outstanding.

Next L228: reconcile the CSS Color 4 implementation inventory with the normative color syntax/value model: named colors, alpha hex, legacy/modern rgb()/hsl(), hwb(), color(), Lab/LCH/OKLab/OKLCH, missing components, relative colors, device-CMYK, and system colors. Separate parser coverage from actual rendering/gamut-mapping semantics and prioritize the next end-to-end gap rather than expanding parser-only tests.


### L228 — CSS Color 4 missing components in modern RGB/HSL/HWB syntax (2026-12-16)

Normative basis: [CSS Color Module Level 4, §4.1 and §4.4](https://www.w3.org/TR/2026/CRD-css-color-4-20261009/). Modern space-separated color functions permit `none` for any color component; for direct rendering and conversion, a missing component behaves as zero in that component's unit. Legacy comma-separated rgb()/rgba()/hsl()/hsla() syntax is the exception and cannot express missing components.

Concrete gap found in `engine.go`:
- `parseColorComponent` already mapped `none` to zero for `color()` and Lab-family functions.
- `parseRGBChannel`, `parsePercent`, and `parseHue` rejected `none`, so modern `rgb()`, `hsl()`, and `hwb()` values were incorrectly rejected.
- The parser normalized commas before checking grammar, so a targeted legacy-syntax guard was required to avoid accidentally allowing `none` in comma-separated legacy RGB/HSL.

Production fix:
- Treat `none` as zero in RGB channel, percentage, and hue component parsing.
- Reject `none` when RGB/HSL uses legacy comma-separated syntax.
- Preserve existing slash-alpha `none` handling (zero alpha), range clamping, hue normalization, and modern function parsing.

Added `color_css4_missing_components_render_test.go`:
- parser-level expected values for missing RGB, HSL, and HWB components and missing alpha;
- rejection tests for legacy comma-separated rgb/rgba/hsl/hsla with `none`;
- public-`Render` pixel equivalence against explicit zero-component colors for rgb(), hsl(), hwb(), and color(srgb).

Status: production fix and tests committed directly to `main`; Go test execution and independent browser/WPT comparison remain outstanding. The renderer intentionally collapses missing-component metadata to zero for static rendering; color interpolation/serialization semantics are not thereby implemented.

Next L229: audit CSS Color 4 modern versus legacy function grammar more broadly: reject mixed comma/space/slash forms, validate alpha placement and channel-type constraints, and compare RGB/HSL/HWB parser acceptance against the current WPT valid/invalid color tests. Fix only reproducible grammar mismatches and add parser plus public-render regressions.


### L229 — strict CSS Color 4 modern/legacy RGB, HSL, and HWB grammar (2026-12-16)

Normative basis: [CSS Color Module Level 4, §4.1.1–4.1.2](https://www.w3.org/TR/2026/CRD-css-color-4-20261201/). Modern syntax uses whitespace-separated channels and optional slash alpha; legacy syntax is comma-separated, is limited to rgb[a]/hsl[a], uses a distinct alpha argument for rgba()/hsla(), disallows `none`, and requires RGB channels to be uniformly numbers or uniformly percentages.

Concrete parser gap:
- The previous implementation replaced commas with spaces before validating syntax. This accepted invalid mixed comma/space forms and comma-plus-slash alpha.
- It accepted a fourth bare component as alpha for `rgb()`/`hsl()`, and accepted mixed percentage/number channels in legacy RGB.
- Legacy `rgb()`/`hsl()` and `rgba()`/`hsla()` parameter counts were not distinguished.

Production fix in `engine.go`:
- Parse legacy comma syntax as comma-delimited single-token arguments, separate from modern whitespace/slash syntax.
- Require exactly three legacy arguments for rgb()/hsl() and four for rgba()/hsla().
- Reject slash alpha in legacy syntax, reject bare fourth modern channels, and reject comma syntax for HWB, color(), Lab, LCH, OKLab, and OKLCH.
- Enforce consistent number-versus-percentage types for legacy RGB channels; preserve percentage alpha and modern slash-alpha `none`.
- Keep modern mixed number/percentage RGB channels valid.

Added `color_css4_function_grammar_test.go`:
- rejects mixed comma/space/slash forms, invalid alpha placement, incorrect function arity, mixed legacy RGB channel types, and comma syntax on newer color functions;
- verifies valid legacy RGB/RGBA/HSL/HSLA and modern RGB/HSL/HWB forms remain accepted.

Status: parser fix and regression tests committed directly to `main`; Go execution and independent WPT/browser comparison remain outstanding. This slice addresses function token grammar, not CSS tokenization involving escapes, comments, or `calc()`.

Next L230: audit CSS Color 4 hue and numeric grammar boundaries, including angle units, unitless hue degrees, negative/wrapped hue, scientific notation, percentage forms, non-finite values, and parse-time clamping. Compare HSL/HWB and Lab/LCH/OKLab/OKLCH behavior against normative examples and WPT tests, then add cross-function boundary vectors.


### L230 — CSS Color 4 hue boundaries and Lab/OKLab chroma at lightness endpoints (2026-12-16)

Normative basis: [CSS Color Module Level 4](https://www.w3.org/TR/css-color-4/), hue syntax and Lab/LCH/OKLab/OKLCH conversion sections. Hue accepts unitless degrees and angle units (deg, grad, rad, turn), with hue normalization into one turn. Lab-family colors permit chromatic a/b or chroma/hue components even at minimum or maximum lightness; only neutral endpoint colors are necessarily black or white.

Concrete production gap:
- `parseCSSLabColor` returned black immediately when L was zero and white immediately when L reached its maximum, before parsing a/b or chroma/hue.
- This erased valid chromatic components at both lightness endpoints. The shortcut was removed so the full Lab/OKLab conversion runs for chromatic values; neutral endpoints continue to convert to black/white naturally.
- The existing hue parser already supported unitless degrees, deg/grad/rad/turn, negative wrapping, and scientific-notation numbers; this behavior is now pinned with a cross-unit regression matrix rather than changed unnecessarily.

Added `color_css4_numeric_boundary_test.go`:
- equivalent 120-degree HSL hues expressed as unitless degrees, deg, turn, rad, grad, negative wrapped degrees, and scientific notation;
- equivalent Lab/LCH and OKLab/OKLCH colors at minimum and maximum lightness with non-zero chroma;
- neutral Lab/OKLab endpoints remain black/white.

Status: production fix and tests committed directly to `main`; Go test execution and independent browser/WPT comparison remain outstanding. This slice does not implement CSS math functions such as `calc()`, nor does it establish perceptual gamut mapping.

Next L231: audit Lab/LCH/OKLab/OKLCH numeric parsing and conversion boundaries in detail: percentage scaling for L/a/b/chroma, negative chroma and out-of-range lightness handling, powerless/missing hue, finite-number rejection, and gamut clipping versus gamut mapping. Add reference-vector tests from CSS Color 4 and WPT where the expected result is independently grounded.


### L231 — Lab/LCH/OKLab/OKLCH numeric semantics and boundary matrix (2026-12-16)

Source audit of `parseCSSLabComponent` and `parseCSSLabColor` confirmed the intended component scales: Lab L uses 0–100 (a/b percentage scale ±125), LCH chroma percentage scale 150, OKLab L uses 0–1 (a/b percentage scale ±0.4), and OKLCH chroma percentage scale 0.4. Negative LCH/OKLCH chroma is clamped to zero; lightness is clamped to its space's supported range; missing hue resolves to zero for direct rendering; non-finite numeric components are rejected.

Added `color_css4_lab_numeric_semantics_test.go`:
- equivalent numeric and percentage forms for Lab, LCH, OKLab, and OKLCH;
- lightness lower/upper clamping and negative chroma behavior;
- missing hue and powerless hue equivalence;
- NaN/Inf rejection across the Lab-family functions.

No additional production change was justified by this source audit beyond the L230 endpoint fix. The new tests are committed but not yet executed. This does not claim perceptual gamut mapping or color interpolation support.

Next L232: validate Lab-family conversion and out-of-sRGB gamut behavior with independent CSS Color 4 reference vectors. Separate normative conversion/clipping from any perceptual gamut-mapping policy, and add end-to-end SVG Render tests for representative in-gamut and out-of-gamut colors.


### L232 — CSS Color 4 Lab/XYZ independent reference render vectors (2026-12-16)

Normative source: [CSS Color Module Level 4 §10.9](https://www.w3.org/TR/css-color-4/#predefined-xyz), which specifies equivalent representations of `#7654CD`:
- `rgb(46.27% 32.94% 80.39%)`
- `lab(44.36% 36.05 -58.99)`
- `color(xyz-d50 0.2005 0.14089 0.4472)`
- `color(xyz-d65 0.21661 0.14602 0.59452)`

It also identifies D50 and D65 XYZ reference whites:
- `color(xyz-d50 0.9643 1 0.8251)`
- `color(xyz-d65 0.9505 1 1.089)`

Added `color_css4_lab_xyz_reference_render_test.go`:
- verifies the five equivalent #7654CD forms produce the expected sRGB pixel (118, 84, 205, 255) through the public `Render` API;
- verifies both XYZ reference whites render white;
- compares complete pixel buffers across equivalent color representations.

This is a regression/reference-vector slice, not a gamut-mapping implementation. The renderer currently converts into its 8-bit sRGB output and clips out-of-gamut channels; perceptual gamut mapping and wide-gamut preservation remain unsupported by the concrete NRGBA output model. No production change was justified by this independently specified in-gamut vector; conversion accuracy is now guarded end-to-end.

Status: tests and docs committed directly to `main`; Go test execution remains pending.

Next L233: audit wide-gamut conversion and clipping boundaries for display-p3, A98-RGB, Rec.2020, ProPhoto RGB, and XYZ. Use CSS Color 4 reference values plus independent high-precision calculations to identify matrix/transfer-function errors and explicitly test out-of-sRGB clipping at the final sRGB output boundary.


### L233 — Display-P3 encoded/linear transfer-function reference (2026-12-16)

Normative source: [CSS Color Module Level 4 §10.4–10.5](https://www.w3.org/TR/css-color-4/#predefined-display-p3), which defines Display-P3 with the sRGB transfer curve and Display-P3-linear with identity transfer. The specification provides equivalent coordinates:
- `color(display-p3 0.591 0.123 0.264)`
- `color(display-p3-linear 0.3081 0.014 0.0567)`

Added `color_css4_display_p3_reference_render_test.go`:
- checks both representations produce the same complete public-`Render` pixel buffer;
- pins the in-sRGB converted pixel to (165, 5, 66, 255);
- checks the Display-P3 D65 white maps to the same sRGB white output.

Source audit confirms the implementation decodes encoded Display-P3 with the sRGB transfer function, leaves Display-P3-linear channels linear, and applies the same D65 primary matrix. No production change was justified by this normative vector.

Status: reference tests committed directly to `main`; Go execution and cross-browser/WPT comparison remain pending. This tests an in-sRGB conversion vector and does not validate perceptual gamut mapping for colors outside sRGB.

Next L234: build independent reference vectors for A98-RGB, Rec.2020, and ProPhoto RGB transfer functions and RGB-to-XYZ matrices. Include equivalent encoded/linear representations where the specification provides them, verify white/neutral axes, and test ProPhoto's D50 adaptation separately from D65 spaces.


### L234 — A98-RGB, Rec.2020, and ProPhoto transfer-function reference matrix (2026-12-16)

Normative source: [CSS Color Module Level 4 §§10.6–10.8](https://www.w3.org/TR/css-color-4/#predefined-a98-rgb). The predefined spaces differ in transfer behavior and reference white:
- A98-RGB uses exponent 563/256 with D65.
- Rec.2020 uses the BT.2020/BT.1886 piecewise transfer curve with D65.
- ProPhoto RGB uses exponent 1.8 plus a linear toe at |c| ≤ 1/32, and D50 white.

Added `color_css4_wide_gamut_transfer_reference_test.go`:
- neutral-axis reference outputs for encoded 0.5 in A98-RGB (129), Rec.2020 (120), and ProPhoto RGB (146);
- ProPhoto's near-black linear toe at 0.01 (sRGB output 2);
- Rec.2020's linear toe at 0.04 (sRGB output 24).

The expected byte values are independently calculated from the published transfer curves and the implementation's documented destination sRGB encoding, not derived from the parser under test. Source audit found the existing A98 exponent, Rec.2020 piecewise curve, ProPhoto 1/32 toe, RGB-to-XYZ matrices, and ProPhoto D50 adaptation consistent with the specification for these neutral vectors; no production change was justified.

Status: reference tests committed directly to `main`; Go execution and WPT/browser comparison remain pending. These neutral-axis vectors do not fully validate chromatic matrix accuracy or out-of-gamut mapping.

Next L235: add chromatic reference vectors for A98-RGB, Rec.2020, and ProPhoto RGB. Cross-check their RGB-to-XYZ matrix columns against the CSS Color 4 published luminance coefficients and white-point data, then test representative primary/secondary conversions while keeping perceptual gamut mapping explicitly separate.


### L235 — Chromatic A98-RGB, Rec.2020, and ProPhoto matrix reference vectors (2026-12-16)

Normative basis: [CSS Color Module Level 4 §§10.6–10.8 and §10.10](https://www.w3.org/TR/css-color-4/). These sections define A98-RGB, Rec.2020, and ProPhoto RGB transfer curves, primaries, white points, and conversion paths. The specification also publishes luminance coefficients for the predefined RGB spaces, which provide an independent cross-check on the Y rows of the RGB-to-XYZ matrices.

Added `color_css4_wide_gamut_matrix_reference_test.go`:
- A98-RGB `color(a98-rgb 0.5 0.4 0.3)` → sRGB (137, 102, 74);
- Rec.2020 `color(rec2020 0.5 0.4 0.3)` → sRGB (154, 112, 87);
- ProPhoto RGB `color(prophoto-rgb 0.5 0.4 0.3)` → sRGB (171, 115, 90).

Expected pixels were calculated independently using the published transfer functions and RGB-to-XYZ matrices, D50/D65 Bradford adaptation where required, and the sRGB output transfer function. These mixed chromatic samples remain inside sRGB after conversion, so the assertions do not depend on an out-of-gamut mapping policy. The L234 neutral-axis and toe tests remain complementary checks.

No production change was justified by these source/reference checks. The current 8-bit NRGBA pipeline still cannot preserve wide-gamut values or implement a perceptual gamut mapper; this is an output-model limitation, not a claim of full wide-gamut output support.

Status: reference tests committed directly to `main`; Go test execution and independent browser/WPT comparison remain pending.

Next L236: validate CSS Color 4 gamut mapping requirements and choose an explicit output policy for the renderer. Determine whether the current target is strict channel clipping or a CSS-compatible perceptual mapping algorithm; add documented behavior and test vectors for clearly out-of-sRGB colors without confusing parser validity with display-gamut support.


### L236 — First OKLCH chroma-reduction gamut mapping path for the sRGB output target (2026-12-16)

Normative reference: [CSS Color 4 §14, Gamut Mapping](https://www.w3.org/TR/css-color-4/#gamut-mapping). The specification explains that simple channel clipping can shift hue, and describes constant-lightness/constant-hue chroma reduction in OkLCh. Its selected RGB-destination algorithms include Binary Search with Local MINDE, EdgeSeeker, and Ray Trace; in-gamut colors must remain unchanged.

Production change in `engine.go`:
- Added linear-sRGB ↔ OKLab conversion helpers.
- Added an sRGB gamut membership predicate.
- Added an initial constant-OKLab-lightness/constant-hue chroma-reduction search (28 binary-search iterations).
- Applied the mapping after conversion of Lab/LCH/OKLab/OKLCH and `color()` RGB/XYZ spaces, immediately before quantizing into the existing 8-bit sRGB NRGBA output.
- In-gamut converted values bypass the mapping unchanged; alpha is preserved.

Added `color_css4_gamut_mapping_render_test.go`:
- Display-P3 yellow compared with CSS Color 4's illustrative OKLCH chroma-reduced result;
- an in-gamut Display-P3 reference compared with its sRGB equivalent;
- smoke coverage for out-of-gamut OKLCH, Rec.2020, and A98-RGB through public Render.

Conformance qualification: this is a first constant-hue chroma-reduction implementation, not yet a complete implementation of the specification's Binary Search with Local MINDE (including its per-iteration deltaEOK/JND branch), EdgeSeeker, or Ray Trace algorithm. It establishes a more appropriate sRGB output policy than independent channel clipping, but requires reference-vector execution, boundary analysis, and algorithm completion before claiming CSS Color 4 gamut-mapping conformance. The renderer remains 8-bit sRGB; it does not preserve wide-gamut output.

Status: production change, regression tests, and docs committed directly to `main`; Go execution and browser/WPT comparison remain pending.

Next L237: complete the selected Binary Search with Local MINDE algorithm, including deltaEOK computation, the 0.02 JND threshold, clipping behavior at each iteration, epsilon/termination rules, and lightness endpoint handling. Validate against CSS Color 4 pseudocode and published Display-P3/OKLCH examples, then add exhaustive in-gamut-preservation and alpha tests.


### L237 — Binary Search Gamut Mapping with Local MINDE (2026-12-16)

Normative basis: [CSS Color 4 §14.2.1–14.2.2](https://www.w3.org/TR/css-color-4/#binary-search-gamut-mapping). Completed the first L236 mapper to follow the published algorithm:
- Convert the out-of-gamut destination color to OKLab/OKLCH and preserve hue/lightness during chroma search.
- Use Euclidean ΔEOK in OKLab.
- Apply the JND threshold 0.02 and epsilon 0.0001.
- Clip candidate linear-sRGB channels for the local-MINDE comparison.
- Return the clipped candidate when the local difference is below JND; otherwise continue the chroma interval search.
- Preserve the specification's lightness endpoint behavior (L ≤ 0 → black; L ≥ 1 → white).
- Leave in-gamut colors unchanged and preserve alpha in the caller.

Production update: `mapSRGBGamutOKLCH` now contains the local-MINDE checks, rather than the L236 plain chroma-only search.

Added `color_css4_local_minde_boundary_test.go`:
- alpha preservation and lightness endpoints;
- exact pass-through for an in-gamut sRGB color;
- ΔEOK identity and 0.02 threshold vectors.

The Display-P3 yellow reference regression from L236 remains the end-to-end example. Go execution and cross-browser/WPT comparisons have not yet been performed, so the algorithm is implemented from the published pseudocode but not yet runtime-validated in this repository. Numerical behavior near the JND/epsilon boundary remains a priority for L238.

Next L238: validate the Local-MINDE implementation against the full CSS Color 4 example vectors and WPT coverage, probe just-below/at/above JND and epsilon boundaries, and audit numerical stability for near-neutral colors, extreme valid channel values, and alpha compositing.


### L238 — Local-MINDE numerical robustness and reference validation (2026-12-16)

Re-audited the implementation against the current CSS Color 4 §14.2.1–14.2.2 pseudocode. The current implementation includes the initial clip-vs-origin ΔEOK test, the JND/epsilon early return, the `min_inGamut` transition, and the final clipped-candidate return. CSS Color 4 permits an implementation to choose among Binary Search with Local MINDE, EdgeSeeker, and Ray Trace for individual SDR colors; this work continues with the Local-MINDE choice.

Expanded `color_css4_gamut_mapping_render_test.go`:
- Guarded short pixel buffers before slicing them in failure messages.
- Added a 729-point encoded RGB cube sweep extending beyond the sRGB cube; every mapped channel must be bounded and a second mapping pass must be exactly idempotent.
- Added near-neutral and extreme finite-input cases to detect NaN/Inf or out-of-range output.

The normative algorithm's key details are the initial clipped-origin comparison and the per-iteration comparison against a clipped candidate, both using ΔEOK and JND 0.02; epsilon is 0.0001. See [CSS Color 4 §14.2](https://www.w3.org/TR/2026/CRD-css-color-4-20261020/#binary-search-gamut-mapping).

Validation limitation: these tests have been added but have not been executed in this environment. The Display-P3 yellow numeric reference and its actual renderer pixel result therefore remain unverified. The spec itself notes that rendered CSS color values are not exposed to script in a straightforward way, so browser pixel comparisons need a dedicated harness.

Next L239: perform executable validation in a Go-capable environment, compare published CSS Color 4 sample colors with independent color.js/Coloraide outputs, add SVG-level alpha-compositing references, and fix any discrepancies revealed by those runs. Continue broadening the SVG color feature coverage after this output-policy slice.


### L239 — SVG paint-server and alpha-compositing integration vectors (2026-12-16)

Added `svg_wide_gamut_color_mapping_render_test.go` with three public `Render` integration comparisons:
- A translucent Display-P3 yellow solid fill composited over a dark background versus the equivalent explicitly mapped sRGB color.
- A Display-P3 gradient stop with stop-opacity versus the mapped sRGB stop, exercising gradient interpolation and opacity.
- Display-P3 color inside Pattern content versus the mapped sRGB pattern tile.

These vectors verify that the same output-gamut policy is applied consistently through ordinary shape fills, gradient stops, and pattern content, rather than only through direct CSS color parsing. Comparisons use complete pixel buffers, not only parsed color values.

The expected mapped yellow is the CSS Color 4 illustrative OKLCH result (approximately sRGB 0.99116, 0.99733, 0.00001; 8-bit 253,254,0). Normative reference: [CSS Color 4 §14.1.3 and §14.2](https://www.w3.org/TR/2026/CRD-css-color-4-20261020/#gamut-mapping).

Execution status: integration tests have been committed but have not been run locally. A prior GitHub Actions run for the preceding commit is failed; per project direction, CI failures are not a development blocker, but its exact failure has not been diagnosed here. Do not infer that these new tests pass.

Next L240: inspect the SVG renderer's color/alpha compositing model, add reference tests for group opacity, fill-opacity, stop-opacity, masks and filter inputs, and separate color conversion from final output mapping if any path currently maps at the wrong stage. Also review the full CSS Color 4 color function grammar and out-of-range handling to avoid claiming 100% support from parser coverage alone.


### L240 — Opacity inheritance versus group compositing (2026-12-16)

Added `opacity_inheritance_compositing_render_test.go` with public `Render` pixel-buffer regressions:
- Group-level inherited `fill-opacity` is compared against the same value explicitly applied to each child paint.
- Two overlapping half-opacity paints must accumulate to approximately 75% alpha at the overlap, while a single-painted region remains approximately 50%.
- Group `opacity` is verified as a distinct post-composition operation: the same overlap remains approximately 50% alpha rather than accumulating each child independently.

This locks down the SVG distinction between inherited paint opacity and non-inherited container opacity. Existing group-opacity tests already cover one-time compositing and nested group multiplication; this increment fills the complementary fill-opacity overlap/inheritance gap.

Execution status: tests are committed but not run locally. No Go pass claim is made. The production renderer was not changed because the inspected group isolation and child opacity reset paths are consistent with the expected distinction; the new tests are intended to guard that behavior.

Next L241: add stroke-opacity inheritance/override pixel vectors, then audit mask luminance alpha interaction, group opacity combined with filter/mask/clip, and color-interpolation-filters boundaries. Validate with local Go tests and independent SVG renderer comparisons when available.


### L241 — Stroke opacity inheritance and independent paint channels (2026-12-16)

Added `stroke_opacity_inheritance_render_test.go` with public `Render` pixel comparisons:
- Group-inherited `stroke-opacity` is compared with explicit child values, including a child override from 0.5 to 1.
- Pixel alpha checks distinguish inherited half-opacity strokes from the opaque overridden stroke.
- A shape with both fill and stroke verifies `fill-opacity` and `stroke-opacity` affect their respective paint operations independently; each channel is compared against a fill-only or stroke-only rendering.

This complements L240's inherited fill-opacity coverage. Source inspection confirms style inheritance carries the two opacity properties separately; these tests target observable rendering and override behavior.

Execution status: tests and documentation committed, but Go tests have not been run locally. No passing-test claim is made. No production implementation change was made in this increment.

Next L242: test opacity through mask/filter/clip combinations, especially mask luminance versus alpha and group opacity application order. Add boundary vectors for partially transparent mask colors and verify filter color-interpolation-filters behavior against reference pixels.


### L242 — Mask luminance, alpha coverage, and group opacity composition (2026-12-16)

Added `mask_luminance_opacity_compositing_render_test.go` with public `Render` pixel regressions:
- An alpha mask with half-opacity white is checked independently of luminance.
- A luminance mask with half-opacity black must contribute zero coverage.
- A half-opacity `#808080` luminance mask checks that encoded sRGB gray is linearized before Rec.709 luminance is multiplied by mask alpha (expected output alpha approximately 27/255).
- A group with two overlapping opaque children, group opacity 0.5, and alpha-mask coverage 0.5 checks that the group is first composited, then group opacity and mask coverage each apply once (approximately 25% output alpha).

Source audit: mask processing renders the target to an isolated layer, renders mask content separately, derives luminance from unpremultiplied sRGB channels using the sRGB transfer function and Rec.709 coefficients, multiplies by mask alpha, then applies mask coverage. Group opacity uses a separate offscreen surface and one-time composite. No production change was justified by inspection; these pixel tests capture the ordering and partial-alpha boundaries.

Execution status: tests are committed but not run locally. Expected values are reference-derived and remain unverified in this environment.

Next L243: test Filter + Mask + ClipPath on the same group/shape with partial alpha, verify filter input/output alpha and color-interpolation-filters in linearRGB versus sRGB, and add independent renderer reference vectors. Inspect mask-type CSS presentation/inheritance and unsupported mask region edge cases.



### L243 — Filter + Mask + ClipPath integration and filter color-space edges (2026-12-16)

Added `filter_mask_clip_color_interpolation_render_test.go` with public `Render` regressions:

- Combines a filter-produced half-alpha paint with an alpha mask and a ClipPath on the same target. The expected interior alpha is approximately 25%, while pixels outside the clip/target remain transparent.
- Compares default `color-interpolation-filters: linearRGB` with explicit `sRGB` for a Gaussian-blurred gray edge. The edge must retain the same alpha coverage while linearRGB produces a brighter encoded channel.
- These cases extend the prior L242 mask/group-opacity checks into an actual filter → mask/clip target pipeline, and complement the existing unit-level filter color-space conversion tests.

No production change is made in this slice: the tests first establish externally observable composition and interpolation behavior. Go execution and independent renderer comparison remain pending; source-level test additions are not acceptance evidence.

Next L244: inspect CSS `mask-type` presentation-property parsing, inheritance, and precedence (attribute versus stylesheet/class/inline style); add public-render cases for inherited alpha/luminance modes and explicit child overrides. Also audit default mask region and content-unit behavior at negative/oversized boundaries, and add reference vectors for mask/filter/clip ordering where the normative model requires isolation.


### L244 — mask-type presentation attribute and inline-style cascade (2026-12-16)

Added `mask_type_presentation_style_cascade_render_test.go` with public `Render` pixel assertions for:
- `mask-type="luminance"` presentation-attribute behavior using opaque black mask content;
- inline `style="mask-type: luminance"` overriding a presentation attribute of `alpha`;
- inline `style="mask-type: alpha"` overriding a presentation attribute of `luminance`;
- explicit inline luminance behavior in the reverse declaration arrangement.

The vectors exercise the renderer's existing `styleProperty` resolution path (inline declarations before presentation attributes) and the mask renderer's default-to-luminance handling. This increment does not establish stylesheet selector matching or full CSS cascade support; the repository currently resolves inline style declarations and presentation attributes in this path.

Status: regression source committed directly to `main`; Go execution and independent browser/reference rendering remain pending.

Next L245: cover mask-type inheritance from a mask element into mask content where applicable, initial/inherit/unset handling, malformed/unsupported values, and default mask region boundaries (negative offsets and oversized extents) for both `objectBoundingBox` and `userSpaceOnUse`. Keep stylesheet selector support explicitly separate from inline style support.


### L245 — mask region negative offsets and oversized extents (2026-12-16)

Added `mask_region_negative_oversized_bounds_render_test.go` with public-render pixel checks:
- `maskUnits="objectBoundingBox"` accepts negative x/y offsets and width/height above 100%, while objectBoundingBox mask content still paints the target interior.
- `maskUnits="userSpaceOnUse"` applies an explicitly negative x origin and finite width as a real region boundary; target pixels inside the region remain visible and pixels beyond its right edge are clipped.
- Transparent pixels outside the masked targets remain transparent.

This is a focused region-boundary pair, not exhaustive coverage of percentages, transforms, default regions, or every combination of `maskUnits` and `maskContentUnits`. Runtime execution and independent SVG renderer comparison remain pending.

Next L246: expand mask region tests to percentage resolution on non-square viewports, transformed targets, fractional/outward-rounded boundaries, and omitted x/y/width/height defaults for both coordinate systems. Add inheritance and CSS-wide keyword cases for mask-type only where the SVG/CSS property model defines them; do not infer stylesheet selector support from inline style tests.


### L246 — userSpaceOnUse percentage mask region on non-square viewport (2026-12-16)

Added `mask_region_user_space_percentage_viewport_test.go` with a 40×20 viewport and a target extending beyond a percentage-defined mask region. Pixel assertions verify that x/width percentages resolve against viewport width while y/height percentages resolve against viewport height, retaining the interior and clipping all four exterior sides.

This covers one non-square viewport percentage vector. Transformed targets, fractional edge rounding, omitted-attribute defaults, and objectBoundingBox percentage transforms remain open. Go execution and independent renderer parity are pending.

Next L247: cover transformed target geometry with userSpaceOnUse mask regions, including translation, non-uniform scale, and rotation; verify region clipping in device space and avoid conflating target transform with percentage basis.


### L247 — userSpaceOnUse mask region with translated target (2026-12-16)

Added `mask_region_user_space_target_translation_render_test.go`. A target rectangle translated in its local transform is masked by a finite userSpaceOnUse region. Pixel checks require the region to follow the target's transform, preserve the overlap, clip the transformed target beyond the region, and leave the untransformed source position transparent.

Source inspection confirms the mask path composes the incoming transform with the target transform for the region matrix, and separately composes the same target transform for mask content. This is one translation vector only; scale, rotation, nested transforms, and transformed percentage bases remain open. Go execution and independent browser/reference rendering remain pending.

Next L248: add non-uniform scale and rotation vectors for userSpaceOnUse mask regions, then inspect fractional transformed bounds and outward rounding at device-pixel edges. Include nested transform composition and explicitly document any unsupported transform combinations.


### L248 — userSpaceOnUse mask region with non-uniform target scale (2026-12-16)

Added `mask_region_user_space_nonuniform_scale_render_test.go`. A finite userSpaceOnUse mask region is applied to a target with translation plus non-uniform scale. Pixel checks cover the transformed overlap, clipping beyond the transformed region, and absence at the original untransformed source position.

This is a scale/translation vector, not rotation coverage. Source inspection shows the current region is transformed by mapping its four corners and reducing them to an axis-aligned device-space rectangle. That approach requires a separate rotation conformance check because a rotated region's true quadrilateral is not equivalent to its axis-aligned bounding box. Rotation geometry must not be claimed conformant until fixed or proven equivalent for the applicable SVG processing model.

Go execution and independent renderer parity remain pending.

Next L249: add a rotation-specific reference vector to expose whether region clipping is incorrectly widened to an axis-aligned bounding box; if confirmed, replace rectangular approximation with point-in-transformed-region coverage while preserving clipping bounds as an optimization. Add fractional edge samples and retain the scale regression.


### L249 — rotated userSpaceOnUse mask region quadrilateral (2026-12-16)

Added `mask_region_user_space_rotation_quadrilateral_render_test.go` to distinguish the true rotated mask-region quadrilateral from its axis-aligned bounding box. The vector checks one sample inside the rotated region and another sample that lies inside the AABB but outside the quadrilateral.

The regression exposed a real production issue: the renderer previously used only the transformed region's AABB for pixel inclusion, which could leak mask coverage into the corners outside a rotated/skewed region. Updated `engine.go` to invert the composed region matrix and test each candidate pixel center in normalized region coordinates. The AABB remains only a cheap rejection/iteration bound; singular or non-finite transforms safely produce no region coverage.

L249 implementation and regression source are committed, but Go execution and independent renderer comparison remain pending. Fractional boundary antialiasing and rotation parity are not yet established.

Next L250: add fractional transformed-region edge vectors and nested transform composition; review pixel-center inclusion versus SVG edge coverage and implement coverage antialiasing if reference output requires it. Add rotated non-square regions and skew where supported.


### L250 — fractional userSpaceOnUse mask-region edge coverage (2026-12-16)

Added `mask_region_user_space_fractional_edge_coverage_render_test.go`. The public-render vector uses a fractional horizontal region boundary (x=2.25, width=4.5) and checks full interior coverage, zero exterior coverage, and approximately 3/4 alpha on both partially covered edge pixels.

Updated `engine.go` to estimate transformed mask-region pixel coverage with a deterministic 4×4 subpixel grid. Each sample is inverse-transformed into normalized region coordinates; the resulting coverage fraction multiplies the mask alpha. The transformed AABB remains an iteration bound only. This improves fractional and rotated boundary behavior, but 4×4 sampling is an approximation rather than an analytic coverage solution; higher-quality reference parity and performance impact remain to be measured.

Status: implementation and regression source committed directly to main. Go tests and independent renderer comparison have not been run.

Next L251: add nested transform composition and rotated non-square region vectors; compare edge coverage against an independent SVG renderer, assess 4×4 sampling quality/performance, and consider adaptive or analytic coverage if discrepancies justify it.


### L251 — nested transforms and rotated non-square mask regions (2026-12-16)

Added two public-render regression sources:

- `mask_region_user_space_nested_transform_render_test.go`: combines an ancestor group translation with a target-local translation and checks the composed userSpaceOnUse mask region in device space.
- `mask_region_user_space_rotated_non_square_render_test.go`: exercises a 8×3 region rotated around an explicit center and distinguishes an interior sample from a sample inside the transformed AABB but outside the actual quadrilateral.

Hardened the L250 sampling implementation in `engine.go`: replaced the locally expanded determinant/inverse calculation with the shared scale-normalized `newAffineInverse` helper and its checked point mapping. This avoids duplicating fragile affine inversion math and handles highly anisotropic coefficients more safely.

The deterministic 4×4 coverage estimate remains approximate. Go tests, independent renderer parity, skew coverage, and sampling performance have not been run/measured.

Next L252: add skew and nested non-commuting transform-order vectors, exercise nearly singular but valid matrices and large anisotropic scales, and establish external reference images/pixel tolerances before tuning the sample grid.


### L252 — skewed mask quadrilaterals and affine inverse stability (2026-12-16)

Added `mask_region_user_space_skew_inverse_stability_test.go`:

- Public `Render` coverage for a `skewX(30)` userSpaceOnUse mask region, including a pixel in the transformed AABB but outside the actual skewed quadrilateral.
- Direct affine-inverse round-trip vectors for a highly anisotropic finite matrix and a nearly singular but invertible matrix.

No production change was justified by source inspection in this increment. These are committed test sources; Go execution and external renderer comparisons remain pending. The fixed 4×4 sampling grid still provides only a discrete approximation, not analytical edge coverage.

Next L253: add non-commuting ancestor/target transform equivalence tests (nested transform list versus one composed matrix), exercise skew combined with rotation, and establish executable reference-renderer pixel comparisons. Also inspect the mask path's iteration bounds and avoid scanning full-size intermediate surfaces when only a small region is active.


### L253 — non-commuting transforms and bounded mask work (2026-12-16)

Added `mask_region_user_space_noncommuting_transform_equivalence_test.go`. It compares public `Render` output for nested `translate + rotate` on an ancestor followed by target `skewX` against a single matrix produced by the repository's transform parser and matrix multiplication. This explicitly exercises non-commuting composition order in the Mask path.

Optimized `engine.go` so mask-region coverage evaluation and final masked compositing iterate only the clipped transformed-region rectangle, rather than scanning the full destination bounds. Mask content outside the active region is irrelevant to the result and is no longer cleared in a full-surface pass. Intermediate surfaces are still allocated at destination size and the masked target itself is still rendered over its normal surface; this increment reduces CPU pixel-loop work, not peak allocation size.

Go test execution, reference-renderer parity, and performance benchmarks remain pending. Next L254: add mixed rotate/skew and nested viewport cases, inspect whether mask intermediate allocation can safely use a bounded origin-aware surface, and build deterministic performance benchmarks for small masks on large canvases.


### L254 — bounded mask intermediates and small-region benchmark (2026-12-16)

Changed the userSpaceOnUse Mask path in `engine.go` to allocate both the target layer and mask layer using the clipped transformed `region` bounds instead of the full destination bounds. Go's `image.RGBA` retains the rectangle's non-zero origin, so existing device-space coordinates and `PixOffset` calls remain valid while temporary pixel-budget consumption scales with the active region.

Added `mask_region_user_space_bounded_surface_render_test.go` to verify inside/outside pixels for a small mask whose origin is non-zero on a 64×48 canvas. Added `mask_region_user_space_benchmark_test.go` for a repeatable 512×512 canvas / 16×16 mask benchmark with allocation reporting.

The benchmark has been added but not executed; no measured allocation or latency improvement is claimed. Go tests and independent renderer parity remain pending. Next L255: cover rotated/skewed bounded surfaces with fractional origins, exercise nested clip/filter content against the reduced destination bounds, and compare benchmark allocations with a recorded baseline.


### L255 — rotated/skewed bounded surfaces with nested SVG viewport (2026-12-16)

Added `mask_region_user_space_bounded_nested_viewport_render_test.go`. The public `Render` regression compares a nested translate/rotate plus skew transform against its equivalent composed matrix while the mask content includes a nested SVG viewport with opacity. This specifically exercises rendering descendants into the non-zero-origin bounded mask intermediate.

The L254 large-canvas/small-mask benchmark remains unexecuted; Go tests and independent renderer parity are still pending. L256: add bounded-surface cases combining nested clipPath and filter descendants, then validate clipping and filter expansion at region edges before considering further allocation changes.


### L256 — nested ClipPath + Filter inside bounded Mask (2026-12-16)

Added `mask_region_user_space_bounded_clip_filter_render_test.go`. The public `Render` regression places a filtered rectangle inside a clipped group within a small, non-zero-origin userSpaceOnUse Mask. It checks that the shifted filtered content remains clipped to the ClipPath and that pixels beyond the Mask region remain transparent.

No production changes were made in this increment: the existing bounded destinations are passed through the ClipPath and Filter render paths, and this test records the expected interaction. Go test execution and independent renderer parity remain pending. L257: add rotated/fractional region-edge cases for the same nested ClipPath/Filter combination, inspect filter expansion behavior at the Mask boundary, and add a regression for nested filter output that reaches the edge.


### L257 — fractional transformed Mask edges with nested ClipPath and Filter (2026-12-16)

Added `mask_region_user_space_bounded_fractional_clip_filter_render_test.go`. The public-render regression compares nested translate/rotate plus skew against the equivalent composed affine matrix while a fractional userSpaceOnUse Mask contains both a ClipPath and an offset Filter. It also requires partial-alpha edge pixels and opaque interior pixels, so transform equivalence alone cannot pass with an entirely empty result.

Status: **Implemented — unverified**. The fixture is authored but not executed; no independent browser/reference-renderer comparison is claimed. L258 will inspect Filter primitive input/output expansion at bounded Mask edges, especially whether source pixels outside the final Mask region can contribute to filtered pixels inside it, and add a focused regression before changing allocation bounds.


### L258 — preserve Filter source outside the final bounded Mask region (2026-12-16)

Source audit found an ordering defect in the bounded Mask optimization: Filter SourceGraphic was being rasterized into the already-clipped Mask-region surface. A Filter such as `feOffset` can legitimately move source pixels from just outside the final Mask region into it, so clipping the source surface before Filter evaluation loses required input pixels.

Added `mask_region_user_space_bounded_filter_expansion_render_test.go`, where a clipped source pixel immediately outside the Mask region is shifted into the region and must become visible. Updated `engine.go` with a conservative correctness fallback: ordinary Mask content continues to use bounded intermediates, but when the target subtree or Mask-content subtree contains a Filter, the intermediate surfaces retain destination bounds so Filter input is available before final Mask-region clipping.

Status: implementation and regression committed, **unverified**. No Go test execution or independent renderer comparison is claimed. The fallback deliberately prioritizes correctness over the bounded-allocation optimization for Filter-containing Mask subtrees. L259 will audit whether Filter influence bounds can be computed safely to recover bounded allocations without truncating SourceGraphic, including offsets, blur, morphology, and nested Filter chains.


### L259 — Filter influence audit: blur, morphology, and nested chains (2026-12-16)

Added `mask_region_user_space_bounded_filter_influence_render_test.go` with public Render regressions for Gaussian blur spreading clipped SourceGraphic from immediately outside a userSpaceOnUse Mask region into the region, morphology dilation doing the same, and two nested feOffset Filter applications moving source pixels into the region. Each case also checks that output outside the final Mask region remains transparent.

The audit retains the conservative destination-sized intermediate fallback introduced in L258 for any Mask target/content subtree containing a Filter. A generally safe smaller allocation requires backward propagation of required input regions through every primitive's input graph, named results, explicit primitive subregions, filter region, and nested filter references. A simple maximum-offset/blur-radius estimate is not sufficient: named inputs and multi-input primitives can widen dependencies, while each primitive's own subregion clips its output. No speculative bound reduction is made in this increment.

Status: regression sources and audit plan committed; **unverified** pending Go test execution and independent renderer comparison. L260 will map primitive dependency expansion rules (offset, Gaussian blur, morphology, convolution, displacement, lighting, merge, and named results) and introduce a conservative region-analysis helper only where the dependency can be proven safe. Destination-sized fallback remains the correctness baseline.


### L260 — conservative Filter primitive input-bound analysis foundation (2026-12-16)

Added `filterPrimitiveRequiredInputBounds` in `filter.go` and focused unit tests in `filter_primitive_required_input_bounds_test.go`. The helper computes backward-required device-space input bounds for the currently provable single-input geometric primitives: feOffset (including signed/fractional and affine-transformed vectors), feGaussianBlur (using the renderer's ceil(3σ) kernel support), and feMorphology (outward-rounded support radii). It returns an explicit unsupported result for primitives whose dependency graph or sampling semantics are not yet modeled, rather than guessing.

The helper is intentionally not wired into Mask intermediate allocation yet. Correct integration must also reverse-walk primitive result references, named results, multi-input unions, explicit primitive subregions, and filter-region clipping. The L258 destination-sized fallback remains unchanged, so this increment does not trade correctness for memory reduction.

Status: helper and unit-test sources committed directly to `main`; **unverified** pending Go test execution. L261 will extend dependency analysis for feConvolveMatrix and feDisplacementMap, then model input/result graph traversal and explicit subregion clipping before any production allocation changes.


### L261 — convolution and displacement dependency bounds (2026-12-16)

Extended `filterPrimitiveRequiredInputBounds` with conservative primary-input bounds for feConvolveMatrix and feDisplacementMap.

- Convolution analyzes kernel dimensions, targetX/targetY, kernelUnitLength, and the active affine linear transform. It includes a one-pixel sampling fringe for fractional bilinear kernel positions. `edgeMode=wrap` and `edgeMode=duplicate` deliberately remain unsupported because their source dependency can span the entire input surface; only `edgeMode=none` has a local bound.
- Displacement bounds the SourceGraphic input by half the absolute scale plus a one-pixel bilinear sampling fringe. Its map input is sampled at output coordinates, exposed separately by `filterPrimitiveSecondaryInputBounds` as exactly the requested output rectangle.

Added unit tests for odd/even kernel geometry, fractional kernelUnitLength under rotation, global convolution edge modes, positive/negative/fractional displacement scales, invalid values, and the secondary map input.

This remains analysis-only and is not wired into Mask allocation. Filter graph traversal, named results, primitive subregions, and filter-region clipping are still required before a smaller allocation can be proven safe. Destination-sized Filter fallback remains unchanged.

Status: implementation and test sources committed directly to `main`; **unverified** pending Go test execution. L262 will add feDropShadow's union of direct and blurred/offset dependencies, then introduce a reverse traversal model for primitive result inputs and named results without reducing allocations yet.


### L262 — feDropShadow dependency bounds (2026-12-16)

Added a conservative primary-input dependency calculation for `feDropShadow`. The renderer first extracts SourceAlpha, blurs it, offsets the shadow, applies flood color/opacity, and composites the original input over the shadow. Therefore the required input is the union of (a) the direct output rectangle and (b) the inverse-offset, blur-expanded shadow source rectangle.

The analysis applies the active affine linear transform to both offset vectors and anisotropic blur support, uses the renderer's `ceil(3σ)` Gaussian kernel radius, and preserves the default dx/dy values. Invalid values and excessive blur/offset geometry are rejected or left unsupported rather than producing unsafe integer rectangles.

Added tests for default offsets, negative offsets, zero blur, anisotropic blur under rotation, and invalid geometry.

This remains analysis-only. The next step is reverse dependency graph traversal across `in`, `in2`, `result`, and `feMergeNode` inputs, including the renderer's forward/unresolved-reference fallback semantics. Allocation remains destination-sized until that graph and primitive subregion clipping are fully modeled.

Status: implementation and test sources committed to `main`; Go test execution is pending. L263 will introduce a separately testable reverse dependency planner for the existing filter input graph, initially without production allocation changes.


### L263 — filter dependency graph and reverse traversal (2026-12-16)

Added a pure, testable dependency planner that resolves primitive inputs in execution order without changing renderer behavior or allocation.

- Tracks named `result` producers only after their primitive has executed, matching the current renderer's lookup semantics.
- Handles omitted primary inputs and `feMergeNode` inputs as the immediately preceding result.
- Handles omitted secondary inputs as SourceGraphic, while unresolved/forward secondary references fall back to the immediately preceding result, matching the current `lookup()` implementation.
- Handles unresolved/forward primary references as the preceding result.
- Models the built-in inputs SourceGraphic, SourceAlpha, BackgroundImage, BackgroundAlpha, FillPaint, and StrokePaint as external dependency edges.
- Skips metadata/title/desc and `display:none` primitives; input-independent feFlood, feImage, and feTurbulence have no input edges.
- Adds reverse traversal from a requested output primitive, returning the transitive set of input edges including multi-input feBlend/feComposite/feDisplacementMap and each feMergeNode input.

Added tests for named result chains, default inputs, forward/unresolved references, secondary-input fallback, feMerge multi-inputs, display:none skipping, independent primitives, reverse transitive traversal, and invalid indices.

This graph is deliberately not wired to pixel-bound propagation or allocation. The next step is to attach per-edge requested output regions and propagate them backwards through primitive-specific influence functions, unioning multi-input requirements and clipping only after explicit primitive/filter subregions are modeled.

Status: source and tests committed directly to `main`; Go test execution remains pending. Destination-sized Filter intermediate allocations remain unchanged.


### L264 — reverse primitive input-region propagation (2026-12-16)

Extended dependency edges with their input slot (`in`, `in2`, or `merge`) so spatial analysis can distinguish the primary image from secondary displacement/blend/composite inputs.

Added `svgFilterRequiredPrimitiveInputRegions`, an analysis-only reverse walk that:
- Starts with a requested output rectangle for a selected primitive.
- Propagates through earlier named-result producers in reverse execution order.
- Applies existing primary-input influence bounds for supported primitives, including offset, blur, morphology, convolution, displacement primary input, and drop shadow.
- Uses pointwise output-coordinate requirements for feBlend/feComposite inputs and feMergeNode inputs.
- Uses the displacement secondary-input bounds for feDisplacementMap `in2`.
- Unions multiple consumer requirements at shared producers.
- Retains external source requirements under key `-1` (the current API aggregates built-in source kinds).
- Returns `ok=false` for primitives/slots without a proven finite local bound, requiring conservative full-region fallback.

Tests cover an offset → blur → blend chain, external SourceGraphic bounds, unsupported primitive fallback, and input-independent feFlood. This remains analysis-only: no renderer allocation or clipping behavior changes. Primitive Subregion and Filter Region clipping are still not incorporated, so destination-sized intermediate allocations remain mandatory.

Status: source/tests committed directly to `main`; Go tests have not been run. Next: model primitive subregion clipping and filter-region clipping as separate stages, then validate nested filter/group transforms before considering allocation changes.


### L265 — filter and primitive subregion clipping in reverse analysis (2026-12-16)

Added `svgFilterRequiredPrimitiveInputRegionsClipped` to compose the existing filter-region resolver (`filterUnits`) and primitive-region resolver (`primitiveUnits`) with L264 reverse dependency propagation.

- Resolves the filter region in the active viewport and target coordinate system.
- Resolves the selected output primitive's explicit/default subregion using the existing geometry and transform-aware implementation.
- Intersects the caller's requested output with the primitive subregion, filter region, and viewport before propagating dependencies.
- Treats an empty intersection as a valid no-work result instead of attempting to propagate an empty rectangle.
- Resolves every primitive's input-derived default subregion in execution order, mirroring renderer currentRegion/resultRegions bookkeeping; partial x/y/width/height inheritance therefore uses the correct named, current, built-in, or multi-input source regions.
- Does not change renderer allocation, clipping, or raster output.

Added tests for simultaneous filter/primitive clipping and empty clipped output. Existing primitive-region tests cover userSpaceOnUse/objectBoundingBox, partial attributes, percentages, transformed coordinates, and fractional outward rounding.

Status: committed directly to `main`; Go tests have not been run. The analysis remains disconnected from production allocation. Next: audit nested filter/Group/use transforms, nested SVG viewport clips, and unsupported dependency primitives before considering renderer integration.


### L266 — per-primitive producer subregion propagation (2026-12-16)

Completed the missing graph-to-region connection for the analysis path.

- Resolve every renderable primitive in execution order, skipping descriptive and `display:none` children exactly as the renderer does.
- Compute each primitive's default region from `filterPrimitiveInputRegion`, using the current producer region and named `resultRegions`; this preserves built-in input, unresolved/forward-reference fallback, explicit empty named result, and multi-input union semantics.
- Store each producer's resolved output subregion and intersect reverse-propagated input requests with that producer's subregion. External inputs are bounded by the Filter Region.
- Add graph-level tests for a named-result → offset chain, two independent named producers feeding `feMerge`, and the same producers feeding `feBlend`.

No production rendering/allocation behavior changed. Tests are committed but Go tests have not been run.

Next phase L267: audit nested Filter/Group/`use` transforms, nested SVG viewport clipping, unsupported primitives and secondary inputs; add conservative-fallback tests and compare analysis output with renderer subregion behavior. Keep allocation integration blocked until that audit is complete.


### L267 — nested transform composition and conservative dependency fallback (2026-12-16)

Extended the analysis-only audit with two focused regressions in `filter_dependency_plan_test.go`:

- A bounded `feFlood` region under an enclosing affine transform plus a target-local transform. The expected device-space region verifies that the region resolver composes the outer viewport/group/use matrix with the target transform before clipping.
- An `feTile` producer feeding a secondary-input `feBlend`. Since tile repetition may depend on the full source subregion, reverse propagation must return `ok=false` and preserve the conservative full-filter-region fallback rather than inventing a local bound.

This is a bounded transform/fallback slice, not a complete nested viewport audit. The analysis remains disconnected from renderer allocations. It does not establish that the actual renderer's nested SVG viewport clipping and nested filter/group/use transform stacks are equivalent.

Status: regression sources committed directly to `main`; Go tests have not been run. Next L268: audit nested SVG viewport clip composition and filter transform propagation through nested `svg`, `g`, and `use`; add paired Render-versus-analysis fixtures for translation, rotation, non-uniform scale, and shear. Keep allocation integration blocked until those comparisons and unsupported secondary-input cases are complete.


### L268 — nested SVG viewport overflow and Filter output boundary (2026-12-16)

Added `filter_nested_svg_viewport_render_test.go` with public-`Render` coverage for a Filter whose output extends beyond a nested `svg` viewport.

- The default nested viewport overflow clips Filter output at the viewport boundary.
- Explicit `overflow="visible"` allows the same Filter output to extend beyond that nested viewport, while remaining constrained by the outer destination.
- Pixel assertions cover the viewport interior, each tested exterior edge, and the visible-overflow control.

This verifies one axis-aligned nested viewport boundary only. It does not establish parity for rotated/skewed viewport clips, non-commuting parent/target transforms, `use`-instantiated nested viewports, or Mask/clip ordering. The test is committed but has not been executed; no renderer or allocation behavior was changed.

Next: add paired public-`Render` cases for transformed nested viewports and transformed `use` instances, then audit Filter output crossing Mask and clipPath boundaries. Keep destination-sized Filter intermediates until all supported dependency paths and clipping boundaries have explicit tests or conservative fallback.


### L269 — transformed nested SVG viewport Filter boundary (2026-12-16)

Extended `filter_nested_svg_viewport_render_test.go` with a translated nested-viewport variant. The same Filter output is checked against the translated viewport in both default overflow and `overflow="visible"` modes. The assertions distinguish a point outside the untransformed viewport but inside the translated one, and a point beyond the translated viewport edge.

This is a translation-only public-`Render` regression. Rotation, skew, non-uniform scale, `use`-instantiated nested viewport Filter output, and independent renderer parity remain open. The test is committed but not executed. No production rendering or allocation code changed.

Next: add a non-commuting parent/child transform case with a rotated nested viewport, then combine nested viewport clipping with Mask and clipPath on the same filtered target. Keep full destination-sized Filter intermediates until the transform and clipping matrix is validated.


### L270 — rotated nested SVG viewport Filter boundary (2026-12-16)

Added `TestSVGFilterOutputRespectsRotatedNestedViewportOverflow` to exercise a non-square nested SVG viewport rotated by 90 degrees around its center. The test checks a pixel inside the rotated viewport, a pixel outside its rotated boundary under default overflow, and the same exterior pixel with `overflow="visible"`.

This adds a targeted rotation case alongside the earlier translation case. It does not establish arbitrary-angle rotation, skew, non-uniform scale, non-commuting ancestor transforms, or `use`-instantiated viewport behavior. The test is committed but has not been executed; no production rendering or allocation code changed.

Next: test a rotated nested viewport under a transformed parent and add a Filter + Mask + clipPath boundary composition fixture. Keep destination-sized Filter intermediates until these clipping/transform combinations and conservative fallbacks are verified.


### L271 — rotated nested viewport under transformed parent (2026-12-16)

Added `TestSVGFilterOutputRespectsRotatedNestedViewportUnderTranslatedParent`. It composes a parent-group translation with a 90-degree nested-viewport rotation and checks Filter output at an interior pixel and beyond the transformed viewport boundary. The same exterior pixel is checked with `overflow="visible"` as a control.

This is a targeted parent-translation plus child-rotation composition. It does not yet prove arbitrary non-commuting affine stacks, skew, non-uniform scaling, or `use`-instantiated nested viewport behavior. Test source is committed but not executed. No production rendering or allocation code changed.

Next: add a non-commuting parent rotation/child translation case and verify Filter output with Mask and clipPath applied to the same nested-viewport target. Retain conservative full-region behavior until the combined matrix is validated.


### L272 — non-commuting nested viewport transforms (2026-12-16)

Added `TestSVGFilterOutputRespectsNonCommutingNestedViewportTransforms`, composing a parent-group rotation with a child nested-SVG translation before applying the nested viewport clip. The test checks an interior pixel, an exterior pixel under default overflow, and the same exterior pixel with `overflow="visible"`.

This is one targeted transform-order fixture; it does not establish arbitrary affine composition, skew, non-uniform scale, or `use`-instantiated nested viewport behavior. Test source is committed but not executed. No production rendering or allocation code changed.

Next: add Filter + Mask + clipPath composition at a transformed nested viewport boundary, then compare transformed `use` instances against direct nested SVG rendering. Keep conservative full-region Filter behavior until these cases are verified.


### L273 — Filter, Mask, and clipPath at a nested viewport boundary (2026-12-16)

Added `TestSVGFilterMaskAndClipComposeAtNestedViewportBoundary`, a public-`Render` fixture in which a Filter flood is constrained by a user-space Mask, a user-space clipPath, and a nested SVG viewport. Pixel assertions distinguish the shared visible intersection from pixels excluded by the clipPath, the Mask/clip intersection, and the outer nested viewport.

This is a targeted axis-aligned composition fixture. It does not establish transformed Mask/clip coordinate mapping, luminance-mask edge behavior, clip-rule coverage, or all SVG effect-ordering cases. The source is committed but not executed; no production behavior change is claimed.

Next: add transformed ancestor and nested viewport variants, then compare direct nested SVG rendering with equivalent `use`-instantiated content. Continue auditing mask region/content units and clipPath reference/coordinate semantics independently.


### L274 — translated ancestor with nested viewport effects (2026-12-16)

Added `TestSVGFilterMaskAndClipComposeAtTranslatedNestedViewportBoundary`, reusing the Filter + user-space Mask + user-space clipPath composition under a translated ancestor group. The Render-level assertions check that the shared visible intersection and representative clip, mask/clip, and nested-viewport exclusions move with the ancestor transform.

This is a targeted translation-only ancestor case. Rotation, skew, non-uniform scale, transformed mask content units, and direct-versus-`use` parity remain open. Test source is committed but not executed; no production behavior change is claimed.

Next: cover a rotated ancestor for the same effect stack, then compare direct nested SVG rendering with equivalent `use` instances.


### L275 — rotated ancestor with nested viewport effects (2026-12-16)

Added `TestSVGFilterMaskAndClipComposeAtRotatedNestedViewportBoundary`, composing Filter output, a user-space Mask, a user-space clipPath, and a nested SVG viewport beneath a 90-degree rotated ancestor group. Pixel assertions cover an interior point in the transformed intersection, a point excluded by the transformed clipPath, and a point beyond the rotated nested viewport.

This is one right-angle rotation fixture; it does not establish arbitrary-angle raster edge behavior, skew/non-uniform scaling, all mask coordinate-unit combinations, or direct-versus-`use` parity. Test source is committed but not executed. No production rendering code changed.

Next: verify direct nested SVG versus equivalent `use`-instantiated content under the same effect stack, then expand mask region/content unit combinations and clipPath coordinate semantics.


### L276 — direct versus `use` nested SVG effect parity (2026-12-16)

Added `TestDirectAndUseNestedSVGFilterMaskClipRenderingParity`. The fixture renders the same nested SVG effect stack directly and through a symbol instantiated with `<use>`, then compares corresponding pixels across the complete nested viewport. The stack combines Filter output, a user-space Mask, and a user-space clipPath.

This is a targeted parity fixture for a 1:1 symbol viewport mapping. It does not cover transformed `<use>`, non-uniform symbol scaling, `preserveAspectRatio` variants, or all mask/clip coordinate units. Test source is committed but not executed; no production behavior change is claimed.

Next: extend parity to transformed `<use>` and alternate symbol/viewBox mappings, then broaden mask and clip coordinate-unit combinations.


### L277 — transformed `use` and non-default symbol viewBox parity (2026-12-16)

Added `TestTransformedUseNonDefaultSymbolViewBoxMatchesDirectNestedSVGEffects`. The fixture compares the full corresponding viewport pixels for direct nested SVG content and a translated `<use>` instance of a symbol whose `viewBox` (12×4) maps into an 8×6 viewport using `xMidYMid meet`. Both paths retain the Filter + user-space Mask + user-space clipPath effect stack.

This verifies one non-1:1 symbol viewport mapping with a translation transform; it does not cover rotation/skew, non-commuting transforms, `slice` alignment, symbol geometry overrides, or all mask/clip units. The test is committed but not executed. No production behavior change is claimed.

Next: test non-commuting affine transforms on `use`, then `preserveAspectRatio="slice"` and symbol width/height overrides. Do not optimize Filter intermediate allocation based on unexecuted fixtures.


### L278 — non-commuting affine transforms in direct/use parity (2026-12-16)

Added `TestNonCommutingAffineUseMatchesDirectNestedSVGEffects` to the existing nested-SVG symbol parity test file. It compares direct nested SVG content with a symbol instantiated through `<use>` under a transform list combining rotation, skew, and translation. The non-1:1 viewBox mapping and Filter + user-space Mask + user-space clipPath stack remain in the fixture.

The test source is committed but not executed. It is targeted coverage only and does not establish arbitrary affine transform origins, reflection, non-uniform scaling, `preserveAspectRatio="slice"`, or symbol geometry override behavior. No production rendering change is claimed.

Next: add `slice` parity with edge alignments, then symbol width/height override cases. Execute the accumulated nested SVG/use tests before considering renderer optimizations.


### L279 — symbol/use slice alignment parity (2026-12-16)

Added `TestUseSymbolViewBoxSliceAlignmentMatchesDirectNestedSVGEffects`. The fixture compares direct nested SVG content and a symbol instantiated with `<use>`, using a non-1:1 12×4 viewBox mapped to an 8×6 viewport with `preserveAspectRatio="xMaxYMax slice"`. It retains the Filter + user-space Mask + user-space clipPath stack and compares corresponding pixels, including the cropped viewport area.

This is one edge-aligned slice fixture, committed but not executed. It does not establish the full preserveAspectRatio alignment matrix, symbol width/height overrides, or transformed slice behavior. No production behavior change is claimed.

Next: add symbol/use viewport width and height override cases, then execute and review the focused nested SVG/use regression suite.


### L280 — symbol geometry defaults and use size overrides (2026-12-16)

Added `TestUseSymbolGeometrySizeDefaultsAndUseOverrides` in `use_symbol_geometry_size_override_test.go`. The symbol declares 4×2 default geometry dimensions and a 2×2 viewBox. One use instance relies on the symbol dimensions; another explicitly overrides them with 6×4. Assertions cover expected red content and transparent pixels outside each viewport.

The test source is committed but not executed. It is targeted coverage only; one-axis overrides, percentage values, zero/negative dimensions, CSS handling, and the full preserveAspectRatio matrix remain open. No production code change or conformance result is claimed.

Next: add width-only and height-only override cases, inspect the symbol/use sizing implementation, and execute the focused test set before changing production behavior.


### L281 — single-axis symbol/use geometry overrides (2026-12-16)

Added `TestUseSymbolGeometrySingleAxisOverridesPreserveOtherSymbolDimension` to `use_symbol_geometry_size_override_test.go`. With symbol defaults of 4×2, the fixture checks a width-only use override (6×2) and a height-only override (4×4), including transparent exterior pixels.

The test is committed but not executed. Percentage dimensions, zero/negative dimensions, CSS-versus-XML geometry handling, and the complete preserveAspectRatio matrix remain open. No production implementation change is claimed.

Next: inspect symbol instantiation sizing and add percentage and zero-size cases; run the focused symbol/use test subset before marking the behavior verified.


### L282 — percentage symbol geometry defaults (2026-12-16)

Added `TestUseSymbolPercentageGeometryDefaultsResolveAgainstContainingViewport`. A symbol with `width="50%" height="50%"` is instantiated without use-level dimensions in a 16×8 outer viewport. The test expects an 8×4 instance at the declared x/y position and checks transparent pixels outside it.

The source is committed but not executed. The percentage reference basis must be verified by running the test; percentage use overrides, nested viewport cases, and zero/negative dimensions remain open. No production behavior change is claimed.

Next: cover zero-size and percentage use overrides, then run the focused symbol sizing suite.


### L283 — zero-sized symbol/use viewport suppression (2026-12-16)

Added `TestUseSymbolZeroWidthOrHeightDisablesInstanceRendering`. It creates separate symbol instances with use-level width=0 and height=0 and checks that both are transparent, while a third instance using symbol defaults remains visible.

The test is committed but not executed. Per SVG 2, zero disables rendering when use width/height affects a referenced symbol viewport. Negative values have different semantics (invalid and ignored) and are reserved for the next increment. No production code change or conformance pass is claimed.

Next: test negative width/height fallback to symbol defaults and fix the use-instance viewport handling if necessary.


### L284 — ignore negative use-level symbol dimensions (2026-12-16)

Production change: added `validUseViewportDimensionOverride` and applied it when copying width/height from a `<use>` element onto the cloned `<symbol>` viewport. Negative or malformed values are ignored, preserving the referenced symbol's declared dimension. Zero remains a valid override and continues to suppress rendering.

Regression test: `TestUseSymbolNegativeDimensionsAreIgnoredAndSymbolDefaultsRemain`, covering negative width and negative height independently. Test source and implementation are committed but unexecuted. Length units beyond supported numeric/percentage parsing still need dedicated coverage.

Next: add percentage use-level overrides (including negative percentage rejection) and nested viewport reference-basis cases; execute the focused tests.


### L285 — percentage use dimensions resolve once (2026-12-16)

Production change: `nestedSVGViewportMatrix` now consumes the viewport width/height already resolved by `nestedSVGViewportSizeInParent`, instead of parsing the same percentage values again against the intermediate dimensions. This avoids double percentage scaling for instantiated symbols and applies consistently to nested SVG viewport sizing.

Regression test: `TestUseSymbolPercentageOverridesResolveOnceAndNegativePercentagesAreIgnored`. It checks 50% use width/height against a 16×8 parent viewport and verifies negative percentage overrides are ignored in favor of the symbol's 4×2 defaults.

The changes are committed but unexecuted. Run the focused symbol/use and nested-SVG viewport suites before treating percentage sizing as verified.


### L286 — percentage x/y positioning on use (2026-12-16)

Production change: the `<use>` render path resolves x/y via the active viewport dimensions, instead of `number()` (which treated values such as `25%` as fallback zero). If the viewport scope is unavailable, the existing transform/destination-based viewport estimate is used.

Regression test: `TestUseSymbolPercentageXAndYResolveAgainstContainingViewport` checks two instances at 25%/25% and 50%/50% in a 16×8 viewport. It checks expected colored pixels and transparent exterior pixels.

The change and test are committed but not executed. SVG 2 states that use x/y add a translate transform and that viewport percentages are measured in the nearest ancestral viewport's user coordinate system. CSS geometry-property cascade and nested viewport/viewBox cases remain open.

Next: add nested SVG + non-default viewBox tests for percentage use x/y and verify viewport-scope propagation.


### L287 — use percentage positioning in nested viewports (2026-12-16)

Added `TestUsePercentagePositionUsesNearestNestedSVGViewBox`. A nested SVG has an 8×4 viewport and a 16×8 viewBox; a symbol use instance at x=50%, y=50% should resolve those percentages in the nested viewport's user coordinate system before the nested viewBox transform is applied. Pixel assertions check the expected lime region and transparent exterior points.

The fixture is committed but not executed. Non-zero viewBox origins, rotated/skewed nested viewport transforms, and CSS geometry-property cascade remain open.

Next: add non-zero viewBox-origin and transformed nested viewport percentage-position cases.


### L288 — percentage use positions with non-zero viewBox origin (2026-12-16)

Added `TestUsePercentagePositionWithNonZeroNestedViewBoxOrigin`. The nested SVG viewport maps `viewBox="10 20 16 8"` into an 8×4 viewport. Its symbol instance uses x=75% and y=275%; these percentages resolve from the viewBox width and height, while the non-zero min-x/min-y values participate in the subsequent viewBox coordinate transform. Pixel assertions check the expected yellow area and representative transparent points.

The regression fixture is committed but not executed. Transformed ancestor/viewports, clipping interactions, and CSS geometry-property cascade remain open.

Next: test percentage use positions with translate/rotate transforms on the nested SVG and an ancestor group.


### L289 — transformed nested viewport and percentage use coordinates (2026-12-16)

Added `TestUsePercentagePositionComposesWithNestedSVGTransform`. The fixture combines a nested SVG `viewBox="10 20 16 8"`, use x=75%/y=275%, `transform="translate(2 1)"` on the nested SVG, and `translate(1 0)` on an ancestor group. Assertions check the resulting red region and transparent exterior points.

The fixture is committed but not executed. Rotation/skew transforms, viewport clipping edges, and CSS geometry-property cascade remain open.

Next: add rotate/skew transform combinations and boundary clipping assertions before testing ordinary referenced SVG width/height behavior.


### L290 — rotate/skew transforms with percentage use positioning (2026-12-16)

Added `TestUsePercentagePositionComposesWithRotateAndSkewTransforms`. It covers percentage-positioned symbol instances under `translate(12 -4) rotate(90)` and `translate(1 0) skewX(10)`, with pixel assertions for expected blue interior samples and transparent exterior samples.

The fixture is committed but not executed. Confirm matrix order, rasterization boundaries, and transform interactions by running the focused test. Nested viewport clipping and ordinary referenced SVG width/height behavior remain next.


### L291 — nested SVG viewport overflow clipping (2026-12-16)

Added `TestNestedSVGViewportClipsOverflowByDefaultAndHonorsVisible`. It verifies default clipping to the exact nested viewport rectangle and verifies that `overflow="visible"` disables that clipping. The renderer's existing `compositeNestedSVGViewport` path is exercised; no production change was needed in this increment.

The test is committed but not executed. Remaining cases: transformed viewport clipping boundaries, explicit `hidden` and `scroll`, and ensuring the root SVG overflow behavior differs from nested SVG behavior.

Next: cover transformed nested viewport clipping and `<use>` references to ordinary graphics elements.


### L292 — width/height on use referencing ordinary graphics elements (2026-12-16)

Added `TestUseWidthAndHeightDoNotResizeReferencedGraphicsElement`. The referenced `<rect>` is 2×2; `<use width="6" height="4">` must not establish a viewport or scale that ordinary graphics target. Its x/y translation still applies. Pixel assertions check the native-size output region and points that would be painted by an incorrect resize.

Inspection confirms that production overrides width/height only for a referenced `symbol` cloned as `svg`; ordinary graphics targets are rendered directly. No production change was needed. The test is committed but not executed.

Next: cover nested `<use>` targets and dimension propagation through use chains.


### L293 — nested use and symbol viewport inheritance (2026-12-16)

Added `TestNestedUsePreservesInnerSymbolViewportAndIgnoresOuterDimensions`. The outer use references a use element stored in defs; that inner use references a symbol with its own viewport. The inner use's x/y and width/height establish the symbol instance, while the outer use contributes only its x/y translation. Outer width/height are ignored because the referenced use element does not establish a viewport. This matches SVG 2's use sizing rule.

No production change was required by the inspected dispatch path. Test committed, not executed.

Next: test percentage dimensions and transform composition across nested use instances.


### L294 — percentage geometry through nested use (2026-12-16)

Added `TestNestedUsePercentagePositionAndSymbolSizeUseContainingViewport`. Outer and inner use x/y percentages resolve against the active containing viewport, and the inner use's percentage width/height size the referenced symbol viewport. The outer use's width/height remain ineffective because its target is another use element. Assertions verify the combined position and symbol dimensions.

Test committed, not executed; no production change required by this case. Next: nested-use transform composition and context paint/style inheritance.


### L295 — transform composition through nested use (2026-12-16)

Added `TestNestedUseComposesOuterAndInnerTransformsInInstanceOrder`. The outer `<use>` has translate plus x/y; its target is another `<use>` with rotate plus x/y; that inner use instantiates a symbol. Pixel assertions cover the expected rotated 2×1 footprint and exclude adjacent pixels. This locks down the order of outer transform, outer instance translation, referenced element transform, and inner instance translation.

No production change made. Test committed, not executed.

Next: nested-use context-fill/context-stroke and inherited style.

### L296 — context paints and inherited style through nested use (2026-12-16)

Added `TestNestedUseInheritsComputedPaintForContextFillAndContextStroke` in `nested_use_context_paint_inheritance_test.go`. An outer `<use>` supplies computed blue fill and red stroke; its referenced target is another `<use>`, which instantiates a symbol whose rectangle uses `context-fill` and `context-stroke`. Pixel assertions distinguish inherited context fill, context stroke, and transparent exterior.

This is a targeted regression fixture, not full nested-use style conformance. It is committed but not executed; no production behavior change is claimed. Next audit the nearest-use context override rule, explicit inner-use paint overrides, paint-server references, and style properties beyond fill/stroke. Then execute the nested-use and context-paint suites.

### L297 — nearest nested-use context paint override (2026-12-16)

Extended `nested_use_context_paint_inheritance_test.go` with `TestNestedUseContextPaintUsesNearestExplicitUsePaint`. The inner referenced `<use>` explicitly sets green fill and yellow stroke while the outer `<use>` supplies blue/red. The symbol's `context-fill`/`context-stroke` paints are expected to resolve from the nearest inner use context.

This fixture is authored but unexecuted. It tests the nearest-use override rule for solid colors only; inherited paint-server references, opacity, CSS cascade, and context frame transforms remain open. Next: audit and test paint-server context references and invalid/cyclic references through nested use.

### L298 — Paint Server context-fill through use (2026-12-16)

Added `TestNestedUseContextFillPreservesGradientPaintServer` to verify that a `<use>` instance supplying `fill="url(#context-gradient)"` makes the referenced symbol's `context-fill` resolve to the gradient rather than degrading to a solid fallback. The fixture samples opposite sides of a horizontal red-to-blue gradient.

The test is authored and committed but not executed. It is an initial objectBoundingBox gradient case; userSpaceOnUse transforms, gradient inheritance, spread methods, stroke context paint servers, and nested use chains remain open. Next: inspect paint-server resolution for context-stroke and add userSpaceOnUse frame tests.

### L299 — context-stroke gradient Paint Server through use (2026-12-16)

Added `TestNestedUseContextStrokePreservesGradientPaintServer`. The use instance supplies a horizontal linear gradient as its stroke; the referenced symbol uses `stroke="context-stroke"`. Pixel samples on opposite sides of the stroked rectangle assert that the paint-server reference survives context propagation and retains its color progression.

The test is authored and committed but not executed. Stroke sampling and paint-server frame behavior still require runtime verification. Next: cover `gradientUnits="userSpaceOnUse"` with a non-identity use transform and compare the expected coordinate frame.

### L300 — userSpaceOnUse context gradient and use translation (2026-12-16)

Added `TestUseContextFillUserSpaceGradientTracksUseTranslation`. A symbol uses `context-fill` while its `<use>` supplies a `gradientUnits="userSpaceOnUse"` linear gradient and a non-zero x/y translation. Samples at the translated left and right edges assert the expected red-to-blue progression. This specifically exercises the distinct user-space transform carried with context paints.

The fixture is committed but not executed; pixel expectations must be confirmed by running the Go test. Next: extend the matrix to nested use and non-identity transforms, then cover context-stroke userSpaceOnUse.

### L301 — nested use and transformed userSpaceOnUse context paint (2026-12-16)

Added `TestNestedUseContextFillUserSpaceGradientPreservesOuterTransform`. An outer use applies translation and non-uniform scaling while referencing a wrapper symbol containing an inner use. The final symbol consumes the inherited gradient through `context-fill`; left, middle, and right pixel samples check opacity and red-to-blue progression. This fixture targets preservation of the originating context's user-space transform across a nested use boundary.

Committed but not executed. The exact expected pixel progression remains subject to runtime confirmation. Next: add the corresponding context-stroke case and test nested transforms with rotation.

### L302 — rotated userSpaceOnUse context gradient (2026-12-16)

Added `TestUseContextFillUserSpaceGradientFollowsRotation`. The `<use>` instance applies a 90-degree rotation with a translation that keeps the referenced symbol inside the viewport. A horizontal userSpaceOnUse gradient is consumed through `context-fill`; top and bottom samples check that its color progression follows the transformed user-space axis. The fixture is committed but not executed, so the chosen sample coordinates and expected direction still require runtime verification.

Next: add the matching context-stroke fixture, then exercise Pattern context paints and validate behavior against the SVG 2 coordinate-system rules.

### L303 — rotated userSpaceOnUse context-stroke (2026-12-16)

Added `TestUseContextStrokeUserSpaceGradientFollowsRotation`. A horizontal path in a referenced symbol receives a userSpaceOnUse gradient through `context-stroke`; a translated 90-degree `<use>` rotates the path into a vertical screen-space stroke. Top and bottom pixel samples assert the red-to-blue progression along the transformed axis. The fixture is committed but not executed; confirm raster coverage, sample coordinates, and paint-server transform semantics at runtime.

Next: cover context-fill/context-stroke with pattern paint servers, including nested use and transformed pattern coordinate frames.

### L304 — nested use preserves Pattern context-fill paint server (2026-12-16)

Added `TestNestedUseContextFillPreservesPatternPaintServer`. An outer `<use>` supplies a userSpaceOnUse Pattern; a wrapper group instantiates a leaf through a nested `<use>`, and the leaf consumes the inherited paint through `context-fill`. Alternating red tile coverage and transparent gaps verify that the Pattern remains a paint server across the nested instance boundary rather than collapsing to a solid fallback. Existing focused fixtures also cover direct context-fill/context-stroke Pattern resolution and Pattern content's reciprocal context paints. This new fixture is committed but not executed.

Next: add the symmetric nested context-stroke Pattern case, then test transformed/nested Pattern coordinate frames and Pattern content that itself references context paints.

### L305 — nested use preserves Pattern context-stroke paint server (2026-12-16)

Added `TestNestedUseContextStrokePreservesPatternPaintServer`. A userSpaceOnUse Pattern is supplied as the outer use's stroke; a nested leaf path consumes it through `context-stroke`. Blue tile coverage and transparent gaps check preservation of the Pattern paint server through the nested instance chain. Committed but not executed; verify stroke rasterization and tile phase by running the test.

Next: exercise nested Pattern paint servers under non-identity transforms, including translated/rotated use instances and Pattern `patternTransform`.

### L306 — translated nested-use context-fill Pattern frame (2026-12-16)

Added `TestNestedUseContextFillPatternTracksTranslatedInstance`. The outer use translates a wrapper/leaf nested-use chain while the inherited context-fill references a userSpaceOnUse Pattern with alternating painted and empty tile regions. Samples in the translated instance verify that Pattern phase remains tied to the appropriate user-space frame. The test is committed but not executed; pixel expectations require runtime confirmation.

Next: add rotated nested-use context-stroke Pattern coverage and non-commuting `patternTransform`/instance transform cases.

### L307 — rotated nested-use context-stroke Pattern frame (2026-12-16)

Added `TestNestedUseContextStrokePatternTracksRotatedInstance`. The outer use rotates a wrapper/leaf nested-use chain by 90 degrees; the leaf's horizontal path consumes a userSpaceOnUse Pattern through context-stroke and becomes vertical in the viewport. Vertical samples check alternating blue tile coverage and transparent gaps. Committed but not executed; verify raster coverage, coordinate frame, and expected phase with Go tests.

Next: add non-commuting `patternTransform` and instance transforms, then cross-check the mixed Pattern units and context-paint content cases.

### L308 — nested Pattern and use transform composition (2026-12-16)

Added `TestNestedUseContextFillPatternComposesPatternAndUseTransforms`. The inherited userSpaceOnUse Pattern applies a non-identity `patternTransform` (translation plus non-uniform scale), the nested use scales the target geometry, and the outer use translates the instance. Painted stripe and transparent-gap samples exercise the combined coordinate mappings. This fixture is committed but not executed; its expected pixels must be confirmed against the renderer and SVG transform-order semantics before treating it as passing.

Next: add a non-commuting rotation/skew case and the equivalent context-stroke fixture; then validate Pattern href inheritance with the same composed transforms.


### L311 — multi-hop Pattern href inheritance and cycle handling (2026-12-16)

Added two end-to-end rendering regressions:

- `TestPatternHrefMultiHopInheritsTransformGeometryAndChildren` compares direct base Pattern rendering with a two-hop `href` chain. The comparison covers inherited tile geometry, user-space content coordinates, child content, and Pattern transform composition.
- `TestPatternHrefCycleTerminatesWithoutPainting` verifies a mutual-reference cycle terminates safely and produces transparent output.

Both fixtures are authored but unexecuted. They do not establish conformance until local Go tests and reference-renderer comparisons are completed. Next: add intermediate/leaf override precedence and validate multi-hop inheritance boundaries against the SVG 2 Pattern element rules.


### L312 — Pattern href 属性覆盖优先级与内容替换（2026-12-16）

新增四项整图像素一致性测试，分别验证中间节点覆盖属性、叶节点覆盖 `patternTransform`、叶节点内容替换继承内容，以及中间节点内容沿后续空节点继承。测试名：

- `TestPatternHrefIntermediateNodeOverridesInheritedAttributes`
- `TestPatternHrefLeafOverridesIntermediatePatternTransform`
- `TestPatternHrefLeafChildrenReplaceInheritedPatternContent`
- `TestPatternHrefMiddleChildrenReplaceBasePatternContent`

测试均为已编写、未执行状态。下一阶段继续验证 Pattern units 和几何属性逐项继承/覆盖，不把未经执行的测试标记为通过。


### L313 — Pattern 坐标系统与几何属性独立继承（2026-12-16）

新增六项整图像素对照测试：

- `TestPatternHrefPatternUnitsOverridesIndependently`
- `TestPatternHrefPatternContentUnitsOverridesIndependently`
- `TestPatternHrefXOverrideDoesNotChangeOtherGeometry`
- `TestPatternHrefYOverrideDoesNotChangeOtherGeometry`
- `TestPatternHrefWidthOverrideDoesNotChangeOtherGeometry`
- `TestPatternHrefHeightOverrideDoesNotChangeOtherGeometry`

覆盖两个 units 属性独立覆盖，以及 x/y/width/height 各自覆盖时其他几何属性仍沿 href 链继承。全部为已编写、未执行状态。下一步补充混合层级组合覆盖、百分比坐标与非法值边界，并根据执行结果决定是否修改生产实现。


### L314 — Pattern multi-hop composition and coordinate-system boundaries (2026-12-16)

Four whole-image parity regressions were added for mixed per-hop overrides, inherited viewBox precedence over patternContentUnits, viewport-relative userSpaceOnUse percentages, and preservation of a fully self-contained Pattern when href is external. All remain unexecuted. Follow-up work must validate these expectations against SVG 2 and a reference renderer before marking the cases conformant.


### L315 — Pattern href fallback and failure boundaries (2026-12-16)

Four whole-image regressions cover missing local targets, self-reference, legacy xlink:href fallback when href is absent, and explicit empty href precedence over xlink:href. The mutual-reference cycle regression remains tracked under L311. These cases are authored but not executed; the resolver's href-presence branch was inspected, not experimentally validated.


### L316 — Pattern geometry boundaries (2026-12-16)

Reference basis: SVG 2 paint servers, Pattern attributes, and object bounding box units. Test equivalence of objectBoundingBox percentage and fractional geometry, allow negative offsets, disable zero-sized tiles, and reject negative dimensions. The new tests are authored but unexecuted. Next inspect viewport percentages and nested viewBox coordinate transforms.


### L317 — Href-inherited percentages in nested viewports (2026-12-16)

Verify that one Pattern definition inherited through href can be sampled in distinct nested SVG viewports without reusing root or previous-viewport percentage geometry. Compare the shared inherited definition against equivalent explicit definitions for each viewport. Related existing evidence includes `pattern_nested_viewport_xy_percent_test.go`, `pattern_nested_viewport_percent_meet_slice_render_test.go`, `pattern_transformed_nested_viewport_percent_render_test.go`, and `pattern_href_multilevel_viewbox_render_test.go`. New test authored, not executed.


### L318 — Reverse-order multi-level viewBox templating (2026-12-16)

Exercise independent nearest-definition resolution when viewBox and preserveAspectRatio are provided by different href nodes in the reverse order from the existing coverage: base provides both, middle replaces viewBox, leaf replaces preserveAspectRatio. Compare rendered pixels with an explicit effective definition. The test is authored, not executed. SVG 2 specifies both attributes as Pattern template attributes and applies preserveAspectRatio to the viewBox-to-tile mapping.


### L319 — Negative Pattern viewBox extents

Per SVG 2 coordinate-system rules, negative viewBox width/height invalidates the viewBox and is handled as absent; zero width/height disables rendering. Implemented negative-extent detection in both pre-rasterized and contextual Pattern tile paths, ensuring invalid viewBox does not suppress Pattern content or incorrectly override patternContentUnits. Added three parity cases (negative width, negative height, contextual content units). Authored; not executed.


### L320 — Pattern preserveAspectRatio value processing

Validate the SVG 2 preserveAspectRatio grammar and initial-value behavior. SVG 2 removed `defer`; the optional meetOrSlice component is ignored for `none`; invalid attribute values use the initial value. Implemented the parser correction and added four regression scenarios. Authored, not executed.


### Test organization — Pattern href family consolidation

Merged 20 narrowly split Pattern href test files into four cohesive files grouped by inheritance, references/fallback/cycles, transforms, and multi-level viewBox behavior. All test function bodies were carried into the consolidated files. This change is organizational, not a claim of expanded conformance. Tests and gofmt were not executed; verify imports/build before marking them passed.


### Test organization — Pattern viewBox slice family

Consolidated 16 slice-specific files into two behavior-oriented files (geometry/composition and rendering/transformed targets). Combined with the preceding Pattern href consolidation, the cleanup reduces 37 fragmented files to 6 files. No test cases were intentionally removed. Execution and formatting verification are pending.

## L321 — feImage data URI scheme normalization (2026-12-16)

Normative slice: URI schemes are case-insensitive. feImage validation already recognized the data: URI scheme through the shared case-insensitive isSVGDataURI helper, but execution used a case-sensitive prefix check. Validation could therefore accept DATA: while raster execution misclassified it as a fragment reference.

Implementation: route execution through the same isSVGDataURI helper used during validation. Add one table-driven public Render regression in the existing filter_image_test.go, covering lowercase, uppercase, and mixed-case scheme spellings. Keep related filter image tests together rather than creating a one-case file.

Status: source and regression committed; Go execution and independent renderer comparison remain pending. Next audit ordinary SVG image and feImage for shared URI-scheme, media-type, percent-encoding, and fragment-resolution consistency without broadening external-resource loading.

### L321 follow-up audit — duplicated feImage execution paths (2026-12-16)

A source-wide audit found seven duplicated feImage execution branches in filter.go. The initial L321 fix had changed only one branch; the remaining seven case-sensitive data: checks would still misclassify uppercase/mixed-case schemes when those execution variants were reached. All seven remaining checks now call isSVGDataURI, matching validation and the first execution path. The regression remains consolidated in filter_image_test.go.

Status: source correction and regression are committed. This is source-level consistency evidence; the Go test suite has not been executed, and each duplicated execution variant has not been independently exercised. Next continue the cross-feature href audit (Gradient, Pattern, use, Marker, ClipPath, Mask), prioritizing presence-based href/xlink precedence and strict same-document fragment handling.

## L322 — use href precedence in background dependency traversal (2026-12-16)

Audit found one secondary traversal that did not follow the renderer's existing SVG 2 use-reference precedence: containerHasDescendantBackgroundFilter treated an empty href as absent and fell back to xlink:href. The geometry and render paths already select XLink only when the unqualified href attribute is absent. Update the background dependency walk to use attribute-presence semantics and add a direct regression in the existing background_filter_inputs_test.go for both present-empty and absent-href cases.

Status: source and regression committed; Go tests and integration rendering remain pending. Continue auditing shared href selection and fragment handling across use, Gradient, Pattern, Marker, ClipPath, and Mask.

## L323 — ordinary image href presence precedence (2026-12-16)

Audit of URI-bearing image elements found drawSVGImage selected xlink:href whenever the trimmed href value was empty. SVG 2 precedence is based on attribute presence: a present href remains authoritative even when empty, and XLink is used only when href is absent. Align drawSVGImage with filterImageHref, use, Gradient, and Pattern. Add a public Render regression in the existing image_element_test.go; the existing XLink-only alternate-prefix test continues to cover fallback when href is absent.

Status: source and regression committed; Go execution remains pending. Continue the href/reference matrix across remaining SVG resource consumers.

## L324 — RFC 2397 data URI header case matrix (2026-12-16)

Extend feImage data URI conformance evidence beyond scheme casing. The decoder normalizes the complete metadata header before checking the data: scheme, MIME type, and ;base64 marker. Add a focused table-driven decoder regression in the existing filter_image_decode_formats_test.go covering lowercase, uppercase, and mixed-case forms of all three tokens. This is a regression/coverage slice; no production behavior change is needed because the parser already normalizes the header.

Status: test source and plan entry committed; Go tests not executed. Next cover MIME parameters and strict payload decoding edge cases, including literal plus preservation and malformed base64, while retaining decoded-size and pixel-budget guards.


## L325 — strict feImage Base64 payload validation (2026-12-16)

RFC 4648 requires rejection of non-alphabet characters and non-zero unused pad bits unless a referring specification explicitly permits liberal decoding. The feImage data-URI decoder previously used Go's permissive StdEncoding.DecodeString, which ignores CR/LF and accepts non-canonical trailing pad bits. It now rejects CR/LF explicitly and uses StdEncoding.Strict(). Added regression cases for CR, LF, non-zero pad bits, misplaced padding, and trailing data in the existing filter_image_decode_formats_test.go. Existing payload size and temporary pixel-budget checks remain in place.

Status: implementation and regression source committed; Go tests not executed. Follow up by auditing the separate embedded ordinary-image Base64 path so both SVG image consumers apply compatible strict decoding without enabling external resources.


## L326 — strict Base64 validation for ordinary SVG image resources (2026-12-16)

The separate embedded ordinary-image path used streaming StdEncoding decoders, which also ignore CR/LF and accept non-canonical pad bits. Align it with L325: reject CR/LF before decoding, use Strict().NewDecoder for raster image inspection/decode, and Strict().DecodeString for embedded SVG documents. Add PNG and SVG data-URI regressions in the existing image_element_test.go. External resources remain disabled; this change only tightens embedded data URI validation.

Status: source and test committed; Go tests not executed. Next audit whether URI percent-decoding, MIME parameter handling, and payload size limits are consistently applied to both ordinary image and feImage paths.


## L327 — feImage MIME parameter conformance matrix (2026-12-16)

The ordinary embedded-image path already has MIME-parameter regression coverage; the feImage-specific data-URI parser did not. Add equivalent coverage to the existing filter_image_validation_test.go for RFC 2397 media-type parameters placed before the terminal ;base64 marker, including mixed/uppercase metadata. Exercise both validation and full decode, and assert temporary pixel-budget release. No parser behavior change is needed: mime.ParseMediaType already handles this valid parameter form.

Status: regression source committed; Go tests not executed. Next compare percent-encoded non-base64 payload handling and ensure plus signs remain literal in URI data, then review parameter parsing across SVG raster and SVG-document data URIs.


## L328 — feImage literal-plus URI payload handling (2026-12-16)

RFC 2397 non-Base64 data is percent-decoded as URI data, not form data. Go url.PathUnescape preserves a literal '+' while QueryUnescape would convert it to a space. Add a regression in the existing filter_image_decode_formats_test.go that builds a valid PNG containing a literal plus byte, percent-escapes all other bytes, and verifies successful decode plus resource-budget release. Existing malformed-percent coverage remains in place. No production change is needed because the current PathUnescape implementation has the correct semantics.

Status: regression source committed; Go tests not executed. Next inspect SVG image data URI policy: ordinary image currently intentionally accepts Base64 only, while feImage accepts RFC 2397 percent-encoded payloads. Decide and document the supported profile, then align size-limit tests for both paths.


## L329 — ordinary image percent-encoded data URI payloads (2026-12-16)

SVG image resources use RFC 2397 data URIs; the ordinary `image` element previously accepted only the terminal `;base64` form, while `feImage` already handled percent-encoded non-Base64 data. Extend ordinary raster image decoding for PNG/JPEG/GIF to accept percent-encoded payload bytes using URI path-unescaping semantics (literal plus remains plus), with a pre-decode encoded-size bound, a decoded-byte bound, existing MIME/format checks, and no external-resource loading. Embedded `image/svg+xml` documents intentionally retain the separately budgeted Base64 path in this increment.

Regression cases are consolidated in the existing `image_element_test.go`: a public-render success case and malformed percent-escape cases. Status: implementation and tests committed; Go execution and independent renderer comparison remain pending. Next: audit whether embedded SVG document data URIs should share the percent-encoded path while preserving the embedded-document byte budget, then align ordinary image and feImage resource-size boundary behavior.


## L330 — percent-encoded embedded SVG document data URIs (2026-12-16)

Extend `image/svg+xml` Data URI decoding to accept both strict Base64 and RFC 2397 non-Base64 percent-encoded payloads. The percent-encoded path applies an encoded-length bound before unescaping, enforces the decoded source-byte bound, and reserves the decoded bytes in the render-scoped embedded-SVG budget before parsing. Preserve reference-cycle detection, nested `image`/`feImage` rejection, raster pixel budgeting, and the existing Base64 strictness.

Regression coverage is consolidated in `image_element_test.go`: successful public image rendering, malformed percent escapes, decoded-byte-budget rejection, and budget release. Status: source and test commits present; Go tests, gofmt, and independent renderer comparison remain pending. Next: review RFC 2397 default media type and MIME parameter handling, then align encoded/decoded boundary cases across `image` and `feImage`.


## L331 — Data URI MIME metadata regression coverage (2026-12-16)

Add consolidated regressions for MIME parameters, media-type case normalization, case-insensitive `;base64` marker handling, and RFC 2397's omitted-media-type default. The current parser uses `mime.ParseMediaType`, normalizes the media type, and recognizes the Base64 marker case-insensitively. Omitted media type defaults to text/plain per RFC 2397 and remains unsupported as an image resource. No production change is made in this increment; this records and locks the current safe profile. Tests are added to the existing `image_element_test.go`. Runtime execution remains pending.


## L332 — feImage Data URI MIME parity (2026-12-16)

Extend the existing filter image decoder regressions for RFC 2397 omitted media type (text/plain default), explicit text/plain rejection, MIME parameters, and case normalization. Ordinary image and feImage now both have explicit tests that non-image default media types are rejected without retaining pixel reservations. The decoders remain separate because feImage uses its own filter-image byte/pixel limits while embedded SVG document handling delegates to the shared embedded-image path. Follow-up: evaluate a shared metadata parser without merging the distinct resource-budget policies. Runtime execution pending.


## L333 — Shared Data URI metadata parsing (2026-12-16)

Extracted `parseSVGDataURIHeader` and routed ordinary embedded images plus feImage raster/SVG dispatch and validation through it. The helper centralizes case-insensitive `data:` and `;base64` handling, MIME parameter parsing, media-type normalization, and comma/payload splitting. Image decoding, SVG document parsing, encoded/decoded byte limits, and the distinct temporary-pixel budgets remain caller-owned. Existing image and filter test modules already cover MIME parameters, case variants, missing media type, and malformed inputs. Runtime Go tests and formatting remain pending.


## L334 — Same-document fragment identifier regression coverage (2026-12-16)

Added focused tests for fragment-only URI decoding: ASCII IDs, percent-encoded punctuation, percent-encoded UTF-8 identifiers, literal plus preservation, empty fragments, malformed percent escapes, and rejection of non-fragment-only references. Added href precedence tests covering modern `href`, legacy `xlink:href` fallback, whitespace trimming, and the important rule that an explicitly present empty `href` does not fall back to `xlink:href`. Tests are consolidated in the existing filter image test module. Runtime execution pending.


## L335 — `<use>` percent-encoded fragment integration (2026-12-16)

Added an end-to-end render regression in the existing `use_test.go` module. It resolves both a percent-encoded punctuation ID (`shape%2Done`) and a percent-encoded UTF-8 ID (`%E2%9C%93`) through `<use href="#…">`, then checks rendered pixels. This verifies the fragment decoder is connected to actual element lookup, not only its helper. Runtime test execution remains pending. Follow-up: reconcile empty `href` fallback behavior across `<use>`, gradient references, and filter image helpers against the applicable SVG2 rules before changing behavior.


## L336 — SVG2 href precedence audit (2026-12-16)

Audited href selection paths for <use> (three code paths in engine.go), <image>, <feImage>, Gradient, and Pattern. They select href whenever the attribute is present and consult xlink:href only when href is absent. Corrected the existing <use> regression test, which had incorrectly expected an explicitly empty href to fall back to xlink:href. The test now requires the empty modern attribute to remain authoritative and render no referenced target. This is a test expectation correction; implementation paths already use presence-based precedence. Runtime execution pending.


## L337 — Empty href precedence in paint-server templates (2026-12-16)

Added regression coverage for Gradient and Pattern definitions that contain both href="" and a valid xlink:href. Gradient parsing must keep the derived Gradient standalone with no inherited stops; Pattern rendering must not inherit the referenced template's tile content. These cases exercise actual resolver/render paths and pin down attribute-presence precedence across both paint-server template types. Tests are consolidated into existing gradient_test.go and pattern_test.go. Runtime execution pending.


## L338 — Empty href precedence for feImage (2026-12-16)

Added `TestSVGFilterFeImagePresentEmptyHrefDoesNotUseXLinkFallback` in the existing `filter_test.go`. The fixture supplies an empty unprefixed `href` and a valid `xlink:href` target. Filter execution must reject the missing/empty source rather than render the legacy target, and the temporary pixel budget must remain unchanged. Existing `<image>` coverage already includes the equivalent empty-href fallback regression. Runtime execution pending.


## L339 — feImage case-insensitive Data URI scheme and media type (2026-12-16)

Added an end-to-end public-render regression to the existing `feimage_reference_target_type_test.go`. The fixture uses uppercase `DATA:` and `IMAGE/SVG+XML` with a percent-encoded embedded SVG document, then verifies the expected raster pixel. This locks case-insensitive URI-scheme and media-type handling through the complete feImage decode/render path rather than only testing the shared header parser.

Status: test source committed on `main`; local Go execution, gofmt, and independent renderer comparison remain outstanding. No global SVG coverage percentage is published because S0's clause-level denominator is still being built. Next: audit feImage same-document target categories and reference-stack behavior (including nested image/use references and cycles), consolidating any new cases in the existing feImage test modules.


## L340 — feImage use targets and nested reference cycles (2026-12-16)

Added two end-to-end regressions to the existing feimage_reference_target_type_test.go: a fragment reference to a use element must render its referenced graphics instance, and a nested filter/feImage reference back to the active target must terminate with an error rather than recurse indefinitely. These fixtures extend target-category and reference-stack coverage without adding a test file.

Status: test source committed on main; Go execution and independent renderer comparison remain outstanding. Next inspect nested fragment rendering with referenced elements that themselves contain use / feImage, including shared-target reuse after a successful nested render, and verify temporary-surface/reference-stack cleanup on error paths.


## L341 — feImage nested-render cleanup and fragment reuse (2026-12-16)

Added focused tests to the existing feimage_reference_target_type_test.go for both sides of the nested-render lifecycle: an error must propagate while releasing the temporary surface and removing the active feImage reference-stack key; a successful fragment render must leave the same fragment reusable by a later feImage primitive in the same filter. These tests exercise the existing cleanup helper and public render path without creating another test file.

Status: test source committed on main; Go execution, gofmt, and reference-renderer comparison remain outstanding. Next inspect nested resource interactions between feImage, use, and embedded SVG data documents, and keep URI, target-type, and lifecycle coverage consolidated in the existing filter image test modules.


## L342 — Consolidate same-module Go test files (2026-12-16)

Consolidated small related test files into existing module suites or one module-level aggregate file. The pass covers filter, background, pattern, path, clip, mask, marker, XML, URL reference, color, use, nested SVG/use, gradient, and paint tests. Test bodies and imports were moved into the aggregate files; no new per-case files were introduced. A duplicate test-name scan detected three filter declarations that were already represented in the aggregate file; the repeated copies were removed after confirming identical bodies.

Measured repository tree: 997 entries; 955 root entries; 928 root-level Go test files, reduced from 1,111. This resolves the GitHub directory listing truncation at 1,000 entries. Verification limitation: GitHub source updates are confirmed, but gofmt and go test have not been run, so compilation and runtime pass status are not asserted. Next: continue consolidation by module, first checking whether cases already exist in aggregate files, then run gofmt and the full Go test suite when a local execution environment is available.


Follow-up audit: the paint fallback grammar test that had been placed in the URL-reference aggregate was moved into paint_test.go, where it belongs. The aggregate-file scan now reports no duplicate Test/Benchmark/Fuzz function names across the 14 consolidated module files. This is a first consolidation pass, not a claim that every remaining filter/background/pattern test file has already been merged; further same-module batches remain planned.

## L343 — Consolidate Filter input-region bounds regressions (2026-12-16)

Moved the three focused Filter input-bounds test files into the existing `filter_test.go` module suite: offset/blur/morphology bounds, convolution/displacement primary and secondary input bounds, and drop-shadow bounds. The consolidation retains the existing cases and adds no new test file. The older unsupported-dependency test was corrected to stop classifying `feConvolveMatrix` and `feDisplacementMap` as unsupported, because both now have explicit finite-input analysis; global/sampling primitives remain on conservative fallback.

The aggregate now contains 210 test functions, including 11 input-bounds tests. The three source files were deleted only after their test bodies were incorporated. GitHub file contents and deletion commits are confirmed. Local `gofmt`, `go test`, and independent renderer checks were not run, so compilation and runtime status remain unverified. Next: continue Filter-module consolidation in small batches, checking for already-aggregated declarations and stale expectations before deleting source files; then proceed with dependency-graph/region analysis coverage without enabling cropping until the full safety conditions are proven.

## L344 — Consolidate Filter dependency graph and displacement regressions (2026-12-16)

Merged three additional Filter test modules into the existing `filter_test.go`: dependency-plan and reverse-region propagation tests, primitive input-region handling for secondary inputs, and displacement-map sampling/bounds cases. The 26 test functions were carried over without duplicate declarations. This also keeps the dependency graph, region propagation, and displacement input behavior together with the Filter module rather than creating isolated files.

The Filter aggregate now contains 236 test functions. Three source files were deleted after consolidation. Current repository tree: 991 entries total, 949 root entries, and 922 root-level Go test files. No Go formatter, local test suite, or independent renderer comparison was run; source-level updates and tree counts are confirmed, but compile/runtime success is not claimed. Next: continue with Filter primitive-region/subregion test families in bounded batches, retaining separate files only where a genuinely distinct subsystem or very large fixture set justifies it.

## L345 — Consolidate Filter primitive-region and displacement rendering suites (2026-12-16)

Merged four related Filter test files into the existing `filter_test.go`: input-independent/dual-input primitive families, single-input primitive families, named/default input subregion resolution, and end-to-end primitive-subregion rendering including displacement-map channel and sampling behavior. All 29 test functions were retained, with no duplicate declarations and no new test file. The Filter aggregate now contains 265 test functions.

Current repository tree: 987 entries total, 945 root entries, and 918 root-level Go test files. The changes are confirmed in GitHub. Local gofmt, go test, and independent renderer comparisons remain unrun; this consolidation does not establish compile or runtime success. Next: continue the Filter module pass by reviewing remaining filter-region, primitive-region, and named-result test files in small coherent groups, while avoiding a monolithic file that becomes difficult to navigate.

## L346 — Consolidate SVG arc and turbulence test suites (2026-12-16)

Merged eight path-arc test files into the existing `path_bounds_test.go`, preserving 18 test functions covering near-collinear vector angle precision, analytic-vs-sampled bounds, arc center selection, compact flags, extreme/subnormal radii, and endpoint/rotation regressions. The path aggregate now contains 51 test functions.

Merged fifteen `filter_turbulence_*` test files into the existing `filter_turbulence_test.go`, preserving 39 test functions for alpha-channel behavior, linearRGB references, omitted defaults, filter/primitive region intersections, named results, octave limits, numeric domains, independent output oracles, stitch periodicity, and W3C reference vectors. The turbulence aggregate now contains 49 test functions. Function-name collision checks across each aggregate found no duplicates. The 23 source files were deleted after the bodies were incorporated; no new test file was created.

Repository tree after consolidation: 964 entries total, 922 root entries, and 895 root-level Go test files. The two aggregates contain 51 and 49 test functions respectively. GitHub content and tree state are confirmed. gofmt, go test, and independent renderer comparisons have not been run; compilation/runtime status remains unverified. Next: continue with cohesive Filter submodules (e.g. convolve, merge, tile, Gaussian blur) and avoid folding unrelated suites into the already-large general Filter aggregate.

## L347 — Consolidate feConvolveMatrix conformance suite (2026-12-16)

Created a cohesive `filter_convolve_test.go` module suite and merged all eighteen existing `filter_convolve_*_test.go` files into it. The 31 test/benchmark/helper function declarations were carried over with no duplicate function names. Coverage retained includes defaults and syntax parsing, kernel order/list validation, target bounds and divisors, kernelUnitLength, edge modes, preserveAlpha, color space, filter/primitive region clipping, and public SVG rendering. The eighteen source files were deleted only after the aggregate was created; no test body was intentionally dropped.

After L346 and L347, the repository tree has 947 entries total, 905 root entries, and 878 root-level Go test files (down from 918 before this consolidation sequence). Current module aggregate counts: `path_bounds_test.go` 51 tests, `filter_turbulence_test.go` 49 tests, `filter_convolve_test.go` 31 test functions. GitHub tree and aggregate contents were re-read and confirmed. gofmt, go test, and independent renderer comparisons remain unrun; compilation and runtime success are not claimed. Next: continue with cohesive Filter modules such as merge/tile/gaussian blur, creating one aggregate per real primitive family and retaining clear separation between distinct subsystems.


## L348 / Phase L44 — Radial gradient focal radius and invalid-value matrix (planned 2026-12-16)

The existing gradient model has no `fr` field, so SVG 2's focal-circle start geometry and template inheritance are not represented. Implement `fr` with its zero initial value, inheritance through local `href` / `xlink:href`, explicit override, and focal-circle interpolation. Add direct and pixel-level cases to the existing `gradient_test.go` only. Include concentric/offset circles, samples inside/between/outside the circles, and objectBoundingBox/userSpaceOnUse coordinate behavior supported by the current viewport model.

The negative `r/fr` cases must track the radial-gradient-specific SVG WG resolution: the October 20, 2026 meeting did not apply the generic negative-value initial-value rule to radialGradient and explicitly requested more tests, including template references. Keep direct invalid values, invalid template values, and valid derived overrides as separate cases. Do not infer a universal fallback rule from other SVG attributes.

Evidence status: plan authored; implementation and tests not yet completed or executed. The detailed work order and acceptance gates are in [`SVG_CONFORMANCE_PHASE_L44.md`](SVG_CONFORMANCE_PHASE_L44.md).


### L348 implementation progress — radial-gradient focal radius (2026-12-16)

Implemented the SVG 2 `fr` field with initial value zero, href/xlink:href template inheritance and explicit override, and focal-circle interpolation. The existing `gradient_test.go` now contains direct and pixel-level coverage for concentric/offset circles, first-stop/focal-circle behavior, template inheritance, explicit override, malformed inherited values, negative `fr`, transparent cone regions, fully containing start circles, and non-finite solver inputs. The solver uses relative-coordinate normalization and bounded arithmetic; no new test file was added.

Source and regression commits are on `main`; gofmt, focused/full Go tests, go vet, and reference-renderer comparison remain unexecuted. This slice is Implemented — unverified, not Accepted. Remaining radial-gradient gaps include broader SVG 1.1/SVG 2 coordinate/reference parity and formal runtime/reference-renderer validation. Multi-level invalid `r/fr` template cases and focal-point-on-end-circle plus `spreadMethod="repeat"` weighted-average behavior now have grouped source regressions.


### L349 implementation progress — radial-gradient boundary repeat behavior (2026-12-16)

Completed the next L44 source slice: for fr=0, a focal point on the end-circle perimeter, and spreadMethod=repeat, samples in the outward half-plane now use the offset-weighted average of the piecewise-linear stop ramp, as required by the SVG 2 paint-server resolution. The ordinary inward gradient path is unchanged. Added grouped tests to the existing gradient_test.go for outward/inward samples and multi-level negative r/fr template inheritance with valid overrides. No new test file was created.

Status: Implemented — unverified. Local formatting, focused/full tests, vet, and independent-renderer comparison remain pending. Next L44 work: validate weighted-average behavior with non-uniform stop offsets and alpha, verify the exact boundary tolerance, and close remaining radial-gradient coordinate and template parity cases before moving to the next paint-server family.

## L350 — Radial repeat-boundary weighted average and numeric tolerance (2026-12-16)

Extended the existing `gradient_test.go` radial-gradient suite with two grouped regressions. The first uses non-uniform stop offsets and differing alpha values, verifies the offset-weighted trapezoidal average for all RGBA channels, and checks multiple outward-half-plane render samples. The second locks the end-circle predicate's ULP-scaled tolerance: exact and four-ULP perturbations on either side are accepted, while a sixteen-ULP displacement is rejected.

The tests remain in `gradient_test.go`; no new test file was added. The expected RGBA result is derived from the piecewise-linear stop ramp integrated over its actual offset domain. Source committed on `main`; gofmt, focused/full Go tests, vet, and independent-renderer comparison remain unexecuted. This is additional implementation/test-source evidence, not accepted conformance. Next: close radial-gradient coordinate and template parity (objectBoundingBox versus userSpaceOnUse, transforms, href/xlink:href inheritance and override), then proceed to the next paint-server family. Preserve the SVG 1.1/SVG 2 distinction and do not publish a global coverage percentage without the clause denominator.

## L351 — Radial-gradient coordinate systems and transform inheritance (2026-12-16)

Extended the existing `gradient_test.go` suite with grouped radial-gradient cases for non-square objectBoundingBox mapping, userSpaceOnUse coordinates, gradientTransform sampling, and template inheritance/override. The objectBoundingBox test compares samples at equal normalized radii along differently scaled axes, verifying the expected elliptical appearance in user space. The user-space test verifies a translated focal circle and an identity-transform control. The template test checks inherited units, geometry, and transform, then checks independent overrides of gradientUnits and gradientTransform.

No new test file was created. Source and tests are committed on `main`. Formatting and Go execution remain unverified; this slice is not accepted conformance until focused/full tests and reference-renderer comparison are run. Next: exercise the same coordinate matrix through public SVG rendering (not only direct sampler calls), including non-zero bounding-box origins and viewport percentage resolution, then close remaining template edge cases.

L351 end-to-end follow-up: added public `Render` regressions to the same `gradient_test.go` for a radial gradient applied to a non-square rectangle with a non-zero bounding-box origin, and for a userSpaceOnUse focal circle shifted by gradientTransform. The objectBoundingBox comparison allows a small channel tolerance for raster pixel-center rounding. No additional test file was created. Both direct sampler and public rendering coverage are now authored; runtime execution and independent renderer comparison remain pending.

## L352 — Radial objectBoundingBox percentage coordinates and template parity (2026-12-16)

Added two grouped regressions to the existing `gradient_test.go`. The first verifies that percentage-valued cx/cy/fx/fy/r/fr in the default objectBoundingBox coordinate system resolve identically to equivalent unitless normalized values, including pixel samples on a non-zero-origin, non-square target. The second verifies percentage geometry inheritance through href and explicit derived overrides. No new test file was added.

This closes the normalized objectBoundingBox percentage equivalence slice only. Percentage lengths for userSpaceOnUse still require viewport dimensions and a distinct coordinate-resolution path; they are not claimed covered by these tests. Source/test committed on `main`; formatting, focused/full Go tests, vet, and independent renderer comparison remain unexecuted. Next: trace root viewport and viewBox state into paint-server resolution, then implement userSpaceOnUse percentage lengths and radial r's normalized-diagonal rule without conflating them with objectBoundingBox fractions.

## L353 — userSpaceOnUse radial viewport percentages (2026-12-16)

Implemented viewport-aware resolution for radialGradient percentage coordinates. `cx/fx` resolve against viewport width, `cy/fy` against viewport height, and `r/fr` against the normalized viewport diagonal `sqrt(W²+H²)/sqrt(2)`. The root renderer now passes the parsed viewBox/viewport dimensions into gradient parsing. Percentage source values are retained through href template inheritance so derived gradients are resolved in their final inherited/overridden gradientUnits context. Added grouped tests in the existing `gradient_test.go` for explicit values, defaults, and end-to-end rendering with a non-zero viewBox origin. No new test file.

The same viewport-aware path now also handles linearGradient: x1/x2 use viewport width and y1/y2 use viewport height. Nested SVG viewport cases and browser-reference comparisons remain separate work. Formatting and Go test execution are pending.

## L354 — nested SVG gradient viewport scoping (2026-12-16)

When entering a nested `svg` element, the renderer now parses gradient definitions declared in that subtree against the nested viewport's user-space dimensions (viewBox width/height when present) and overlays those definitions on the inherited paint-server map for descendants. This preserves outer definitions when the nested subtree has no local gradients. Added two grouped end-to-end tests to the existing `gradient_test.go`: nested radial percentage resolution with a non-zero viewBox origin, and outer gradient availability through a nested SVG without local definitions. No new test file.

Known boundary: this subtree-local parse does not yet resolve a nested gradient's href template parent when that parent is defined outside the nested subtree. Nested gradient inheritance across viewport boundaries, browser comparison, formatting, and Go test execution remain pending.

## L355 — nested gradient href template resolution (2026-12-16)

Nested SVG gradient parsing now receives document-wide gradient definitions as fallback templates. A local gradient can therefore inherit attributes and stop content through a multi-level href chain whose parent is declared outside the nested SVG. The scoped parser returns only definitions declared within the nested subtree, so fallback definitions do not overwrite the enclosing viewport's already-resolved paint servers. Added one end-to-end regression to the existing `gradient_test.go`; no new test file.

The fallback template's raw coordinate values are resolved in the viewport where the derived gradient is used, consistent with SVG 2's userSpaceOnUse reference-time coordinate system. Remaining work: multi-level and cycle/error cases, verify external-template semantics against browser engines, and run formatting/Go tests.

## L356 — nested gradient template-chain regressions (2026-12-16)

Expanded nested gradient href coverage in the existing `gradient_test.go` with three focused cases: multi-level template inheritance from outer definitions, local coordinate override before viewport percentage conversion, and cyclic template rejection. The multi-level test verifies that inherited raw percentage coordinates are resolved against the derived gradient's nested viewport and that stop content is inherited. No new test file.

The SVG 2 paint-server template model permits indirect template chains; initial values are used only after valid references are exhausted. The current implementation bounds recursion using the renderer's reference-depth limit. Remaining: add a full render-level multi-level chain case, verify cross-type references and invalid URL behavior against browsers, and execute gofmt/Go tests when a runnable environment is available.

## L357 — cross-type gradient template inheritance (2026-12-16)

Corrected gradient href templating across `linearGradient` and `radialGradient`. SVG 2 permits either gradient type as a template target, but only the coordinate attributes listed for the referencing element type are copied. Both types inherit the shared `gradientUnits`, `gradientTransform`, `spreadMethod`, and stop content. The resolver now copies linear coordinates only for a linearGradient host, and radial coordinates only for a radialGradient host; the referencing element's own type remains authoritative.

Added two regressions to the existing `gradient_test.go`: radial-to-linear and linear-to-radial template references. They verify type-specific coordinates remain at their own initial values while shared attributes and stops are inherited. No new test file. External-document href resolution, browser comparisons, gofmt and Go tests remain pending.

L357 follow-up: tightened the cross-type rule so coordinate values are copied only when the template itself is of the same gradient type. Unsupported stray coordinate attributes on a radial template cannot leak into a linearGradient (and vice versa). The two cross-type fixtures now deliberately include such unsupported attributes and verify that the derived gradient retains its own type's initial coordinate values.

## L358 — gradientTransform template chains (2026-12-16)

Expanded coverage for `gradientTransform` across indirect href chains and nested SVG scopes. Added parser coverage for base → middle → derived inheritance, explicit local transform replacement, and preservation of inherited coordinates/stops. Added an end-to-end nested-SVG render comparison against the equivalent outer gradient to ensure the inherited transform survives scoped resolution. All cases are in the existing `gradient_test.go`; no new test file. Transform inheritance is attribute-value replacement, not matrix concatenation: a locally specified `gradientTransform` replaces the template value. External-document template loading and runtime test execution remain outstanding.

## L359 — descriptive children and gradient template stops (2026-12-16)

Aligned gradient stop-content templating with SVG 2's descriptive-child rule. A current gradient whose child elements are exclusively `title`, `desc`, and/or `metadata` now inherits the template's child content (including stops). A non-descriptive child makes the current child content authoritative and suppresses inherited stops when it supplies no local stops. Local stop elements continue to replace the template stop list. Added parser regressions for title-only and desc/metadata-only cases, a non-descriptive animation child, and local-stop replacement; added an end-to-end render equivalence test. All cases are in existing `gradient_test.go`; no new test file. Runtime/browser validation and full shadow-tree style semantics remain pending.


### L220 — gradient stop CSS-wide computed values (2026-12-16)

Normative scope: SVG gradient stop properties stop-color and stop-opacity use CSS property computed-value semantics. Both are non-inherited by default; their initial values are black and 1 respectively. Explicit inherit takes the parent computed value, while initial and unset resolve to the initial value. Inline declarations override presentation attributes using the existing declaration priority/source-order rules. stop-color: currentColor resolves using the stop's computed color.

Implementation in gradient.go:
- Added definition-tree resolution for explicit inherit on stop-color and stop-opacity.
- Applied the correct initial values for initial and unset; unspecified values remain black and 1.
- Reused styleProperty for presentation-attribute versus inline-style selection, including duplicate declarations and !important.
- Kept percentage opacity parsing and final [0,1] clamping.

Added three grouped regressions to the existing gradient_test.go: explicit parent inheritance, initial/unset reset behavior, and inline-style cascade with percentage opacity. No test file was added.

Status: source and test edits committed directly to main; local gofmt, focused/full Go tests, vet, and independent-renderer comparison have not been executed. revert and revert-layer remain outside the current inline-style/presentation-attribute cascade model.

Next L221: audit color-interpolation on linear/radial gradients and stop interpolation against SVG 1.1 / SVG 2 computed-property rules. Establish whether the property is inherited from ancestors and/or overridden on the gradient definition, derive independent sRGB and linearRGB interpolation vectors (including partially transparent stops), then implement only after the normative alpha/interpolation model is pinned down. Keep all tests in gradient_test.go; do not claim full paint-server conformance from parser-only or source-only evidence.


### L221 — gradient color-interpolation semantics (2026-12-16)

Normative basis: SVG 2 Painting §13.9 defines color-interpolation as inherited, initial sRGB, with values auto, sRGB, and linearRGB. It controls interpolation between gradient stops. For href-based paint servers, the property value comes from the gradient element directly referenced by fill/stroke, rather than being copied from its template. The renderer deterministically maps auto to sRGB.

Implementation in gradient.go:
- Resolve the inherited computed value on each gradient definition, including inline declarations and inherit/initial/unset.
- Do not copy color-interpolation from an href template; resolve the property from the gradient directly referenced by the paint operation and its ancestor style chain.
- Interpolate RGB channels in encoded sRGB for sRGB/auto, or decode to linear light, interpolate, then encode to sRGB for linearRGB. Alpha is interpolated linearly and independently.

Added four grouped public-Render regressions to the existing gradient_test.go: sRGB versus linearRGB midpoint vectors with partial stop alpha, ancestor inheritance versus referencing-element style, href-template property boundary, and CSS-wide/inline-style values. No new test file was added.

Status: source and tests committed directly to main, not executed. gofmt, focused/full Go tests, vet, and independent browser/reference-renderer comparison remain outstanding. The implementation returns 8-bit sRGB pixels; wide-gamut preservation and exact parity at all quantization boundaries remain outside this increment.

Next L222: audit gradient stop interpolation around duplicate/equal offsets, repeated/reflect spread boundaries, and partially transparent colors at zero-alpha endpoints. Compare the piecewise interpolation and color-space conversion against normative SVG vectors and independent browser output; retain the regression suite in gradient_test.go.


L221 radial-gradient follow-up: added a public-Render midpoint regression for a userSpaceOnUse radial gradient using linearRGB. It exercises the shared stop interpolation path with focal/outer-circle geometry, alongside the linear-gradient vectors. The test remains in gradient_test.go; execution and independent-renderer comparison are still pending.


### L222 — duplicate gradient stop offsets and exact boundaries (2026-12-16)

Normative basis: SVG 1.1 Second Edition and SVG 2 Paint Servers specify non-decreasing stop offsets; a decreasing offset is raised to the previous maximum, and when multiple stops share an offset, the latter stop controls the color at the overlap point. This is a hard transition, not a zero-width interpolation from the first duplicate.

Fixed gradient sampling so an exact stop boundary advances across every equal-offset stop and uses the last stop in that group. Samples strictly before the boundary interpolate toward the first stop in the group; samples after it interpolate from the last stop in the group. The same sampler is shared by linear and radial gradients and retains the selected color-interpolation space.

Added two grouped tests to gradient_test.go covering interior, first, and last duplicate boundaries plus samples immediately on both sides of an interior hard transition. No new test file was added.

Status: implementation and tests committed on main, not executed. gofmt, focused/full Go tests, vet, and independent-renderer comparison remain outstanding.

Next L223: verify duplicate offsets combined with repeat/reflect spread boundaries and clamped decreasing offsets, then test transparent stop colors and partially transparent hard transitions in both sRGB and linearRGB.


### L223 — repeat/reflect boundaries and decreasing stop offsets (2026-12-16)

Audited the existing spread transform: repeat uses fractional modulo with floor semantics, while reflect uses a two-unit period and normalizes negative remainders. Added grouped direct-sampler regressions for exact period boundaries at negative, zero, and positive parameters. Repeat maps every integer boundary to the first stop; reflect alternates between first and last stops as expected.

Added a decreasing-offset regression proving a later offset below its predecessor is clamped to the preceding maximum and, at that duplicate boundary, the later stop controls the color. Tests remain in gradient_test.go; no new test file or production spread change was needed.

Status: regression source committed on main, not executed. gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding.

Next L224: add transparent/partially transparent stop vectors under sRGB and linearRGB, including zero-alpha colored endpoints and public-render compositing checks. Verify channel interpolation separately from the destination's alpha compositing.


### L224 — transparent stop interpolation and alpha composition (2026-12-16)

Normative basis: SVG 2 Paint Servers defines each RGBA channel as an independent linear interpolation in the selected color-interpolation space. SVG gradients are not interpolated in premultiplied-alpha space. The transparent keyword is transparent black; stop-opacity multiplies the stop-color alpha, and color channels and opacity are interpolated separately before ordinary alpha compositing. This differs from CSS Images gradients, which use premultiplied RGBA interpolation.

No production algorithm change was required in this increment: the existing gradient sampler interpolates R/G/B in sRGB or linearRGB and interpolates A independently. Added four grouped regressions to gradient_test.go:
- transparent red → opaque lime midpoint vectors in sRGB and linearRGB;
- two zero-alpha stops retaining independently interpolated unassociated RGB;
- transparent keyword mapping to transparent black;
- a public Render source-over composition check over a white destination.

No test file was added. Source/test commit is on main; gofmt, focused/full Go tests, vet, and browser/reference-renderer comparison have not been executed. A GitHub Actions push run was not returned for this commit, so no CI result is claimed.

Next L225: extend alpha regression vectors to color stop alpha supplied directly by modern/legacy CSS color syntax (rgba()/rgb(... / alpha), 4/8-digit hex), combined with stop-opacity; audit currentColor and CSS-wide stop values with alpha-bearing colors. Add pixel-level tests for both interpolation spaces and retain all cases in gradient_test.go.


### L225 — alpha-bearing stop-color syntax and computed values (2026-12-16)

Extended the existing gradient regression suite to cover alpha-bearing stop-color forms accepted by parseColor: legacy rgba(), modern rgb() with slash alpha, 4-digit hex, and 8-digit hex. Verified the property contract that effective stop opacity is the product of stop-opacity and the alpha component of stop-color. Added interpolation vectors where the resulting endpoint alpha values differ, in both sRGB and linearRGB, proving alpha remains independently interpolated. Added currentColor and explicit inherit cases to ensure computed alpha survives stop color resolution before stop-opacity multiplication.

Four grouped regression functions were added to gradient_test.go; no new test file and no production code change. Tests are committed on main but have not been executed. The repository workflow is configured for pushes to main, but the commit-specific workflow lookup returned no runs. Do not infer a pass. gofmt, focused/full tests, vet, and independent renderer comparison remain outstanding.

Next L226: audit stop-color modern color functions and color-space conversion (color(srgb-linear ...), display-p3, lab/oklab where parser supports them), plus out-of-gamut/clamping behavior before 8-bit output. Define a supported SVG color syntax matrix and keep all tests grouped in gradient_test.go.


### L226 — CSS color() stop colors and sRGB gamut conversion (2026-12-16)

Audited the existing parseColor path for stop-color. It accepts CSS Color 4 color() spaces including srgb, srgb-linear, display-p3, display-p3-linear, A98 RGB, Rec.2020, ProPhoto RGB, and XYZ variants; Lab/LCH and OKLab/OKLCH are handled by the shared color parser. Values are converted to encoded sRGB and passed through the existing OKLCH gamut mapper before being stored in the renderer's 8-bit NRGBA stop representation.

Added two grouped regressions to gradient_test.go: encoded sRGB gray versus linear-sRGB gray conversion (128 versus 188), and Display-P3 red mapped into the sRGB output gamut. No production code change and no new test file.

Status: tests committed on main but not executed. The 8-bit NRGBA stop representation necessarily quantizes wide-gamut/high-precision input before linearRGB interpolation; preserving extended-range precision is a separate architectural task. gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding.

Next L227: audit stop-color system/currentColor and contextual paint keywords, CSS Color 4 Lab/LCH/OKLab/OKLCH and HWB gradient stop vectors, plus gamut-boundary behavior for near-neutral and highly chromatic colors. Confirm which are normative CSS color syntaxes available to SVG 2 presentation properties versus implementation extensions. Keep all tests grouped in gradient_test.go.


### L227 — Lab-family and HWB gradient stop colors (2026-12-16)

Added grouped stop-color tests for Lab, LCH, OKLab, OKLCH, and HWB syntaxes already supported by the shared color parser. Neutral reference vectors check Lab/LCH 50% lightness (approximately sRGB 119) and OKLab/OKLCH 0.5 lightness (approximately sRGB 99); HWB hue 0 with zero whiteness/blackness verifies pure red and slash alpha handling. All tests are in gradient_test.go; no production change or new test file.

Status: test source committed on main but not executed. This is implementation-syntax coverage, not a claim that every CSS Color 4 function is required by the SVG 2 baseline. gofmt, focused/full tests, vet, and independent renderer comparison remain outstanding.

Next L228: audit coordinate-space conversions and clipping for color(srgb-linear), Display-P3, XYZ D50/D65, A98 RGB, Rec.2020, and ProPhoto RGB stops; add reference vectors for representative primaries and neutral axes, and verify gamut mapping/quantization at boundaries.


### L228 — wide RGB/XYZ source-space endpoints and alpha preservation (2026-12-16)

Added two grouped regression functions to gradient_test.go. The first checks black and reference-white endpoints for sRGB, linear-sRGB, Display-P3 (encoded and linear), A98 RGB, Rec.2020, ProPhoto RGB, XYZ D50, and XYZ D65. XYZ white vectors use their respective reference-white tristimulus coordinates rather than the invalid assumption that XYZ (1,1,1) is white. The second verifies independent alpha preservation for representative wide-gamut RGB and XYZ primaries while conversion/gamut mapping occurs.

No production change and no new test file. These are parser/conversion boundary regressions, not yet independent reference-renderer evidence. Tests are committed on main but have not been executed; gofmt, focused/full tests, vet, and independent color-reference comparison remain outstanding.

Next L229: examine whether the stop representation's early 8-bit sRGB quantization creates avoidable errors when color-interpolation=linearRGB; prototype a float/linear-light stop representation and compare reference vectors before changing architecture. Include alpha, href inheritance, and repeated/reflect sampling in precision tests.


### L229 — preserve stop opacity and interpolation precision (2026-12-16)

Implemented an internal normalized float64 RGBA payload on each gradient stop while retaining the existing 8-bit NRGBA compatibility view. `stop-opacity` is now multiplied into the stop alpha without an intermediate 8-bit rounding step. Gradient sampling interpolates normalized channels (linear-light conversion for `linearRGB`) and returns NRGBA64; radial repeat-boundary averaging and solid endpoint samples use the same precision path. Added grouped regressions for fractional stop alpha and a linearRGB midpoint. Source stop RGB still originates from the existing 8-bit color parser, so this is a bounded precision improvement, not full wide-gamut/high-precision source preservation. Tests are committed but unexecuted; gofmt, focused/full tests, vet, and browser/reference comparisons remain outstanding.


### L230 — preserve fractional CSS color() stop channels (2026-12-16)

Added a dedicated float64 parser for CSS Color 4 `color()` values used by gradient stops. It preserves fractional source channels and alpha while applying the existing source-space transfer functions, RGB/XYZ-to-sRGB conversion, and gamut mapping. Gradient stop construction uses this path for explicit `color()` declarations, then applies stop-opacity once; the legacy 8-bit NRGBA view remains for compatibility. Added sRGB fractional-channel and Display-P3 conversion regressions in gradient_test.go. Lab/LCH/OKLab/OKLCH and other CSS color syntaxes still use the legacy 8-bit parser and remain a known gap. Tests are committed but unexecuted; gofmt, focused/full tests, vet, and browser/reference comparisons remain outstanding.


### L231 — float-precision Lab-family gradient stops (2026-12-16)

Refactored Lab/LCH/OKLab/OKLCH conversion to expose normalized float64 sRGB plus alpha before the legacy NRGBA compatibility conversion. The gradient stop parser now accepts these functional color syntaxes through the same precision path as CSS Color 4 `color()`. Added consolidated regressions for fractional Lab-family components and alpha in gradient_test.go. HWB, rgb()/hsl(), CSS-wide/inherited precise values, and currentColor still require follow-up. Tests remain unexecuted; gofmt, focused/full tests, vet, and independent browser comparisons are outstanding.


### L232 — float-precision RGB/HSL/HWB and inherited stops (2026-12-16)

Added float64 channel parsing for modern and comma-separated RGB(A), HSL(A), and HWB gradient stop values. HSL conversion and HWB mixing now avoid 8-bit intermediate channels. Explicit `stop-color: inherit` recursively resolves a parent's precise functional color value; CSS-wide `initial`/`unset` are represented as precise opaque black. Consolidated regressions cover numeric/percentage RGB, comma RGB(A), HSL, HWB achromatic handling, alpha, and explicit inheritance. `currentColor` and variable-resolved precise values still fall back to the existing paint resolver. Tests remain unexecuted.


### L233 — precise currentColor and custom-property resolution (2026-12-16)

Gradient stop precision now resolves `currentColor` from the inherited `color` property using the float functional-color parser, and resolves CSS custom properties from the nearest ancestor declaration. Nested `var()` values, fallback arguments, missing-variable fallback, and cycle/depth protection are handled before precise color parsing. Regressions cover fractional alpha/channels, inherited custom properties, and nested fallback values. This is a gradient-specific computed-value path; full stylesheet cascade and shared computed-style integration remain incomplete. Tests are committed but unexecuted.


### L234 — custom-property identity and inherited stop-color semantics (2026-12-16)

Corrected gradient custom-property lookup to preserve case-sensitive names, matching CSS custom-property identity rather than the case-insensitive lookup used for ordinary properties. Corrected `stop-color` computed-value behavior so an omitted value and CSS-wide `unset` inherit the parent value (while `initial` remains opaque black). Added regressions for differently cased custom properties, cyclic variables with use-site fallback, omitted child stop-color, and `unset` inheritance. Shared stylesheet/cascade integration remains outstanding. Tests are committed but unexecuted.


## Phase L45 — CSS cascade and computed paint values

L45 closes the gap between inline-only style lookup and the static SVG CSS presentation model. Implement a bounded, explicit selector subset in the shared computed-style path; define presentation-attribute, stylesheet, inline, specificity, source-order, and importance precedence; then resolve inherited custom properties and currentColor from computed values. The phase is tracked separately from existing gradient parser support: accepting `var()` in an inline declaration does not mean stylesheet cascade is supported.

Initial evidence baseline (L377): grouped regressions in `gradient_test.go` cover root/intermediate ancestor custom-property inheritance, nearest declaration precedence, stop-local overrides, and inherited root currentColor. These tests are authored but unexecuted. The next implementation increment is style-element parsing and selector matching, followed by public-render pixel regressions. See [SVG_CONFORMANCE_PHASE_L45.md](SVG_CONFORMANCE_PHASE_L45.md).


### L378 implementation update — initial stylesheet cascade

The shared style path now reads inline SVG `style` element text and applies a bounded compound-selector subset (type, universal, class, ID, and combinations), with specificity, source order, and `!important` handling. Existing `styleFor` property reads now use this path, so the behavior is not gradient-specific. Tests are grouped in the existing `color_test.go`.

This is a partial static CSS subset only. Combinators, attribute selectors, pseudo-classes, at-rules/media queries, external stylesheets, and full CSS tokenization remain open. Runtime validation and independent browser comparison are still outstanding. Next: close cascade edge cases, add a public-render pixel regression, then expand selector grammar in bounded increments. See [L45](SVG_CONFORMANCE_PHASE_L45.md).


### L379 — selector grammar expansion

The stylesheet selector subset now supports descendant and child combinators plus attribute presence/value matching (`=`, `~=`, `|=`, `^=`, `$=`, `*=`). Attribute selectors contribute class-level specificity. Regressions are grouped in `color_test.go`. Remaining selector work includes sibling combinators, pseudo-classes/elements, namespace selectors, CSS escapes, and case-sensitivity flags. Runtime validation remains outstanding.


### L380 — gradient custom-property cascade integration

Gradient `var()` lookup now checks the cascaded custom-property value at each node in the ancestor chain, including stylesheet declarations. Custom-property identity remains case-sensitive; inline normal declarations and stylesheet `!important` follow the tracked priority rules. A grouped regression was added to the existing `gradient_test.go`. Runtime validation remains outstanding.


### L381 — sibling selectors and structural pseudo-classes

Added adjacent/general sibling combinators and the structural pseudo-classes `:root`, `:first-child`, `:last-child`, and `:only-child`. Matching is based on the parsed element tree; specificity counts these pseudo-classes at the class level. Regressions remain grouped in `color_test.go`. Functional pseudo-classes and broader CSS grammar remain open. Runtime validation has not been performed.


### L382 — nth-based structural pseudo-classes

Implemented `:nth-child()`, `:nth-last-child()`, `:nth-of-type()`, and `:nth-last-of-type()` with integer, odd/even, and signed `an+b` expressions. Element type filtering is applied for the of-type variants. Functional pseudo-class argument whitespace is preserved by selector tokenization. Added grouped expression and matching regressions to `color_test.go`. The Selectors Level 4 `of S` clause and nested functional selector lists remain future work. Runtime validation remains outstanding.


### L383 — functional pseudo-class matching and specificity

Implemented :not(), :is(), and :where() with selector-list matching and their distinct specificity rules; added :empty, :first-of-type, and :last-of-type. Selector-list parsing avoids splitting commas inside functional arguments. Tests are grouped in color_test.go. Nested selector functions, pseudo-elements, CSS escapes, namespaces, and full CSS tokenization remain open. Runtime validation remains outstanding.


### L384 — filtered nth-child selectors

Implemented Selectors Level 4 `:nth-child(An+B of S)` and `:nth-last-child(An+B of S)` with selector-list filters and correct filter-specificity contribution. `of S` is rejected for `nth-of-type` forms. Grouped regression cases remain in `color_test.go`. Next: CSS attribute selector case flags, escaped identifiers, pseudo-elements, and improved parser validation. Runtime validation remains outstanding.


L384 follow-up: completed the attribute-selector matching path for all six supported operators and added regression coverage for presence, token, language-prefix, prefix, suffix, and substring matching. Tests remain in `color_test.go`; runtime validation remains outstanding.


### L385 — attribute flags and malformed combinators

Implemented `[attr operator value i]` and `[attr operator value s]` handling with ASCII-only case folding for `i`. Default matching remains case-sensitive. Improved combinator syntax validation for dangling and repeated operators. Grouped tests remain in `color_test.go`. Next: CSS escaped identifiers and string escapes, then pseudo-elements and at-rule handling. Runtime validation remains outstanding.


### L386 — escaped identifiers

Implemented escaped identifier parsing for ID, class, and type selectors, including simple escapes and hexadecimal code-point escapes. The scanner no longer treats escaped whitespace or punctuation as selector separators. Added tests in the existing `color_test.go`. Remaining work includes attribute-name escapes, CSS string escapes, full tokenization, pseudo-elements, and at-rules. Runtime validation remains outstanding.


### L387 — attribute selector escapes

Implemented escape decoding in CSS attribute selectors: escaped attribute names, unquoted values, quoted string values, escaped quotes, hexadecimal code points, and newline continuations. Updated selector scanning so escaped delimiters do not terminate attribute selectors. Regression tests remain grouped in `color_test.go`. Remaining selector work includes namespace handling, pseudo-elements, full tokenization, and at-rules. Runtime validation remains outstanding.


L387 follow-up: reject attribute selectors containing unescaped whitespace inside identifier tokens. Regression coverage includes malformed presence, equality, and unquoted-value forms.


### L388 — CSS :lang() selector support (2026-12-16)

Added static :lang() matching using nearest inherited XML xml:lang or unqualified lang. An empty nearer declaration stops inheritance. Matching is ASCII case-insensitive and accepts comma-separated quoted/unquoted ranges, wildcard *, and terminal -* subtag ranges. The pseudo-class contributes class-level specificity; malformed empty range-list entries are rejected.

Grouped tests remain in color_test.go. Source and tests are committed but not executed; formatting, focused/full Go tests, vet, and independent browser comparison remain outstanding.

### L389 — CSS selector-list and functional-argument tokenization (2026-12-16)

Selector-list splitting now skips escaped identifier delimiters and quoted string contents. Functional pseudo-class argument scanning honors CSS escapes and enforces the configured CSS nesting depth. Grouped tests in color_test.go cover escaped commas, quoted commas, nested functional selectors, and over-depth rejection. Source/tests are committed but not executed; formatting, Go tests, vet, and independent renderer comparison remain outstanding.

Next L390: namespace-aware type and attribute selector semantics, including default/prefixed namespaces and undeclared-prefix rejection.

### L390 — CSS namespace selectors (2026-12-16)

Implemented @namespace declaration parsing and namespace-aware selector matching for prefixed type/attribute names, wildcard namespace, explicit empty namespace, and default namespace on type/universal selectors. XML namespace URIs are retained on parsed nodes; foreign elements remain distinct. Undeclared prefixes are ignored rather than aliased. Grouped tests are in color_test.go.

### L391 — balanced CSS rule blocks (2026-12-16)

Stylesheet scanning now balances nested braces and ignores escaped/quoted brace delimiters. Unsupported block at-rules are skipped as whole blocks so their nested declarations cannot leak into ordinary style rules. Added grouped regressions in color_test.go.

Runtime validation remains outstanding: Go tests, gofmt, vet, and independent renderer comparison have not been run.

Next L392: harden @namespace grammar/order and at-rule handling for @import, @media, @supports, @layer, and unknown at-rules.

### L392 — CSS at-rule isolation (2026-12-16)

Added safe skipping for leading @import/@charset statements and unsupported statement/block at-rules. @namespace declarations after leading imports remain effective; nested @media/@supports/@layer blocks are skipped whole so their declarations are not applied accidentally. Added grouped regressions in color_test.go.

Next L393: declaration tokenizer boundaries for quoted strings, nested functions, escaped identifiers, and top-level !important.

### L393 — CSS declaration tokenization (2026-12-16)

Improved malformed delimiter recovery and added grouped coverage for quoted separators, nested function separators, escaped property identifiers, custom-property strings containing !important, and valid declarations after malformed ones. No new test file was added.

Next L394: bounded :dir(ltr)/:dir(rtl) matching using explicit inherited dir attributes only; dir=auto remains unresolved without text-direction analysis.

### L394 — CSS :dir() (2026-12-16)

Implemented :dir(ltr)/:dir(rtl) using explicit inherited dir attributes only. Nearest override wins; dir=auto and invalid values remain unresolved rather than guessed. Added grouped tests for inheritance, override, validation, and specificity.

Next L395: validate functional pseudo-class selector lists and nested specificity/error handling.

### L395 — functional pseudo-class selector lists (2026-12-16)

Separated forgiving selector lists (:is(), :where()) from strict lists (:not(), nth-child(... of ...)). Invalid members are ignored only for forgiving forms; strict forms reject the selector. :where() arguments are validated without adding specificity. Added grouped tests in color_test.go.

Next L396: audit attribute selector flags, operators, escaping, empty values, and namespace matching.

### L396 — CSS attribute selectors (2026-12-16)

Fixed empty quoted attribute values and wildcard namespace matching. Candidate attributes are all evaluated deterministically; wildcard local-name forms and `i`/`s` case flags are covered. Empty search operands remain non-matching for substring/token operators. Grouped tests remain in color_test.go.

Next L397: audit namespace-aware type selectors, nth-child filtering, and sibling-position semantics.

### L397 — structural pseudo-classes and An+B parsing (2026-12-16)

Tightened An+B whitespace grammar and hardened `nth-child(... of ...)` scanning for escapes and balanced delimiters. Added grouped tests for malformed formulas, filtered selector-list positions, reverse positions, and independent SVG/foreign `:nth-of-type()` counting.

Next L398: audit namespace-qualified universal selectors and escaped selector names.

### L398 — namespace universal selectors and escapes (2026-12-16)

Preserved escaped pipe delimiters in CSS identifiers and added regression coverage for prefix|*, *|*, and |* element selectors across SVG, foreign, and no-namespace nodes. Tests remain grouped in color_test.go.

Next L399: audit escaped namespace prefixes and nested functional pseudo-class namespace resolution.

### L399 — nested namespace selector resolution (2026-12-16)

Default namespaces now propagate into `:is()`, `:not()`, `:where()`, and `nth-child(... of ...)` selector arguments without rewriting class/ID/attribute selectors. Added tests for nested selectors and escaped namespace prefix/local-name forms, including malformed escapes.

Next L400: audit namespace declaration parsing, redeclarations, invalid URI tokens, and forgiving/strict selector lists after resolution.

L399 follow-up: preserved forgiving versus strict functional selector-list semantics during default namespace expansion (`:is()` / `:where()` versus `:not()`). Regression tests remain in color_test.go.

### L400 — namespace declaration tokenization (2026-12-16)

Reworked `@namespace` parsing to tokenize quoted URI and `url(...)` values rather than splitting on whitespace. Prefix escapes are decoded; duplicate prefixes update bindings; reserved `xml`/`xmlns` handling is enforced. Invalid declarations are skipped while later declarations and rules remain available. Tests cover URI whitespace, URL values, default namespaces, escaped prefixes, redeclarations, and malformed declarations.

Next L401: audit declaration ordering, style-element namespace scope, imports, and default namespace reset.

### L401 — namespace scope and URL escapes (2026-12-16)

Unquoted namespace `url(...)` values now decode escaped whitespace. Regression tests cover independent namespace maps across style elements, declarations appearing after style rules, and empty default namespace behavior.

Next L402: verify namespace-aware type and attribute selector matching against XML expanded names end-to-end.

### L402 — wildcard namespace matching (2026-12-16)

Fixed universal namespace element selectors bypassing remaining compound constraints and universal namespace attribute selectors ignoring requested values. Added grouped positive/negative regression cases in color_test.go.

Next L403: validate expanded-name matching for XML element/attribute namespaces and reserved XML namespace attributes.
## L407 — Normative inventory seed: paths and basic shapes (2026-12-16)

This is the first bounded S0 clause inventory slice. Normative baseline: SVG 1.1 Second Edition, Chapter 8 (Paths) and Chapter 9 (Basic Shapes), with SVG 2 Geometry Properties tracked as a separate delta rather than silently merged into SVG 1.1. Status below is source-audited only; the repository's existing fixtures have not been executed in this environment.

| Normative area | Required behavior slice | Implementation trace | Existing focused evidence | Status / open gap |
|---|---|---|---|---|
| SVG 1.1 §8.1–8.3; SVG 2 Paths | `path` element and `d` grammar; moveto/lineto/horizontal/vertical/curve/smooth/arc/close commands | `parsePathData`, `pathSegments`, path drawing and bounds helpers in `engine.go` | `path_parser_test.go`, `geometry_bounds_test.go` | Partial — audit malformed separators, repeated argument groups, arc flags, close-path current point, and degenerate segments clause by clause |
| SVG 1.1 §8.4; SVG 2 Paths | Path data error handling and path segment semantics | `parsePathData` / path segment consumers in `engine.go` | `path_parser_test.go` | Implemented subset — exact error recovery and all invalid-command cases need normative comparison |
| SVG 1.1 §9.2; SVG 2 Basic Shapes | `rect`: x/y/width/height defaults, negative dimensions, rounded corners | shape geometry and render dispatch in `engine.go` | `geometry_bounds_test.go` | Partial — `rx`/`ry` coupled defaulting and clamping require a dedicated normative matrix |
| SVG 1.1 §9.3; SVG 2 Basic Shapes | `circle`: center and radius defaults; non-negative radius | shape geometry and render dispatch in `engine.go` | `geometry_bounds_test.go` | Implemented subset — percentage/radius resolution and zero-radius raster semantics need clause-level audit |
| SVG 1.1 §9.4; SVG 2 Basic Shapes | `ellipse`: center and independent radii | shape geometry and render dispatch in `engine.go` | `geometry_bounds_test.go` | Partial — percentage resolution, zero radii, and negative radii failure behavior need normative review |
| SVG 1.1 §9.5; SVG 2 Basic Shapes | `line`: endpoints and zero-length behavior | shape geometry and render dispatch in `engine.go` | `geometry_bounds_test.go` | Partial — marker placement and cap behavior for zero-length lines require cross-feature acceptance |
| SVG 1.1 §9.6–9.7; SVG 2 Basic Shapes | `polyline` / `polygon`: points list parsing, implicit closure for polygon | shape geometry and render dispatch in `engine.go` | `geometry_bounds_test.go` | Partial — points grammar, malformed coordinate pairs, and close/fill semantics need dedicated audit |
| SVG 1.1 §11; SVG 2 Painting | Fill and stroke application to shape/path geometry | style and paint paths in `engine.go` | `color_test.go`, `path_parser_test.go` | Partial — this row is cross-cutting; stroke expansion, fill rules, markers, and paint order are separate rows in the next inventory increment |

Scope guard: this table does not imply all clauses within a cited section are complete. It identifies a finite set of implementation behaviors and current evidence pointers; the open gaps are explicit. The next inventory increment will cover coordinate systems, lengths, transforms, viewBox, and nested SVG viewports.

### L407 follow-up queue

1. Audit `rect` corner-radius clamping to half the corresponding dimensions, percentage-length resolution, and agreement between painted geometry and analytical bounds. Lone `rx` / `ry` coupling and negative-radius rejection are already implemented.
2. Audit `points` list tokenization and malformed pairs for `polyline` / `polygon`.
3. Audit path arc flags and command repetition, then add only missing regression cases to the existing `path_parser_test.go` / `geometry_bounds_test.go`.
4. Keep all new tests grouped with the existing geometry module; do not create one test file per shape.

### L407 source-audit correction

Before implementing the queued rounded-rectangle work, source inspection confirmed that the renderer already couples a lone `rx` / `ry` to the omitted counterpart and rejects negative corner radii. The remaining rounded-rectangle gaps are radius clamping to half the rectangle dimensions, percentage-length resolution, and consistency between painted geometry and analytical bounds. Avoid duplicate tests for already implemented coupling.

The `parseFloatPoints` helper silently drops malformed/non-finite coordinate pairs. Its normative error behavior is not yet resolved; retain this as an audit question rather than changing behavior based on assumption.


## L408 — Coordinate systems, viewBox, and preserveAspectRatio (2026-12-16)

Normative inventory increment: SVG 1.1 Second Edition §7 (Coordinate Systems, Transformations and Units), with SVG 2 coordinate-system and geometry-property deltas tracked separately.

| Area | Implementation trace | Existing evidence | Status / next audit |
|---|---|---|---|
| `viewBox` parsing | `parseViewBox` in `engine.go` | `viewbox_parser_test.go` | Partial — grammar and negative/zero extent handling are covered in source tests; renderer integration and error recovery need conformance comparison |
| `preserveAspectRatio` syntax | `parsePreserveAspectRatio` | `viewbox_parser_test.go` | Partial — all nine alignments and meet/slice/none matrix effects now have grouped regression cases; `defer` applicability by element type remains to audit |
| Root viewport mapping | `renderTreeWithBudget` | root rendering and viewport fixtures | Partial — full matrix alignment, clipping and non-zero destination bounds require broader integration coverage |
| Nested SVG viewport | `nestedSVGViewportSizeInParent`, `nestedSVGViewportOrigin`, `nestedSVGViewportMatrix` | `engine_viewport_test.go` | Partial — percentages, nested viewport restoration, and viewBox mapping exist; unit suffixes, negative dimensions, and transformed containing blocks need audit |
| Transform lists | `parseTransformList` and `multiplyFiniteMatrices` | `transform_test.go` | Partial — separators, composition order, finite arithmetic and function budgets have evidence; SVG 2 transform property/origin interactions remain unverified |

L408 adds grouped matrix regression cases for all nine alignments in both `meet` and `slice` modes, plus `none` non-uniform scaling (including ignored meet/slice tokens). These tests were added to the existing `viewbox_parser_test.go`; no test file was created.

Important limitation: source inspection is not runtime validation. No test execution is claimed in this update.



## L409 — Nested viewport absolute length units and SVG 2 compatibility delta (2026-12-16)

Source audit found that `number()` already converts SVG/CSS absolute lengths to CSS px at 96 dpi (`in`, `cm`, `mm`, `Q`, `pt`, `pc`, and `px`), and `nestedSVGLength` delegates non-percentage values to it. L409 therefore adds regression coverage rather than duplicate conversion code: unit conversion, viewport percentage basis, unsupported/context-dependent units falling back, and nested SVG `x`/`y`/`width`/`height` integration. Tests are grouped in `engine_viewport_test.go`.

SVG 2 compatibility delta: the 2026 SVG 2 Changes document records removal of the legacy `defer` keyword from `preserveAspectRatio`; the current parser still accepts it as a legacy syntax extension and discards the token before applying alignment. This is a deliberate compatibility divergence, not a claim of strict SVG 2 grammar conformance. A future strict-mode/version policy is needed before removing acceptance.

Remaining coordinate-system gaps: CSS font-relative and viewport-relative units (`em`, `rem`, `vw`, `vh`) require a defined font/CSS viewport context and are not resolved by the current nested viewport helper; transformed containing-block percentage behavior and root/nested clipping still need integration tests. No test execution is claimed.



## L410 — Transformed nested SVG viewport clipping (2026-12-16)

Added a grouped rendering regression in `engine_viewport_test.go` for a nested SVG with a 45-degree transform and oversized descendant geometry. The case contrasts default/hidden viewport clipping with `overflow="visible"`, checking an interior pixel and a painted point outside the rotated viewport. This extends L408's matrix-level meet/slice coverage into render integration.

Implementation audit: `compositeNestedSVGViewport` inverse-maps destination pixel centers into the parent user coordinate system before testing the viewport rectangle, so the clipping test exercises the intended affine-space behavior. `nestedSVGParentViewportSize` still estimates dimensions from independent matrix-column magnitudes when viewport context is absent; that fallback is not a reliable reconstruction for rotated/skewed containing blocks and remains a known gap. Normal root rendering seeds viewport context in the render budget; do not treat the fallback as conformant under arbitrary affine transforms. The new test has not been executed.



## L411 — `use` viewport-relative coordinate integration (2026-12-16)

Source audit confirms the `use` rendering branch resolves `x` and `y` through `nestedSVGLength` using the active viewport dimensions from `temporarySurfaceBudget`, with a fallback derived from the current transform and destination bounds when context is unavailable. Added a consolidated integration regression to `engine_viewport_test.go` covering percentage coordinates, an absolute inch coordinate, and an element transform on the `use` node. This is a targeted integration check; it does not establish full `<use>` conformance.

Known boundary: the fallback viewport reconstruction is still not reliable for arbitrary skewed affine transforms. The main render path normally seeds viewport dimensions from the root or nested SVG. Additional coverage is required for `use` inside nested viewports, symbol width/height overrides with viewBox, and percentage references after nested SVG transitions. The new test remains unexecuted.



## L412 — `<use>`-instantiated symbol viewport sizing (2026-12-16)

Added a grouped render-level regression in `engine_viewport_test.go` for `<use>` referencing a `<symbol viewBox>`. It checks absolute use width/height, percentage width/height resolved against the containing SVG viewport, and default `xMidYMid meet` letterboxing in the resulting instance viewport. This is a targeted check of the existing symbol-to-nested-SVG instantiation path, not a claim of complete `<use>` conformance. The regression has not been executed.

The implementation clones a referenced symbol as an SVG viewport and copies valid use-level width/height overrides. Remaining work includes auditing symbol intrinsic dimension defaults, invalid/negative override handling against the applicable SVG 2 algorithm, nested symbol/use chains, and ensuring viewport context restoration on all exits. The missing-context affine fallback remains an independent known gap.



## L413 — Nested `<use>` viewport context and dimension validation (2026-12-16)

Added two grouped regressions to `engine_viewport_test.go`: (1) a symbol instance whose nested `<use>` resolves percentage coordinates against the symbol's `viewBox`, followed by a sibling root-level `<use>` that must see the restored root viewport; (2) direct validation coverage for use-level symbol viewport dimension overrides across zero, positive numeric, percentage, absolute-unit, negative, malformed, and non-finite values. These tests exercise the existing scoped viewport push/restore and override-validation helper. They are not yet executed and do not establish full SVG 2 symbol conformance.

The current helper treats zero as a syntactically valid non-negative override; the viewport renderer subsequently treats a zero used dimension as non-rendering. Negative or malformed overrides are ignored so the referenced symbol's own dimension remains. This implementation behavior is now pinned by tests but still requires exact normative cross-check for symbol intrinsic defaults and all value classes. The arbitrary-skew missing-context fallback remains unresolved; no speculative production change was made in this pass.



## L414 — SVG path arc degeneracy and rendering equivalence (2026-12-16)

Normative slice: SVG path elliptical-arc handling. When either radius is zero, the arc segment is rendered as a straight line to the endpoint; when the endpoint equals the current point, the arc contributes no segment. The large-arc and sweep flags do not change either degeneracy rule.

Added TestSVGArcDegenerateRenderingMatchesLineAndNoOp to the existing consolidated path_parser_test.go. It compares rendered pixel buffers for all four large-arc/sweep flag combinations: zero-x-radius arcs against an equivalent line, and coincident-endpoint arcs against a move-only path. This is deliberately grouped in the existing path module test file.

Status: regression authored, not executed. Do not count this row as Executed or Accepted until focused and full Go tests run. Independent renderer comparison remains outstanding. Next S1 work: audit arc radii correction and endpoint-to-center conversion at extreme finite coordinates, then cross-check path fill/stroke/marker behavior for degenerate segments. Keep the nested viewport affine missing-context fallback as a separately tracked known gap.


## L415 — SVG path compact arc-flag grammar (2026-12-16)

The elliptical-arc grammar defines each large-arc and sweep flag as a single character. These flags may be adjacent to one another and to the following coordinate, so ordinary floating-point tokenization cannot be applied at those two argument positions. The tokenizer already has command-aware flag handling; this slice adds equivalence regressions to guard it.

Added TestSVGArcCompactFlagTokenization to the consolidated path_parser_test.go. Cases cover adjacent flags plus an adjacent positive x coordinate, a signed x coordinate, relative arc commands, and repeated arc parameter groups. Each compact spelling is parsed and compared structurally with its whitespace-separated equivalent.

Status: tests authored, not executed. Focused and full Go test execution and independent renderer comparison remain pending. Next: verify separator edge cases around compact flags, then path marker semantics at zero-length and degenerate arc vertices.


## L416 — SVG elliptical arc negative radii normalization (2026-12-16)

SVG 1.1 Appendix F.6.2 and SVG 2 §9.5.1 specify that negative signs on elliptical-arc radii are dropped and the absolute values are used. The parser previously rejected negative rx/ry values before they reached arcToPoints, even though the geometry conversion already normalizes radii with math.Abs.

Implementation: removed the premature negative-radius rejection in the A/a path-command parser. The existing arc conversion remains responsible for using absolute radii. Added TestSVGArcNegativeRadiiUseAbsoluteValues to the consolidated path_parser_test.go; it compares parsed geometry and rendered pixels for negative rx, negative ry, and both negative.

Status: implementation and regression tests committed; tests not executed in this environment. Focused/full Go test runs and independent renderer comparison remain pending. Next: handle out-of-range arc flag numeric values per the SVG 1.1/2 implementation notes, and verify parser tokenization permits the complete specified flag grammar.


## L417 — Zero-length SVG subpath stroke-linecap (2026-12-16)

SVG 2 §9.4 and §9.5.3 define effective path direction and require zero-length subpaths to paint round/square linecaps. For a wholly zero-length path, its effective tangent points along positive X. The renderer already emitted a round disk but omitted square caps because its cap construction returned when the adjacent-point distance was zero.

Implementation: affineStrokeSolid now detects a wholly zero-length subpath before building segment polygons. It paints a full disk for round, an axis-aligned centered square for square (positive-X effective tangent), and nothing for butt. The generated geometry is transformed and passed through the same paint-union path as other stroke geometry.

Added TestSVGZeroLengthSubpathLineCapRendering to path_parser_test.go, checking butt/round/square at center, corner, and outside pixels. Status: implementation and tests committed; not executed. Follow-up: verify zero-length segments at the start/end of otherwise non-zero paths use the nearest non-zero segment's effective tangent, and cover closed subpaths plus marker vertices.


## L418 — Closed single-point zero-length subpaths (2026-12-16)

Follow-up inspection found that the previous L417 all-zero stroke branch was unreachable for the valid path form `M x y Z`: parsing preserves a one-point closed subpath, but both renderStrokePaint and affineStrokePaintPolygon rejected fewer than two points before the zero-length handler. affineStrokeSolid had the same guard. Updated the three guards to allow exactly one point only when the subpath is closed; the existing all-zero handler then paints the round disk or positive-X-oriented square, while butt paints nothing. Added TestSVGClosedZeroLengthSubpathLineCapRendering in path_parser_test.go for all three cap values. Tests not executed. Remaining: verify dash-array behavior and zero-length segments embedded in non-zero paths.


## L419 — Marker orientation across zero-length segments (2026-12-16)

SVG 2 §9.4 defines the direction of zero-length segments by inheriting the nearest non-zero segment tangent: the start direction inherits the preceding segment when present, otherwise the following segment; the end direction uses the following segment when present, otherwise the preceding segment. An entirely zero-length path uses the positive X axis. Marker auto orientation at a vertex uses the incoming and outgoing directions and their bisector.

Added grouped regressions in marker_test.go for a leading zero segment, trailing zero segment, a single zero segment between perpendicular segments, runs of consecutive zero segments, and an entirely zero-length path. Existing markerOrientation implementation already searches for nearest non-zero incoming/outgoing vectors; this slice records and exercises that behavior rather than changing production code. Tests not executed. Next: end-to-end marker rendering for consecutive moveto subpaths and verify marker count/placement at zero-length vertices.


## L420 — Marker rendering at zero-length and moveto vertices (2026-12-16)

Added end-to-end rendering regressions in marker_test.go for marker-mid at a repeated vertex created by a zero-length line segment, and at an intermediate one-point subpath created by consecutive moveto commands. Both tests assert visible marker geometry at the intermediate vertex. The current marker index enumeration appears to include these cases; this slice adds rendered-output coverage without changing production code. Tests not executed. Next inspect zero-length marker-start/end behavior on single-point first/last subpaths and verify closed-subpath marker placement.


## L421 — Start/end markers on single-point boundary subpaths (2026-12-16)

Added an end-to-end rendering regression in marker_test.go for a path consisting of two moveto-only single-point subpaths. It assigns distinct red marker-start and blue marker-end markers and asserts that the first path-data vertex receives marker-start (with auto-start-reverse) and the final path-data vertex receives marker-end. The existing renderMarkers enumeration selects the first vertex of the first non-empty subpath and the last vertex of the final non-empty subpath, so no production change was indicated by inspection. Tests not executed. Next verify marker-mid multiplicity at repeated coordinates and closed-path zero-length closing vertices.


## L422 — Markers around a zero-length closing segment (2026-12-16)

Added a consolidated end-to-end rendering test for path data `M1 2 L6 2 L1 2 Z`. The path's explicit return vertex coincides with its start, and Z adds a further coincident closing vertex. The test checks marker-mid at the repeated pre-close vertex and marker-end at the explicit close vertex using a fixed orientation and visible red marker geometry. No production change was made in this slice. Tests not executed. Next inspect marker orientation and stacking where multiple marker positions share the same coordinates.


## L423 — Coincident marker paint order (2026-12-16)

Added an end-to-end rendering test with a three-vertex all-zero path and distinct red, green, and blue marker-start, marker-mid, and marker-end definitions. All three markers occupy the same coordinate; the visible pixel must be blue, confirming the SVG marker paint order start → mid → end. The current renderer already iterates marker properties in this order, so no production change was indicated. Tests not executed. Next inspect automatic orientation and context when all marker positions coincide.


## L424 — Closed-path endpoint marker orientation (2026-12-16)

Added table-driven unit coverage for markerOrientation at both ends of a closed path whose closepath segment is zero-length, confirming wrapped tangent lookup and the opposing-tangent fallback. Also covers auto-start-reverse and a non-degenerate closed corner's bisected tangent. This is regression coverage for the existing implementation; no production change made. Tests not executed. Next cover marker orientation when the entire closed subpath has no non-zero segments and curve segments degenerate to zero length.


## L425 — All-zero closed line and curve marker orientation (2026-12-16)

Added TestClosedAllZeroLengthPathMarkerOrientationFallback for closed subpaths composed entirely of zero-length line segments and entirely of a degenerate cubic curve. It asserts the positive-X fallback at every vertex and the 180-degree auto-start-reverse result at the start vertex. No production change made; tests not executed. Next assess SVG marker rendering with marker clipping and opacity when multiple coincident markers overlap.


## L437 — Marker overflow clipping and opacity composition (2026-12-16)

Added `TestMarkerOverflowClippingPrecedesMarkerOpacity` to the existing consolidated `marker_test.go`. The grouped hidden/visible overflow cases render marker content extending beyond its viewport while the marker element has `opacity="0.5"`. The test checks that an interior marker pixel is composited at half opacity, hidden overflow leaves the exterior pixel transparent, and visible overflow retains the half-opacity exterior pixel.

This pins the ordering between marker viewport clipping and marker-level opacity without creating another test file. It exercises the existing isolated marker surface and viewport compositing paths; no production behavior was changed. Status: authored, not executed. Focused/full Go execution and independent renderer comparison remain outstanding. Next marker slice: audit marker clipping interactions with transformed viewBox mapping and nested marker content, then test marker opacity with overlapping start/mid/end instances at coincident coordinates.


## L438 — Marker descendant ClipPath composition (2026-12-16)

Added `TestMarkerDescendantClipPathRestrictsMarkerContent` to the consolidated `marker_test.go`. The marker viewport is wider than a child rect's userSpaceOnUse ClipPath, and the rendered assertions distinguish a pixel inside the clip region from a pixel outside it but still inside the marker viewport. This checks that marker descendants preserve normal clipPath processing in the marker's mapped coordinate system. No production change was made. Status: authored, not executed. Next: cover marker descendants using Mask, then Filter, retaining the same single marker test file.


## L439 — Marker descendant Mask composition (2026-12-16)

Added `TestMarkerDescendantMaskRestrictsMarkerContent` to the existing consolidated `marker_test.go`. A marker child rectangle is wider than an alpha mask's white region; pixel assertions verify that content inside the mask remains opaque red and content outside the mask is transparent while still within the marker viewport. The mask uses userSpaceOnUse for both region and content coordinates, exercising mask application after marker viewBox/placement mapping. No production change was made. Status: authored, not executed. Next: add a focused marker-descendant Filter regression, then audit coordinate and compositing interactions across these effects.


## L440 — Marker descendant Filter composition (2026-12-16)

Added `TestMarkerDescendantFilterOffsetsMarkerContent` to the consolidated `marker_test.go`. A marker child rectangle uses an SVG filter containing `feOffset`; the test checks that the rendered red pixel moves to the expected marker-local coordinate and that the original source position remains transparent. The expanded filter region prevents the default filter bounds from obscuring the offset behavior. No production change was made. Status: authored, not executed. Next: review shared temporary-surface budgeting and compositing for nested marker effects, then run focused tests when execution access is available.


## L441 — Marker viewBox meet mapping and reference coordinates (2026-12-16)

Added `TestMarkerViewBoxMeetMappingAppliesReferenceCoordinates` to `marker_test.go`. The marker viewBox has a different aspect ratio from its viewport and uses `xMidYMid meet`; assertions check painted content at the mapped reference anchor and transparency in the horizontal letterbox. This exercises viewBox scale/translation and refX/refY composition in end-to-end marker rendering. No production change was made. Status: authored, not executed. Next: add a combined descendant-effect regression (Filter + Mask + ClipPath), then inspect marker transform and non-scaling-stroke behavior.


## L442 — Marker descendant Filter + Mask + ClipPath composition (2026-12-16)

Added `TestMarkerDescendantFilterMaskAndClipPathCompose` to the consolidated `marker_test.go`. One marker child paint applies an `feOffset` filter, a bounded alpha mask, and a user-space clipPath together. Pixel assertions verify visible output within the combined region and transparency beyond the mask/clip boundary while remaining inside the marker viewport. This is a cross-effect integration regression; no production code changed. Status: authored, not executed. Next: cover `vector-effect="non-scaling-stroke"` marker placement and inspect the existing transformed-path tangent handling.


## L443 — Non-scaling marker transformed tangent and anchor (2026-12-16)

Added `TestNonScalingStrokeMarkerMatchesEquivalentTransformedPath` to `marker_test.go`. It compares complete raster output for a non-uniformly scaled path using `vector-effect="non-scaling-stroke"` against the geometrically equivalent path authored directly in transformed coordinates. Equality covers both the marker anchor and its automatic tangent orientation while preserving stroke-width marker sizing. No production change was made. Status: authored, not executed. Next: audit marker reference recursion and depth-limit behavior, including nested markers in marker descendants.


## L444 — Recursive marker reference cycle termination (2026-12-16)

Added `TestMarkerReferenceCyclesTerminate` to the consolidated `marker_test.go`. The grouped self-reference and mutual-reference fixtures ensure recursive marker descendants terminate safely and do not suppress the outer marker's own painted content. This covers the marker ID use-stack guard along the nested render path without creating additional test files. Status: authored, not executed. Next: exercise the maximum SVG reference-depth guard using a deliberately deep but acyclic marker chain, and verify that temporary marker surfaces are released on error paths.


## L445 — Acyclic nested marker reference chain (2026-12-16)

Added `TestNestedMarkerReferencesRenderAcyclicChain` to the consolidated `marker_test.go`. Three marker definitions form an acyclic nested reference chain; each level paints a distinct color and references the next level through a descendant path's `marker-end`. The test verifies that all three levels contribute visible pixels, complementing L444's self- and mutual-cycle termination cases. Status: authored, not executed. Next: inspect the shared SVG reference-depth guard and add a boundary-focused regression using the actual configured limit rather than assuming a numeric threshold.


## L446 — Nested marker reference depth limit (2026-12-16)

Added `TestNestedMarkerReferencesRespectReferenceDepthLimit` to `marker_test.go`. The fixture builds an acyclic marker chain with `maxSVGReferenceDepth + 1` marker definitions and asserts that rendering returns `ErrDocumentTooComplex` at the configured boundary (currently 256). This exercises the same guard used by nested SVG references without hard-coding the threshold in the test. Status: authored, not executed.


## L447 — Marker depth-error resource unwinding (2026-12-16)

Strengthened `TestNestedMarkerReferencesRespectReferenceDepthLimit` to call `renderTreeWithBudget` with an observable render-scoped budget. In addition to requiring `ErrDocumentTooComplex`, it now asserts that all marker temporary surfaces have been released (`usedPixels == 0`) and that mask/filter reference stacks are empty after the recursive error unwinds. It also checks that the pattern-context cache is closed. Status: authored, not executed.


L447 follow-up: the pattern-cache cleanup assertion checks that the cache pointer is nil after `renderTreeWithBudget` closes the render-scoped cache.


## L481 — Marker percentage reference coordinates and viewBox mapping (2026-12-16)

Added `TestRenderMarkerPercentageReferenceCoordinatesMatchViewBoxUnits` to the existing `marker_test.go`. It compares complete rendered rasters for percentage and equivalent numeric reference coordinates under a non-zero-origin, non-square marker viewBox with `xMidYMid meet`. This is regression coverage only; it does not claim runtime success or full SVG marker conformance. No new test file and no production change.

Next: L482 — exercise marker-start/mid/end placement across compound subpaths under composed rotation, non-uniform scale, and skew, using equivalent world-space fixtures and the same consolidated test file. Run focused Go tests, full `go test ./...`, `go vet ./...`, and a named independent renderer comparison when local execution is available.


## L482 — Compound-subpath marker placement under affine transforms (2026-12-16)

Added `TestRenderCompoundSubpathMarkersUnderAffineTransformMatchWorldGeometry` to the existing `marker_test.go`. It compares full raster output for a compound two-subpath path with all three marker properties under an affine matrix against equivalent world-space path geometry. The matrix combines non-uniform scale, shear, and translation; the fixture also exercises `auto-start-reverse` and `non-scaling-stroke`. This is authored regression coverage, not a verified pass. No production change or new test file.

Next: L483 — isolate open/closed subpath marker-start/mid/end semantics and check which vertices receive each marker according to SVG path marker rules, using the same consolidated test file.


## L483 — Marker endpoint semantics across compound and closed subpaths (2026-12-16)

Added three render-level cases to the existing `marker_test.go`:

- `TestRenderMarkerStartAndEndUseWholeCompoundPathEndpoints`
- `TestRenderMarkerMidCoversInteriorVerticesAcrossSubpathBoundary`
- `TestRenderClosedCompoundPathMarkersKeepGlobalEndpoints`

These isolate global path-data endpoints from intermediate subpath endpoints and verify mid markers at the interior vertices around a subpath boundary. SVG 2 section 13.7.2 states that marker-start/end refer to the first/last vertex of the path data, and marker-mid applies to every other vertex. Source inspection agrees with the current index selection, so this increment adds tests but does not alter production code. Authored, not executed.

Next: L484 — verify paint order and overlapping marker placement at closed-subpath vertices with distinguishable marker artwork.


## L484 — Closed-subpath marker overlap and paint order (2026-12-16)

Added two tests to the existing `marker_test.go`:

- `TestRenderClosedSubpathStartAndEndMarkersPaintInDefinedOrder` uses distinguishable colors to verify coincident closed-subpath start/end placement and the expected topmost marker paint.
- `TestRenderMarkerMidPaintsAtClosedSubpathInteriorVerticesOnly` checks mid markers at internal vertices without painting at the global endpoint.

The tests are authored but not run, so their pixel expectations are not claimed as passing. No production change.

Next: L485 — check marker orientation at coincident closed-path endpoints and sharp joins with asymmetric marker artwork.


## L485 — Marker orientation at starts and sharp joins (2026-12-16)

Added two render equivalence cases to the existing `marker_test.go`, using asymmetric arrow artwork:

- `TestRenderMarkerAutoStartReverseMatchesExplicitHalfTurn` compares auto-start-reverse with explicit 180 degrees.
- `TestRenderMarkerAutoSharpJoinMatchesExplicitBisectorAngle` compares auto orientation at an east-to-north join with an explicit -45-degree angle.

Authored, not executed. No production code changed.

Next: L486 — verify equivalent angle units (deg/grad/rad/turn) and auto tangent wrapping at a closed-subpath seam.


## L486 — Explicit angle units and closed-path seam orientation (2026-12-16)

Added two test groups in `marker_test.go`:

- Compare `100grad`, `1.5707963267948966rad`, and `0.25turn` with `90deg`.
- Compare `auto` at a closed path's first vertex with the explicit bisector angle formed by the closing and opening segments.

Authored, not executed; no production code changed.

Next: L487 — audit repeated vertices, zero-length paths, and 180-degree tangent reversals against SVG marker orientation rules.


## L487 — Degenerate marker tangent fixtures (2026-12-16)

Added two cases in `marker_test.go` for repeated vertices and all-zero-length paths. Both compare auto orientation with explicit zero degrees using asymmetric marker artwork. The exact 180-degree reversal fallback remains open pending specification confirmation.

Authored, not executed; no production change.

Next: L488 — establish the normative auto-orientation fallback at exact reversals and at repeated zero-length vertices around closed seams.


## L488 — Reversal fallback and repeated zero-length vertices (2026-12-16)

Added two regression cases to `marker_test.go`: exact 180-degree reversal uses the incoming direction; multiple repeated zero-length vertices retain the same inherited direction. This matches SVG 2's marker orientation and path directionality rules. Existing implementation already has the incoming-vector fallback; no production code changed.

Authored, not executed.

Next: L489 — cover leading/trailing zero-length segments at open-subpath endpoints and the positive-X fallback for fully degenerate subpaths.


## L489 — Open-subpath endpoint directionality (2026-12-16)

Added three marker-orientation regression tests for leading zero-length segments at an open start, trailing zero-length segments at an open end, and the positive-X fallback at an all-zero-length open end. The tests follow SVG 2 path directionality and marker rendering rules. Production code unchanged; tests authored but not executed.

Next: L490 — verify tangent lookup isolation across moveto boundaries and wrapping at closed-subpath seams with adjacent zero-length segments.


## L491 — Basic-shape marker orientation parity (2026-12-16)

Added `TestRenderSVGBasicShapeMarkerOrientationMatchesEquivalentPath` to the existing `marker_test.go`. For line, polyline, polygon, rectangle, circle, and ellipse, the test compares complete rendered rasters against explicitly equivalent Path geometry for `marker-start`, `marker-mid`, and `marker-end`, using asymmetric marker artwork with `orient="auto"`. This checks both marker vertex selection and automatic tangent resolution without creating another test file. Status: authored, not executed; no production change is claimed. If a parity mismatch appears when tests are run, trace basic-shape path construction and marker dispatch before changing implementation. Next: extend equivalent-geometry parity to `auto-start-reverse` and explicit orientation angles, then inspect zero/degenerate basic-shape dimensions. Independent renderer comparison and Go execution remain outstanding; GitHub CI runner failures remain deferred.


## L492 — Basic-shape auto-start-reverse and fixed-angle parity (2026-12-16)

Extended the consolidated `marker_test.go` with `TestRenderSVGBasicShapeMarkerOrientationsMatchEquivalentPath`. The six SVG basic shape families are compared against equivalent Path geometry for `auto-start-reverse`, `90deg`, and `0.25turn`, across marker-start/mid/end. This specifically checks that start reversal is applied consistently while fixed-angle orientation remains independent of path tangents. Status: authored, not executed; no production change. Next: cover zero-width/zero-height and zero-radius basic shapes, then inspect marker placement and orientation fallback for degenerate equivalents. Keep all Marker tests in the existing file; Go and independent-renderer verification remain outstanding.


## L493 — Degenerate basic-shape marker semantics (2026-12-16)

Added `TestRenderDegenerateSVGBasicShapeMarkersMatchEquivalentPath` to the consolidated `marker_test.go`. Cases cover a zero-length line, repeated polyline vertices, a collinear polygon, zero-width/zero-height rectangles, a zero-radius circle, and ellipses with one zero radius. For each case, complete rasters are compared with equivalent degenerate Path data for marker-start/mid/end using `auto-start-reverse`. These are differential regressions, not assertions that any particular degenerate marker must paint. Status: authored, not executed. If parity fails, determine the normative equivalent-path behavior before changing shape conversion. Next: inspect marker placement for basic shapes with negative dimensions and rounded rectangles; retain the existing test file and do not claim runtime or reference-renderer acceptance.


## L494 — Rounded-rectangle marker endpoint parity (2026-12-16)

Added `TestRenderRoundedRectMarkerEndpointsMatchEquivalentPath` to `marker_test.go`. The fixtures cover independent `rx/ry`, radius inheritance, and radii clamping, comparing rounded-rectangle marker-start/end output with equivalent cubic Path outlines. The comparison focuses on endpoints because intermediate marker vertices depend on the implementation's curve flattening tolerance. Status: authored, not executed; cubic control points and rendering equivalence still require runtime verification. Next: inspect negative dimensions/invalid basic-shape geometry against SVG rules and add focused rejection/no-paint assertions only after confirming the renderer's error contract.


## L495 — Rounded-rectangle marker-mid vertex parity (2026-12-16)

Added `TestRenderRoundedRectMarkerMidMatchesEquivalentCubicPath` to the existing Marker test file. It compares rounded rectangles and equivalent cubic Path outlines at marker-mid for independent radii, inherited radii, and clamped radii, with `auto`, `auto-start-reverse`, and a fixed angle. This targets curve-flattened intermediate vertices and tangent parity, complementing L494's endpoint coverage. Status: authored, not executed. If pixel parity fails, inspect the curve flattening and marker tangent pipeline before modifying geometry. Next: audit negative rectangle dimensions and zero/negative basic-shape sizes against SVG's invalid-value handling; add assertions only after confirming the renderer's established parse/render contract.


## L496 — Negative basic-shape geometry with marker properties (2026-12-16)

Added `TestRenderMarkersOnInvalidNegativeBasicShapesReturnsGeometryError` to `marker_test.go`. It verifies that negative rectangle width/height and negative circle/ellipse radii produce the renderer's existing geometry errors even when marker-start, marker-mid, or marker-end is specified. Source inspection confirmed these checks occur in the basic-shape rendering branches before marker placement; this locks down the current error contract without changing production behavior. Status: authored, not executed. Next: cover valid marker geometry under element/group transforms and marker viewport transforms.


## L497 — Basic-shape Marker dispatch and nested transforms (2026-12-16)

Source audit found that the `rect`, `circle`, and `ellipse` render branches painted fill/stroke but did not invoke `renderMarkers`, unlike line, polygon, polyline, and path. This made earlier basic-shape marker parity tests insufficient: equal blank marker output could pass without exercising marker placement. Fixed the three branches to pass their generated closed geometry to `renderMarkers`. Added `TestRenderBasicShapeMarkersUnderNestedTransformsMatchEquivalentPath` in `marker_test.go`, comparing rect and equivalent Path marker-start/mid/end output under nested group affine transforms and an element skew transform. Status: implementation and regression authored; tests not executed. Re-audit earlier L491–L495 parity tests after execution, since they now exercise actual Marker painting.


## L498 — Assert visible Marker output on every SVG basic shape (2026-12-16)

Added `TestRenderMarkersAreVisibleAtExpectedVerticesOnAllBasicShapes` to the existing `marker_test.go`. The regression covers line, polyline, polygon, rect, circle, and ellipse. For each, it renders with marker-start/end and without marker properties, requires visible red marker pixels, and requires the output to differ from the no-marker rendering. This closes an important test-quality gap: differential parity alone can pass when both sides omit marker paint. Status: authored, not executed. Next: verify actual pixel placement/orientation and ensure closed basic-shape paths produce correct seam vertices.


## L498 — Assert visible Marker output on every SVG basic shape (2026-12-16)

Added `TestRenderMarkersAreVisibleAtExpectedVerticesOnAllBasicShapes` to the existing `marker_test.go`. The regression covers line, polyline, polygon, rect, circle, and ellipse. For each, it renders with marker-start/end and without marker properties, requires visible red marker pixels, and requires the output to differ from the no-marker rendering. This closes an important test-quality gap: differential parity alone can pass when both sides omit marker paint. Status: authored, not executed. Next: verify actual pixel placement/orientation and ensure closed basic-shape paths produce correct seam vertices.


## L502 — Repair nested-transform Marker parity fixture (2026-12-16)

Corrected the L497 test generator: it previously appended a bare attribute name (for example, `marker-start`) after already emitting all three Marker attributes, yielding malformed SVG markup. The test now renders one valid fixture per geometry with marker-start/mid/end all present and compares the transformed rect against its equivalent closed Path. Removed the redundant generic visibility test; the stronger expected-vertex regression remains. The test has not been executed. Next: validate closed basic-shape seam orientation and CSS cascade for marker overflow.


## L503 — Closed basic-shape Marker seam placement (2026-12-16)

Fixed a production gap in `engine.go`: rect, circle, and ellipse generated closed outlines for fill/stroke but passed marker point arrays without a repeated closing vertex. As a result, marker-end could be placed at the final sampled/corner point rather than the subpath's initial seam vertex. Marker placement now receives a copied point list with the first point appended; paint geometry remains unchanged. Polygon already had equivalent closing-vertex handling.

Added `TestRenderClosedBasicShapeMarkerEndUsesStartSeam` in `marker_test.go`. It compares marker-start and marker-end raster output for rect, polygon, circle, and ellipse under both fixed and auto orientation. Tests are authored but not executed. Next: validate auto-start-reverse seam direction and rounded-rectangle curve seam tangents, then review marker overflow CSS cascade.


## L504 — Closed-seam reverse orientation and Marker overflow cascade (2026-12-16)

Extended the consolidated Marker regressions in `marker_test.go`. Closed rect, polygon, circle, and ellipse now compare `marker-start orient="auto-start-reverse"` against `marker-end orient="auto"` at the shared seam, in addition to fixed and auto angle cases. The overflow regression now verifies inline CSS `style="overflow:…"` overrides the marker's presentation attribute in both directions (hidden → visible and visible → hidden). Tests are authored but not executed. Next: verify stylesheet selector cascade (not just inline style), and check rounded-rectangle seam tangents and marker-mid at curve subdivision vertices.


## L505 — Rounded-rectangle seam normalization and stylesheet cascade (2026-12-16)

Fixed the basic-rectangle Marker point sequence so the closed seam is appended only when the generated outline does not already end at its first point. Rounded rectangles' final flattened cubic already emits the starting coordinate; appending it again created a redundant zero-length seam vertex and could produce an extra `marker-mid`. Square-corner rectangles still receive the missing closing vertex. Added stylesheet-rule coverage for marker `overflow` precedence in both directions, alongside the inline-style cases. Tests authored but not executed. Next: inspect curve-subdivision marker-mid parity, stylesheet specificity/`!important` interactions, and SVG reference-renderer behavior.


## L506 — Marker curve vertices and overflow cascade priority (2026-12-16)

Plan: extend `marker_test.go` only. First audit whether marker-mid is emitted for SVG path vertices only or for curve-flattening samples; compare rounded-rectangle marker-mid output against an explicit Path only where the authored geometry has equivalent semantic vertices, avoiding false assumptions about flattening. Then extend the existing marker overflow render regression with selector specificity (element/class/ID), equal-specificity source order, and `!important` precedence against presentation attributes and normal rules. Inspect shared CSS cascade code before making a production change. Record any unsupported cascade behavior as a limitation rather than silently approximating it. Status: planned; no implementation or runtime pass claimed. Go tests and independent SVG renderer comparison remain outstanding.


L506 implementation update: source inspection confirmed path Marker placement consumes `pathSubpath.vertices`, while curve flattening is stored separately in `points`; the new single-cubic regression locks down that subdivision samples do not receive `marker-mid`. The existing consolidated overflow test now covers element/class/ID specificity, equal-specificity source order, and `!important` precedence (including an important low-specificity rule beating a normal ID rule). No production change was indicated by inspection. Tests are authored but not executed; SVG reference-renderer comparison remains outstanding. Next: audit rounded-rectangle marker-mid semantic vertices against the basic-shape geometry builder, then run the focused Marker tests.


L506 implementation follow-up: corrected rounded-rectangle Marker geometry. `roundedRectPath` remains the flattened raster outline, while the new `roundedRectMarkerVertices` supplies only the semantic endpoints of straight and curved segments plus the closing seam. The `rect` rendering branch now passes this semantic sequence to `renderMarkers`, preventing `marker-mid` from being emitted at cubic subdivision samples. Existing `TestRenderRoundedRectMarkerMidMatchesEquivalentCubicPath` in `marker_test.go` provides differential coverage for independent, inherited, and clamped radii. The CSS cascade and single-cubic tests are also in that same file. No additional test file was created. All regressions remain authored but unexecuted; reference-renderer comparison is outstanding. Next: audit circle/ellipse marker-mid semantic vertices, then execute the focused Marker suite.


## L507 — Circle/ellipse marker semantic vertices

Plan: determine the SVG 2 equivalent path for circle and ellipse, then compare implicit basic-shape markers against explicitly authored Path geometry. In particular, verify whether the current adaptive polygon points are incorrectly exposed as `marker-mid` positions. Implement semantic vertices separately from raster tessellation if confirmed. Cover marker-start/mid/end, closure seam, and orientation in the existing `marker_test.go` only. Runtime Go tests and independent renderer comparison are required before marking conformance verified. Status: planned.


L507 implementation update: confirmed against SVG 2 Basic Shapes that circle and ellipse equivalent paths consist of four clockwise quarter-arc segments beginning at 3 o'clock. Added `ellipseMarkerGeometry` to provide the four semantic vertices, repeated closing seam, and analytic tangents; the `circle`/`ellipse` rendering branch now uses this geometry for Marker placement while preserving adaptive polygon rasterization. Added consolidated implicit-shape versus explicit-four-arc-Path parity tests for start/mid/end and multiple orient modes in `marker_test.go`. No extra test file. Tests are authored but unexecuted; independent renderer parity remains outstanding.

## L508 — Basic-shape marker parity, shorthand, and painting order

Audit the equivalent-path semantics for all basic shapes and cover marker shorthand/inheritance and coincident-vertex painting order. Verify semantic tangent handling under transforms, including non-scaling-stroke. Extend only `marker_test.go`; production fixes must be tied to demonstrated mismatches. Run focused/full Go tests and independent browser/reference-renderer comparisons before claiming conformance. Status: planned.


L508 implementation update: introduced `markerProperty` to resolve `marker-start`, `marker-mid`, and `marker-end` through the `marker` shorthand and inherited ancestor values. Explicit child longhands override inherited shorthand; child shorthand overrides inherited longhands. Added consolidated coverage for presentation shorthand, stylesheet shorthand on a parent group, and both override directions. Remaining: same-element shorthand/longhand cascade ordering, coincident vertex paint order, nested `<use>` inheritance, and transformed tangent parity. Tests are authored but unexecuted.

## L509 — Marker declaration cascade and coincident vertex ordering

Audit cascade ordering for marker shorthand/longhands across presentation attributes, stylesheet specificity/order/importance, and inline declarations. Test marker-start/mid/end paint stacking when vertices coincide (closed seams and repeated/zero-length segments), and inherited marker values through nested groups and `<use>`. Keep coverage in `marker_test.go`; verify with focused/full Go tests and a reference renderer. Status: planned.


L509 implementation update: marker properties are now carried in computed `svgStyle` and inherited through normal descendants and `<use>` rendering contexts; `renderMarkers` reads those computed values. Added `<use>` inheritance parity coverage. Added a pixel-level stacking test for coincident marker-start/mid/end, asserting marker-end is topmost. Remaining: exact same-element shorthand/longhand cascade ordering across CSS origin/specificity/importance and inline declarations, plus degenerate basic-shape marker suppression. Tests are authored but unexecuted.

## L510 — Marker shorthand cascade and degenerate basic shapes

Implement/verify shorthand and longhand cascade precedence at the same element across presentation attributes, stylesheet source order/specificity/`!important`, and inline style. Verify nested `<use>` inheritance, then audit zero-size/zero-radius shapes to ensure disabled graphics do not emit markers. Keep tests in `marker_test.go`; run focused/full Go tests and reference-renderer comparisons before marking verified. Status: planned.


L510 implementation update: basic shapes with disabled zero dimensions/radii now skip Marker placement as well as paint: zero-width/height `rect`, zero-radius `circle`, and zero-x/y-radius `ellipse`. Added consolidated no-marker regressions. Relocated `ellipseMarkerGeometry` to `marker.go`. Remaining L510 gap: declaration-order-aware shorthand/longhand cascade on the same element; current computed helper gives an explicit longhand precedence whenever present, regardless of shorthand declaration order. Tests remain unexecuted.

## L511 — Marker shorthand declaration ordering and reference edge cases

Expand shorthand in declaration order for stylesheet and inline declarations, then test conflicts with longhands across selector specificity, source order, `!important`, and presentation attributes. Audit invalid/unresolved/cyclic marker references and inherited `none`. Keep regressions in `marker_test.go`; run focused/full Go tests and independent renderer comparisons. Status: planned.


L511 implementation update: marker shorthand and longhands now share a unified cascade resolver. It compares presentation attributes, stylesheet declarations, and inline declarations; stylesheet parsing retains declaration indices so shorthand/longhand order within one rule is preserved. Cascade comparison includes `!important`, selector specificity, rule source order, and inline origin. Added consolidated regressions for inline and stylesheet declaration order, importance, specificity, unresolved references, `none`, and recursive marker content. Tests authored but unexecuted.

## L512 — Marker viewport and reference-instance edge cases

Audit marker viewport overflow defaults, viewBox/preserveAspectRatio, refX/refY coordinate units, and invalid viewport dimensions. Verify context/inherited properties and nested `<use>` cycles. Extend `marker_test.go` only. Run focused/full tests and compare with a browser/reference renderer before marking conformance verified. Status: planned.


L512 implementation update: reviewed existing viewport behavior and test coverage for viewBox, preserveAspectRatio, clipping, overflow, percentages, affine transforms, and marker descendant filter/mask/clip composition. Fixed absolute CSS length conversion in `markerReferenceCoordinate` for px/in/cm/mm/pt/pc and extended the consolidated reference-coordinate test table. `em`/`ex` remain pending a computed font-size model. Runtime tests have not been executed.

## L513 — Marker computed lengths and inherited context

Resolve font-relative refX/refY units and CSS-wide values through computed style; audit marker dimension/unit invalid values and nested context-fill/context-stroke/currentColor propagation. Keep tests in `marker_test.go`; verify with focused/full Go tests and a browser/reference renderer.


L513 implementation update: `svgStyle` now carries inherited computed font size; `font-size` resolves absolute CSS units, `em`, `ex`, percentages, `larger`, and `smaller`. Marker `refX`/`refY` resolve `em`, `ex`, and `rem` using computed marker font size. Added direct unit coverage and rendered `1em` versus numeric-coordinate equivalence in `marker_test.go`. This is partial: `ex` is currently approximated as 0.5em and `rem` assumes a 16px root size; do not count these as full CSS font metric conformance. Tests are authored but not run.

## L514 — Marker CSS property semantics and font metrics

Implement root-computed `rem`, investigate true font x-height for `ex`, audit CSS-wide values on refX/refY, markerUnits and marker viewport invalid values, and nested context paint/currentColor propagation. Maintain one consolidated marker test file and verify with Go and browser/reference-renderer tests.


L514 implementation update: `rem` now resolves against the computed root font size for both computed `font-size` and Marker reference coordinates. `refX`/`refY` now honor `inherit`, `initial`, and `unset` as CSS-wide values, with inherited lengths computed in the ancestor's font context. Invalid `markerUnits` falls back to the SVG initial value `strokeWidth`. Tests added to `marker_test.go` cover root `rem` rendering, CSS-wide inheritance, and invalid `markerUnits`. `ex` remains an explicit approximation pending font x-height metrics. Tests are authored but not run.

## L515 — Marker viewport validation and context paint

Validate marker viewport dimensions and markerUnits invalid values; inspect nested context-fill/context-stroke/currentColor inheritance through marker and use trees. Preserve consolidated tests and defer CI runner failures.


## L515 implementation update — Marker viewport dimensions (2026-12-16)

Implemented SVG 2 marker viewport dimension handling in `marker.go`: omitted and malformed lexical values resolve to the initial value 3; numeric, percentage, and CSS absolute length units (`px`, `in`, `cm`, `mm`, `pt`, `pc`) are resolved; zero disables marker painting; negative values return a rendering error. Added consolidated helper and rendered regressions to `marker_test.go`. The implementation reuses the renderer's CSS absolute-length conversion and does not introduce a test file. Tests are authored but not executed; independent browser comparison remains outstanding. Context paint/currentColor inheritance and the `ex` font-metric limitation remain open.

## L516 — Marker content style isolation and context paint audit

- Verify SVG 2 marker-content style ancestry: properties on the referencing shape must not leak into marker descendants except through the explicit context-fill/context-stroke mechanism and other defined context properties.
- Add tests for context-fill/context-stroke with solid paint, `none`, URL paint servers, nested marker/use content, and currentColor inheritance from the marker's own ancestry.
- Confirm `<use>` shadow-tree inheritance does not accidentally cross the marker content boundary.
- Keep tests in `marker_test.go` and `context_paint_test.go` only; do not create more Marker test files.
- Execute focused/full Go tests and compare representative cases with a browser/reference renderer before acceptance.


L516 implementation update (2026-12-16): source audit found marker descendants were being computed from the referencing shape's style, causing host `color`/`currentColor` and other inherited paint properties to cross the marker-content boundary. Changed marker rendering to compute the marker's style from its own document ancestry, then explicitly transfer only the host context-fill/context-stroke paint and associated paint-server coordinate context. Added `TestRenderMarkerContentStyleDoesNotLeakFromReferencingElement` to `marker_test.go`, checking that host color changes do not alter marker currentColor while marker-local color does. Added a second regression for `fill="context-fill"` declared on the marker root, proving host paint reaches descendants through the marker root's computed style. Tests remain unexecuted; additional context-fill/context-stroke edge cases and independent renderer comparison remain open.

## L517 — Marker context paint reference and resource semantics

- Test context-fill/context-stroke for solid colors, `none`, gradients/patterns, nested `<use>`, and marker descendants with their own fill/stroke declarations.
- Verify context paint coordinate systems and object-bounding-box/reference transforms under affine host transforms.
- Check nested marker references, cycle/depth handling, and temporary-surface cleanup on errors.
- Keep marker-specific cases in `marker_test.go` and shared paint semantics in `context_paint_test.go`.
- Run focused/full Go tests and compare key fixtures against a named browser renderer before accepting the slice.

 
## L521 — Marker nested-use Pattern context-stroke parity (2026-12-16)

Added the complementary Pattern context-stroke regression to the existing marker_test.go: two sibling hosts provide distinct userSpaceOnUse Patterns, passed through two nested <use> instances inside Marker content. The test checks host-specific rendered pixels. This is authored evidence only; Go execution and independent renderer comparison remain pending.

## L522 — Marker Pattern coordinate context under transformed hosts (2026-12-16)

- Verify that host context-fill Pattern paints retain their paint-server coordinate context when the host is transformed and Marker content crosses nested <use> instances.
- Include a transformed host group, a non-identity Pattern transform, and sibling hosts with distinguishable Pattern outputs.
- Keep the regression in marker_test.go; do not create a new test file.
- If the fixture demonstrates a coordinate-space defect, trace the context paint bounds/transforms through Marker and <use> before changing production code.
- Follow with the matching context-stroke case, transformed Pattern clipping/tile-boundary cases, and failure/depth cleanup.
- Acceptance requires focused/full Go tests and comparison with a named independent SVG renderer. Authored fixtures alone do not establish coverage acceptance.

L522 implementation update (2026-12-16): added TestMarkerTransformedHostPreservesPatternContextFill to the existing marker_test.go. The fixture combines transformed sibling hosts, distinct userSpaceOnUse Patterns, a Pattern transform, and two nested <use> levels in Marker content. Pixel-region assertions require each marker instance to retain its own host Pattern color. No production change was made because the source-level test has not been executed and no implementation mismatch has yet been demonstrated. Runtime and independent-renderer verification remain pending.

 
L522 follow-up (2026-12-16): added TestMarkerTransformedHostPreservesPatternContextStroke to marker_test.go. This complements the transformed-host context-fill case with a Pattern stroke consumed through two nested <use> instances. Sibling transformed hosts provide distinct Pattern colors and pixel-region assertions detect loss or cross-instance leakage. Both L522 fixtures are source-authored only; focused/full Go execution and named browser comparison remain outstanding.


## L523 — Marker context-paint Pattern tile-edge clipping (2026-12-16)

- Exercise a Pattern whose child content crosses the declared tile boundary while the Pattern is supplied to Marker content through context-fill.
- Assert that only the child's intersection with each tile is visible; content outside each tile must not bleed into adjacent coordinates.
- Keep the regression in marker_test.go and avoid another Pattern/Marker test file.
- If execution exposes leakage, trace tile-surface clipping and context-paint sampling before making a narrow production fix.
- Follow with the corresponding context-stroke case, transformed tile phase, and Marker viewport clipping interaction.
- Acceptance requires focused/full Go tests plus a named independent renderer comparison.

L523 implementation update (2026-12-16): added TestMarkerContextFillPatternContentClipsAtTileEdges to marker_test.go. The fixture passes a userSpaceOnUse Pattern through context-fill into Marker content; its Pattern child intentionally extends beyond the four-unit tile and pixel assertions check tile clipping and repeat boundaries. This is an authored regression only. Pixel coordinates, Go execution, and independent renderer parity remain unverified.


## L524 — Marker context-stroke Pattern tile clipping (2026-12-16)

- Add the context-stroke counterpart to L523 in marker_test.go.
- Exercise a Pattern whose stroke crosses its tile edge, then transfer it through the referencing path's context-stroke into Marker content.
- Assert that Marker output contains the host Pattern paint; retain the L523 context-fill edge-clipping assertions as the direct tile-leakage check.
- Next validate transformed tile phase and Marker viewport overflow clipping with boundary-focused pixel assertions.
- Acceptance remains blocked on focused/full Go execution and independent renderer comparison.

L524 implementation update (2026-12-16): added TestMarkerContextStrokePatternContentClipsAtTileEdges. The fixture routes a userSpaceOnUse Pattern stroke through Marker context-stroke and checks that the Marker region receives the host's red Pattern paint. This is a transfer/rendering regression, not yet a definitive tile-leakage assertion; tile-edge isolation is still pending stronger boundary assertions. Runtime and independent renderer checks remain unverified.


## L525 — Marker overflow viewport clipping (2026-12-16)

- Compare explicit overflow="hidden" and overflow="visible" on otherwise equivalent Marker viewports.
- Extend Marker content beyond the viewport on both sides and assert clipping versus visible overflow using pixel samples.
- Keep the regression in marker_test.go.
- Follow with transformed Pattern tile phase and Marker/Pattern transform composition.
- Acceptance requires focused/full Go tests and comparison with a named independent SVG renderer.

L525 implementation update (2026-12-16): added TestMarkerOverflowControlsViewportClipping. The paired Marker fixtures use identical 8×8 viewports and content extending four units beyond each side; pixel assertions distinguish hidden clipping from visible overflow. This is source-authored only; runtime coordinates and independent renderer parity remain unverified.


## L526 — Marker and Pattern transform composition (2026-12-16)

- Exercise a non-identity patternTransform inside Marker content.
- Reuse one Marker from differently oriented host paths so marker placement transforms differ while Pattern definition remains shared.
- Assert both Pattern color components survive in both marker regions; this is a broad transform/rendering regression, not a pixel-exact phase oracle.
- Next add phase-sensitive tile-origin assertions and combine Marker viewport clipping with Pattern tile clipping.
- Acceptance requires focused/full Go tests and named independent renderer comparison.

L526 implementation update (2026-12-16): added TestMarkerPatternTransformComposesWithMarkerOrientation to marker_test.go. A shared Marker containing a rotated two-color userSpaceOnUse Pattern is placed on horizontal and vertical hosts; broad region assertions require both colors in both instances. Pixel bounds and runtime output remain unverified.


## L527 — Marker Pattern tile phase stability (2026-12-16)

- Reuse one Marker containing a four-unit userSpaceOnUse Pattern from two host paths whose marker origins differ by an integer multiple of the tile period.
- Sample corresponding local coordinates in both Marker instances and assert the same red/blue phase.
- Keep the test in marker_test.go; phase parity is tested separately from the broader transform-composition check in L526.
- Next combine Pattern tile clipping with Marker viewport clipping and test non-period-aligned host translations.
- Acceptance requires focused/full Go tests and a named independent SVG renderer comparison.

L527 implementation update (2026-12-16): added TestMarkerPatternTilePhaseStableAcrossInstances. The two Marker origins are separated by twelve user units (three Pattern periods); four pixel samples assert matching red and blue local phases. Runtime coordinate correctness and independent renderer parity remain unverified.


## L528 — Marker overflow and Pattern tile clipping composition (2026-12-16)

- Combine the same userSpaceOnUse Pattern with Marker overflow hidden and visible.
- Pattern child geometry deliberately crosses a tile edge; only the intersection with each four-unit tile may paint.
- Assert tile clipping independently inside and outside the Marker viewport, distinguishing Marker overflow behavior from Pattern tile clipping.
- L527 phase samples were corrected to lie inside the two rendered Marker instances (the previous coordinates were outside their painted bounds).
- Next: test non-period-aligned Marker translations and rotated Marker placement with Pattern tile clipping.
- Acceptance requires focused/full Go tests and a named independent SVG renderer comparison.

L528 implementation update (2026-12-16): added TestMarkerOverflowAndPatternTileClippingCompose and corrected L527 sample coordinates. Both changes are source-authored only; actual raster coordinates and renderer parity remain unverified.


## L529 — Non-period-aligned Marker translation and Pattern phase (2026-12-16)

- Reuse one Marker containing a two-color, four-unit userSpaceOnUse Pattern at host endpoints separated by six units (not an integer multiple of the tile period).
- Compare corresponding local samples in both Marker instances; the Marker-local Pattern phase must remain stable despite the different device-space translation.
- Keep the regression in marker_test.go and use exact opaque-color samples rather than broad color-presence counts.
- Next: exercise the same phase invariants under rotated Marker placement and contextual context-fill/context-stroke paints.
- Acceptance requires focused/full Go tests and comparison against a named independent SVG renderer.

L529 implementation update (2026-12-16): added TestMarkerPatternPhaseStableAcrossNonPeriodTranslation. The six-unit instance separation is deliberately not divisible by the four-unit Pattern period. Source authored; pixel locations and renderer parity remain unverified.


## L530 — Auto-oriented Marker Pattern coordinate frame (2026-12-16)

- Reuse one Marker with a two-color userSpaceOnUse Pattern on horizontal and vertical host segments.
- Use orient="auto" so the second Marker rotates by the host tangent; assert red/blue phase in corresponding Marker-local coordinates after rotation.
- Keep the test in marker_test.go; exact sample coordinates are an initial oracle and require execution before being treated as verified.
- Next: repeat the orientation test with context-fill/context-stroke Pattern paints and inspect clipping at rotated viewport corners.
- Acceptance requires focused/full Go tests and a named independent SVG renderer comparison.

L530 implementation update (2026-12-16): added TestMarkerAutoOrientationRotatesPatternCoordinateFrame. The source asserts red/blue samples for horizontal and vertical placements; Go execution and independent renderer parity remain pending.


## L531 — Contextual Pattern paints under auto-oriented Markers (2026-12-16)

- Add paired render regressions for context-fill and context-stroke where the host paint is a Pattern and the Marker uses orient="auto" on a vertical segment.
- Keep both cases together in marker_test.go to avoid test-file fragmentation.
- The pixel sample is provisional until the focused Go test is executed; do not count this as verified conformance before execution.
- Next: exercise non-solid Pattern tiles across rotated viewport clipping and compare with an independent SVG renderer.

L531 implementation update (2026-12-16): added TestMarkerAutoOrientationPreservesContextPatternPaint with context-fill and context-stroke Pattern subtests. Go execution and renderer parity remain pending.


## L537 — SVG 2 auto-start-reverse Marker orientation (2026-12-16)

Normative slice: SVG 2 Marker orientation permits `auto-start-reverse`; it uses the computed automatic orientation for mid/end markers and reverses the computed orientation for start markers. Added `TestMarkerAutoStartReverseOrientation` to the existing `marker_test.go`, comparing the helper's `auto-start-reverse` result with `auto` and a 180-degree offset only at marker-start. The test groups start/mid/end cases in one test; no new file and no production change.

Status: Implemented — unverified. The test is committed on `main`; local Go execution and independent-renderer pixel comparison remain outstanding. This helper-level regression does not establish complete Marker conformance. Next extend the same contract to rendered marker geometry (including non-axis-aligned tangents and closed paths), then continue the remaining Marker normative audit. Keep runtime evidence distinct from source-authored coverage and do not publish a global coverage percentage before S0 fixes the denominator.


## L538 — Rendered SVG 2 auto-start-reverse Marker geometry (2026-12-16)

Added `TestMarkerAutoStartReverseRenderedGeometry` to the existing `marker_test.go`. It renders a non-symmetric arrow marker and compares full rasters: marker-start with `auto-start-reverse` versus explicit 180 degrees; marker-mid and marker-end with `auto-start-reverse` versus `auto`. This supplements L537's direct angle-helper test with actual SVG parsing, placement, viewport mapping, and composition. No production code or new test file was added.

Status: Implemented — unverified. Focused/full Go execution, `go vet ./...`, and independent renderer comparison remain pending. If the fixture reveals a discrepancy when executed, isolate it before changing production behavior. Next audit auto-start-reverse under non-axis-aligned and closed-path geometry, then continue the remaining Marker contract matrix.


## L539 — Complex path tangents for SVG 2 auto-start-reverse (2026-12-16)

Added `TestMarkerAutoStartReverseComplexPathGeometry` to the existing `marker_test.go`. It compares complete rendered rasters for (1) a diagonal open start against an explicit 225-degree orientation, (2) a closed-path seam whose incoming -X and outgoing 45-degree tangents yield a 112.5-degree bisector and a 292.5-degree reversed orientation, and (3) a leading zero-length segment against the equivalent simplified path. All cases use asymmetric marker artwork to make orientation differences observable. No production change or test-file addition.

Status: Implemented — unverified. The fixtures are committed but not executed; focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. If runtime execution finds a discrepancy, first determine whether the expected angle or renderer behavior is incorrect before changing implementation. Next continue Marker's normative audit and preserve explicit distinction between authored and verified coverage.


## L540 — SVG 2 auto-start-reverse on Bezier endpoint tangents (2026-12-16)

Added `TestMarkerAutoStartReverseBezierEndpointTangents` to the existing `marker_test.go`. It renders an asymmetric marker at the start of cubic and quadratic Bezier paths, then compares the complete raster against explicit `270deg` orientation. A cubic with its first control point equal to its start point exercises the first non-zero derivative direction. No production change or test-file addition.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons have not run. If the fixture fails, inspect the parsed endpoint tangent and expected SVG direction before altering implementation. Continue next with elliptical-arc endpoint tangents and transformed curve geometry.


## L541 — SVG 2 auto-start-reverse on elliptical-arc endpoints (2026-12-16)

Added `TestMarkerAutoStartReverseArcEndpointTangents` to the existing `marker_test.go`. Cases cover both sweep directions, a rotated elliptical arc, and large-arc selection. The test derives the expected explicit angle from the parsed analytic start tangent plus 180 degrees, then compares the complete raster against `auto-start-reverse`. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. L540's repeated-initial-control-point cubic case uses its nonzero second derivative direction (45 degrees), hence the reversed explicit orientation is 225 degrees; the other two L540 cases use 270 degrees. Next inspect transformed path geometry and ensure marker orientation is transformed consistently.


## L542 — SVG 2 arc marker position semantics (2026-12-16)

Added `TestMarkerAutoStartReverseArcPositionSemantics` to `marker_test.go`. It compares complete rendered rasters for three cases: arc `marker-start` against the explicit analytic start angle plus 180 degrees; arc `marker-end` against `auto`; and `marker-mid` at an arc-to-arc join against `auto`. This verifies that start reversal is position-specific rather than a blanket change to all marker positions. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons have not run. Next audit transforms applied to arc paths and their marker orientation vectors, including rotation and non-uniform scaling.


## L543 — SVG 2 marker orientation under path transforms (2026-12-16)

Added `TestMarkerAutoStartReverseTransformedPathGeometry` to the existing `marker_test.go`. It uses an oblique line and compares `auto-start-reverse` against the equivalent explicit local angle under rotation, uniform scale, non-uniform scale, skewX, skewY, and a nested transform list. The parent transform is identical in each pair, so the test checks that marker orientation semantics remain consistent as the path and marker are transformed together. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. Future cases should target vector-effect/non-scaling-stroke and marker viewBox transforms separately, since they follow distinct placement paths.


## L544 — non-scaling-stroke marker orientation vectors (2026-12-16)

Added `TestMarkerNonScalingStrokeAutoStartReverseUsesTransformedTangent` to `marker_test.go`. It verifies that an oblique path under non-uniform scaling uses the transformed device-space tangent for `auto-start-reverse` when `vector-effect="non-scaling-stroke"` is active. The expected explicit angle is calculated from the linear transform of the source tangent, then reversed by 180 degrees. The full raster is compared using asymmetric marker geometry. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. Next, extend this distinction to skew and nested transforms, then cover the interaction with marker viewBox and preserveAspectRatio.


## L545 — non-scaling marker skew and position semantics (2026-12-16)

Added `TestMarkerNonScalingStrokeAutoStartReverseAcrossSkewsAndPositions` to the existing `marker_test.go`. The regression covers `skewX(20)` and `skewY(-15)` on an oblique path with `vector-effect="non-scaling-stroke"`. Expected start orientation is computed by applying the corresponding linear skew to the path tangent and reversing it by 180 degrees. Mid and end positions are checked against ordinary `auto`, ensuring `auto-start-reverse` only changes marker-start. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. Next cover closed-path seams and nested affine transforms in the non-scaling-stroke coordinate path.


## L546 — closed-path non-scaling marker seam semantics (2026-12-16)

Added `TestMarkerNonScalingStrokeAutoStartReverseClosedPathSeam` to the existing `marker_test.go`. It exercises a closed path under `vector-effect="non-scaling-stroke"` and an affine matrix with both off-diagonal terms. The start-marker expected angle uses the seam bisector: transform the closing-segment incoming vector and first-segment outgoing vector, normalize both, sum them, and reverse the resulting angle by 180 degrees. Mid and end positions are compared against `auto`, checking that reversal is restricted to marker-start. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. Next extend closed-path seam coverage to nested transform lists and degenerate/zero-length seam segments.


## L547 — zero-length segments at closed non-scaling marker seams (2026-12-16)

Added `TestMarkerNonScalingStrokeClosedSeamSkipsZeroLengthSegments` to the existing `marker_test.go`. It compares full rendered output for an ordinary closed path against equivalent path data containing zero-length segments at the beginning, immediately before closure, and at the repeated seam vertex. A nested transform list and `vector-effect="non-scaling-stroke"` exercise the transformed tangent path. The marker-start geometry must remain unchanged when degenerate segments are introduced. No production code or new test file.

Status: Implemented — unverified. Focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain pending. Next cover nested subpaths and multiple closed subpath boundaries, including the distinction between shape-level marker-start/end and per-vertex marker-mid.


## L549 — SVG 2 marker overflow:auto (2026-12-16; corrected in L550)

The initial implementation incorrectly treated `overflow="auto"` as clipped. The SVG 2 snapshot specifies that `auto` renders child content without clipping when no scrolling mechanism is available. The default clipping of marker elements is a separate SVG user-agent stylesheet rule: `marker { overflow: hidden; }`.

L549's initial source change and test expectation were superseded by L550. The corrected behavior is: `auto` and `visible` preserve overflow; `hidden` and `scroll` clip. See L550 for the corrected implementation, CSS cascade handling, and regression matrix.

Status: corrected in L550; runtime execution and independent-renderer validation remain pending.


## L550 — Marker overflow CSS cascade and CSS-wide keywords (2026-12-16)

L549's initial interpretation of `overflow:auto` was incorrect. The SVG 2 snapshot specifies that `auto` renders child content without clipping when no scrolling mechanism is available; the marker's default clipping instead comes from the SVG user-agent stylesheet rule `marker { overflow: hidden; }`. The CSS initial value is `auto`, distinct from that UA rule.

- Correct the L437 viewport matrix: `auto` and `visible` preserve overflow; `hidden` and `scroll` clip.
- Resolve marker overflow through the existing author cascade, including presentation attributes, stylesheet declarations, inline declarations, and `!important` precedence.
- Handle CSS-wide keywords for this non-inherited property: `inherit` uses the parent computed value; `initial` and `unset` resolve to initial `auto`; `revert` exposes the UA marker rule (`hidden`).
- Keep regressions in the existing `marker_test.go`; no new test file.

Status: implementation and source regressions committed on `main`; Go execution and independent-renderer validation remain pending. Next audit invalid overflow tokens and CSS cascade rollback, then test nested marker viewport interactions.


## L551 — Marker overflow invalid-value fallback (2026-12-16)

SVG 2 defines an invalid presentation-attribute value as the property's initial value. For `overflow`, that initial value is `visible`; this is distinct from the marker UA stylesheet's default `hidden`. By contrast, an invalid CSS declaration is ignored and must not replace a lower-priority valid declaration.

- Distinguish invalid presentation attributes (resolve to initial `auto`/visible) from invalid stylesheet and inline CSS declarations (ignore).
- Preserve valid cascade candidates for presentation attribute, stylesheet and inline style, including the existing `!important` handling.
- Add four raster regressions to the existing `marker_test.go`; no new test file.
- Audit full CSS cascade invalid-declaration fallback in the shared stylesheet resolver as a later cross-module task; this marker-specific step covers common single-rule fallback cases.

Status: source implementation, tests and plan committed on `main`; Go execution and browser comparison pending.


## L552 — Marker overflow declaration filtering before cascade (2026-12-16)

CSS Cascade filters declarations whose property/value pair is not valid before sorting declarations by cascade precedence. Therefore, an invalid declaration in a higher-specificity rule or a later rule must not suppress a lower-priority valid value.

- Refactor marker overflow resolution to collect presentation-hint, stylesheet, and inline candidates, discard invalid values first, then compare importance, origin, specificity, and source order.
- Add raster regressions for invalid high-specificity and later stylesheet declarations in the existing marker test file.
- CSS cascade layers and `revert-layer` remain unsupported by the current stylesheet parser (which skips at-rules); do not claim conformance for these cases. Implement layer parsing as a separate cross-cutting CSS milestone.

Status: marker-specific declaration filtering committed; Go execution and browser comparison pending.


## L553 — Basic CSS cascade layers for marker overflow (2026-12-16)

- Parse named top-level `@layer` block rules and comma-separated layer-order statements in style elements.
- Attach layer identity/order to stylesheet rules and apply CSS normal/important layer ordering to marker overflow: later layers win for normal declarations, earlier layers win for important declarations, and unlayered normal declarations outrank layered normal declarations.
- Add four raster regressions to the existing `marker_test.go`.
- Scope limitation: this first increment covers named top-level layers only. Nested layers, anonymous-layer identity across separate stylesheets, conditional group rules, imports, and `revert-layer` remain follow-up work. Do not claim complete CSS Cascade Level 5 support.

Status: parser and marker cascade changes committed; Go execution and independent browser comparison pending.


## L554 — Marker overflow `revert-layer` rollback (2026-12-16)

CSS Cascade Level 5 defines `revert-layer` as rolling back declarations in the current cascade layer for the property/element, then rerunning the cascade. For element-attached styles, rollback is scoped to the style attribute and does not erase author stylesheet layers.

- Recognize `revert-layer` as a valid CSS-wide keyword.
- Re-run marker overflow cascade after removing candidates from the winning named layer; handle style-attribute rollback separately.
- Add raster regressions for normal layers, important layers, no lower author layer (UA marker hidden fallback), and inline rollback.
- Remaining limitations: nested and anonymous layers are not yet modeled correctly; important inline rollback has additional origin/animation nuance; full CSS-wide keyword handling outside marker overflow remains future work.

Status: marker overflow implementation and focused tests committed; Go execution and browser comparison pending.


## L555 — Cross-stylesheet cascade layer identity (2026-12-16)

Extend the Marker overflow layer regression matrix to cover the layer-order registry shared across separate SVG style elements.

- Verify a layer-order statement in one style element governs layer blocks in later style elements.
- Verify reopening a named layer reuses its existing identity and order.
- Verify anonymous layer blocks receive distinct identities rather than merging.
- Keep all regressions in the existing marker test module.

Status: regression cases and coverage notes committed. The current parser still does not implement the full hierarchical ordering model for nested layers, conditional grouping rules, or `@import layer()`; these remain separate conformance work. Go execution and browser comparison pending.


## L556 — Hierarchical cascade layer ordering (2026-12-16)

The prior flat registration index could incorrectly allow a nested layer first encountered late in the stylesheet to jump ahead of a later top-level sibling. The parser now creates missing ancestor identities for dotted layer names and computes a stable tree traversal order after collecting all style elements. Descendant layers remain grouped under their parent; the parent's own implicit sublayer follows its nested children.

- Preserve top-level sibling order by first declaration.
- Preserve nested sibling order by first declaration within the parent.
- Keep parent declarations after nested normal layers, with the expected inverse precedence for important declarations.
- Add regressions for late-discovered nested layers and parent/child normal and important precedence.

Remaining limitations: conditional grouping rules, full CSS layer-name tokenization/escaped identifiers, `@import layer()`, and browser-level conformance are not implemented. Go execution pending.


## L557 — Nested layer identity and implicit sublayers (2026-12-16)

A review of the L556 regression matrix reconfirmed the CSS ordering: nested child layers precede the parent's implicit sublayer; for normal declarations the parent implicit sublayer therefore wins, while important precedence is reversed. The existing expectation is retained.

- Verify repeated child names merge inside one anonymous parent.
- Verify identical child names under distinct anonymous parents remain separate layers.
- Verify dotted nested names alias equivalent nested block declarations.
- Verify parent implicit sublayer ordering against child layers for normal and important declarations.
- Keep all cases in the existing Marker test module.

The implementation uses unique anonymous path segments and a tree-order pass. This stage adds targeted regressions; full CSS tokenization, conditional group handling, `@import layer()`, and broader property coverage remain open. Go execution and independent renderer comparison pending.


## L558 — Nested and unlayered `revert-layer` rollback (2026-12-16)

The cascade previously treated an unlayered author `revert-layer` as an unconditional rollback to the Marker UA default. Unlayered author rules form the implicit outer layer; rolling that layer back must expose explicit author layers and presentation hints. The rollback now removes candidates from the winning author layer identity and reruns the cascade.

- Add nested child normal and important rollback cases.
- Add unlayered rollback to an explicit author layer.
- Verify presentation hints remain available when unlayered author declarations are rolled back.
- Preserve the distinction between `revert-layer` and `revert`.

Limitations: inline important rollback has special CSS Cascade behavior and remains separately scoped; conditional layers, imports, and complete CSS origin modeling remain future work. Go execution and independent browser comparison pending.


## L559 — Pattern href invalid-target and optional-reference semantics (2026-12-16)

- Add one grouped render-level regression matrix to the existing `pattern_test.go` for missing local fragment targets, fragment targets that are not Pattern elements, external URI references, and self-references.
- Verify invalid/missing template targets do not synthesize inherited content or paint unrelated target elements.
- Verify an otherwise complete Pattern with its own drawable children remains renderable when its optional href is external or cyclic; href does not override the complete local definition.
- No production change is justified unless the focused regression exposes a behavioral defect.
- Keep all cases in the existing Pattern test module; do not create another test file.

Status: regression source committed on `main`; test execution and independent browser-renderer comparison remain pending. The cases distinguish source-level implementation from verified runtime conformance.

## L582 — Transformed filter dependency bounds (continued, 2026-12-16)

- Extended the existing `filter_test.go` dependency-bound matrix with fractional anisotropic Gaussian blur under quarter-turn, skew, and non-uniform-scale transforms.
- Added one-pixel requested output rectangles at negative and non-zero origins, plus zero/anisotropic deviation boundaries. Expected rectangles are calculated from the implementation contract: `ceil(3*stdDeviation)` kernel support transformed by the affine basis, followed by outward integer rounding.
- Kept the cases in `filter_test.go`; no new test file was created and allocation cropping remains disabled.
- This is source-level regression coverage only. The repository-wide declaration scan, gofmt, `go test ./...`, `go vet ./...`, and independent renderer comparisons remain open. Do not mark this slice executed or accepted until those checks actually run.

L582 follow-up — fractional transformed convolution support (2026-12-16): added `TestSVGFilterConvolveFractionalTransformedInputBounds` to the existing `filter_test.go`. The grouped matrix covers a 5×3 kernel with fractional anisotropic `kernelUnitLength` under quarter-turn, skew, and non-uniform scale transforms, including negative/non-zero one-pixel output origins. Expected rectangles include the bilinear sampling fringe. No new test file was created; runtime validation and independent renderer comparison remain pending.

L582 follow-up — blur dependency after primitive-subregion clipping (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedExpandsBlurAfterSubregionClip` to the existing `filter_test.go`. The table verifies that a fractional anisotropic Gaussian Blur first intersects the caller request with its explicit primitive subregion, then expands the upstream SourceGraphic dependency by the transformed kernel support. Cases cover a full-viewport request and a request intersecting only one output-pixel column. Runtime execution remains pending.

L582 follow-up — convolution dependency after primitive-subregion clipping (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedExpandsConvolveAfterSubregionClip` to the existing `filter_test.go`. The matrix verifies that a 3×3 mirror convolution with fractional anisotropic `kernelUnitLength` first clips requested output to its explicit primitive subregion, then expands the upstream SourceGraphic dependency including the bilinear sampling fringe. Cases cover a full request and a narrow partial intersection. Runtime execution remains pending.

L582 follow-up — dual-input displacement dependency after primitive clipping (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedTracksBothDisplacementInputs` to the existing `filter_test.go`. It verifies that the primary source dependency expands by the displacement scale and bilinear sampling fringe, while the secondary displacement-map dependency remains limited to requested output pixels; both are clipped to their named producer subregions after the output is clipped to the displacement primitive subregion. Runtime execution remains pending.

L582 follow-up — chained Gaussian Blur to DisplacementMap dependencies (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesBlurIntoDisplacementSource` to the existing `filter_test.go`. It verifies reverse propagation from a clipped DisplacementMap output through its expanded primary input into a named Gaussian Blur result and then through the blur kernel to its own producer. The secondary displacement map remains an independent output-sized dependency. Runtime execution remains pending.

## L588 — Filter Effects MergeNode fallback-region conformance (2026-12-16)

- Extend the L587 dependency-graph audit to cover `feMergeNode` references that resolve through execution-order fallback rather than a named producer.
- Verify a forward/unresolved reference on the first primitive falls back to SourceGraphic.
- Verify a later unresolved named input and an omitted `in` both fall back to CURRENT and are clipped to the preceding producer's resolved subregion.
- Keep the grouped regression in the existing `filter_test.go`; do not create a new test file.
- Preserve conservative full-region fallback for unsupported dependency geometry; do not enable allocation cropping.

Status: regression source committed on `main`. Go execution, `go vet ./...`, repository-wide declaration audit, and independent renderer comparison remain pending.

## L589 — Multi-input secondary-reference fallback semantics (2026-12-16)

- Audit the secondary `in2` edge for `feBlend`, `feComposite`, and `feDisplacementMap` against the dependency planner's execution-order fallback rules.
- Verify a first-primitive forward secondary reference resolves to SourceGraphic, while a later unresolved secondary reference resolves to CURRENT even when the primary input names a different earlier producer.
- Keep all cases in the existing `filter_test.go`; no per-primitive test files.
- Retain conservative fallback and do not enable allocation cropping.

Status: grouped regression source committed on `main`; runtime and independent renderer validation remain pending.

## L590 — Secondary-input defaults and built-in alias domains (2026-12-16)

- Verify omitted and whitespace-only `in2` values on `feBlend`, `feComposite`, and `feDisplacementMap` resolve to SourceGraphic rather than CURRENT.
- Verify SourceGraphic and SourceAlpha remain distinct input names while sharing the built-in dependency-region bucket; their edges must not create synthetic producer indices or overwrite named-result dependencies.
- Verify a built-in secondary input and a named primary producer remain independently represented and clipped.
- Keep the matrix in the existing `filter_test.go`; no additional test file.
- Preserve conservative fallback and do not enable allocation cropping.

Status: grouped regression source committed on `main`; runtime execution and independent renderer validation remain pending.

## L591 — Built-in filter input identity and allocation discovery (2026-12-16)

- Exercise all six built-in input names: `SourceGraphic`, `SourceAlpha`, `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, and `StrokePaint`.
- Verify the dependency plan preserves the original input name and slot while representing built-in inputs with the external source index.
- Cross-check `filterNeedsSourceGraphic` for Blend primary inputs and MergeNode inputs: only SourceGraphic/SourceAlpha require the source graphic surface; backdrop and paint inputs must not trigger it.
- Keep the grouped matrix in the existing `filter_test.go`; no new test file.
- Retain conservative allocation behavior; do not enable region-based cropping.

Status: grouped regression source committed on `main`; runtime and independent renderer validation remain pending.

## L592 — BackgroundAlpha snapshot semantics at non-zero bounds (2026-12-16)

- Add an end-to-end Filter regression using a non-zero-origin backdrop surface.
- Verify BackgroundAlpha acts as an alpha mask for SourceGraphic across transparent, partially transparent, and opaque backdrop pixels.
- Verify the alpha snapshot does not mutate or replace the caller's BackgroundImage surface.
- Verify temporary surface accounting and filter recursion state are restored after evaluation.
- Keep the test in the existing `filter_test.go`; do not create a dedicated test file.
- Do not change allocation/cropping policy.

Status: regression source committed on `main`; execution and independent renderer comparison remain pending.

## L593 — Pin both backdrop inputs across nested feImage (2026-12-16)

- Resolve and retain both `BackgroundImage` and `BackgroundAlpha` in the caller filter before entering a nested same-document `feImage`.
- Make the nested referenced element run its own Filter that consumes both backdrop keywords.
- After nested rendering returns, read both caller backdrop keywords again and compare each against its pre-nested named snapshot.
- Verify nested reads cannot alter the caller's backdrop pixels or change subsequent primitive results.
- Keep the regression in the existing `filter_test.go`; do not create another test file.
- Preserve invocation-local snapshot pinning and do not introduce global caching or region cropping.

Status: regression source committed on `main`; Go execution and independent renderer comparison remain pending.

## L594 — Nested backdrop-read failure and retry (2026-12-16)

- Build an outer Filter that resolves both BackgroundImage and BackgroundAlpha before invoking a same-document feImage.
- Make the nested referenced element read both backdrop keywords and then fail on an unsupported primitive.
- Assert the failed render leaves the caller's backdrop pixels and background context unchanged, releases temporary surfaces, and unwinds Filter/feImage/clip recursion state.
- Repair only the nested failure and retry with the same graph, destination, budget, context, and reference-stack maps.
- Assert retry succeeds, output is visible, backdrop pixels remain unchanged, and all temporary/resource state returns to baseline.
- Keep coverage in the existing `filter_test.go`.

Status: regression source committed on `main`; Go execution and independent renderer comparison remain pending.


## L145 — Marker reference-coordinate and viewport percentage semantics (planned, 2026-12-17)

- Audit SVG 2 percentage bases separately: `refX/refY` percentages are relative to the marker viewBox width/height, while `markerWidth/markerHeight` percentages resolve against the referencing viewport.
- Add grouped rendered-output cases for marker viewport percentages on root and nested SVG hosts, including transformed hosts and non-zero viewBox origins.
- Verify reference-coordinate font-relative lengths under computed font inheritance; document the `ex` font-metric approximation as a remaining limitation.
- Include absolute pixel probes derived from fixture geometry and compare them with a named independent renderer.
- Keep all cases in `marker_test.go`; do not add per-feature test files.

Status: planned after the L144 non-square viewBox matrix. No runtime or independent-renderer acceptance is implied.


L145 implementation progress (2026-12-17): added a grouped nested-viewBox markerWidth/markerHeight percentage parity case in `marker_test.go`. Remaining work: add a nested viewport without viewBox, check percentage dimensions across rotated/skewed host transforms, and establish independent absolute pixel probes. Do not close L145 based on the metamorphic parity test alone.


L145 follow-up (2026-12-17): grouped tests now cover nested viewport percentages both with and without viewBox, transformed hosts, and `em`/`rem` marker reference coordinates. Remaining: independently derived absolute pixel probes; investigate `ex` metrics against actual font metrics (current half-em approximation remains a known limitation); run focused/full tests, vet, declaration audit, and named independent-renderer comparison.


L145 progress (2026-12-17): direct helper cases now characterize negative and greater-than-100% reference coordinates and isolate the existing `ex` half-em approximation. Do not mark `ex` conformant from this characterization. Resolve whether font x-height metrics can be supplied consistently; otherwise document the approximation as a limitation. Remaining acceptance work: independent pixel probes, focused/full tests, vet, declaration audit, and comparison with a named independent renderer/version.


L145 progress (2026-12-17): `marker_test.go` now contains absolute pixel probes for out-of-range `refX` percentages, with expected sample coordinates derived from the marker endpoint and viewBox extent. These probes reduce reliance on equivalence-only fixtures. Runtime execution and independent renderer/version comparison remain required.


L145 progress (2026-12-17): vertical reference-coordinate probes now assert a visible pixel for negative `refY` and a clipped pixel for overflow `refY`, exercising the marker viewport boundary rather than only coordinate conversion. Focused/full test execution and independent renderer comparison remain open.


L145 investigation (2026-12-17): expanded the `ex` characterization matrix across different marker and root font sizes. The current approximation scales with the marker's computed font size (`0.5em`) and is independent of the root font size; this still does not establish actual font x-height conformance. Repository inspection found no existing font x-height metric interface to reuse. Do not replace the approximation with a guessed universal ratio; exact support needs a font backend/metric contract and dedicated font fixtures.


L145 progress (2026-12-17): expanded marker overflow inheritance coverage to exercise parent values produced by stylesheet cascade, plus parent `initial`/`unset` CSS-wide keywords. This specifically checks that `overflow: inherit` on a marker resolves the parent's computed behavior rather than only a presentation attribute. Runtime tests remain pending.


L145 progress (2026-12-17): added `TestMarkerViewportPercentagesAbsolutePixelProbes` to the existing `marker_test.go`. The fixture independently pins the 50% marker viewport to a 40×30 user-space region on an 80×60 root viewport, asserting interior red pixels and transparent pixels immediately beyond the right, top, and bottom bounds. This supplements percentage/absolute parity tests with absolute raster coordinates. Source-authored only; focused/full Go tests, `go vet ./...`, declaration audit, and independent renderer/version comparison remain required. Keep all Marker coverage grouped in `marker_test.go`.


L145 progress (2026-12-17): added `TestMarkerViewportPercentagesUseRootViewBoxDimensions` to the existing `marker_test.go`. The fixture uses a non-zero-origin root viewBox (`10 20 80 60`) mapped to a 160×120 output and asserts absolute inside/outside pixels for 50% marker viewport dimensions. The expected marker viewport is 40×30 root user units (80×60 output pixels), so this checks the percentage basis through the root viewBox mapping rather than only on a no-viewBox root. Source-authored only; runtime execution and independent renderer/version comparison remain required.


L145 progress (2026-12-17): added `TestMarkerViewportDimensionsScaleWithStrokeWidthAbsolutePixels` to `marker_test.go`. A 4×4 marker viewport under `markerUnits="strokeWidth"` and host `stroke-width="2"` is checked with absolute raster probes for the expected 8×8 scaled viewport, including right and bottom transparent edge controls. The host path is unpainted so the probes isolate marker output. Source-authored only; execute focused/full Go tests and compare these exact pixels with a named independent SVG renderer/version before acceptance.


L145 progress (2026-12-17): added `TestMarkerReferenceFontRelativeCoordinatesUseCascadedFontSizes` alongside the existing marker reference-coordinate tests in `marker_test.go`. It compares `2em`/`1rem` placement against equivalent absolute coordinates while marker and root font sizes come from CSS rules, exercising computed style rather than presentation attributes alone. This remains source-authored until Go test execution and independent renderer comparison are recorded; `ex` still uses the documented half-em approximation and is not claimed conformant.


L145 progress (2026-12-17): added `TestMarkerPatternTileGradientComposesWithinViewport` to the existing `marker_test.go`. It exercises a user-space gradient painted through a user-space Pattern tile inside Marker content, with red-dominant and blue-dominant interior probes and a transparent probe beyond the Marker viewport. This adds a focused Marker × Pattern × Gradient composition case; it is source-authored only until runtime execution and independent renderer/version comparison are completed.

## S4 marker composition progress — L146 (2026-12-17)

Extended the marker host-clipping slice with a transformed-host regression in the existing consolidated `marker_test.go`. A `userSpaceOnUse` clipPath is attached to a path that is translated before its marker is painted; the test asserts that marker pixels inside the transformed clip survive and pixels beyond its edge remain transparent.

Status: **Implemented — unverified**. This is source-level evidence only. Do not mark marker clipping accepted until the test executes locally, the full Go suite passes, and the fixture is compared against an independent SVG renderer. The next bounded slice is nested group transforms plus direct-path/`use` parity for marker hosts. Keep related marker tests together in the existing file to avoid unnecessary test-file proliferation.

## S4 marker composition progress — L147 (2026-12-17)

Added a consolidated regression for nested group transforms and direct-path/`use` parity. The inner group owns a `userSpaceOnUse` clipPath; both direct path painting and a `use` instance render the same marker geometry under two nested translations. The test checks complete pixel equality between the two outputs and absolute inside/outside clip probes.

Status: **Implemented — unverified**. Next inspect any failure in the local test run when execution becomes available, then extend the same suite to marker hosts nested under transformed `use` ancestors and verify clip/marker ordering against an independent SVG renderer. Keep this work in `marker_test.go`.

## S4 marker composition progress — L148 (2026-12-17)

Added a direct-group versus transformed-`use` parity regression for Marker hosts under nested transformed ancestors and inherited user-space clipping. The test is consolidated in `marker_test.go`; it compares complete raster outputs and explicit inside/outside clip samples.

Status: **Implemented — unverified**. Next cover Marker clipping/order interactions with Mask, then test nested SVG viewport boundaries and marker overflow behavior. Keep same-module regressions in the existing Marker test file.

## S4 marker composition progress — L149 (2026-12-17)

Added a host-level alpha Mask regression for marker paint in `marker_test.go`. This complements existing tests that apply Mask to descendants inside Marker content: the new case applies Mask to the referencing path and probes marker pixels inside and outside the mask region.

Status: **Implemented — unverified**. Next add a combined host ClipPath + Mask case to verify their intersection on marker paint, then continue into nested SVG viewport clipping and marker overflow. Keep all Marker-specific tests consolidated.

## S4 marker composition progress — L150 (2026-12-17)

Added a host-level ClipPath × Mask intersection regression for Marker paint in `marker_test.go`. The fixture deliberately offsets the two regions so the test separately proves the retained intersection and exclusion by each mechanism.

Status: **Implemented — unverified**. Next inspect nested SVG viewport clipping of Marker output, including viewport overflow boundaries. Keep related Marker cases consolidated in the existing test file.

## S4 marker composition progress — L151 (2026-12-17)

Added a nested-`svg` viewport boundary regression for marker paint in `marker_test.go`. The marker geometry crosses the nested viewport edge; interior and exterior pixel probes distinguish nested viewport clipping from Marker-local overflow clipping.

Status: **Implemented — unverified**. Next add a paired case for `overflow="visible"` on the nested SVG viewport (where supported by the implementation/spec behavior), then continue Marker overflow edge cases and Symbol/use composition. Do not infer conformance from test presence.

## S4 marker composition progress — L152 (2026-12-17)

Added a paired nested-SVG overflow regression in `marker_test.go`. It compares `overflow="hidden"` and `overflow="visible"` on the nested viewport while sampling both an interior marker pixel and a pixel beyond the viewport edge.

Status: **Implemented — unverified**. Next investigate interactions between nested SVG overflow and Marker-local overflow, then continue Symbol/use composition and boundary coverage. Keep all Marker-specific tests in the existing test file.

## S4 marker composition progress — L153 (2026-12-17)

Added a four-combination regression for nested SVG overflow × Marker overflow in `marker_test.go`. Separate probes target the nested viewport boundary and the Marker viewport boundary, so the two clipping responsibilities are tested independently rather than inferred from a single outside pixel.

Status: **Implemented — unverified**. Next cover Marker paint instantiated through `symbol`/ `use` inside nested SVG viewports, then add focused edge cases for transforms and clipping. Keep related tests consolidated.

## S4 marker composition progress — L154 (2026-12-17)

Added a direct-versus-`<use>` parity regression for a Marker-bearing path inside a nested SVG viewport. The test compares the complete raster output and explicitly probes the nested viewport boundary, covering the interaction among use-instance expansion, Marker painting, and nested SVG clipping.

Status: **Implemented — unverified**. Next extend this composition to `symbol`-based instances and transformed use ancestors, then continue protocol edge cases. Keep Marker tests consolidated in `marker_test.go`.

## S4 marker composition progress — L155 (2026-12-17)

Added a direct-path versus `symbol`/`use` parity case for Marker content inside a nested SVG viewport. The regression compares the complete raster and checks the viewport edge, extending L154 from ordinary `use` targets to symbol-instantiated content.

Status: **Implemented — unverified**. Next combine transformed `use` ancestors with symbol-instantiated Marker hosts and then exercise deeper viewport/clip combinations. Keep related Marker cases in `marker_test.go`.

## S4 marker composition plan — L156 (2026-12-17)

**Scope:** transformed `symbol`/`use` ancestors hosting Marker-bearing content inside nested SVG viewports. Compare a direct path against an equivalent symbol instance under the same nested viewport and transformed ancestor; assert full-raster parity plus absolute interior/exterior probes. Add a second transform ordering case if the renderer's transform composition path supports it without changing the fixture's intended geometry.

**Progress:** added `TestTransformedSymbolMarkerHostRespectsNestedSVGViewport` to `marker_test.go`. It compares direct and symbol/use-instantiated Marker hosts under a transformed group inside a nested SVG viewport, checks full-raster parity, and pins interior/exterior pixels. **Status: Implemented — unverified.** Focused/full Go test execution and comparison with a named independent SVG 2 renderer/version remain required before acceptance. After L156, continue with transform-order permutations and nested ClipPath/Mask composition.

## S4 marker composition plan — L157 (2026-12-17)

**Scope:** move the non-commuting transform from a parent group onto the `<use>` element that instantiates a `symbol` containing a Marker-bearing path. Compare against a direct path under an equivalent transformed group inside the same nested SVG viewport. This isolates transform application at the use-instance boundary from the ancestor-transform case in L156.

**Progress:** added `TestSymbolMarkerUseElementTransformRespectsNestedSVGViewport` to `marker_test.go`. It compares the direct-path/group-transform form with the equivalent symbol instance whose `<use>` element carries the transform, including full-raster parity and absolute viewport-edge probes. **Status: Implemented — unverified.** Focused/full Go tests and independent SVG 2 renderer comparison remain required.

## S4 marker composition plan — L158 (2026-12-17)

**Scope:** compose host-level `clip-path` and `mask` with a Marker-bearing path instantiated through `symbol`/`use` under a transformed use instance inside a nested SVG viewport. Compare the instance against a direct-path control using geometrically equivalent clipping and masking regions; probe the intersection and each independently excluded region, as well as the nested viewport edge.

**Progress:** added `TestSymbolMarkerUseHostClipMaskComposeInNestedViewport` to `marker_test.go`. It compares direct and symbol/use Marker hosts under equivalent transforms with host-level ClipPath and alpha Mask. Full-raster parity and separate probes cover the intersection, each independent exclusion, and the nested viewport edge. **Status: Implemented — unverified.** Focused/full Go tests and independent SVG 2 renderer comparison remain required before acceptance.

## S4 marker composition plan — L159 (2026-12-17)

**Scope:** verify transform-order and coordinate-space boundaries when the `<use>` element carries both a transform and host-level `clip-path`/`mask`, while the referenced symbol has a non-zero-origin viewBox. Use deliberately asymmetric clip and mask regions so incorrect transform order or accidental objectBoundingBox interpretation is observable. Compare the symbol instance with an independently authored direct-path control and assert absolute pixel locations, not only parity.

**Progress:** added `TestSymbolMarkerUseHostClipMaskWithNonZeroViewBox` to `marker_test.go`. It exercises a non-zero-origin symbol viewBox under a transformed use host with user-space ClipPath and alpha Mask inside a nested viewport; full-raster parity and absolute intersection/exclusion/boundary probes are included. **Status: Implemented — unverified.** Focused/full Go tests and independent SVG 2 renderer comparison remain required.

## S4 marker composition plan — L160 (2026-12-17)

**Scope:** isolate whether host-level ClipPath and Mask are evaluated in the correct coordinate space when the referenced symbol has a non-zero viewBox origin and a non-uniform viewBox-to-use viewport mapping. Use a rectangular viewBox mapped to a differently proportioned use viewport, plus a rotated or skewed use transform. Compare direct and symbol instances with absolute probes on both transformed clip boundaries and the nested SVG viewport.

**Progress:** added `TestSymbolMarkerUseHostClipMaskWithNonUniformViewportAndRotation` to `marker_test.go`. It combines a non-zero-origin symbol viewBox, non-uniform use viewport sizing, rotated use-host transform, host ClipPath/Mask, and nested viewport clipping. Direct/instance raster parity, intersection paint presence, and separate exclusion probes are included. **Status: Implemented — unverified.** Focused/full Go tests and independent SVG 2 renderer comparison remain required.

## S4 marker composition plan — L161 (2026-12-17)

**Scope:** test CSS cascade and inherited host effects on a symbol-instantiating `<use>` element: `clip-path` and `mask` supplied through stylesheet rules, overridden by inline style, and reset with CSS-wide keywords where supported. Keep the Marker-bearing path inside the symbol and the nested viewport in place. Compare each computed-style case with an equivalent explicit presentation-attribute or inline-style control.

**Progress:** added `TestSymbolMarkerUseHostClipMaskCSSCascade` to `marker_test.go`. Four cases exercise stylesheet declarations, inline normal overrides, stylesheet `!important` over inline normal, and inline `!important` over stylesheet `!important`, comparing direct and symbol/use hosts with pixel probes. **Status: Implemented — unverified.** CSS-wide keywords remain open; focused/full Go tests and independent SVG 2 renderer comparison are required.

## S4 marker composition plan — L162 (2026-12-17)

**Scope:** cover CSS-wide keywords and cascade rollback for host-level `clip-path` and `mask` on symbol-instantiating `<use>`: `initial`, `unset`, `inherit`, and `revert` where supported. Set parent computed values deliberately, and compare each result against an explicit `none` or URL-valued control. Include at least one case where resetting only ClipPath leaves Mask active and one where resetting only Mask leaves ClipPath active, proving the properties resolve independently.

**Progress:** added `TestSymbolMarkerUseHostClipMaskCSSWideKeywords` to `marker_test.go`. It covers `initial`, `unset`, explicit `inherit` from parent computed values, and `revert`, with direct/use full-raster parity and retained/excluded probes. **Status: Implemented — unverified.** Runtime cascade semantics and independent SVG 2 renderer comparison remain required.

## S4 marker composition plan — L163 (2026-12-17)

**Scope:** cover CSS custom properties feeding host `clip-path` and `mask` on a symbol-instantiating `<use>`. Exercise a variable declared on an ancestor and inherited through the cascade, a local override on the use host, and a missing variable with a fallback URL. Use distinct clip/mask geometry for each value so resolution and fallback are observable in rendered Marker pixels.

**Progress:** added `TestSymbolMarkerUseHostClipMaskCSSVariables` to `marker_test.go`. It covers ancestor custom properties, local use-host overrides, and `var()` URL fallbacks, with direct/use full-raster parity and retained/excluded probes. **Status: Implemented — unverified.** Runtime custom-property and fallback semantics plus independent SVG 2 comparison remain required.

## S4 marker composition plan — L164 (2026-12-17)

**Scope:** test stylesheet selector matching and specificity for host ClipPath/Mask on `<use>`: type, class, ID, descendant/child combinators, and source order. Include a conflict between a class selector and a later type selector, an ID selector overriding class, and a descendant rule that targets the use host but not the referenced symbol's internal Marker path. Use distinct geometry per rule so the winning declaration is observable.

**Acceptance:** add one table-driven test to `marker_test.go`; compare direct/use controls where selector semantics are equivalent and assert absolute pixels for the winning clip/mask regions. Record unsupported selectors as implementation gaps, not passing coverage. Status: planned; focused/full Go tests and independent SVG 2 renderer comparison remain required.


## S4 marker directionality plan — L165 (2026-12-17)

**Scope:** verify zero-length segment direction inheritance at compound-path boundaries and closed-subpath seams. A fully degenerate open subpath must use the positive X-axis fallback and must not borrow a tangent from the next moveto subpath. A closed subpath may wrap incoming/outgoing direction lookup across its own closepath seam, including repeated zero-length segments immediately adjacent to the seam.

**Progress:** added the grouped table-driven regression `TestMarkerOrientationZeroLengthDirectionsStayWithinSubpathAndWrapClosedSeams` to the existing `marker_test.go`. It covers an all-zero open subpath, a following independent subpath, and both start/end orientations at a closed seam with repeated leading/trailing zero-length segments. **Status: Implemented — unverified.** Focused/full Go tests, vet, and independent SVG 2 renderer comparison remain required. The next audit will inspect parser-generated tangent arrays for zero-length curve segments and coincident control points.


## S4 marker directionality plan — L166 (2026-12-17)

**Scope:** validate the parser-to-marker directionality contract for zero-length cubic/quadratic segments and curves with coincident control points. Inspect parser-generated vertex, incoming, and outgoing arrays at open-subpath starts and at interior zero-length boundaries. Confirm that zero-length curves inherit from eligible adjacent segments within the same subpath, and that degenerate but non-zero curves use the nearest valid endpoint-control vector fallback.

**Progress:** added TestMarkerOrientationUsesParserCurveTangentsAcrossZeroLengthSegments to the existing marker_test.go. It exercises zero-length cubic and quadratic segments followed by non-zero lines, an interior zero-length cubic between horizontal and vertical segments, and a cubic with coincident control points but a non-zero endpoint. **Status: Implemented — unverified.** Runtime tests and independent SVG 2 comparison remain required. Next, audit zero-length and degenerate elliptical arcs.


## S4 marker directionality plan — L167 (2026-12-17)

**Scope:** cover degenerate SVG elliptical arc behavior at marker vertices. Zero radii must use the straight-line fallback and preserve line direction; an arc whose endpoint equals its current point must be omitted rather than creating an extra coincident marker vertex.

**Progress:** path.go now suppresses vertex/tangent insertion for same-endpoint arc commands while retaining existing zero-radius line fallback. Added TestMarkerOrientationArcDegeneraciesFollowSVGPathRules to marker_test.go for vertical/horizontal zero-radius arcs and a coincident-endpoint arc embedded between line segments. **Status: Implemented — unverified.** Focused/full Go tests, vet, formatting, and independent SVG 2 renderer comparison remain required. Next audit analytic arc endpoint tangents for rotated ellipses and sweep/large-arc combinations.


## S4 marker directionality plan — L168 (2026-12-17)

**Scope:** validate the complete SVG elliptical-arc flag matrix against independent parameterized ellipse derivatives: small positive sweep, large positive sweep, small reverse sweep, and large reverse sweep, including rotated ellipses.

**Progress:** audited the existing L437 derivative-oracle test and corrected its reverse traversal case. A 20°→100° endpoint pair with sweep=false selects the 280° reverse arc, so largeArc must be true. The prior fixture incorrectly described the small reverse arc flag combination while expecting the derivative of the large reverse traversal. No production code change was warranted. **Status: test fixture corrected — unverified.** Runtime test, gofmt, and vet execution remain outstanding. Next, test near-semicircle boundaries and extreme ellipse eccentricities.


## S4 marker directionality plan — L169 (2026-12-17)

**Scope:** validate endpoint tangent direction immediately below and above the 180-degree arc-selection boundary for both sweep directions. Repeat with very small, unit, and very large finite radii to detect scale-dependent numerical instability.

**Progress:** added TestArcMarkerTangentsRemainStableNearSemicircleAcrossScales to marker_test.go. It checks four combinations of semicircle-adjacent arc selection, rotated ellipse derivatives, and scale factors 1e-150, 1, and 1e150 with normalized direction comparisons. **Status: Implemented — unverified.** No production change was made without a demonstrated mismatch. Runtime test, gofmt, full tests, vet, and independent SVG renderer comparison remain required. Next audit high eccentricity and automatic radii-correction boundaries.


## S4 marker directionality plan — L170 (2026-12-17)

**Scope:** validate arc endpoint tangent direction for highly eccentric ellipses, including both wide and tall major-axis orientations and endpoints near ellipse extrema.

**Progress:** added TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses to marker_test.go. It covers a 1e12 radius ratio, two axis orientations, rotated ellipses, and independent parametric derivative comparisons. **Status: Implemented — unverified.** No production change is claimed. Next test automatic radii-correction feasibility boundaries.


## S4 marker directionality plan — L171 (2026-12-17)

**Scope:** exercise SVG automatic arc radii correction immediately below, at, and above the feasibility boundary, including marker endpoint tangent stability.

**Progress:** added TestArcMarkerTangentsRemainFiniteAcrossRadiiCorrectionBoundary in marker_test.go and TestCorrectArcRadiiAtChordFeasibilityBoundary in path_parser_test.go. The tests verify unchanged radii at/below the boundary, proportional correction above it, and finite nonzero endpoint tangents for both sweep directions on rotated eccentric geometry. **Status: Implemented — unverified.** No production change is claimed. Next broaden the oracle to rotated chords with both local components nonzero.


## S4 marker directionality plan — L172 (2026-12-17)

**Scope:** validate automatic arc radii correction for rotated chords with both local components nonzero, including strongly eccentric ellipses where either normalized axis dominates.

**Progress:** added TestCorrectArcRadiiForTwoComponentRotatedChords in path_parser_test.go and TestArcMarkerTangentsRemainFiniteForRotatedCorrectionComponents in marker_test.go. The correction-factor oracle is independently calculated from normalized fixture coordinates; the marker test checks both sweep directions. **Status: Implemented — unverified.** Next inspect representability limits in the extreme-eccentricity correction/tangent pipeline.


## S4 marker directionality plan — L173 (2026-12-17)

**Scope:** preserve endpoint marker tangents for exact major-axis diameter arcs when extreme eccentricity causes the normalized minor radius to underflow.

**Progress:** arcEndpointTangents now has a narrow analytic fallback for both major-axis orientations. Added TestArcMarkerTangentsSurviveExtremeEccentricScaling, covering both sweep directions and checking unit, opposite endpoint tangent directions for radius ratios up to 1e600. **Status: Implemented — unverified.** Next examine near-diameter non-exact chords at the same representability boundary.


## S4 marker directionality plan — L174 (2026-12-17)

**Scope:** preserve marker endpoint tangent directions for near-diameter arcs when extreme eccentricity causes common-scale normalization to underflow the minor radius and chord component.

**Progress:** arcEndpointTangents now has an ellipse-space fallback for the normalization-underflow path. Added TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity, covering both minor-axis orientations, both large-arc choices, and both sweep directions. **Status: Implemented — unverified.** Next add an independent direction oracle and rotated fixtures.


## S4 marker directionality plan — L175 (2026-12-17)

**Scope:** verify near-diameter extreme-eccentricity fallback directions against an independent analytic ellipse-derivative oracle.

**Progress:** added TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle in marker_test.go. The oracle independently constructs unit-circle center geometry and compares normalized endpoint derivative directions for both minor-axis orientations and all large-arc/sweep combinations. Extreme-ratio rotated coordinates are excluded because float64 input representation loses the tiny-axis component when mixed into the major-axis coordinate; moderate rotated cases remain covered by earlier tests. **Status: Implemented — unverified.** Next audit feasibility-boundary rounding and fallback preconditions.


## S4 marker directionality plan — L176 (2026-12-17)

**Scope:** audit the extreme-eccentricity ellipse-space tangent fallback preconditions and branch boundaries. Cover (1) exact major-axis diameter shortcut versus the general underflow fallback, (2) a nonzero normalized minor radius immediately above the float64 underflow boundary, (3) normalized minor-radius underflow with a representable ellipse-space ratio, and (4) invalid/non-finite intermediate rejection. Use independent normalized-direction oracles where the input coordinates retain the intended minor-axis component; document float64-unrepresentable rotated combinations instead of asserting fabricated geometry.

**Progress:** added TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle to the existing marker_test.go arc-tangent group. It exercises a nonzero subnormal normalized minor-radius ratio (1e-320) and checks all large-arc/sweep combinations against an independently constructed ellipse-derivative direction oracle. No production change was justified by this boundary case. **Status: Implemented — unverified.** Focused/full Go tests, gofmt, vet, and independent SVG 2 renderer comparison remain outstanding.


## SVG transform propagation through referenced and clipped content — L521 progress

L521 begins by correcting the ClipPath coordinate frame: the clip geometry for both `userSpaceOnUse` and `objectBoundingBox` is now composed with the referencing element's own transform; the object-bounding-box path then appends the target bounds mapping. Added two focused regressions to the existing `clip_test.go`: direct target-transform propagation and composition with an ancestor transform. The production change is in `engine.go`; no new test file was created.

**Status: Implemented — unverified.** The change and tests are committed on `main` (engine: `a3fc38d`; tests: `4ab5e8e`). Runtime Go tests, gofmt, full suite, vet, and independent SVG 2 renderer comparison have not been executed. Remaining L521 work: verify transform placement across `use`/symbol references, nested referenced content, and ClipPath userSpace/objectBoundingBox frames; add cases only to existing `use_test.go` and `clip_test.go`.


L521 follow-up: extended the user-space ClipPath frame to account for a `<use>` instance's `x`/`y` placement (without applying that offset twice to objectBoundingBox clips, whose measured bounds already include it). Added `TestClipPathUserSpaceOnUseFollowsUseInstancePosition` to the existing `clip_test.go`. **Status: Implemented — unverified.** Renderer and test commits: `893c527`, `22b368e`. Remaining L521 work continues with transformed referenced containers and symbol viewport cases.


L521 validation expansion: added grouped regressions for (1) `objectBoundingBox` clip geometry on a target with its own transform and (2) `userSpaceOnUse` clip geometry on a `<use>` host combining its transform with x/y placement. Both cases are in the existing `clip_test.go`; no new test file. Test commit: `6c99123`. **Status: Implemented — unverified**; focused and full tests, formatting, vet, and external renderer comparison remain to be run.


L521 percentage-position follow-up: aligned the `userSpaceOnUse` clip frame for a `<use>` host with the renderer's existing viewport/font-aware resolution of the host's `x` and `y`. This avoids treating percentage offsets as zero in the clip frame while the referenced instance is positioned using the parent viewport. Added `TestClipPathUserSpaceOnUseResolvesPercentageUsePosition` to the existing `clip_test.go`. Production commit: `b60020e`; regression commit: `1c89e8a`. **Status: Implemented — unverified.**


L521 objectBoundingBox percentage-placement follow-up: ClipPath bounds for a `<use>` host now resolve the instance's x/y with the active parent viewport and computed font context before constructing the object bounding box. This aligns the clip's measured instance bounds with the placement used by actual `<use>` rendering. Added `TestClipPathObjectBoundingBoxResolvesPercentageUsePosition` to the existing `clip_test.go`. Production commit: `8886318`; regression commit: `eef6f53`. **Status: Implemented — unverified.**


L521 symbol-instance follow-up: `nodeGeometryBounds` now includes symbol child geometry, and the `<use>` instance-bounds path applies the symbol's instantiated viewport dimensions, viewBox mapping, and preserveAspectRatio mapping before objectBoundingBox clipping. Added `TestClipPathObjectBoundingBoxUsesSymbolViewport` to the existing `clip_test.go`. Implementation commits: `fb191df`, `63de5d3`; regression commit: `2651d37`. **Status: Implemented — unverified.**


L521 nested-use follow-up: geometry-bound traversal now carries viewport/font context into nested `<use>` references, and symbol descendants with a valid `viewBox` resolve nested percentage positioning against that viewBox coordinate space. Added `TestClipPathObjectBoundingBoxNestedUseUsesSymbolViewBox` to the existing `clip_test.go`. Implementation commits: `43df98c`, `de34ca1`; regression commit: `aed1057`. **Status: Implemented — unverified.**


L521 nested-SVG follow-up: viewport-aware geometry traversal now maps nested `<svg>` descendants through the nested viewport's x/y placement, width/height, viewBox, and preserveAspectRatio transform. Added `TestClipPathObjectBoundingBoxNestedSVGInSymbolViewport` to the existing `clip_test.go`, covering a percentage-sized nested SVG inside a referenced symbol. Implementation commit: `98e55ed`; regression commit: `d5b5c26`. **Status: Implemented — unverified.**


L521 nested viewport overflow follow-up: viewport-aware geometry bounds now intersect nested `<svg>` content bounds with its transformed viewport rectangle whenever overflow is not `visible`, matching the renderer's nested viewport clipping behavior. Added `TestClipPathObjectBoundingBoxRespectsNestedSVGOverflow` to the existing `clip_test.go`. Implementation commit: `1a64c56`; regression commit: `bbb7d90`. **Status: Implemented — unverified.**


L521 symbol-without-viewBox follow-up: referenced symbols are now measured through an SVG instance clone before descendant geometry is resolved. This ensures the `<use>` width/height establish the percentage viewport basis even when the symbol has no `viewBox`; the symbol's own transform remains applied once by the instance host. Added `TestClipPathObjectBoundingBoxSymbolWithoutViewBoxUsesInstanceViewport` to `clip_test.go`. **Status: Implemented — unverified.**

L521 symbol viewport follow-up: repaired the symbol-instance geometry measurement path so it consistently clones symbols into SVG viewport instances, resolves descendants against the use width/height, and applies the referenced symbol transform exactly once. Added a regression for explicit symbol `overflow="hidden"` interacting with objectBoundingBox ClipPath in the existing `clip_test.go`. **Status: Implemented — unverified.**

## L595 — Nested feImage reference failure unwind (2026-12-17)

Added `TestNestedFeImageReferenceFailureRestoresBackdropScope` to the existing `filter_test.go`. The grouped cases cover an unresolved feImage fragment discovered while validating the nested filter and a recursive feImage reference detected while the referenced element is already active. Both paths begin after the caller has pinned BackgroundImage/BackgroundAlpha, then assert backdrop immutability, release of temporary surfaces, and restoration of filter/feImage/clip recursion stacks. No new test file was created.

**Status: Implemented — unverified.** Focused/full Go execution, `go vet ./...`, formatting, and independent renderer comparison remain pending. This slice specifically distinguishes reference-resolution/cycle failure from the nested-primitive failure exercised by L594.


## L596 — Nested feImage referenced-content render failure (2026-12-17)

Added `TestNestedFeImageContentRenderFailureRestoresBackdropScope` to the existing `filter_test.go`. The referenced fragment resolves successfully, but painting its descendant fails with `ErrUnsupportedElement` before any nested filter is entered. The caller filter has already pinned BackgroundImage/BackgroundAlpha; the regression verifies backdrop immutability, temporary-surface release, and filter/feImage/clip stack restoration.

**Status: Implemented — unverified.** Focused/full Go execution, `go vet ./...`, formatting, and independent renderer comparison remain pending. L597 will cover failure while resolving nested viewport/transform geometry, keeping that distinct from descendant dispatch failure.


## L597 — Nested feImage viewport/transform failure (2026-12-17)

Added `TestNestedFeImageViewportTransformFailureRestoresBackdropScope` to the existing `filter_test.go`. The fragment and reference graph are valid, but a non-finite transform fails while setting up the referenced subtree's geometry. The test verifies the error remains classified as `ErrUnsupportedTransform`, the caller backdrop is unchanged, temporary surfaces are released, and filter/feImage/clip stacks unwind.

**Status: Implemented — unverified.** Focused/full Go execution, `go vet ./...`, formatting, and independent renderer comparison remain pending. L598 will consolidate the failure-path invariants across reference validation, nested filter execution, descendant dispatch, and geometry setup to guard against inconsistent cleanup.



## L598 — Nested feImage failure cleanup matrix (2026-12-17)

Add one consolidated regression matrix to the existing `filter_test.go` covering five nested-reference failure phases: nested filter primitive dispatch, unresolved nested fragment, recursive nested fragment, referenced-descendant dispatch, and referenced viewport/transform setup. Every case starts after the caller filter has consumed both BackgroundImage and BackgroundAlpha, then checks the same invariants: caller backdrop pixels remain immutable, the original background context is restored, temporary-surface accounting returns to zero, and filter/feImage/clip recursion stacks are empty. Expected error classes are pinned where the renderer contract is specific.

The matrix supplements the focused L594-L597 regressions rather than replacing them; it provides a single cross-phase contract so future cleanup changes cannot fix one failure path while regressing another. Keep all cases in `filter_test.go`.

**Status: Implemented — unverified.** The source and regression matrix are committed on `main`; focused/full Go execution, `go vet ./...`, formatting, declaration audit, and independent renderer comparison remain outstanding.

## Next phase — L599: mixed reference recursion and depth-boundary cleanup

1. Audit the interaction between nested `feImage` fragment rendering and `<use>` instantiation, including a mixed cycle that crosses both reference mechanisms.
2. Cover just-below, at, and just-above the configured reference-depth boundary; assert deterministic error classification and complete cleanup of both stacks.
3. Exercise the same boundary when the referenced subtree contains a nested SVG viewport and a filter, so viewport and filter scopes are not leaked on early return.
4. Add a successful follow-up render using the same render state after each failure, proving cleanup is not merely reflected by empty maps but is operationally reusable.
5. Keep regressions grouped in `filter_test.go` and the existing `use_test.go`; do not add per-case test files.

Acceptance gate: focused tests, full `go test ./...`, `go vet ./...`, gofmt, declaration uniqueness audit, and named independent-renderer comparisons for successful rendering semantics. Until execution is recorded, L598/L599 remain authored or implemented-unverified, not accepted.


### L599 progress — mixed feImage/use reference depth (2026-12-17)

Added a mixed-reference chain builder and grouped tests to the existing `use_test.go`. The chain alternates Filter Effects `feImage` fragment references with SVG `<use>` references, so both mechanisms contribute to the shared active-reference budget. Tests cover the exact `maxSVGReferenceDepth` boundary, one reference over the limit (expecting `ErrDocumentTooComplex`), and a mixed-kind cycle that must terminate without unbounded recursion.

The expected exact-boundary depth is derived from the active scopes: the initial `<use>`, 85 nested filter/`feImage` pairs, and 85 nested `<use>` instances total 256 active references. This is source-authored only; local execution and independent renderer checks remain outstanding.

**Status: Implemented — unverified.** Next extend L599 to assert same-state recovery after a depth failure and to include nested SVG viewport scope in the mixed chain. Keep tests in `use_test.go`.


L599 viewport follow-up (2026-12-17): wrapped each node in the mixed feImage/use depth-chain fixture in a nested SVG viewport with an explicit viewBox. The exact-limit and one-over cases now exercise nested viewport scope entry/exit throughout the alternating reference chain, rather than only at the chain root. This remains source-authored and unverified; same-state retry after a low-level depth failure remains the next gap.


### L599 same-state retry regression (2026-12-17)

Added `TestNestedFeImageFailureAllowsRetryWithSameRenderState` to the existing `filter_test.go`. The test first invokes `applySVGFilter` with an unresolved nested `feImage` target, checks that filter/feImage/clip stacks and temporary-pixel accounting are restored, then resolves the target and invokes the same filter again with the exact same budget, background context, and recursion maps. It verifies that the retry succeeds and leaves no residual state or backdrop mutation.

This closes the previously identified same-state recovery test gap for the nested-feImage failure path. It does not yet prove recovery after the maximum-depth error path; that remains the next L599 subtask. **Implemented — unverified** pending Go execution and independent render checks.


L599 depth-guard retry follow-up (2026-12-17): added `TestFilterReferenceDepthFailureAllowsRetryAfterUnwinding` to `filter_test.go`. It fills the caller's active-reference map to the shared 256-scope limit, verifies that filter entry returns `ErrDocumentTooComplex` without mutating caller stacks, removes one outer scope, then retries successfully using the same filter, budget, destination, and maps. This complements the unresolved-feImage retry test; the test isolates the filter-entry guard and does not replace the mixed-chain boundary integration test. **Implemented — unverified**.


L599 boundary completion follow-up: added `TestMixedFeImageUseReferenceDepthAcceptsOneBelowLimit` to `use_test.go`, completing the intended 255 / 256 / 257 boundary triplet (one below, exact limit, one above) for the mixed feImage/use chain with nested SVG viewports. The three integration tests remain **Implemented — unverified** pending Go execution.


## L600 — Cross-mechanism Mask / use / Filter Effects references (2026-12-17)

Added two grouped regressions to the existing `mask_test.go`:

- `TestMaskUseFilterFeImageReferenceComposition`: one rendering path enters an outer ClipPath, applies a Mask, instantiates mask content through `<use>`, and executes a nested Filter whose `feImage` resolves a separate same-document target. It asserts visible output inside the clip and transparency outside it.
- `TestMaskUseCrossReferenceCycleTerminates`: covers a mixed `mask → use → mask` cycle and requires fail-closed transparent output without a renderer error.

This extends L599's mixed reference-depth coverage to Mask and ClipPath participation, and covers a cross-kind cycle not represented by the prior feImage/use-only fixture. **Implemented — unverified**: no Go test execution, gofmt, vet, or independent renderer comparison has been performed.

### L600 remaining work

1. Add a mixed-depth boundary fixture in which Mask and ClipPath scopes are active alongside `<use>` and Filter references; derive the expected active depth from the actual renderer entry points rather than guessing from element count.
2. Add retry-after-failure coverage for the combined mask/use/filter path using the same temporary-surface budget and reference maps where the lower-level API permits.
3. Compare successful rendering semantics against an independent SVG implementation and record exact fixtures/results.
4. Audit other reference-bearing features (paint servers, markers, patterns, gradients) for cross-kind depth accounting and cycle policy.

Keep related cases in `mask_test.go`, `filter_test.go`, and `use_test.go`; do not create per-scenario test files.


L600 Mask depth-boundary follow-up: added `buildNestedMaskReferenceChainSVG` and a grouped 255/256/257 boundary matrix to the existing `mask_test.go`. One-below and exact-limit chains must render opaque output; one-over must return `ErrDocumentTooComplex`. The fixture isolates Mask stack accounting and complements (rather than substitutes for) the mixed feImage/use integration matrix. **Implemented — unverified**.


## Next phase — L601: cross-mechanism reference depth and recovery

L600 now has source-level coverage for successful ClipPath + Mask + <use> + Filter/feImage composition, a Mask/<use> cycle, and Mask-only 255/256/257 depth boundaries. The next slice must validate the shared reference budget across mechanisms rather than treating each per-feature boundary test as proof of cross-feature accounting.

1. Trace the actual entry/exit points and shared state for Mask, ClipPath, <use>, Filter, and feImage. Derive a deterministic mixed chain whose active reference scopes exercise the shared 256-depth boundary; do not infer depth from XML node count.
2. Add a grouped 255/256/257 integration matrix that mixes at least Mask with <use> and Filter/feImage (and includes ClipPath where it participates in the same active-scope path). Assert successful pixels below/at the limit and ErrDocumentTooComplex one over.
3. Add a failure-then-retry regression for the combined reference path. Reuse the same lower-level budget and recursion maps where possible; verify backdrop identity/pixels, temporary-pixel accounting, and every participating stack are restored before retry.
4. Keep cases in mask_test.go, filter_test.go, and use_test.go. Extend existing helpers rather than adding per-case test files.
5. Record exact local execution, gofmt, go vet, declaration-audit, and independent-renderer results. GitHub Actions runner allocation remains waived and must not be described as passing.

Acceptance: the mixed boundary is justified by inspected scope transitions; cleanup invariants are asserted on both failure and successful retry; all authored tests are executed locally when Go is available. Until then, label this slice Implemented — unverified.


### L601 progress — mixed Mask / ClipPath / use / Filter / feImage depth boundary

Added `buildMixedMaskUseFilterReferenceDepthSVG` and `TestMixedMaskClipUseFilterReferenceDepthBoundary` to the existing `mask_test.go`. The 255/256/257 triplet is derived from live stack participation: two distinct ClipPath scopes, M nested Mask scopes, U nested `<use>` scopes, one Filter scope, and the final feImage fragment scope. The cases use (M,U) = (126,125), (126,126), and (127,126), respectively. Below-limit and exact-limit cases require opaque output; one-over requires `ErrDocumentTooComplex`.

**Status: Implemented — unverified.** This is an integration boundary regression authored on `main`; Go execution, gofmt, vet, declaration audit, and independent-renderer comparison remain outstanding. Next close L601's failure/retry invariant for the combined path, then audit Marker/Gradient/Pattern reference participation against the same shared-depth contract. Keep all related tests in existing module test files.


### L601 completion — shared Pattern build depth and retry recovery

Added `TestMixedMaskClipUseFilterReferenceFailureAllowsSameBudgetRetry` to `mask_test.go`. It parses the mixed 257-scope fixture once, renders with a caller-owned `temporarySurfaceBudget`, verifies the failed render leaves the destination pixel unchanged and restores Mask/Filter stacks, pixel reservations, and Background identity, then removes the final over-depth Mask edge and successfully retries with the same parsed tree and budget.

The reference audit found that Marker references already use the shared `useStack`, while Gradient and Pattern `href` template inheritance are bounded during definition resolution. Runtime contextual Pattern tile construction is a separate active reference mechanism. `activeSVGReferenceDepth` now includes `patternContextCache.buildingDefinitions`; `TestContextualPatternUseReferenceDepthBoundary` in the existing `pattern_test.go` covers 255/256/257 combined Pattern-build + `<use>` scopes and expects fail-closed transparency one over the limit.

**L601 source implementation complete — unverified.** No Go tests, gofmt, vet, declaration audit, or independent-renderer comparison have run. The audit also exposed a remaining accounting gap: contextual Pattern builders create fresh local `useStack` / `clipStack` maps, so caller reference scopes can be invisible to nested tile rendering. L602 addresses this cross-context accounting rather than claiming the current helper fully solves all mixed chains.

## Next phase — L602: preserve reference depth across contextual paint-server scopes

1. Add render-budget-owned active reference-scope accounting so scopes remain visible when contextual Pattern tile builders create fresh local traversal maps.
2. Route all runtime scope entry/exit paths through balanced accounting: `<use>`, feImage, Marker, ClipPath, Mask, Filter, and contextual Pattern builds. Keep per-kind maps for cycle detection and use the budget counter for cross-context depth; avoid double-counting scopes visible in both.
3. Add a mixed integration matrix with an outer caller reference scope, nested contextual Pattern builds, and an inner reference. Cover 255/256/257 total active scopes, including failure cleanup and same-budget retry.
4. Keep related tests in existing `pattern_test.go`, `mask_test.go`, `filter_test.go`, and `marker_test.go`; do not create one-file-per-case tests.
5. Run gofmt, focused/full Go tests, vet, and an independent renderer comparison when executable validation is available. CI runner allocation remains waived and is not a passing result.

Acceptance requires exact-once accounting at every push/pop, stack recovery on all error paths, and a test demonstrating that an outer reference remains counted while a contextual Pattern uses a fresh local traversal stack.


### L602 implementation complete — render-wide active reference scopes

Added `temporarySurfaceBudget.activeReferenceScopes` and `enterSVGReferenceStackWithBudget`. Runtime scope entry/exit now participates in the shared counter for `<use>`, feImage, Marker, ClipPath, Mask, Filter, and contextual Pattern tile builds. Per-kind maps remain responsible for cycle detection. `activeSVGReferenceDepth` takes the greater of visible local map depth and the render-wide counter, avoiding double-counting while retaining caller scopes when Pattern rendering creates fresh local maps.

Expanded `pattern_test.go` so the 255/256/257 matrix includes an outer `<use>`, nested contextual Pattern builds, and a final inner `<use>`. Added same-budget failure/retry coverage that checks counter, temporary tile, and stack cleanup. Added a Marker budget-cleanup regression in `marker_test.go`; the mixed Mask/ClipPath/Filter/feImage retry test in `mask_test.go` now also asserts the render-wide counter returns to zero.

**L602 source implementation complete — unverified.** Local Go tests, gofmt, vet, declaration audit, and independent-renderer comparisons remain outstanding. CI runner-allocation errors remain waived, not passed.

## Next phase — L603: budget-aware reference traversal during geometry prepasses

1. Audit `nodeGeometryBounds`, `nodeGeometryBoundsWithViewport`, and `nodeGeometryBoundsForUseInstance`: their current local `useStack` depth limit does not include active Mask/Filter/ClipPath or caller scopes.
2. Thread the render budget through these geometry-prepass helpers without breaking package-local callers; use the same render-wide counter for recursive `<use>` entries while retaining local cycle maps.
3. Update ClipPath objectBoundingBox, Mask bounds, and `<use>` context-bounds call sites to pass the current budget. Ensure each temporary geometry scope is released on success and error.
4. Add grouped boundary and cleanup regressions to existing `geometry_bounds_test.go`, `mask_test.go`, and `marker_test.go` only where the corresponding module behavior is exercised.
5. Verify geometry prepasses cannot bypass the combined limit or leak the counter; run focused/full Go tests, vet, and independent-renderer checks when a Go execution environment is available.


### L603 progress — budget-aware geometry reference prepasses

Threaded an optional render budget through `nodeGeometryBounds`, `nodeGeometryBoundsWithViewport`, and `nodeGeometryBoundsForUseInstance`. Their recursive `<use>` traversals now consult the shared active depth and enter/leave the render-wide counter while retaining local maps for cycle detection. ClipPath objectBoundingBox measurement, Mask target bounds, and referenced-use context-bounds call sites now pass the active budget.

Added `TestGeometryBoundsUseReferencesShareRenderBudget` to the existing `geometry_bounds_test.go`. It exercises both geometry helper paths with three nested `<use>` scopes at combined depths 255/256/257, simulates active caller scopes in the budget, and verifies the counter and local cycle map unwind to their baseline after both success and error.

**Status: Implemented — unverified.** Focused/full Go tests, gofmt, vet, and independent-renderer validation remain outstanding. The L603 source changes are grouped in existing engine and geometry test files; no new test file was added.


### L603 completion — geometry prepasses share the render reference budget

Completed the budget propagation audit for geometry-bound calculations in both engine.go and filter.go. The active render budget now reaches ClipPath/Mask target bounds, referenced-use context bounds, Filter region and primitive-subregion geometry, and feConvolveMatrix kernel-unit geometry. The filter-region analysis helper also accepts an optional budget so existing package-local callers remain source-compatible while budget-aware paths preserve outer reference scopes.

Closed two lifecycle gaps found during the audit: Marker scope release is now deferred immediately after entry (the release helper is idempotent, preserving existing early cleanup paths), and Filter region-analysis helpers propagate the budget rather than silently starting a fresh geometry traversal. Related regression tests remain grouped in geometry_bounds_test.go, marker_test.go, and existing Filter tests.

**L603 source implementation complete — unverified.** No local Go test, gofmt, vet, or independent renderer run is claimed. The 255/256/257 geometry test currently simulates pre-existing caller scopes through the budget counter; it does not replace full runtime integration coverage. GitHub CI runner-allocation failures remain waived.

## Next phase — L604: audit non-rendering reference prepasses and traversal bounds

1. Audit every pre-render traversal that follows same-document references, especially Filter background-dependency discovery, Filter image-cycle validation, and geometry/paint-server analysis helpers.
2. Ensure acyclic use chains cannot cause unbounded recursion or bypass the shared depth contract in analysis-only passes; preserve cycle detection and existing return semantics.
3. Where a prepass cannot return an error, introduce an explicit bounded result/status rather than silently treating a truncated traversal as a complete negative result.
4. Add focused boundary, cycle, and failure-recovery tests to existing filter_test.go, use_test.go, and geometry_bounds_test.go; do not create per-case files.
5. Audit every runtime push/pop for exact-once budget accounting and every optional helper callsite for budget propagation. Then run focused/full Go tests, gofmt, vet, and independent-renderer comparisons when executable validation is available.

Acceptance: every reference-following prepass has a documented finite bound and cannot mistake an incomplete traversal for a proven absence of a feature; runtime scope counts are balanced on success and all error paths.


### L604 progress — bound Filter Background dependency discovery

Audited the analysis-only Filter Background dependency predicate, which follows same-document use references before rendering but returns only bool and cannot propagate ErrDocumentTooComplex. Its use-reference traversal now enforces maxSVGReferenceDepth. If another valid local reference exists at the boundary, it returns true conservatively so the caller preserves the Background snapshot; the actual render path remains responsible for reporting the over-depth document error. The per-reference map entry is released with defer on every return path.

Added TestBackgroundDependencyPrepassBoundsNestedUseReferences to the existing filter_test.go. It builds an acyclic chain longer than the shared reference limit with a BackgroundImage-reading filter beyond the cutoff and asserts the prepass does not incorrectly report a definite absence. **Implemented — unverified**; Go execution, formatting, vet, and renderer comparison remain pending.


### L604 progress — Filter feImage/use cycle-analysis cleanup

The bounded Filter image-reference validator already enforces the combined feImage + use depth limit and distinguishes feImage cycles from use-only cycles. A lifecycle audit found that its local `visiting` and `activeUse` maps were manually deleted after recursive calls. Changed both entries to deferred cleanup immediately after insertion, ensuring every early error return unwinds the current reference path consistently. Existing grouped tests already cover direct/indirect feImage cycles, cycles closed through `<use>`, allowed use-only cycles, XLink references, exact-depth acceptance, and combined-depth rejection.

**Implemented — unverified.** No Go test, gofmt, vet, or independent renderer run has been performed.


### L604 progress — Gradient and Pattern template resolver boundary audit

Audited the same-document paint-server template resolvers. `resolvePatternDefinition` uses an ID-keyed visiting set, rejects cycles and chains beyond `maxSVGReferenceDepth`, and defers visiting-set cleanup; existing `pattern_test.go` covers exact/over-depth behavior, cycle recovery, fuzzed graph termination, and reuse of the same visiting map. Gradient template resolution likewise has a visiting-set cycle guard, a maximum-depth check, and deferred cleanup; existing `gradient_test.go` covers exact 256 / over-depth 257 chains and cyclic definitions. Added `TestGradientHrefOverDepthRootDoesNotPoisonValidSubchain` to prove that rejecting an over-depth root does not prevent a valid terminal or last in-range definition from resolving independently.

Pattern dependency expansion is additionally bounded by `maxPatterns` and a `building` cycle guard. The recursive walks over ordinary child nodes do not follow reference edges; their resource recursion returns through the bounded Pattern/Gradient resolvers. **Implemented — unverified.** Go tests, gofmt, vet, and independent renderer comparisons remain outstanding.


## Next phase — L620: Pattern dependency ordering and cycle semantics

1. Audit `buildPatterns` dependency expansion, especially recursive `build(ref)` calls for Pattern references encountered in resolved child `fill`/`stroke` declarations.
2. Add grouped regressions in the existing `pattern_test.go` for forward references and a multi-level forward dependency chain; verify output is independent of document declaration order.
3. Add cyclic Pattern dependency coverage. Verify the `building` guard terminates construction, no partially constructed tile is published as complete, and unrelated acyclic Pattern dependencies remain usable.
4. Compare the current recursive prebuild behavior with SVG paint fallback semantics. If a cycle exposes order-dependent partial output, change construction to fail closed for the cyclic edge without invalidating unrelated definitions.
5. Keep all tests in existing module files. Run focused/full Go tests, gofmt, vet, and independent-renderer checks when executable validation is available; do not block progress on GitHub CI runner failures.

Acceptance: forward references resolve transitively; cycles terminate without unbounded recursion or stale/partial cache entries; independent paint servers are unaffected; test additions remain grouped in `pattern_test.go`.


### L620 progress — forward Pattern references and cycle-safe dependency construction

Audited the recursive Pattern dependency prebuild in `buildPatterns`. Forward references already recurse into later definitions, but a cycle could allow a tile to be completed and cached while a referenced Pattern was still active. Added active-path cycle propagation: when a dependency points to a currently building Pattern, every Pattern on that dependency path is marked cyclic and returned without publishing a tile. This keeps incomplete cycle-dependent tiles out of the completed Pattern map while preserving unrelated acyclic definitions.

Added grouped tests to the existing `pattern_test.go`: declaration-order permutations for a three-level forward dependency chain, and a cyclic pair with an explicit fallback plus an independent valid Pattern. No new test file was created.

**L620 implementation complete — unverified.** No local Go test, gofmt, vet, or independent renderer run is claimed. CI runner failures remain waived.

## Next phase — L621: Pattern dependencies through referenced use content

1. Audit dependency discovery for Pattern children that contain `<use href="#...">` where the referenced subtree itself uses a Gradient or Pattern as fill/stroke.
2. Ensure dependency discovery follows only same-document final-ID targets, honors href/XLink precedence already used by the renderer, and applies the shared reference-depth/cycle limits.
3. Add grouped render regressions in `pattern_test.go` for a Pattern whose local child uses a referenced group with a paint-server dependency, including forward declaration and wrong-type duplicate-ID cases.
4. Cover mixed `Pattern → use → Pattern` cycles and ensure the dependency builder does not cache partial tiles or poison independent definitions.
5. Preserve the no-external-fetch policy and keep additions in existing test files. Run focused/full Go tests, gofmt, vet, and independent-renderer checks when executable validation is available; CI runner failures do not block implementation.

Acceptance: paint servers reachable through local `<use>` content are prebuilt correctly; final-ID and depth/cycle semantics are preserved; cyclic dependencies fail closed without affecting unrelated paint servers.


### L621 progress — dependencies through local use subtrees

Implemented dependency scanning for `<use>` nodes found inside resolved Pattern content. The scanner follows local fragment targets through the final document ID map, honors SVG 2 `href` precedence over legacy `xlink:href`, and bounds recursive use traversal with a visited-ID stack and `maxSVGReferenceDepth`. Gradient/Pattern references inside the referenced target subtree are therefore discovered before Pattern tile rasterization.

Added grouped tests in the existing `pattern_test.go` for: a Gradient dependency in a referenced group; a mixed Pattern → use → Pattern cycle with an unrelated valid sibling; and duplicate-ID shadowing of a use target. No test files were added.

**L621 implementation complete — unverified.** No local Go tests, gofmt, vet, or independent renderer run is claimed; CI runner failures remain waived.

## Next phase — L622: use-instance style inheritance and href edge cases in Pattern dependency discovery

1. Compare dependency discovery's style lookup with actual `<use>` instance style semantics. Ensure inherited `fill`/`stroke` and CSS custom properties declared on the `use` host or its ancestors are considered for referenced descendants where they affect effective paint URLs.
2. Cover a target subtree whose paint URL is supplied by a custom property inherited from the Pattern child or the `use` host, including nested `var()` fallback and invalid/cyclic custom-property values.
3. Cover XLink-only references and the rule that an explicitly present empty SVG 2 `href` suppresses XLink fallback.
4. Verify non-local/external references are not fetched or traversed, and wrong-type/final-ID targets do not expose stale dependencies.
5. Keep regressions in the existing `pattern_test.go`; only touch production code where comparison with instance rendering reveals a concrete mismatch. Run focused/full Go tests, gofmt, vet, and independent renderer checks when available; CI failures do not block progress.

Acceptance: dependency discovery sees the same effective paint-server references as a rendered use instance, while preserving href precedence, local-only policy, ID targeting, and reference limits.


### L622 progress — use-instance custom properties and href precedence

Added `resolveCSSCustomPropertiesWithFallback` in `gradient.go`. It resolves declarations in the referenced subtree's own ancestor chain first, then consults the inherited use-host chain, preserving nested `var()` fallback and cycle/depth handling. Pattern dependency discovery passes the use host when it descends into a local referenced target, so host-provided custom properties can expose paint-server dependencies before tile construction.

Added grouped tests to existing `pattern_test.go`: `TestPatternUseSubtreeInheritsHostCustomProperties` covers a nested fallback resolving to a host-provided Gradient; `TestPatternUseHrefEmptyAndXLinkFallbackPrecedence` covers XLink-only href and explicit empty SVG 2 href suppressing XLink fallback. No new test file was created.

**L622 implementation complete — unverified.** No Go test, gofmt, vet, or independent renderer run is claimed; CI runner failures remain waived.

## Next phase — L623: nested use inheritance chains and custom-property invalidation

1. Audit nested `<use>` inside a referenced target. Custom properties from each use host must remain available in correct nearest-scope order without allowing a farther host to override a declaration on a nearer host or referenced subtree.
2. Cover multi-hop use chains where the final referenced node consumes a custom property declared on the outer use host, inner use host, or target's own ancestor; assert nearest declaration wins.
3. Cover custom-property self/mutual cycles, missing values with and without fallback, nested fallback functions, and depth-limit termination in Pattern dependency discovery.
4. Verify an invalid custom-property paint declaration does not create a false dependency or poison unrelated valid paint servers; preserve SVG paint fallback behavior at render time.
5. Keep tests grouped in `pattern_test.go` and extend existing CSS tests only if a shared resolver contract needs direct unit coverage. Run focused/full Go tests, gofmt, vet, and independent renderer checks when available; CI runner failures do not block development.

Acceptance: nested use inheritance matches nearest-scope cascade for dependency discovery; cyclic/invalid vars terminate deterministically; fallback and unrelated Pattern definitions remain correct.


### L623 progress — nested use inheritance chains and custom-property invalidation

Replaced the single inherited use-host pointer with an ordered fallback chain. During Pattern dependency discovery, nested use hosts are prepended so the nearest host wins, while outer use hosts remain available as fallback scopes. The renderer now carries the same fallback chain in `svgStyle` into each referenced instance, and resolves both fill and stroke `var()` expressions against it. This closes the previous mismatch where dependency discovery could find a host-provided Gradient but the referenced renderer subtree could not resolve that same custom property.

Added grouped tests to existing `pattern_test.go`:
- `TestPatternNestedUseCustomPropertyScopesPreferNearestHost`: inner use host overrides outer host;
- `TestPatternNestedUseOuterVariableAndCyclicFallback`: outer-host variable survives an inner use boundary and cyclic custom property uses a nested fallback;
- `TestPatternUseHostInheritedStrokePaintDependency`: use-host stroke paint is discovered and inherited by referenced geometry.

**L623 implementation complete — unverified.** No Go tests, gofmt, vet, or independent renderer run is claimed.

## Next phase — L624: custom-property shadow-tree semantics and reference-boundary coverage

1. Compare custom-property inheritance through referenced target ancestors with SVG/CSS use shadow-tree semantics; do not assume the original DOM ancestor chain always participates in the instance.
2. Cover custom properties on the referenced target root, its ordinary descendants, the use host, and ancestors of the use host; verify the nearest applicable instance scope wins.
3. Cover nested use chains at the exact `maxSVGReferenceDepth` boundary and one beyond it, ensuring dependency scanning and actual rendering terminate consistently without stale Pattern cache entries.
4. Cover mutually cyclic custom properties, invalid substitutions without fallback, fallback containing multiple nested functions, and independent valid Pattern siblings.
5. Keep all Pattern cases in `pattern_test.go`; only add direct resolver tests to an existing CSS/gradient test file if needed to isolate parser semantics. Run focused/full Go tests, gofmt, vet, and independent renderer comparisons when available; CI runner failures remain non-blocking.

Acceptance: dependency discovery and rendered use instances resolve the same effective paint-server values under nearest-scope inheritance; invalid/cyclic substitutions terminate predictably; depth boundaries are consistent and do not poison sibling definitions.


### L624 progress — custom-property shadow-tree semantics and reference boundary

Introduced `cssCustomPropertyScope` to represent each use-instance boundary. A scope records the use host, the root of the referenced source subtree, the containing instance boundary for host-ancestor lookup, and an optional cloned instance root (for symbol-to-svg instantiation). Variable lookup now stops at the current referenced shadow root rather than leaking declarations from unrelated original-DOM ancestors. It then checks use hosts nearest-first, bounding each host's ancestor lookup to its containing instance before consulting outer scopes. Pattern dependency discovery and renderer `styleFor` share this scope model for both fill and stroke resolution.

Added grouped tests to existing `pattern_test.go`:
- `TestPatternUseCustomPropertiesRespectShadowTreeBoundary`: source-DOM ancestor values do not leak; target-root declarations override use-host values;
- `TestPatternNestedUseReferenceDepthBoundary`: exactly `maxSVGReferenceDepth` use references render, while one additional reference returns `ErrDocumentTooComplex`.

**L624 implementation complete — unverified.** No Go tests, gofmt, vet, or independent renderer comparison is claimed.

## Next phase — L625: inherited host ancestors, symbol instances, and cascade fidelity

1. Cover custom properties declared on ancestors of the use host, including a use nested inside a referenced subtree; verify host lookup stops at the containing instance root and then continues through outer use scopes.
2. Cover `<symbol>` instantiated as an SVG viewport: custom properties on the symbol root and descendants must resolve without leaking from the symbol's original DOM ancestors. Include the cloned instance root boundary.
3. Verify stylesheet declarations, presentation attributes, inline declarations, and `!important` priority for custom properties across source target and use-host scopes; ensure nearest-scope lookup does not bypass cascade within a node.
4. Compare Pattern dependency discovery and actual fill/stroke rendering for the same inherited custom-property URL under nested use and symbol cases.
5. Audit reference depth accounting for chains containing Pattern href templates and use references; retain exact-limit acceptance and over-limit rejection. Keep cases grouped in existing `pattern_test.go` and relevant existing CSS/gradient test files only.

Acceptance: use shadow-tree variable inheritance follows the correct instance boundaries, symbol clones behave consistently, cascade priority is respected within each scope, and dependency discovery matches rendered paint resolution.


### L625 progress — use-host inheritance, symbol instances, and cascade

Added regression coverage for custom properties declared on ancestors of a use host, including a nested use where the nearest inner host declaration wins. Added symbol-to-viewport instance coverage: a declaration on the symbol root must win over the use host, while an unrelated original ancestor outside the symbol must not leak into the instance. Added cascade cases for stylesheet `!important` over normal inline custom-property declarations and inline `!important` in a use-host scope. All tests remain grouped in the existing `pattern_test.go`.

Tests added:
- `TestPatternUseHostAncestorCustomPropertyInheritance`
- `TestPatternUseCustomPropertyCascadeWithinScopes`
- `TestPatternUseSymbolCustomPropertyInstanceBoundary`

**L625 implementation complete — unverified.** No Go tests, gofmt, vet, or independent renderer comparison is claimed.

## Next phase — L626: declaration origins and nested symbol/use boundaries

1. Verify presentation-attribute, stylesheet, inline, and `!important` ordering for case-sensitive custom properties, including same-node conflicts and inherited values.
2. Cover nested use inside a symbol instance where the inner host inherits from the symbol root and an outer use host, without crossing the clone's source-DOM boundary.
3. Verify Pattern dependency discovery sees paint-server references introduced by those inherited values and that the renderer selects the same Gradient/Pattern.
4. Audit the reference-depth accounting path used by Pattern dependency traversal against renderer `activeSVGReferenceDepth`, especially mixed use and Pattern-template chains.
5. Keep regressions grouped in `pattern_test.go` and existing CSS/gradient tests; do not add per-case test files.

Acceptance: CSS declaration origin and importance determine each node's custom-property value before instance inheritance; nested symbol/use scopes resolve identically in dependency discovery and rendering; reference limits fail closed consistently.


### L626 progress — custom-property declaration origins

Removed raw XML-attribute lookup from `cssCustomPropertyValue`. A CSS custom property must come from a CSS declaration; an arbitrary XML attribute cannot create a computed custom property. Stylesheet declarations and the element's `style` attribute remain in the cascade, including the existing `!important` comparison. Added `TestCSSCustomPropertyIgnoresNonCSSXMLAttribute` to the existing `gradient_test.go` (no new test file).

**L626 implementation complete — unverified.** No Go tests, gofmt, vet, or independent renderer comparison is claimed.

## Next phase — L627: custom-property parsing and mixed reference accounting

1. Audit stylesheet cascade ordering for custom properties, including equal-importance source order, selector specificity, and inline priority; verify custom property names remain case-sensitive.
2. Cover nested use inside a symbol instance with values inherited from symbol root, use host, and outer host, ensuring original-DOM ancestors do not leak.
3. Compare Pattern dependency discovery with rendered paint resolution for stylesheet-defined variables and nested fallback functions.
4. Align dependency scanner behavior at the reference-depth limit with renderer failure semantics; ensure a skipped traversal cannot silently produce a partially resolved Pattern tile.
5. Keep tests in existing `pattern_test.go` and `gradient_test.go`; no per-case test files.

Acceptance: only CSS declarations define custom properties; cascade order is correct within each scope; mixed symbol/use chains resolve identically in dependency discovery and rendering; reference-limit exhaustion fails closed.


### L627 progress — nested use inside symbol instances

Added `TestPatternNestedUseInsideSymbolInstanceScopes` to the existing `pattern_test.go`. The test covers a nested use that inherits from a symbol-root custom property and a second nested use that falls back to the outer use host, while an unrelated original-DOM ancestor provides a conflicting value. This checks both symbol-root precedence and outer-host availability through nested symbol content.

**L627 test coverage added — unverified.** No Go tests, gofmt, vet, or renderer comparison is claimed.

## Next phase — L628: dependency scanner reference-limit fail-closed behavior

1. Make Pattern dependency traversal explicitly track reference-depth exhaustion rather than silently skipping a local use target when the bound is reached.
2. Ensure a Pattern whose dependency scan cannot fully inspect its referenced subtree is not rasterized/cached as if dependency discovery were complete.
3. Preserve cycle detection separately from depth exhaustion; cycles remain safely rejected without poisoning unrelated sibling definitions.
4. Add exact-limit and over-limit dependency tests with paint-server dependencies near the terminal use node, grouped in `pattern_test.go`.
5. Compare the scanner's per-kind stack count with renderer `activeSVGReferenceDepth`; document any intentional difference and ensure cross-kind scopes cannot bypass the complexity bound.

Acceptance: dependency discovery never silently accepts a partially traversed use subtree; limit exhaustion fails closed and does not cache an incomplete Pattern tile.


### L628 progress — Background dependency traversal depth boundary

Added a regression in the existing `filter_test.go` proving the Background dependency prepass conservatively reports a possible Background read when a nested `<use>` chain exceeds the shared SVG reference-depth limit. The traversal must not silently truncate and treat an incompletely inspected subtree as dependency-free.

**L628 implementation/test source committed — unverified.** Focused and full Go execution, vet, and independent renderer comparison remain outstanding.

## Next phase — L629: resource failure rollback across Mask, ClipPath, and Filter

1. Extend the Marker cleanup work into Mask, ClipPath, and Filter resource renderers: force a descendant transform/dispatch failure after each resource has acquired its reference scope and temporary surfaces.
2. Assert per-kind reference stacks, shared use/clip stacks, and temporary pixel reservations return to their pre-call values.
3. Repair the same parsed subtree and retry with the same document and render budget; verify the resource renders successfully without stale cycle state.
4. Keep Mask cases in `mask_test.go`, ClipPath cases in `clip_test.go`, and Filter cases in `filter_test.go`; do not add one-file-per-case tests.
5. Compare the resource renderers' cleanup invariants and fix production code only if a regression exposes a leak or caller-state mutation.

Acceptance: failure and retry behavior is consistent across the three resource kinds; caller-owned stack entries are preserved; no temporary pixel reservation or active reference scope survives a completed call.


L629 progress (2026-12-17): Added same-render-state failure/retry regressions for Mask and ClipPath descendants in the existing `mask_test.go` and `clip_test.go`. Both inject a non-finite child transform after resource setup, assert the expected error and cleanup of resource/use/clip stacks plus temporary pixel reservations, repair the parsed child, and retry successfully with the same budget. Filter already has nested `feImage` failure-phase and same-state retry coverage in `filter_test.go` (L598–L599); its exact caller-owned stack preservation and comparable assertion matrix remain to be audited. These are source-level tests only; no execution or independent renderer comparison is claimed.

**L629 remains in progress.** Next inspect the existing Filter failure/retry tests for parity with the Mask/ClipPath invariants, then add only the smallest missing case to `filter_test.go`. Keep all tests in existing module files.


L629 completion (2026-12-17): Mask and ClipPath failure/retry tests now also seed a caller-owned `useStack` entry and assert it remains intact after both the failed render and successful retry. This distinguishes cleanup of scopes acquired by the resource from accidental clearing of caller state. Review of the existing Filter cases confirms `TestNestedFeImageFailureAllowsRetryWithSameRenderState` covers failure/retry cleanup and `TestFilterReferenceDepthFailureAllowsRetryAfterUnwinding` verifies caller-owned use-reference entries survive depth rejection and subsequent retry. The three resource paths now have source-level evidence for the shared cleanup contract.

**L629 implementation/test source complete — unverified.** No local Go execution, gofmt, vet, race/fuzz run, or independent renderer comparison is claimed.

## Next phase — L630: cross-kind resource recursion and rollback matrix

1. Audit mixed reference chains across `<use>`, ClipPath, Mask, Filter, Pattern, Marker, and `feImage`; ensure the shared depth limit counts simultaneous scopes across kinds.
2. Add minimal cycle and over-depth regressions where a cycle crosses resource kinds, asserting the active resource fails closed while unrelated siblings continue rendering.
3. Verify every resource stack and temporary-surface reservation returns to the caller's prior state after cycle rejection and descendant errors.
4. Reuse existing module test files (`use_test.go`, `clip_test.go`, `mask_test.go`, `filter_test.go`, `pattern_test.go`, `marker_test.go`); do not create per-case files.
5. Fix only demonstrated production gaps; keep cycle detection distinct from depth exhaustion and avoid conflating intentional fail-closed rendering with state leakage.

Acceptance: cross-kind reference cycles and depth exhaustion are deterministic, bounded, and recoverable; sibling resources remain usable; caller-owned scopes are preserved.


### L630 progress — Marker participates in the shared cross-kind depth boundary

Extended the existing mixed-reference-depth fixture in `mask_test.go` so the deepest active chain includes Marker rendering nested inside Mask content, with the Marker child applying a ClipPath, optional nested Mask, Filter, and `feImage`. This verifies Marker references (stored in the active `useStack`) are counted simultaneously with ClipPath, Mask, Filter, and `feImage` scopes. The grouped test retains one-below, exact-limit, and one-over cases, plus same-budget retry after over-depth rejection.

**Status: test source committed, not executed.** No production change was made: the current renderer already counts Marker through `useStack`; the integration fixture now exercises that behavior.

## Next phase — L631: Pattern contextual scopes in mixed resource chains

1. Build an integration fixture where a contextual Pattern is sampled from Marker content while the host traversal already holds Mask/ClipPath/Filter or `<use>` scopes.
2. Verify Pattern build scopes contribute to the shared reference-depth limit while per-tile `useStack` and `clipStack` maps are newly allocated.
3. Exercise exact-limit and one-over paths, including a nested paint-server reference whose Pattern tile contains a Filter/`feImage`.
4. Verify a failed contextual Pattern build does not publish a partial tile and leaves `activeReferenceScopes`, `buildingDefinitions`, temporary pixels, and resource stacks unchanged; retry with the same render budget.
5. Keep tests in `pattern_test.go` and reuse existing Marker/Mask fixtures where practical; do not create per-case files.

Acceptance: contextual Pattern scopes cannot bypass the global reference-depth limit when local traversal maps are reset; failure never leaves a cached partial tile or leaked reference scope.


### L631 progress — contextual Pattern honors caller-owned reference scopes

Extended the existing `TestContextualPatternBuildDepthIsBounded` in `pattern_test.go` with two caller-scope cases. A contextual Pattern build is accepted when the render-wide counter has one slot remaining, and the caller's count is unchanged after the build and cache close. A build is rejected when caller-owned resource scopes already reach the shared limit, without publishing entries, reserving pixels, or changing the caller count. This specifically protects the contextual tile path, which creates fresh local use/clip maps and therefore relies on `activeReferenceScopes` to retain outer Marker/Mask/ClipPath/Filter scopes.

The existing `TestPatternMarkerPaintRespectsHostClipPathAndMask` already covers Pattern paint inside Marker content under host ClipPath and Mask effects. The remaining L631 work is to extend this integration to nested Filter/`feImage` scopes and same-budget recovery, then validate with Go execution.

**Status: source committed, not executed.** No production change was required.

## Next phase — L632: contextual Pattern + Marker + Filter integration

1. Extend the existing Marker-backed Pattern fixture (or add one grouped case in `pattern_test.go`) so a contextual Pattern is sampled from Marker content while the host path has a Filter with an internal `feImage` reference.
2. Add a nested Filter/`feImage` inside Pattern tile content if it can be done without changing the expected paint semantics; otherwise assert the host Filter and Pattern scopes overlap.
3. Assert visible Pattern paint and transparent tile gaps remain correct through Marker, host ClipPath/Mask, and Filter composition.
4. Force a nested Filter/Pattern failure after scopes and temporary surfaces are acquired; verify `activeReferenceScopes`, Filter/Mask/ClipPath stacks, Pattern cache entries/build markers, and pixel reservations unwind.
5. Repair the same parsed subtree and retry with the same budget. Keep cases in existing `pattern_test.go` or `marker_test.go`.

Acceptance: contextual Pattern cache construction remains bounded and recoverable when Marker and Filter/`feImage` scopes overlap; no partial tile or stale resource scope survives failure.


### L632 progress — Pattern-backed Marker under host Filter/feImage

Extended the existing grouped Marker/Pattern rendering regression in `marker_test.go` to apply a host Filter containing a same-document `feImage` reference and `feComposite` to the path that paints the Marker. The Marker content itself uses a Pattern. Existing pixel assertions continue to cover opaque Pattern paint, transparent tile gaps, and host ClipPath/Mask exclusions; the test now exercises the overlap of Pattern build, Marker rendering, host Filter, and feImage resolution in one render.

No new test file or production change was introduced. The source is committed but not executed, so the pixel expectations remain unverified in this environment. L632 still needs failure/retry coverage with the same render budget and explicit Pattern cache/resource-scope cleanup assertions.

## Next phase — L633: Pattern/Marker/Filter failure recovery and cache integrity

1. Add a grouped regression in `marker_test.go` or `pattern_test.go` that injects a deterministic failure in the host Filter/feImage path after Pattern-backed Marker setup has begun.
2. Verify the failed render does not retain active reference scopes, Filter/Mask/ClipPath/Marker/use stack entries, Pattern cache build markers, cached partial tiles, or temporary pixel reservations.
3. Repair the same parsed subtree and retry with the same render budget; assert the Marker Pattern paints and the cache contains only completed tiles.
4. Add an independent sibling Pattern/Marker to prove one failed dependency does not poison unrelated resources.
5. Keep all cases grouped in existing module test files; do not add per-case test files.

Acceptance: Pattern-backed Marker rendering remains correct under host Filter/feImage, and a failed nested render is fully recoverable without stale cache or resource state.


### L633 progress — Pattern/Marker/Filter same-tree recovery

Added `TestPatternMarkerFilterFailureReleasesCacheAndAllowsRetry` to the existing `marker_test.go`. The fixture paints a Pattern from Marker content, then fails the host Filter's same-document `feImage` resolution. It asserts the failed render unwinds Mask/Filter stacks, the shared reference-scope counter, temporary pixel reservations, and active Pattern build markers. The test then repairs the `feImage` href and adds its target to the same parsed tree, retries with the same render budget, checks the Pattern-backed Marker pixel, and closes the Pattern cache.

This specifically tests recovery after Pattern-backed Marker painting has been reached and the enclosing host Filter fails. A successfully completed Pattern tile may remain cached across a later host Filter failure; the invariant is that no *active build marker or partial tile* is retained. The current assertion checks active build markers and cache close accounting; a follow-up can strengthen completed-entry validation if the cache representation exposes a stable completion invariant.

**Status: source committed, not executed.** No production change was made.

## Next phase — L634: verify completed Pattern cache entries and sibling isolation

1. Inspect the Pattern context cache entry representation and add an assertion that every retained entry after host Filter failure is a completed tile, not an in-progress or partial build.
2. Add an independent sibling Pattern-backed Marker to the same fixture; prove a failed Filter dependency does not poison the sibling's cache entry or paint.
3. Exercise a failure inside the Pattern tile itself (not only the enclosing host Filter), after a temporary surface has been reserved, then retry after repairing the same parsed subtree.
4. Assert all reference counters, Filter/Mask/ClipPath/Marker/use stacks, cache build markers, and pixel reservations return to their caller-owned baseline.
5. Keep tests grouped in `marker_test.go` and `pattern_test.go`; avoid new per-case files.

Acceptance: completed tiles remain reusable, failed tile construction is never published, and independent siblings remain renderable after a same-budget retry.


### L634 progress — completed Pattern cache entry invariants

Strengthened `TestPatternMarkerFilterFailureReleasesCacheAndAllowsRetry` in `marker_test.go`. After the host Filter/feImage failure, every retained Pattern cache entry is checked for a non-nil tile, matching tile bounds, positive pixel accounting, and a release callback; this distinguishes completed published entries from an incomplete cache object. After the same-tree/same-budget retry, the test additionally requires at least one completed contextual Pattern tile and validates every retained entry before cache close.

The cache implementation publishes entries only after the tile builder succeeds; failed builds release their reservation before insertion. This test now checks that public cache invariant at the Marker/host-Filter integration boundary. It does not yet add a second Marker sibling to this exact fixture, nor does it inject a failure from inside Pattern tile construction.

**Status: source committed, not executed.** No production code change.

## Next phase — L635: Marker sibling isolation and Pattern tile failure

1. Extend the grouped Marker fixture with an independent sibling Pattern-backed Marker and verify it remains paintable when the other Marker path's host Filter/feImage fails.
2. Add a deterministic failure inside Pattern tile content after temporary surface allocation; assert no entry is published and the reservation is released.
3. Repair the same parsed subtree and retry with the same budget; require a completed cache entry and correct pixels.
4. Verify render-wide reference scopes and all resource stacks return to the caller baseline.
5. Keep the regression in existing `marker_test.go` / `pattern_test.go`.

Acceptance: a failed Marker/Filter dependency cannot poison an independent sibling, and a failed Pattern tile build cannot publish partial pixels.


### L635 progress — Pattern tile failure isolation and same-budget retry

Strengthened the existing `TestPatternContextFailureGenerationDoesNotPoisonLaterBuilds` in `pattern_test.go`. The test now checks immediately after a deterministic unsupported-child failure that no Pattern cache entry was published, no cache pixels or temporary reservations remain, and both the definition-build marker and render-wide reference scope have unwound. It then builds an independent healthy Pattern and verifies its green tile pixels, followed by repair of the original Pattern and a same-budget retry whose blue tile pixels are checked. Both successful builds must leave no active build/reference scopes.

This covers the Pattern-tile-internal failure phase (after contextual tile allocation/build has begun), sibling paint-server isolation, and retry in one existing grouped test. The Marker host-Filter integration test from L633/L634 separately covers the outer Filter failure boundary. No production code or new test file was added.

**Status: source committed, not executed.** The grouped test still needs Go execution to validate its fixtures and pixel coordinates.

## Next phase — L636: full resource-stack assertions and SVG protocol breadth

1. Extend the Pattern/Marker/Filter recovery fixture to inspect caller-owned use/ClipPath/Mask stacks where the test harness exposes them, rather than checking only the shared budget counters.
2. Add nested Pattern tile failure while a Marker and host Filter are active, if a deterministic non-flaky fixture can express the ordering.
3. Audit adjacent SVG protocol gaps surfaced by the reference-depth and paint-server work; select the next highest-value protocol family from the coverage matrix.
4. Keep tests grouped in existing module test files and update the coverage matrix with explicit implemented/partial/unsupported distinctions.

Acceptance: nested paint-server failures restore all caller-owned state, and the next protocol-coverage increment is tied to an identified SVG specification gap rather than speculative expansion.


## Next phase — L681: CSS custom-property substitution for root and nested viewport mapping

1. Audit CSS variable substitution at the viewport-property boundary. The general CSS resolver already supports nested `var()`, fallback chains, inherited custom properties, and cycle detection, but `computedPreserveAspectRatio` currently reads the winning declaration without substituting variables.
2. Add grouped root and nested-`svg` render regressions in the existing `engine_viewport_test.go`: direct custom-property substitution, nested fallback, inherited custom-property values, and cyclic/missing-variable behavior.
3. Keep presentation-attribute behavior distinct from CSS declarations; do not silently reinterpret malformed presentation attributes as valid CSS tokens.
4. If a resolved CSS value is valid, route it through the existing `parsePreserveAspectRatio` implementation and verify exact pixel placement for alignment and meet/slice behavior.
5. Keep all cases in the existing viewport test file. No new test file. Run focused and full Go tests when a local Go execution environment is available; CI failures remain non-blocking per project direction.

Acceptance: valid custom-property values and fallback chains affect root/nested viewport mapping consistently; failed variable substitution does not leak state or accidentally reuse a malformed declaration. Runtime and independent-renderer validation remain required.


### L681 progress — preserveAspectRatio CSS custom-property substitution (2026-12-17)

- Updated `computedPreserveAspectRatio` to resolve CSS `var()` substitutions before interpreting the viewport mapping value.
- An unresolved or cyclic variable now follows invalid-at-computed-value behavior for this non-inherited property and uses the initial centered `xMidYMid meet` value.
- Added one grouped test in the existing `engine_viewport_test.go` for root substitution, nested fallback, inherited custom-property values, cyclic fallback, and unresolved-variable behavior. Pixel probes distinguish left/right/center alignment.
- No new test file was created. Source commits: `f61370e` and `ac2afbe`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.


## Next phase — L682: root SVG width/height CSS custom-property sizing

1. Audit root intrinsic-size and viewport-dimension resolution for CSS `var()` values. `rootSVGDimensionValue` currently reads the CSS cascade but does not substitute custom properties, unlike the viewport mapping path completed in L681.
2. Add grouped public-API regressions in the existing `svg2image_test.go` for custom-property width/height pairs, nested fallback, inherited custom properties, and unresolved/cyclic values.
3. Preserve the standalone Render contract: `Options.Width` / `Height` are output raster dimensions, not an external CSS containing block; percentages remain excluded from intrinsic absolute dimensions.
4. Distinguish an absent CSS declaration (presentation attribute remains available) from a declared but invalid-at-computed-value `var()` (the non-inherited dimension uses its initial/auto behavior rather than reviving a lower-priority declaration).
5. Keep all cases in the existing API test file; no new test file. Validate intrinsic-ratio inference and zero-viewport suppression separately.

Acceptance: root width/height custom properties participate in CSS computed sizing without changing percentage or explicit output-surface semantics. Runtime and independent-renderer validation remain required.


### L682 progress — root SVG intrinsic sizing with CSS custom properties (2026-12-17)

- Updated `rootSVGDimensionValue` to substitute CSS `var()` expressions before absolute-length and zero-viewport evaluation.
- A declared but unresolved/cyclic variable now computes to the non-inherited dimension's initial/auto behavior instead of incorrectly reviving the presentation attribute it superseded.
- Added grouped public-API coverage in the existing `svg2image_test.go` for width/height variables, nested fallback chains, cyclic-variable fallback, and unresolved-variable auto sizing. Cases assert inferred raster width and visible output.
- No new test file was created. Source commits: `1dd5506` and `765c080`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L683: nested SVG viewport lengths and CSS custom properties

1. Audit nested `svg` viewport `x`, `y`, `width`, and `height` resolution. Confirm which values already use CSS geometry cascade and which still read raw presentation attributes.
2. Resolve custom properties only after the correct cascade winner is selected; preserve percentage bases, absolute CSS units, font-relative units, and viewport-context behavior.
3. Add grouped render regressions in existing `engine_viewport_test.go` for variable-backed placement and dimensions, inherited variables, fallback chains, and invalid computed values.
4. Verify nested viewport clipping and sibling viewport restoration remain unchanged; include non-zero viewBox origins and at least one transformed parent.
5. Keep all tests in the existing viewport module. No new test file; runtime and independent-renderer validation remain required.

Acceptance: nested SVG viewport geometry uses computed CSS values consistently without changing its containing-viewport percentage basis or leaking viewport state.


### L683 progress — nested SVG viewport CSS custom-property lengths (2026-12-17)

- Added `nestedSVGViewportProperty` to resolve CSS custom-property substitution after selecting the winning nested viewport declaration.
- Nested SVG `x`, `y`, `width`, and `height` now use computed values while retaining the containing viewport as the percentage basis. Unresolved/cyclic values use the existing initial fallback behavior (zero for x/y, auto-sized containing viewport for width/height).
- Added grouped render coverage in the existing `engine_viewport_test.go` for inherited variables, nested SVG placement and dimensions, transformed parent coordinates, fallback chains, invalid variables, and left/right/bottom clipping boundaries.
- No new test file was created. Source commits: `16ba26d`, `836f92d`, and `4f22092`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L684: SVG image geometry custom-property substitution

1. Audit the SVG 2 CSS geometry-property path for `image` and confirm whether x/y/width/height currently substitute custom properties after cascade selection.
2. Add grouped tests in the existing `image_element_test.go` for inherited custom properties, nested `var()` fallback, and invalid/cyclic substitutions.
3. Verify image viewport clipping, preserveAspectRatio mapping, intrinsic auto sizing, and temporary-resource cleanup remain unchanged.
4. Reuse existing embedded raster fixtures/data URIs and avoid introducing new test files or duplicate image fixtures.

Acceptance: SVG image geometry properties resolve computed CSS custom-property values without changing resource decoding, viewport percentage bases, or image allocation accounting. Runtime and independent-renderer validation remain required.


### L684 progress — SVG image geometry CSS custom-property substitution (2026-12-17)

- Updated the shared `svgGeometryProperty` resolver to substitute custom properties after CSS cascade selection. This covers SVG image geometry and the basic-shape / reference geometry call sites that share the same helper.
- Invalid-at-computed-value `var()` expressions now use the geometry property's existing initial-value fallback instead of reviving a superseded presentation attribute.
- Added a grouped render/bounds regression in the existing `image_element_test.go` for inherited custom properties, nested fallback, x/y/width/height resolution, and image-boundary pixel probes.
- No new test file was created. Source commits: `7399201` and `b38ebcf`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L685: CSS custom-property geometry cross-module audit

1. Audit every `svgGeometryProperty` caller (basic shapes, image, use, and geometry-bound prepasses) for consistent computed-value substitution and viewport context.
2. Add compact cross-module render regressions for variable-backed basic-shape coordinates/radii and `use` x/y placement, grouped in existing module test files.
3. Verify geometry bounds and raster output use identical resolved values, including inherited custom properties and invalid/cyclic fallback.
4. Preserve percentage reference bases and font-relative length handling; do not broaden CSS variable behavior to unrelated XML attributes or unsupported CSS grammar.
5. Keep tests consolidated in existing test files. No new per-case files; runtime and independent-renderer validation remain required.

Acceptance: all existing SVG geometry call sites that use the shared property resolver agree on computed CSS custom-property values in both measurement and rendering.


### L685 progress — cross-module CSS geometry custom-property audit (2026-12-17)

- Completed the shared geometry-property call-site audit and found a remaining gap: `line` x1/y1/x2/y2 were still read directly from XML attributes in both the geometry-bounds prepass and raster renderer. Both paths now use `svgGeometryProperty`, including CSS cascade and `var()` substitution.
- Fixed `<use>`-instantiated `symbol` viewport width/height overrides in both geometry measurement and painting. The use host's computed geometry values are now resolved through the same helper before validation and copying into the symbol viewport instance.
- Added grouped tests in existing `engine_viewport_test.go` and `use_test.go` for inherited custom properties, line endpoints, use x/y placement, symbol viewport dimensions, geometry bounds, and raster pixel boundaries.
- Updated the shared resolver comment to document its cross-module role. No new test file was created. Source commits: `6a1c470`, `58f04d0`, `c06655e`, `977ff7f`, and `ca84f35`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L686: CSS geometry computed-value consistency and invalid-value regression matrix

1. Add explicit invalid/missing/cyclic custom-property tests for line coordinates and `<use>` geometry, ensuring computed-value invalidation uses initial values and does not revive presentation attributes.
2. Audit remaining geometry-property paths that may bypass `svgGeometryProperty`, including any legacy bounds helpers or special rendering branches; convert only genuine CSS geometry properties, not XML-only attributes such as `points` or path data.
3. Add compact tests for stylesheet declarations, duplicate declarations/cascade priority, and custom-property fallback in the affected modules.
4. Confirm the same resolved values are consumed by bounds measurement, clipping/effect prepasses, and final rendering; preserve viewport percentage bases and font-relative lengths.
5. Keep tests grouped in existing module test files; no new test file. Runtime and independent-renderer validation remain required.

Acceptance: supported SVG CSS geometry properties have a consistent computed-value path across every consumer, with no raw-attribute bypass in measurement or painting.


### L686 progress — invalid computed CSS geometry regression matrix (2026-12-17)

- Added grouped negative-path coverage for `line` geometry: missing and cyclic `var()` values use the initial coordinate value and do not revive overridden presentation attributes.
- Added grouped negative-path coverage for `<use>` x/y: missing and cyclic custom-property values compute to zero rather than falling back to the XML x/y attributes. Both geometry bounds and raster output are asserted.
- Existing L685 positive-path tests cover stylesheet/inherited custom properties, line endpoints, use placement, symbol viewport dimensions, and geometry/raster parity. Raw x1/y1/x2/y2 attribute reads have been removed from the renderer and bounds paths.
- Tests remain consolidated in existing `engine_viewport_test.go` and `use_test.go`; no new test file.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L687: geometry property cascade and CSS-wide keyword audit

1. Verify the shared geometry resolver applies CSS-wide keywords (`inherit`, `initial`, `unset`, `revert`, `revert-layer`) according to property inheritance and cascade support, rather than treating them as numeric lengths.
2. Add grouped cascade tests for geometry properties on basic shapes, lines, images, and `use`, including stylesheet versus presentation attribute versus inline style precedence and duplicate declarations.
3. Verify custom-property substitution occurs after cascade winner selection and that invalid-at-computed-value declarations do not resurrect lower-priority declarations.
4. Keep the scope limited to implemented CSS grammar and supported geometry properties; record unsupported cascade layers or keyword behavior explicitly rather than claiming full CSS conformance.
5. Keep tests in existing module test files. Runtime, full-suite, vet, and independent renderer validation remain required.

Acceptance: geometry properties have documented, consistent cascade and computed-value behavior across their supported element families.


### L687 progress — CSS-wide keywords for SVG geometry properties (2026-12-17)

- Extended `svgGeometryProperty` to interpret CSS-wide computed-value keywords. Explicit `inherit` resolves the parent's computed geometry property; `initial` and non-inherited `unset` select the property's initial geometry value (represented as the renderer's empty/zero-or-auto input). `revert` and `revert-layer` currently map to the renderer's initial fallback where no lower-origin/layer value is exposed by the geometry accessor.
- Added grouped tests in existing `engine_viewport_test.go` for explicit inheritance, initial/unset not reviving presentation attributes, and stylesheet declarations overriding presentation attributes.
- No new test file was created. Source commits: `ce5f04c` and `b851170`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending. The `revert-layer` case still needs a more complete cascade-layer-specific regression and must not be considered fully conformant yet.

## Next phase — L688: cascade-layer and inline CSS-wide keyword semantics

1. Audit the interaction of inline `revert` / `revert-layer` with stylesheet declarations, presentation attributes, importance, and cascade layers.
2. Implement rollback to the correct earlier cascade origin/layer rather than treating every geometry `revert-layer` as an initial value.
3. Add compact grouped tests for layered geometry declarations, inline styles, `!important`, and duplicate declarations; keep them in existing viewport/geometry test files.
4. Confirm `inherit`, `initial`, `unset`, `revert`, and `revert-layer` behavior is consistent for line, shape, image, and use geometry consumers.
5. Record unsupported cascade features explicitly; do not claim full CSS cascade conformance without independent validation.

Acceptance: geometry CSS-wide keywords roll back to the correct modeled cascade level, and remaining unsupported cascade-origin behavior is documented precisely.


### L688 progress — inline CSS cascade rollback (2026-12-17)

- Refactored stylesheet property lookup to accept an excluded-layer set, allowing inline `revert-layer` to roll back the unlayered author layer and reveal the strongest remaining layered declaration.
- Updated style-attribute winner selection to preserve source order among declarations of equal importance and correctly retain an earlier `!important` declaration when followed by a normal declaration.
- Added grouped regression tests in existing `engine_viewport_test.go` for inline `revert-layer` exposing a layered geometry declaration, `!important` surviving a later normal duplicate, and last-declaration wins for equal importance.
- Source commits: `1a52faf`, `62295cf`.

**Status: source committed, not executed.** Go tests, vet, and renderer comparison have not been run. The current implementation models author styles and presentation attributes; user-origin and UA-origin stylesheets are not modeled, so `revert` remains limited to the renderer's initial-value fallback. Inline `revert-layer` with important layered declarations and nested layer ordering still require additional focused coverage.

## Next phase — L689: CSS cascade rollback across geometry element families

1. Extend the rollback regression matrix from line geometry to basic shapes, images, nested SVG viewports, and `use` symbol viewport overrides.
2. Verify normal and important layer ordering, nested layers, anonymous layers, and unlayered declarations for the supported parser subset.
3. Verify stylesheet `revert` and `revert-layer` behavior when presentation attributes are present, without incorrectly resurrecting declarations from the rolled-back origin/layer.
4. Consolidate duplicate style-attribute declaration handling so geometry and custom-property resolution share consistent importance/source-order rules where appropriate.
5. Document unsupported user-origin/UA-origin behavior and unsupported CSS syntax rather than claiming complete CSS cascade conformance.

Acceptance: all implemented geometry consumers use the same cascade rollback semantics, with unsupported cascade origins and syntax explicitly identified.


### L689 progress — geometry cascade layer coverage (2026-12-17)

- Extended the stylesheet winner metadata with its effective cascade-layer rank. Inline declarations now correctly lose to important declarations in named cascade layers, while inline important declarations still win over unlayered stylesheet important declarations by specificity.
- Added grouped tests in the existing `engine_viewport_test.go` covering inline `revert-layer` across rect, image, use, and line geometry properties, plus important declarations in ordered layers outranking inline `!important`.
- Source commits: `62fdd2f`, `d1166c1`, `0c5c9d5`, `9ba724b`.

**Status: source committed, not executed.** No Go test, vet, or independent renderer run has been performed. The new cases verify shared geometry-property resolution paths, but they do not establish full paint/bounds behavior for every element family. Nested layer rollback, anonymous layers, and mixed important/normal layer rollback remain to be audited.

## Next phase — L690: nested and anonymous cascade-layer rollback

1. Test named nested layers and anonymous layers with `revert-layer`, including rollback through multiple consecutive layers.
2. Test important layer order in nested layers and confirm the first declared layer wins among important declarations.
3. Verify unlayered normal and important declarations interact correctly with layered declarations and inline styles.
4. Extend rollback behavior to geometry properties consumed by nested SVG viewports and `use` symbol viewport sizing.
5. Record unsupported cascade syntax and origins precisely; run focused Go tests and full suite when execution is available.

Acceptance: layer rollback follows the implemented CSS cascade ordering for named, nested, anonymous, important, and unlayered declarations, with geometry consumers sharing one resolver.


### L690 progress — nested and anonymous CSS cascade-layer rollback (2026-12-17)

- Added grouped regression coverage to the existing `engine_viewport_test.go` for named nested layers, multiple anonymous layers, nested `revert-layer`, repeated rollback across consecutive layers, and important declarations in nested layers.
- The tests exercise the shared `svgGeometryProperty` resolver; they also check that important declarations in earlier nested layers outrank later nested layers and inline `!important` under the currently modeled author cascade ordering.
- No production source change or new test file was needed in this slice: the audit produced targeted conformance tests for the existing layer-tree ordering and rollback implementation.
- Test execution, full Go suite, `go vet`, and independent browser-renderer comparison have **not** been performed. Treat this as test coverage added, not runtime conformance proven.

## Next phase — L691: cascade-layer statement ordering and cross-stylesheet identity

1. Audit named layer ordering statements (`@layer a, b;`) across multiple style elements and verify first declaration order is stable even when layer blocks are encountered later.
2. Verify anonymous layer identity remains unique across style elements and nested contexts, while repeated references to the same named nested layer merge into one layer.
3. Add compact grouped tests in the existing `engine_viewport_test.go` for ordering statements before/after layer blocks, repeated named paths, anonymous-layer isolation, and both normal/important declarations.
4. Verify rollback does not accidentally cross from one anonymous layer into another or discard declarations from a distinct named nested layer.
5. Keep user-origin/UA-origin stylesheets and unsupported at-rule syntax explicitly out of the conformance claim; run focused tests, full suite, vet, and an independent browser comparison when execution is available.

Acceptance: supported layer-order statements, nested named-layer identity, and anonymous-layer identity produce deterministic rollback results across multiple embedded style elements, with unsupported CSS cascade features documented rather than implied.


### L691 progress — CSS layer order statements and cross-stylesheet identity (2026-12-17)

- Added grouped regressions to the existing `engine_viewport_test.go` for `@layer early, late;` ordering declared in one style element and populated in later style elements.
- Covered normal declarations (later layer wins), important declarations (earlier layer wins), repeated named-layer blocks merging into one layer, and `revert-layer` in a second anonymous layer exposing the first anonymous layer.
- No new test file was created. The existing shared layer registry in `collectCSSRules` is exercised across all style elements in the SVG tree.
- Source test commit: `db534b71c3f9c1bc88b58565d60d504339d96268`. Runtime tests, full suite, vet, and independent browser comparison remain **not executed**; this is regression coverage added, not a verified conformance claim.

## Next phase — L692: CSS layer-name parsing and malformed layer at-rules

1. Audit the supported grammar for layer-order statements and nested layer names, including whitespace, comma lists, dotted paths, empty names, and malformed declarations.
2. Ensure malformed layer names or statements are rejected without silently creating incorrect layer identities or changing the order of subsequent valid layers.
3. Add compact tests to the existing `engine_viewport_test.go` for valid nested order statements, repeated paths, invalid empty list entries, and malformed at-rule recovery.
4. Check escaped identifiers and comments around layer names against the parser's documented CSS subset; implement only cases that can be handled consistently by the existing tokenizer.
5. Document unsupported CSS layer syntax and retain the explicit limitation that user-origin/UA-origin cascade is not modeled.

Acceptance: valid supported layer names and order statements have stable identity/order across style elements; malformed layer syntax does not corrupt following valid rules, and unsupported syntax is clearly recorded.


### L692 progress — CSS cascade layer-name validation and error recovery (2026-12-17)

- Added a focused layer-name parser for the supported dotted-identifier subset. Named layer blocks and comma-separated order statements now validate every component before registering a layer.
- Layer-order statements are treated atomically: an empty or malformed entry prevents partial registration, so an invalid list cannot silently reorder otherwise valid layers. Malformed named blocks are skipped while parsing resumes after their closing brace.
- Comma splitting now respects CSS identifier escapes. Escaped dots are deliberately rejected because the current internal dotted-path representation would otherwise alias an escaped dot inside an identifier with a nested-layer separator; this limitation remains explicit.
- Added grouped tests to the existing `engine_viewport_test.go` for nested order statements, empty list entries, malformed names, and recovery to later valid layer rules. No new test file was added.
- Source commits: `1239adb5759080ebb6ca10fae1a71361822ddb6e` and `4c886e4244ef0b025471929a3e99bdc063d882ec`.
- Tests, full suite, vet, and independent browser comparison remain **not executed**. The implementation and test cases are committed but not runtime-verified.

## Next phase — L693: cascade-layer identity and CSS escape conformance

1. Replace or safely extend the dotted internal layer-path representation so escaped dots in CSS identifiers cannot alias nested layer separators.
2. Verify CSS escape decoding, case sensitivity, repeated named-layer identity, and nested anonymous-layer identity.
3. Audit recovery boundaries for malformed nested blocks and escaped delimiters without consuming following valid at-rules.
4. Add compact tests to the existing `engine_viewport_test.go`; avoid new test files.
5. Keep the supported CSS grammar and unsupported user-origin/UA-origin cascade behavior explicit; run focused tests and the full suite when execution is available.

Acceptance: valid escaped CSS layer identifiers preserve distinct identities from nested paths, malformed syntax recovers deterministically, and all remaining parser-subset limitations are documented.


### L693 progress — escaped CSS layer identity and prelude comments (2026-12-17)

- Replaced dotted-string layer identities with length-prefixed path segments. A decoded identifier containing a literal dot (for example, an escaped dot in CSS source) is now distinct from a nested layer path with two segments.
- Layer parent relationships are recorded explicitly in the layer registry; final nested-layer ordering now groups children using that parent map instead of guessing ancestry from the last literal dot.
- Layer-name parsing now returns validated decoded segments, preserving CSS case sensitivity. Repeated named paths continue to reuse the same segment sequence; anonymous nested layers remain unique.
- Layer block and order-statement preludes now pass through the existing CSS comment stripper before parsing. Escaped delimiters remain handled by the identifier escape scanner.
- Added tests in the existing `engine_viewport_test.go` for escaped-dot versus nesting segment parsing, case-sensitive names, and comments in layer preludes. No new test file was created.
- Source commits: `42a5ecd618773cfa2ddbac863f00f748a6cfca18`, `ee3bb8383b775eab2d5be2dd6a8df21cf5490766`, `c6155ba4d1007269bf9a67be66afe65d765f54ce`, `ddca66be8769980aa3f64568b9616dc72546befd`, and `97bc6f854a89035d7d25bb01253966a096282543`.
- Tests, full suite, vet, and independent browser comparison have **not** been executed. Do not treat this implementation as runtime-verified.

## Next phase — L694: cascade-layer tree ordering and rollback semantics

1. Audit the layer tree's ordering algorithm against CSS Cascade: sibling layer order, nested sublayer order, and the implicit declarations directly in a parent layer.
2. Verify `revert-layer` behavior when the previous candidate is in a sibling layer, a parent layer's own declaration set, an unlayered rule, or an inline style.
3. Verify important declarations reverse layer order consistently for nested and anonymous layers.
4. Add a compact matrix to `engine_viewport_test.go`; keep all layer tests grouped in this existing file.
5. Document any unsupported layer-order edge cases; run focused tests and the full suite when an execution environment is available.

Acceptance: explicit parent relationships and flattened layer ranks agree with tested normal/important cascade precedence, and rollback selects the correct prior candidate without conflating distinct escaped identifiers.


### L694 progress — cascade-layer tree order and element-attached precedence (2026-12-17)

- Audited the flattened nested-layer order against CSS Cascade Level 5: nested sublayers are ordered before the implicit sublayer containing declarations directly in their parent layer; the parent’s own declarations therefore win later in normal order, while earlier nested layers win in important order.
- Corrected an existing precedence error in the geometry cascade resolver: inline !important declarations are element-attached author declarations and outrank stylesheet declarations of equal importance, including important declarations in explicit cascade layers. Normal inline declarations still lose to important stylesheet declarations.
- Corrected custom-property ranking used by var() in geometry values so inline custom-property declarations retain element-attached precedence while important stylesheet declarations still reverse the order of explicit layers and unlayered declarations.
- Added grouped regressions in engine_viewport_test.go for inline important geometry, normal/important parent-vs-child layer ordering, and custom properties supplied by first/second/unlayered/inline declarations. Updated the earlier incorrect inline-important expectation.
- No new test file was created. Go tests, full suite, vet, and browser comparison remain **not executed**; this work is source and regression-test coverage, not a runtime conformance claim.
- Reference basis: CSS Cascade Level 5, sections 6.1 and 6.4.3; the spec places element-attached styles ahead of style-rule declarations at equal importance and orders nested layers before the implicit parent sublayer.

## Next phase — L695: rollback boundaries and cross-layer keyword behavior

1. Verify revert-layer on inline declarations, unlayered stylesheet declarations, named nested layers, and anonymous nested layers.
2. Verify that rollback removes only the winning layer's declarations and exposes the correct next candidate, including parent implicit sublayers.
3. Audit CSS-wide keywords (revert, revert-layer, inherit, unset, initial) through custom properties and geometry var() substitution.
4. Add compact grouped regression cases to engine_viewport_test.go; avoid adding new test files.
5. Keep user-origin and UA-origin cascade explicitly outside the current model, and document any unresolved keyword behavior.

Acceptance: rollback boundaries are deterministic for supported author-layer cases, element-attached precedence is consistent for direct and custom-property-backed geometry, and unsupported origins are not implied to be implemented.

### L695 progress — inline rollback boundaries and custom-property CSS-wide keywords (2026-12-17)

- Corrected inline revert-layer handling for geometry properties. An element-attached declaration now rolls back only the element-attached style and then consults the complete stylesheet cascade; it no longer incorrectly excludes the unlayered stylesheet layer. This also matches the special rule for important declarations in a style attribute: reverting the inline important declaration does not discard intervening author-origin important layer declarations.
- Added TestGeometryInlineRevertLayerBoundaries to the existing geometry test file. It covers normal and important inline revert-layer against both layered and unlayered stylesheet declarations, including custom properties consumed through var().
- Added TestGeometryCustomPropertyCSSWideKeywordResolution for inherit, unset, revert, and initial on custom properties, including invalid-at-computed-value behavior with a var() fallback.
- Custom-property revert-layer continues to remove candidates from the winning layer identity only; inline declarations use a distinct identity, so their rollback exposes stylesheet candidates without conflating the unlayered layer.
- No test files were added. Tests, full suite, vet, and independent browser comparison remain **not executed**. UA/user origins and animation origin are not modeled; revert behavior is consequently limited to the currently modeled author/inheritance behavior.
- Reference: CSS Cascading and Inheritance Level 5, §7.3.5, including the special behavior of revert-layer in important element-attached styles: https://www.w3.org/TR/css-cascade-5/#revert-layer

## Next phase — L696: rollback and specificity interaction matrix

1. Verify that a revert-layer winner rolls back its entire current layer regardless of selector specificity and declaration order, then selects the next candidate using the normal cascade criteria.
2. Verify same-layer normal/important interactions and cross-layer fallback for both ordinary geometry declarations and custom properties.
3. Verify nested and anonymous layer rollback identities remain isolated, including repeated named descendants under distinct anonymous parents.
4. Audit invalid-at-computed-value custom-property substitution and fallback behavior after a rollback.
5. Add grouped cases to engine_viewport_test.go; keep the layer/custom-property matrix together.

Acceptance: inline rollback exposes the complete stylesheet cascade, stylesheet rollback excludes only the winning layer, and specificity is applied only after origin/importance/layer ordering.
### L696 progress — rollback before specificity and anonymous identity isolation (2026-12-17)

- Added TestGeometryCascadeLayerRollbackBeforeSpecificity to verify that layer precedence is evaluated before selector specificity, and that revert-layer removes the winning layer before the next candidate is selected. The cases cover normal declarations, important declarations, and custom properties.
- Added TestGeometryAnonymousLayerRollbackIdentityAndInvalidVar for same-named child layers under distinct anonymous parents, plus invalid-at-computed-value custom-property substitution after a revert-layer rollback.
- Confirmed from the implementation that stylesheetPropertyExcludingLayers re-runs the full candidate comparison after excluding the winning layer, so specificity and source order are recalculated among the remaining candidates rather than reused from the removed winner.
- No new test file was created. Runtime tests, full suite, vet, and browser comparison remain **not executed**.

## Next phase — L697: CSS-wide keyword cascade integration

1. Audit revert and revert-layer handling for stylesheet declarations at both normal and important levels, including the transition from important candidates to normal candidates after rollback.
2. Verify custom-property inheritance and invalid-at-computed-value behavior when a CSS-wide keyword wins after specificity and layer sorting.
3. Check direct geometry properties and custom-property-backed geometry against the same cascade outcome.
4. Document the exact boundary where unsupported UA/user origins and animation-origin rollback prevent full CSS-wide keyword conformance.
5. Keep tests grouped in engine_viewport_test.go.

Acceptance: the candidate list is re-evaluated after each rollback, and the remaining declarations are resolved using the ordinary cascade ordering without stale specificity or layer-rank state.
### L697 progress — stylesheet rollback and CSS-wide keyword integration (2026-12-17)

- Added TestGeometryStylesheetRevertLayerAcrossImportanceLevels. It exercises a winning important revert-layer in the first layer, then verifies that the entire winning layer is removed—including its normal declaration—and the next important layer supplies the value. The same matrix is applied to custom properties consumed by var().
- Added TestGeometryStylesheetRevertAndCustomPropertyInheritance. It checks that stylesheet-origin revert does not leak an SVG presentation attribute back into the computed geometry value, while a reverted custom property inherits the ancestor's computed custom-property value.
- Audited stylesheetPropertyExcludingLayers: each rollback iteration excludes the complete layer identity and recomputes the winning candidate from the remaining rules, including importance, layer rank, specificity, and source order. cssCustomPropertyValue performs equivalent whole-layer candidate removal for custom properties.
- This renderer models author-origin stylesheet rules and element-attached styles, not UA/user origins, animation origin, or transition origin. Consequently revert cannot reproduce a real user/UA-origin value; for direct geometry properties it resolves to the property initial behavior, while inherited custom properties fall back to the ancestor's computed value. This limitation is explicit and is not counted as complete cross-origin CSS conformance.
- Tests remain grouped in engine_viewport_test.go. No new test file was added. Go tests, full suite, vet, and independent browser comparison remain **not executed**.
- Specification: CSS Cascading and Inheritance Level 5 §§7.3.4–7.3.5: https://www.w3.org/TR/css-cascade-5/#revert-layer

## Next phase — L698: SVG presentation attributes and author cascade integration

1. Verify the presentation-attribute origin ordering against author stylesheet rules and element-attached style declarations for normal and important declarations.
2. Verify revert-layer in unlayered author rules reveals the presentation-hint value where the SVG host-language mapping requires it, while revert removes the author-origin presentation hint as well.
3. Verify custom properties are not sourced from SVG presentation attributes and remain inherited custom properties.
4. Check duplicate presentation attributes, CSS property name normalization, and geometry aliases against the same computed-value path.
5. Keep tests grouped in engine_viewport_test.go and document unsupported UA/user/animation origins without overstating conformance.

Acceptance: SVG presentation attributes enter the modeled cascade at their specified author-presentational-hint position; style attributes and stylesheet declarations override them according to origin/importance/layer ordering, and rollback keywords reveal only the origins/layers they are specified to reveal.

### L698 progress — SVG presentation-attribute cascade and rollback (2026-12-17)

- Added grouped regressions to the existing `engine_viewport_test.go`: normal and important author stylesheet declarations override SVG geometry presentation attributes; normal and important style-attribute declarations retain their element-attached precedence; unlayered and layered `revert-layer` expose the presentation hint after the winning author layer is removed; `revert` removes the author hint; CSS property names in style declarations are normalized case-insensitively.
- Added a regression proving an XML attribute whose spelling resembles a CSS custom property (for example `--geometry-x`) is not a custom-property declaration source; `var()` therefore uses its declared fallback.
- The existing cascade path already represents presentation attributes as the low-priority fallback beneath stylesheet and style-attribute declarations. This phase adds source-level regression evidence around the previously under-tested SVG-facing boundary; no production behavior change was necessary for these cases.
- No new test file was created. Tests, full suite, vet, and independent browser comparison remain **not executed**. This is not runtime or full SVG conformance acceptance.
- Normative basis: SVG 2 §6.6, Presentation attributes. They have zero specificity and precede other author-level stylesheets; non-presentation XML attributes must not affect the cascade. See https://www.w3.org/TR/SVG2/styling.html#PresentationAttributes.

## Next phase — L699: presentation-attribute applicability and geometry-property element mapping

1. Audit XML-attribute-to-CSS-property mapping against the SVG 2 §6.6 table: only actual presentation attributes may enter the CSS cascade; arbitrary XML attributes with matching names must not be treated as CSS properties.
2. Enforce the geometry presentation-attribute element matrix: `cx`/`cy` only on `circle`/`ellipse`; `r` only on `circle`; `x`/`y`/`width`/`height` only on `foreignObject`, `image`, `rect`, `svg`, `symbol`, and `use`.
3. Verify namespace gating: presentation attributes apply only to elements in the SVG namespace; similarly named attributes in foreign namespaces remain ordinary XML attributes.
4. Keep CSS declarations for geometry properties distinct from presentation attributes: stylesheet/style declarations must still be parsed through the CSS cascade even when an element's same-named XML attribute is not a presentation attribute.
5. Consolidate regressions in `engine_viewport_test.go`; test positive and negative element/namespace cases, including radial-gradient `r` and non-geometry elements with `x`. Do not add a new test file.
6. Run focused tests, `go test ./...`, and `go vet ./...` when Go execution is available; compare representative computed geometry with an independent SVG renderer.

Acceptance: only the SVG 2-defined presentation attributes on eligible SVG-namespace elements contribute XML attribute values to the cascade; CSS declarations remain independently applicable, and unsupported/foreign attributes are not silently reclassified as presentation hints.


### L699 progress — geometry presentation-attribute element and namespace mapping (2026-12-17)

- Implemented `svgGeometryPresentationAttributeApplies` in the existing `engine.go` cascade path. XML geometry attributes now enter the CSS presentation-hint fallback only when the node is in the SVG namespace and its element is eligible under SVG 2 §6.6.
- Enforced the geometry attribute matrix: `cx`/`cy` on circle/ellipse; `r` on circle; `x`/`y`/`width`/`height` on foreignObject/image/rect/svg/symbol/use. Same-named attributes on other SVG elements and foreign-namespace elements no longer become geometry presentation attributes.
- Kept stylesheet and style-attribute declarations independent of XML-attribute eligibility: they continue through the CSS cascade even when the same-named XML attribute is ineligible.
- Added a consolidated element/namespace matrix to `engine_viewport_test.go`, including group `x`, radialGradient `r`, circle/ellipse radii and centers, rect dimensions, and a foreign-namespace rect. No new test file was added.
- Tests, full suite, vet, and independent renderer comparison remain **not executed**. This is implementation and source-level regression coverage only.
- Normative basis: SVG 2 §6.6, Presentation attributes: https://www.w3.org/TR/SVG2/styling.html#PresentationAttributes.

## Next phase — L700: general presentation-attribute whitelist and invalid-value semantics

1. Audit the renderer's non-geometry style-property reads against the SVG 2 §6.6 presentation-attribute table; avoid treating every same-named XML attribute as a CSS declaration.
2. Add an explicit, maintainable mapping for implemented presentation properties and preserve element-specific restrictions where the specification lists them.
3. Verify XML attributes in foreign namespaces and attributes on non-SVG namespace elements cannot inject presentation styles, while CSS rules and style attributes remain applicable.
4. Verify presentation attributes are parsed as CSS property values rather than declaration lists: `!important` must invalidate the attribute value instead of elevating its priority.
5. Cover duplicate XML attributes / malformed XML handling and case-sensitive XML attribute names without conflating them with CSS property-name normalization.
6. Keep the cascade regressions in `engine_viewport_test.go`; run focused tests, full Go tests, vet, and independent-renderer comparisons when execution is available.

Acceptance: only specification-defined presentation attributes enter the author cascade, with the correct namespace, element applicability, value parsing, and zero-specificity/low-priority semantics. Unsupported properties remain explicitly unsupported rather than being inferred from attribute-name coincidence.


### L700 progress — SVG 2 presentation-attribute whitelist and value semantics (2026-12-17)

- Added `svgPresentationAttributeApplies` in `engine.go`, based on the current SVG 2 §6.6 table. General presentation attributes are accepted only on SVG-namespace elements; geometry mappings are restricted to their listed elements (`cx`/`cy`, `x`/`y`/`width`/`height`, `r`, `rx`/`ry`, and `d`). `fill` is excluded from animation elements.
- Implemented the SVG transform attribute spelling map: ordinary `transform`, `patternTransform` on pattern, and `gradientTransform` on linearGradient/radialGradient all feed the CSS `transform` property. Updated `nodeTransform` to resolve through the shared style/cascade path, including stylesheet and inline declarations.
- XML attribute names remain case-sensitive; CSS property names continue to be normalized independently. The renderer's `preserveAspectRatio` and SVG 1.1 `enable-background` compatibility reads are kept as explicit non-SVG-2-whitelist paths rather than being silently included in the presentation-attribute set.
- Presentation attributes are parsed as values, not declaration lists: a trailing `!important` invalidates the XML attribute value instead of promoting it. Author stylesheet declarations remain higher priority and are still considered normally.
- Added grouped regressions in `engine_viewport_test.go` for non-whitelisted `font-kerning` XML attributes, stylesheet declarations for the same property, case-sensitive XML attribute names, path/rect/ellipse geometry attribute mappings, animation `fill`, transform aliases, CSS transform consumption, and invalid `!important` attribute values. No new test file was added.
- Runtime tests, full suite, vet, and independent renderer comparison remain **not executed**. This phase is source-implemented but not runtime-verified.
- Normative basis: SVG 2 §6.6, https://www.w3.org/TR/2026/CR-SVG2-20261006/styling.html#PresentationAttributes and SVG 2 §4.2 attribute syntax.

## Next phase — L701: presentation-attribute parsing and cascade edge cases

1. Audit the full SVG 2 table against the whitelist and all property consumers; explicitly identify unimplemented table entries rather than implying that whitelist membership equals rendered support.
2. Verify presentation attributes are inserted at the specified author cascade position (after all author-level style sheets and before element-attached style declarations), including importance, layers, and `revert-layer`.
3. Test attribute-name conflicts and namespace-qualified attributes, including XML namespace attributes and foreign namespace attributes with CSS-property-like local names.
4. Verify CSS-wide keywords and invalid values on presentation attributes produce the property's initial behavior without incorrectly falling back to the raw XML value.
5. Verify `patternTransform` and `gradientTransform` interact correctly with CSS `transform` declarations and transforms on their respective element types.
6. Keep tests grouped in `engine_viewport_test.go`; run focused tests, full suite, vet, and independent-renderer comparisons when execution is available.

Acceptance: the SVG 2 presentation-attribute mapping is explicit and testable; XML attribute parsing, CSS property resolution, and rendering consumers share one coherent cascade path. Unsupported CSS properties remain documented as unsupported even if their XML names are recognized.


### L701 progress — presentation-attribute mapping edge cases and SVG 2 table correction (2026-12-17)

- Re-audited the complete presentation-attribute table in the 2026 SVG 2 Candidate Recommendation. Corrected the transform host-attribute mapping: ordinary `transform` applies to SVG-namespace elements except `pattern`, `linearGradient`, and `radialGradient`; those three use only `patternTransform` or `gradientTransform`, respectively. The renderer now rejects a same-named ordinary `transform` XML attribute on those special elements and accepts the mapped spelling.
- Removed `mask-type` from the SVG 2 presentation-attribute whitelist. It is a CSS property in some SVG processing contexts, but it is not listed as an SVG 2 presentation attribute in the current §6.6 table. CSS declarations remain independent and are not blocked by the XML-attribute whitelist.
- Confirmed the XML parser preserves namespaced non-XLink attributes under a namespace-qualified key, so a foreign `fill` attribute cannot alias the unqualified SVG `fill` presentation attribute. Added a regression for this boundary.
- Corrected the L700 transform test table: removed contradictory duplicate expectations and now checks the valid aliases, invalid ordinary transform spellings on pattern/gradient, normal transform on another SVG element, and CSS transform consumer behavior.
- Added regressions in `engine_viewport_test.go` for wrong transform spellings, namespace-qualified `fill`, and non-whitelisted `mask-type`. No new test file was added.
- Runtime tests, full suite, vet, and independent renderer comparison remain **not executed**; source-level changes are not runtime acceptance.
- Normative basis: SVG 2 2026 Candidate Recommendation §6.6, https://www.w3.org/TR/2026/CR-SVG2-20261006/styling.html#PresentationAttributes.

## Next phase — L702: audit CSS property validity and geometry computed/used values

1. Separate presentation-attribute recognition from property-value validation. A whitelisted attribute with an invalid value must not be treated as a valid computed value or revive a raw XML fallback.
2. Audit geometry properties `x`, `y`, `width`, `height`, `cx`, `cy`, `r`, `rx`, `ry`, and `d` against their CSS value grammars, initial values, negative-value rules, and element applicability.
3. Verify `auto` handling for `rx`/`ry` on ellipse and rect, including one-sided auto resolution and clamping to half the relevant dimensions.
4. Verify transform attribute aliasing and CSS transform declarations are resolved consistently without conflating XML attribute spellings.
5. Test namespaced attributes, case-sensitive XML names, and CSS-wide keywords for geometry attributes in the same consolidated test file.
6. Keep all regressions in `engine_viewport_test.go`; run focused tests, full suite, vet, and independent-renderer comparisons when Go execution is available.

Acceptance: the XML presentation-attribute mapping matches the current SVG 2 §6.6 table, and geometry values proceed through a coherent CSS computed/used-value path with invalid values handled according to the relevant property definitions.


### L702 progress — CSS absolute length units in SVG geometry values (2026-12-17)

- Audited the shared geometry length resolver `nestedSVGLengthWithFont`. It previously handled unitless values, percentages, `em`, `rem`, and approximate `ex`, but did not resolve the CSS absolute length family.
- Added CSS absolute unit conversion to the 96dpi CSS reference pixel: `in`, `cm`, `mm`, `Q` (normalized to lowercase `q`), `pt`, `pc`, and `px`. The shared resolver now applies these units to geometry attributes and CSS geometry declarations that use this length path.
- Added a consolidated regression to `engine_viewport_test.go` covering all seven units and their use through SVG geometry attributes and style declarations. No new test file was created.
- Existing ellipse auto/negative-radius and circle negative-radius regressions were reviewed; they already cover the current initial/used-value behavior for these cases, so this increment does not duplicate them.
- Runtime tests, full suite, vet, and independent renderer comparison remain **not executed**. Advanced font-relative units and viewport/container-relative units are not claimed complete by this increment.

## Next phase — L703: CSS length units, invalid geometry values, and property-specific validation

1. Audit the full CSS length grammar used by SVG geometry properties, including font-relative units (`ch`, `cap`, `ic`, `lh`, `rlh`) and viewport-relative units where the renderer has sufficient context.
2. Distinguish invalid-at-computed-value from valid zero/negative used values for each geometry property; do not share one generic fallback rule where the specification differs.
3. Verify `width`/`height` and radius property negative-value handling, and check zero dimensions disable rendering without producing invalid bounds.
4. Verify `d` property's CSS path data syntax and invalid-value behavior independently of XML path parsing.
5. Test `calc()`, `min()`, `max()`, and `clamp()` only where the existing CSS value engine can evaluate them; otherwise document unsupported syntax explicitly.
6. Keep tests grouped in `engine_viewport_test.go`; run focused tests, full suite, vet, and independent browser comparison when execution is available.

Acceptance: geometry values are parsed and resolved according to their property-specific CSS grammar and SVG used-value rules; unsupported unit families or math functions are documented rather than silently treated as unitless values.


### L703 progress — invalid rectangle dimensions and length-unit boundary (2026-12-17)

- Reviewed CSS Values and Units Level 4 relative-length categories. The current resolver has no font metric or line-height context, so `ch`, `cap`, `ic`, `lh`, `rlh` and root metric variants are not approximated as arbitrary fractions of em. They remain explicitly unsupported until the font/style context can resolve them correctly. Likewise, viewport-relative units need both viewport axes and are not forced through the existing single-reference length helper.
- Corrected SVG rectangle handling: a negative used width or height now suppresses only that rectangle instead of returning a fatal render error for the entire SVG document. Added grouped render regressions for negative XML width/height, verifying that valid sibling geometry still paints.
- Extended the absolute-unit regression to cover uppercase `Q`, which is accepted case-insensitively by the shared unit parser.
- CSS negative width/height declarations are intentionally not asserted by the new regression yet: they require property-grammar validation at declaration parsing/cascade time so an invalid CSS declaration can be discarded and a lower-priority valid value can win. Silently treating it as a used negative value would be incorrect.
- Tests remain in `engine_viewport_test.go`; no new test file.
- Runtime tests, full suite, vet, and independent browser comparison remain **not executed**.

## Next phase — L704: property-grammar validation before cascade fallback

1. Add property-aware CSS value validation for SVG geometry properties so invalid declarations are discarded at the correct cascade stage rather than converted to generic zero or a renderer error.
2. Cover negative and malformed `width`/`height`, `r`, `rx`, and `ry` separately for presentation attributes and stylesheet/inline declarations.
3. Verify fallback to lower-priority declarations when a CSS declaration is invalid, and distinguish invalid-at-computed-value after `var()` substitution from parse-time invalid declarations.
4. Implement font-relative units only with real computed font metrics/line-height; do not use generic em fractions as a substitute for `ch`, `cap`, `ic`, `lh`, or root variants.
5. Introduce viewport-relative units only through a resolver that receives both viewport dimensions and the correct containing viewport; keep percentages axis-specific.
6. Add CSS math functions only if the value parser can preserve dimensional typing and range validation.
7. Keep regressions consolidated in `engine_viewport_test.go`; execute focused/full tests and browser comparisons when a Go runtime is available.

Acceptance: invalid geometry declarations follow CSS parse/computed-value semantics and do not suppress valid fallback declarations; invalid XML geometry suppresses only the affected element, and unsupported contextual units are never misinterpreted as unitless numbers.


### L704 progress — geometry declaration grammar and SVG negative-value semantics (2026-12-17)

- Added a property-aware basic `<length-percentage>` token validator for geometry properties `x`, `y`, `width`, `height`, `r`, `rx`, and `ry`. It rejects malformed values and non-zero unitless CSS lengths before stylesheet and inline declarations enter cascade selection. A valid earlier declaration in the same declaration block is retained when a later declaration is invalid.
- Kept SVG presentation-attribute parsing distinct from CSS declaration parsing: presentation attributes may use unitless numbers as SVG 2 specifies, while CSS declarations accept unitless zero only. Invalid presentation-attribute values retain the property's initial-value slot at presentation-hint origin, allowing valid author CSS to override it.
- Corrected the negative-value rule after checking the 2026 SVG 2 Candidate Recommendation §7: negative `cx`/`cy`/`x`/`y` are allowed; negative `r`, `rx`, `ry`, `width`, and `height` are not parse-time-discarded CSS declarations. They compute as their property-specific initial values (0 for `r`; `auto` for `rx`, `ry`, `width`, and `height`). Therefore negative CSS declarations remain cascade winners; they must not expose lower-priority declarations. The initial-value/used-value handling is already covered for circle radii, ellipse/rect radii, and rect dimensions in their current geometry consumers.
- Added consolidated tests for malformed and unitless CSS declarations, invalid declarations in the same rule and inline style, negative CSS geometry values retaining cascade priority, negative `x`, and unitless presentation attributes. Added a render regression proving a negative CSS rect width does not abort sibling rendering.
- Tests remain in `engine_viewport_test.go`; no new test file.
- Go tests, full suite, vet, and independent browser comparison remain **not executed**.
- Normative references: SVG 2 2026 Candidate Recommendation §7 Geometry Properties and CSS Values & Units Level 4.

## Next phase — L705: complete initial/used values for all geometry hosts

1. Apply the negative `width`/`height` initial value `auto` correctly to each applicable host: outer/nested `svg`, `image`, `foreignObject`, `use`, `symbol`, and `rect`. The used value of `auto` differs by host (viewport fill, intrinsic image size, or zero).
2. Ensure negative `rx`/`ry` resolve as `auto` independently and symmetrically, including when the other radius is negative or `auto`, for both `rect` and `ellipse`.
3. Audit `r` initial zero, zero-radius non-rendering, and negative CSS/presentation values.
4. Validate geometry-property applicability per element without blocking CSS declarations on valid host elements.
5. Audit `d` as a CSS path-data property, including `none`, `path()`, and invalid path syntax; do not conflate it with XML path-data tokenization.
6. Resolve font-relative and viewport-relative units only with actual computed font and viewport context; keep unsupported math functions explicit.
7. Keep regressions in `engine_viewport_test.go`; run focused/full tests, vet, and browser comparison when execution is available.

Acceptance: malformed CSS declarations are discarded before cascade; syntactically valid but property-invalid negative geometry values compute to the specified initial value and do not reveal lower-priority declarations; every host element uses its own correct `auto` used-value rule.


- Follow-up grammar refinement: the geometry declaration validator now recognizes the full CSS font-relative, small/large/dynamic viewport-relative, and container-query length-unit families as length tokens. This is grammar recognition only; actual resolution still requires the correct font/viewport/container context and is not claimed complete in L704.


### L705 progress — negative geometry values resolve through host-specific auto sizing (2026-12-17)

- Fixed nested SVG viewport sizing so negative `width`/`height` resolve to `auto`, then to 100% of the containing viewport. This keeps a negative nested viewport dimension from incorrectly making the viewport disappear.
- Fixed rectangle geometry-bounds calculation: negative dimensions now resolve to the rect's `auto` used value of zero and produce empty bounds rather than a fatal geometry error. Updated both viewport-aware and legacy bounds paths.
- Fixed image element sizing: negative width/height now behave as `auto`; image intrinsic dimensions/aspect ratio determine the missing axis or both axes. Intrinsic decoding is requested for negative-auto dimensions, and negative sizing hints are normalized before embedded-SVG decode.
- Fixed the drawing path for `image` to use the same negative-to-auto sizing logic as the bounds path.
- Added grouped regressions in `engine_viewport_test.go` for image intrinsic sizing with negative dimensions, nested SVG viewport fallback, empty rect bounds, and symmetric negative/auto `rx`/`ry` radius resolution. Existing test files only.
- Go tests, vet, and independent browser comparison remain **not executed**.

## Next phase — L706: geometry property applicability and viewport host audit

1. Audit width/height CSS-property applicability separately from XML presentation attributes on outermost/nested `svg`, `symbol`, `use`, `image`, `foreignObject`, and `rect`; CSS declarations must be ignored on hosts where SVG 2 says they are not CSS geometry properties.
2. Verify symbol instantiation sizing: symbol width/height defaults, use-level override precedence, viewBox mapping, and negative dimension behavior.
3. Verify nested SVG width/height attributes versus CSS declarations and distinguish root viewport sizing from nested viewport sizing.
4. Ensure image intrinsic sizing handles raster and embedded SVG with absent intrinsic dimensions/aspect ratio, one auto axis, both auto axes, and negative-to-auto dimensions without accidental decode errors.
5. Verify foreignObject dimensions and clipping/overflow behavior; the HTML subtree itself remains a separate support boundary.
6. Add property applicability tests for `cx/cy/r/rx/ry/x/y/width/height` only on their defined host elements; avoid globally treating every presentation attribute name as an applicable geometry property.
7. Keep tests grouped in `engine_viewport_test.go` where practical; execute focused/full Go tests, vet, and browser comparisons when available.

Acceptance: CSS geometry properties only affect specified host elements; XML attributes retain the host-specific SVG attribute behavior; nested viewport, symbol/use instance, image, and rect sizing agree with SVG 2 initial and used-value rules.


### L706 progress — CSS geometry sizing host applicability (2026-12-17)

- Nested `svg` width/height sizing now reads XML attributes rather than CSS declarations; the outermost `svg` continues to accept CSS width/height. Nested SVG `x`/`y` continue to resolve through the CSS geometry-property path.
- `use` x/y placement and width/height viewport overrides now read XML attributes only, preventing unsupported CSS declarations from moving or resizing use instances.
- Symbol instances inherit this distinction through their SVG viewport clone: symbol XML width/height and use XML overrides feed viewport sizing, while stylesheet sizing declarations are not accidentally treated as geometry-property winners.
- Added grouped host-applicability tests in `engine_viewport_test.go` for nested SVG XML sizing versus CSS x, outermost SVG CSS sizing, and use XML geometry attributes versus inline CSS declarations.
- Go tests, vet, and independent browser comparison remain **not executed**.

## Next phase — L707: geometry property host matrix and symbol/use conformance

1. Build an explicit property-to-element applicability matrix from SVG 2 for `cx/cy/r/rx/ry/x/y/width/height`, covering presentation attributes separately from CSS properties.
2. Audit stylesheet and inline CSS declaration acceptance on non-applicable elements; do not let generic geometry property parsing imply applicability.
3. Verify symbol width/height XML defaults, use overrides, viewBox scaling, and nested symbol references across rendering and geometry-bounds code.
4. Verify `use` x/y unit and percentage resolution consistently across painting, clipping, and bounds.
5. Audit `foreignObject` width/height sizing and overflow clipping independently of HTML subtree support.
6. Add render and bounds parity tests in `engine_viewport_test.go` where appropriate; execute focused/full Go tests and browser comparisons when available.

Acceptance: geometry properties affect only their SVG 2 host elements; XML geometry attributes continue to work on non-CSS hosts; use/symbol instance placement and viewport sizing agree between paint and bounds calculations.


### L707 progress — complete SVG 2 geometry-property host matrix

- Checked the 2026-10-06 SVG 2 Candidate Recommendation, Chapter 7, against the implementation's XML presentation-attribute mapping. The specification limits cx/cy to circle and ellipse; r to circle; rx/ry to rect and ellipse; x/y to svg, rect, image, and foreignObject; and CSS width/height to rect, image, foreignObject, and the outermost svg.
- Corrected the host mapping so use and symbol x/y/width/height remain XML layout attributes rather than geometry presentation attributes; nested svg width/height likewise remain XML-only, while nested svg x/y remain geometry properties.
- Added a consolidated table-driven matrix and XML-only regression checks to the existing engine_viewport_test.go. No new test file was created.
- This slice corrects presentation-attribute applicability and records the normative distinction; it does not claim full CSS cascade/rendering conformance for every geometry property.
- Go tests, full suite, vet, and independent browser comparison remain **not executed**.

## Next phase — L708: geometry CSS applicability and paint/bounds parity

1. Trace each geometry property's CSS computed-value path independently from XML presentation-attribute mapping; verify unsupported host declarations are ignored without disturbing valid declarations on applicable hosts.
2. Verify rx/ry CSS auto and negative-value resolution for both rect and ellipse, including percentage and viewport-relative values.
3. Compare paint geometry and nodeGeometryBoundsWithViewport for CSS-driven cx/cy/r/rx/ry/x/y/width/height, including nested viewports and transforms.
4. Audit width/height constraints (min-width, max-width, min-height, max-height) on the supported SVG hosts and keep unsupported CSS layout behavior explicit.
5. Add compact render/bounds regressions to engine_viewport_test.go; keep symbol/use XML viewport tests in use_test.go.
6. Execute focused/full Go tests, vet, and independent browser comparisons when an executable environment is available; record evidence states separately.

Acceptance: CSS geometry properties affect only the SVG 2-defined hosts; presentation attributes and XML-only viewport attributes retain their distinct host rules; painted pixels and analytical bounds agree for the covered geometry cases.


### L708 progress — CSS geometry property host applicability

- Added an explicit CSS geometry-property host predicate separate from XML presentation-attribute eligibility. CSS geometry consumers now ignore cx/cy outside circle/ellipse, r outside circle, rx/ry outside rect/ellipse, x/y outside svg/rect/image/foreignObject, and width/height outside rect/image/foreignObject/the outermost svg.
- Kept the CSS gate at the shared geometry-property resolution boundary so paint and analytical bounds use the same computed geometry values. XML-only viewport dimensions on nested svg, use, and symbol continue through their dedicated XML layout paths.
- Added a consolidated CSS host matrix plus regressions proving unsupported inline declarations do not affect geometry while supported circle declarations remain active. Tests stay in engine_viewport_test.go.
- This slice addresses host applicability only. CSS cascade parsing is intentionally still shared; the renderer's geometry consumers enforce whether a winning declaration can produce geometry on a given element.
- Go tests, full suite, vet, and independent browser comparison remain **not executed**.

## Next phase — L709: CSS geometry computed values and render/bounds parity

1. Add stylesheet-level as well as inline-style host applicability regressions, including invalid declarations mixed with valid declarations and CSS-wide keywords.
2. Audit CSS rx/ry auto and negative values on both rect and ellipse, including percentages and viewport-relative lengths.
3. Compare rendering and analytical bounds for CSS-driven geometry on each supported host; cover transforms and nested SVG viewports.
4. Verify min-width/max-width/min-height/max-height constraints only where the SVG 2 sizing model applies; do not emulate HTML layout on unsupported SVG elements.
5. Audit computed-value resolution for font-relative and viewport-relative units, documenting any units whose context is not yet modeled.
6. Keep related regressions grouped in engine_viewport_test.go and run focused/full Go tests and vet when execution is available.

Acceptance: unsupported CSS geometry declarations never affect geometry; applicable CSS declarations resolve identically for paint and bounds; XML-only attributes remain unaffected by CSS host filtering.


### L709 progress — stylesheet geometry cascade and XML/CSS host distinction

- Added stylesheet-driven geometry regressions for rect and ellipse, including percentage radii, negative CSS radius fallback to auto, and an unsupported CSS geometry declaration on rect. The tests exercise computed geometry resolution and rendered pixels; related cases remain in engine_viewport_test.go.
- Corrected an over-restriction introduced in L707: SVG 2 §6.6's XML presentation-attribute mapping for x/y/width/height also includes symbol and use, and nested svg dimensions. This mapping is distinct from the CSS geometry-property applicability matrix. Restored those XML attribute hosts while retaining the CSS gate that ignores width/height on nested svg, symbol, and use and ignores x/y on symbol/use.
- Updated the consolidated host-matrix regression to assert both sides independently: XML presentation attributes are recognized on symbol/use, but corresponding CSS geometry properties are not accepted there.
- Normative reference: SVG 2 §6.6 presentation attributes and Chapter 7 geometry properties; see the SVG 2 single-page specification and the per-property applies-to definitions.
- Go tests, full suite, vet, and browser comparison remain **not executed**.

## Next phase — L710: CSS sizing constraints and computed geometry parity

1. Audit min-width/max-width/min-height/max-height for outermost svg, rect, image, and foreignObject; verify constraints do not leak onto nested svg, use, or symbol.
2. Trace percentage and font-relative geometry values through computed-value and used-value stages, especially nested viewports and inherited font-size context.
3. Add bounds-versus-render tests for stylesheet-driven cx/cy/r/rx/ry/x/y/width/height on each supported host.
4. Verify negative x/y remain valid translations while negative r resolves to zero and negative rx/ry resolve as auto; distinguish CSS declarations from invalid XML presentation attributes.
5. Check CSS-wide keywords and custom-property substitution for invalid-at-computed-value behavior on geometry properties.
6. Keep tests consolidated in engine_viewport_test.go and use_test.go; run focused/full Go tests and vet when executable validation is available.

Acceptance: the XML presentation-attribute host table matches SVG 2 §6.6; CSS geometry host restrictions match Chapter 7; stylesheet values, used geometry, rendered pixels, and analytical bounds agree for covered cases.


### L710 progress — stylesheet geometry bounds/paint parity

- Added a consolidated regression in engine_viewport_test.go that exercises stylesheet-driven rect x/y/width/height, ellipse cx/cy/rx/ry, and circle cx/cy/r through both analytical geometry bounds and raster output.
- Percentage checks use the correct property-specific reference basis: x/width use viewport width, y/height use viewport height, ellipse radii use their corresponding viewport axes, and circle r uses the normalized viewport diagonal. The circle expectation is calculated from the same SVG normalized-diagonal definition rather than assuming a horizontal or vertical percentage basis.
- This is a focused parity slice, not a claim that all transforms, nested viewports, font-relative units, or sizing constraints have been completed.
- The current engine geometry resolver has no explicit min-width/max-width/min-height/max-height stage. L711 will first pin down which SVG 2 sizing hosts and computed/used-value algorithms require these constraints before implementing them; do not apply generic HTML layout behavior to SVG shapes.
- Go tests, full suite, vet, and independent browser comparison remain **not executed**.

## Next phase — L711: SVG sizing constraints and coordinate-context audit

1. Verify the normative applicability and used-value behavior of min-width/max-width/min-height/max-height for outermost svg, nested svg, rect, image, and foreignObject; implement only where SVG 2 and the relevant CSS sizing model require it.
2. Audit percentage basis and font-relative units for every geometry property, including circle r's normalized diagonal and nested viewport/font inheritance.
3. Extend bounds-versus-paint parity coverage to transformed elements and nested SVG viewports, including negative x/y and zero/auto dimensions.
4. Check stylesheet CSS-wide keywords and custom-property substitution on geometry properties against invalid-at-computed-value semantics.
5. Keep related tests grouped in engine_viewport_test.go and use_test.go; record executable test and independent-renderer evidence separately from implementation status.

Acceptance: percentage reference bases match SVG 2 for each property; stylesheet computed values produce consistent bounds and painted geometry; sizing constraints are implemented only on normatively applicable hosts.


### L711 progress — min/max sizing constraints for rect and image

- Added a shared used-size constraint resolver for CSS min-width/max-width and min-height/max-height. It resolves length/percentage values against the corresponding containing SVG viewport axis, substitutes custom properties, honors explicit inherited constraints, ignores invalid/negative constraints, applies max first and min second (so min wins when the two conflict), and is gated by the existing CSS width/height host matrix.
- Wired the same resolver into rect raster painting, analytical geometry bounds (including object-bounding-box geometry), and embedded-image sizing in both paint and bounds paths.
- Added grouped tests for rect expansion/clamping and contradictory min/max values, inherited min-width, unsupported CSS hosts (nested svg/use), and embedded-image paint/bounds parity.
- Scope is intentionally partial: outermost svg intrinsic/output sizing and foreignObject layout still require separate integration; nested svg, use, and symbol remain excluded from CSS geometry sizing. No generic HTML layout behavior was added.
- Go tests, full suite, vet, and independent browser comparison remain **not executed**.

## Next phase — L712: complete sizing hosts and nested coordinate contexts

1. Integrate min/max constraints into outermost svg sizing and verify interaction with explicit Render output dimensions, intrinsic sizing, viewBox, and one-dimension inference.
2. Audit foreignObject sizing constraints and its positioning rectangle without pretending unsupported embedded HTML layout is implemented.
3. Extend embedded image tests for one-auto-dimension intrinsic ratio, min/max conflicts, preserveAspectRatio, and bounds parity.
4. Add transformed and nested-viewport tests to ensure percentage constraints use the containing SVG viewport, not the root viewport by accident.
5. Verify invalid values, CSS-wide keywords, custom properties, and percentage constraints against CSS sizing rules; distinguish unsupported syntax from valid values that need a contextual basis.
6. Keep tests consolidated in engine_viewport_test.go, image_element_test.go, and use_test.go; run focused/full Go tests and vet when executable validation is available.

Acceptance: rect and image min/max constraints affect used sizes consistently in painting and bounds; unsupported CSS hosts remain unaffected; outermost svg and foreignObject behavior is explicitly implemented or documented as unsupported rather than silently approximated.


### L712 progress — outermost SVG min/max viewport sizing

- Added root-specific min/max constraint resolution for the outermost SVG element. The used root width/height now pass through max then min constraints, including absolute CSS lengths, percentages relative to the supplied fallback viewport, and custom-property substitution.
- Root intrinsic-size inference applies these constraints after resolving the explicit dimension pair, viewBox ratio, or fallback viewport. A zero root dimension is preserved through used-value constraint resolution, so a positive min-width/min-height can prevent the zero-viewport early-out.
- Added grouped tests in svg2image_test.go for constrained intrinsic ratio/output dimension inference, zero width overridden by min-width, and percentage min/max constraints.
- Scope remains deliberately bounded: when Render has no external containing block, percentage constraints on an omitted output axis cannot be resolved with full host-document CSS sizing semantics. Embedded root SVG viewport sizing with an explicit viewBox and caller-specified raster dimensions remains governed by the caller's output viewport. foreignObject painting/embedded HTML layout is still unsupported; its geometry host applicability is recognized but no HTML layout is claimed.
- Go tests, full suite, vet, and independent browser comparison remain **not executed**.

## Next phase — L713: replaced-image aspect-ratio constraints and foreignObject geometry

1. Audit the CSS default sizing algorithm for image with both dimensions auto, one dimension auto, intrinsic ratio, min/max constraints, and preserveAspectRatio; avoid independently clamping one axis when CSS sizing requires ratio transfer.
2. Add grouped embedded-image tests for auto width/height, intrinsic ratio, min/max conflict, and paint/bounds parity.
3. Implement or explicitly scope foreignObject's SVG positioning rectangle and min/max used dimensions while keeping embedded HTML content layout unsupported.
4. Verify percentage constraints in nested SVG viewports and transformed geometry use the correct containing viewport.
5. Reconcile root SVG percentage min/max resolution with Render's explicit/omitted output dimensions and document the external-containing-block limitation.
6. Keep tests grouped in svg2image_test.go, engine_viewport_test.go, and image_element_test.go; update protocol coverage and roadmap with verified progress only.

Acceptance: outermost SVG min/max sizing affects intrinsic/output dimension inference consistently; image intrinsic aspect ratio is preserved where the CSS default sizing algorithm requires it; foreignObject's SVG geometry is not confused with embedded HTML layout.


### L713 progress — replaced-image intrinsic-ratio min/max transfer

- Extracted min/max constraint resolution into a shared per-axis resolver and normalized max constraints so the effective maximum is never below the corresponding minimum.
- Added the CSS 2.1 replaced-element constraint table for SVG image elements when both width and height are auto. Min/max violations now transfer through the intrinsic aspect ratio, including simultaneous violations and opposing min/max constraints. When either dimension is explicitly sized, the existing independent-axis behavior remains in place.
- Wired the ratio-aware used-size calculation into both image painting and analytical geometry bounds so both paths share the same result before preserveAspectRatio mapping.
- Expanded the existing embedded PNG test helper to create non-square intrinsic images and added grouped integration coverage for min-width, max-width, max-height, opposing constraints, both minimum constraints, bounds, and rendered pixels.
- Specifications: SVG 2 §7.8 https://www.w3.org/TR/SVG2/geometry.html#Sizing；CSS 2.1 §10.4 https://www.w3.org/TR/CSS22/#min-max-widths
- Remaining L713 work: verify one-explicit/one-auto dimension constraints and intrinsic-ratio edge cases; audit embedded SVG intrinsic dimensions; implement or explicitly scope foreignObject's SVG geometry rectangle and min/max; verify nested viewport percentage bases and preserveAspectRatio cases. Go tests, vet, and independent browser comparison remain **not executed**.

Continue L713 with the embedded-SVG intrinsic sizing and broader preserveAspectRatio audit; do not advance the phase number until those acceptance items are addressed.


### L713 progress — explicit-dimension cases, nested percentages, and foreignObject geometry

- Added a regression for an image with one explicit dimension and the other auto, confirming that a min constraint on the auto axis is applied independently under the CSS 2.1 replaced-element rules; the test checks analytical bounds and painted pixels.
- Added a nested SVG viewport regression proving that percentage min-width resolves against the image's current nested viewport, and that ratio transfer is consistent between local bounds and transformed raster output.
- Added foreignObject positioning-rectangle measurement to the geometry bounds paths, including object-bounding-box measurement. Its x/y/width/height and min/max constraints are now measurable using the SVG viewport, while embedded HTML content layout and raster painting remain unsupported (the renderer must not claim otherwise).
- Added grouped tests in image_element_test.go and engine_viewport_test.go. Remaining L713 work: SVG documents embedded as images need intrinsic-dimension/ratio audit; expand preserveAspectRatio coverage beyond default meet and none (including slice/alignment/defer); decide whether foreignObject rendering can be safely exposed as an explicit unsupported-element result or needs a separate HTML layout integration. Nested viewport percentage bases and foreignObject positioning-rectangle bounds are now covered. Go tests, vet, and browser comparison remain **not executed**.

Continue L713 until embedded-SVG intrinsic sizing and preserveAspectRatio constraints are audited; then prepare L714 around the remaining SVG sizing host/viewport gaps.


### L713 audit — SVG 2 preserveAspectRatio grammar regression cleanup (2026-12-17)

- Reconciled stale parser tests with the already-correct SVG 2 parser: the accepted grammar is `<align> <meetOrSlice>?`; the legacy SVG 1.1 `defer` prefix is rejected, including when followed by an otherwise valid alignment and mode.
- Removed the obsolete image-rendering test that expected `defer` to be accepted, and moved those forms into the invalid-input matrix. Kept the parser and image cases in their existing test files; no new test file was added.
- No production change was needed. This is a test/plan consistency correction, not a claim that the full L713 image-sizing phase is complete. Embedded referenced-SVG overflow beyond its intrinsic raster viewport remains open.
- Go tests, `go test ./...`, `go vet ./...`, and independent browser comparison remain not executed.


### L713 progress — embedded SVG document-level preserveAspectRatio isolation (2026-12-17)

- Added a grouped regression in the existing image_element_test.go proving that an SVG document embedded by an image does not apply its own preserveAspectRatio as a second letterboxing stage. The document intrinsic ratio still determines its raster dimensions; the referencing image's preserveAspectRatio remains responsible for fitting that raster into the outer positioning rectangle.
- The regression compares pixel output for document values `none`, `xMidYMid meet`, and `xMaxYMax slice`, and checks the far-side pixel to detect accidental internal letterboxing.
- Root overflow-visible expansion remains open. A correct implementation needs an expanded source raster plus an explicit source-origin/viewport mapping so off-viewport pixels can be sampled without changing the SVG resource's intrinsic width, height, or aspect ratio. A fixed overscan margin is not conformant because visible descendants may extend arbitrarily far and would be silently clipped.
- This is test coverage only; Go tests and browser comparison remain not executed.


### L713 progress — origin-aware embedded image sampling (2026-12-17)

- Updated the SVG image sampling path to translate normalized viewport samples into the source image's actual Bounds().Min coordinate space. This preserves current zero-origin raster behavior while allowing a future expanded embedded-SVG raster to carry negative or positive pixel origins.
- Added a grouped table-driven regression in image_element_test.go for zero, negative, and positive raster origins. Kept the coverage in the existing image-element test file.
- This is an enabling coordinate-mapping change only; it does not yet expand embedded SVG root overflow-visible content. The next implementation step is to compute conservative painted-content bounds, allocate an origin-aware expanded raster under the shared pixel budget, and render with the intrinsic viewport mapped to its original sub-rectangle.
- The geometry-bounds helper does not yet cover every paint contribution (notably text and stroke expansion), so it must not be treated as a complete overflow extent oracle. Go tests and browser comparison remain not executed.


### L713 progress — absolute-coordinate bilinear sampling correction (2026-12-17)

- Corrected the image sampler's coordinate contract: `bilinearImageColor` now accepts absolute source-image coordinates and clamps against `Bounds().Min/Max`, sampling pixels directly in that coordinate space. This makes the previously added origin offset meaningful; the old sampler treated coordinates as bounds-relative and would have applied a non-zero origin twice.
- Added a grouped regression covering negative, zero, and positive image bounds origins, verifying that the actual pixel at each bounds origin is sampled correctly.
- This fixes the coordinate foundation for future expanded rasters, but does not itself compute overflow extents or render root overflow-visible content. Go tests and browser comparison remain unexecuted.


### L713 progress — separate intrinsic viewport from raster paint bounds (2026-12-17)

- Introduced an internal embedded-SVG raster wrapper that keeps the intrinsic viewport rectangle distinct from the full allocated raster bounds. Current embedded SVGs initialize both rectangles identically, so this is behavior-preserving groundwork for future overflow-visible paint expansion.
- Updated image sizing and preserveAspectRatio fitting to use the intrinsic viewport, while deriving the potentially expanded rendering rectangle from the full raster bounds. Sampling remains anchored to the intrinsic viewport origin.
- Added grouped regression coverage in image_element_test.go for distinct negative-origin painted bounds and a positive-origin intrinsic viewport. This does not yet expand root overflow-visible paint; complete paint-bound discovery (including stroke/text/filter effects) and bounded allocation remain open. Runtime tests/browser comparison were not executed.


L713 follow-up — expanded raster mapping (2026-12-17): factored the mapping from a source raster's full pixel bounds to the outer image rendering rectangle. The intrinsic viewport remains aligned with the image positioning rectangle; painted pixels outside it map beyond that rectangle. The draw loop now clips against the full mapped raster extent rather than unconditionally clipping to the intrinsic viewport, while the outer image element's computed overflow still controls clipping to its positioning rectangle. Added a pure geometry regression for negative/positive raster expansion. This is mapping groundwork only; no expanded bounds are yet discovered or allocated, and runtime tests remain unexecuted.


L713 robustness follow-up (2026-12-17): hardened expanded-raster-to-viewport mapping against integer overflow when subtracting extreme rectangle origins. Endpoints are converted to float64 before subtraction, and non-finite positioning dimensions or derived mappings produce an empty mapped extent instead of propagating NaN/Inf into render-loop bounds. Added grouped extreme-origin and non-finite-input regressions in image_element_test.go. This is arithmetic hardening only; raster expansion and painted-content extent discovery remain outstanding.


### L713 progress — conservative painted-bounds eligibility gate (2026-12-17)

- Added an explicit subtree preflight that recognizes only fill-only basic geometry (rect, circle, ellipse, line, polygon, polyline, path) and ordinary g/svg containers.
- The gate rejects stroke (including non-scaling stroke), markers, filters, masks, clip paths, text, image, use, and other nodes whose painted extents are not represented by the current geometry-bounds helper. display:none subtrees are ignored.
- Added a grouped table-driven regression in the existing engine_viewport_test.go.
- This is a conservative eligibility contract only; it does not yet allocate expanded rasters or claim complete paint bounds. Stroke/marker/filter/text extent modeling and transformed overflow rendering remain open. Runtime tests and browser comparison were not executed.


L713 stroke-bound groundwork (2026-12-17): introduced a conservative local-space stroke padding helper. Ordinary strokes use half the stroke width, with miter joins multiplied by the declared miter limit. Non-scaling strokes and marker-bearing elements are explicitly rejected pending viewport/resource-aware bounds. Grouped cases cover ordinary, miter, inherited, absent, and unsupported stroke cases. This helper is not yet connected to expanded-raster allocation; runtime tests remain unexecuted.


L713 stroke-bound follow-up (2026-12-17): added svgExpandFloatBoundsForStroke to apply a validated local-space stroke padding to geometry bounds with finite-arithmetic checks. Grouped tests cover ordinary and zero padding, empty geometry, invalid padding, and overflow. This utility is not yet connected to the embedded-document raster allocation path; full painted-bounds traversal remains open.


### L713 progress — stroke-bound input validation matrix (2026-12-17)

- Extended the existing `TestSVGExpandFloatBoundsForStroke` table in `engine_viewport_test.go`; no new test file was created.
- Added zero-area geometry expansion, inverted-bound rejection, and non-finite endpoint rejection. These cases protect the boundary between geometry collection and future raster allocation.
- The helper remains a local arithmetic primitive. It is not yet connected to embedded-SVG root overflow expansion; transform-aware traversal, non-scaling strokes, markers, and paint effects remain out of scope until modeled conservatively.
- Go tests and browser comparisons have not been executed in this workflow.

### L713 correction — preserve empty geometry during stroke expansion (2026-12-17)

- Fixed an ordering defect in `svgExpandFloatBoundsForStroke`: `floatBounds.finite()` intentionally returns false for an empty (`valid == false`) bounds value, so validating finiteness before checking emptiness rejected empty geometry contrary to the helper contract and existing regression.
- The helper now validates padding first, preserves empty geometry as an empty successful result, then validates finite ordered bounds before performing expansion.
- Corrected the function documentation placement so each helper has its own Go doc comment.
- Existing grouped cases cover empty geometry, zero-area geometry, inverted bounds, non-finite endpoints, invalid padding, and overflow. Tests have not been executed; embedded root overflow rasterization remains open.

### L713 progress — conservative line-cap extent (2026-12-17)

- Extended `svgStrokeBoundsExpansion` to distinguish `butt`/`round` caps from `square` caps. Square caps use `stroke-width / 2 * sqrt(2)` as a conservative orientation-independent axis-aligned padding.
- Validate line-cap and line-join keywords explicitly; unsupported values fail closed rather than being assigned an optimistic half-width bound.
- Added grouped tests for square caps and invalid cap/join values in the existing `engine_viewport_test.go`.
- This still does not connect stroke padding to transform-aware subtree bounds or raster allocation. Non-scaling strokes, markers, and root overflow-visible rendering remain open. Tests/browser comparisons have not been executed.


### L713 progress — affine bounds accumulation safety (2026-12-17)

- `floatBounds.addBoundsChecked` now rejects malformed source rectangles before transforming them.
- The four transformed corners are accumulated into a temporary rectangle and merged into the receiver only after the complete transform succeeds. This prevents a failed fourth-corner transform from leaving the receiver partially enlarged.
- Added grouped regressions for quarter-turn rotation, numeric overflow with receiver-state preservation, and inverted source bounds.
- The helper remains a general geometry utility. End-to-end integration with transformed stroke paint bounds and expanded embedded-SVG raster allocation remains outstanding. Runtime tests/browser comparison were not executed.


### L713 progress — transform-aware ordinary stroke bounds (2026-12-17)

- Added `svgTransformStrokeBounds`: expands local geometry using a validated ordinary-stroke padding, then transforms the padded rectangle through the element affine matrix.
- This ordering keeps stroke width in local user units and conservatively covers rotation, shear, and non-uniform scale.
- Grouped regressions cover quarter-turn rotation, shear, non-uniform scaling, and transform overflow.
- Non-scaling strokes, markers, and effects remain explicitly unsupported by this helper; connecting these bounds to embedded SVG overflow-visible raster allocation remains outstanding. Tests have not been run.


### L713 progress — node-aware ordinary stroke bounds adapter (2026-12-17)

- Added `svgNodeTransformStrokeBounds`, which obtains stroke expansion from the node's computed style, parses its own transform, and returns checked transformed paint bounds.
- Unsupported `vector-effect="non-scaling-stroke"` and marker references return an explicit unsupported-bounds error rather than silently underestimating paint.
- Grouped tests cover a rotated stroked rectangle and fail-closed behavior for markers/non-scaling strokes.
- Important limitation: this adapter is not yet integrated into `nodeGeometryBoundsWithViewport`; recursive inherited styles, nested viewport transforms, and the actual embedded SVG raster allocation still need end-to-end work. Tests have not been run.


### L713 progress — opt-in recursive stroke bounds (2026-12-17)

- Added `svgBoundsOptions` to distinguish geometry-only bounds from optional painted bounds. Existing callers remain geometry-only, preserving clipPath/mask/objectBoundingBox calculations.
- With `includeStroke` enabled, inherited computed styles are propagated through nested groups and ordinary leaf geometry is expanded in its local coordinate system. The existing parent traversal then applies the child's transform, preserving stroke coordinate semantics.
- `<use>` explicitly fails closed in this mode until instance-specific inherited styles and reference transforms can be resolved safely.
- Grouped tests cover inherited stroke on a descendant, stroke expansion before child transform, and unchanged geometry-only default behavior.
- Still outstanding: integrate this mode only at the correct embedded-SVG overflow-visible painted-bounds call site; support use instances, non-scaling stroke, markers, and paint effects; validate actual raster allocation. Tests have not been run.


### L713 progress — ordinary stroke bounds through `<use>` (2026-12-17)

- Opt-in stroke bounds traversal now resolves `<use>` references instead of rejecting every instance.
- The computed `<use>` style becomes the referenced subtree's inherited parent style; descendant ordinary strokes are expanded in their local coordinates before referenced-target transforms and `<use>` x/y placement are applied.
- Grouped tests cover explicit stroke on `<use>` and stroke inherited from an ancestor.
- This does not yet model context-fill/context-stroke paint-server frames, markers, non-scaling stroke, filters, or other effects. The opt-in mode is still not wired to embedded SVG raster allocation. Tests have not been run.


### L713 regression cases — nested use and stroke override (2026-12-17)

Added cases in the existing viewport test module for nested `<use>` references inheriting the outer instance's stroke, target-root transform followed by use placement, and `stroke="none"` overriding inherited stroke. The bounds implementation continues to reject non-scaling stroke and marker extents rather than underestimating them. Tests have not been run.


### L714 plan — nested viewport composition and chained references (2026-12-17)

**Goal:** close the remaining composition gaps in the conservative embedded-SVG overflow-visible painted-bounds path without broadening support for paint effects whose extents are not modeled.

Scope:
- Verify a nested <svg> viewport, its own viewBox mapping, and overflow behavior when the nested viewport is inside a referenced <symbol> instantiated by <use>.
- Verify accumulated x/y placement and target transforms across chained local <use> references, including combinations with symbol viewports.
- Add grouped bounds regressions to the existing engine_viewport_test.go; add no new test file for these related cases.
- Add Render-level pixel checks only where the current renderer path can establish an unambiguous expected clip/paint result.
- Keep filters, masks, clip paths, markers, non-scaling strokes, external references, and cyclic references fail-closed until their painted extents are explicitly modeled.

Acceptance:
- Bounds include nested visible overflow after symbol viewport scaling and use placement.
- Chained <use> offsets and transforms compose in SVG order without losing or double-applying placement.
- Hidden nested viewports continue clipping before outer transforms.
- Unsupported effects continue to decline expansion rather than underestimating painted bounds.
- Run focused Go tests, the full Go suite, and go vet ./... when an execution environment is available; compare representative raster output independently before declaring conformance.

This phase is a targeted composition milestone, not a claim of 100% SVG protocol coverage. Runtime validation is pending.


### L714 implementation progress (2026-12-17)

- Added `TestEmbeddedSVGOverflowViewBoxMapsNestedSVGInsideSymbolUse` to cover nested `<svg>` visible overflow composed inside a `<symbol>` viewBox and an outer `<use>` viewport.
- Added `TestEmbeddedSVGOverflowViewBoxAccumulatesChainedUseInstances` to cover two levels of local `<use>` placement without creating another test file.
- The expected bounds are asserted at the embedded-SVG overflow-viewBox boundary. These are committed regression tests, not yet verified passing: this workflow has no Go execution environment. Focused/full tests, `go vet ./...`, and independent pixel comparison remain pending.


L714 follow-up (2026-12-17): added a third grouped regression for `overflow="hidden"` on a nested SVG, asserting geometry is intersected with the transformed physical viewport. Also reviewed the nested symbol/use expected bound against the ordered nested-viewBox and symbol-viewBox mappings. Runtime execution remains pending.


L714 continuation (2026-12-17): added `TestNestedSVGViewportPercentageDimensionsComposeWithPreserveAspectRatio` to cover percentage-resolved nested viewport width/height and x/y origins combined with `xMaxYMid meet`. The test asserts the resolved 50×20 viewport, scale 2, and composed translation (40,5). It is grouped in `engine_viewport_test.go`; execution remains pending.


L714 continuation (2026-12-17): added `TestNestedSVGViewportPreserveAspectRatioNoneComposesParentTransform`. It checks non-uniform viewBox scaling (`none`), non-zero viewBox minimum, nested x/y placement, and composition with a non-identity parent scale/translation. Expected composed matrix: scale (10,6), translation (-73,-94). Runtime validation remains pending.


L714 continuation (2026-12-17): added `TestNestedSVGSliceOverflowClipsAfterViewBoxMapping`. The fixture uses a wide physical viewport with a square viewBox, `xMaxYMid slice`, and geometry extending beyond the viewport vertically. It asserts that geometry is first mapped through the viewBox and then intersected with the physical viewport. Expected clipped bounds: (4,1)-(8,5). Runtime validation remains pending.


L714 continuation (2026-12-17): added `TestNestedSVGSliceOverflowClippingComposesRotation` and corrected nested SVG overflow-bound clipping to remain in the nested element's local coordinate space. The enclosing traversal applies the element transform once to the completed clipped subtree; pre-transforming only the clip mixed coordinate spaces. The new rotated-slice regression exercises this ordering. Tests have not yet been executed.


L714 continuation (2026-12-17): added regressions for `<use>` referencing an SVG element with percentage width/height, and for `<use width height>` overriding the referenced SVG viewport. Updated `nodeGeometryBoundsForUseInstance` to instantiate referenced `svg` elements through a cloned viewport node, preserving their own x/y and transform while applying valid use width/height overrides; symbol promotion retains its existing x/y removal behavior. Tests have not been executed.


L714 continuation (2026-12-17): `svgUseGeometryAttribute` now resolves `<use>` x/y/width/height through `styleProperty` and CSS custom-property substitution instead of reading raw XML attributes only. Added `TestEmbeddedSVGOverflowViewBoxResolvesUseViewportGeometryThroughCSS`, covering inline CSS percentages on all four geometry properties while the referenced SVG has its own percentage viewport. The expected bounds account for the referenced SVG's default `xMidYMid meet` mapping. Tests have not been executed.


L714 continuation: added `TestEmbeddedSVGOverflowViewBoxComposesReferencedSVGTransformWithUsePosition` to exercise a referenced `<svg>` with its own transform and visible overflow, composed with the referencing `<use>` x/y placement. This specifically guards the instance transform chain and prevents accidental omission or duplication of the referenced root transform. Test execution remains pending.


## L714 continuation — invalid preserveAspectRatio fallback with nested overflow clipping (2026-12-17)

Added a grouped end-to-end regression in `engine_viewport_test.go` for a nested SVG whose `preserveAspectRatio` value is syntactically invalid while `overflow="hidden"`. The test verifies the computed-value fallback to the initial `xMidYMid meet` mapping, then checks that child geometry is clipped in the physical nested viewport after viewBox mapping. It asserts both geometry bounds and representative raster pixels.

This closes a specific interaction gap between the invalid-at-computed-value fallback and nested viewport clipping. It does not complete L714: chained-reference/viewport acceptance still requires local Go execution and independent renderer comparison. `transform-origin` and `transform-box` remain deferred until a shared context-aware transform resolver is implemented for rendering and geometry.


## L714 continuation — unify CSS transform cascade in rendering and geometry (2026-12-17)

- Replaced direct XML `transform` attribute reads in the main render path, nested-viewport clip transform, and root-document transform setup with the shared `nodeTransform` resolver.
- This makes presentation attributes, stylesheet rules, inline declarations, and `!important` precedence follow the same property resolution path already used by geometry bounds.
- Added `TestCSSTransformCascadeMatchesGeometryAndRasterRendering` to the existing `engine_viewport_test.go`, covering stylesheet, inline, important stylesheet, and presentation-attribute precedence with both bounds and raster pixel assertions.
- Runtime tests remain unexecuted; verify focused test and full suite before marking the interaction complete. This does not yet implement `transform-origin` or `transform-box`.


## L714 continuation — CSS transform cascade in legacy geometry and clip/mask resources (2026-12-17)

A follow-up audit found three remaining direct XML `transform` reads that bypassed the shared CSS cascade resolver: the legacy recursive geometry-bounds path, clipPath resource transform, and mask resource transform. Replaced them with `nodeTransform` and finite matrix composition. Added one grouped regression to the existing `engine_viewport_test.go` that checks stylesheet transforms in legacy geometry bounds and a translated clipPath in raster output. Runtime tests are not yet executed; `transform-origin` and `transform-box` still need a reference-box-aware shared transform context before they can be claimed as supported.


## L714 implementation design — reference-box-aware transforms (2026-12-17)

The next transform-origin / transform-box increment is deliberately split before runtime integration because the current nodeTransform(node) API has no viewport, computed-style parent, or pre-transform reference-box context. Calling nodeGeometryBoundsWithViewport from nodeTransform would recurse: geometry traversal itself calls nodeTransform for descendants. Do not add such a call.

Implementation sequence:
1. Introduce a transform context value carrying active SVG viewport dimensions/origin, computed font sizes, and an optional local reference box. Keep context creation outside nodeTransform and pass it down explicitly.
2. Add non-recursive local-geometry bounds helpers for basic graphics elements. For container elements, aggregate child local bounds in a dedicated pre-transform traversal that never calls the context-aware transform resolver recursively; then extend it for use instances and nested SVG viewports.
3. Resolve transform-box into fill-box, stroke-box, or view-box with SVG-specific defaults and explicit unsupported-value handling. Stroke-box must include actual stroke expansion, not an arbitrary padding.
4. Parse transform-origin axis pairs (keywords, lengths, percentages) against the selected reference box; compose translate(origin) * transform * translate(-origin) using checked matrix composition.
5. Thread the same resolved local matrix through raster rendering, geometry bounds, clipPath, mask, use, and nested viewport clipping.
6. Add grouped tests to engine_viewport_test.go for defaults, percentages, keyword order, negative bounds, stroke-box, view-box, nested viewBox, and geometry/raster agreement.

No runtime support is claimed by this design entry. The existing transform-origin property whitelist is recognition only; transform-box remains absent from the supported property set until its semantics are implemented end-to-end.


L714 implementation slice (2026-12-17): added a standalone transform-origin parser for one/two-dimensional keyword, percentage, and length values against an explicitly supplied finite reference box, plus checked pivot-wrapping matrix composition. This is foundational only: callers do not yet supply a shared transform context, and transform-box selection / render integration remain open. Added focused parser and pivot invariance tests in transform_test.go; runtime tests have not been executed.


L714 implementation progress (2026-12-17): added the first explicit `svgTransformContext`, `transform-box` parser/reference-box selector (`fill-box`, `stroke-box`, `view-box`, with CSS `content-box`/`border-box` aliases), and a resolver that consumes precomputed boxes without geometry recursion. `engine.go` now has `nodeLocalGeometryBounds` and `nodeTransformContextForNode`: they compute the current node's fill/stroke bounds while deliberately excluding its own transform, preventing transform-origin self-recursion. `transform-box` is now recognized by the CSS property whitelist. Grouped tests cover box selection, viewBox viewport fallback, property recognition, local fill/stroke bounds, and pivot invariance. These primitives are not yet connected to the main render transform call sites; full CSS cascade + rendering/geometry integration and runtime validation remain open.


## L717 — SVG element transform / viewBox ordering (2026-12-17)

SVG 2 defines `transform` on an `svg` element as an outer transform, conceptually as if the element had a parent with that transform. The viewBox mapping is a second coordinate-system transform for descendants; the transform coordinate system is post-multiplied by the viewBox mapping. The current render path composes the element transform before `nestedSVGViewportMatrix` applies the viewport translation and viewBox mapping. Added `TestSVGElementTransformIsOutsideViewBoxMapping` in the existing `engine_viewport_test.go`, covering both outermost and nested `svg` with a non-zero viewBox origin and non-unit scale. Status: source path and regression fixture added — unverified; local Go execution and browser/WPT comparison remain pending. Normative basis: SVG 2 Coordinate Systems §8.6 (https://www.w3.org/TR/SVG/coords.html).


## L718 — referenced SVG/symbol viewport raster parity (2026-12-17)

Added `TestUseReferencedViewportRasterMappingParity` to the existing `engine_viewport_test.go`. It renders both a `<svg>` and a `<symbol>` target through `<use>`, with a non-zero viewBox origin and a 2:1 instance viewport, and checks actual pixels for `xMidYMid meet`, `none`, and `xMidYMid slice`. This complements existing geometry-bound coverage for referenced SVG transforms, viewport dimension overrides, and alignment. The fixture is authored but not executed; no Go test pass or browser/WPT parity is claimed. Normative basis: SVG 2 Document Structure §5.5 and §5.5.2, including viewport-only width/height overrides and the viewBox mapping rules.

## L719 — clipPath and mixed mask coordinate systems (2026-12-17)

Added two raster-level regression tests to the existing `engine_viewport_test.go`:

- `TestClipPathObjectBoundingBoxTransformRasterMapping` checks `clipPathUnits="objectBoundingBox"` with a local `clipPath transform`, ensuring the object-bounding-box supplemental mapping is applied before the local clipPath transform. The fixture checks both visible and clipped pixels. This ordering is also corroborated by WebKit's fix for transformed object-bounding-box clip paths (WebKit changeset 83bf26; regression fixture `transformed-clip.svg`).
- `TestMaskUserSpaceRegionWithObjectBoundingBoxContent` checks the independent coordinate systems of `maskUnits="userSpaceOnUse"` and `maskContentUnits="objectBoundingBox"`, including the mask region and actual content raster bounds.

These tests extend existing clipPath/mask implementation paths without adding new test files. They are authored and committed but not executed; no Go test pass or browser/WPT parity is claimed. Normative basis: SVG 2 Coordinate Systems §8.11 and the `clipPathUnits`, `maskUnits`, and `maskContentUnits` definitions.

## L720 — inverse mask units and combined clipping (2026-12-17)

Added two raster-level regressions to `engine_viewport_test.go`:

- `TestMaskObjectBoundingBoxRegionWithUserSpaceContent` reverses the mixed-unit pairing from L719: the mask region uses `maskUnits="objectBoundingBox"`, while its content uses `maskContentUnits="userSpaceOnUse"`. It checks the mapped region and transparent pixels outside it.
- `TestClipPathAndMaskCoordinateSystemsIntersect` applies a user-space clipPath and an object-bounding-box mask region to the same target, with user-space mask content. It verifies that the final visible pixels are the intersection of both effects.

The cases exercise the existing mask and clipPath rendering paths without splitting tests into new files. They are committed but not executed; no Go test pass or browser/WPT parity is claimed. Remaining L720 work includes transformed targets, mask transform interactions, and nested clipPath references.

## L721 — transformed mask content and nested clipPath references (2026-12-17)

Next bounded coordinate/composition slice within S1/S4. Extend the existing raster-level regression matrix in `engine_viewport_test.go`; do not create a separate test file for these related cases.

1. Verify that a transform on a `mask` maps mask content without unintentionally moving or widening the mask region.
2. Verify target-transform composition with independently defined mask region/content coordinate systems, including pixels outside the transformed region.
3. Verify nested clipPath references on clip geometry, including the intersection of outer and inner clips and deterministic fail-closed behavior for a cyclic reference.
4. Keep clipPath and mask reference-depth / temporary-surface limits intact; add failure-path coverage only where a concrete regression is identified.

Acceptance remains evidence-gated: render assertions must distinguish visible and transparent pixels, tests must execute locally, and canonical fixtures must be compared with an independent SVG renderer before the slice is marked accepted. The current implementation appears to apply mask transforms to the content mapping and recursively resolve clip paths on clip geometry; treat that as a hypothesis to validate, not as conformance evidence. Do not publish a global coverage percentage while S0's normative denominator is still open.


## L722 — transformed clipPath composition (2026-12-17)

The next bounded conformance slice extends S4 coordinate-system interactions in the existing viewport test suite. Added:

1. `TestObjectBoundingBoxClipPathComposesTargetTranslationAndScale`: verifies objectBoundingBox clip mapping with a translated, non-uniformly scaled target and checks visible/transparent raster samples.
2. `TestNestedClipPathTransformComposesBeforeIntersection`: verifies that the inner clipPath transform participates in nested clip intersection.

Both fixtures are grouped in `engine_viewport_test.go`; no test file was added. Runtime validation and independent renderer comparison remain pending. Follow-up work is to cover mask region/content mappings under affine target transforms, then audit resource-depth and temporary-surface failure cleanup. Do not mark this slice accepted until the focused tests and broader suite execute and representative fixtures are compared against an independent SVG renderer.

## L723 — affine mask-region coverage (2026-12-17)

The next bounded S4 slice adds `TestMaskRegionDoesNotWidenUnderRotatedOrShearedTarget` to `engine_viewport_test.go`. A table-driven fixture covers rotation and skew, validating that transformed mask-region coverage remains quadrilateral and is not widened to its axis-aligned raster bounds.

Do not accept this slice until focused and full Go tests execute and representative outputs are compared with an independent renderer. Next cover objectBoundingBox `maskContentUnits` independently of `maskUnits`, followed by temporary-surface cleanup on mask descendant failures. Preserve the existing test-file grouping.


L723 follow-up: `TestMaskUnitsAndContentUnitsUseIndependentCoordinateSystems` now covers both mixed-unit pairings of mask region and mask content. It remains grouped in `engine_viewport_test.go`. Execution and independent renderer comparison are still required before acceptance.


## L724 — mask temporary-surface failure cleanup (2026-12-17)

Added `TestMaskTemporarySurfacesReleasedWhenDescendantRenderingFails` in `engine_viewport_test.go`. It forces a mask descendant render error and asserts the temporary pixel budget is fully restored, validating the mask path's deferred surface release. Keep this test alongside related mask raster cases. Focused Go execution and full-suite validation remain required before acceptance.

Next: test mask/filter SourceGraphic ordering and nested mask reference stack cleanup on errors.


## L725 — nested mask reference-stack error unwinding (2026-12-17)

Added `TestNestedMaskReferenceStackUnwindsAfterDescendantFailure` alongside the existing mask resource tests. It verifies fail-closed handling of an active self-reference and deferred cleanup of the outer reference and temporary surfaces after a later descendant error.

Next: add a raster-level Filter + Mask ordering case. A useful fixture must distinguish filtering the complete SourceGraphic before mask-region clipping from clipping the source first (for example, a blur/offset whose source lies just outside the mask region but contributes inside it). Focused and full Go execution plus independent renderer comparison remain acceptance requirements.


## L726 — Filter + Mask SourceGraphic ordering (2026-12-17)

Added `TestSVGFilterSourceGraphicOutsideMaskRegionCanContributeInside` to the existing filter test suite. It distinguishes full-SourceGraphic filtering followed by mask-region clipping using an offset source whose original geometry is outside the mask region but whose filtered output lands inside. The filter region is explicitly user-space and covers the destination viewport.

Next: add blur-edge contribution across the mask-region boundary, then verify reference-stack and temporary-surface cleanup when a Filter descendant fails while nested under a Mask. Acceptance still requires focused/full Go tests and independent renderer comparison.


## L727 — GaussianBlur + Mask boundary interaction (2026-12-17)

Added a raster-level blur/mask boundary fixture in `filter_test.go`. The source is adjacent to, but outside, the mask region; a partial blur sample inside the mask distinguishes filtering the full SourceGraphic before applying the final mask. The filter region covers the viewport explicitly.

Next: verify Filter + Mask ordering and coordinate-space behavior against a second SVG implementation, then add a nested Filter failure under Mask to assert both reference stacks and temporary-surface budgets unwind. Focused and full Go tests remain required.


## L728 — Filter + Mask alpha/luminance semantics (2026-12-17)

Added a paired alpha/luminance Mask fixture around an opaque `feFlood` result. The expected alpha ranges distinguish direct mask alpha from linear-light luminance conversion of #808080.

Next: verify the luminance transfer function and color-interpolation interactions against an independent renderer; then extend transformed Mask-region and Filter primitive coordinate-space combinations. Run the focused test before treating this as conformance evidence.


## L729 — Mask luminance channel weighting (2026-12-17)

Added a grouped raster regression in `mask_test.go` for the linear-light Rec. 709 luminance coefficients. Opaque sRGB red, green, and blue samples must yield approximately 21.26%, 71.52%, and 7.22% mask coverage. The test is source-level evidence until executed and compared with an independent SVG renderer.

Next: test transformed mask regions with fractional edge coverage and verify nested Filter/Mask error unwinding, including reference-stack and temporary-surface restoration.


## L730 — CSS-wide initial keyword for Mask type (2026-12-17)

Implemented the `mask-type: initial` resolution to `luminance` and added a grouped regression in `mask_test.go` proving that opaque black mask content remains fully transparent under both the implicit default and explicit initial value.

Next: confirm the property's inheritance behavior and add correct `inherit` / `unset` handling only where required by CSS cascade semantics. Run focused Mask tests and compare with an independent SVG renderer before marking conformance.


## L731 — Mask type inheritance

Implemented computed `mask-type` handling in `styleFor` and applied the computed value when rendering referenced Mask content. The grouped regression covers implicit inheritance from `defs`, explicit `inherit`, `unset`, and `initial`. Since `mask-type` is inherited, `unset` resolves to the inherited value.

Next: validate the same ancestor-style propagation model for other referenced SVG resources and add only missing cases to existing module test files. Run `go test ./...` when execution is available; this change is currently authored / unverified.


## L732 — ClipPath ancestor style inheritance

ClipPath now uses `inheritedSVGStyleForNode` rather than a hand-built resource-root style. A grouped regression in `clip_test.go` verifies that `clip-rule: evenodd` declared on the containing `defs` reaches ClipPath geometry and creates the expected hole.

Next: inspect Marker and Pattern resource roots for equivalent inheritance gaps; retain shared computed-style logic and grouped module tests. Status remains authored / unverified pending Go execution and renderer comparison.


## L733 — Marker and Pattern ancestor-style audit

Confirmed Marker resource content uses the Marker's own ancestor computed style and transfers only context paint across the reference boundary. Confirmed Pattern definitions collect inherited style while traversing the document tree and pass it into Pattern tile content. Added consolidated Render-level regressions for inherited `fill` from `defs` in `marker_test.go` and `pattern_test.go`; no production change was justified by this audit.

Next: check CSS-wide keywords and presentation-attribute versus inline-style cascade on Marker/Pattern root properties, followed by Use shadow-tree inheritance. All new tests remain authored / unverified pending execution and renderer comparison.


## L734 — Pattern transform CSS-wide keywords

Fixed inline CSS `transform: initial` / `unset` on Pattern so these CSS-wide reset values resolve to `none` rather than being parsed as transform-list syntax and disabling the paint server. Invalid/empty inline declarations fall back to the lower-priority `patternTransform` presentation hint. Added grouped render-raster comparisons in `pattern_test.go` for case-insensitive reset keywords and invalid-declaration fallback. `revert` / `revert-layer` are currently approximated as `none`; shared stylesheet and layer cascade integration remains follow-up work. Runtime verification pending.


## L735 — Pattern transform cascade integration

Pattern `transform` now uses the shared CSS property cascade rather than reading only the inline style attribute. Stylesheet declarations and `!important` participate, explicit `inherit` resolves against the parent computed transform, and CSS transform syntax is parsed separately from the SVG `patternTransform` attribute grammar. Tests were consolidated in the existing `pattern_test.go`. CSS-wide reset/rollback handling is implemented within the current renderer's modeled origins/layers; full invalid-declaration recovery across every stylesheet candidate remains incomplete. Runtime verification pending.


## L736 — Mask CSS cascade completion slice (2026-12-17)

The next bounded S4/S5 conformance slice validates the CSS cascade for the inherited `mask-type` property without expanding the test-file inventory.

1. Keep all related cases in `mask_test.go`.
2. Cover direct stylesheet declarations, ancestor inheritance through `defs`, `!important` versus inline normal declarations, and CSS-wide `initial` / `unset` behavior.
3. Use rendered alpha assertions with opaque black mask content to distinguish alpha and luminance modes.
4. If a case exposes a production defect, fix the shared computed-style/cascade path rather than adding Mask-only cascade logic.
5. Acceptance requires focused Mask tests, `go test ./...`, `go vet ./...`, and independent-renderer comparison. Until those run, mark the slice authored / unverified.

After L736, continue the resource-style audit on referenced SVG resources, prioritizing Use shadow-tree inheritance and stylesheet cascade boundaries. Keep SVG 1.1 and SVG 2 requirements separately identified; do not publish a global coverage percentage until the normative denominator is fixed.


## L737 — Use shadow-tree inherited presentation style (2026-12-17)

The next resource-boundary audit targets SVG `use` instance trees. Keep the regression matrix in the existing `use_test.go`.

1. Verify inherited `fill` reaches referenced symbol/graphics content from the `use` instance when supplied by a presentation attribute, inline style, or author stylesheet.
2. Verify stylesheet `!important` precedence against a normal inline declaration on the `use` host.
3. Verify an explicit presentation value on referenced child geometry overrides the inherited host value.
4. Assert actual raster colors at interior pixels and transparent/outside pixels; do not treat successful parsing or computed-style inspection as sufficient.
5. Audit whether the shadow-tree root's style is resolved from the `use` host without accidentally leaking unrelated DOM-ancestor styles from the referenced definition location. Add a regression only if the current behavior can be distinguished with a normative expected result.

If the existing render path already satisfies these cases, retain a test-only change; otherwise repair the shared computed-style propagation rather than adding a Use-specific cascade implementation. Acceptance requires focused Use tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. Status remains planned until implementation evidence is committed.


L737 implementation progress (2026-12-17): added `TestUseShadowTreeInheritsHostFillCascade` in the existing `use_test.go`. The fixture covers host presentation attribute, inline style, author stylesheet, important stylesheet precedence, referenced-child override, and viewport exterior transparency. No production change was made because this increment is intended to establish raster evidence for the current shadow-tree style path first. Status: authored / unverified; focused/full Go execution and independent renderer comparison remain outstanding.


## L738 — Use shadow-tree definition-ancestor style isolation (2026-12-17)

Added a grouped Render-level regression in `use_test.go` to ensure inherited presentation style is sourced from the Use instance tree rather than accidentally leaking from the referenced element's original `defs` ancestors. Cases distinguish definition-ancestor fill, Use-host fill, and actual Use-parent inheritance.

Next: audit selector matching and nested Use instances across the shadow-tree boundary. Keep normative SVG 1.1 and SVG 2 behavior explicitly separated where the specifications differ. Acceptance requires focused Use tests, `go test ./...`, `go vet ./...`, and comparison with an independent SVG implementation. Current status: authored / unverified.


## L739 — Nested Use shadow-tree inheritance

Added grouped raster coverage for nested Use instances in `use_test.go`: outer-host inheritance, inner-host override, and referenced-child override. Keep these cases consolidated with the existing Use protocol tests.

Next L740: investigate stylesheet selector matching across Use instance trees and distinguish selectors that match the source-tree element from selectors that should apply to the generated instance. Build fixtures only for behavior defined by the selected SVG 2/CSS scoping model; record SVG 1.1 differences separately. Acceptance requires focused Use tests, full Go tests, vet, and independent renderer comparison. Status remains authored / unverified.


## L740 — Use shadow-tree custom property inheritance

Added a grouped Render-level matrix in `use_test.go` for `var()` values supplied by the Use host's inline style, author stylesheet, and actual parent inheritance. Keep the matrix in the existing Use test file.

Next L741: audit nested custom-property fallback scope precedence, including inner Use host overrides and cyclic/missing var() fallback behavior. Verify the implementation's host-boundary scoping against the CSS custom-property inheritance model; fix the shared custom-property resolver if a mismatch is found. Acceptance requires focused Use tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. Status remains authored / unverified.


## L741 — Nested Use custom-property scope and fallback

Added a grouped regression in `use_test.go` for nested Use host custom-property scopes, inner-host precedence, missing/cyclic `var()` fallbacks, and definition-ancestor isolation.

Next L742: audit custom-property resolution for invalid-at-computed-value declarations and ensure a failed winning `var()` declaration follows CSS invalidation semantics rather than falling back to a lower-priority presentation attribute. Keep this shared behavior tested in existing property/resource test files. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. Status remains authored / unverified.


## L742 — Invalid-at-computed-value custom property cascade

Added grouped raster regressions in `use_test.go` for invalid winning `var()` declarations. The expected behavior is that the winning declaration remains the cascade winner, then becomes invalid at computed-value time and behaves as `unset`; it must not cause the cascade to reselect a lower-priority presentation attribute or inline declaration. The matrix includes normal and important stylesheet declarations, valid fallback, missing variables, and cyclic variables.

Source inspection indicates the shared `styleProperty` → `styleFor` path already implements this for `fill`; this increment records evidence rather than adding property-specific runtime logic. Status: authored / unverified.

Next L743: audit the same invalid-at-computed-value rule across other inherited paint properties and resource-facing style consumers, starting with `stroke`, `color`, and `stop-color`. Ensure custom-property resolution consistently uses the element's computed custom-property environment, with inherited fallback scope applied only where intended. Keep tests in existing paint/gradient/resource test files. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison.


## L743 — Custom-property computed values across paint properties

Audited `stroke`, `color`, and gradient `stop-color` against invalid-at-computed-value semantics. Found that `styleFor` resolved custom properties for fill/stroke but not for `color`; fixed `engine.go` so `color` declarations also substitute `var()` using the element's custom-property environment, and an unresolved/cyclic winning value behaves as `unset` (inheritance) instead of exposing a lower cascade candidate. Added grouped Render tests in existing `paint_test.go` and `gradient_test.go` for invalid declaration precedence, valid fallbacks, and the distinct inherited versus non-inherited behavior.

Next L744: audit custom-property substitution for `stop-opacity`, marker properties, and other resource-valued properties; verify that CSS-wide keywords are interpreted after substitution, not before, and that malformed or cyclic substitutions cannot accidentally reveal lower cascade candidates. Keep tests consolidated in the existing Gradient, Marker, and Paint test files. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. Current L743 status remains authored / unverified.


## L744 — Resource-valued custom-property resolution

Fixed `computedGradientStopOpacity` to substitute custom properties before interpreting its computed value. Invalid-at-computed-value declarations now behave as `unset` and use the non-inherited initial opacity; valid fallback values are retained. Added render-level regressions in `gradient_test.go`. Audited Marker reference properties: the shared resolver is already used, and added a grouped test in `marker_test.go` for inherited custom properties, fallback, and invalid values.

Next L745: audit `currentColor` and custom-property interactions inside gradient stop color and referenced resource subtrees (Marker/Pattern/Mask), including inherited `color`, stop-local overrides, and invalid winning `color: var()` declarations. Keep test cases in existing module test files. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. L744 remains authored / unverified.


## L745 — Gradient stop-color custom-property computed values

Updated both gradient stop-color computation paths to substitute `var()` before evaluating `currentColor` and CSS-wide keywords. The precision-preserving RGBA path now handles substituted `currentColor`, and invalid winning declarations use stop-color's non-inherited initial opaque black. Added grouped raster comparisons in the existing `gradient_test.go` for direct variable substitution, fallback substitution, and invalid declarations.

Next L746: extend the same computed-value audit to Marker and Pattern resource subtrees. Verify that a resource child resolves `currentColor` against its computed resource/host context, that custom properties inherited from the resource ancestor remain available, and that an invalid local `color: var()` does not leak the host's lower-priority presentation value. Reuse existing `marker_test.go` and `pattern_test.go`; avoid new test files. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and an independent renderer comparison. L745 remains authored / unverified.


## L746 — Marker and Pattern currentColor resource contexts

Added Marker and Pattern render comparisons for `currentColor` inside resource content. The tests cover inherited custom properties used by the resource's own `color` property, invalid winning `color: var()` declarations inheriting from the resource ancestor, and isolation from the referencing host's color. Source inspection indicates the current Marker and Pattern style-context construction already supplies the required resource-tree computed style, so this increment adds regression evidence without redundant runtime changes.

Next L747: audit Mask content `currentColor` and custom-property inheritance, including alpha/luminance mask modes, local `color` overrides, and invalid-at-computed-value behavior. Check whether mask rendering consistently uses the mask resource's own ancestry rather than leaking the masked host's color. Keep tests in existing `mask_test.go`. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. L746 is authored / unverified.


## L747 — Mask currentColor resource context

Added a grouped render test in `mask_test.go` for luminance-mask content using `currentColor`. It covers inherited custom-property resolution for the Mask's own `color`, invalid local var() inheritance, and isolation from the masked host's color. Source inspection shows the Mask resource style is built from its own tree ancestry and supplied to its children; no redundant runtime patch was made.

Next L748: audit CSS-wide keyword handling after custom-property substitution across resource properties (`mask-type`, Marker references, Pattern/Gradient resource properties), especially values produced by `var()` such as `initial`, `inherit`, `unset`, and invalid tokens. Identify consumers that resolve variables but interpret CSS-wide keywords before substitution or treat invalid values inconsistently. Keep focused tests in existing module test files. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison. L747 remains authored / unverified.
L748 — CSS-wide mask-type values after custom-property substitution (2026-12-17)

`styleFor` now resolves `mask-type` custom properties before interpreting the computed value. Substituted `initial` resets to the initial `luminance`; `inherit` and `unset` use the parent computed value; an invalid-at-computed-value declaration or unsupported resulting keyword behaves as `unset` for this inherited property. The resolver receives the existing Use-instance custom-property fallback scopes. Added `TestSVGMaskTypeCSSWideKeywordsAfterCustomPropertySubstitution` to the existing `mask_test.go`, covering `initial`, `inherit`, `unset`, invalid substituted tokens, and a `var()` fallback that produces `initial`.

Status: production change and regression authored; Go execution and independent renderer comparison remain pending. No conformance percentage is increased.

L749 completes the Marker reference portion of this audit; see the L749 entry below. Next L750: audit Pattern transform / patternTransform custom-property substitution, invalid-at-computed-value behavior, and Use-instance fallback scopes in the existing `pattern_test.go`; then audit Gradient gradientTransform and template inheritance in `gradient_test.go`. Acceptance requires focused tests, `go test ./...`, `go vet ./...`, and independent renderer comparison.

## L749 — Marker reference CSS-wide keywords after custom-property substitution (2026-12-17)

Updated computedMarkerProperty to interpret initial, inherit, unset, and revert after custom-property substitution. initial/the currently modeled revert resolve to none; inherit and unset preserve the inherited computed Marker reference; invalid-at-computed-value substitutions also behave as unset for these inherited properties. Existing Use-instance fallback scopes remain part of the variable resolver. Added grouped cases to TestMarkerPropertiesResolveCSSWideKeywordsAfterCustomProperties in the existing marker_test.go.

Corrected the L748 and L749 regression fixtures to generate CSS-wide keywords through var() fallback tokens. CSS custom-property declarations whose value is itself a CSS-wide keyword are not suitable fixtures because those declarations are interpreted as CSS-wide values on the custom property itself.

Status: implementation and regression cases authored; Go execution and independent renderer comparison pending.

L750 completes the Pattern transform custom-property slice; see the L750 entry below. Next L751: audit Gradient gradientTransform custom-property substitution and CSS-wide keyword ordering across href templates in the existing gradient_test.go. Acceptance requires focused tests, go test ./..., go vet ./..., and independent renderer comparison.


## L750 — Pattern transform custom-property computed values (2026-12-17)

Updated patternComputedTransformValue to resolve custom properties using the Pattern's inherited Use fallback scopes before interpreting CSS-wide keywords. Substituted initial and unset compute to none; inherit recursively uses the parent's computed transform; unresolved/cyclic substitutions compute to none because transform is non-inherited. A winning invalid CSS transform no longer falls back to the lower-priority patternTransform presentation hint. Added grouped unit-level cases to the existing pattern_test.go for a valid custom property, initial, unset, inherit, and an invalid winning declaration shadowing a presentation hint.

Status: implementation and regression cases authored; Go execution and independent renderer comparison pending.

L751 completes the Gradient transform CSS computed-value slice; see the L751 entry below. L752 completes gradientUnits / spreadMethod value validation and href-template inheritance; see the L752 entry below. Next L753: audit gradient stop content/style inheritance using SVG 2 paint-server shadow-tree semantics, particularly nested Use and custom-property fallback propagation. Keep tests in existing files.


## L751 — Gradient transform CSS computed values and href templates (2026-12-17)

The SVG 2 styling mapping identifies transform as the CSS property for both linearGradient and radialGradient, represented by the gradientTransform presentation attribute. parseGradientsWithViewportAndFallbackAndIDs previously read only the raw XML attribute and therefore bypassed stylesheet/inline cascade and custom-property substitution.

Added computedGradientTransform and routed gradient transform resolution through styleProperty, the existing custom-property resolver, and the supported CSS transform parser. The href template transform remains the inherited starting value when the referencing gradient has no local transform declaration. A local declaration computes independently: var() is expanded first; initial/unset/the currently modeled revert and invalid-at-computed-value declarations resolve to identity; explicit inherit uses the DOM parent's computed transform. Added grouped coverage to the existing gradient_test.go for the presentation attribute, href template inheritance, a valid variable, initial, unset, inherit, and an invalid winning declaration.

Status: production change and regression authored; Go execution and independent browser comparison pending. CSS transform support remains bounded by the existing parseCSSPatternTransform 2D subset; percentage/reference-box and 3D transform semantics are not claimed.

Next L752: audit Gradient gradientUnits / spreadMethod CSS-vs-XML parsing and href-template inheritance, including invalid values and CSS-wide keywords only where the SVG 2 styling mapping actually defines a CSS property. Then cover gradient stop inherited style and custom-property fallback through nested use contexts. Keep tests in gradient_test.go; do not create one-off test files. Acceptance requires focused tests, go test ./..., go vet ./..., and independent renderer comparison.


## L752 — Gradient resource attribute values and href inheritance (2026-12-17)

SVG 2 defines gradientUnits as userSpaceOnUse or objectBoundingBox (initial objectBoundingBox), and spreadMethod as pad, reflect, or repeat (initial pad). Both are gradient resource attributes, not CSS properties. The href template algorithm copies these attributes when they are not defined locally, including across linear/radial gradient template references.

Added explicit validators for both attributes in gradient.go. A valid local value overrides the template; an absent local attribute retains the copied template value; an explicitly invalid local value resolves to the attribute initial value. Added one grouped test in the existing gradient_test.go covering defaults, template inheritance, valid local overrides, and invalid local values.

Status: implementation and regression authored; Go execution and browser comparison pending. This does not claim CSS cascade or var() support for gradientUnits/spreadMethod: SVG 2 does not define them as presentation attributes.

L753 implements the first Gradient stop template-shadow slice: inherited source stops are recomputed against the derived paint-server host, with bounded custom-property fallback and non-inherited stop-color initial semantics. See the L753 entry below. Dedicated nested Use host-boundary behavior is covered by L754. Next L755: cover external Gradient references inside Use instances, including viewBox-relative userSpaceOnUse percentages and original definition-ancestor style isolation. Keep tests grouped in gradient_test.go and use_test.go.


## L753 — Gradient stop content and style inheritance (2026-12-17)

SVG 2 §14.1.1 specifies that paint-server template child content is represented by a shadow tree hosted by the referencing paint-server element. Reusing the template's already-computed stop colors is therefore incorrect when the derived Gradient supplies different inherited style values.

The implementation now preserves source stop nodes and the source template root in svgGradient. When a Gradient inherits stops through href, it recomputes them using the derived Gradient's computed style. Custom-property lookup first checks declarations inside the cloned source subtree, stops at the source template root, then falls back to the derived Gradient host and any inherited outer Use scopes. stop-color and stop-opacity both use this fallback chain. stop-color is non-inherited: omitted and unset declarations compute to the initial black value; explicit inherit remains distinct.

Added Render coverage in the existing gradient_test.go for a base → middle → derived template chain, host-specific currentColor, nested var() fallback and stop-opacity. Added a regression proving stop-color: unset does not reveal a declaration on the Gradient ancestor.

Status: authored / unverified. The L753 slice does not yet include a dedicated nested Use host-boundary Render fixture. Focused/full Go tests, vet, and independent browser comparison remain acceptance requirements. No global SVG coverage percentage is claimed.


## L754 — Gradient styles in nested Use shadow trees (2026-12-17)

SVG 2 defines Use instances as shadow trees whose elements inherit from the Use host, while paint-server templates use a corresponding shadow tree hosted by the referencing paint server. A Gradient defined inside a referenced subtree therefore needs a computed style context per Use instance; a document-global precomputed Gradient map is insufficient when different instances supply different inherited values.

Added svgStyleForUseInstanceNode and a style-aware Gradient parser path. When rendering a Use instance, the engine now builds an instance-local Gradient overlay from Gradient definitions in that referenced subtree, using the Use host's computed style and existing custom-property fallback scopes. Only external Gradient templates reachable through local href references are included as parser fallbacks, so unrelated document paint servers are not accidentally reparsed or rebound to the current Use host. The overlay is passed only into that instance's recursive render, preventing sibling instances from sharing host-dependent stop colors.

Gradient stop explicit inherit now crosses the template-source boundary to the derived Gradient host for stop-color and stop-opacity. External paint servers remain in their original definition context and do not inherit from the element that references them.

Added grouped Render regressions to use_test.go:
- two instances of one symbol independently resolve currentColor;
- each instance resolves its own custom property;
- nested Use picks the nearest host's color/custom-property scope;
- explicit stop-color/stop-opacity inherit resolves against the derived Gradient host;
- a Gradient defined outside the referenced subtree does not inherit the Use host's color or custom properties.

Status: production changes and regression cases authored / unverified. Focused/full Go tests, vet, and independent browser comparison remain acceptance requirements. This slice does not claim complete SVG 2 Use/paint-server shadow-tree conformance or a global coverage percentage.

Next L755: audit Gradient definitions referenced from nested Use instances when the paint server itself is outside the referenced subtree, including definition-ancestor isolation, duplicate-ID resolution, nested viewport percentages, and per-instance fallback behavior. Keep related cases in gradient_test.go and use_test.go; avoid new test files.


## L755 — External Gradient resources in Use viewports (2026-12-17)

The L754 instance-local Gradient overlay previously reparsed external templates reachable through local Gradient href chains, but did not include an external Gradient referenced directly by a descendant's fill or stroke. Such resources could therefore keep document-level userSpaceOnUse percentage coordinates even when referenced inside a symbol/svg viewport.

Extended gradientTemplateFallbackNodes to collect external Gradient references from computed fill/stroke values as well as href template chains. The style-aware parser includes these referenced external resources in the instance overlay, while their computed style continues to come from their original definition ancestry (they are not reparented to the Use host). This permits per-instance viewport coordinate resolution without leaking Use-host color or custom properties into external definitions.

The Use renderer now derives the percentage-resolution viewport from a referenced symbol/svg viewBox when present, and uses that viewport when rebuilding the instance Gradient overlay. Added a grouped Render regression to use_test.go for an external userSpaceOnUse Gradient referenced by a symbol with a viewBox different from the outer SVG viewport.

Status: implementation and regression authored / unverified. Focused/full Go tests, vet, and independent browser comparison remain required. This slice addresses directly referenced external linear/radial Gradients and viewBox percentage coordinates; nested svg viewport chains, duplicate-ID edge cases and more complex href fallback combinations remain open. No global SVG coverage percentage is claimed.

Next L756: validate stylesheet-cascaded paint-server references inside Use instances, then address nested svg viewport chains and CSS paint fallback tokens. Keep tests grouped in gradient_test.go and use_test.go; do not add one-off files.


## L756 — Stylesheet paint-server references in Use instances (2026-12-17)

Confirmed that the existing styleProperty cascade resolves stylesheet declarations, inline declarations, and presentation hints. The L755 external-resource collector already queried fill and stroke through this cascade, but this behavior lacked a focused regression proving that a stylesheet-only URL reference is included in the Use instance's Gradient overlay.

Added TestUseExternalGradientReferencedByStylesheet to use_test.go. It references an externally defined linearGradient only through a class rule in a style element and checks rendered endpoint colors from the Use instance.

Status: regression authored / unverified. No production code change was needed for stylesheet-only url() references because the existing styleProperty path already exposes the winning cascaded value. Nested svg viewport chains, duplicate-ID edge cases, CSS paint fallback tokens, and multi-instance template chains remain open. No global SVG coverage percentage is claimed.

Next L757: rebuild external Gradient resources for nested SVG viewport contexts, and recognize SVG2 url() paint-server references with valid fallback paints in stylesheet and inline declarations. Keep tests grouped in use_test.go and gradient_test.go.


## L757 — Nested SVG viewport Gradients and SVG2 paint fallbacks (2026-12-17)

The Use-scoped external Gradient collector now recognizes a local url(#id) paint-server reference even when a valid SVG2 fallback paint follows it (for example, url(#id) blue). The collector validates the complete paint value with parseSVGPaintReference while extracting the local fragment, rather than relying on parseGradientReference's URL-only form. This allows stylesheet and inline declarations with paint fallbacks to bring the referenced external Gradient into the instance overlay.

Nested SVG rendering now rebuilds its Gradient scope against the nested SVG's own viewport dimensions. It uses gradientTemplateFallbackNodes and the style-aware parser with the nested SVG's computed style as the parent context, so external paint servers referenced by nested descendants are included without reparenting their definition styles.

Added grouped Render regressions in use_test.go:
- TestUseExternalGradientReferencedWithPaintFallback covers stylesheet and inline url() fallback declarations.
- TestUseExternalGradientPercentagesResolveInNestedSVGViewport covers an external userSpaceOnUse Gradient referenced below a nested svg whose viewport differs from its enclosing symbol viewBox.

Status: implementation and tests authored / unverified. Full Go tests, vet, and browser pixel comparisons remain outstanding. The tests do not establish complete nested viewport behavior for every viewBox/preserveAspectRatio combination, duplicate-ID selection, or complex multi-level href chains. No global SVG coverage percentage is claimed.

Next L758: audit nested SVG viewBox transforms and preserveAspectRatio interactions with external Gradient coordinates; add duplicate-ID and multi-instance Gradient href chain regressions. Keep related cases in use_test.go and gradient_test.go.


## L758 — Nested viewport transforms, duplicate IDs, and shared Gradient templates (2026-12-17)

Added grouped Render regressions to the existing `use_test.go`:
- `TestUseExternalGradientCoordinatesFollowNestedPreserveAspectRatio` checks external `userSpaceOnUse` Gradient coordinates through nested SVG `viewBox` mappings for `meet`, `slice`, and `none`. The expected samples distinguish full-width mapping from slice clipping.
- `TestUseInstancesResolveExternalGradientHrefTemplateChain` verifies that two Use instances can resolve the same external derived → middle → base Gradient template chain and retain the inherited stops.
- `TestUseExternalGradientDiscoveryHonorsFinalDuplicateIDTarget` verifies that a later non-Gradient element with the same ID shadows the earlier Gradient during external resource discovery, allowing the SVG2 fallback paint to be used.

Status: regression cases authored / unverified. No production change was made in this increment because the source audit shows the nested SVG transform is composed into the rendering matrix, Gradient percentages are parsed against the nested viewBox dimensions, href fallback nodes are resolved through the final document ID map, and the paint fallback is retained by the existing SVG paint parser. Go tests, vet, and browser pixel comparisons remain outstanding. Duplicate-ID behavior is deterministic compatibility handling for malformed documents, not a claim that duplicate IDs are valid SVG.

Next L759: run focused Gradient/Use tests when a local Go execution environment is available, fix any failures, then extend nested viewport coverage to transformed Gradient coordinate systems (gradientTransform combined with viewBox/preserveAspectRatio) and multi-level nested SVG viewport chains. Keep related tests in `use_test.go` and `gradient_test.go`; avoid one-off files.


## L795 — Image and foreignObject geometry length parity (2026-12-17)

Audit outcome: the existing `svgGeometryProperty` path already resolves custom properties for SVG2 geometry properties accepted by image and foreignObject. Added grouped regressions in `image_element_test.go` for absolute CSS lengths, image geometry/raster parity, invalid-at-computed-value cyclic variables falling back to auto intrinsic sizing, and foreignObject geometry bounds. No production change was justified by this source audit.

Status: tests and coverage documentation committed; execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

Next L796: perform a property-host matrix audit across rect/circle/ellipse/line/image/foreignObject/nested svg/use. Focus on CSS-wide keywords, invalid custom-property substitution, negative/zero values, percentage reference bases (axis versus normalized diagonal), and consistency between geometry bounds and rendered pixels. Keep tests in existing geometry, image, and Use test files; avoid one-off files.


## L796 — SVG geometry host matrix and percentage reference bases (2026-12-17)

Audit outcome: cross-checked the implementation's CSS geometry-property host applicability against SVG 2 Geometry Properties §7.1–§7.8. Added a complete host-matrix regression, including non-SVG namespace rejection and outermost/nested SVG distinctions. Added image and foreignObject percentage geometry tests to cover width/height axis-specific percentage bases; image bounds and raster output are compared with explicit numeric lengths. No production change was justified by this audit.

Status: tests and coverage documentation committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

Next L797: audit image/foreignObject percentage geometry with CSS custom properties and min/max constraints, plus zero/negative dimension handling and computed auto behavior. Validate with an independent browser SVG renderer and keep regressions in the existing image/viewport test files.


## L797 — Percentage geometry constraints for image and foreignObject (2026-12-17)

Added regression coverage for custom-property percentage substitution across image and foreignObject geometry and min/max sizing. The tests exercise horizontal versus vertical percentage bases, used bounds after constraints, and zero-size foreignObject behavior without content shrink-wrapping. Existing engine code already applies these constraints, so this stage adds focused regressions rather than speculative production changes.

Status: source and coverage record committed; Go test execution and independent browser comparison remain pending. No global SVG coverage percentage is claimed.

Next L798: audit image auto sizing with intrinsic aspect ratio under min/max constraints, including one or both dimensions auto, percentage/custom-property constraints, and contradictory min/max values. Add focused browser-comparison fixtures in existing image/viewport test files.


## L798 — Intrinsic image sizing under min/max constraints (2026-12-17)

Added focused cases for both-auto image sizing with intrinsic aspect ratio, custom-property min/max conflict resolution, and percentage min-height transfer to auto width. Existing implementation paths already expose intrinsic ratio transfer; this stage adds regression checks for the boundary cases rather than speculative production changes.

Status: source and coverage record committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

Next L799: test one explicit image dimension plus one auto dimension under simultaneous constraints on both axes, constraint conflict ordering, nested viewport percentages, and supported CSS-wide/custom-property keywords. Verify geometry bounds and raster output against a browser renderer.


## L799 — One explicit and one auto image dimension (2026-12-17)

Added regressions for independent per-axis min/max application when one image dimension is explicit and the other is auto. Covered min/max conflicts on both axes, CSS-wide `initial`, custom-property substitution, and rendered-pixel checks. The existing sizing implementation already separates this path from the both-auto intrinsic-ratio constraint table, so this stage adds tests without speculative production changes.

Status: source and coverage record committed; Go execution and independent browser comparison remain pending.

Next L800: cover nested viewport percentage constraints for both width-explicit/height-auto and height-explicit/width-auto images, invalid custom-property fallback, and intrinsic SVG versus raster image sizing.


## L800 — Nested viewport percentages and embedded SVG intrinsic sizing (2026-12-17)

Added tests for both one-explicit/one-auto image dimension permutations with percentage min constraints inside a nested SVG viewport. Added an embedded SVG case whose viewBox supplies the intrinsic aspect ratio when the image dimensions are auto. Tests assert geometry bounds and rendered embedded-SVG pixels.

Status: source and coverage record committed; Go execution and independent browser comparison remain pending.

Next L801: broaden embedded SVG intrinsic sizing across explicit/absent/percentage/auto root dimensions, viewBox-only and explicit-dimension combinations, missing-ratio fallback, and min/max constraints.


## L801 — Embedded SVG intrinsic ratio precedence

Added focused tests for SVG root intrinsic ratio precedence: two absolute dimensions override viewBox; otherwise a valid viewBox supplies ratio; percentage/auto dimensions are not intrinsic; invalid/missing viewBox yields no intrinsic ratio. Physical absolute units are normalized before ratio calculation. Existing implementation already provides these semantics, so no speculative production change was made.

Status: tests and coverage record committed; Go execution and independent browser comparison pending.

Next L802: validate end-to-end embedded-SVG decode and image layout for all intrinsic-dimension combinations, missing-ratio target-rectangle fallback, and min/max constraints.


## L802 — Embedded SVG intrinsic dimensions and default object sizing

L802 found that the embedded SVG working raster dimensions were incorrectly exposed as CSS intrinsic dimensions. The implementation now stores intrinsic CSS dimensions separately from raster pixel bounds. Absolute root dimensions are preserved; one absolute dimension can combine with an intrinsic ratio; ratio-only resources use a contain fit against the 300×150 default object size; resources with no natural dimensions use 300×150. Image auto sizing now consumes this metadata rather than the 1024px working raster allocation.

Added grouped intrinsic-dimension and end-to-end Render regressions in the existing image_element_test.go, and corrected the earlier L800 expectation: viewBox user units do not become CSS intrinsic pixel dimensions.

Status: implementation and regressions committed; Go execution and independent browser comparison pending.

Next L803: audit one-dimension-only intrinsic sizing, absolute units, CSS root sizing interactions, and min/max constraints end-to-end.


## L838 — CSS transform context for nested SVG viewport clipping (2026-12-17)

Added a raster regression for CSS `transform-origin` and `transform-box:view-box` on a nested SVG whose children overflow its viewport. The test checks pixels inside the transformed viewport and outside its original axis-aligned rectangle, ensuring the clip surface follows the same context-aware transform as descendant rendering.

Status: implementation and regression authored; **unverified**. The L837 production fix and L838 regression are tracked in `docs/SVG_PROTOCOL_COVERAGE.md`. No Go tests, gofmt, compilation, vet, or browser/WPT comparisons have been run.

Next L839: add stylesheet-driven transform declarations and alternate transform-box reference boxes (fill-box/stroke-box), then exercise non-zero viewBox origins with meet/slice and all alignment offsets. Keep tests in the existing viewport test file.


## L839 — Stylesheet-driven nested SVG transforms and reference boxes (2026-12-17)

Added a grouped raster regression in the existing `engine_viewport_test.go`:
- Stylesheet and inline `transform-box:view-box` declarations must render identically.
- `fill-box` must produce a different result from `view-box` for asymmetric descendant geometry.

Status: test and coverage documentation authored; **unverified**. No production change is claimed in this slice. No Go tests, gofmt, compilation, vet, or browser/WPT comparisons have been run.

Next L840: add `stroke-box` with a visible stroke, non-zero viewBox origins, and preserveAspectRatio meet/slice plus xMin/xMid/xMax and YMin/YMid/YMax alignments. Keep related cases grouped in `engine_viewport_test.go`; only change production code when the new cases expose a demonstrated mismatch.


## L840 — Nested SVG stroke-box and viewBox alignment matrix (2026-12-17)

Added one grouped regression in `engine_viewport_test.go` covering:
- `transform-box:stroke-box` versus `fill-box` with a visible, asymmetric stroke.
- Non-zero viewBox origin.
- `preserveAspectRatio` meet versus slice.
- All nine xMin/xMid/xMax and YMin/YMid/YMax meet alignments.

Status: test and coverage documentation authored; **unverified**. The assertions intentionally detect ignored reference-box or alignment behavior, but must be run and compared with a browser before treating them as conformance evidence.

Next L841: execute and correct L838–L840 focused tests; where failures expose renderer defects, fix production code before adding more matrix cases. Then add negative/fractional viewBox origins and slice alignment combinations, keeping tests grouped in `engine_viewport_test.go`.


## L841 — Nested SVG slice alignment and fractional origins (2026-12-17)

Added one regression to `engine_viewport_test.go`:
- Negative fractional ViewBox origin: `-3.5 2.25`.
- Slice mode with horizontal overflow: xMin/xMid/xMax must shift the painted content.
- No vertical overflow: YMin/YMid/YMax must produce equivalent output.

Validation constraint: the current execution environment cannot clone the repository or run Go. GitHub Actions reports failure for recent commits, but the job log endpoint returned 404, so the underlying failure has not been established. Per the project priority, do not block ongoing SVG coverage work on the CI issue; however, keep L838–L841 marked **unverified** until a Go environment can run them.

Next L842:
1. Obtain actionable local test output for L838–L841.
2. Correct any demonstrated implementation defects before adding further test permutations.
3. Add slice cases with vertical overflow and meet/slice cases with both negative and fractional origins.
4. Compare reference pixels with a browser; keep tests grouped in `engine_viewport_test.go`.


## L842 — Nested SVG slice vertical alignment (2026-12-17)

Added one test to `engine_viewport_test.go` using a tall ViewBox with a negative fractional origin:
- The viewport/ViewBox ratio creates vertical slice overflow.
- YMin/YMid/YMax must produce distinct vertical placements.
- XMin/XMid/XMax must remain equivalent because there is no horizontal overflow.

L841 covers the complementary horizontal-overflow case. Both remain **unverified** until focused Go tests and browser/WPT comparisons can be run.

Next L843:
1. Obtain and run the focused L838–L842 test set.
2. If execution remains unavailable, inspect existing CI workflow artifacts and statuses for actionable diagnostics.
3. Add meet alignment cases with negative/fractional origins only after checking current mapping behavior.
4. Keep all nested viewport regressions grouped in `engine_viewport_test.go`; fix demonstrated renderer defects before expanding the matrix.


## L843 — Nested SVG meet alignment with fractional origins (2026-12-17)

Added one grouped regression in `engine_viewport_test.go`:
- Negative fractional ViewBox origin `-3.5 2.25`.
- Meet mode with vertical alignment slack.
- YMin/YMid/YMax must yield distinct placements.
- XMin/XMid/XMax must remain equivalent when horizontal slack is zero.

The latest CI job was inspected: GitHub reports the `test` job failed, but its step listing is empty and downloading the job log returns a 404 BlobNotFound response. There are no artifacts on the queried runs. This does not identify a code or test failure. Local Go execution is still unavailable, so L838–L843 remain **unverified**.

Next L844:
1. Inspect the SVG viewport mapping implementation and existing test expectations for obvious inconsistencies.
2. Avoid adding more alignment permutations until the current test set can be executed or a concrete implementation defect is identified.
3. Continue investigating why the CI job has no retrievable step/log payload.
4. Keep related viewport tests in `engine_viewport_test.go`.


## L844 — Root/nested SVG viewport mapping parity (2026-12-17)

Code review confirmed that root SVG mapping in `renderTreeWithBudget` and nested SVG mapping in `nestedSVGViewportMatrix` use parallel scale/offset equations, but are separate code paths. Added `TestNestedSVGViewportMappingMatchesRootViewportRaster` to test the contract directly:
- Same negative/fractional ViewBox and same 60×50 viewport.
- Render once as the root SVG and once as a nested SVG at (15,10) in a 100×80 outer SVG.
- Compare every pixel in the nested viewport crop.
- Exercise `none`, representative `meet`, and representative `slice` alignments.

The test is **Implemented — unverified**. It does not establish browser conformance until executed and compared against an external renderer.

Next L845:
1. Run the focused viewport tests if a Go execution environment becomes available.
2. If parity fails, isolate whether root mapping, nested mapping, clipping, or compositing is responsible before changing production code.
3. Inspect SVG viewport overflow defaults and CSS overflow interactions with browser references.
4. Keep related cases in `engine_viewport_test.go`; avoid duplicating test files.


## L845 — Nested SVG overflow defaults and override (2026-12-17)

Added `TestNestedSVGViewportDefaultOverflowClipAndVisibleOverride` in the existing viewport test file. The test checks an asymmetric rectangle extending beyond the nested SVG's left viewport edge:
- Omitted overflow clips the outside pixel.
- Explicit `hidden` clips the same pixel.
- Explicit `visible` paints that pixel.
- A point inside the viewport remains painted in all cases.

The implementation currently defaults nested SVG viewport clipping when the overflow property is absent and disables clipping for explicit `visible`. This test locks down that behavior but remains **unverified** pending Go execution and browser comparison.

Next L846:
1. Inspect the latest CI job payload and determine whether actionable logs are available.
2. Run the focused L838–L845 tests if execution access is available.
3. Compare default nested SVG overflow behavior with browser/SVG conformance references before changing the implementation.
4. Continue only with concrete failures or independently specified behavior; keep tests grouped in `engine_viewport_test.go`.


## L846 — Nested SVG overflow computed-value semantics (2026-12-17)

SVG 2 defines `overflow:auto` so all child content remains visible when the user agent has no scrolling mechanism; `overflow:hidden` clips to the viewport, and `scroll` may be treated as hidden. The nested SVG user-agent stylesheet still defaults omitted overflow to hidden. Reference: https://www.w3.org/TR/SVG2/render.html .

Implementation scope:
- Correct the renderer's no-scrollbar `auto` behavior to avoid clipping.
- Add raster tests for auto, clip, scroll, initial, unset, inherit, invalid-at-computed-value-time, var() substitution, and presentation-attribute/CSS precedence.
- Keep cases in `engine_viewport_test.go`; avoid another test file.

Status at planning: L845 omitted/hidden/visible baseline is authored but unverified. L846 implementation and tests are pending; Go execution and independent browser/WPT comparison remain outstanding.

Next L847: after L846, audit viewport overflow interaction with nested SVG transform, clipPath, mask, and filter compositing; only add cases where SVG/CSS normative behavior is independently specified, and keep all viewport regressions consolidated.


### L846 implementation result

The renderer's `overflow:auto` path was changed to visible because no scrolling mechanism is exposed. Explicit hidden/clip/scroll remain clipped; omitted nested SVG overflow retains the UA hidden default. Added a grouped raster matrix in `engine_viewport_test.go` for auto, clip, scroll, initial, unset, inherit, invalid var() fallback, custom-property substitution, and CSS-property precedence over presentation attributes.

Status: **Implemented — unverified**. Go execution and browser/WPT comparison have not been performed. Do not count these authored assertions as executed conformance.

Next L847: audit and test nested viewport clip composition with transforms, clipPath, mask, and filter, only where normative behavior or a concrete implementation gap is established. Keep tests in `engine_viewport_test.go`.


## L859 — Validate nested overflow fixtures and clipPath intersection (2026-12-17)

Reviewed the L857–L858 fixture geometry and pixel probes from source. In L857, the inner viewport begins at document x=20 and spans to x=30; the child geometry extends left to x=10 and right to x=30. The inner-boundary probe at x=16 is outside the inner viewport but inside the outer viewport; the outer-boundary probe at x=26 is outside the outer viewport but inside the inner viewport. These coordinates distinguish the two independent overflow scopes. The transformed L858 parity cases compare the complete raster of direct and referenced instances; the sibling L858 probes still require runtime confirmation because the use-element transform and rasterization determine the exact sampled pixels.

Local Go execution is unavailable in this session. Therefore L857–L859 remain **Implemented/Authored — unverified**; no formatting, compilation, Go test, vet, or browser/WPT result is claimed.

Added `TestUseReferencedSVGClipPathIntersectsNestedViewportOverflow` to the existing `use_test.go`. It compares direct and referenced-SVG rendering when a descendant user-space clipPath extends beyond a nested `overflow:hidden` viewport, and checks one pixel outside and one pixel inside the viewport. This is a focused cross-feature regression, not a claim of conformance acceptance.

Next L860:
1. Run the focused L857–L859 tests and `gofmt` in an executable Go environment; correct any fixture or sample-coordinate failures before expanding the matrix.
2. Compare the same fixtures against a named browser renderer/WPT reference.
3. Audit clipPath on the referenced SVG root and on the `<use>` host separately; add cases only for a normative or observed gap, keeping related tests in `use_test.go`.
4. Keep the current static-rendering profile and defer a global coverage percentage until S0 defines a stable denominator.


## L860 — Referenced-root and use-host clipPath scopes (2026-12-17)

Added TestUseReferencedRootAndHostClipPathScopes to the existing use_test.go. It exercises clip-path on the referenced group root independently from clip-path on the use host. Each instance paints a wider rectangle than the clip region; inside/outside probes verify the clip boundary and distinct paint colors identify which instance contributed pixels.

Source inspection of renderNode and renderNodeContent confirms that clip-path processing wraps the host use before reference expansion, while the referenced clone re-enters renderNode and receives its own root clip-path processing. This test locks down both scopes and checks that one does not replace the other. It does not establish execution success.

Local Go execution remains unavailable. L857–L860 are **Authored — unverified** pending gofmt, compilation, focused tests, full tests, and browser/WPT comparison.

Next L861:
1. Execute L857–L860 and fix fixture/test failures before adding more cases.
2. Add transformed and nested clip-path composition only if the runtime or browser comparison identifies a gap.
3. Keep related use/clipPath tests in use_test.go; do not split the module into more files.
4. Continue prioritizing SVG protocol semantics over unrelated CI failures.


## L861 — Intersection of referenced-root and use-host clip paths (2026-12-17)

Added TestUseReferencedRootAndHostClipPathsIntersect to use_test.go. A referenced group root clips its content to user-space x=[0,6), while the use host clips the instance to x=[3,8). With the use offset applied, the expected visible intersection is x=[48,51). Samples on either side distinguish intersection semantics from accidentally applying only one clip.

The test is authored from the renderer's two separate clip-path entry paths. Runtime behavior is not yet verified. L857–L861 remain **Authored — unverified** pending local gofmt, focused tests, full tests, and browser/WPT comparison.

Next L862:
1. Execute L857–L861 and resolve any fixture or pixel-coordinate errors.
2. Compare the combined clipping behavior with browser SVG implementations.
3. Only then add transformed/nested clip combinations if a normative or reproduced gap remains.
4. Keep all related cases in use_test.go.


## L862 — Transformed use-host clip intersection (2026-12-17)

Added TestTransformedUseReferencedRootAndHostClipPathsIntersect to use_test.go. It repeats the independent root/host clip intersection with a translate transform on the use host. The expected combined region is translated with the instance: the root and host clip ranges overlap only at global x=[53,56). Samples outside either clip and inside the overlap check both geometry placement and clip composition.

Status: **Authored — unverified**. The test has not been executed or compared with browser/WPT output. L857–L862 require gofmt, compilation, focused execution, and broader regression testing.

Next L863:
1. Execute L857–L862 and correct any observed fixture or implementation defects.
2. Compare transformed use clip behavior against at least one browser implementation.
3. If a mismatch appears, isolate whether host transform, use x/y, or referenced-root clip coordinates are responsible before changing renderer code.
4. Keep related tests in use_test.go.


## L863 — Scaled use-host clip intersection (2026-12-17)

Added TestScaledUseReferencedRootAndHostClipPathsIntersect to use_test.go. This extends the transformed intersection case from translation to combined translation and scaling. With transform="translate(5 0) scale(2)" and use x=45, the expected transformed root clip is [95,107), the host clip is [101,117), and their intersection is [101,107). A y sample accounts for the use y offset under scaling.

The latest GitHub Actions Go workflow for the preceding L862 commit completed with conclusion **failure**. Its job exposed no step details through the available connector, and no diagnostic artifact was published. Per the project instruction, this CI failure is not treated as a development blocker; it also does not establish whether L862 or earlier tests caused the failure. Local Go execution is unavailable, so this test remains **Authored — unverified**.

Next L864:
1. Obtain an executable Go environment and run the focused L857–L863 tests before adding further cases.
2. Identify the failing CI test/vet output when diagnostics become available; do not assume it is unrelated or caused by the newest test.
3. Compare transformed clip intersection with a browser reference.
4. Keep related cases in use_test.go and avoid renderer changes until a reproducible discrepancy is established.


## L864 — Retry execution of referenced-SVG clipping regressions (2026-12-17)

The failed Go workflow for commit `85f891a7c18830474f0ba9b74b3d7752db5d74e8` was retried. The retry also concluded **failure**. GitHub returned no job-step summaries; downloading the job logs returned `BlobNotFound`. The cause remains unknown, so no source change is justified by this CI result. Local Go execution and browser comparison remain unavailable. L857–L863 are still **Authored — unverified**.

Next L865:
1. Continue protocol coverage with objectBoundingBox clipPath units on referenced roots and use hosts, including transformed instances.
2. Add only a compact table-driven regression to the existing `use_test.go`, with direct/reference parity and boundary samples.
3. Keep production behavior unchanged until execution or a normative mismatch provides evidence.
4. Re-run L857–L865 and the full Go/vet/browser conformance gates when executable diagnostics are available.


## L865 — ObjectBoundingBox clip scopes on referenced Use instances (2026-12-17)

Added `TestUseObjectBoundingBoxRootAndHostClipPathsIntersectUnderTransform` to `use_test.go`. It composes an `objectBoundingBox` clip on a referenced group root with a second `objectBoundingBox` clip on the `<use>` host, then translates the instance. Pixel probes outside each individual clip and inside their intersection check that both scopes are retained.

Status: **Authored — unverified**. No local Go execution or browser comparison is claimed.

Next L866:
1. Cover fractional target bounds and non-uniform Use transforms with objectBoundingBox clips.
2. Add differently sized sibling instances to detect normalized clip-bound leakage.
3. Keep cases in `use_test.go`; do not add a separate test file.
4. Preserve production behavior until a reproducible failure or normative discrepancy is established.


## L866 — Fractional per-instance objectBoundingBox clipping under non-uniform transforms (2026-12-17)

Added `TestUseObjectBoundingBoxClipUsesFractionalPerInstanceBoundsUnderNonUniformTransform` to `use_test.go`. It compares two differently sized referenced targets with fractional origins. Each target combines a root objectBoundingBox half-clip and a host objectBoundingBox middle-clip under `scale(2 1)`; inside/outside pixel probes check each predicted intersection and guard against normalized-bounds leakage between sibling instances.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed.

Next L867: execute L865–L866 and compare with a browser/WPT reference; then address only reproducible or normative clipPath computed-value gaps. Keep related tests in `use_test.go`.


## L867 — Stylesheet clip-path on referenced roots and Use hosts (2026-12-17)

Added `TestUseStylesheetClipPathOnReferencedRootAndHostIntersect` to `use_test.go`. A stylesheet applies one clip-path URL to the referenced group root and another to the Use host; interior and exterior pixel samples check that the two scopes intersect.

Status: **Authored — unverified**. No local Go execution or browser comparison is claimed.

Next L868: test stylesheet-versus-presentation-attribute precedence for clip-path on both scopes, then cover invalid/unresolved URL references where normative behavior is clear. Keep cases in `use_test.go`.


## L868 — CSS clip-path cascade precedence on Use scopes (2026-12-17)

Added `TestUseStylesheetClipPathOverridesPresentationAttributesOnBothScopes` to `use_test.go`. Conflicting presentation-attribute values and stylesheet clip-path declarations are applied independently to the referenced root and the `<use>` host. Pixel probes check that stylesheet values win and that the computed clip regions intersect.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed.

Next L869: cover unresolved/malformed local clip-path references and distinguish resource fallback from malformed-document behavior, guided by SVG 2 and browser observations.



## L869 — Invalid clip-path URL references on Use scopes (2026-12-17)

Added `TestUseInvalidClipPathReferencesDoNotApplyClipping` to `use_test.go`. It exercises unresolved fragment URLs and references to an existing non-`clipPath` element, independently on the referenced root and `<use>` host. CSS Masking Level 1 §5.1 says invalid URI references apply no clipping; the fixture asserts that the referenced paint remains visible. This differs from a valid empty clipPath, which is expected to clip everything.

Normative reference: https://www.w3.org/TR/css-masking/#the-clip-path

Status: **Authored — unverified**. No Go execution or browser comparison is claimed.

Next L870: cover a valid empty clipPath on both Use scopes, then inspect circular and nested clipPath references with SVG 2 error-processing guidance. Keep tests in `use_test.go`.



## L870 — Valid empty clipPath on Use scopes (2026-12-17)

Added `TestUseEmptyClipPathClipsReferencedAndHostScopes` to `use_test.go`. A valid empty clipPath is attached separately to the referenced root and the Use host; both must suppress paint. This complements L869, which verifies that unresolved and wrong-type URL references do not apply clipping.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed.

Next L871: add mixed root/host empty-versus-nonempty clip combinations, then evaluate cyclic and nested references against normative error processing. Keep cases in `use_test.go`.



## L871 — Empty/non-empty clipPath intersection across Use scopes (2026-12-17)

Added `TestUseEmptyClipPathIntersectsNonEmptyClipAcrossScopes` to `use_test.go`. It checks both directions: empty root clip plus non-empty Use-host clip, and non-empty root clip plus empty host clip. In each case the resulting clip intersection must remain empty.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed.

Next L872: investigate cyclic clipPath references and nested clipPath behavior against SVG 2/CSS Masking error processing before encoding expected results. Keep cases in `use_test.go`.



## L872 — Circular clipPath URL references (2026-12-17)

Added `TestUseCircularClipPathReferencesAreIgnored` to `use_test.go`. It covers a self-referential clipPath and a two-node mutual reference cycle, both used to clip content rendered by `<use>`. Pixel assertions check that circular URL edges do not recurse indefinitely or collapse otherwise valid child geometry.

Normative basis: SVG 2 Linking classifies direct/indirect self-references as invalid circular references; CSS Masking Level 1 §5.1 specifies no clipping for invalid URI references. Status: **Authored — unverified**; no local Go execution or browser comparison is claimed.

Next L873: test the clipPath content-model rule for indirect `<use>` references, separately from valid nested clip-path properties on clipPath children. Keep related tests in `use_test.go`.



## L873 — clipPath content-model and nested clip-path property (2026-12-17)

Added two tests to `use_test.go`: `TestUseClipPathRejectsIndirectUseReferences` checks that an indirect `<use>` reference inside clipPath causes the clipPath to be ignored; `TestUseNestedClipPathPropertyIntersectsClipRegions` checks that a valid clip-path property on a clipPath element intersects with its child geometry.

Normative basis: CSS Masking Level 1 §5. Status: **Authored — unverified**; no Go execution or browser comparison is claimed.

Next L874: test clip-path on an individual clipPath child, ensuring clipping happens before that child's silhouette is OR-combined with other children.



## L874 — per-child clip-path before silhouette union (2026-12-17)

Added `TestUseClipPathChildClippingPrecedesSilhouetteUnion` to `use_test.go`. The fixture combines one child rectangle clipped by a nested clipPath with an independent unclipped sibling. Pixel probes distinguish per-child clipping followed by OR-combination from clipping the entire clipPath or unioning raw silhouettes.

Status: **Authored — unverified**; no Go execution or browser comparison is claimed.

Next L875: test sibling-order independence and overlapping child silhouettes under OR semantics.



## L875 — clipPath child union order independence (2026-12-17)

Added `TestUseClipPathChildSilhouetteUnionIsOrderIndependent` to `use_test.go`. The same two child silhouettes are rendered in both sibling orders; full-raster equality checks order independence, while targeted probes verify that per-child clipping occurs before OR-combination and that overlap remains included in the union.

Status: **Authored — unverified**. No local Go execution or browser comparison is claimed.

Next L876:
1. Cover transformed child-local clipPath references and the coordinate mapping for `userSpaceOnUse` and `objectBoundingBox`.
2. Keep the cases in `use_test.go` and reuse shared fixture structure where practical.
3. Retain the L875 order-permutation and overlap assertions as regression guards.
4. Do not change production code or report conformance until a failing test or normative discrepancy is reproduced and independently checked.


## L876 — Transformed objectBoundingBox clipPath children (2026-12-17)

Added `TestUseObjectBoundingBoxClipChildTransformMatchesResolvedGeometry` to `use_test.go`. The test compares a normalized clipPath child with a translation transform against its explicitly translated equivalent, both applied to the same `<use>` instance. Full-raster equality and boundary probes are included.

Status: **Authored — unverified**. No local Go execution or browser comparison is claimed; objectBoundingBox transform ordering remains to be confirmed.

Next L877:
1. Add a `userSpaceOnUse` transformed-child counterpart with non-zero placement and a transformed Use host.
2. Compare the transformed child with explicitly resolved geometry rather than relying solely on hard-coded raster samples.
3. Keep the case in `use_test.go` and retain L875/L876 as regression guards.
4. Do not infer protocol coverage percentage or modify production code without executable evidence.


## L877 — Transformed userSpaceOnUse clipPath children (2026-12-17)

Added `TestUseUserSpaceOnUseClipChildTransformMatchesResolvedGeometry` to `use_test.go`. The fixture compares a translated child rectangle with its explicitly shifted equivalent under `clipPathUnits="userSpaceOnUse"`. The referencing `<use>` also has non-zero x/y placement and a host transform. Full-raster equality and targeted pixel probes are included.

Status: **Authored — unverified**. No local Go execution or browser comparison is claimed; coordinate-space ordering remains to be verified.

Next L878:
1. Cover a non-zero viewBox/user-space origin together with a transformed userSpaceOnUse clip child.
2. Compare transformed and explicitly resolved geometry on the same referenced target.
3. Keep the regression in `use_test.go` and retain L875–L877 cases.
4. Do not infer a conformance percentage or change production behavior without executable evidence.


## L878 — userSpaceOnUse clip with non-zero viewBox origin (2026-12-17)

Added `TestUseUserSpaceOnUseClipChildTransformWithNonZeroViewBoxOrigin` to `use_test.go`. The test uses a non-zero viewBox origin and transformed/positioned `<use>` host, comparing a transformed userSpaceOnUse clip child against explicit resolved geometry. It checks full-raster parity and verifies that the fixture yields visible but clipped output.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; fixture bounds and coordinate mapping remain to be confirmed.

Next L879:
1. Cover the composition of child-local clipPath and the clipPath on the referencing `<use>`.
2. Assert intersection semantics with inside/outside probes and compare equivalent reference geometry where feasible.
3. Keep the regression in `use_test.go`; preserve L875–L878 cases.
4. Do not claim conformance percentages or production correctness without executable and browser-backed evidence.


## L879 — Child-local and <use>-host clip composition (2026-12-17)

Added `TestUseChildLocalAndHostClipPathsComposeByIntersection` to `use_test.go`. The referenced child has its own clipPath while the `<use>` host has another; the combined raster is compared with an explicitly pre-intersected reference. Targeted probes cover the overlap and both exclusive regions.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; the expected composition and pixel output require runtime verification.

Next L880:
1. Render sibling `<use>` instances referencing the same target with different host clipPaths.
2. Assert that each instance's clipping state remains isolated from its sibling.
3. Compare the combined raster with independently rendered or explicitly constructed references.
4. Keep the test in `use_test.go`; retain L875–L879 regressions and avoid claiming unverified conformance.


## L880 — Sibling <use> host clip-state isolation (2026-12-17)

Added `TestUseSiblingInstancesKeepHostClipStateIsolated` to `use_test.go`. Two sibling `<use>` instances reference the same target while using different userSpaceOnUse host clipPaths. The combined raster is compared against explicitly clipped reference rectangles, with probes for each instance's clipped and unclipped regions.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; actual instance coordinate handling and raster output require verification.

Next L881:
1. Add translated and transformed sibling `<use>` hosts sharing one referenced target.
2. Use distinct clip geometry to detect cross-instance state leakage and coordinate-space confusion.
3. Compare against independently resolved reference geometry and retain targeted pixel probes.
4. Keep coverage in `use_test.go`; do not change production code without reproducible evidence.


## L881 — Transformed sibling <use> clip-state isolation (2026-12-17)

Added `TestUseTransformedSiblingInstancesKeepClipStateIsolated` to `use_test.go`. Two sibling instances share one target, use distinct userSpaceOnUse clipPaths, and apply different host transforms (translation and rotation). The combined raster is compared against explicit rectangles with equivalent transforms and clips, and empty output is rejected.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; transform order, clip coordinate mapping, and raster parity remain to be validated.

Next L882:
1. Put a transform on the referenced target and an additional transform on each `<use>` host.
2. Keep per-instance clipPaths distinct to expose transform/clip context leakage.
3. Compare with explicitly flattened reference geometry and targeted visible/transparent probes.
4. Keep the regression in `use_test.go`; change production behavior only after reproducible runtime evidence.


## L882 — Nested target and <use>-host transforms with clip isolation (2026-12-17)

Added `TestUseNestedTargetAndHostTransformsPreserveClipIsolation` to `use_test.go`. The referenced target contains nested group transforms; sibling `<use>` hosts apply distinct transforms and userSpaceOnUse clipPaths. The combined raster is compared against explicit target clones with equivalent transforms and clips.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; transform composition and clip coordinate behavior still require runtime validation.

Next L883:
1. Add a child-local clipPath inside the transformed referenced target.
2. Apply a separate host clipPath to each transformed `<use>` instance.
3. Verify the expected intersection and per-instance isolation against explicit reference geometry.
4. Keep related cases in `use_test.go`; do not change production code without reproducible evidence.


## L883 — Target-local and host clip composition under transforms (2026-12-17)

Added `TestUseTransformedInstancesComposeTargetLocalAndHostClips` to `use_test.go`. The referenced target contains nested transforms and a child rectangle with a local userSpaceOnUse clipPath. Two sibling `<use>` hosts apply different transforms and distinct host clipPaths. The combined raster is compared with an explicitly expanded target tree retaining both clipping levels.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; coordinate-space mapping and pixel parity require runtime validation.

Next L884:
1. Add explicit inside/outside pixel probes for child-local-only and host-only regions.
2. Confirm pixels in the intersection remain visible and pixels excluded by either clipping level are transparent.
3. Retain the expanded-reference comparison and verify both sibling instances independently.
4. Keep related coverage in `use_test.go`; avoid production changes without reproducible evidence.


## L884 — Targeted nested clip intersection probes (2026-12-17)

Strengthened `TestUseTransformedInstancesComposeTargetLocalAndHostClips` in `use_test.go`. The first host clip is deliberately offset relative to the transformed child-local clip so both child-only and host-only regions exist. Added targeted probes for the intersection, each exclusive region, and the exterior, while retaining the explicit expanded-reference raster comparison.

Status: **Authored — unverified**. No Go execution or browser comparison is claimed; probe coordinates and coordinate-space semantics still require runtime validation.

Next L885:
1. Apply an objectBoundingBox clipPath to a child inside the referenced target.
2. Apply a separate userSpaceOnUse clipPath to each <use> host.
3. Use non-origin target geometry to exercise bounding-box normalization.
4. Compare against explicitly resolved reference geometry and probe both clipping levels.
5. Keep related cases in `use_test.go`; avoid production changes without reproducible evidence.


## L885 — Mixed-unit nested clip composition for referenced content (2026-12-17)

Planned slice: apply an `objectBoundingBox` clipPath to a child geometry node inside a referenced target, while the `<use>` host applies a separate `userSpaceOnUse` clipPath. Use a non-origin child bounding box so normalized clip coordinates cannot accidentally pass as user-space coordinates. Compare the instantiated result against an explicitly expanded target with the same two clipping levels, and probe the intersection plus each excluded region.

Keep the regression in `use_test.go`. This is a test-first coordinate-contract probe: do not modify production clipping code unless execution demonstrates a mismatch and an independent SVG renderer confirms the expected result. Status remains planned until the fixture is authored; authored tests remain unverified until Go execution and browser/WPT comparison.


L885 progress: authored `TestUseObjectBoundingBoxChildClipIntersectsUserSpaceHostClip` in the existing `use_test.go`. It combines a non-origin target bounding box and an objectBoundingBox child clip with a separate userSpaceOnUse host clip, compares the complete raster with explicit target expansion, and probes both exclusive regions and the intersection. Status: **Authored — unverified**; no local Go execution or browser/WPT comparison is claimed.

Next L886: extend this mixed-unit composition to a positioned/transformed `<use>` host and compare it with an equivalent explicitly transformed reference. Keep the test in `use_test.go`; production changes require a reproducible mismatch and independent renderer confirmation.


## L886 — Positioned/transformed mixed-unit nested clipping

Added `TestUsePositionedTransformedMixedUnitChildAndHostClips` to `use_test.go`. The test combines a non-origin objectBoundingBox child clip with a userSpaceOnUse host clip on a `<use>` instance that has x/y placement and a translate transform. It compares the full raster with an explicitly flattened reference and probes the intersection and both excluded regions.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate the precise ordering of x/y placement, transform, and host clipping before treating the case as conformance evidence.

Next L887:
1. Put an additional transform on the referenced target subtree while retaining the mixed-unit child and host clips.
2. Compare against an explicitly expanded reference with equivalent transform composition.
3. Probe the intersection, child-only region, host-only region, and exterior.
4. Keep the test in `use_test.go`; avoid new test files and production changes without reproducible evidence.


## L887 — Transformed referenced target with mixed-unit clipping

Added `TestUseTransformedTargetPreservesMixedUnitChildAndHostClips` to `use_test.go`. The referenced target subtree applies translate/scale; its child has an objectBoundingBox clip and the positioned/transformed `<use>` host has a separate userSpaceOnUse clip. Full-raster parity is checked against an explicitly expanded reference, alongside probes for the intersection and excluded regions.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Confirm transformed bounding-box resolution and target/instance transform ordering before treating this as conformance evidence.

Next L888:
1. Reuse one transformed target from multiple sibling `<use>` instances.
2. Give each instance a different userSpaceOnUse host clip and placement/transform.
3. Retain the shared objectBoundingBox child clip and non-origin geometry.
4. Compare the combined output with independently expanded references and check cross-instance clip-state isolation.
5. Keep tests consolidated in `use_test.go`; do not change production code without a reproducible mismatch.


## L888 — Sibling instance isolation for mixed-unit clips

Added `TestUseSiblingInstancesIsolateMixedUnitHostClips` to `use_test.go`. Two sibling `<use>` elements share a transformed target with an objectBoundingBox child clip, but apply distinct userSpaceOnUse host clips and placements. The full raster is compared against independently expanded target references, with pixel probes for each instance and the gap between their host clips.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Confirm clip coordinate mapping and per-instance state isolation at runtime.

Next L889:
1. Add three sibling instances of the same clipped, transformed target.
2. Reuse the same host clip on the first and third instances, with a distinct host clip on the middle instance.
3. Give each instance a distinct placement/transform and verify no clip state leaks or is overwritten during traversal.
4. Compare the combined output with independently expanded references and probe each instance plus inter-instance gaps.
5. Keep related tests in `use_test.go`; production changes require a reproducible mismatch.


## L889 — Three-instance repeated/distinct host clip isolation

Added `TestUseThreeSiblingInstancesPreserveRepeatedAndDistinctMixedUnitClips` to `use_test.go`. Three sibling instances share a transformed target and objectBoundingBox child clip. The first and third hosts reuse one userSpaceOnUse clip; the middle host uses a different clip. The raster is compared with independently expanded references and probes cover each instance and the inter-instance gaps.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate coordinate mapping and traversal-order isolation before treating this as conformance evidence.

Next L890:
1. Retain three sibling instances sharing one transformed target and child objectBoundingBox clip.
2. Add non-commuting rotation/translation transform lists to the hosts, with the first and third reusing a clip and the middle using a distinct clip.
3. Build explicit references with equivalent transform composition.
4. Probe each instance's visible intersection and transformed gaps; compare the complete raster.
5. Keep tests in `use_test.go` and avoid production changes without reproducible, independently confirmed evidence.


## L890 — Non-commuting sibling host transforms with mixed-unit clips

Added `TestUseSiblingMixedUnitClipsWithNonCommutingHostTransforms` to `use_test.go`. Three instances share one transformed target and objectBoundingBox child clip. Host transform lists combine translation and rotation; the first and third share a userSpaceOnUse host clip, while the middle uses a distinct clip. Full-raster comparison against explicitly expanded references and targeted instance/gap probes are included.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Verify the probe coordinates and SVG transform/clip coordinate semantics at runtime.

Next L891:
1. Compare translation-then-rotation with rotation-then-translation on sibling `<use>` hosts.
2. Construct explicit references that preserve the corresponding transform-list matrix order.
3. Retain the shared objectBoundingBox child clip and repeated/distinct userSpaceOnUse host clips.
4. Compare full rasters and probe transformed instance bounds and gaps.
5. Keep tests in `use_test.go`; do not alter production code without reproducible, independently confirmed evidence.


## L891 — SVG transform-list ordering with mixed-unit clips

Added `TestUseTransformListOrderPreservesMixedUnitClipGeometry` to `use_test.go`. Two `<use>` instances share a scaled target and objectBoundingBox child clip; one host uses translate-then-rotate and the other rotate-then-translate. Explicit expanded references preserve each transform list, full-raster parity is checked, and both instance regions must contain painted pixels.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate transform-list semantics with runtime and an independent renderer.

Next L892:
1. Use non-zero rotation centers in sibling `<use>` transform lists.
2. Apply host-specific userSpaceOnUse clips to exercise each instance's coordinate context.
3. Preserve the shared objectBoundingBox child clip and explicit transform-order references.
4. Compare full rasters and probe clip boundaries in each instance.
5. Keep tests consolidated in `use_test.go`; change production code only after a reproducible, independently confirmed mismatch.


## L892 — Non-zero rotation centers with instance-local host clips

Added `TestUseNonZeroRotationCentersKeepHostClipsInstanceLocal` to `use_test.go`. Two sibling `<use>` instances share a scaled target with an objectBoundingBox child clip, while each host uses a different non-zero-center rotation and a distinct userSpaceOnUse clip. Full-raster comparison against explicit expanded references is included, and both instance regions must paint.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate userSpaceOnUse clip mapping under non-zero-center rotation before treating this as conformance evidence.

Next L893:
1. Combine non-zero-center rotations with differing transform-list orders across sibling instances.
2. Keep host-specific userSpaceOnUse clips and the shared objectBoundingBox child clip.
3. Construct explicit references preserving each matrix order and rotation center.
4. Compare complete rasters and add boundary-focused probes for both transformed clip regions.
5. Keep tests consolidated in `use_test.go`; production changes require reproducible independent evidence.


## L893 — Rotation centers with differing transform-list orders

Added `TestUseRotationCentersAndTransformOrderKeepMixedUnitClipsAligned` to `use_test.go`. Two sibling instances share a scaled target and objectBoundingBox child clip, while using distinct userSpaceOnUse host clips. The host transform lists differ in order and use non-zero rotation centers. Full-raster comparison against explicit references is included, and both instance regions must paint.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate host-clip mapping and the selected visible regions at runtime and against an independent renderer.

Next L894:
1. Extend the fixture to three sibling instances sharing one target and child clip.
2. Reuse the first instance's host clip on the third; give the middle instance a distinct host clip.
3. Vary non-zero rotation centers and transform-list order across instances.
4. Compare the complete raster with explicit expanded references and check for traversal-order state leakage.
5. Keep tests in `use_test.go`; production changes require reproducible independent evidence.


## L894 — Three rotated instances with repeated/distinct host clips

Added `TestUseThreeSiblingRotationTransformsIsolateRepeatedHostClip` to `use_test.go`. Three sibling instances share a scaled target with an objectBoundingBox child clip. The first and third reuse one userSpaceOnUse host clip; the middle uses a distinct clip. Non-zero rotation centers and differing transform-list orders exercise instance-specific coordinate mapping. Full-raster parity against explicit expanded references is checked, and each instance region must paint.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate transformed clip coordinates and probe locations at runtime.

Next L895:
1. Add nested `<use>`: the referenced target itself contains another `<use>` instance.
2. Preserve objectBoundingBox child clipping and separate userSpaceOnUse host clips at inner and outer levels.
3. Compare against a fully expanded reference with equivalent transforms and clip intersections.
4. Check inner/outer clip intersection and ensure no clip state leaks across sibling branches.
5. Keep coverage in `use_test.go`; only modify production code for reproducible, independently confirmed defects.


## L895 — Nested `<use>` mixed-unit clip intersections

Added `TestNestedUseKeepsInnerOuterMixedUnitClipsIsolated` to `use_test.go`. A referenced group contains an inner `<use>` that draws a leaf target with an objectBoundingBox child clip and an inner userSpaceOnUse host clip. Two outer sibling `<use>` instances apply distinct outer userSpaceOnUse clips. Full-raster parity against a fully expanded reference is checked, and both branches must paint.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate nested `<use>` coordinate systems and clip intersections at runtime and against an independent renderer.

Next L896:
1. Add a non-zero-center transform to the inner `<use>`.
2. Give outer sibling instances different transform-list orders and non-zero rotation centers.
3. Preserve distinct inner and outer userSpaceOnUse clips plus the objectBoundingBox leaf clip.
4. Compare complete rasters with references preserving the exact transform nesting; verify both branches paint.
5. Keep tests in `use_test.go`; production changes require reproducible, independently confirmed defects.


## L896 — Nested inner rotation with outer transform-list ordering

Added `TestNestedUseInnerRotationAndOuterTransformOrderPreserveClips` to `use_test.go`. The inner `<use>` has a non-zero-center rotation and a userSpaceOnUse host clip. Two outer sibling instances use different transform-list orders and distinct host clips. The leaf retains an objectBoundingBox clip. Full-raster parity against explicitly nested expanded references is checked, with both branches required to paint.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate nested transform composition and host-clip coordinate mapping with runtime and independent-renderer checks.

Next L897:
1. Add a third outer sibling branch reusing the first branch's outer host clip.
2. Give it a distinct transform list and non-zero rotation center.
3. Preserve the transformed inner `<use>`, inner host clip, and objectBoundingBox leaf clip.
4. Compare complete rasters with explicit nested references and require visible pixels in all three branches.
5. Keep tests in `use_test.go`; only change production code for reproducible, independently confirmed mismatches.


## L897 — Nested three-branch repeated outer clip isolation

Added `TestNestedUseThreeOuterBranchesReuseHostClipWithoutStateLeak` to `use_test.go`. Three outer sibling instances share a middle target containing a transformed inner `<use>`. The leaf uses an objectBoundingBox clip and the inner instance has a userSpaceOnUse clip. The first and third outer branches reuse one host clip; the middle branch uses a distinct clip and different transform-list order. Full-raster parity against explicit nested references is checked, and all three branches must paint.

Status: **Authored — unverified**. No local Go execution or browser/WPT comparison is claimed. Validate nested transform composition and repeated clip reuse at runtime and with an independent renderer.

Next L898:
1. Give the inner `<use>` target a non-zero-center transform.
2. Apply non-zero-center rotations to all three outer branches.
3. Vary outer transform-list order while retaining repeated/distinct host clips.
4. Compare complete rasters with explicitly expanded references and require visible output in each branch.
5. Keep tests consolidated in `use_test.go`; production changes require reproducible, independently confirmed defects.


## L898 — Nested `<use>` non-zero-center transform composition

Added `TestNestedUseNonZeroCenterTransformsPreserveThreeBranchClipIsolation` to the existing `use_test.go`. The inner `<use>` uses a non-zero-center rotation and a distinct transform-list order; all three outer branches use non-zero-center rotations with varying transform-list order. The first and third branches reuse one outer clip while the middle branch retains a distinct clip. Full-raster parity against explicitly expanded references and per-branch non-empty checks are authored.

Status: **Authored — unverified**. No Go execution, browser/WPT comparison, or reference-renderer conformance is claimed.

Next L899: add a referenced nested `<svg>` viewport with a non-zero `viewBox` origin, non-default `preserveAspectRatio`, nested `<use>` instances, and inner/outer clip scopes. Keep the regression in `use_test.go`.

## L899 — Nested `<use>` referencing an aligned SVG viewport

Added `TestNestedUseReferencedSVGViewportPreservesViewBoxAndClips` to the existing `use_test.go`. The nested referenced `<svg>` uses a non-zero `viewBox` origin and `preserveAspectRatio="xMaxYMid meet"`. Two outer `<use>` instances reference a shared middle group, which itself references the nested SVG viewport. The fixture retains an objectBoundingBox leaf clip, an inner userSpaceOnUse clip, and distinct outer host clips. Full-raster comparison with an explicit nested-SVG expansion and per-branch visible-pixel checks are authored.

Status: **Authored — unverified**. The test has not been run locally; no Go, browser/WPT, or independent-renderer conformance result is claimed. The comparison is a regression oracle authored in the same renderer, not an independent SVG implementation.

Next L900:
1. Extend the referenced nested viewport fixture to cover `preserveAspectRatio="none"` with non-uniform viewport scaling.
2. Add a second non-zero `viewBox` origin and vary viewport width/height across sibling instances.
3. Probe pixels at the viewport boundary and clip intersection, not only full-raster parity.
4. Keep all cases in `use_test.go`; change production code only after a reproducible, spec-supported mismatch.


## L900 — Nested viewport non-uniform scaling with `preserveAspectRatio="none"`

Added `TestNestedUseViewportNoneNonUniformScaleAndBoundaryClips` to the existing `use_test.go`. Two nested SVG viewport targets use different non-zero `viewBox` origins, different viewBox aspect ratios, and different viewport dimensions. Both use `preserveAspectRatio="none"`, forcing non-uniform scaling. The targets are referenced through nested `<use>` groups with inner and outer userSpaceOnUse clips and objectBoundingBox leaf clips. The test compares complete rasters against explicit nested-SVG expansions, requires visible output in both branches, and checks transparent pixels just outside viewport/clip boundaries.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer result is claimed. The expanded reference uses the same renderer and therefore is a regression oracle, not independent conformance evidence.

Next L901:
1. Cover `preserveAspectRatio` alignment variants (`xMinYMin`, `xMidYMid`, `xMaxYMax`) on a shared non-zero-origin viewBox.
2. Add edge probes on both sides of the letterbox/alignment offsets and on the nested clip intersection.
3. Verify `<use>` x/y and referenced SVG viewport x/y composition independently, avoiding ambiguous width/height override semantics in the fixture.
4. Keep related cases in `use_test.go`; production changes require a reproducible spec-supported mismatch.


## L901 — Nested viewport preserveAspectRatio alignment offsets

Added `TestNestedUseViewportPreserveAspectRatioAlignmentOffsets` to `use_test.go`. Three referenced nested SVG viewport instances share a non-zero-origin viewBox and use `xMinYMin meet`, `xMidYMid meet`, and `xMaxYMax meet`. The test compares the complete raster against explicit nested SVG elements, checks that all three branches paint, and probes letterbox margins.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer result is claimed. The explicit expansion uses the same renderer and is not an independent conformance oracle.

Next L902:
1. Exercise `<use>` x/y offsets separately from referenced nested SVG x/y offsets, including non-zero values on both.
2. Verify viewport clipping when the nested SVG viewport is partially outside the referencing element's visible region.
3. Add pixel probes at the translated viewport edges and at the intersection of nested and host clips.
4. Keep related regressions in `use_test.go`; only change production code when a reproducible SVG-spec mismatch is established.


## L902 — Nested `<use>` and referenced SVG viewport offset composition

Added `TestNestedUseAndReferencedSVGViewportOffsetsComposeWithClipping` to `use_test.go`. Two instances combine non-zero outer `<use>` x/y offsets with distinct non-zero x/y offsets on their referenced nested SVG viewports. The viewports use different non-zero viewBox origins and non-uniform scaling. Each viewport crosses the edge of its translated host clip; an additional inner clip is retained. The test compares complete rasters against an explicit transform/viewport expansion, requires both instances to paint, and probes the translated host-clip boundaries.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer result is claimed. The explicit expansion uses the same renderer and is a regression oracle only.

Next L903:
1. Exercise nested viewport overflow/clipping with `overflow="visible"` and `overflow="hidden"` where supported by the renderer's SVG model.
2. Separate viewport clipping from explicit clipPath clipping and test their intersection.
3. Add a nested viewport with negative x/y placement and a partially visible referenced instance.
4. Keep tests in `use_test.go`; only modify production code after reproducing a normative mismatch and validating it independently.


## L903 — Nested SVG viewport overflow and explicit clip intersection

Added `TestNestedUseReferencedSVGViewportOverflowAndExplicitClipIntersection` to `use_test.go`. Two referenced nested SVG viewports contain geometry extending beyond their viewport bounds. One sets `overflow="visible"`; the other sets `overflow="hidden"`. Both are intersected with explicit host clipPaths. The test compares complete rasters against equivalent explicitly placed nested SVG references and probes pixels outside/inside the viewport to distinguish overflow behavior.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer result is claimed. The explicit expansion uses the same renderer. Runtime behavior for SVG overflow on referenced nested SVG elements remains to be validated.

Next L904:
1. Cover negative nested SVG viewport x/y placement with only a portion of the viewport visible.
2. Intersect implicit viewport clipping with an inner clipPath and a translated host clipPath.
3. Probe each visible edge and the fully clipped side to detect off-by-one and transform-order errors.
4. Compare behavior with a browser or independent SVG renderer before changing production code.
5. Keep the regression in `use_test.go`.


## L904 — Negative nested viewport placement and partial visibility

Added `TestNestedUseNegativeViewportPlacementPartialVisibilityAndClipIntersection` to `use_test.go`. Two referenced nested SVG viewports use negative x/y placement, distinct non-zero viewBox coordinates, and non-uniform viewport scaling. Their geometry is intersected with inner clipPaths and translated host clipPaths; each instance is partially positioned outside its host clip. The test compares complete rasters against explicit nested-SVG expansions, requires visible output from both instances, and probes outside host-clip boundaries.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer result is claimed. The explicit expansion uses the same renderer and is a regression oracle only. The fixture does not establish independent conformance for implicit viewport clipping.

Next L905:
1. Add controls that isolate implicit viewport clipping from inner and host clipPaths, avoiding geometry whose explicit clip alone produces the same boundary.
2. Cover negative viewport placement on each individual axis and in both axes, with a fully clipped control instance.
3. Add edge-adjacent pixel probes based on independently verified viewport geometry.
4. Compare the cases with a browser or independent SVG renderer before any production change.
5. Keep the tests in `use_test.go`.


## L905 — Isolated implicit nested viewport clipping

Added `TestNestedUseImplicitViewportClipNegativeAxisPlacements` to `use_test.go`. The nested SVG fixtures intentionally omit explicit clipPaths: oversized rectangles overflow the nested viewport so its implicit clipping boundary can be probed directly. Cases cover negative x only, negative y only, both axes negative, and a referenced viewport wholly outside the output surface. Pixel probes check immediately outside and inside viewport edges.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer result is claimed. Edge pixel expectations are authored from fixture geometry and still require runtime verification; independent renderer comparison remains outstanding.

L906 was completed below; the next planned work is L907.

Previous L906 checklist:
1. Add explicit expanded-reference comparisons for the isolated implicit-clipping fixtures, while keeping pixel expectations independent of that same-renderer oracle.
2. Verify default nested SVG overflow behavior against at least one browser or independent SVG renderer; distinguish default overflow from explicit `overflow` values.
3. Exercise fractional viewport placement and edge-adjacent samples to expose raster rounding behavior.
4. Only change production clipping/transform code after a reproducible mismatch is confirmed independently.
5. Keep SVG `<use>` regressions consolidated in `use_test.go`.


## L906 — Fractional nested viewport placement through use

Added TestNestedUseFractionalViewportPlacementMatchesExplicitExpansion to the existing use_test.go. Two referenced nested SVG viewports combine fractional use x/y offsets with fractional nested viewport x/y/width/height, distinct fractional viewBox origins, and non-uniform scaling through preserveAspectRatio="none". Oversized child geometry exercises implicit viewport clipping. The test compares the full raster with an explicitly expanded nested-SVG tree, requires both instances to paint, and checks exterior samples around the translated fractional viewport bounds.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. The explicit expansion uses the same renderer and is only a secondary regression oracle; fractional edge rasterization and pixel probes still require runtime and independent validation.

Next L907:
1. Validate the L905/L906 implicit viewport clipping cases against a browser or independent SVG renderer, including the default overflow behavior.
2. Recheck fractional edge samples against that independent renderer before treating their expected pixels as normative.
3. If an independently reproduced mismatch is found, isolate whether it originates in viewport transform composition, clipping bounds, or raster rounding before changing production code.
4. Keep all nested use viewport regressions in use_test.go; avoid creating another test file.
5. Continue the clause-level SVG inventory and do not publish a global coverage percentage until S0 defines the denominator and exclusions.


## L907 — Nested viewport overflow defaults and CSS overrides through use

Added TestUseNestedSVGViewportOverflowDefaultAndCSSOverrides to the existing use_test.go. The table-driven regression covers omitted overflow on a referenced nested SVG viewport, hidden/clip/scroll, visible, initial, unset, auto, and CSS style declarations for visible/hidden. Oversized child geometry crosses both horizontal viewport edges; interior and exterior pixel samples distinguish clipping from visible overflow without relying on explicit clipPath geometry.

Status: **Authored — unverified**. No Go execution, formatting, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. This adds implementation-focused regression coverage but does not independently establish the normative default or fractional edge behavior. The L905/L906 cases still require comparison against a browser or independent SVG renderer.

Previous L908 checklist (completed below):
1. Establish a reproducible browser or independent-renderer comparison harness for nested SVG overflow and viewport clipping; do not use same-renderer expanded SVG as independent evidence.
2. Compare omitted overflow, visible, hidden, initial, unset, and auto using identical fixtures and dimensions.
3. Compare L905 negative-axis and L906 fractional placement fixtures; record exact renderer/version and pixel differences.
4. Only adjust edge expectations after independent evidence, and fix production code only for a normative mismatch.
5. Keep all nested use viewport tests consolidated in use_test.go.


## L908 — Computed overflow inheritance and CSS custom-property resolution

Added TestUseNestedSVGViewportOverflowComputedValueResolution to the existing use_test.go. The cases cover explicit inherit from parent groups with visible and hidden overflow, custom-property substitution to hidden, var() fallback to visible, and unresolved var() falling back to the property's initial value. The fixture keeps the oversized child geometry crossing both viewport edges and checks interior/exterior pixels through a <use> instance.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. This extends implementation regression coverage only; it does not establish the normative computed-value behavior independently. L905/L906 raster boundaries and L907/L908 overflow expectations still need a browser or independent renderer.

Independent comparison was not performed in this increment. The repository search did not reveal an existing Playwright, chromedp, resvg, or librsvg harness; no new dependency or separate harness file was added without a runnable validation environment.

Next L909:
1. Run the consolidated L905–L908 fixtures against a named browser or independent SVG renderer, recording version, viewport size, and exact pixel differences.
2. Verify default nested SVG overflow separately from explicit CSS overflow, including inherit and var() computed values.
3. Compare fractional viewport edges using the independent renderer before changing exact pixel expectations.
4. Fix production code only after a reproducible normative mismatch; retain tests in use_test.go.
5. Keep the global coverage percentage unpublished until S0 defines the denominator and exclusions.



## L909 — Independent nested viewport validation attempt (blocked)

The L905–L908 cases were reviewed for an independent execution path. No runnable browser/WPT or independent-renderer harness is available in the current development environment, and the repository searches performed for Playwright, chromedp, resvg, librsvg, reference-renderer, and golden-image infrastructure did not identify a usable harness. The GitHub connector can inspect repository files and metadata but does not provide a command runner for executing this Go package or rendering SVG fixtures. An attempted Actions endpoint inspection was rejected by the connector's public-endpoint allowlist; this is not evidence that the repository has no Actions workflows.

No independent raster comparison was performed, no pixel expectations were changed, and no production clipping code was modified. L905–L908 remain **Authored — unverified**. Do not interpret same-renderer explicit expansion as independent conformance evidence.

L909 is **Blocked — environment/tooling**, not a conformance pass. Resume independent validation when a browser or independent renderer can be executed against identical fixtures and its exact version and output can be recorded.

Next L910:
1. Start the S0 clause-level SVG protocol inventory and define the coverage denominator, exclusions, and evidence states before publishing any percentage.
2. Audit existing coverage documentation and map implemented protocol clauses to source code and tests without assuming that a test name proves conformance.
3. Identify high-impact untested protocol clauses and select one bounded implementation/test increment.
4. Keep tests grouped by existing module and do not add a separate test file for related cases.
5. Preserve L905–L908 as unverified until independent runtime evidence is available.


## S0 — Freeze the SVG 1.1 static-rendering coverage method (2026-12-17)

Before claiming an overall SVG coverage percentage, define the denominator as atomic applicable normative requirements from SVG 1.1 Second Edition within the library's static-rendering profile. Keep SVG 2-only additions in a separate ledger. Exclude animation, scripting, events, DOM interaction, external network/document loading, non-normative examples, and authoring advice from the denominator; document intentional exclusions rather than counting them as support.

Use requirement-level evidence states: Unassessed, Unsupported (intentional), Unsupported (gap), Implemented — source only, Authored — unverified, Executed — local, Compared — independent, and Accepted. Same-renderer expansion is not independent evidence. No percentage is published until the clause ledger is complete and the denominator is stable.

Next L911:
1. Build the atomic clause ledger beginning with document structure, styling/presentation, coordinate systems, and basic geometry.
2. For each requirement, record the normative section, applicability, implementation path, regression location, evidence state, and remaining gap.
3. Keep SVG 2 requirements in a separate ledger and record intentional exclusions explicitly.
4. Select a bounded implementation gap only after the source/test audit; consolidate related tests in their existing module.


## L911 — Initial clause-to-source/test mapping (2026-12-17)

Created [docs/SVG11_STATIC_CLAUSE_LEDGER.md](SVG11_STATIC_CLAUSE_LEDGER.md) with an initial, explicitly partial atomic-requirement ledger. The first slice maps document/XML structure, namespace handling, root/nested viewports, viewBox/preserveAspectRatio, transforms, path grammar, basic shapes, and absolute physical lengths to actual source functions and consolidated test files.

This is a traceability baseline, not a completed S0 denominator. Existing tests are marked **Authored — unverified** because no Go execution occurred. The ledger also flags an edition-specific audit item: current negative-viewBox handling references SVG 2 behavior and must be reconciled with the SVG 1.1 Second Edition baseline before acceptance.

Next L912:
1. Audit Chapter 6 styling/presentation property behavior, including presentation attributes, inline style, stylesheet cascade, inheritance, CSS-wide keywords, and custom properties.
2. Map each property family to computed-style functions and existing consolidated tests; mark unsupported CSS features explicitly.
3. Resolve SVG 1.1 versus SVG 2 differences in the existing viewport/path/basic-shape slice.
4. Select a bounded normative gap only after the source/test map is reviewed; keep related tests in existing module files.


## L912 — Chapter 6 styling/presentation source audit (2026-12-17)

Extended [docs/SVG11_STATIC_CLAUSE_LEDGER.md](SVG11_STATIC_CLAUSE_LEDGER.md) with an initial Chapter 6 map for presentation attributes, inline style, embedded stylesheet rules, cascade/specificity, inheritance, display/visibility, paint/currentColor, and group opacity. The audit also separates CSS custom properties/var() and cascade layers/revert-layer into modern extension rows rather than silently including them in the SVG 1.1 denominator.

Important edition finding: `svgPresentationAttributeApplies` is explicitly described in source as the SVG 2 §6.6 whitelist. It cannot be used as proof of SVG 1.1 presentation-attribute applicability without a distinct edition-specific crosswalk. External stylesheets remain intentionally unsupported in the static resource profile.

No behavior change was made: the mapped implementation is broad and no concrete SVG 1.1 defect has yet been isolated. All listed test evidence remains **Authored — unverified**.

Next L913:
1. Build the per-property inheritance/initial-value matrix for the currently computed properties in `styleFor`.
2. Audit CSS declaration parsing and cascade against the selected SVG 1.1/CSS profile, separating modern CSS extensions.
3. Resolve the SVG 1.1 versus SVG 2 presentation-attribute applicability matrix.
4. Only then select a narrow behavior gap and add regressions to existing style/paint test files.


## L913 — Presentation inheritance/initial-value audit (2026-12-17)

Audited the current `styleFor` computed-style path and its initial style seed. Added a consolidated inheritance matrix and explicit-`initial` regression pair to `paint_test.go`: `TestSVGPresentationPropertiesInheritComputedValues` and `TestSVGPresentationPropertiesInitialValueMatrix`. The matrix distinguishes inherited paint/geometry/visibility/font/filter properties from non-inherited group opacity and vector-effect. SVG 2-only `mask-type` and `vector-effect` remain separately classified.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. No production code changed because no normative defect was isolated by the source audit.

Next L914: audit declaration parsing and cascade recovery: duplicate declarations, malformed declarations, !important ordering, shorthand/longhand interactions, and selector eligibility. Separate SVG 1.1 baseline behavior from modern CSS cascade layers, revert-layer, and custom-property extensions. Keep related tests in existing `paint_test.go` and `color_test.go`.


## Animated SVG scope boundary

The “100%” objective in this document applies only to the explicitly selected deterministic static-rendering profile. SMIL animation, CSS Animation / Transition, script-driven behavior, event-triggered interaction, and time-dependent frame output are not part of that static percentage and must not be marked covered by static parser or renderer tests. Dynamic behavior is tracked independently in [docs/SVG_ANIMATION_PLAN.md](SVG_ANIMATION_PLAN.md), with SVG-to-GIF as its first planned end-to-end output. Until that workstream is implemented and accepted, animated SVG and SVG-to-GIF remain unsupported.

## L914 — CSS declaration recovery and priority-token parsing (2026-12-17)

Audited declaration parsing from `splitCSSDeclarations` / `splitCSSPropertyValue` through `stripCSSImportantDeclaration`, inline `cssDeclarationValue`, stylesheet rule collection, and winner selection. The existing consolidated `paint_test.go` regressions cover recovery after malformed declarations, ignoring unknown/empty properties without discarding later declarations, duplicate-property source order, important-over-normal priority, later declarations at equal priority, and malformed priority suffixes.

Extended `TestCSSImportantDeclarationPriorityAndSourceOrder` with two syntax cases: whitespace between the priority delimiter and the `important` identifier, and a CSS-escaped `important` identifier (`!impor\\74 ant`). Both are tested through the inline style attribute and retain the expected important winner over a later normal declaration. No additional test file was created.

Status: **Authored — unverified**. The tests and source audit are committed, but no local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. This slice validates declaration-token handling and cascade recovery only; it does not establish complete CSS 2.1 or SVG 1.1 styling conformance.

Next L915:
1. Audit cascade precedence between SVG presentation hints, stylesheet declarations, and inline declarations, including invalid-at-computed-value declarations and inherited properties.
2. Verify that shorthand expansion and longhand overrides occur before final computed-value selection; keep the already implemented SVG marker shorthand behavior distinct from unimplemented or partial text/font shorthand behavior.
3. Review selector matching and namespace behavior against the selected SVG 1.1/CSS baseline, keeping modern CSS extensions in the separate extension ledger.
4. Add only concrete missing regressions to `paint_test.go`, `color_test.go`, or `marker_test.go`; do not split tests into new files for the same module.
5. Keep the global coverage percentage unpublished until the complete atomic clause denominator and exclusions are stable.

## L916 — Embedded stylesheet selector matching (2026-12-17)

The existing `paint_test.go` now contains `TestSVGStylesheetSelectorMatching`, a consolidated 13-case rendering regression table for type/universal selectors, ID/class compounds, attribute exact/token/prefix matching, descendant/child/adjacent/general-sibling combinators, escaped class identifiers, selector-list grouping, and SVG namespace-qualified type matching. Related selector tests remain in the existing paint test file; no selector-specific test files were created.

Status: **Authored — unverified**. The tests and ledger entry are committed, but no local Go execution, gofmt, compilation, vet, or independent renderer comparison is claimed. This is evidence for a bounded set of embedded-CSS selector cases, not a claim of complete CSS selector conformance.

Next L917: audit pseudo-class and structural position matching, selector-list invalidation, and namespace edge cases (default, empty, wildcard, prefixed, and attribute namespaces). Add only concrete missing cases to the existing selector table in `paint_test.go`. Keep unsupported modern selector features separately classified and do not publish a global coverage percentage before the clause denominator and exclusions are stable.

## L917 — Structural pseudo-class character-data semantics (2026-12-17)

A concrete `:empty` mismatch was found during selector audit. Whitespace-only XML character data is still character data and therefore prevents an element from matching `:empty`; comments do not. The parser previously retained text only for `<style>`, and the selector predicate trimmed style text rather than tracking character-data presence. `svgNode.hasText` now records non-empty character-data tokens on all elements, and `:empty` checks for no element children and no character data. The existing `paint_test.go` contains `TestCSSStructuralPseudoClassEmptyCharacterData` with five cases covering empty, whitespace text, ordinary text, comments, and child elements.

Status: **Authored — unverified**. This is a targeted implementation correction with regression cases, not a claim that the tests pass or that all structural pseudo-classes conform. No local Go execution, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L918: add consolidated coverage for `:root`, first/last/only child, first/last-of-type, and `:nth-*`; audit `:nth-child(... of selector-list)` and malformed formulas; then verify `:not()`, `:is()`, and `:where()` matching and specificity. Keep SVG 1.1 baseline and later selector extensions separately classified, and keep related tests in `paint_test.go`.

## L918 — Namespace-aware structural type positions (2026-12-17)

Fixed `*-of-type` sibling indexing to compare expanded XML element names (namespace URI plus local name), rather than local names alone. This prevents a foreign-namespace element with the same local name from shifting SVG element type positions. Added `TestCSSOfTypePseudoClassesRespectNamespaces` to the existing `paint_test.go`, covering SVG and foreign `rect` siblings and first/last/nth-of-type results.

Status: **Authored — unverified**. The implementation and regression test are committed, but no local Go test, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L919: broaden the structural pseudo-class matrix (root/child/type positions, odd/even and positive/negative An+B, nth-child `of selector-list` filtering), inspect invalid/overflowing An+B recovery, then audit `:not()`, `:is()`, `:where()` matching and cascade specificity. Keep related cases in `paint_test.go` and separate SVG 1.1 baseline from later selector extensions.

## L919 — Filtered nth positions and overflow-safe arithmetic (2026-12-17)

Completed a focused structural-selector pass. Corrected the reverse `*-of-type` sibling count to use the expanded XML element name (namespace URI plus local name), matching the forward count fixed in L918. Hardened `cssNthMatches` against signed integer overflow by using direction-aware unsigned differences and a minimum-integer-safe negative coefficient magnitude.

Added consolidated tests in `paint_test.go`: `TestCSSNthChildFilteredPositionsAndArithmetic` exercises `nth-child`/`nth-last-child` with `of selector-list`, odd/even filtered positions, invalid formulas, and integer boundaries; `TestCSSBasicStructuralPseudoClassPositions` exercises root, child, and type-position pseudos.

Status: **Authored — unverified**. Source and regression tests are committed, but no local Go test, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L920: audit `:not()`, `:is()`, and `:where()` selector-list matching, invalid-branch recovery, and specificity. Add cascade tests proving zero specificity for `:where()` and maximum-argument specificity for `:is()`/`:not()`. Keep dynamic/state pseudo-classes separately classified from the static SVG/CSS baseline.

## L920 — Functional selector-list matching and specificity (2026-12-17)

Reviewed the functional selector support for `:not()`, `:is()`, and `:where()`. Matching evaluates argument selectors against the candidate node. Specificity logic applies maximum valid argument specificity to `:is()`, strict/unforgiving argument-list validation plus maximum specificity to `:not()`, and zero specificity to `:where()` while requiring a valid argument list. Added five cases to the existing `TestSVGStylesheetSelectorMatching` cascade matrix: `:where()` zero specificity, `:is()` and `:not()` maximum argument specificity, forgiving invalid-branch handling for `:is()`, and invalid-list rejection for `:not()`.

Status: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L921: test nested functional pseudo-classes and robust selector-list splitting (commas in quoted strings, attribute selectors, and nested functions); cover escaped identifiers and namespace-qualified selectors in functional lists; inspect specificity accumulation and malformed nested recovery. Classify Selectors Level 4 extensions separately from the SVG 1.1 baseline.

## L921 — Nested functional selectors and selector-list tokenization (2026-12-17)

Added three cases to `TestSVGStylesheetSelectorMatching` for nested `:is()`/`:where()` grouping, commas inside quoted attribute values, and commas inside nested attribute selectors under functional pseudo-classes. The current selector-list splitter tracks quote state, escapes, bracket depth, and parenthesis depth to preserve these groups. This is focused regression coverage, not a claim of full Selectors Level 4 conformance.

Status: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L922: cover escaped identifiers and namespace-qualified selectors inside functional pseudo-classes; malformed nested delimiters, dangling escapes, and empty list members; default namespace propagation and namespace rewriting; specificity accumulation boundaries. Keep Level 4 extensions classified separately from the SVG 1.1 baseline.

## L922 — Escaped and namespace-qualified functional selector arguments (2026-12-17)

Added tests for escaped identifiers inside `:is()`, `:where()`, and `:not()`; recursive namespace resolution of prefixed type selectors inside nested functional arguments; and rejection of malformed nested arguments (unbalanced parentheses, unterminated quoted attribute values, dangling escapes). The current namespace resolver recursively processes functional selector lists, and matching uses the shared escaped-identifier decoder.

Status: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L923: verify default namespace propagation through nested functional arguments at stylesheet level; test empty list members with forgiving versus strict pseudo-classes; audit nesting-depth and specificity arithmetic boundaries; classify Selectors Level 4 extensions separately from the SVG 1.1 baseline.

## L923 — Empty functional-list members and nested default namespaces (2026-12-17)

Added regression cases for leading/trailing empty members in forgiving `:is()`/`:where()` lists and unforgiving `:not()` lists. Fixed matching so `:not()` validates every selector-list member before evaluating matches; malformed empty members can no longer be silently ignored. Added recursive default-namespace propagation coverage for nested `:is()` and `:not()` arguments.

Status: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent renderer comparison is claimed.

Next L924: exercise CSS nesting-depth limits at and beyond the configured boundary; probe specificity accumulation and pathological selector lengths; test malformed lists through stylesheet parsing and namespace resolution; classify Selectors Level 4 separately from the SVG 1.1 baseline.


## L924 — CSS selector nesting and specificity boundaries (2026-12-17)

Added the consolidated regression `TestCSSSelectorNestingDepthBoundaryAndSpecificityAccumulation` to the existing `engine_viewport_test.go` rather than creating a selector-specific test file. It checks the configured CSS functional-pseudo nesting boundary, rejects one level beyond the limit in both pseudo parsing and specificity calculation, and verifies exact specificity accumulation for a long compound selector containing 100,000 ID selectors.

The source audit confirms that functional-pseudo nesting is bounded by `maxCSSNestingDepth` during `parseCSSPseudoAt`. The long-selector case guards against accidental truncation or saturation in specificity accumulation without imposing an arbitrary selector-length policy.

Status: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, race/fuzz run, or independent-renderer comparison is claimed. Selectors Level 4 extensions remain tracked separately from the SVG 1.1 baseline; no global coverage percentage is claimed.

Next L925: exercise malformed selector lists through the complete stylesheet parse/cascade path (including nested functional arguments), and audit specificity/cascade ordering when the selector list contains invalid members. Keep all selector regressions in the existing consolidated CSS/viewport test file.


## L925 — Stylesheet selector-list validation and cascade (2026-12-17)

Added `TestCSSStylesheetSelectorListValidationAndCascade` to the existing consolidated `engine_viewport_test.go`. The end-to-end render cases cover four distinct contracts: a single unsupported top-level selector invalidates the complete comma-separated rule; a malformed member inside strict `:not()` invalidates the selector; forgiving `:is()` drops its invalid member while retaining its valid member; and selector-list members contribute their own specificity during cascade resolution.

The source audit traced these cases through `collectCSSRules`, namespace resolution, `cssSpecificity`, and the cascade resolver. Rule publication occurs only after every top-level selector member has been validated, while functional pseudo-classes apply their own strict/forgiving list behavior.

Status: **Authored — unverified**. The tests have not been executed in this environment; no compilation, gofmt, vet, or renderer comparison is claimed. The test remains grouped with the existing CSS/viewport regression suite.

Next L926: probe malformed selector-list tokenization with escaped commas, nested brackets/parentheses, unterminated strings, and dangling escapes at the complete stylesheet boundary; ensure malformed rules cannot consume or corrupt following valid rules. Keep the regression in `engine_viewport_test.go`.


## L926 — Escaped selector delimiters and malformed-string recovery (2026-12-17)

Added `TestCSSStylesheetSelectorTokenizationAndMalformedStringRecovery` to the existing consolidated CSS/viewport test file. It covers an escaped comma inside an identifier alongside a comma inside a quoted attribute value, and a malformed selector string terminated by a raw newline followed by a valid independent rule.

The end-to-end malformed-string case exposed a stylesheet-boundary recovery issue: `cssRuleBlockBounds` previously remained in quote state after an unescaped CSS string newline and could consume the rest of the style element as an unterminated rule. Updated the scanner to terminate the malformed string token at CR/LF/FF and continue finding the current rule boundary. Selector validation then rejects that malformed rule while allowing the following valid rule to be parsed.

Status: **Implemented and regression-authored — unverified**. Go tests, formatting, compilation, vet, and independent renderer comparison have not been run. This is a focused CSS parser recovery fix, not a claim of complete CSS Syntax conformance.

Next L927: test malformed escaped delimiters and unmatched closing brackets/parentheses through stylesheet recovery; verify that invalid selector rules are isolated and subsequent rules remain available. Keep cases in `engine_viewport_test.go`.


## L927 — Recovery after unmatched selector delimiters (2026-12-17)

Added `TestCSSStylesheetMalformedClosingDelimiterRecovery` to `engine_viewport_test.go`. The regression checks unmatched closing square brackets and parentheses in a top-level selector list. In both cases, the malformed rule must be rejected as a whole, while the following valid `.shape` rule still applies during rendering.

The existing scanner already finds the qualified-rule block independently of selector validity; the shared selector parser rejects the unmatched delimiters, and `collectCSSRules` advances to the next rule. This phase adds end-to-end evidence for that recovery boundary and complements L926's malformed-string recovery fix.

Status: **Regression-authored — unverified**. No Go test, gofmt, compilation, vet, fuzzing, or independent renderer run is claimed.

Next L928: audit selector parser recovery for escaped closing delimiters and comments around commas/braces; test whether comments and escaped punctuation preserve token boundaries without changing rule isolation. Keep all cases in `engine_viewport_test.go`.


## L928 — CSS comment removal and escaped brace boundaries (2026-12-17)

Added `TestCSSStylesheetCommentsAndEscapedBraceBoundaries` to the existing `engine_viewport_test.go` suite. The end-to-end cases cover comments between identifier fragments, braces and commas inside selector comments, and escaped opening/closing braces inside identifier tokens.

The comment-between-fragments case exposed a tokenization mismatch in `stripCSSComments`: it replaced comments with a whitespace byte, although CSS comments are removed before tokenization and do not create a new token boundary. Updated the helper to discard the comment without injecting whitespace. The other cases guard the stylesheet rule-boundary scanner and selector parser against treating escaped braces as structural delimiters.

Status: **Implemented and regression-authored — unverified**. Tests have not been executed; no gofmt, compilation, vet, fuzzing, or independent renderer comparison is claimed. The change is limited to CSS comment preprocessing and does not establish complete CSS Syntax conformance.

Next L929: exercise comments and escapes inside attribute selectors, functional pseudo arguments, and declaration values; verify that strings retain comment-like text and escaped punctuation is not reinterpreted as a delimiter. Continue consolidating regressions in `engine_viewport_test.go`.


## L929 — Context-sensitive CSS comment handling (2026-12-17)

Added `TestCSSCommentsAcrossSelectorsAttributesAndDeclarations` to the consolidated CSS/viewport test file. The cases verify that comments are removed inside functional selector arguments without splitting identifiers, comment-like text inside quoted attribute values is preserved literally, and comments inside declaration values do not introduce whitespace between the surrounding tokens.

The source audit follows `stripCSSComments` through stylesheet collection, inline style parsing, and declaration parsing. Its quote and escape handling preserves comment delimiters inside quoted strings while removing actual comments before selector/declaration tokenization.

Status: **Regression-authored — unverified**. No Go tests, formatting, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L930: audit CSS comment handling for escaped quote characters, escaped line continuations, CRLF boundaries, and unterminated comments; add focused tests for both stylesheet and inline-style entry points. Keep tests in `engine_viewport_test.go`.


## L930 — CSS string escapes, line continuations, and inline styles (2026-12-17)

Added `TestCSSCommentStrippingStringEscapesAndLineContinuations` and `TestCSSInlineStyleCommentPreprocessing` to `engine_viewport_test.go`. Direct helper cases cover escaped quotes containing comment-like text, escaped LF and CRLF continuations, and unterminated comments consuming the remainder of the stylesheet input. An end-to-end render case verifies that inline `style` declarations share the same comment-removal behavior as stylesheet declarations.

The source audit confirms that `stripCSSComments` preserves escaped bytes while inside strings, keeps escaped line continuations within the string token, and does not mistake comment-like text in strings for actual comments. Unterminated CSS comments consume input through EOF, consistent with CSS comment tokenization; no recovery after EOF is possible or required.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L931: inspect the stylesheet rule scanner's behavior around comments preceding selectors and braces, comments inside declaration blocks, and malformed comment/string combinations; add recovery-focused cases to the consolidated test file before considering this tokenizer area complete.


## L931 — CSS comments at rule and declaration boundaries (2026-12-17)

Added `TestCSSStylesheetCommentRuleAndDeclarationBoundaries` to `engine_viewport_test.go`. The end-to-end render cases cover comments between a selector and its opening brace, comment bodies containing braces and semicolons, quoted declaration strings containing brace/comment-like text, and malformed newline-terminated strings followed by valid declarations and later qualified rules.

The source audit confirms that stylesheet collection strips comments before calling `cssRuleBlockBounds`, so braces and separators inside actual comments are not visible to the rule scanner. Declaration splitting then tracks strings and nested delimiters, and isolates a declaration containing an invalid raw-newline string while retaining subsequent declarations. The tests preserve these boundaries as regression expectations.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L932: inspect CSS at-rule prelude and namespace/layer parsing after comment removal; test comments around `@namespace`, `@layer`, commas, and semicolons, including malformed at-rules followed by ordinary qualified rules. Keep tests consolidated in `engine_viewport_test.go`.


## L932 — CSS namespace and layer at-rule comment boundaries (2026-12-17)

Added `TestCSSAtRuleCommentPreludes` to `engine_viewport_test.go`. The focused cases verify that comment removal joins adjacent namespace tokens as CSS tokenization requires, preserves quoted namespace URI values, keeps malformed namespace declarations isolated at their terminating semicolon, and preserves comma-separated layer-name boundaries. A further case checks that a comment inside a layer identifier joins the surrounding identifier fragments.

The implementation audit found that stylesheet collection strips comments before namespace-prelude parsing, while layer statement parsing also strips comments before splitting its comma-separated name list. No source change was justified by this audit; the added cases lock down those existing paths.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L933: inspect at-rule scanning and nested layer block recovery, especially semicolons/braces inside quoted or functional preludes, malformed layer blocks, and whether later qualified rules remain reachable. Continue consolidating tests in `engine_viewport_test.go`.


## L933 — CSS at-rule scanning and nested layer boundaries (2026-12-17)

Added `TestCSSAtRuleScannerAndNestedLayerRecovery` to `engine_viewport_test.go`. The cases cover block at-rules with semicolons and braces inside quoted functional preludes, statement at-rules with semicolons nested in strings/functions, and nested `@layer` blocks followed by an unlayered qualified rule. The render case asserts that the later unlayered rule remains in the cascade and wins over the layered declaration.

The source audit found that `skipCSSAtRule` tracks quoted strings, escapes, parentheses, and brackets before treating a semicolon or block opener as an at-rule boundary. Layer block matching delegates brace matching to `cssRuleBlockBounds`, and recursive parsing is limited to the matched block. No source change was made because the inspected paths support the covered balanced cases. An unterminated/unbalanced block currently terminates parsing of the remaining stylesheet; recovery past an ambiguous unmatched opening brace is not asserted as supported behavior.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L934: audit CSS declaration-block recovery for mismatched parentheses/brackets, overflow nesting, and malformed declarations adjacent to valid declarations; verify invalid declarations are discarded without corrupting later declarations or following rules. Keep tests consolidated in `engine_viewport_test.go`.


## L934 — CSS declaration delimiter recovery (2026-12-17)

Added `TestCSSDeclarationBlockMalformedDelimiterRecovery` to `engine_viewport_test.go`. Direct scanner cases cover mismatched parentheses/brackets, unmatched closing delimiters, and a balanced nesting sequence exceeding `maxCSSNestingDepth`. Each case verifies that the malformed declaration is discarded at its top-level semicolon while subsequent declarations remain available. An end-to-end SVG render case verifies that a malformed intervening declaration does not prevent a later valid `fill` declaration from taking effect.

The source audit confirms that `splitCSSDeclarations` marks delimiter mismatches and nesting overflow invalid, suppresses the affected declaration, and resets its state at the next semicolon outside tracked nesting. `splitCSSPropertyValue` independently rejects unbalanced delimiters, invalid strings, and declarations without a top-level colon. No source change was justified by the reviewed cases.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L935: inspect declaration recovery with unterminated functions/strings and escaped delimiters, including whether escaped semicolons/colons and delimiters inside strings are kept within the correct token. Add focused scanner and render regressions in `engine_viewport_test.go`.


## L935 — CSS declaration escaped-token boundaries (2026-12-17)

Added `TestCSSDeclarationEscapedAndQuotedDelimiterBoundaries` to `engine_viewport_test.go`. The regression cases verify that escaped semicolons do not terminate declarations, escaped colons do not become property/value separators, and semicolons plus bracket/brace characters inside quoted strings remain string content. An escaped closing parenthesis inside a function is not treated as a structural close. Unterminated functions and strings are treated as consuming the remaining declaration input rather than allowing an unsafe split at an apparent semicolon.

The source audit found the scanner's current escape, quote, and nesting state transitions consistent with these cases. No implementation change was made. The unterminated-token cases intentionally document conservative end-of-input behavior; they do not claim recovery of declarations hidden inside an unclosed component value.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L936: audit CSS declaration parsing around custom properties, escaped property names, and the `!important` priority flag. Focus on escaped identifiers, case-insensitive priority matching, and ensuring priority-like text inside strings/functions is not stripped. Keep the regression suite consolidated in `engine_viewport_test.go`.


## L936 — CSS property escapes and priority flags (2026-12-17)

Added `TestCSSPropertyEscapesAndImportantPriority` to `engine_viewport_test.go`. Property-name cases cover ASCII case folding, preservation of custom-property case, hexadecimal CSS escapes in ordinary and custom identifiers, invalid leading digits, and trailing escapes. Priority cases cover case-insensitive `!important`, hexadecimal escapes in the priority identifier, optional whitespace, and rejection of priority-like text inside strings, functions, non-trailing values, or an escaped exclamation mark.

The implementation audit traced declaration parsing through stylesheet rules, inline styles, presentation hints, and the shared property decoder. `decodeCSSPropertyName` preserves the case of custom properties while normalizing ordinary property names; `stripCSSImportantDeclaration` decodes the trailing priority identifier and checks that the preceding value ends at a top-level token boundary. No source change was made because the inspected behavior matches the added cases.

Status: **Regression-authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been run.

Next L937: audit custom-property declaration storage and substitution boundaries, including case-sensitive names, nested fallback functions, missing/cyclic references, and ensuring invalid substitutions do not leak partially expanded values into other declarations. Keep tests consolidated in `engine_viewport_test.go`.


## Planned workstream — L953: foreignObject foreign-content integration

Positive-sized `foreignObject` is currently an explicit unsupported gap. The renderer has SVG geometry/bounds support but no HTML fragment layout/raster backend. Do not add SVG-only fake children or claim viewport clipping while foreign content is not painted.

The next stage must establish a bounded XHTML fragment tree, a documented CSS/layout subset, transformed viewport clipping/compositing, legacy `clip:auto` and `clip:rect()` integration, and strict node/depth/text/style/image/surface budgets. The minimum test matrix must include block and inline content, nested SVG content, x/y/width/height geometry, CSS dimensions, transforms, clipping, opacity, malformed markup, and resource-limit rejection. Keep regressions in existing viewport/render test files. Full browser-equivalent HTML/CSS remains out of scope unless separately planned.

Exit gate: deterministic positive-size XHTML content renders within the foreignObject viewport; zero-size viewports remain empty; malformed and oversized inputs fail safely; local Go tests/vet and independent browser comparisons are recorded. Until these gates pass, positive-sized foreignObject remains unsupported.


## L953 progress — ordered foreignObject fragment capture

The XML node model now retains ordered text and child-element parts under SVG foreignObject, preserving namespace identity for XHTML and nested SVG descendants. Aggregate fragment character data is limited to 1 MiB, in addition to the existing XML depth/count and input limits. Grouped tests cover interleaved text/elements, nested namespace identity, and budget rejection.

This remains parser groundwork. No HTML error recovery, CSS layout, text shaping, paint, or positive-size foreignObject rendering is implemented. Evidence: **Authored — unverified**; tests and formatting/build checks have not run.

Next L954: introduce a bounded XHTML-only layout tree and deterministic initial block/inline formatting model, retaining explicit unsupported behavior for positive-size foreignObject until raster output and viewport compositing are ready.


## L954 progress — bounded XHTML layout-tree foundation

A namespace-aware layout tree builder now consumes ordered foreignObject content. It preserves text/element order, classifies a small block/inline subset, retains allowlisted inline style declarations, and treats nested SVG as an atomic item for later integration. Budgets cover item count, depth, style declaration count, and style attribute bytes. Active/embedding elements and unsupported namespaces are rejected. Tests were added to the existing viewport test file.

No CSS cascade, box layout, line breaking, text shaping, painting, or positive-size foreignObject rendering is implemented. Evidence: **Authored — unverified**; tests and build checks have not run.

Next L955: deterministic block/inline box construction and bounded text-run wrapping. Keep renderer activation gated until raster composition and transformed viewport clipping are implemented and tested.


## L955 progress — deterministic foreignObject box layout

A first layout pass now creates block boxes and text lines from the bounded XHTML tree, with ordinary whitespace collapsing, pre/pre-wrap line breaks, deterministic provisional text measurement, and line wrapping. A restricted absolute-length parser supports px/in/cm/mm/pt/pc and bounded margin/padding values. Layout lines and overall extents have hard limits.

The text metric is provisional and is not font shaping. CSS cascade, full inline formatting, percentage/em/rem units, nested SVG painting, and pixel output remain unimplemented. Positive-size foreignObject remains explicitly unsupported. Tests have been added but not executed; evidence **Authored — unverified**.


## L956 — inline foreignObject text metrics and inheritance (2026-12-17)

Inline XHTML descendants now participate in the provisional text metric inheritance pass. font-size and white-space overrides are resolved for inline nodes, inherited by nested inline descendants, and applied when estimating text advances and line wrapping. Unsupported inline metric values fail closed instead of being silently ignored. The metric remains deliberately provisional: this is not font shaping, font fallback, CSS cascade, bidi, or browser-equivalent inline formatting.

Grouped regressions were added to the existing engine_viewport_test.go for nested inline font-size inheritance and rejection of unsupported inline em lengths. No new test file was created. Positive-size foreignObject remains unsupported by the renderer; this change only improves the bounded layout model.

Evidence: **Authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent browser comparison has been run.

Next L957: correct inline whitespace token handling across adjacent text nodes and nested inline boundaries (including leading/trailing collapsible whitespace, tabs, and explicit pre/pre-wrap line breaks). Add grouped layout tests; retain the positive-size renderer gate until nested SVG integration, raster composition, transformed viewport clipping, opacity, and resource budgets are validated.


## L957 — foreignObject cross-node whitespace handling (2026-12-17)

The provisional inline formatter now carries pending collapsible whitespace across adjacent text nodes and nested inline descendants, preventing duplicated spaces at markup boundaries and discarding collapsible leading/trailing whitespace at the formatting-context edges. Block boundaries terminate pending collapsed whitespace. Preserved white-space modes retain literal spaces and tabs; tab advance is estimated as four provisional character cells, and pre-wrap applies wrapping to preserved content. Explicit pre/pre-wrap newline handling remains line-oriented and is still not a full CSS Text implementation.

Grouped regressions were added to engine_viewport_test.go for cross-node whitespace collapse, preserved pre whitespace, tab advance, and pre-wrap wrapping. No new test file was created. Evidence: **Authored — unverified**. Positive-size foreignObject remains unsupported by the renderer.

Next L958: correct whitespace and line-break edge cases for empty lines, repeated explicit newlines, and wrapping at collapsible spaces; then continue box height/overflow and bounded nested-SVG surface integration.


## L958 — explicit line-break and empty-line accounting (2026-12-17)

The provisional foreignObject formatter now distinguishes forced pre/pre-wrap line breaks from soft wrapping. Repeated and trailing explicit newlines produce empty line boxes instead of being silently discarded. Every emitted line, including an empty line, is charged against the configured line budget and fails with ErrDocumentTooComplex when exceeded. Soft wrapping at a pending collapsible space continues to discard the separator at the start of the next line.

Grouped regressions were added to engine_viewport_test.go for repeated/trailing pre newlines, soft-wrap whitespace, and explicit-newline budget exhaustion. Evidence: **Authored — unverified**. This is still a provisional text-flow model, not full CSS Text conformance; positive-sized foreignObject remains unsupported.

Next L959: define bounded content-height/overflow clipping semantics and verify nested block flow height accounting before implementing nested SVG raster surfaces.


## L959 — bounded box height and overflow clip geometry (2026-12-17)

The bounded foreignObject layout model now distinguishes computed content height from an explicit CSS height. A fixed height controls the box's content height while descendants retain their intrinsic layout positions; overflow:hidden records a padding-box clip rectangle for a future compositor, while overflow:visible remains the default. Unsupported overflow modes fail closed. Nested block flow now advances the parent cursor to the child's flow end, including its bottom margin.

Grouped regressions were added to engine_viewport_test.go for fixed-height clipping metadata and nested block bottom-margin flow. Important limitation: clip geometry is recorded but is not yet consumed by the SVG raster renderer, so this is not end-to-end overflow clipping support. Evidence: **Authored — unverified**. Positive-sized foreignObject remains unsupported.

Next L960: add clip intersection for nested overflow-hidden boxes and viewport bounds, then connect those clip regions to nested SVG raster-surface compositing.


## L960 — nested overflow clip intersection (2026-12-17)

The layout tree now carries an effective clip rectangle for each box. The root clip starts at the foreignObject viewport; each overflow:hidden box intersects its padding-box clip with the inherited clip, and descendants inherit that intersection. Empty intersections are represented as zero-area rectangles. This is bounded clip metadata only: the raster renderer still does not apply it to pixels.

Grouped tests cover nested clip intersection and viewport clip inheritance. Evidence: **Authored — unverified**. Positive-sized foreignObject remains unsupported.

Next L961: validate clip-coordinate propagation across transforms and connect effective clips to the raster/compositing path without relaxing renderer gating.


## L961 — affine foreignObject clip coordinate mapping (2026-12-17)

Added a bounded affine mapping helper that transforms all four corners of an effective clip rectangle into a quadrilateral. It deliberately does not collapse rotated or skewed clips into an axis-aligned bounding box, which would over-expand the clip. Non-finite transforms, negative extents, and coordinate overflow are rejected.

Grouped tests cover quarter-turn rotation and invalid geometry. This helper is not yet wired into the foreignObject renderer or a polygon clipper; it establishes a lossless coordinate representation for subsequent compositor integration. Evidence: **Authored — unverified**. Positive-sized foreignObject remains unsupported.

Next L962: add convex polygon intersection for inherited clip polygons, then pass the resulting device-space clip path to raster compositing.


## L962 plan — convex foreignObject clip intersection (2026-12-17)

L961 established lossless affine mapping of each foreignObject overflow clip rectangle to a four-corner polygon. L962 will add bounded convex-polygon intersection so nested transformed overflow clips can be combined without widening rotated or skewed regions to axis-aligned bounds.

1. Implement Sutherland–Hodgman clipping for finite convex polygons, accepting either winding direction and preserving the exact intersection boundary within floating-point arithmetic.
2. Reject malformed/non-finite vertices and bound polygon vertex growth; represent disjoint or zero-area intersections as an empty polygon.
3. Add grouped geometry tests in the existing `engine_viewport_test.go`: overlapping rectangles, rotated/skewed intersections, reversed winding, containment, disjoint regions, edge-touching, invalid coordinates, and vertex-budget rejection.
4. Keep the result as geometry metadata only. Do not enable positive-size foreignObject rendering until the polygon can be consumed by a pixel clip/compositor and nested SVG surfaces, opacity, and resource budgets are integrated.
5. Record this increment as authored/unverified until Go tests, formatting, compilation, vet, and independent browser comparison actually run.

Exit gate for L962: deterministic bounded intersection of nested affine clip polygons, with no AABB expansion and no renderer-support claim. Next L963 will connect the resulting device-space polygon to a bounded raster clip mask/compositor, still keeping renderer activation gated.


## L962 progress — bounded convex foreignObject clip intersection (2026-12-17)

Added Sutherland–Hodgman intersection for finite convex clip polygons. Both clockwise and counter-clockwise winding are accepted; malformed/non-convex input, non-finite coordinates, area/cross-product overflow, and excessive input vertex counts are rejected. Intersection output is bounded to 32 vertices, adjacent duplicate points are collapsed, and disjoint, edge-only, or zero-area results are represented as empty. The operation preserves transformed polygon edges and does not replace them with an axis-aligned bounding box.

Grouped regressions were added to the existing `engine_viewport_test.go` for overlap, containment, reversed winding, disjoint regions, edge touching, rotated diamond intersection, non-finite input, non-convex input, and vertex-budget rejection. The helper is geometry groundwork only; it is not yet connected to raster clipping or positive-size foreignObject rendering.

Evidence: **Authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or independent browser comparison has run.

Next L963: carry the intersected device-space polygon into a bounded raster clip mask/compositor, validating pixel-center inclusion, transformed nested clips, empty-region short-circuiting, and allocation budgets. Keep positive-size foreignObject renderer activation disabled until nested SVG surface composition and opacity are also integrated.


## L963 progress — bounded raster clip mask groundwork (2026-12-17)

Added pixel-center rasterization for convex device-space clip polygons into `image.Alpha`. The candidate mask rectangle is clipped to the destination surface bounds before allocation; empty/disjoint bounds return an empty mask without consuming the pixel budget. Mask storage is charged through the existing render-scoped `temporarySurfaceBudget.reservePixels` mechanism and returned with an idempotent release callback. Added in-place mask application for premultiplied RGBA surfaces by multiplying all four channels by mask coverage.

Grouped regressions in `engine_viewport_test.go` cover rectangular mask pixels, rotated diamond clipping against destination bounds, allocation-budget rejection, empty-region zero-allocation behavior, and premultiplied RGBA masking. This is still a reusable raster primitive: it is not yet wired into foreignObject painting or nested SVG surface composition, and it does not provide antialiased edge coverage.

Evidence: **Authored — unverified**. Go tests, gofmt, compilation, vet, fuzzing, and browser comparison have not run.

Next L964: add deterministic antialiased edge coverage (or a documented pixel-center policy if the renderer's raster contract requires binary clips), then wire inherited foreignObject clip polygons into the bounded surface compositor. Preserve allocation accounting and keep positive-size foreignObject rendering disabled until XHTML painting, nested SVG composition, and opacity are end-to-end validated.


## L964 plan — antialiased convex foreignObject clip masks (2026-12-17)

L963 established a bounded binary pixel-center mask primitive. L964 will improve edge fidelity with deterministic fixed-grid supersampling while preserving the existing allocation budget and destination-bound clipping.

1. Use a fixed 4×4 subpixel grid per destination pixel and convert the covered-sample count to 8-bit alpha with deterministic rounding.
2. Keep interior pixels fully covered, exterior pixels transparent, and edge pixels partially covered; support either polygon winding.
3. Preserve strict finite/convex validation, surface-bound clamping, empty-region short-circuiting, and temporary-pixel budget accounting.
4. Add grouped tests to engine_viewport_test.go for exact full/empty coverage, a slanted edge's fractional coverage, winding invariance, and budget/release behavior.
5. Keep this as a raster primitive only. Do not activate positive-size foreignObject rendering until polygon propagation, nested SVG surface composition, XHTML painting, and opacity are connected end to end.

Exit gate: deterministic antialiased masks with bounded allocations and no renderer-support overclaim. Evidence remains authored/unverified until Go tests, gofmt, compilation, vet, and browser comparison run. Next L965: integrate the mask with a narrowly scoped compositor boundary and trace inherited clip polygons through nested layout boxes.


## L964 progress — deterministic antialiased clip-mask coverage (2026-12-17)

Replaced binary pixel-center classification with a fixed 4×4 subpixel sampling grid. Each mask pixel now stores rounded 8-bit coverage from the 16 sample positions, producing deterministic partial alpha along slanted polygon edges while preserving fully covered interiors and transparent exteriors. Polygon winding remains orientation-independent. Existing surface-bound clamping, empty-region fast paths, and render-scoped temporary-pixel accounting are retained.

Grouped tests in engine_viewport_test.go cover fractional edge coverage, full/empty samples, reversed-winding equivalence, transformed polygon bounds, and release of reserved pixels. A pre-existing transformed-mask fixture was also corrected so its expected outside pixel is genuinely outside the diamond.

Evidence: **Authored — unverified**. Go tests, gofmt, compilation, vet, fuzzing, and browser comparison have not run. The mask is still a standalone raster primitive; it is not yet connected to foreignObject painting or nested SVG surface composition, and positive-size foreignObject rendering remains disabled.

Next L965: define a compositor boundary that applies inherited clip masks to a bounded intermediate surface, then trace clip polygons through nested foreignObject layout boxes without enabling incomplete XHTML rendering.


## L965 progress — bounded clip compositor boundary (2026-12-17)

Added a narrowly scoped compositor helper for an already-rendered intermediate RGBA surface. It rasterizes the supplied device-space convex polygon against destination bounds using the L964 antialiased mask, clears intermediate pixels outside the mask (including pixels beyond the mask's own bounds), then composites the clipped layer using validated group opacity. The temporary mask is released on every return path. Invalid opacity and nil surfaces fail explicitly; opacity zero is a no-op. The helper documents that the intermediate surface is consumed/mutated and that its caller owns the surface allocation/release lifecycle.

Grouped regressions in engine_viewport_test.go cover clearing pixels outside mask bounds, clipping plus group opacity, release of mask budget after composition, and rejection of invalid opacity values. This is a reusable compositor boundary, not yet called by the foreignObject rendering path; XHTML painting, nested SVG composition, and inherited polygon propagation remain incomplete.

Evidence: **Authored — unverified**. No Go tests, gofmt, compilation, vet, fuzzing, or browser comparison have run. Positive-size foreignObject rendering remains disabled.

Next L966: connect inherited clip geometry from foreignObject layout boxes to this compositor boundary, define a bounded intermediate-surface allocation owner, and test nested clip intersections. Do not enable positive-size rendering until XHTML paint and nested SVG composition are complete.


## L966 plan — propagate layout clips into device-space composition (2026-12-17)

L965 added a compositor boundary but no layout-to-compositor bridge. L966 will add a bounded bridge without enabling XHTML painting:

1. Convert each `foreignLayoutBox` effective overflow clip rectangle into a device-space quadrilateral using the supplied finite transform.
2. Intersect that quadrilateral with an optional inherited device-space convex polygon, preserving rotated/skewed edges rather than replacing them with an AABB.
3. Expose a budget-owned intermediate RGBA surface allocation helper backed by the existing `temporarySurfaceBudget.allocate`; callers receive an idempotent release callback.
4. Add grouped tests for transformed clip propagation, nested clip intersection, empty intersections, invalid transforms, and surface allocation/release.
5. Keep positive-size foreignObject rendering disabled. This bridge does not implement XHTML painting or nested SVG content rendering.

Exit gate: layout clip propagation and intermediate surface ownership are independently testable, bounded, and explicit. Evidence remains authored/unverified until Go tests, gofmt, compilation, vet, and browser comparison run. Next L967: connect these primitives to the foreignObject traversal only after paint operations and nested SVG surfaces have a complete implementation contract.


## L966 progress — layout clip propagation and surface ownership (2026-12-17)

Added `foreignLayoutBoxDeviceClip`, which resolves a layout box's accumulated effective overflow rectangle through a finite device transform and intersects it with an optional inherited device-space convex polygon. It retains transformed quadrilateral edges and delegates intersection to the bounded convex polygon clipper; zero-area and disjoint clips return an empty result. Added `allocateForeignLayoutSurface`, a small ownership boundary backed by the render-scoped temporary surface budget and returning the existing idempotent release callback.

Grouped tests in `engine_viewport_test.go` cover transformed clip propagation with inherited intersection, disjoint/zero-area clips, invalid transforms, and intermediate-surface budget accounting/release. This is still plumbing only: no XHTML paint traversal or nested SVG rendering was enabled.

Evidence: **Authored — unverified**. Go tests, gofmt, compilation, vet, fuzzing, and browser comparison have not run. Positive-size foreignObject rendering remains disabled.

Next L967: inspect and specify the XHTML paint-operation model and nested SVG surface contract, then connect the layout/compositor helpers only to fully implemented operations. Preserve explicit surface ownership and fail closed for unsupported nested SVG elements.

## L967 plan — foreignObject paint-operation contract and nested SVG surface boundary (2026-12-17)

L966 completed the geometry/compositor plumbing, but it did not paint XHTML. L967 defines the smallest auditable bridge from the bounded layout tree to raster work without enabling positive-size foreignObject prematurely.

1. Define an ordered, bounded paint-operation representation for layout boxes and text runs. Preserve source order, local CSS-pixel geometry, inherited text metrics, and the existing viewport/effective-clip chain.
2. Separate box background painting, text-run painting, and nested-SVG surface operations. A paint operation must not silently discard unsupported content; unsupported operations return an explicit error.
3. Define nested SVG as an isolated render item with an explicit source node, viewport dimensions, transform mapping, and shared render-scoped surface budget. Do not render nested SVG directly into the parent destination before clipping/opacity is applied.
4. Keep operation count and aggregate geometry bounded by the existing layout-node, line, extent, and temporary-surface budgets. Validate all coordinates before allocation.
5. Add focused tests to engine_viewport_test.go; do not create one test file per helper.
6. Keep positive-size foreignObject returning ErrUnsupportedElement until box/text/nested-SVG painting, transformed viewport clipping, opacity, cleanup, and error rollback are connected end to end.

Exit criteria for L967: deterministic operation order and geometry, explicit unsupported operation behavior, bounded nested-SVG surface contract, and grouped tests. Evidence remains authored — unverified until Go execution and reference-browser comparison. No global SVG coverage percentage is claimed.

L967 progress (2026-12-17): foreign layout nodes now retain their originating XML source nodes, including nested SVG subtree identity. A grouped test in engine_viewport_test.go checks XHTML source identity, nested SVG namespace identity, and retained nested SVG descendants. This is only the source-retention boundary; paint-operation generation and raster integration remain pending. Positive-size foreignObject remains unsupported. Evidence: authored — unverified; no local Go or independent-browser validation is claimed.

L967 progress — ordered layout paint items (2026-12-17): `foreignLayoutBox` now carries an ordered paint-item slice. Layout appends a box operation on box entry, a text-line operation whenever a line is finalized, and a child-box operation at the block child's source position. The aggregate operation count is bounded by a render-layout-wide counter and a fixed ceiling derived from the existing node and line budgets. This preserves block/text interleaving that would be lost by independently traversing `lines` and `children`. A grouped regression covers background-box → inline text → block child → trailing text ordering. These are planning records only; no raster paint is performed and positive-size foreignObject remains unsupported. Evidence: authored — unverified.

L967 follow-up: each `foreignLayoutBox` now also retains its originating XML node and parsed inline-style map. The ordered box paint item therefore carries access to original attributes/namespace identity and the supported style declarations alongside its resolved geometry and clip state. The grouped order regression now asserts that the owning box operation points to the same layout box and that the parsed background-color declaration survives layout. This remains a planning/data-preservation layer, not an active painter.

## L968 progress — bounded XHTML box-background raster primitive (2026-12-17)

Added `paintForeignLayoutBoxBackground`, a standalone paint primitive for the resolved layout box rectangle (content plus padding). It parses the retained `background-color` through the renderer's CSS color parser, transforms the rectangle into a device-space quadrilateral, intersects an optional inherited convex clip, rasterizes deterministic 4×4 coverage through the existing temporary-pixel budget, and blends covered pixels into the destination. The mask reservation is released on every exit after allocation. Invalid geometry/transforms, unsupported color values, nil surfaces, and missing budget fail explicitly; absent background-color and zero-area boxes are no-ops.

Grouped tests in `engine_viewport_test.go` cover interior/outside pixels, inherited clipping, invalid color/transform, and budget release/requirement. This is a callable primitive only: no foreignObject traversal invokes it, text glyphs and nested SVG are still not painted, and group opacity/rollback are not wired end to end. Positive-size foreignObject remains unsupported. Evidence: authored — unverified; Go tests and browser comparison have not run.

L968 follow-up — transactional ordered painter (2026-12-17): added `paintForeignLayoutTree`. It walks each box's `paintItems` in recorded source order, resolves the box's accumulated device-space clip, dispatches box backgrounds, recursively visits child boxes, and returns an explicit unsupported-element error for non-empty text lines or unknown operation kinds. Work is staged into a temporary RGBA surface charged to the shared pixel budget and composited into the caller's destination only after the entire traversal succeeds. This prevents a later unsupported text operation from leaving earlier backgrounds partially painted in the destination. Grouped tests cover nested box background painting, budget release, unsupported-text rollback, unknown operations, and exhausted budgets. The painter remains an isolated helper; the positive-size foreignObject renderer does not invoke it. Evidence: authored — unverified.

L969 groundwork (2026-12-17): extended grouped regression coverage for the existing bounded background primitive with a 90-degree transformed rectangle and translucent CSS color, plus a transactional traversal case that rejects a non-finite accumulated clip before committing staged pixels. These tests are authored but unverified. This increment does not claim text glyph rendering; the current implementation still fails closed on non-empty text paint operations. Next: settle a font source/rasterizer strategy compatible with the dependency and licensing constraints, then carry computed text paint properties through layout before implementing glyph coverage.


## L970 plan — style-preserving XHTML text runs (2026-12-17)

L969 established transformed/translucent box-background regressions and transactional rejection of invalid clips. The next smallest text increment is not glyph rasterization: the current layout model merges text into a single line string, which loses the computed style boundaries of nested inline elements. Resolve that data-model gap before selecting or integrating a glyph rasterizer.

1. Replace the lossy text-line-only payload with a bounded ordered run list. Each run retains its text, resolved font-size, line-height, white-space mode, and supported paint/font declarations from the originating inline node.
2. Preserve source order across text nodes and nested inline descendants, including whitespace collapsing and explicit pre/pre-wrap line breaks. A run boundary must not itself introduce or remove whitespace or alter wrapping.
3. Keep line geometry and line-breaking deterministic under the current provisional advance estimate; clearly label that estimate as layout-only and not font shaping or browser typography.
4. Resolve only a documented allowlist of inherited text properties. Unsupported font-family lists, font-weight/style values, color syntax, text-decoration, writing modes, and shaping features must fail closed or remain explicitly unsupported; do not silently discard declarations that affect pixels.
5. Charge every run against an explicit aggregate run budget in addition to the existing node, line, paint-item, and text-byte limits. Reject non-finite metrics and aggregate extent overflow before raster allocation.
6. Add focused regressions to engine_viewport_test.go for nested inline style inheritance/override, mixed-style source order, whitespace across run boundaries, explicit line breaks, and run-budget exhaustion. Do not add a new test file.
7. Keep non-empty text paint operations unsupported in paintForeignLayoutTree, and keep positive-size foreignObject rendering disabled. L970 is a layout-data contract, not glyph rendering acceptance.

Exit gate: no style information is lost between XHTML parsing and ordered paint operations; tests cover boundaries and budgets. Evidence remains Authored — unverified until local Go checks run. L971 will choose and document a deterministic glyph source/rasterization contract (including licensing, Unicode coverage, fallback, and unsupported-font behavior) before any glyph pixels are emitted. No global SVG coverage percentage is claimed.


## L970 progress — bounded style-preserving XHTML text runs (2026-12-17)

Added a bounded text-run representation to foreignObject layout lines. Adjacent text with identical resolved font-size, line-height, white-space mode, and retained style declarations is coalesced; nested inline style changes start a new run while preserving the concatenated line text and source order. Inherited declarations are snapshotted so later source-map mutation cannot alter already-created paint metadata. Trailing collapsed-space removal now updates both the line string and its final run. Aggregate style-run creation is capped at 16,384 across a layout pass and fails with ErrDocumentTooComplex when exhausted.

Grouped tests were added to engine_viewport_test.go for inherited/overridden style, run coalescing and ordering, style snapshot isolation, trailing-space trimming, and run-budget rejection. This is layout metadata only: provisional character advances are not font shaping, paintForeignLayoutTree still rejects non-empty text operations, and positive-size foreignObject remains unsupported.

Evidence: **Authored — unverified**. No gofmt, go test, compilation, vet, fuzzing, or independent browser comparison has run. Next L971: choose and document a deterministic glyph source/rasterizer contract, including licensing, Unicode coverage, fallback, and unsupported-font behavior, before implementing glyph rasterization.


## L971 progress — font-resolution contract decision (2026-12-17)

Repository inspection confirms the module currently has no font or rasterizer dependency and no existing font.Face integration. Do not silently add a font dependency or claim complete Unicode support based on a bitmap/ASCII fallback. The selected direction is a renderer-owned font-provider boundary with explicit font-family resolution and glyph coverage reporting; the core package should remain independent of a bundled proprietary/system font. A later implementation may offer an optional adapter for a permissively licensed Go font stack, but that dependency and its license must be reviewed separately before adoption.

As the first concrete data-contract step, `font-family` is now retained by the bounded XHTML inline-style parser and copied into immutable text-run style snapshots. A grouped regression verifies that it survives parsing, inheritance, and run creation. This does not resolve a font, measure actual glyph advances, or rasterize pixels. The current provisional half-em advance remains layout-only. Missing glyphs, bidi, shaping, variation axes, font synthesis, and external/system font discovery remain unsupported until a provider contract and deterministic fallback policy are implemented.

Evidence: **Authored — unverified**. Next L972: define the internal font-provider and glyph-result interfaces, including deterministic family matching, glyph-not-found semantics, Unicode scalar handling, bounded glyph dimensions/advance, and fallback order. Keep positive-size foreignObject disabled and text paint fail-closed until a real rasterizer adapter and tests are present.


## L972 progress — bounded glyph provider contract (2026-12-17)

Defined internal `foreignFontProvider` and `foreignFontFace` contracts for deterministic family/style resolution and per-rune glyph/kerning access, without adding a runtime dependency or bundling fonts. Added `foreignGlyphResult` with an alpha mask, exact bounds, and advance, plus validation for finite/nonnegative bounded advance, maximum glyph dimensions, aggregate pixel area, exact mask/bounds agreement, and spacing-only glyphs. `font-family` is retained in style snapshots from L971. Grouped tests cover valid glyphs, spacing glyphs, invalid advances, mask mismatch, missing mask, and dimension/area limits.

This is only an internal contract and validation boundary: no provider implementation, face selection, kerning use, glyph rasterization, baseline placement, or text paint dispatch exists. Unicode scalar validity and fallback iteration remain to be specified before provider calls are wired. Text painting remains fail-closed and positive-size foreignObject remains disabled.

Evidence: **Authored — unverified**. Next: define deterministic family-list parsing and fallback behavior, validate Unicode scalar inputs, bound provider calls and kerning results, and add fake-provider contract tests. Only after those checks should a permissively licensed rasterizer adapter be considered.


## L972 progress — deterministic font-family input and glyph bounds (2026-12-17)

Extended the provider contract groundwork with a bounded font-family-list parser (maximum 16 families). It supports comma-separated bare names and single/double-quoted names, including commas inside quoted names; malformed/empty entries, mixed quoting, control characters, CSS escapes, functions, and URL-like syntax fail closed. Added a Unicode scalar predicate that excludes surrogate code points and values outside the Unicode range. Grouped tests cover quoted/generic family ordering, malformed lists, family-count exhaustion, and valid/invalid scalar boundaries.

The glyph provider contract and glyph-result validation from the preceding increment remain internal and unused by rendering. No real face provider, glyph lookup, fallback loop, shaping, or rasterization has been implemented. The font-family parser does not imply that any named family is installed or available. Text paint remains unsupported and positive-size foreignObject remains disabled.

Evidence: **Authored — unverified**. Next increment: implement provider resolution in declared family order with explicit missing-family vs provider-error behavior; validate every requested rune before provider access; reject non-finite kerning; and test with deterministic fake faces. Do not add a real font dependency until its license and Unicode behavior are reviewed.


## L973 progress — deterministic provider resolution and glyph access (2026-12-17)

Added family-order resolution through the internal font-provider interface. A missing family advances to the next declared family; a provider error aborts rather than silently masking corrupt/unavailable font data; a provider claiming success with a nil face is rejected. Added glyph lookup that validates Unicode scalar values before calling the face and validates returned mask/advance bounds. Added kerning access that rejects invalid scalars and non-finite or excessive adjustments. Grouped fake-provider/fake-face tests cover fallback order, total miss, provider failure, glyph hit/miss, surrogate rejection, valid kerning, and non-finite kerning.

This is still a provider contract, not a production font backend: no system font discovery, font file parser, shaping, glyph rasterizer adapter, or foreignObject text painting is implemented. Fallback is family-level only; per-glyph fallback across multiple faces is not yet connected. Text paint remains fail-closed and positive-size foreignObject remains disabled.

Evidence: **Authored — unverified**. Next L974: define per-glyph fallback behavior across resolved faces and a bounded text-run measurement result (advance plus glyph placements), including kerning only within a single face and explicit missing-glyph policy. Then evaluate an optional permissively licensed rasterizer adapter without changing the core package's dependency policy.


## L974 progress — per-glyph fallback across resolved faces (2026-12-17)

Added `lookupForeignGlyphWithFallback` for an already-resolved, ordered face list. It validates the Unicode scalar before any face call, skips nil faces and missing glyphs, returns the exact winning face index, aborts on provider/face errors, and caps the fallback list at the same 16-family limit. Returning the winning index is intentional: subsequent kerning must use that face only and must never cross face boundaries. Grouped tests cover primary-face hit, CJK glyph fallback, winning-face identity/kerning, total miss, and invalid scalar rejection.

No real font provider or rasterizer is connected. The implementation still has no glyph placement pipeline, baseline/offset model, text-run advance calculation, bidi/shaping, or actual pixel painting. The current fallback contract is code-level groundwork, not a claim of multilingual rendering. Text paint remains fail-closed and positive-size foreignObject remains disabled.

Evidence: **Authored — unverified**. Next: define a bounded glyph-placement/run-measurement structure (origin, advance, face index, mask bounds), check aggregate run advance and placement count, then evaluate and integrate a permissively licensed font rasterizer adapter with license and Unicode coverage documented.


## L975 progress — bounded glyph placement and run measurement (2026-12-17)

Added a bounded single-run measurement routine over the resolved ordered face list. It validates UTF-8 and baseline coordinates, resolves each Unicode scalar through per-glyph fallback, records each glyph's selected face index, local horizontal origin, baseline, and validated raster result, applies kerning only between adjacent glyphs from the same face, and enforces a 16,384 placement/missing-glyph budget plus a finite maximum aggregate advance. Missing glyphs fail by default; callers must explicitly opt into omission, which resets kerning continuity. Grouped tests cover same-face kerning, cross-face kerning isolation, exact origins/advance/baseline, missing-glyph policy, malformed UTF-8, invalid baseline, and placement-budget exhaustion.

This measurement path is not wired into XHTML layout or paint. It does not implement shaping, bidi, grapheme segmentation, vertical text, letter/word spacing, text-anchor, textLength, font metrics/ascent/descent, or actual glyph rasterization. The provider remains abstract and there is no production font backend. Positive-size foreignObject remains disabled and text paint remains fail-closed.

Evidence: **Authored — unverified**. Next L976: inspect the renderer's existing compositing and paint interfaces, then implement a narrow, bounded glyph-mask compositing primitive with transform/clip/opacity semantics and isolated tests. In parallel, evaluate a permissively licensed font backend and document its dependency/license/Unicode trade-offs before adding it.


## L976 progress — transformed glyph-mask compositing primitive (2026-12-17)

Added a standalone glyph-mask compositor that consumes the bounded `foreignGlyphResult`, applies an affine glyph-to-device transform, samples the alpha mask at device-pixel centers, optionally clips in glyph-local coordinates, applies paint opacity, and blends into the destination using the renderer's existing coverage/compositing path. The transformed raster bounds are intersected with the destination before iteration; float bounds are clamped before integer conversion to avoid overflow on extreme transforms. Invalid transforms/opacities and malformed glyph masks are rejected; singular transforms and empty/zero-opacity glyphs are no-ops. Grouped tests cover translation, local clipping, fractional opacity, scaling, and invalid opacity.

This is a low-level primitive only. It is not called by `paintForeignLayoutTree`, does not yet handle text paint/style resolution, text transforms/baselines from XHTML layout, group opacity isolation, clip-path stacks, stroke, color glyphs, hinting, or glyph rasterization. The abstract provider must supply masks. Text paint remains fail-closed and positive-size foreignObject remains disabled.

Evidence: **Authored — unverified**. Next L977: evaluate a concrete permissively licensed Go font rasterizer and its Unicode coverage, add an optional adapter behind `foreignFontFace`, then wire placement origins and baseline offsets into a private offscreen text layer. Keep the feature disabled until end-to-end tests and dependency/license review are complete.


L976 hardening follow-up (2026-12-17): clip bounds are now validated for finite, strictly positive extents before sampling, and local floating-point sample coordinates are checked against glyph bounds before integer conversion. This avoids converting extreme inverse-mapped coordinates to machine integers. Added regressions for NaN clip bounds and very large finite offscreen translations. Evidence remains **Authored — unverified**.


## L977 progress — bounded font-family input and rasterizer assessment (2026-12-17)

The family-list parser now applies a 4 KiB total input bound before rune conversion, validates UTF-8, and caps normalized family names at 256 bytes, retaining the 16-entry family limit. Regression cases are grouped in `engine_viewport_test.go`.

The current backend candidate is `golang.org/x/image`: its SFNT and OpenType packages expose TTF/OTF glyph data and rasterization under BSD-3-Clause licensing. This is not sufficient for browser text conformance: shaping, bidi, system font discovery, and color-glyph coverage are not supplied by this low-level path. More importantly, SFNT documentation warns that parsing is not hardened for malicious/corrupt font data. The dependency is therefore not added to the core, and no backend is enabled. Future integration requires a caller-owned trusted-font registration boundary and strict resource limits before an optional adapter can be accepted.

Text painting remains unsupported; positive-size foreignObject remains disabled. Evidence: **Authored — unverified**. Next L978: specify and test the trusted font-resource boundary, including immutable font bytes, maximum source size, face lifetime/concurrency, and failure atomicity; only then prototype an opt-in adapter.


## L978 progress — trusted font resource boundary (2026-12-17)

Added an internal snapshot helper for explicitly supplied font resources. It limits the set to 16 entries, each source to 8 MiB and the aggregate to 16 MiB; normalizes family/weight/style descriptors; rejects duplicate descriptors; and copies byte slices to prevent caller mutation from changing a render-scoped resource. Grouped regressions cover bounds, descriptor errors, duplicates, and source-byte ownership.

The helper intentionally does not parse font data or expose a public registration API. The candidate SFNT parser documents both the need for immutable backing bytes and that it is not hardened against malicious/corrupt input. Any future adapter must remain explicit opt-in, consume only the bounded snapshot, pin its parser version, and prove malformed-input failure atomicity before use. Text paint remains unsupported and positive-size foreignObject remains disabled. Evidence: **Authored — unverified**.


## L979 progress — opt-in font rasterizer prototype (2026-12-17)

Created the isolated `adapters/ximage` module using `golang.org/x/image v0.49.0`. The adapter's explicit `OpenTrusted` API owns an immutable source copy, serializes access to the rasterizer, returns detached glyph alpha masks, and checks font-source, point-size, DPI, and glyph-raster bounds. Grouped tests exercise the bundled Go Regular font, detached mask ownership, kerning, invalid inputs, and face closure.

The upstream parser warns that it is not hardened against malicious/corrupt font input. This adapter is strictly for application-trusted bytes; its resource checks are not a security sandbox. The adapter remains separate from the root module and is not integrated with foreignObject rendering. Evidence: **Authored — unverified**.

Toolchain note: the optional adapter is pinned to an upstream release declaring Go 1.26.0; this is isolated to its nested module. The core module remains at Go 1.23.0.


## L980 progress — public font bridge (2026-12-17)

Introduced public font resource/glyph/face/provider contracts and a narrow adapter from the public face interface to the existing internal glyph interface. The optional x/image module now implements those contracts, snapshots registered source bytes, performs deterministic exact descriptor lookup, returns fresh caller-owned faces, and releases provider snapshots on Close. Existing grouped tests cover bridge conversion, kerning, missing resources, nil face/provider handling, provider snapshot isolation, duplicate descriptors, and lifecycle.

The bridge is not yet attached to Render options or foreignObject paint. No text-rendering conformance claim is made. Evidence: **Authored — unverified**.


## L981 progress — Render-scoped provider lifecycle (2026-12-17)

Added `Options.FontProvider` and attached the public-to-internal provider bridge to the render's shared resource budget. Faces returned by the provider are registered for reverse-order cleanup at the end of Render, with close errors propagated; the provider remains caller-owned. Grouped tests cover ownership, idempotence, cleanup errors, and the new option.

The SVG foreignObject traversal is not yet connected to this provider, so this is lifecycle plumbing rather than text-rendering conformance. Positive-size foreignObject continues to fail closed. Evidence: **Authored — unverified**.


## L982 progress — glyph-backed text paint primitive (2026-12-17)

Added text-line painting to the foreignObject staging traversal. It resolves each run's explicit family and descriptors from the configured provider, uses the bounded glyph measurement path, applies supported text color, and composites glyph masks through the existing affine/clip code. Errors abort the staged paint without changing the destination. Tests are authored for painted output and failure atomicity.

The SVG traversal still rejects positive-size foreignObject before it calls the layout or paint tree; the primitive is not yet end-to-end reachable. Font-size adaptation and complex shaping remain unsupported. Evidence: **Authored — unverified**.

L982 follow-up: text-line painting now resolves the declared font-family list in order and supplies all available faces to per-glyph lookup, allowing missing glyphs to fall through to later registered families. The grouped paint test exercises an unavailable first family followed by a matching second family. Still authored and unverified; outer positive-size foreignObject traversal remains fail-closed.


## L986 implementation progress — fixed-viewport flow bounds (2026-12-17)

The nested SVG replaced-content item now validates its XHTML flow coordinates before it enters the paint plan. Its x/y position and computed flow end must be finite and non-negative, and the end of the fixed viewport must remain within the existing one-million-CSS-pixel layout extent. This prevents a bounded individual viewport from accumulating an unbounded downstream flow position. Oversized fixed dimensions and aggregate flow overflow have grouped regressions in `engine_viewport_test.go`.

This is still a layout-safety increment only. The ordered painter deliberately rejects `foreignPaintNestedSVG`; no delegated SVG pixels are produced and no end-to-end nested SVG support is claimed. Evidence: **Authored — unverified**.

## L987 plan — transactional nested SVG paint delegation (2026-12-17)

The next increment connects the existing nested SVG paint item to the ordinary SVG traversal without bypassing foreignObject's transaction boundary.

1. Extend the foreign layout painter with a narrowly scoped nested-SVG delegate callback; keep ordinary box/text traversal independent of SVG renderer internals.
2. Delegate the original retained SVG source node through `renderNode`, reusing the active document ID map, gradients/patterns, use/clip reference stacks, inherited SVG style, and the same render-scoped temporary-surface budget.
3. Compose the XHTML flow position with the foreignObject device transform exactly once. Let the ordinary nested-SVG viewport/viewBox code own its internal coordinate mapping; do not pre-apply a second viewBox transform.
4. Render each nested SVG into a budget-owned intermediate layer, intersect its transformed viewport with the inherited XHTML/foreignObject clip, and composite into the foreignObject staging layer only after delegated traversal succeeds.
5. Preserve mixed-content paint order: earlier text/boxes, nested SVG, and later text/boxes must remain in the original ordered item sequence.
6. Reject unsupported nested SVG sizing, invalid transforms, unresolved resources, reference cycles, and allocation failures without committing partial foreignObject pixels. Release every temporary surface and preserve font-face cleanup.
7. Add grouped tests to `engine_viewport_test.go` for viewBox mapping, x/y placement in mixed content, inherited style, local IDs/gradients, clip intersection, use-reference cycles, and rollback after a delegated failure. Do not create a new test file.

Exit criteria: nested SVG delegation is reachable from positive-size foreignObject rendering, its viewport mapping is applied once, mixed-content ordering is pixel-verified, and every failure leaves the caller destination unchanged. Evidence remains authored — unverified until local Go execution and independent browser comparison. No global SVG coverage percentage is claimed.
