# Incremental Development Progress

Last updated: 2026-12-20

## Working rules

- Work directly on `main`; do not create development branches or pull requests.
- Prioritize SVG 1.1 static-rendering semantics and track SVG 2 additions separately.
- Keep tests grouped by module in existing test files; avoid one-feature-per-file proliferation.
- Track implementation, regression authoring, formatting/compilation, runtime execution, independent-renderer comparison, and acceptance separately.
- Investigate concrete GitHub Actions failures promptly. Do not weaken workflows or describe queued/skipped checks as passing.

## Current plan status

| Workstream | Status | Progress / acceptance |
|---|---|---|
| Pattern paint servers | Implementation and regression inventory substantially complete | Formal acceptance pending local tests, specification review, and independent-renderer comparison; see `PATTERN_ACCEPTANCE.md`. |
| SVG 1.1 static clause audit | Ongoing; `SVG11_STATIC_CLAUSE_LEDGER.md` reconciled through L2258 | Keep SVG 1.1 static-rendering clauses distinct from SVG 2 / Filter Effects Level 1 additions; implementation, authored, executed, compared, and accepted evidence remain separate. |
| Filter Effects | Active; affine Lighting kernel-lattice path integrated, acceptance pending | Production Diffuse/Specular dispatch uses the affine lattice, input/output resampling, lattice Sobel normals, and transformed light evaluation. Omitted-unit spacing resolves to one active raster-pixel step per transformed primitive axis; verify SVG 1.1 pixel-center/origin and affine edge semantics against an independent renderer. Filter arithmetic L2204 and all Go runtime evidence remain pending. See `FILTER_LIGHTING_PLAN.md` L38–L40 and ledger L2232–L2233. |
| foreignObject bounded XHTML | Partial implementation | Not browser-equivalent HTML/CSS; preserve explicit bounded semantics and fail-closed unsupported cases. |
| Text layout and font abstraction | Planned major workstream | See `TEXT_LAYOUT_PLAN.md`; do not claim complete SVG text support. |
| SVG protocol coverage goal | Ongoing; 100% is a target, not a measured current result | No global percentage until a complete clause denominator and exclusions are fixed. |
| Local Go validation | URI helper micro-check only; repository validation unverified | Go 1.23.2 standalone URI identity helper check passed its expected boundary matrix. Repository gofmt, compile, focused/full tests, vet, race/resource checks remain unverified. |
| GitHub Actions | Exact latest main HEAD pending; no jobs exposed | Push run #17948 (`50556588718`) targets `cc44ddc1570bdce0e3c3ba873a9f854ac0456ce5` and remains pending with zero jobs. Run #17945 (`50556419971`) is queued without a runner or logs. No Test/Vet evidence; do not infer pass/failure from queue state. |

## Latest increments

### L1723 — selected-font pair kerning in layout

- Follow-up boundary hardening: collapsed whitespace and explicit line breaks reset the previous-glyph pair; spaces and tabs cannot carry kerning context into the next visible character. Added a regression with deliberately large `A ` and ` V` kerning values to prove no cross-space adjustment is applied.

- Added same-face pair kerning for adjacent characters within one text node, using the configured font fallback chain.
- Kerning participates in both soft-wrap candidate width and accumulated line width; tabs and line starts reset pair application.
- Added a custom-font regression: `A` + `V` advances 10px each with -4px kerning and must fit a 16px line.
- Scope excludes cross-inline shaping, ligatures, and complex-script shaping.
- Implementation: 100% for scoped path; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1722 — selected-font glyph advances in layout

- Replaced fixed half-em advances for normal text and whitespace with explicit-size glyph advances from the render-scoped font fallback chain when configured.
- Missing glyphs contribute zero advance consistently with the current painter omission behavior; half-em remains the no-provider fallback.
- Tab remains a separate 2em approximation; shaping/kerning and CSS tab-size are not claimed.
- Added a grouped regression using custom non-half-em advances for letters and space.
- Implementation: 100% for scoped path; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1721 — pre-wrap whitespace across font-size boundaries

- Added an adjacent-inline regression with a 16px preserved separator and 24px following text.
- Checks line content, advances, and each line's text-run font-size ownership.
- Scope is the existing approximate layout width model, not glyph-accurate shaping.
- Existing implementation path: 100% for the focused case; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1720 — consecutive whitespace and normal-to-pre-wrap transition

- Added tests for consecutive preserved spaces and tabs under constrained `pre-wrap`, checking both resulting lines and deterministic advances.
- Added a `normal` to `pre-wrap` adjacent-inline transition test, ensuring the collapsed separator remains the wrap boundary.
- All tests remain grouped in `engine_viewport_test.go`.
- Existing implementation path: 100% for covered cases; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1718 — foreignObject pre-wrap opportunities across inline nodes

- Added grouped tests where a preserved space or tab is emitted by a separate adjacent inline span and still triggers a soft wrap for following content.
- Checks line text and the tab-expanded width; all cases remain in `engine_viewport_test.go`.
- Existing implementation path: 100% for covered cases; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1717 — foreignObject pre-wrap whitespace across inline modes

- Prevented a following `normal` inline run from trimming a preserved trailing space owned by a preceding `pre-wrap` run.
- Trimming now consults the final text run's computed white-space mode.
- Added a grouped adjacent-inline regression checking preserved text, width, and run ownership.
- Implementation: 100%; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1716 — foreignObject pre-wrap soft wrap opportunities

- `pre-wrap` no longer breaks an unbreakable word at arbitrary character boundaries to fit the line width.
- Preserved spaces/tabs act as soft-wrap opportunities; wrapping after a separator retains that whitespace in the preceding line.
- Grouped regression tests cover an overflowing unbreakable word and a preserved-space wrap in `engine_viewport_test.go`.
- Implementation: 100%; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1715 — foreignObject nowrap soft-wrapping behavior

- Added a behavioral contrast: `normal` collapses spaces and wraps at a whitespace opportunity; `nowrap` collapses spaces but suppresses soft wrapping.
- Grouped regression is in `engine_viewport_test.go`.
- Behavior implementation: 100% (existing code path); regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1714 — foreignObject white-space CSS-wide keywords

- `inherit` and `unset` retain the parent computed white-space mode; `initial` resets it to `normal`.
- CSS-wide keyword matching trims surrounding whitespace and ignores ASCII case.
- The SVG-host inherited-property walk now trims values before recognizing CSS-wide keywords.
- Grouped tests cover padded and mixed-case values on XHTML nodes and across root SVG, intermediate group, and foreignObject host inheritance in `engine_viewport_test.go`.
- Implementation: 100%; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1713 — foreignObject white-space keyword normalization

- Normalize case and surrounding whitespace for supported CSS white-space keywords in both XHTML descendant styles and inherited SVG host styles.
- Store the normalized computed value for downstream layout.
- Grouped regression coverage in engine_viewport_test.go exercises all five supported values.
- Implementation: 100%; regression authoring: 100%; runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.

### L1712 — XHTML line breaks in foreignObject

- Added a dedicated internal line-break node for XHTML `<br>`.
- Forced breaks work in nested inline wrappers and preserve leading, consecutive, and trailing empty lines.
- The break's computed font and line-height metrics contribute to the line box it terminates.
- `display:none` suppresses the break; malformed non-empty `br` and unsupported non-inline display fail explicitly.
- Production source: `engine.go`.
- Grouped regression tests: `engine_viewport_test.go` cover nested, leading, consecutive, trailing, hidden, malformed, and own-metric cases.
- Clause record: `SVG11_STATIC_CLAUSE_LEDGER.md`, L1712.

Progress for L1712:
- Implementation: 100% (source committed).
- Regression authoring: 100% (source committed; expanded cases).
- Runtime execution: 0% (not run).
- Independent renderer comparison: 0% (not run).
- Acceptance: 0% (pending validation).

## Next actions

1. Resolve Lighting L8 from SVG 1.1 §15.14: define the primitive-coordinate kernel lattice, pixel-center/origin mapping, resample input alpha to the lattice, apply the normative Sobel edge/corner tables there, and resample the lighting field back. Validate fractional origins, affine rotation/shear/reflection, anisotropic kernel units, and filterRes interaction before changing production code.
2. Obtain an actual runner-backed or local Go execution environment for the current main HEAD. Run focused Filter Effects tests, `go test ./...`, `go vet ./...`, and race tests; do not add more source-only test cases until this validation gate is cleared.
3. Compare Lighting and Filter arithmetic fixtures against an independent SVG renderer; keep implementation, regression authoring, execution, comparison, and acceptance as separate progress measures.
4. Continue the SVG 1.1 clause audit from L2232 onward, reconciling every candidate gap against existing source and grouped tests before implementing it.
5. Keep Filter Effects tests in `filter_test.go`; keep related tests in existing module files and avoid one-feature-per-file proliferation.
6. Inspect the latest Actions run after each main update. If jobs start, inspect failed step logs and fix reproduced defects; queued/cancelled runs with no jobs are infrastructure blockage, not code failures or passes.



### L1724 — fallback-face kerning boundary and advance validation

- Validate that the accumulated line advance plus pair adjustment is finite and non-negative.
- Add a regression where adjacent glyphs resolve to different faces in the declared fallback chain; no cross-face kerning may be applied.
- Scope remains pair kerning, not full shaping. Runtime execution: 0%; independent renderer comparison: 0%; acceptance: 0%.


## 2026-12-19 — L1735 SVG 1.1 presentation-attribute applicability

- Added grouped protocol regressions in engine_viewport_test.go for the SVG 1.1 Appendix M.2 element set and selected property-specific applies-to rules.
- Explicitly distinguishes SVG 1.1 kerning from SVG 2 font-kerning, and verifies namespace gating plus clip/filter/lighting/stop/flood/marker applicability.
- No production behavior change was needed; the audit converts the current mapping contract into regression coverage.
- **Progress:** audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed to main; tests have not been executed in this environment.


## 2026-12-19 — L1736 SVG gradient href/XLink precedence

- Added a grouped regression in `gradient_test.go` for SVG 2 gradient `href` precedence over legacy `xlink:href`.
- Verifies modern href wins over conflicting XLink, XLink is used only when modern href is absent, and an empty-but-present modern href suppresses legacy fallback.
- Existing production resolver already branches on attribute presence; this increment adds protocol regression coverage without changing runtime behavior.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed to `main`; tests have not been executed in this environment.


## 2026-12-19 — L1737 Gradient currentColor in nested use instances

- Added an end-to-end regression to `gradient_test.go` for gradients declared inside a referenced `<g>` subtree.
- Two `<use>` instances provide different inherited `color` values; `stop-color="currentColor"` must resolve independently for each instance.
- No production change claimed; this increment adds targeted coverage for the existing use-instance style recomputation path.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed to `main`; tests have not been executed in this environment.


## 2026-12-19 — L1738 Gradient custom-property isolation across Use instances

- Added an end-to-end regression in `gradient_test.go` for `var(--instance-paint)` used by gradient stops inside a referenced group.
- Two `<use>` hosts provide distinct custom-property values; each rendered instance must retain its own value without leaking into the other.
- Existing renderer state includes use-host custom-property fallback scopes; this increment adds observable regression coverage without asserting an unverified production fix.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed to `main`; tests have not been executed in this environment.


## 2026-12-19 — L1739 Gradient custom-property inheritance through nested Use

- Added `TestGradientCustomPropertyFlowsThroughNestedUseInstances` to `gradient_test.go`.
- The SVG fixture has two nested `<use>` levels. The outer hosts set different `--instance-paint` values; the inner referenced leaf renders a gradient stop that consumes the inherited variable.
- Expected red/blue pixel samples verify that each nested instance retains the correct outer host scope.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; runtime not executed.


## 2026-12-19 — L1740 Gradient href inherited-stop scope in nested Use

- Added `TestGradientHrefInheritedStopsUseConsumingNestedUseScope` to the existing `gradient_test.go`.
- The derived gradient inherits stops through `href`; inherited stops consume `var(--instance-paint, #00ff00)` in a leaf rendered through two `<use>` levels.
- Two outer hosts provide distinct values; red/blue pixel expectations distinguish correct consuming-instance evaluation from template fallback and cross-instance leakage.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; not executed locally.


## 2026-12-19 — L1741 Nested Use override for href-inherited gradient stops

- Added `TestGradientHrefInheritedStopNestedUseHostOverridesOuterProperty` to the existing `gradient_test.go`.
- The derived gradient inherits template stops through `href`; the inner `<use>` declares green `--instance-paint`, overriding red and blue declarations on the two outer hosts.
- Both output regions are expected to be green, covering nearest-host precedence across nested Use and gradient-template inheritance.
- Existing tests cover missing-variable fallback and invalid computed values directly; cyclic-variable coverage remains an explicit audit item.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; not executed locally.


## 2026-12-19 — L1742 Nested var() fallback in inherited gradient stops

- Added `TestGradientHrefInheritedStopNestedVarFallbackUsesInstanceScope` to `gradient_test.go`.
- The derived gradient inherits template stops through `href`; its stop variable resolves through a nested fallback chain, with different inner fallback values on sibling outer `<use>` hosts.
- Expected red/blue pixels verify per-instance fallback resolution through nested Use boundaries and the gradient template chain.
- Existing `TestGradientCustomPropertyCaseAndCycleFallback` already covers self-cycle fallback at the reference site; this increment extends coverage to the inherited-stop instance path.
- **Progress:** protocol audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; not executed locally.


## 2026-12-19 — L1743 Escaped CSS var() function identifiers

- Identified a parser gap: `resolveCSSVariablesWithStack` matched only literal `var(` and did not recognize valid escaped CSS function identifiers.
- Added `cssVarFunctionTokenAt` in `engine.go`; it scans identifier escapes and delegates decoding to the existing `decodeCSSPropertyName` before recognizing the `var` function.
- Added `TestGradientStopRecognizesEscapedVarFunctionIdentifier` to the existing `gradient_test.go`, covering `v\\61 r(--paint)` in gradient stop paint.
- This increment includes a production parser change and a focused regression; no new files.
- **Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; test not executed.


## 2026-12-19 — L1744 CSS comments in var() parsing

- Updated balanced `var()` scanning to ignore parentheses inside CSS comments and argument parsing to remove comments before custom-property name/fallback parsing.
- Reused the existing `stripCSSComments` helper; removed a temporary duplicate helper during source review.
- Updated computed-value substitution to discard comments outside quoted strings in custom-property values.
- Added `TestGradientVarCommentsDoNotCorruptArgumentsOrValues` in the existing `gradient_test.go`.
- **Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; Go tests not executed.


## 2026-12-19 — L1745 CSS var() function-token boundary

- Audited `cssVarFunctionTokenAt`: the byte-wise scanner could recognize the `var` suffix inside a longer CSS function identifier such as `myvar(--paint)`, although CSS tokenization treats the whole spelling as one function token.
- Added identifier-boundary validation, including comments immediately preceding the candidate because CSS comments are removed before tokenization.
- Added `TestCSSVarFunctionRequiresIdentifierBoundary` to the existing `gradient_test.go`; no new test file.
- **Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; Go tests not executed.


## 2026-12-19 — L1746 CSS var() component-value block nesting

- Extended balanced var() function scanning and fallback-comma detection to track CSS parentheses, square-bracket blocks, and curly-brace blocks independently.
- Closing tokens only close a matching top-level block; a mismatched close token inside a nested block no longer terminates the outer var() function.
- Added TestCSSVarBalancedComponentValueBlocks and TestCSSVarClosingParenInsideComponentBlockDoesNotEndFunction to the existing gradient_test.go; no new test file.
- **Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to main; Go tests not executed.


## 2026-12-19 — L1747 CSS custom-property dependency cycles

- Added a bounded dependency-graph preflight for custom properties before substitution; chains beyond the resolver's supported depth are treated as invalid rather than assumed acyclic. It traverses references in both primary values and fallback branches, and detects cycles independent of which fallback would be selected during substitution.
- A cyclic custom property now becomes invalid at computed-value time; fallback is selected at the consuming var() reference rather than allowing an internal fallback to make a cyclic property appear valid.
- Added TestCSSVarCycleFallbackDoesNotBreakDependencyCycle, TestCSSVarCycleInFallbackDependencyInvalidatesProperty, TestCSSVarAcyclicFallbackDependencyRemainsValid, and TestCSSVarDependencyCycleBeyondGraphDepthLimitIsInvalid to existing gradient_test.go.
- **Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to main; Go tests not executed.


### L1747 scope correction — inherited computed custom properties

A follow-up source audit found that dependency traversal must preserve the element where a custom-property value was computed. Inherited custom properties carry computed values and must not be rebound against descendant declarations. Added source-node tracking to custom-property lookup and cycle detection, and added TestCSSCustomPropertyInheritedValueKeepsDefinitionScope to gradient_test.go.


## 2026-12-19 — L1748 CSS custom-property CSS-wide keywords

- Added focused checks for custom-property `inherit`, `unset`, `initial`, and `revert` behavior.
- Verified inherited keywords obtain the ancestor's computed custom-property value, while `initial` and author-origin `revert` resolve to the guaranteed-invalid value in the current author-only cascade model.
- Verified `unset` with no inherited declaration activates the consuming var() fallback.
- Added TestCSSCustomPropertyWideKeywordSemantics and TestCSSCustomPropertyUnsetWithoutInheritedValueUsesFallback to existing gradient_test.go.
- `revert-layer` still needs stylesheet-layer integration coverage; source behavior is present but not marked fully validated.
- **Progress:** source audit 100%; implementation audit 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.


### L1748 follow-up — revert-layer stylesheet integration

- Added TestCSSCustomPropertyRevertLayerUsesPreviousLayer using two actual parsed stylesheet cascade layers. The winning later-layer `revert-layer` declaration must reveal the previous layer's custom-property value.
- This closes the previously noted stylesheet-layer integration test gap at source/test-authoring level. Runtime execution remains pending.


### L1749 — nested and important cascade-layer rollback cases

- Added TestCSSCustomPropertyRevertLayerInNestedLayers to verify rollback between sibling sublayers nested under a parent layer.
- Added TestCSSCustomPropertyImportantRevertLayerUsesReverseLayerOrder to verify important declarations use reversed layer precedence and rollback exposes the next eligible important layer.
- Tests remain consolidated in gradient_test.go. Runtime execution remains pending.


### L1750 — unlayered, anonymous-layer, and origin rollback distinctions

- Added TestCSSCustomPropertyRevertLayerFromUnlayeredStyleRevealsLastLayer: inline unlayered `revert-layer` rolls back unlayered author declarations and exposes the last named layer.
- Added TestCSSCustomPropertyRevertDoesNotExposeLowerAuthorLayer: author-origin `revert` does not incorrectly fall through to a lower-priority author layer; with user/UA origins unmodeled, the custom property becomes guaranteed-invalid.
- Added TestCSSCustomPropertyRevertLayerAcrossAnonymousLayers: separate anonymous layers remain distinct rollback units.
- Tests remain in gradient_test.go. Runtime execution remains pending.


### L1751 — fallback dependency graph with available primary values

- Added TestCSSVarFallbackDependencyCreatesCycleEvenWhenPrimaryExists: a self-reference inside an otherwise-unused fallback still participates in the custom-property dependency graph and invalidates the property.
- Added TestCSSVarUnusedAcyclicFallbackDependencyDoesNotInvalidateProperty: an unused but acyclic fallback dependency does not invalidate the primary computed value.
- Both cases are consolidated in gradient_test.go. Runtime execution remains pending.


### L1752 — nested fallback component values and repeated substitution

- Added TestCSSVarMultipleSubstitutionsPreserveNestedFallbackComponents: checks multiple var() substitutions in one value and preserves nested functional fallback content.
- Added TestCSSVarFallbackCommaInsideNestedFunctionIsNotArgumentSeparator: checks commas inside nested functions are not mistaken for the top-level var() fallback separator.
- Both regression cases stay in gradient_test.go. Runtime execution remains pending.


### L1753 — initial SVG media-type evaluation

- Implemented deterministic handling for exact `@media all` and `@media screen` blocks in the SVG screen-rendering context; matching blocks recurse through the existing stylesheet parser and preserve the active cascade layer.
- Exact `@media print` and unsupported/compound feature queries remain inactive rather than being treated as matching.
- Added four regression tests in gradient_test.go: screen/all activation, print exclusion, conservative feature-query handling without viewport data, and layer preservation through media nesting.
- Runtime execution and browser comparison remain pending; this is partial media-query support, not full Media Queries conformance.


### L1754 — media-query lists and modifiers

- Extended the restricted SVG media evaluator to support comma-separated query lists with OR semantics.
- Added media-type modifiers: `only screen`, `only print`, `not print`, `not screen`, and corresponding supported-type behavior.
- Unknown media types and feature expressions remain non-matching; compound feature evaluation is still not implemented.
- Added three focused tests to gradient_test.go for OR semantics, modifiers/unsupported forms, and actual stylesheet application through a matching list member.
- Runtime tests and browser comparison remain pending.


## 2026-12-19 — CSS declaration curly-block checkpoint

Implemented balanced curly-brace component-value tracking in CSS declaration parsing, including declaration boundary detection, property/value colon detection, and `!important` recognition. Added three grouped regressions in `gradient_test.go`. Source and test changes are committed to `main`; execution and independent-renderer comparison have not been performed. Do not count this slice as accepted conformance yet.


## L1763 — CSS identifier unescaped code-point validation (2026-12-19)

The CSS property/custom-property identifier decoder previously rejected whitespace and selected delimiters but accepted several other punctuation characters directly. CSS identifier syntax permits name code points (hyphen, underscore, ASCII letters/digits, and non-ASCII code points) and requires punctuation to be escaped. The decoder now uses the existing `isCSSIdentByte` predicate for unescaped code points while retaining its CSS escape decoding path. Added grouped regressions to `gradient_test.go` for invalid unescaped punctuation and valid escaped exclamation/comma characters.

**Progress:** source audit 100%; implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1764 — CSS escaped delimiters and EOF recovery audit (2026-12-19)

Audited CSS declaration splitting, property/value boundary detection, and malformed-input recovery. Escaped punctuation is skipped as token content rather than treated as a declaration separator; an escaped colon in a custom-property name is decoded only after the declaration boundary is identified. Unterminated strings recover at a raw newline and the next declaration separator, while an unclosed component-value block at EOF is rejected by the balanced-value check. Added grouped regression coverage in the existing `gradient_test.go` for escaped semicolon/colon handling, preservation of following declarations, newline recovery, and EOF rejection. This checkpoint records verified parser behavior and test authoring; no additional parser change was warranted by this audit.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: tests committed directly to `main`; runtime-unverified.


## L1765 — CSS comment token boundaries and EOF (2026-12-19)

Audited comment removal in CSS declaration preprocessing. Added regression cases proving that comment-like text inside quoted strings is preserved, escaped slash/star delimiters do not begin comments, ordinary comments are removed without injecting whitespace between adjacent value tokens, and an unterminated comment consumes the remainder of the stylesheet while leaving preceding declarations intact. Tests are grouped in the existing `gradient_test.go`; no parser implementation change was required by this focused audit.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: tests committed directly to `main`; runtime-unverified.


## L1766 — CSS var() nested fallback tokens and escaped names (2026-12-19)

Extended the CSS custom-property boundary audit with grouped regressions for commas inside quoted fallback tokens, commas nested in functions, nested fallback functions, and matching CSS-escaped custom-property names between declarations and var() references. The cases are kept in the existing `gradient_test.go`. No implementation change was justified by this focused source audit.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: tests committed directly to `main`; runtime-unverified.


## L1767 — custom-property important cascade and inheritance (2026-12-19)

Audited the author cascade path for custom properties, including declaration-level `!important`, stylesheet-versus-inline precedence, and inheritance after local declarations are considered. Added grouped regression coverage for stylesheet-important over inline-normal, inline-important over same unlayered stylesheet-important, and a child's normal local declaration overriding an inherited important ancestor value. Existing inheritance-scope and CSS-wide keyword tests remain complementary. Tests stay in `gradient_test.go`; this audit found no confirmed implementation defect requiring a parser change.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: tests committed directly to `main`; runtime-unverified.


## L1768 — SVG presentation hints and custom-property scope (2026-12-19)

Audited the boundary between SVG presentation attributes and author CSS declarations, including computed-value substitution for `var()` inside a presentation attribute. Added grouped regressions confirming that a matching stylesheet declaration outranks the presentation hint and that a presentation attribute's variable reference resolves against the declaring element's local custom-property environment. Existing `<use>` instance isolation and nested inheritance tests remain in place. Tests are kept in `gradient_test.go`; no implementation change was required by this focused audit.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: tests committed directly to `main`; runtime-unverified.


## L1769 — stylesheet cascade on SVG Use hosts (2026-12-19)

Audited the `<use>` instance rendering path, including per-instance custom-property fallback scopes, nested Use propagation, referenced-root cloning, and context paint setup. Existing regression coverage already exercises direct inline-host isolation, nested Use inheritance, inherited gradient stops, and currentColor context. Added a focused rendered regression where stylesheet selectors assign distinct custom properties to two `<use>` hosts; the referenced gradient instances must resolve each host's computed value independently. No implementation change was indicated by this source audit.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: test committed directly to `main`; runtime-unverified.


## L1770 — SVG CSS selector tree and structural matching (2026-12-19)

Audited selector matching used by SVG style rules, focusing on document-root detection, descendant/child/adjacent/general-sibling combinators, and structural/logical pseudo-classes (`:root`, `:first-child`, `:last-child`, `:nth-child()`, `:is()`, `:where()`, and `:not()`). The `<use>` render path clones the referenced root while retaining source-tree parent/child links; descendants are evaluated against their source-tree relationships. This pass did not establish a sufficiently certain conformance defect in the shadow-tree selector boundary to justify changing that behavior. Added a concentrated selector-matching regression matrix in `gradient_test.go` covering root, ancestry, sibling order, and logical pseudo-classes. No implementation change.

**Progress:** source audit 100%; implementation change not required; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: tests committed directly to `main`; runtime-unverified.


## L1779 — CSS selector parser and boundary traversal budget (2026-12-19)

- Added `parseCSSSelectorWithinBudget`; selector source bytes are debited while scanning, including bytes consumed by CSS escapes and quoted strings. The public/internal convenience parser retains a bounded default budget.
- Routed `matchCSSSelectorWithinBudget` through the budget-aware parser so nested selector matching cannot obtain a fresh parser budget.
- Shadow-boundary ancestor checks now debit the same mutable selector-evaluation budget and fail closed when it is exhausted.
- Added grouped regressions to the existing `gradient_test.go` for long selector input, escaped-identifier scanning, boundary-walk exhaustion, and successful matching with sufficient budget. No new test file.
- Scope is deliberately limited: this increment does not yet meter every helper used by specificity parsing, `:nth-child(An+B of S)` selector-list splitting, or every CSS pseudo-argument pre-scan. Those remain explicit follow-up audit targets.

**Progress:** source audit 100% for the identified parser and boundary paths; implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1780 — nested CSS selector-list scanning budget (2026-12-19)

- Added `splitCSSSelectorListWithinBudget` to charge selector-list scanning per inspected byte, including escaped and quoted token bytes.
- The convenience selector-list splitter now applies the same bounded default policy; budgeted matching paths pass their existing mutable budget into nested list splitting.
- Routed filtered `:nth-child(An+B of S)`, relative `:has()` selector-list evaluation, and nested `:is()` / `:where()` / `:not()` evaluation through the budget-aware splitter. Relative `:has()` selector parsing and its shadow-boundary ancestor checks now also debit the shared budget.
- Added grouped regressions in `gradient_test.go` for large selector-list exhaustion, escaped and quoted token scanning, nested `:is()` shared-budget exhaustion/success, and relative `:has()` selector parsing. No new test file.
- Remaining audit targets include specificity recursion and pseudo-argument scanning before nested list splitting; those are not claimed covered by this increment.

**Progress:** source audit 100% for the listed selector-list call paths; implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1781 — CSS pseudo-class argument scan budget (2026-12-19)

- Added `parseCSSPseudoAtWithinBudget`; pseudo-class name and argument scans debit the caller's shared budget per inspected byte, including bytes consumed by CSS string and identifier escapes.
- Kept `parseCSSPseudoAt` as a bounded convenience wrapper; budgeted compound-selector matching now uses the shared-budget parser.
- Added grouped regressions in `gradient_test.go` for long nested pseudo arguments, escaped pseudo arguments, and successful parsing with sufficient budget. No new test file.
- Specificity-only recursive parsing still uses convenience paths and remains a follow-up item; this increment does not claim full specificity recursion accounting.

**Progress:** source audit 100% for budgeted compound pseudo parsing; implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1782 — CSS specificity recursion budget (2026-12-19)

- Added `cssSpecificityWithinBudget`, `cssCompoundSpecificityWithinBudget`, and `cssMaxSpecificityWithinBudget`; selector parsing, compound scanning, selector-list splitting, and nested specificity calculations now debit one shared budget.
- Routed nested `:is()`, `:not()`, `:where()`, and filtered `:nth-child(An+B of S)` specificity calculations through the budget-aware path.
- Added `cssHasMaxSpecificityWithinBudget` so relative `:has()` specificity list parsing and nested selector specificity share the same budget; the budget-aware compound specificity path uses it.
- Added grouped regressions in `gradient_test.go` for deep nested logical pseudo-classes, large selector lists, and valid specificity calculation. No new test file.
- Remaining: audit helper work inside attribute parsing, nth-expression parsing and `:has()` pseudo detection; those helpers still have internal scans that are not individually debited. Runtime and renderer validation remain outstanding.

**Progress:** source audit 100% for specificity entry points and recursive logical-pseudo paths addressed here; implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1783 — CSS specificity helper scan accounting (2026-12-19)

- Added a budget-aware nth-expression parser entry point; specificity evaluation charges nth-expression source bytes before parsing.
- Attribute selector scanning is now charged by the full selector span before attribute parsing, rather than only charging the opening bracket.
- Added budget-aware `:has()` pseudo detection for specificity analysis, charging the scanned source and rejecting over-budget/depth-exceeded inputs.
- Added grouped regressions in `gradient_test.go` for attribute selector, nth-expression, and pseudo-detection budget behavior.
- The attribute parser and nth-clause splitter still use legacy helper implementations after the enclosing source span has been charged. Further decomposition into byte-by-byte budget-aware helpers may be warranted if those helpers gain additional nested parsing.

**Progress:** implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1784 — CSS decoding and pseudo-validation budgets (2026-12-19)

- Added budget-aware CSS identifier and string decoding entry points; decoding work now debits the caller-provided budget instead of silently performing a second unmetered pass.
- Specificity calculation uses budget-aware identifier decoding for ID/class/type selector components.
- `:lang()` and `:dir()` pseudo argument validation now charges the argument scan after the pseudo parser has isolated it.
- Added grouped regressions in `gradient_test.go` for identifier decoding, string decoding, and lang/dir pseudo validation exhaustion.
- Attribute parsing remains protected by the enclosing attribute source-span charge introduced in L1783; its individual token decoding helpers are not yet all threaded with the same budget pointer.

**Progress:** implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1785 — shared budgets through CSS attribute decoding (2026-12-19)

- Added `decodeCSSNamespaceNameWithinBudget` and `decodeCSSIdentifierTokenWithinBudget`.
- Added `parseCSSAttributeFlagsWithinBudget`; namespace names, quoted string values, and unquoted identifier values now use budget-aware decoding helpers.
- Routed compound specificity attribute parsing through the same active budget pointer, instead of invoking the standalone unbudgeted convenience parser.
- Added grouped regressions in `gradient_test.go` for normal attribute decoding, namespace/value budget exhaustion, and escaped attribute values.
- The attribute parser currently charges its complete source span and then charges nested decoding spans as well. This is conservative accounting (some bytes are charged more than once), not an exact single-pass byte counter; future refinement can avoid double charging while preserving bounded work.

**Progress:** implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1786 — CSS escape boundary regressions (2026-12-19)

- Added grouped attribute-decoding cases for hexadecimal escapes with terminators, escaped quotes, and escaped identifier characters.
- Added rejection cases for incomplete, overlong, and newline escapes.
- Corrected the L1784 identifier escape fixture so it uses a single CSS backslash in the Go raw string rather than testing an escaped backslash followed by digits.
- This pass is a regression-fixture and boundary audit; it does not yet remove the conservative double charging documented in L1785.

**Progress:** regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1787 — remove duplicate attribute budget debit (2026-12-19)

- Attribute parsing now charges the complete attribute selector source span once to the caller's shared budget.
- Nested namespace, identifier, and string decoding use a bounded local allowance sized to that already-charged source span. This prevents the previous repeated deductions from consuming the caller budget multiple times for the same bytes, while bounding the internal decode passes by the attribute source length.
- Removed the extra pre-charge in compound specificity; the attribute parser owns the single caller-budget debit.
- Repaired the escape-boundary test literals for hexadecimal escapes, escaped quotes, and escaped identifier characters.
- The local allowance is intentionally a per-attribute work bound, not a claim that internal scans are a single physical pass. Escape consumer scans are bounded by the same finite source slice.

**Progress:** implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1788 — budget CSS attribute pre-scan (2026-12-19)

- Added `cssAttributeSelectorEndWithinBudget`; it charges the opening bracket, each inspected byte, and bytes consumed by CSS string/identifier escapes against the supplied budget.
- Kept `cssAttributeSelectorEnd` as a compatibility wrapper with a local source-length budget.
- Compound specificity now uses the budget-aware boundary scanner before parsing the attribute selector, so pre-scan work cannot bypass the shared traversal budget.
- Added `TestCSSAttributeSelectorScanBudget` in `gradient_test.go` for budget exhaustion and valid escaped-boundary handling.

**Progress:** implementation authored 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.

## L1820 — Marker cascade with CSS-wide keywords after var() substitution

- Added two grouped regressions to the existing `marker_test.go`.
- A stylesheet `marker-start: var(--marker-value)` declaration in a named layer resolves an inline custom property to `revert-layer`; rollback must use the Marker declaration's original stylesheet layer and reveal the lower layer.
- An invalid `var()` substitution computes to the inherited value for this inherited Marker property; it must not incorrectly expose a lower-priority stylesheet layer.
- No new test file was created.

**Progress:** source audit 100%; regression authoring 100%; implementation change not indicated by source review; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.

## L1821 — Marker shorthand var() substitution and longhand rollback

- Added `computedMarkerProperty` to resolve Marker longhand candidate streams with the shared CSS custom-property resolver while retaining the winning declaration's cascade metadata.
- A substituted `revert-layer` now rolls back the layer that supplied the Marker shorthand/longhand declaration; an invalid substitution computes to `unset` and follows inherited Marker behavior.
- Added grouped regressions in the existing `marker_test.go`: shorthand rollback and invalid substitution are checked across `marker-start`, `marker-mid`, and `marker-end`.
- No new test file was created.

**Progress:** implementation authored 100%; regression authoring 100%; source-level review 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.

### L1821 clarification

The Marker computed-value resolver already existed in `marker.go`; L1821 does not introduce a second resolver or duplicate the implementation. The increment adds shorthand-specific regressions against the existing resolver, including all three longhands. A transient duplicate declaration was removed before proceeding. Runtime execution remains 0%.

## L1822 — Marker shorthand/longhand mixed cascade ordering

- Added grouped cases to the existing marker_test.go for shorthand and longhand declarations in both source orders.
- Verified expected per-longhand outcomes for marker-start, marker-mid, and marker-end, including a later shorthand overriding an earlier longhand and a later longhand overriding a shorthand.
- Added inline-versus-stylesheet combinations in both directions to exercise inline shorthand and longhand participation in the same candidate stream.
- No production code change was made: the source audit found that markerCascadeCandidates already combines shorthand and longhand candidates, while cssCascadeCandidateWins compares declaration order after importance, layer, specificity, and rule order.

**Progress:** source audit 100%; regression authoring 100%; implementation change not indicated by source review; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1823 — Important Marker shorthand/longhand cascade

- Added grouped regressions in marker_test.go for important shorthand versus normal longhand, important longhand versus normal shorthand, and declaration-order ties between important declarations.
- Added named-layer reversal checks: earlier named layers outrank later named layers for important declarations.
- Added layered-important versus unlayered-important combinations across shorthand and longhand. Named-layer important declarations correctly outrank unlayered important declarations.
- No production change was made: the existing candidate comparator and layer-rank construction already encode importance and reversed important-layer order.

**Progress:** source audit 100%; regression authoring 100%; implementation change not indicated by source review; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1823 — Important Marker shorthand/longhand cascade

- Added grouped regressions in marker_test.go for important shorthand versus normal longhand, important longhand versus normal shorthand, and declaration-order ties between important declarations.
- Added named-layer reversal checks: earlier named layers outrank later named layers for important declarations.
- Added layered-important versus unlayered-important combinations across shorthand and longhand. Named-layer important declarations correctly outrank unlayered important declarations.
- No production change was made: the existing candidate comparator and layer-rank construction already encode importance and reversed important-layer order.

**Progress:** source audit 100%; regression authoring 100%; implementation change not indicated by source review; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1824 — Nested and anonymous Marker cascade layers

- Added grouped tests in the existing marker_test.go for nested sibling layers in normal and important cascades.
- Covered parent-layer declarations against nested-layer declarations: normal declarations in a nested layer outrank the parent layer; important declarations reverse that relationship.
- Added anonymous-layer cases for source-order precedence, important-layer reversal, anonymous important versus unlayered important, and unlayered normal versus anonymous normal.
- Source review confirms the layer parser creates distinct paths for nested layers and unique internal names for anonymous layers; cascade candidates retain those identities and layer ranks.
- No production change was made in this increment. Runtime execution and independent conformance comparison remain pending.

**Progress:** source audit 100%; regression authoring 100%; implementation change not indicated by source review; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1825 — Marker cascade across multiple stylesheet elements

- Added grouped regressions for later stylesheet declarations, named-layer order shared across separate style elements, and repeated named-layer merging.
- Verified expected ordering cases for normal and important declarations, including that the first occurrence establishes named-layer order.
- Added inline-important comparison against declarations distributed across multiple style elements.
- Added shorthand/longhand source-order cases split across separate style elements.
- Source audit confirms collectCSSRules walks style elements in document order while retaining shared layer-order registries; repeated named layers reuse their existing identity.
- No production change was made. Runtime execution and independent-renderer comparison remain pending.

**Progress:** source audit 100%; regression authoring 100%; implementation change not indicated by source review; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1826 — Marker specified-value validation before cascade

- Added a Marker-specific grammar gate shared by marker-start, marker-mid, marker-end, and the marker shorthand candidate stream.
- Invalid static values are discarded before cascade winner selection, so an invalid high-priority shorthand/longhand declaration cannot mask a lower-priority valid declaration.
- CSS-wide keywords remain valid; var() values are deferred to computed-value substitution, where an invalid winning substitution computes as unset and does not reveal a lower declaration.
- Added grouped tests for invalid longhand, invalid shorthand, invalid important shorthand, valid none, invalid inline shorthand, URL forms, malformed URL forms, CSS-wide keywords, and deferred var() behavior.
- This increment changes production candidate filtering in engine.go. Runtime execution and independent-renderer comparison remain pending.

**Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1827 — Marker var() token boundaries and shorthand CSS-wide expansion

- Tightened Marker value validation: var() is accepted only when it is a complete function value with a valid custom-property name and balanced arguments; arbitrary substrings, identifier suffixes, and trailing tokens are rejected.
- Added URL grammar cases for quoted and whitespace-surrounded fragment references, plus malformed URL and trailing-token cases.
- Added shorthand CSS-wide keyword coverage across marker-start, marker-mid, and marker-end for inherit, unset, initial, revert, and revert-layer.
- Production validation and grouped regression tests are committed. Runtime execution and independent-renderer comparison remain pending.

**Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.
- Additional boundary check: empty custom-property names such as `var(--)` are rejected; regression coverage includes this malformed reference.

## L1828 — Nested Marker var() fallback and cycle handling

- Audited the shared custom-property resolver used by computed Marker longhands. It recursively resolves nested fallback expressions and checks dependency cycles before accepting a custom-property value.
- Added grouped regressions for a custom property whose value uses a nested URL fallback, nested fallback functions in a Marker declaration, and cyclic custom-property references with a safe outer fallback.
- No resolver production change was made in this increment; tests target the existing shared implementation.
- Runtime execution and independent-renderer comparison remain pending.

**Progress:** source audit 100%; implementation change 0% (existing resolver reused); regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.

## L1829 — Marker URL fragment escaping and Unicode identifiers

- Reused the shared CSS `url()` tokenizer and SVG fragment decoder; no duplicate parser was introduced.
- Added Marker-focused cases for quoted URL whitespace, percent-encoded UTF-8, CSS hexadecimal escapes, literal plus, encoded slash, malformed percent escapes, invalid UTF-8, empty fragments, external documents, trailing tokens, and unterminated quotes.
- Added a render-level regression proving a percent-encoded Unicode Marker ID resolves to the intended Marker.
- Runtime test execution and independent browser comparison remain pending.

**Progress:** parser audit 100%; new production changes 0% (shared implementation reused); regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%. Status: committed directly to main; runtime-unverified.


## L1859 — Inherited nested var() fallback and nested at-rule recovery

- Added render regressions for nested `var()` fallback chains resolving inherited custom properties.
- Added a defining-context assertion: an inherited custom property retains the fallback result computed at its declaration element, despite a descendant override.
- Added direct `collectCSSRules` tests for inactive media subtrees, malformed nested layer names, valid nested-layer recovery, stable outer layer ordering, and stray-brace recovery after a nested media block.
- No production change was made; the existing custom-property resolver and stylesheet parser are being tested before changing behavior.
- Tests are consolidated in the existing `svg2image_test.go`; no new test file was added.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0% (no defect established yet); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1860 — Custom-property fallback dependency cycles and escaped tokens

- Added render-level regression for a dependency cycle hidden inside a fallback branch while the primary referenced property is available.
- Added a fallback-only cycle regression to verify the consumer's outer fallback is used when the custom property becomes guaranteed-invalid.
- Added escaped `var` function-name and escaped custom-property-name coverage.
- Added comments around `var()` arguments to exercise comment removal and token boundaries.
- No production change was made; the existing dependency-graph traversal and CSS identifier decoder are under conformance test.
- Tests remain consolidated in `svg2image_test.go`.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0% (no defect established yet); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1861 — var() token boundaries and nested-comma fallback

- Added coverage for identifier suffix false positives (`myvar()`) and quoted var-like text.
- Added nested function comma preservation in fallback arguments and nested fallback substitution.
- Added empty fallback behavior for a paint property.
- No production change was made; the token scanner and argument parser are being tested before changing implementation.
- Tests remain consolidated in `svg2image_test.go`.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0% (no defect established yet); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1862 — var() delimiter and recursion boundaries

- Added balanced-delimiter tests covering nested blocks, escapes, strings, and comments.
- Added mismatched delimiter and unterminated comment rejection coverage.
- Added a 66-level nested fallback input to exercise the resolver's recursion guard.
- No production change was made; test-first verification remains in place.
- Tests remain consolidated in `svg2image_test.go`.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1863 — comments and escaped var() function identifiers

- Added ten token-boundary regressions for comment elision and CSS hexadecimal escapes, including the distinction between non-hex continuation and a consumed hexadecimal digit.
- Fixed token assembly to elide comments and preserve complete CSS escape sequences before identifier decoding.
- The fix is source-audited but not runtime-verified; Go tests and browser comparison remain pending.
- Tests remain consolidated in `svg2image_test.go`.

**Progress:** source audit 100%; regression authoring 100%; implementation change 100% (source change committed, runtime unverified); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1864 — escaped custom properties and computed inheritance

- Added five resolver regressions covering escaped custom-property definitions/references, escaped `var()` inside stored values, comments combined with escapes, parent-computed inheritance, and escaped dependency-cycle detection.
- No production change was made: the current source paths already decode custom-property names and retain the defining node for inherited computed values; this stage adds targeted regression protection.
- Tests remain consolidated in `svg2image_test.go`.
 
**Progress:** source audit 100%; regression authoring 100%; implementation change 0% (no new defect established); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1865 — custom-property dependency graph boundaries

- Added four regressions: mutual cycles, cycles in fallback branches, quoted/commented false dependencies, and a long acyclic chain at the recursion guard.
- No implementation change was justified by the source audit; this stage locks down current graph semantics.
- Tests remain consolidated in `svg2image_test.go`.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1866 — custom-property CSS-wide keywords and cascade

- Added seven rendering cases covering `unset`, `inherit`, `initial`, `revert`, keyword case-insensitivity, named-layer `revert-layer`, and important layer ordering.
- Source review found existing branches for the tested behavior; no production edit was justified.
- Updated the roadmap, incremental log, and protocol coverage ledger.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Runtime-unverified.


## L1867 — custom-property importance, inline cascade, and invalid winners

- Added nine end-to-end rendering cases for cascade precedence and computed-value behavior.
- Verified source-level ordering: importance precedes inline status; inline status precedes layer/specificity; later declarations break remaining ties.
- No production change was justified by this audit.
- Synchronized the roadmap and protocol coverage ledger.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Runtime-unverified.


## L1868 — inherited custom-property computed-value context

- Added seven end-to-end cases covering ancestor stylesheet declarations, descendants, siblings, invalid inherited values, `inherit`, `unset`, and child-local dependency resolution.
- Confirmed the resolver carries the defining node alongside an inherited custom-property value.
- No implementation change was justified by the current source audit.
- Updated the roadmap and protocol coverage ledger.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Runtime-unverified.


## L1869 — custom-property inheritance into SVG <use> instances

- Added end-to-end pixel-equivalence coverage for a custom property declared on the `<use>` host and consumed by a referenced rectangle's `rx`/`ry` declarations.
- Added a sibling-instance isolation case: two instances of the same referenced geometry receive different custom-property values and must match equivalent expanded geometry independently.
- Tests are grouped in the existing `svg2image_test.go`; no new test file or production change was made.
- This increment audits only custom-property propagation through the `<use>` instance tree; it does not claim complete shadow-tree styling conformance.

**Progress:** source audit 100% for the targeted inheritance path; regression authoring 100%; implementation change 0% (no defect established); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1870 — inherited custom properties on the <use> host

- Added an end-to-end pixel-equivalence case: an ancestor <g> defines `--corner`, the <use> host inherits it, and the referenced rectangle consumes it through `var(--corner)` for `rx`/`ry`.
- Kept the regression in `svg2image_test.go`; no new test file or production change was made.
- Source-level reasoning follows the existing `styleFor` inheritance into the <use> renderer, but runtime behavior remains unverified.

**Progress:** source audit 100% for the targeted inheritance path; regression authoring 100%; implementation change 0% (no defect established); runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1871 — nested <use> custom-property scopes

- Added pixel-equivalence coverage for an outer <use> host's custom property flowing through a referenced group to a nested <use>.
- Added a nested inner-host override case and compare both rendered instances against equivalent expanded rectangles.
- Kept all tests in `svg2image_test.go`; no production change was made without a demonstrated defect.

**Progress:** source audit 100% for the targeted nested inheritance/override paths; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1872 — recursive <use> reference termination

- Added a self-referencing group fixture with visible geometry before and after the recursive child <use>.
- Compared its output pixel-for-pixel against the equivalent expanded, non-recursive SVG to verify cycle termination and sibling preservation.
- Kept the regression in `svg2image_test.go`; no production change was made because the inspected renderer already guards active reference IDs.

**Progress:** source audit 100% for direct self-reference guard; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Status: committed directly to `main`; runtime-unverified.


## L1873 — mutual <use> cycle termination

- Added a two-group reference cycle (A → B → A).
- The expected scene contains the rectangle from A and circle from B, with the recursive edge omitted.
- Compared full raster output pixel-for-pixel against that expected scene.
- Test is grouped in `svg2image_test.go`; no production change was justified by the source audit.

**Progress:** source audit 100%; regression authoring 100%; implementation change 0%; runtime execution 0%; independent-browser comparison 0%; acceptance pending.


## L1874 — acyclic <use> reference depth boundary

- Added a generated acyclic chain test at exactly the configured `maxSVGReferenceDepth` and one level beyond.
- The in-limit chain must render; the over-limit chain must return `ErrDocumentTooComplex`.
- Generated definitions are sibling nodes, so this isolates reference depth from XML element-depth limits.
- Kept the test in `svg2image_test.go`; no production change made.

**Progress:** boundary test authored 100%; source limit identified (256); runtime execution 0%; cross-engine comparison 0%; acceptance pending.


## L1875 — sibling instance reference-scope isolation

- Added two sibling `<use>` instances that share one two-hop acyclic target chain.
- Exercise both `href` and `xlink:href` on the host instances.
- Compare rendered pixels with the equivalent pair of direct rectangles at separate offsets.
- This checks that active reference tracking is released between sibling instances.

**Progress:** regression authored 100%; runtime execution pending; independent browser comparison pending.


## L1876 — unresolved reference isolation

- Added a fixture where a reusable group first references a missing fragment, then paints a visible rectangle.
- Rendered two instances at separate offsets and compared with direct paint.
- The assertion covers both same-subtree continuation and sibling-instance isolation.
- Missing local targets are treated as non-rendering references in the current renderer path; no new error contract is assumed.

**Progress:** regression authored 100%; runtime execution pending; browser comparison pending.


## L1877 — href / xlink:href precedence

- Added three cases: both attributes present (SVG2 href wins), href unresolved (no xlink fallback), and xlink-only legacy reference.
- Source inspection confirmed the implementation falls back only when the `href` attribute is absent.
- Consolidated the regression in `use_test.go`, the existing Use-specific test module.

**Progress:** regression authored 100%; runtime execution pending; independent browser comparison pending.


## L1878 — local fragment reference validation

- Added negative cases for absolute external URL, relative external document URL, bare identifier, malformed percent escape, and empty fragment.
- Every case includes a local element named `shape`; all must remain unpainted unless the input is a valid local fragment reference.
- This isolates local-fragment parsing from target lookup and prevents accidental suffix-based matching.

**Progress:** regression authored 100%; runtime execution pending; browser comparison pending.


## L1879 — percent-encoded local <use> fragments

- Added grouped cases for literal UTF-8 fragment IDs, percent-encoded UTF-8 fragments, and invalid UTF-8 octets.
- Reuses the existing `use_test.go` test module; no new test file.
- The test asserts actual rendered pixels: both valid forms must paint the same red target, while invalid UTF-8 must remain transparent.
- Added the L1879 acceptance checklist to `SVG_PROTOCOL_COVERAGE.md`.

**Progress:** regression authored 100%; runtime execution pending; independent browser comparison pending.


## L1880 — percent-escape hex case normalization

- Source inspection confirmed the shared SVG fragment decoder uses URI path unescaping, which treats hexadecimal escape digits case-insensitively.
- Added end-to-end rendering cases for uppercase `%2D`, lowercase `%2d`, and the equivalent literal hyphen in an XML-name-safe target ID.
- Kept the regression in the existing `use_test.go` file.
- Added the L1880 checklist to `SVG_PROTOCOL_COVERAGE.md`.

**Progress:** regression authored 100%; runtime execution pending; independent browser comparison pending.


## L1881 — SVG reference-scope cleanup after callback errors

- Inspected the shared `renderWithSVGReferenceStack` / `enterSVGReferenceStackWithBudget` cleanup path.
- Added a regression that injects a callback error and checks both the per-reference map and render-wide `activeReferenceScopes` counter are restored.
- The same test retries the same key after failure to ensure the stale reference does not cause a false cycle.
- Added a separate idempotent-release regression for the budget-aware scope helper.
- Reused `temporary_surface_budget_test.go`; no new test file.

**Progress:** regression authored 100%; runtime execution pending; independent browser comparison is not applicable to this internal cleanup invariant.


## L1882 — combined SVG reference-depth accounting

- Inspected `activeSVGReferenceDepth` and the reference scopes maintained by use, clip, mask, filter, and contextual Pattern rendering.
- Added table-driven internal regression cases covering visible per-kind stacks, caller-hidden contextual scopes represented by `activeReferenceScopes`, and mirrored scopes that must not be double-counted.
- Added the empty-stack/nil-budget baseline case.
- Reused `temporary_surface_budget_test.go`; no new test file and no production-code change was justified by this inspection.

**Progress:** regression authored 100%; runtime execution pending; this is an internal accounting invariant rather than a browser-rendering case.


## L1883 — Marker reference-scope cleanup on viewport error
- Reviewed `renderMarkers`: Marker reference scopes are released on validation/error exits and the release closure is idempotent, with a deferred fallback for every loop iteration.
- Added a regression that enters a Marker scope and then fails viewport validation using a negative `markerWidth`.
- The test checks error propagation and restoration of the render-wide scope counter, temporary pixel budget, mask stack, and filter stack.
- Reused `marker_test.go`; no production-code change or new test file was warranted.

**Progress:** regression authored 100%; runtime execution pending; this internal error-path invariant does not require browser comparison.


## L1884 — Filter reference-scope counter cleanup and retry
- Reviewed `applySVGFilter`: its Filter reference entry is protected by `defer`, while primitive auxiliary surfaces have a separate deferred cleanup path.
- Existing tests already covered unresolved `feImage` failure followed by a retry using the same render state, and separately covered auxiliary surface release on error/panic.
- Strengthened the existing `TestNestedFeImageFailureAllowsRetryWithSameRenderState` regression to assert `activeReferenceScopes == 0` after both the failure and the successful retry, alongside the existing stack and pixel-budget assertions.
- Reused `filter_test.go`; no production change or additional test file was justified.

**Progress:** regression assertions authored 100%; runtime execution pending. This validates internal cleanup/retry invariants rather than browser rendering.


## L1885 — Cross-kind Mask-to-Filter depth guard and recovery
- Audited existing mixed-reference boundary coverage and the Filter depth-guard retry test. The latter previously used only a manually seeded use stack, so it did not directly exercise the render-wide Mask counter while entering a Filter.
- Strengthened `TestFilterReferenceDepthFailureAllowsRetryAfterUnwinding` to seed a full Mask stack together with the matching `activeReferenceScopes` baseline.
- The Filter must be rejected at the aggregate limit without mutating caller state. After one Mask scope is unwound, the same Filter must succeed and return both the Mask stack and aggregate counter to the caller's reduced baseline.
- Reused `filter_test.go`; no production-code change or new test file was needed.

**Progress:** regression authored 100%; runtime execution pending. This is cross-kind reference accounting, not browser-rendering conformance.


## L1886 — Mask-to-Filter nested failure scope accounting
- Source tracing confirms the Mask path enters its reference scope before rendering the masked target layer; a Filter on that target is therefore nested inside the active Mask scope.
- The existing `TestFilterMaskClipFailureUnwindsAllScopesAndCanRetry` already injected a nested Filter primitive failure and retried after repairing the primitive. It checked per-kind stacks and temporary pixels, but omitted the aggregate `activeReferenceScopes` counter.
- Added aggregate-counter assertions after both failure and successful same-budget retry. This directly covers Mask-to-Filter unwind in the opposite direction from L1885's Filter entry guard with an active Mask baseline.
- Reused `filter_test.go`; no production change or new test file was justified.

**Progress:** regression assertions authored 100%; runtime execution pending. Existing Mask/use/Filter/feImage composition coverage remains separate from this error-cleanup invariant.


## L1887 — Filter → feImage → Mask cross-kind unwind and retry
- Audited the reverse direction to L1886: `applySVGFilter` renders same-document `feImage` content through `renderNode`, so a referenced target can enter its own Mask scope while the outer Filter and feImage reference scopes are active.
- Added `TestFilterFeImageNestedMaskFailureUnwindsScopesAndCanRetry` to the existing `filter_test.go`. An unsupported Mask descendant forces a nested failure; the test checks Filter/Mask/use/clip stacks, aggregate `activeReferenceScopes`, and temporary pixels all return to zero.
- The test repairs only the Mask descendant and retries using the same resource graph, maps, destination, and budget, then checks successful output and clean state.
- Existing mixed-depth fixtures already cover Mask/use/Filter/feImage/Marker/ClipPath depth boundaries; this new regression fills the reverse-direction nested cleanup case without duplicating those fixtures.

**Progress:** regression authored; runtime execution pending. No production change was justified by source tracing.


## L1888 — Mask → use → Filter caller-baseline restoration
- Traced the reverse composition path: Mask rendering paints its child list while the Mask reference scope is active; a child `<use>` instantiates a referenced shape, and that shape can enter its Filter scope.
- Added `TestMaskUseNestedFilterFailurePreservesCallerScopesAndCanRetry` to the existing `mask_test.go`. The nested Filter deliberately fails on an unsupported primitive.
- The regression seeds a caller-owned use-stack key and a nonzero aggregate scope baseline. It verifies that Mask/use/Filter cleanup restores the caller's exact baseline, not an unconditional zero, and releases temporary pixels.
- After replacing only the failing Filter primitive, the test retries with the same resource graph, reference maps, destination, and budget, then checks visible output and preservation of the caller scope.
- No production defect was demonstrated by source tracing; no new test file was added.

**Progress:** regression authored; runtime execution pending.

## L1889 — pathLength calibration across multiple subpaths

- Added a public-render pixel-equivalence regression to the existing `stroke_test.go`.
- The fixture has two open subpaths with a combined geometric length of 20 user units and declares `pathLength="10"`.
- Compared calibrated `stroke-dasharray="2 2"` / `stroke-dashoffset="1"` against the uncalibrated equivalent `4 4` / `2`. The comparison exercises the path-wide calibration at the renderer boundary rather than only the length helper.
- No production code changed; source-level behavior is now guarded by an end-to-end regression. No new test file was created.

**Progress:** source audit 100%; regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Committed directly to `main`; runtime-unverified.

## L1890 — pathLength calibration for closed and mixed subpaths

- Added `TestPathLengthCalibrationIncludesClosedAndMixedSubpaths` to the existing `stroke_test.go`.
- Closed rectangle case: the implicit closing edge must be included in the perimeter used for calibration.
- Mixed case: one closed rectangle (perimeter 24) plus one open segment (length 10) gives aggregate length 34; author `pathLength="17"` therefore scales dash values by 2.
- Both cases compare calibrated dash array/offset values (`2 2` / `1`) against equivalent uncalibrated values (`4 4` / `2`) at the rendered-pixel boundary.
- No production code changed and no new test file was created.

**Progress:** source audit 100%; regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Committed directly to `main`; runtime-unverified.

## L1891 — pathLength dash-offset sign and multi-period phase

- Added `TestPathLengthCalibrationPreservesNegativeAndMultiPeriodDashOffset` to the existing `stroke_test.go`.
- Reuses a mixed closed/open path and compares calibrated dash array `2 2` with uncalibrated `4 4`.
- Negative offset case: `-5` calibrated is compared with `-10` uncalibrated.
- Multi-period case: `9` calibrated is compared with `18` uncalibrated.
- Pixel equivalence checks the scaled phase at the renderer boundary, including preservation of the offset sign and offsets beyond one pattern period.
- No production code changed and no new test file was created.

**Progress:** regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Committed directly to `main`; runtime-unverified.

## L1892 — stroke dash phase restart at each subpath

- Audited existing dash splitter tests: they cover pattern progression across vertices and merging across a closed seam, but did not directly assert the restart behavior at a new open subpath in the public renderer.
- Added `TestStrokeDashPatternRestartsAtEachSubpath` to the existing `stroke_test.go`.
- The test compares one path with two open subpaths against two separate path elements using the same dash array and offset. Pixel equality asserts each subpath begins with the same authored dash phase.
- No production code changed and no new test file was created.

**Progress:** regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Committed directly to `main`; runtime-unverified.

## L1893 — rendered dash continuity across a closed-path seam

- Existing splitter-level tests already covered seam-spanning runs, negative-offset seam merging, and a real gap near the seam. This increment adds a public-render regression at the SVG boundary.
- Added `TestRenderedClosedDashSpanningSeamMatchesSolidStroke` to the existing `stroke_test.go`.
- The fixture uses a closed 16-by-16 rectangle (perimeter 64 user units) and an 80-unit on interval, so the dash remains on for the complete perimeter and spans the close-path seam. The rendered result is compared with a solid closed stroke to ensure the seam retains its join.
- No production code changed and no new test file was created.

**Progress:** regression authoring 100%; fixture semantics source-reviewed 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Committed directly to `main`; runtime-unverified.

## L1894 — pathLength calibration on a non-uniform vertical transform

- Existing `TestPathLengthCalibrationOnTransformedPathAndNonScalingStroke` covers a horizontal path under `scale(2 1)`; this increment adds the complementary vertical axis under `scale(2 3)`.
- Added `TestPathLengthCalibrationOnNonUniformlyTransformedVerticalPath` to the existing `stroke_test.go`.
- Ordinary stroke compares calibrated `2 2` / offset `1` against uncalibrated `4 4` / offset `2`, preserving local path calibration before the CTM.
- For non-scaling stroke, the transformed vertical length is 30 units and author pathLength is 5; calibrated values are compared with host-space dash `12 12` / offset `6`.
- No production code changed and no new test file was created.

**Progress:** regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%. Committed directly to `main`; runtime-unverified.

## L1895 — pathLength and stroke-dash clause matrix audit

Performed a source-level inventory of existing parser, helper, and Render-level tests in `stroke_test.go`. The review found substantial coverage already present, so this increment is documentation-only and intentionally adds no duplicate test.

| Semantic obligation | Existing evidence | Evidence status |
|---|---|---|
| `pathLength` must be positive and finite; invalid values do not activate calibration | `TestSVGPathLengthRejectsNonPositiveValues`, `TestSVGPathLengthScaleRejectsInvalidAuthorLengths` | Authored; runtime unverified |
| Total path length includes all subpaths and implicit close segments | `TestSVGPathLengthScaleSumsSubpathsAndClosedGeometry`, L1889, L1890 | Authored; runtime unverified |
| Curves/arcs use bounded high-precision measurement; fallback preserves render geometry | `TestSVGPathLengthCurveAndArcMeasurementTolerance`, `TestSVGPathLengthMeasurementPathsFallback` | Authored; runtime unverified |
| Dash list parsing, odd-list repetition, zero/invalid values and bounded input | Existing dash parser/splitter tests in `stroke_test.go` | Authored; runtime unverified |
| `pathLength` scales dash intervals and dash offset together | L1692–L1694, L1889–L1891 | Authored; runtime unverified |
| Percentage components retain viewport-relative contribution while absolute parts calibrate | L1694, `TestStrokeDashOffsetPathLengthComponents` | Authored; runtime unverified |
| Dash phase for negative/multi-period offsets | L1891 | Authored; runtime unverified |
| New subpath restarts dash phase | L1892 | Authored; runtime unverified |
| Closed-path seam merges a dash run; true gap stays open | Existing splitter seam/near-gap tests, L1893 | Helper and render evidence authored; runtime unverified |
| Non-uniform transforms and `non-scaling-stroke` | Existing horizontal transformed test, L1894 vertical test | Authored; runtime unverified |

### Audit findings / remaining gaps

1. **Runtime evidence is the largest gap.** The recent render-level regressions have not yet been executed; do not equate authored tests with verified behavior.
2. **Percentage dash semantics need a focused standards/browser cross-check.** Current tests exercise CSS `calc()` decomposition and calibration, but should not be treated as a complete matrix for every percentage-only / mixed-list combination.
3. **Zero-only dash patterns and all-zero effective lists need explicit specification review.** Existing parser/splitter guards cover zero entries and invalid patterns, but the exact rendering semantics must be checked against the normative text before adding a new test.
4. **Transform + `pathLength` + `non-scaling-stroke` ordering remains a compatibility-sensitive area.** Existing pixel-equivalence tests assert internal consistency; independent browser parity is still required.

**Progress:** source inventory 100%; clause matrix 100%; gap triage 100%; runtime execution 0%; independent-browser comparison 0%; formal acceptance 0%. Direct main documentation update.

### L1895 follow-up — all-zero dasharray normative behavior

- Checked the SVG 1.1 Second Edition stroke-dasharray definition: when the sum of dash-array values is zero, the stroke is rendered as if `none` were specified.
- Added `TestStrokeDashArrayAllZeroRendersSolid` to the existing `stroke_test.go`.
- Cases cover a single zero, an even two-zero list, and an odd three-zero list (which must be repeated to an even list), with a nonzero `stroke-dashoffset`. Each raster is compared with the undashed solid baseline.
- This is a focused regression for a normative edge, not an assertion that all percentage/transform combinations are accepted.

**Progress:** normative source review 100%; regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; acceptance 0%.

## L1896 — all-zero dasharray overrides inherited dash pattern

- Confirmed the failure path in `engine.go`: `resolveSVGStrokeCascade` validates `stroke-dasharray` using `parseDashArrayWithViewport`; the viewport-aware parser previously returned nil when the sum was zero.
- That made a valid all-zero declaration disappear from the cascade, leaving the parent's nonzero dash pattern active. This contradicted the SVG rule that an all-zero list is equivalent to `none`.
- Changed `parseDashArrayWithViewportPathLength` to retain valid zero entries (including odd-list repetition) rather than treating a zero sum as parse failure. The existing `splitDashRuns` zero-total branch renders the path solid.
- Added `TestSVGStrokeAllZeroDashArrayOverridesInheritedPattern` to `paint_test.go`. It compares single-zero, even-zero, odd-zero, and CSS style-attribute declarations against an explicit `none` child while the parent supplies `stroke-dasharray="4 4"`.
- No new test file was created.

**Progress:** source defect isolated 100%; production fix authored 100%; Render regression authored 100%; runtime execution 0%; independent-browser comparison 0%; formal acceptance 0%.

## L1897 — stroke-dasharray custom-property substitution

- Reviewed CSS Custom Properties §3.1: when a declaration becomes invalid after `var()` substitution, its computed value behaves as `unset`; for inherited `stroke-dasharray`, this means using the inherited value. The earlier cascaded declaration is not revived because it was already discarded when the winning declaration was selected.
- Added `TestSVGStrokeDashArrayVarComputedValueAndFallback` to the existing `paint_test.go`.
- Cases cover: (1) a winning `var(--bad-dash)` that substitutes `-1`, which must inherit the parent's pattern rather than revive a lower-priority `2 2`; (2) a valid fallback `var(--missing-dash, 2 2)`; and (3) an invalid negative fallback, which must compute as unset.
- No production change was made because source tracing shows the existing cascade path resolves the winning variable declaration before the property-specific parser falls back to the inherited style. The new regression is intended to lock that behavior down.

**Progress:** normative review 100%; source-path audit 100%; regression authored 100%; runtime execution 0%; independent-browser comparison 0%; formal acceptance 0%.

## L1898 — stroke-dasharray custom-property cycles

- Audited `cssCustomPropertyDependencyCycle`: it traverses every `var()` dependency, including references inside fallback branches, and marks cyclic custom properties invalid.
- Audited `resolveCSSVariablesWithStack`: it rejects unresolved/cyclic references, applies the consuming `var()` fallback, and recursively resolves nested fallback expressions.
- Added `TestSVGStrokeDashArrayCustomPropertyCyclesAndNestedFallbacks` to the existing `paint_test.go`.
- Cases cover mutual dependency cycles with an outer fallback; a self-reference in a fallback branch that invalidates an otherwise available primary dependency; and nested fallbacks when successive primary variables are missing.
- No production change was made because the source path already implements the expected cycle graph and recursive fallback behavior.

**Progress:** source audit 100%; regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; formal acceptance 0%.

## L1899 — fix stroke-linecap/join/miterlimit revert

- Found a production defect in `styleFor`: `stroke-linecap`, `stroke-linejoin`, and `stroke-miterlimit` did not treat computed `revert` as their initial value; the default branch incorrectly retained the inherited parent value.
- Corrected the computed-value switches: `revert` now maps to `butt`, `miter`, and `4`, respectively, matching the initial values in the current author-only cascade model.
- Added `TestSVGStrokeRevertUsesInitialValues` to the existing `paint_test.go`, covering direct `revert` and `var()` fallback-generated `revert` for all three properties.
- `revert-layer` remains handled by candidate rollback in `resolveCSSCascadeCandidates`; it is not treated as the same operation as `revert`.

**Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; formal acceptance 0%.

## L1900 — revert-layer importance-tier rollback

- Found that `resolveCSSCascadeCandidates` filtered the reverted layer without checking `candidate.important`.
- This could incorrectly discard normal declarations in the same layer when the winning `revert-layer` declaration was important, or normal inline declarations when an important inline declaration was rolled back.
- Updated rollback filtering to preserve candidates from the other importance tier, while still removing same-tier declarations from the reverted stylesheet layer or inline step.
- Added `TestCSSRevertLayerPreservesOtherImportanceTier` to `paint_test.go`: important stylesheet rollback retaining same-layer normal; important inline rollback retaining normal inline; and important inline rollback exposing stylesheet important before normal inline.
- No extra test file created. Runtime execution and browser comparison remain pending.

**Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-browser comparison 0%; formal acceptance 0%.


## L1915 — Filter primitive property consumer audit

- Audited filter-side `nodeProperty` consumers and classified CSS presentation properties separately from SVG primitive XML parameters. The reviewed SVG 1.1 filter presentation-property set is `color-interpolation-filters`, `flood-color`, `flood-opacity`, and `lighting-color`; their computed-value consumers are explicit.
- Remaining `display` reads are CSS tree-inclusion gates. Primitive parameters (`stdDeviation`, `dx`, `operator`, `in`, etc.) are XML attributes and intentionally remain on attribute parsers.
- Removed redundant raw flood-color lookups from feFlood/feDropShadow preflight and execution; computedSVGFilterFloodColor is the single source of truth for initial value and computed color semantics.
- Existing regressions remain in `filter_test.go`; no new test file. Source audit and cleanup are committed, but tests, formatting, compilation, vet, and independent browser comparison are unverified.
- Next: L1916 audits CSS `display` cascade and primitive skip/index/input-graph consistency.


## L1916 — Filter primitive display computed-value consistency

- Unified filter primitive display checks through `filterPrimitiveDisplayNone`, using the computed custom-property environment of the filter resource and `svgNodeDisplayNone` for CSS variable substitution and invalid-at-computed-value behavior.
- Applied consistently to primitive indexing, dependency graphs, region analysis, preflight, effective-tree detection, and rendering execution. This prevents display:none primitives expressed through `var()` from publishing results or shifting graph indices.
- Added regressions to existing `filter_test.go` for inherited custom properties, fallback values, and invalid variable references. No additional test file.
- Implementation and test source committed; formatting, compile, Go tests, vet, and independent browser comparison not yet executed. Next L1917 audits custom-property ancestry for nested/referenced filters and remaining non-inherited property consumers.


## L1917 — Filter resource ancestor custom-property environment

- Corrected the L1916 helper to derive the filter resource's full computed style using `svgComputedStyleForNode(filter)`. This includes custom properties inherited from ancestors (`svg`, `g`, `defs`) instead of starting with an empty style at the filter node.
- Extended the existing `filter_test.go` regression table with an ancestor/root custom-property case. Tests remain consolidated; no new file.
- Source and tests committed; formatting, compilation, Go tests, vet, and browser comparison remain unverified. Next L1918 audits feImage referenced-subtree cycle scans and remaining raw display consumers.


## L1918 — feImage referenced-subtree computed display

- Cycle scanning now checks display through `svgNodeDisplayNone` with the referenced node's original DOM ancestor computed style, rather than raw `nodeProperty`. This preserves inherited custom properties and CSS `var()` fallback behavior for referenced subtree visibility.
- Added ancestor-custom-property and `var()` fallback regression cases to existing `filter_test.go`; no new test file.
- Scope note: this fixes cycle-validation visibility; it is not a claim that every `<use>` shadow-tree inheritance behavior is complete. Formatting, compilation, tests, vet, and browser comparison remain unverified. Next L1919 audits filter non-inherited CSS property consumers.


## L1919 — feImage primitive opacity computed-value resolution

- Replaced raw `styleProperty` parsing of `feImage` opacity with a computed style path: ancestor style → filter style → primitive style. This ensures CSS custom-property substitution and cascade are applied while preserving opacity's non-inherited compositing boundary.
- Added a root custom-property → `feImage opacity:var(...)` rendering regression to existing `filter_test.go`; no new test file.
- Formatting, compilation, tests, vet, and browser comparison remain unverified. Next L1920 audits remaining filter primitive values and separates CSS presentation properties from primitive XML parameters.


## L1920 — Filter CSS presentation-property consumer audit

- Audited flood/lighting presentation properties: `flood-color` and `lighting-color` use the computed color-property resolver (including ancestor custom properties, `var()`, cascade rollback, and `currentColor`); `flood-opacity` uses the opacity cascade resolver and number/percentage parser. No additional production-code defect was confirmed in these consumers.
- Added a render regression to existing `filter_test.go` for root-level custom property inheritance into `feFlood flood-opacity:var(...)` (25% alpha). Existing cascade fallback and color tests remain in place. No new test file.
- Tests not executed; formatting, compile, vet, and browser comparison remain unverified. Next L1921 audits XML-only lighting and geometry parameters against CSS property applicability.


## L1921 — Lighting primitive numeric parameter applicability

- Reviewed lighting primitive and light-source numeric parameters, their XML-attribute status, defaults, range checks, content model, and spotlight cone omission semantics. These numeric parameters correctly remain XML-only; `lighting-color` is handled separately as a CSS presentation property.
- Added `TestParseSVGFilterLightingKeepsNumericParametersXMLOnly` in the existing `filter_test.go` to ensure CSS style declarations cannot override XML-only values or create an omitted cone angle. Existing tests cover invalid values, ranges, defaults, and child structure. No new test file.
- No production-code defect confirmed in this pass. Formatting, compilation, Go tests, vet, and browser comparison remain unverified. Next L1922 audits filter region and primitive geometry parameter semantics.


## L1922 — Filter objectBoundingBox default-region normalization

- Fixed the default `filterUnits=objectBoundingBox` region: use normalized `(-0.1,-0.1,1.2,1.2)` before applying the target bbox transform, avoiding an erroneous second multiplication by target width/height. Explicit percentages and `userSpaceOnUse` defaults remain unchanged.
- Added `TestSVGFilterObjectBoundingBoxDefaultRegionUsesNormalizedCoordinates` to the existing `filter_test.go`, covering a non-unit target bbox and the expected 10% expansion on all sides. No new test file.
- Code and regression test are committed; execution/formatting/compile/vet/browser checks are not yet performed. Next: L1923 primitive subregion default-bound and coordinate conversion audit.


## L1923 — Primitive subregion transform/default audit

- Reviewed partial primitive subregion defaults and coordinate conversion: omitted components derive from the input subregion after inverse-mapping all four device-space corners; explicit percentages resolve against the selected `primitiveUnits`; final bounds are transformed and clipped.
- No production defect confirmed. Added `TestSVGFilterPrimitiveObjectBoundingBoxPartialDefaultsComposeRotatedNonUniformTransform` to existing `filter_test.go`, covering rotated non-uniform transforms and partial objectBoundingBox values. Existing tests cover axis-aligned, rotated, skewed, and userSpaceOnUse cases.
- Test committed but not run; formatting, compilation, Go tests, vet, and browser comparison are unverified. Next: L1924 input subregion selection, merge unions, and clipping order.


## L1934 — Shared filter surface context

- Added `svgFilterSurfaceContext` to centralize the relationship between destination device bounds and the intermediate filter raster. It clips device-space rectangles and delegates outward-rounded mapping to `svgFilterRasterSpace`.
- Added two focused tests to the existing `filter_test.go` (no new test file): mapped non-square/offset regions, disjoint requests, and invalid context bounds.
- Positive `filterRes` is still not integrated: SourceGraphic, paint/background inputs, primitive outputs, sampling, and final compositing remain device-space. Do not count this SVG 1.1 clause as complete.
- **Progress:** context implementation 100%; focused regression authoring 100%; gofmt/compile/runtime execution 0%; filterRes pipeline integration 0%; independent renderer comparison 0%; formal acceptance 0%.
- **Next:** L1935 — migrate input materialization to the shared context and preserve one explicit device-space boundary for final compositing.


## L1935 — Filter surface resampling adapters

- Added checked conversion helpers for device/user-space filter inputs to explicit filterRes raster surfaces and back to device-space. Mapping uses pixel centers and the shared bilinear sampler; pixels outside the filter region remain transparent.
- Added two focused tests to existing `filter_test.go`: non-square scaling with non-zero origin and round-trip, transparent exterior, and invalid surface bounds.
- These helpers are **not yet connected** to `applySVGFilter`; all primitive execution still uses device-space surfaces and non-zero `filterRes` remains unsupported.
- **Progress:** adapter implementation 100%; focused regression authoring 100%; gofmt/compile/runtime execution 0%; input migration 0%; primitive migration 0%; final composite migration 0%; formal acceptance 0%.
- **Next:** L1936 — add a budget-accounted invocation-owned raster allocator, then migrate SourceGraphic and external inputs as one consistent surface contract.


## L1936 — Budget-accounted filter raster allocator

- Added `allocateSVGFilterRasterSurface` to allocate the canonical filterRes raster through the existing render-wide temporary-pixel budget. It rejects nil budgets/empty bounds and returns the budget's idempotent release callback.
- Added two focused tests to existing `filter_test.go`: dimensions and pixel reservation, idempotent release, nil budget, and exhausted budget.
- The helper is **not integrated**: `applySVGFilter` still rejects positive `filterRes`; this is not protocol completion.
- **Progress:** allocator bridge 100%; focused test authoring 100%; gofmt/compile/runtime execution 0%; applySVGFilter integration 0%; input/primitive/final-composite migration 0%; formal acceptance 0%.
- **Next:** L1937 — define invocation-level allocation and cleanup lifecycle, then migrate SourceGraphic/SourceAlpha without changing final device-space compositing.


## L1937 — Source input raster materialization bridge

- Added `materializeSVGFilterRasterInput` to allocate a filterRes surface through the render-wide temporary-pixel budget and resample device-space source pixels into it. Allocation is released immediately if resampling fails.
- Added two focused tests to existing `filter_test.go`: non-unit scaling/pixel content/budget accounting and error-path reservation cleanup.
- The helper is **not integrated** into `applySVGFilter`; primitive surfaces, named results, subregions, and geometry still use device-space coordinates. Positive `filterRes` remains unsupported.
- **Progress:** materialization helper 100%; regression authoring 100%; applySVGFilter integration 0%; SourceAlpha/external input migration 0%; primitive coordinate migration 0%; final composite 0%; formatting/compile/test/vet/browser comparison 0%; formal acceptance 0%.
- **Next:** L1938 — migrate the primitive execution context as a unit, including lookup, result bookkeeping, and subregion clipping.


## L1938 — Filter primitive transform composition

- Added checked `svgFilterRasterMatrix` / `svgFilterDeviceMatrix` affine composition helpers and tests for round-trip, point mapping, and non-finite input rejection.
- Helpers are not wired into `applySVGFilter`; changing only its top-level transform would leave primitive subregions, offsets, kernel vectors, turbulence, and feImage in mixed coordinate spaces. Positive filterRes remains unsupported.
- **Progress:** affine helpers 100%; focused regression authoring 100%; invocation transform wiring 0%; geometry consumer migration 0%; input/result surfaces 0%; final composite 0%; gofmt/compile/test/vet/browser comparison 0%; formal acceptance 0%.
- **Next:** L1939 — inventory and migrate all primitive geometry consumers through one raster-space execution context.


## L1939 — Raster-space primitive region and input bookkeeping

- Added `svgFilterRasterPrimitiveRegion`, `svgFilterRasterPrimitiveInputRegion`, and `svgFilterRasterTileInputRegion`.
- Added tests for named-result regions, SourceAlpha, unresolved result fallback, and feTile source regions.
- The adapters do not yet change `applySVGFilter`; all existing execution surfaces remain device-space and non-zero filterRes is still rejected.
- **Progress:** primitive region/input adapters 100%; applySVGFilter wiring 0%; raster source/result surfaces 0%; primitive pixel ops/offsets 0%; final device composite 0%; verification 0%; formal filterRes acceptance 0%.
- **Next:** L1940 — invocation-scoped raster execution context and atomic migration of source/current/named surfaces plus regions.


## L1940 — Invocation-scoped SVG filter raster state

- Added `svgFilterRasterInvocation` as the owner of one filterRes execution's SourceGraphic, lazy SourceAlpha, CURRENT surface/region, named-result surfaces/regions, primitive count, and release callbacks.
- Added constructor materialization through the existing render-wide temporary-pixel budget; failed materialization does not leave a reservation behind.
- Added lookup semantics for SourceGraphic, SourceAlpha, named results, and unresolved/forward results (fallback to CURRENT).
- Added atomic primitive-result commit validation and idempotent reverse-order cleanup. The 32-primitive limit is enforced by the invocation state.
- Added grouped lifecycle tests to the existing `filter_test.go`, including alpha-only pixels, named-result retention, forward-reference fallback, invalid-commit atomicity, missing SourceGraphic handling, and complete budget release.
- **Important boundary:** `applySVGFilter` is not migrated yet and still explicitly rejects non-zero `filterRes`. This increment establishes invocation ownership; it does not enable filterRes rendering.
- **Progress:** invocation state/ownership 100%; helper regression authoring 100%; applySVGFilter migration 0%; primitive raster allocation/operations 0%; final device composite 0%; gofmt/compile/runtime tests/vet/browser comparison 0%; formal acceptance 0%.
- **Next L1941:** migrate the filter's SourceGraphic and primary input lookup to the invocation object while preserving the current device-space path when filterRes is absent.


## L1941 — applySVGFilter SourceGraphic ownership migration

- Integrated `svgFilterRasterInvocation` into `applySVGFilter` for the existing no-`filterRes` device-space execution path, using an explicit identity raster context so this increment preserves the current pixel coordinate system.
- Moved SourceGraphic surface allocation and lifetime ownership into `invocation.allocateSource()`; the render target is still rendered directly into a device-bounds surface, and the invocation owns its release.
- Routed SourceGraphic and lazy SourceAlpha lookup through the invocation object. SourceAlpha allocation and cleanup are now invocation-owned rather than maintained by a separate local cache.
- Added a focused regression to the existing `filter_test.go` for non-zero-origin identity bounds, CURRENT initialization, alpha-only lookup, and complete temporary-pixel budget release.
- The remaining primitive result maps, CURRENT advancement, auxiliary surfaces, paint/background inputs, and final composition still use the legacy path. Positive `filterRes` remains explicitly rejected; no end-to-end filterRes support is claimed.
- **Progress:** invocation SourceGraphic allocation/ownership 100%; SourceGraphic/SourceAlpha lookup integration 100%; regression authoring 100%; CURRENT/named-result migration 0%; primitive raster allocation/operations 0%; filterRes coordinate conversion 0%; final device composite 0%; gofmt/compile/runtime tests/vet/reference comparison 0%; formal acceptance 0%.
- **Next L1942:** migrate CURRENT and named-result surfaces/regions to invocation-owned state, retaining the existing device-space primitive execution until raster-space operators can be migrated as a complete unit.


## L1942 — CURRENT and named-result ownership migration

- Replaced the local `current`, `currentRegion`, `results`, and `resultRegions` stores in `applySVGFilter` with the invocation-owned state. Default primitive input, merge-node input, named-result lookup, primitive input-region calculation, tile input-region calculation, and final compositing now read from the invocation.
- Primitive output publication now goes through `commitPrimitive`, which validates the surface/region, advances CURRENT, updates a named result when present, enforces the primitive-count limit, and transfers release ownership as one operation.
- Added `ownSurface` for auxiliary paint/background surfaces so the invocation owns their cleanup too. The existing auxiliary surfaces that have their own shorter lifetime remain on their existing scoped release path.
- Expanded the grouped invocation regression to cover result-name replacement: the newest result becomes the lookup target, the associated region is updated, and the superseded surface remains budget-accounted until invocation close.
- **Important boundary:** the invocation still uses an identity raster context in `applySVGFilter`. Primitive implementations still allocate and calculate in device space. Positive `filterRes` remains rejected; this increment is state/ownership integration, not end-to-end filterRes rendering.
- **Progress:** SourceGraphic/SourceAlpha integration 100%; CURRENT/named-result/region integration 100%; persistent primitive and auxiliary surface ownership 100%; raster-space primitive operations 0%; filterRes coordinate conversion 0%; final device-space resampling 0%; gofmt/compile/runtime tests/vet/reference comparison 0%; formal acceptance 0%.
- **Next L1943:** inventory and migrate primitive allocation/output coordinate assumptions behind a single raster-space adapter, starting with primitives whose operations are already pixel-local and whose region handling is explicit. Preserve the identity adapter path as the regression baseline.


## L1943 — primitive output allocation adapter

- Added `svgFilterRasterInvocation.allocateSurface` as the single allocation gateway for persistent primitive outputs. It checks invocation lifetime/budget and delegates allocation dimensions to the invocation's `svgFilterSurfaceContext`.
- Routed `applySVGFilter`'s primitive-output allocator through this gateway while preserving the existing pending-release rollback behavior. Primitive implementations no longer directly choose the persistent output surface dimensions at this allocation point.
- Added a grouped regression proving allocation follows a non-device raster rectangle (including its non-zero origin) and that budget accounting is released correctly.
- **Scope boundary:** this is the allocation seam only. Primitive inputs, auxiliary scratch surfaces, region calculations, per-pixel coordinate math, filterRes parsing/acceptance, and final resampling remain device-space. The active applySVGFilter context is still identity-space, so this change does not yet enable positive filterRes.
- **Progress:** persistent primitive output allocation gateway 100%; primitive-specific raster coordinate migration 0%; auxiliary scratch allocation migration 0%; filterRes end-to-end 0%; local formatting/compile/runtime tests/vet/reference comparison 0%; formal acceptance 0%.
- **Next L1944:** migrate `feOffset` as the first coordinate-sensitive primitive: transform dx/dy through the invocation's user-to-raster transform, define raster-space sampling bounds, and keep identity-space behavior as the baseline. Then adapt its region propagation and tests before moving to blur/morphology.


## L1944 — feOffset displacement conversion seam

- Added `svgFilterDeviceVectorToRaster`: composes the invocation raster-to-device transform with the primitive user-to-device transform, then applies the inverse linear transform to a device-space displacement. Translation is correctly excluded because a displacement is a vector.
- The `feOffset` execution path now passes its validated device displacement through this adapter before calling the existing fractional RGBA sampler.
- Added grouped tests for scaled raster coordinates with a non-zero raster origin and for singular transform rejection.
- **Scope boundary:** `applySVGFilter` still constructs an identity raster context, so ordinary rendering behavior remains unchanged. This increment converts the displacement at the operation boundary, but primitive-region derivation, source/input surfaces, auxiliary scratch surfaces, and final output compositing are not yet raster-space aware. It does not enable positive `filterRes`.
- **Progress:** feOffset displacement conversion helper 100%; feOffset sampling path wired 100%; feOffset region propagation under non-identity raster 0%; general primitive raster migration 0%; filterRes end-to-end 0%; local formatting/compile/runtime tests/vet/reference comparison 0%; formal acceptance 0%.
- **Next L1945:** make `feOffset` primitive-region propagation use the same raster-space transform and bounds model as pixel sampling, then add an end-to-end non-identity invocation test before migrating another primitive.


## L1945 — primitive-region calculation routed through invocation raster context

- Replaced the direct device-space `svgFilterPrimitiveRegion` call in `applySVGFilter` with `svgFilterRasterPrimitiveRegion`. Primitive subregion analysis now obtains raster bounds, maps the default input region through the invocation context, and composes the user-to-device transform with the user-to-raster mapping before evaluating the primitive region.
- Added an end-to-end identity-context render regression for `feOffset`, checking both the translated opaque output and transparency at the original source position.
- **Scope boundary:** the active invocation context remains identity/device-space. Input-region derivation still reads the invocation's current/result regions using the existing identity assumptions; per-primitive execution, auxiliary scratch surfaces, source materialization, and final composition have not yet been converted as one non-identity pipeline. Positive `filterRes` remains unsupported.
- **Progress:** primitive-region raster-context routing 100%; identity end-to-end feOffset region regression authored 100%; non-identity region + sampling end-to-end 0%; current/result region round-trip migration 0%; filterRes end-to-end 0%; local formatting/compile/runtime tests/vet/reference comparison 0%; formal acceptance 0%.
- **Next L1946:** make primitive input-region derivation explicitly context-aware, including converting CURRENT and named-result regions between raster and device/user coordinates without losing non-zero origins; add focused tests for result regions and clipping before enabling a non-identity filter context.


## L1946 — CURRENT and named-result input regions stay in raster coordinates

- Routed `applySVGFilter` primitive input-region derivation through `svgFilterRasterPrimitiveInputRegion`; `feTile` input-region derivation now uses `svgFilterRasterTileInputRegion`.
- Corrected the helpers' coordinate contract: invocation `currentRegion` and `resultRegions` are already raster-space regions and must not be transformed a second time. Only the filter region, which is still supplied in device coordinates by the existing caller, is converted through `deviceRectToRaster`.
- Added focused tests using a non-zero raster origin and 2x mapping. They verify that CURRENT and named-result regions remain intact and are unioned/selected in raster coordinates, rather than being double-scaled or having the origin shifted twice.
- **Scope boundary:** the production invocation still uses identity raster mapping; primitive output, source/input surfaces, auxiliary scratch surfaces, per-pixel coordinate calculations and final composition are not yet a complete non-identity pipeline. Region values passed by the caller still rely on the current device-space filter-region contract. Positive `filterRes` remains unsupported.
- **Progress:** primitive input-region coordinate contract 100%; feTile input-region coordinate contract 100%; non-identity helper-level region tests authored 100%; full non-identity render path 0%; filterRes end-to-end 0%; local formatting/compile/runtime tests/vet/reference comparison 0%; formal acceptance 0%.
- **Historical note:** the subsequent L1948–L1956 increments are recorded in detail in `docs/ROADMAP.md`; this progress log's older tail was not synchronized during those increments. The current continuation point is L1958 below.


## L1957 — FillPaint / StrokePaint raster input migration

- Updated the shared paint-input producer to preserve the renderer's device-space contract: render the paint-only clone into a budgeted device-bounds scratch surface, apply the filter-region clip, then pass that surface through `invocation.materializeDeviceInput`.
- The resulting raster-space surface is invocation-owned and cached per input name. The temporary device-space surface is released immediately after conversion; failed rendering/materialization also releases it.
- Existing grouped `filter_test.go` end-to-end regressions for FillPaint-only and StrokePaint-only behavior remain the primary semantic checks; the existing invocation materialization tests cover non-zero origins, scaled raster bounds, ownership, and cleanup.
- **Scope boundary:** this increment migrates the FillPaint/StrokePaint producer boundary only. SourceGraphic still renders directly into the invocation source target; positive `filterRes` remains guarded. Primitive-specific coordinate consumers and final raster-to-device composition must be fully connected before enabling it.
- **Status:** FillPaint producer conversion 100% (source); StrokePaint producer conversion 100% (shared path); focused regression source 100% (existing grouped tests); runtime execution 0%; gofmt/compile/vet 0%; independent-renderer comparison 0%; live positive-`filterRes` support 0%; formal acceptance 0%.
- **Next L1958:** migrate SourceGraphic materialization without changing renderer semantics: render into a budgeted device-space scratch surface, clip to the filter region, materialize through the invocation adapter, and ensure SourceAlpha is derived from the rasterized SourceGraphic. Add grouped tests for non-zero device origins, non-identity raster dimensions, alpha identity, and failure cleanup. Keep the positive-`filterRes` guard.


## L1958 — SourceGraphic / SourceAlpha raster input migration

- SourceGraphic is now rendered by the existing device-space renderer into a bounded, budgeted device-space scratch surface. The filter region is applied before conversion.
- Added `setSourceDeviceInput` to materialize that device surface through the invocation adapter and publish the resulting raster surface as both SourceGraphic and CURRENT. Duplicate publication, mismatched bounds, and closed invocations are rejected.
- SourceAlpha remains lazily generated by `lookup("SourceAlpha")`, but is now necessarily derived from the materialized raster SourceGraphic. This keeps alpha pixels and raster bounds aligned with the source actually consumed by primitives.
- The device scratch is released immediately after materialization; the invocation owns the raster source and releases it on Close.
- Grouped tests added to existing `filter_test.go`: non-zero device origin with non-identity raster dimensions, SourceGraphic publication, SourceAlpha channel identity, duplicate source rejection, mismatched bounds, and closed invocation rejection.
- **Status:** implementation source 100%; focused test source 100%; formatting 0%; compile 0%; focused tests 0%; full Go tests 0%; independent-renderer comparison 0%; positive `filterRes` end-to-end support 0%; formal acceptance 0%.
- **Important:** current top-level filter execution still constructs an identity raster context. This increment prepares SourceGraphic input conversion but does not enable positive `filterRes`; primitive coordinate consumers and final composition remain to be fully integrated.
- **Next L1959:** audit and migrate SourceGraphic-dependent primitive coordinate paths and source region tracking. Add a focused end-to-end regression that proves SourceGraphic, SourceAlpha, and named primitive results share one raster coordinate system, without lifting the positive-`filterRes` guard.


## L1959 — Primitive input-region propagation audit

- Audited the execution path from `svgFilterRasterPrimitiveInputRegion` / `svgFilterRasterTileInputRegion` through primitive region resolution and invocation commit. The primitive loop computes its default input region from the invocation's raster-space CURRENT region, filter region, and named-result regions; explicit primitive subregions are converted with the raster matrix; committed results are clipped to the raster primitive region and retain that region for subsequent named/CURRENT references.
- Added one table-driven test to the existing `filter_test.go` covering: single named input; dual named + CURRENT inputs; omitted `in2` defaulting to SourceGraphic; feMerge union of named and CURRENT inputs; unresolved forward result fallback to CURRENT; explicitly empty named result; and input-independent feFlood region.
- The test uses a non-zero device origin, translated 2x raster mapping, and a filter region smaller than the raster bounds to verify that region union and clipping remain in raster coordinates.
- **Status:** source audit 100%; focused regression source 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime non-identity filterRes integration 0%; independent-renderer comparison 0%; formal acceptance 0%.
- **Important boundary:** this increment validates the existing region-propagation helpers and their input semantics. It does not claim that all primitive pixel operators have been converted to raster-space sampling, nor does it enable positive `filterRes`. The active top-level path still uses an identity raster context.
- **Next L1960:** audit each primitive's pixel-coordinate math and sampling helpers (especially offset, blur, morphology, convolution, displacement, tile, and merge) against raster coordinates. Separate user-space parameter conversion from raster-pixel sampling, then add non-identity execution tests for the first operator whose full input/output path can be migrated safely.


## L1960 — feOffset raster displacement audit

- Audited the existing `feOffset` execution path: SVG `dx/dy` are parsed in primitive user units, transformed into device-space displacement using the primitive-units transform, then converted with `svgFilterDeviceVectorToRaster` before `offsetRGBAFloat` samples the Raster input surface. Translation components are correctly excluded from vector conversion; the inverse linear transform handles scale, rotation, and shear.
- Extended the existing `TestSVGFilterDeviceVectorToRaster` in `filter_test.go` with a non-uniform, rotated/sheared affine user-to-device transform and translation. The expected result verifies a user vector of (1,2) becomes (2,4) in a 2x raster, rather than retaining device-space values.
- Existing `offsetRGBAFloat` tests already cover fractional-pixel bilinear sampling, transparent extension, overwrite behavior, and extreme/non-finite coordinates. No duplicate test file was added.
- **Status:** feOffset source audit 100%; affine conversion regression source 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; positive `filterRes` end-to-end execution 0%; independent-renderer comparison 0%; formal acceptance 0%.
- **Boundary:** feOffset's internal displacement conversion is raster-aware, but the active top-level filter invocation still uses an identity raster context. This does not establish end-to-end positive `filterRes` support.
- **Next L1961:** audit and migrate feGaussianBlur's deviation/kernel sampling from user/device units into raster-pixel units, including anisotropic scale, rotation/shear handling, edge modes, and input-region support. Do not simply scale sigma by a scalar when the transform is not axis-aligned.


## L1961 — feGaussianBlur raster-pixel deviation conversion

- Added `svgFilterRasterPrimitiveRadii`, which composes the primitive-units user-to-device transform with the active invocation's user-to-raster transform, then resolves blur radii against raster pixel axes using the existing separable-kernel transform validation.
- Migrated the feGaussianBlur execution branch to derive `sx/sy` from `invocation.context` rather than treating device-pixel radii as raster-pixel radii. For the currently active identity raster this preserves prior behavior; a non-identity 2x/3x raster context now scales the two axes independently.
- The helper intentionally rejects general shear and anisotropic rotation for the current separable Gaussian implementation. It does not silently approximate a non-separable affine Gaussian; that needs a dedicated covariance/elliptical kernel implementation or a mathematically equivalent resampling stage.
- Added two focused tests to the existing `filter_test.go`: independent 2x/3x raster-axis scaling and rejection of an unsupported sheared transform. Existing blur tests already cover kernel sampling and edge modes.
- **Status:** feGaussianBlur radius conversion source 100%; focused regression source 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; end-to-end positive `filterRes` execution 0%; independent-renderer comparison 0%; formal acceptance 0%.
- **Boundary:** this increment migrates the Gaussian deviation-to-pixel conversion, not the entire filter pipeline. The active top-level invocation remains identity-raster; SourceGraphic materialization, all primitive coordinate consumers, blur support expansion, and final composition still require integrated non-identity validation before positive `filterRes` can be enabled.
- **Next L1962:** inspect blur edge sampling and support-region calculations under non-identity raster mapping. Then migrate feDropShadow's embedded blur through the same raster-radius helper, keeping its offset vector conversion and blur coordinate systems consistent.


## L1962 — feDropShadow blur and displacement in Raster coordinates

- Migrated the feDropShadow execution branch's blur radii to `svgFilterRasterPrimitiveRadii`, matching the feGaussianBlur L1961 conversion.
- Added `svgFilterRasterPrimitiveVector` and migrated the shadow displacement to the composed primitive-user-to-device and device-to-raster transform. Translation is excluded because displacement is a vector. The same Raster coordinate system is now used by the shadow blur kernel and `offsetRGBAFloat`.
- Added `TestSVGFilterRasterPrimitiveVectorUsesRasterAxesAndIgnoresTranslation` to the existing `filter_test.go`; the affine case verifies a (2,1) primitive vector maps to (14,15) Raster pixels under the combined transform.
- Existing Gaussian edge-mode samplers already implement none/duplicate/wrap/mirror mapping, including one-pixel and non-zero-origin cases. Their input-support analysis is still expressed through the primitive transform supplied to dependency analysis; it must be audited together with non-identity invocation wiring before claiming complete Raster edge support.
- **Status:** feDropShadow execution blur/displacement conversion source 100%; focused test source 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; non-identity end-to-end execution 0%; independent-renderer comparison 0%; formal acceptance 0%.
- **Boundary:** the current top-level invocation remains identity-raster. This increment does not activate positive `filterRes`, and does not claim the full blur support-region dependency graph has been validated in non-identity Raster coordinates.
- **Next L1963:** audit and migrate Gaussian/DropShadow required-input support expansion and edge-mode dependency regions to the invocation Raster coordinate system; cover transparent/duplicate/wrap/mirror edges with non-zero raster origins and anisotropic Raster scale.


## L1963 — Gaussian edge-mode and support-region audit

- Audited `svgFilterRequiredPrimitiveInputRegions` and its clipped/subregion variants. Their blur and DropShadow dependency expansion currently operates in the renderer's device-space planning path; it is not yet wired to an invocation's non-identity Raster context. The forward primitive input-region wrapper does map named/current/filter regions to Raster, but this alone does not prove that the backward blur support expansion is Raster-correct.
- Audited `gaussianBlurRGBAWithEdgeMode` / `blurEdgeIndex`: all four SVG modes are implemented. `none` supplies transparent black, `duplicate` clamps to the nearest edge pixel, `wrap` uses positive modulo over the actual source bounds, and `mirror` uses edge-inclusive reflection. These functions consume the source surface's own bounds, so non-zero raster origins are supported by the sampler.
- Added grouped tests to `filter_test.go` for left/right out-of-range taps on a non-zero origin, all four edge modes, and a single-pixel domain.
- **Status:** edge sampler source audit 100%; focused edge-mode test source 100%; backward dependency/support expansion migration 0%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; non-identity end-to-end blur validation 0%; renderer comparison 0%; formal acceptance 0%.
- **Boundary:** no claim that blur support-region propagation is Raster-correct. Positive `filterRes` remains disabled/unaccepted until the backward dependency planner, forward primitive regions, source materialization, and final composition share and validate one coordinate system.
- **Next L1964:** design a context-aware backward dependency-region adapter. Convert requested Raster output bounds to device bounds, compute conservative blur/DropShadow support in the existing device planner, then convert the result outward back to Raster; explicitly handle clipping, non-zero origins, and wrap's complete-input dependency without losing edge pixels.


## L1964 — Raster backward dependency adapter

- Added `svgFilterRasterRectToDevice`: converts invocation Raster rectangles through `rasterToUser` to device-space bounds using all four corners and outward floor/ceil rounding, then clips to device bounds.
- Added `svgFilterRequiredRasterPrimitiveInputRegions`: adapts the existing subregion-aware backward dependency planner by converting the requested output and producer subregions to device coordinates, running the existing dependency analysis, and converting each required input region back to Raster with the invocation's outward-rounded device-to-raster mapping.
- Added regression coverage in the existing `filter_test.go` for anisotropic Raster scale, non-zero device origin, outward rectangle mapping, clipping, and a complete Flood -> Offset dependency graph through the adapter.
- **Status:** adapter source 100%; coordinate conversion test source 100%; graph-adapter test source 100%; caller integration 0%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; non-identity blur/DropShadow end-to-end validation 0%; renderer comparison 0%; formal acceptance 0%.
- **Important limitation:** this is an analysis adapter, not yet connected to the active filter renderer or a production crop/allocation decision. The current top-level invocation still uses identity Raster mapping; no positive-`filterRes` support claim is made.
- **Next L1965:** integrate the adapter at the actual backward dependency-analysis call site, verify primitive subregion maps are generated in the same invocation Raster context, and add Gaussian blur / DropShadow tests under anisotropic Raster scales, non-zero origins, filter clipping, and wrap edge mode.


## L1976 — positive-filterRes FillPaint / StrokePaint observability and rollback

- Strengthened the existing grouped positive-filterRes built-in-input test with pixel-level identity checks: FillPaint is opaque red at a fill-only interior sample; StrokePaint is opaque blue at a stroke-only exterior sample. Both inputs are consumed first as named results and again directly by a later feBlend.
- Added a late-allocation-failure regression. The budget admits SourceGraphic materialization and the paint-only device surface, then rejects the invocation-raster materialization. The test checks ErrTemporaryPixelLimit, restoration of the original temporary-pixel reservation, and cleanup of filter/mask/use/clip/reference-scope state.
- Tests remain grouped in filter_test.go; no new test file.
- **Status:** source audit 100%; implementation path already present; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** source/test evidence only. Do not mark FillPaint/StrokePaint accepted until runtime and independent-renderer checks run. GitHub Actions package-loading failures remain waived as requested and are not passing evidence.
- **Next L1977:** audit paint-only rendering under inherited styles, CSS cascade, currentColor, gradients/patterns, target transforms, and clipping; add only the smallest missing end-to-end pixel cases and preserve the same invocation-level cache/rollback guarantees.

## L1977 — positive-filterRes paint input style inheritance

- Added grouped FillPaint and StrokePaint public-Render regressions in `filter_test.go`.
- The target receives `color` from an ancestor group; a parsed CSS class rule sets the selected paint to `currentColor`. Pixel assertions require lime FillPaint and cyan StrokePaint, exercising inherited computed style through paint-only materialization and repeated named/direct input consumption.
- **Status:** source audit 100% for the focused inheritance path; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** this is source-level coverage only. Gradient/pattern paint servers, transformed target/clipping composition, and cascade-priority edge cases remain open.
- **Next L1978:** cover gradient and Pattern paint-server inputs through the same positive-filterRes materialization path, including target transforms and clipping only where existing fixtures reveal a genuine gap.

## L1978 — positive-filterRes Gradient / Pattern Paint inputs

- Added one grouped public-Render test, `TestSVGFilterPositiveFilterResPaintInputsPreserveGradientAndPattern`, in the existing `filter_test.go`; no new test file.
- FillPaint and StrokePaint each exercise a userSpaceOnUse linear Gradient under anisotropic positive `filterRes`; directional pixel samples verify red-to-blue progression.
- FillPaint and StrokePaint each exercise a repeating userSpaceOnUse Pattern; pixel samples verify opaque marks and transparent tile gaps survive the paint-only clone/materialization path.
- **Status:** implementation-path audit 100%; regression source authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; transformed target/paint-server cases 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** source-level test evidence only. Gradient inheritance/href, radial gradients, objectBoundingBox mapping, Pattern content transforms, nested patterns, clipping interactions, and runtime execution remain to be audited. Do not count these four fixtures as complete paint-server conformance.
- **Next L1979:** audit Gradient/Pattern inheritance and coordinate systems through the positive-filterRes paint-input path; add targeted transformed/objectBoundingBox and inherited href cases only where not already covered by existing general paint tests.

### L1978 verification update

- GitHub Actions push run for the L1978 test commit completed with failure in both `go test ./...` and `go vet ./...`.
- The reported blocker is package loading for `cmd/svg2image/main.go`: the module does not provide `github.com/jilieryuyi/svg2image`. The workflow did not reach the Go test assertions, so L1978 runtime test status remains **unverified**, not failed-at-test and not passed.
- Per the active development instruction, this known CI/import issue is recorded but does not block further SVG protocol work.

## L1979 — positive-filterRes paint-server inheritance and transforms

- Added grouped public-Render regressions in the existing `filter_test.go`; no new test file.
- LinearGradient: derived href template inherits stops and userSpace coordinates, then applies local `gradientTransform`; red/blue pixel progression is asserted.
- RadialGradient: FillPaint center and edge samples assert radial color progression through the filterRes paint-only path.
- Pattern: derived href template inherits tile geometry and content, then applies `patternTransform`; opaque mark and transparent gap positions are asserted after translation.
- **Status:** focused source audit 100%; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; objectBoundingBox/complex transform matrix cases 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** source-level tests only. Test runtime is still blocked at package loading by the known cmd/svg2image module import error in the current CI workflow; this is recorded separately and remains waived for continued protocol work.
- **Next L1980:** audit objectBoundingBox Gradient/Pattern coordinates and composed target transforms under filterRes; add reference-cycle and invalid-template fallbacks where existing coverage does not already establish them.

## L1980 — objectBoundingBox paint coordinates and target transform

- Added grouped public-Render pixel regressions in the existing `filter_test.go`; no new test file.
- objectBoundingBox LinearGradient: target rectangle is translated; sampled pixels assert the red-to-blue ramp follows the transformed target bounds.
- objectBoundingBox Pattern: both `patternUnits` and `patternContentUnits` use objectBoundingBox; sampled pixels assert mark/gap geometry after target translation.
- Both cases exercise positive `filterRes` and `FillPaint` materialization.
- **Status:** source audit 100%; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; rotation/shear/nonuniform-scale matrix cases 0%; transformed-target cache-isolation verification 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** source-level test additions only; no claim of runtime success or complete SVG coordinate-system coverage. Known CI package-loading blocker remains waived per instruction to continue development.
- **Next L1981:** add transformed-target cache isolation and Pattern contextual content checks; audit Gradient/Pattern href cycles, missing targets, invalid units, and local-attribute override behavior specifically through the filterRes Paint input path.

### L1980 verification update

- GitHub Actions run [50464017085](https://github.com/jilieryuyi/go-svg/actions/runs/50464017085) completed with failure in both `go test ./...` and `go vet ./...`.
- Both commands stop before package tests load: `cmd/svg2image/main.go:10:2: no required module provides package github.com/jilieryuyi/svg2image`.
- Therefore the new L1980 pixel assertions have **not** executed in CI. No pass is claimed; the known package/module blocker remains deferred per the requested workflow.

## L1981 — filterRes Pattern target-context isolation

- Audited the render-scoped Pattern contextual cache. Its key includes the Pattern definition, target object bounds and transform, Pattern raster scale, viewport context, and active Background frame/scope/generation; contextual tiles are published only after successful child rendering. The per-Pattern fast path repeats the same target/context identity checks.
- Confirmed existing ordinary-render tests already cover one objectBoundingBox Pattern reused by differently sized and transformed targets. Avoided duplicating those cases.
- Added one grouped public-Render regression in the existing `filter_test.go`: a single mixed-unit Pattern (`patternUnits=userSpaceOnUse`, `patternContentUnits=objectBoundingBox`) is used as FillPaint by two differently sized targets, both through positive `filterRes`. Pixel checks distinguish the first target's full tile from the second target's half-width content and transparent gap.
- No production change was made: the audited cache/context implementation already keys the relevant target-specific data. The new test is intended to lock the filterRes integration boundary.
- **Status:** focused cache/source audit 100%; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime cache-isolation confirmation 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** this is one mixed-unit Pattern context case, not complete Pattern content-unit conformance. Rotation/shear/nonuniform target transforms, nested Pattern content, invalid units, and filterRes-specific href failure behavior remain open.
- **Next L1982:** add filterRes-path href-cycle, missing-target, and invalid-unit behavior checks for Gradient and Pattern, distinguishing optional-template fallback from required paint-server failure; cover local attribute overrides only where the current implementation lacks an existing regression.

### L1981 verification update

- GitHub Actions push run [50464388099](https://github.com/jilieryuyi/go-svg/actions/runs/50464388099) failed in both Test and Vet before package tests loaded.
- Both commands report `cmd/svg2image/main.go:10:2: no required module provides package github.com/jilieryuyi/svg2image`; the L1981 regression did not execute.
- The failure matches the already-recorded repository package/import blocker. It is not evidence of a failing assertion and is not counted as a test pass. Per the user's instruction, continue protocol work without treating this CI blocker as a development stop.

## L1982 — filterRes paint-server href failures and invalid units

- Audited existing general Gradient/Pattern coverage before adding tests: both resource types already have cycle, missing-target, template inheritance, and local override tests in their focused test files. Avoided copying those tests wholesale.
- Added one grouped public-Render regression in the existing `filter_test.go`: all cases flow through positive `filterRes` and `FillPaint`.
  - Missing Gradient href target: the Gradient's own stops remain usable.
  - Cyclic Gradient href chain: no paint is produced.
  - Missing Pattern href target: the Pattern's own drawable children remain usable even though optional template attributes cannot be inherited.
  - Cyclic Pattern href chain: unresolved template produces no paint.
  - Invalid `patternUnits`: invalid Pattern definition fails closed rather than producing its child paint.
- Local attribute override semantics are already covered by focused Gradient and Pattern tests (including Gradient units/transform and Pattern template attribute overrides); L1982 does not duplicate those broad tests. The filterRes-specific local override pixel path remains a separate follow-up if a gap is found.
- **Status:** source audit 100% for the selected fallback paths; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime assertions 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** this increment checks href cycle/missing-target and invalid Pattern units only through FillPaint. It does not establish all Gradient invalid-unit behavior, StrokePaint parity, external references, CSS href resolution, or complete SVG paint-server conformance.
- **Next L1983:** inspect Gradient invalid-unit fallback and Pattern invalid `patternContentUnits` through filterRes; add StrokePaint parity for the href failure cases where the filter input path differs, then continue rotation/shear/nonuniform-scale transformed-target coverage.

### L1982 verification update

- GitHub Actions push run [50464591335](https://github.com/jilieryuyi/go-svg/actions/runs/50464591335) failed before test execution in both Test and Vet.
- Both commands report the known package-loading error: `cmd/svg2image/main.go:10:2: no required module provides package github.com/jilieryuyi/svg2image`.
- The L1982 pixel assertions have not executed. This is recorded as an environment/repository import blocker, not a regression-test failure or pass. Continue protocol work per the user's instruction.

## L1983 — filterRes StrokePaint parity and invalid-unit defaults

- Added `TestSVGFilterPositiveFilterResStrokePaintServerFallbackAndInvalidUnits` to the existing `filter_test.go`.
- Covers StrokePaint with a Gradient missing optional href target, a cyclic Gradient chain, invalid `gradientUnits`, a Pattern missing optional href target, a cyclic Pattern chain, and invalid `patternContentUnits`.
- Assertions distinguish retained own content/default-unit rendering from fail-closed cyclic references. This complements L1982 FillPaint coverage without creating another test file.
- The source audit confirms invalid `gradientUnits` computes to the SVG initial `objectBoundingBox`; invalid `patternContentUnits` follows the initial `userSpaceOnUse` path. Runtime pixel confirmation remains pending.
- **Status:** source audit 100% for selected fallback/default rules; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime assertions 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** these cases do not exhaust external hrefs, every unit/coordinate combination, all CSS cascade interactions, or StrokePaint variants with transformed targets. Rotation/shear/nonuniform scale remain open.
- **Next L1984:** add transformed-target filterRes Gradient/Pattern cases using rotation, shear, and nonuniform scale; verify local resource attributes override href-inherited values through StrokePaint only where a distinct integration gap exists.

## L1984 — transformed target Gradient/Pattern integration

- Added `TestSVGFilterPositiveFilterResPaintServersFollowTargetTransformMatrices` to the existing `filter_test.go`.
- The public `Render` regression applies positive-filterRes FillPaint materialization to objectBoundingBox Gradient and Pattern servers on targets transformed by rotation, skew (shear), and nonuniform scaling.
- Pixel assertions sample transformed target interiors for both paint-server types. This targets the transform handoff between target geometry, paint-server coordinate mapping, and filterRes input materialization; no production change was justified by source inspection alone.
- **Status:** source audit 100% for the selected transform path; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime transform assertions 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** the matrix set is representative, not exhaustive. Nested transforms, transform-origin, percentage geometry, objectBoundingBox edge cases, StrokePaint transform parity, and transformed cache reuse remain open.
- **Next L1985:** add StrokePaint transform parity and mixed-target cache-isolation cases; inspect transform composition order and invalid/singular matrix behavior before expanding assertions.

### L1984 verification update

- GitHub Actions push run [50464923975](https://github.com/jilieryuyi/go-svg/actions/runs/50464923975) completed with failure in both Test and Vet before package loading.
- Both steps stop at `cmd/svg2image/main.go:10:2: no required module provides package github.com/jilieryuyi/svg2image`. The new transformed Gradient/Pattern pixel assertions did not execute.
- This is the known module/import blocker, not evidence that the new assertions passed or failed. Per the user's instruction, the blocker remains documented while protocol work continues.

## L1985 — transformed filterRes StrokePaint parity

- Added `TestSVGFilterPositiveFilterResStrokePaintTransforms` to the existing `filter_test.go`.
- Exercises Gradient and Pattern StrokePaint under rotation, skewX (shear), and nonuniform scaling, with positive `filterRes` and pixel assertions at transformed stroke locations.
- Together with L1984, the selected transform families now have authored FillPaint and StrokePaint integration coverage for both paint-server types.
- No production change was made: current source paths already carry the target transform into Gradient sampling and Pattern contextual tile/sampling.
- **Status:** source audit 100% for selected transform handoff; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime assertions 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** no claim of exhaustive transform coverage. Nested transforms, transform-origin, singular matrices, cache-key collision/isolation across distinct transformed targets, and renderer differential checks remain open.
- **Next L1986:** add Pattern cache-isolation assertions for differently transformed and differently sized targets using visibly distinguishable objectBoundingBox content; inspect inverse/singular transform fail-closed behavior.

### L1985 verification update

- GitHub Actions push run [50465145988](https://github.com/jilieryuyi/go-svg/actions/runs/50465145988) completed with failure. The known `cmd/svg2image/main.go` unresolved import has continued to prevent package loading in this repository's `go test ./...` and `go vet ./...` workflow.
- L1985 transformed StrokePaint pixel assertions therefore remain unexecuted; no runtime pass/fail conclusion is claimed.

## L1986 — singular filterRes paint-server transforms

- Added `TestSVGFilterPositiveFilterResSingularPaintServerTransformsFailClosed` to the existing `filter_test.go`.
- Exercises userSpaceOnUse Gradient and Pattern servers whose transform is singular (`scale(0)), materialized through positive-filterRes FillPaint.
- The regression asserts transparent output at representative target pixels, matching the inverse-matrix failure path in both paint samplers.
- Existing Pattern cache tests already exercise exact target-matrix key separation, including every affine component and distinct affine target contexts; this increment therefore avoids duplicating those unit tests.
- **Status:** source-path audit and regression authoring complete; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime assertions 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** only zero-scale singular transforms are authored here. Near-singular matrices, nested transform composition, transformed-target cache behavior through filterRes, and differential renderer checks remain open.
- **Next L1987:** add a public-render integration case for one contextual Pattern reused by targets with distinct affine transforms and distinguishable objectBoundingBox content; inspect nested transform composition without duplicating existing matrix-key unit tests.

### L1986 verification update

- GitHub Actions push run [50465386182](https://github.com/jilieryuyi/go-svg/actions/runs/50465386182) completed with failure under the repository's existing CI workflow.
- As in prior increments, package-level verification is blocked by the unresolved `github.com/jilieryuyi/svg2image` import in `cmd/svg2image/main.go`; the L1986 runtime assertions are not verified.


## L1987 — filterRes Pattern context isolation across affine targets

- Added `TestSVGFilterPositiveFilterResPatternContextIsolatedAcrossAffineTargets` to the existing `filter_test.go`.
- Reuses one objectBoundingBox-content Pattern for two differently sized targets with distinct affine transforms (rotation versus skew plus nonuniform scale), both materialized through positive-filterRes FillPaint.
- Scans disjoint transformed target regions for visible Pattern pixels and checks that the target-relative raster results are not identical, guarding against contextual tile reuse across target geometry/matrix changes.
- No production change was made: this increment adds a public-render integration regression for the already-audited contextual cache identity; it does not duplicate the lower-level affine cache-key tests.
- **Status:** source-path audit 100% for the selected context handoff; regression authoring 100%; gofmt 0%; compilation 0%; focused tests 0%; full Go tests 0%; runtime pixel assertions 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** the test covers two disjoint affine contexts and one mixed transform pair. It does not exhaust nested transform composition, singular/near-singular matrices, transformed StrokePaint cache reuse, or all objectBoundingBox edge cases.
- **Next L1988:** inspect nested transform composition and add a focused positive-filterRes Pattern case where an ancestor transform composes with a child transform; compare the same target with and without the ancestor to detect double application or lost matrix components. Keep the regression in `filter_test.go`.

### L1987 verification update

- Runtime verification was not available in this remote edit. The new test is committed as source only; no formatting, compilation, focused test, full test, or pixel-pass claim is made.
- GitHub Actions remains temporarily non-blocking under the user's instruction. Its known package-loading failure is not counted as a test result.


## L1988 — filterRes Pattern nested transform composition

- Added `TestSVGFilterPositiveFilterResPatternNestedTransformComposition` to the existing `filter_test.go`.
- Compares a Pattern-backed FillPaint rendered through positive `filterRes` in two equivalent scenes: one with transforms split between an ancestor group and its child rectangle, and one with the same transform list flattened onto the rectangle.
- The regression compares the complete RGBA pixel buffers, so any lost, reordered, or double-applied ancestor/child matrix component is observable.
- The test keeps Pattern content in `objectBoundingBox` units and uses a mixed affine transform (translation, rotation, skew, and nonuniform scale).
- No production change was made; source-only regression coverage is added pending execution evidence.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** this checks one equivalent nested/flattened affine composition for Pattern FillPaint. It does not establish all transform-list order cases, nested viewport/viewBox transforms, transform-origin, StrokePaint parity, or near-singular matrices.
- **Next L1989:** audit SVG nested viewport and viewBox transform composition at the filterRes paint-input boundary; add a paired nested-svg versus equivalent flattened viewport regression where the implementation supports equivalent coordinate mapping.

### L1988 verification update

- The source edit was committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no test pass is claimed.
- The previously observed GitHub Actions module-loading blocker remains non-blocking per the user's instruction and must not be counted as a test result.


## L1989 — nested SVG viewport and viewBox Pattern mapping

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportViewBoxEquivalence` to the existing `filter_test.go`.
- Compares a nested SVG viewport (`x/y`, explicit viewport size, `viewBox`, and `preserveAspectRatio="none"`) against equivalent flattened rectangle geometry.
- Both scenes use the same objectBoundingBox-content Pattern and positive-filterRes FillPaint input; the regression compares every output pixel.
- This is a targeted equivalence case for a 2:1 viewport/viewBox mapping. It does not prove all preserveAspectRatio modes or nested viewport clipping semantics.
- No production change was made; this increment adds a regression to expose any mismatch in the existing nested viewport transform path.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Boundary:** only preserveAspectRatio=`none` with exact aspect-ratio match is covered. `meet`, `slice`, all alignment keywords, overflow clipping, nested viewport transforms, and viewBox-origin offsets remain open.
- **Next L1990:** cover preserveAspectRatio=`xMidYMid meet` with a non-matching viewport/viewBox aspect ratio; verify centering/letterboxing and viewport clipping against a manually equivalent flattened scene.

### L1989 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking under the user's instruction and is not counted as a test result.


## L1990 — preserveAspectRatio meet letterboxing at filterRes Pattern input

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportMeetLetterboxing` to the existing `filter_test.go`.
- Uses a 12x8 nested SVG viewport with a 6x2 viewBox and `preserveAspectRatio="xMidYMid meet"`; the expected content is a centered 12x4 rectangle.
- Compares the complete nested-viewport output against the manually flattened 12x4 geometry under positive-filterRes Pattern FillPaint.
- Adds explicit transparency assertions in the top and bottom letterbox bands.
- This covers one meet/alignment/aspect-ratio case only; it does not establish all alignment keywords, slice behavior, or nested viewport overflow policy.
- No production change was made; this increment is a targeted regression probe for viewBox fitting and Pattern paint-input coordinates.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1991:** cover `preserveAspectRatio="xMaxYMax meet"` with the same mismatched aspect ratio; verify the content is bottom/right aligned and the top/left letterbox bands remain transparent.

### L1990 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L1991 — xMaxYMax meet alignment at filterRes Pattern input

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportXMaxYMaxMeet` to the existing `filter_test.go`.
- Uses a 12x8 nested viewport and a 6x2 viewBox with `preserveAspectRatio="xMaxYMax meet"`; the 12x4 fitted content is bottom-aligned, starting at y=10, and right-aligned in the viewport.
- Compares every output pixel against equivalent flattened geometry under positive-filterRes Pattern FillPaint.
- Adds representative transparency checks across the top letterbox band; the fitted content spans the viewport width, so there is no horizontal letterbox band.
- **Scope:** one non-default meet alignment; other alignments, slice, clipping/overflow, and nonzero viewBox origin remain unverified.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1992:** cover `preserveAspectRatio="xMinYMin slice"` with a mismatched aspect ratio and compare the clipped viewport result to explicitly clipped flattened geometry.

### L1991 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L1992 — xMinYMin slice clipping at filterRes Pattern input

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportXMinYMinSlice` in the existing `filter_test.go`.
- Uses a 12x8 nested viewport and a 6x2 viewBox; `slice` scales the content to 24x8 and anchors it at the viewport's top-left.
- Compares nested viewport rendering with equivalent 24x8 flattened geometry constrained by an explicit user-space clipPath.
- Compares every output pixel under positive-filterRes Pattern FillPaint and checks representative pixels immediately outside the viewport remain transparent.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1993:** cover `preserveAspectRatio="xMaxYMax slice"` and verify the opposite overflow direction and bottom/right anchoring.

### L1992 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L1993 — xMaxYMax slice alignment at filterRes Pattern input

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportXMaxYMaxSlice` to the existing `filter_test.go`.
- Reuses a 12x8 viewport and 6x2 viewBox; `slice` produces 24x8 content. `xMaxYMax` anchors the content's right edge to the viewport's right edge, placing its left edge at x=-4.
- Compares nested viewport rendering with equivalent flattened geometry clipped by an explicit user-space clipPath.
- Compares every output pixel under positive-filterRes Pattern FillPaint and checks representative pixels outside the viewport remain transparent.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1994:** cover nonzero viewBox origins with `preserveAspectRatio="xMidYMid meet"` and verify origin translation is included in Pattern FillPaint mapping.

### L1993 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L1994 — nonzero viewBox origin at filterRes Pattern input

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportNonzeroViewBoxOrigin` to the existing `filter_test.go`.
- Uses `viewBox="3 2 6 2"` in a 12x8 nested viewport with `preserveAspectRatio="xMidYMid meet"`.
- The viewBox origin subtraction, meet scale, and vertical centering map the target to the same output geometry as a flattened rect at (8,8) sized 12x4.
- Compares every output pixel under positive-filterRes Pattern FillPaint and checks the top/bottom letterbox bands remain transparent.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1995:** use a nonzero viewBox origin with a child geometry offset from that origin, verifying that translation applies consistently to both geometry and objectBoundingBox Pattern mapping.

### L1994 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L1995 — offset child in nonzero viewBox

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportNonzeroViewBoxChildOffset` to the existing `filter_test.go`.
- Keeps `viewBox="3 2 6 2"` and positions the child at `x=4,y=2.5`, offset from the viewBox origin.
- Explicitly derives the mapped target as `x=10,y=9,width=6,height=2` under the meet transform.
- Compares every output pixel against the flattened target using positive-filterRes Pattern FillPaint and checks representative exterior pixels remain transparent.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1996:** cover a negative nonzero viewBox origin and an offset child, checking that signed origin translation and Pattern mapping remain aligned.

### L1995 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L1996 — negative viewBox origin with offset child

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportNegativeViewBoxOriginChildOffset` in the existing `filter_test.go`.
- Uses `viewBox="-3 -2 6 2"` and child geometry at `(-2,-1.5)`, exercising signed subtraction of negative viewBox origins.
- The meet transform maps the child to `(10,9)` with size `6x2`; the flattened equivalent is compared pixel-for-pixel under positive-filterRes Pattern FillPaint.
- Checks representative pixels outside the transformed child remain transparent.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L1997:** exercise `preserveAspectRatio="none"` with a nonzero, negative viewBox origin to validate independent x/y scaling and Pattern mapping.

### L1996 verification update

- Test source and planning updates are committed remotely. Formatting, compilation, and runtime execution were not available in this edit session; no pass is claimed.
- Existing GitHub Actions package-loading failure remains non-blocking and is not counted as a test result.


## L2011 — ClipPath child use placement and transform composition

- Added `TestClipPathUsePlacementAndTransformCompositionMatchesFlattenedGeometry` to the existing `engine_viewport_test.go`.
- The fixture combines `use x/y`, non-uniform `use transform`, and a transform on the directly referenced rectangle. It compares the complete raster against an equivalent flattened rectangle and checks representative interior/exterior pixels.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; runtime pixel comparison 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L2012:** audit ClipPath child `use` inheritance and computed presentation properties against SVG 1.1 instance-tree semantics, separating normative requirements from renderer-specific unsupported behavior.

### L2011 verification update

- Source and planning updates are committed remotely. No local Go runtime was available in this edit session, so formatting, compilation, and execution are not claimed.
- GitHub Actions package-loading failures remain non-blocking under the user's instruction and are not counted as feature-test results.


## L2012 — ClipPath use instance inheritance and display applicability

- Removed the incorrect display:none early return for referenced clipPath resources in `engine.go`.
- Added `TestClipPathDisplayNoneDoesNotDisableReferencedClip` for display:none on the clipPath and its ancestor.
- Added `TestClipPathUseInheritsClipRuleFromInstanceContext` to check even-odd clipping inherited from clipPath rather than the referenced path's original parent.
- **Status:** implementation authoring 100%; regression authoring 100%; gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L2013:** test visibility inheritance and display suppression on the actual clipPath child/use instance, distinguishing it from display applicability on the clipPath resource itself.

### L2012 verification update

- Implementation, regression, and planning updates are committed remotely. Formatting, compilation, and execution have not been run in this edit session; no pass is claimed.
- GitHub Actions package-loading failures remain non-blocking per project instruction and are not counted as feature-test results.


## L2013 — ClipPath child visibility and display contribution

- Added `TestClipPathInvisibleChildrenDoNotContribute` for display:none, visibility:hidden, and visibility:collapse child geometry.
- Added `TestClipPathUseVisibilityAppliesToInstance` for hidden/collapsed use instances and an explicit visible override of inherited hidden visibility.
- **Status:** regression authoring 100%; implementation change 0% (pending runtime evidence); gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L2014:** audit clipPath ancestor property inheritance versus the referencing element, then verify inherited visibility, clip-rule, fill-rule, and custom properties at the clipPath resource boundary.

### L2013 verification update

- Tests and planning records are committed remotely. No local Go runtime was available in this edit session; no test pass is claimed.
- GitHub Actions package-loading failures remain non-blocking per project instruction and are not counted as feature-test results.


## L2014 — ClipPath resource-ancestor inheritance boundary

- Added `TestClipPathInheritsFromResourceAncestorsNotReferencingElement` for resource-vs-target conflicts in inherited clip-rule, custom-property resolution, and visibility.
- **Status:** regression authoring 100%; implementation change 0% (pending runtime evidence); gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L2015:** inspect clipPath's own `clip-path` and child-level `clip-path` inheritance/intersection behavior, including the rule that clipPath resources do not inherit clipping paths from their document ancestors.

### L2014 verification update

- Tests and planning records are committed remotely. Runtime validation remains pending; no pass is claimed.
- GitHub Actions package-loading failures remain non-blocking per project instruction and are not counted as feature-test results.


## L2015 — ClipPath resource/child clip-path composition

- Added `TestClipPathResourceAndChildClipPathComposition` with resource-level intersection, child-level pre-OR clipping, and ancestor clipping isolation cases.
- **Status:** regression authoring 100%; implementation change 0% (pending runtime evidence); gofmt 0%; compilation 0%; focused test 0%; full test suite 0%; independent-renderer comparison 0%; acceptance 0%.
- **Next L2016:** test nested clipPath references, self-reference and indirect cycles, and ensure cycle handling is fail-closed without suppressing unrelated sibling geometry.

### L2015 verification update

- Regression source and planning records are committed remotely. Runtime validation remains pending; no pass is claimed.
- GitHub Actions package-loading failures remain non-blocking per project instruction and are not counted as feature-test results.


## L2026 — ClipPath default transform-box viewBox reference

- Added `TestClipPathDefaultTransformBoxUsesViewportViewBox` in the existing `engine_viewport_test.go`.
- Confirms that the default SVG transform reference box for this ClipPath is the active viewport viewBox: a 90-degree rotation around `transform-origin: 50% 50%` is compared pixel-for-pixel with the equivalent explicit matrix around the 80×40 viewport center.
- This complements L2025's explicit `transform-box: fill-box` child-geometry reference test; both tests remain grouped in the same viewport test file.
- **Status:** source audit 100%; regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2027:** cover non-zero viewBox origin with default `transform-box: view-box`, ensuring percentage transform-origin resolves from the active viewBox dimensions and its origin translation is applied exactly once.



## L2027 — ClipPath default viewBox reference with non-zero origin

- Added `TestClipPathDefaultTransformBoxUsesNonzeroViewBoxOrigin` in the existing `engine_viewport_test.go`.
- The fixture uses a non-zero viewBox origin and percentage transform-origin, then compares the full raster with an equivalent explicit matrix around the computed viewBox center.
- This extends L2026 from zero-origin viewport coordinates to signed/non-zero viewBox coordinates.
- **Status:** source audit 100%; regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2028:** test transform-origin keyword and length forms against equivalent percentage coordinates on the same viewBox reference box, then continue ClipPath transform/resource composition.



## L2028 — viewBox transform-origin keyword and length equivalence

- Added `TestClipPathDefaultViewBoxTransformOriginKeywordAndLengthEquivalence` to the existing `engine_viewport_test.go`.
- Compares percentage, keyword, and length forms of the same transform origin under a non-zero viewBox, using full-raster equality.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2029:** cover ClipPath transform composition with nested Group transforms, including transform order and non-uniform scaling.



## L2029 — nested Group transform composition inside ClipPath

- Added `TestClipPathNestedGroupTransformsMatchCombinedTransform` in the existing `engine_viewport_test.go`.
- Verifies that an outer translation and inner non-uniform scale inside a ClipPath produce the same full raster as the equivalent combined transform list.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2030:** test ClipPath child transforms combined with an active nested SVG viewport/viewBox, including viewport scaling and non-zero viewBox origin.



## L2030 — nested SVG viewport and viewBox inside ClipPath

- Added `TestClipPathNestedSVGViewBoxMatchesEquivalentGroupTransform` in the existing `engine_viewport_test.go`.
- Compares a nested SVG element's non-zero-origin viewBox mapping with the equivalent translation and uniform scale on a Group.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2031:** isolate nested SVG viewport overflow clipping from the viewBox mapping, then test its interaction with ClipPath bounds.



## L2031 — nested SVG viewport overflow clipping inside ClipPath

- Added `TestClipPathNestedSVGViewportOverflowClipping` in the existing `engine_viewport_test.go`.
- Verifies default overflow against explicit hidden, and verifies visible overflow exposes child geometry beyond the nested SVG viewport.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2032:** test the intersection of nested viewport clipping and ClipPath bounds, including non-zero viewBox origins and partially overlapping edges.



## L2032 — nested SVG viewport and child ClipPath intersection

- Added `TestClipPathNestedSVGViewportIntersectsChildClipPath` in the existing `engine_viewport_test.go`.
- Verifies the intersection of a nested SVG viewport and a child clip-path with a non-zero nested viewBox origin, plus a disjoint case.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2033:** cover nested viewport clipping with `preserveAspectRatio` meet/slice/none and verify the resulting clip geometry.



## L2033 — nested SVG preserveAspectRatio in ClipPath

- Added `TestClipPathNestedSVGPreserveAspectRatioModes` in the existing `engine_viewport_test.go`.
- Compares full raster output for `xMidYMid meet`, `xMidYMid slice`, and `none` when nested viewBox and viewport aspect ratios differ.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2034:** verify preserveAspectRatio alignment variants (xMin/xMid/xMax and YMin/YMid/YMax) and the placement of meet letterboxing.



## L2034 — nested SVG preserveAspectRatio meet alignment

- Added `TestClipPathNestedSVGPreserveAspectRatioMeetAlignment` in the existing `engine_viewport_test.go`.
- Horizontal letterboxing checks `xMinYMid meet`, `xMidYMid meet`, and `xMaxYMid meet`; vertical letterboxing checks `xMidYMin meet`, `xMidYMid meet`, and `xMidYMax meet`.
- Fixtures use non-zero viewBox origins and assert both interior painted samples and letterbox transparency.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2035:** verify `slice` alignment and viewport clipping at the four edges, including non-centered alignments.



## L2035 — nested SVG preserveAspectRatio slice alignment

- Added `TestClipPathNestedSVGPreserveAspectRatioSliceAlignment` in the existing `engine_viewport_test.go`.
- Horizontal cases distinguish `xMin/xMid/xMax slice`; vertical cases distinguish `YMin/YMid/YMax slice`. Both use non-zero viewBox origins and one-sided child geometry so alignment shifts are visible.
- Added an explicit right-edge viewport clipping assertion for content enlarged by `slice`.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2036:** exercise the full nine-way X/Y alignment matrix with slice and check corner clipping, including mixed alignments such as `xMinYMax` and `xMaxYMin`.



## L2036 — nested SVG preserveAspectRatio nine-way slice alignment

- Added `TestClipPathNestedSVGPreserveAspectRatioSliceNineWayAlignment` in the existing `engine_viewport_test.go`.
- Covers all nine X/Y alignment combinations with `slice`. The deliberately horizontal-only overflow distinguishes X crop offsets while asserting Y alignment does not shift content when no vertical letterboxing/cropping is needed.
- Checks painted samples within the nested viewport and transparent samples at its bottom/right exterior boundaries.
- **Status:** regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2037:** cover slice clipping at all four viewport edges using child geometry extending beyond every side, then verify mixed alignment against explicitly flattened equivalents.



## L2046 — fractional objectBoundingBox Mask region under target transforms

- Added `TestObjectBoundingBoxMaskFractionalRegionMatchesUserSpaceUnderTransforms` to the existing `engine_viewport_test.go`.
- The fixture compares objectBoundingBox region/content coordinates against equivalent userSpaceOnUse coordinates on a fractional target under translation, rotation, and non-uniform scale. Full-raster equality checks mapping and edge consistency.
- **Status:** implementation change 0% (no renderer change required by this probe); regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Authored evidence only; no test pass claimed.
- **Next L2047:** extend Mask region coordinate equivalence to nested SVG viewBox with a nonzero origin and a transformed target, then continue the remaining Mask/filter interaction audit.

### L2046 verification update

- The test and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived as requested and are not counted as feature-test results.


## L2047 — nested viewBox and transformed objectBoundingBox Mask mapping

- Added `TestNestedSVGObjectBoundingBoxMaskViewBoxAndTransformEquivalence` to the existing `engine_viewport_test.go`.
- Combines a non-zero nested viewBox origin, independent X/Y viewBox scaling, objectBoundingBox region/content coordinates, and ancestor translation/rotation. The nested render is compared pixel-for-pixel with equivalent flattened outer-space geometry.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2048:** cover objectBoundingBox Mask mapping when the target geometry has fractional bounds and a nested viewBox uses meet/slice alignment, including viewport-edge clipping; then audit Mask interactions with Filter and ClipPath.

### L2047 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2048 — fractional Mask mapping with nested viewBox meet/slice

- Added `TestNestedSVGObjectBoundingBoxMaskMeetSliceAndViewportClip` to the existing `engine_viewport_test.go`.
- Adds two equivalence subtests: meet with vertical letterboxing and slice with horizontal cropping. Both use fractional target bounds and ancestor translation/rotation; flattened references use equivalent outer-space coordinates and an explicit nested viewport clip.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2049:** audit Mask + ClipPath interaction under nested viewport transforms, then Mask + Filter region interaction; keep each related regression in the existing viewport test file.

### L2048 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2049 — Mask + ClipPath interaction under nested viewport transform

- Added `TestNestedSVGObjectBoundingBoxMaskIntersectsClipPathUnderTransform` to the existing `engine_viewport_test.go`.
- Combines an objectBoundingBox Mask, a userSpaceOnUse ClipPath, nested SVG viewport clipping, and ancestor translation/rotation. The nested output is compared pixel-for-pixel with equivalent flattened target and clip geometry.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2050:** audit Mask + Filter region interaction on nested transformed targets, including fractional filter bounds and clipping/compositing order; retain related tests in `engine_viewport_test.go`.

### L2049 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2050 — Mask + Filter region interaction under nested viewport transform

- Added `TestNestedSVGObjectBoundingBoxMaskAndFilterRegionEquivalence` to the existing `engine_viewport_test.go`.
- Combines objectBoundingBox Mask region/content and objectBoundingBox Filter region on a fractional-bounds target with Gaussian blur, nested SVG viewport clipping, and ancestor translation/rotation. Compares nested and flattened full rasters.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2051:** extend the interaction audit to Filter + ClipPath + Mask ordering, including filter overflow at the nested viewport edge and alpha behavior; keep related cases in `engine_viewport_test.go`.

### L2050 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2051 — Filter + ClipPath + Mask composition order

- Added `TestNestedSVGFilterClipPathMaskCompositionOrder` to the existing `engine_viewport_test.go`.
- Combines objectBoundingBox Filter and Mask with Gaussian blur, userSpaceOnUse child ClipPath, nested viewport clipping, fractional target bounds, and ancestor translation/rotation. Compares complete nested and flattened rasters.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2052:** add explicit alpha-mask edge cases for filtered semi-transparent content, including luminance-vs-alpha behavior and mask/filter overflow near nested viewport boundaries; continue in `engine_viewport_test.go`.

### L2051 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2052 — Alpha/Luminance Mask distinction with translucent Filter output

- Added `TestNestedSVGFilterSemiTransparentContentAlphaVsLuminanceMask` to the existing `engine_viewport_test.go`.
- Compares nested and flattened full rasters for alpha and luminance masks using opaque black mask content, semi-transparent target paint, Gaussian blur, child ClipPath, fractional bounds, viewport clipping, and ancestor transform. Also checks aggregate alpha differs between the two mask modes.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2053:** audit mask-region overflow and filter-region overflow independently at nested viewport boundaries, including partially transparent edge pixels and clip order; retain related cases in `engine_viewport_test.go`.

### L2052 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2053 — Filter/Mask region overflow at nested viewport edges

- Added `TestNestedSVGFilterAndMaskRegionOverflowAtViewportEdges` to the existing `engine_viewport_test.go`.
- Exercises expanded objectBoundingBox Filter and Mask regions around a fractional target, Gaussian blur, partial-alpha mask content, child ClipPath, nested viewport clipping, and ancestor translation/rotation. Compares nested and flattened full rasters and checks for partial-alpha output pixels.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2054:** isolate Filter-region overflow from Mask-region overflow, then reverse which region extends beyond the target to detect incorrect shared-bound calculations; keep tests grouped in `engine_viewport_test.go`.

### L2053 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2054 — Filter region expansion independent of Mask region

- Added `TestNestedSVGFilterRegionExpansionKeepsMaskRegionIndependent` to the existing `engine_viewport_test.go`.
- Keeps objectBoundingBox Mask region fixed while changing only the objectBoundingBox Filter region; compares tight and expanded cases between nested and flattened geometry under Gaussian blur, fractional bounds, viewport clipping, and ancestor transform.
- **Status:** source/regression authoring 100%; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2055:** reverse the isolation: expand Mask region while keeping Filter region fixed, and verify Mask changes do not enlarge filter intermediate bounds or alter blur clipping.

### L2054 verification update

- Test source and all planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.



## L2055 — Mask region expansion independent of Filter region

- Added `TestNestedSVGMaskRegionExpansionKeepsFilterRegionIndependent` to the existing `engine_viewport_test.go`.
- Holds a broad objectBoundingBox Filter region and Gaussian blur fixed while comparing tight and expanded objectBoundingBox Mask regions on a fractional target under ancestor translation/rotation and nested viewport clipping.
- Each nested rendering is compared pixel-for-pixel with equivalent flattened geometry and an explicit viewport ClipPath; expanded and tight Mask outputs must differ observably.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2056:** test the converse interaction at the primitive level: keep Filter and Mask regions fixed while expanding the GaussianBlur output via `stdDeviation`, proving Filter region is the hard primitive clip and Mask region remains an independent post-filter constraint.


### L2055 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.



## L2056 — GaussianBlur primitive subregion hard clipping

- Added `TestGaussianBlurPrimitiveSubregionHardClipWithinFilterRegion` to the existing `engine_viewport_test.go`.
- Uses a fixed, larger userSpaceOnUse Filter region and independently varies the `feGaussianBlur` primitive's `x/y/width/height` hard-clipping subregion.
- Verifies that changing `stdDeviation` changes pixels only inside a fixed primitive subregion, widening only the primitive subregion changes the raster, and output never escapes the enclosing Filter region.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2057:** verify primitive subregion defaults and unions for a linear primitive chain, including explicit versus implicit `in/result` references and clipping propagation between consecutive primitives.


### L2056 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2057 — Filter primitive result references and implicit chain input

- Added `TestSVGFilterImplicitAndExplicitPrimitiveResultChainEquivalence` to the existing `filter_test.go`, keeping related Filter primitive tests together.
- Builds a three-step `feOffset` chain: the first primitive names its output with `result="shifted"`; the second omits `in` or explicitly consumes `in="shifted"`; the third explicitly consumes the second named result.
- Requires pixel-identical full rasters for implicit and explicit input forms, checks the final ordered offset location, and checks that the replaced SourceGraphic/intermediate positions do not leak into final output.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2058:** exercise named results across primitive subregion clipping: verify a downstream primitive receives the clipped intermediate surface, not unclipped pre-subregion pixels, and distinguish this from the enclosing Filter region.


### L2057 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2058 — Named intermediate results preserve primitive subregion clipping

- Added `TestSVGFilterNamedResultCarriesPrimitiveSubregionClipToNextPrimitive` to the existing `filter_test.go`.
- Creates a first primitive surface with pixels across the full raster, commits it with a smaller primitive subregion and a named result, then resolves that named result for a downstream primitive whose own output subregion is the full Filter raster.
- Verifies the producer's pixels outside its primitive subregion are transparent in the named intermediate and remain transparent downstream; checks interior pixels, result-region metadata, and the downstream CURRENT region.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2059:** cover primitive subregion defaulting when x/y/width/height are omitted, including the default-to-filter-region case and input-dependent bounds for primitives consuming prior results.


### L2058 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2059 — All-omitted primitive subregion defaults

- Added `TestSVGFilterPrimitiveRegionAllOmittedUsesInputSubregionDefault` to the existing `filter_test.go`.
- Covers the all-omitted `x/y/width/height` case with a narrowed prior named-result input, a built-in input whose default is the enclosing Filter region, an input crossing the Filter boundary, and an empty input.
- Confirms the resolved primitive region follows the input-derived default and is intersected with the enclosing Filter region; existing L573-L575 tests continue to cover independent partial-component defaults and all component-presence combinations.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2060:** validate multi-input primitive default subregions as the union of both input regions, including omitted `in/in2`, explicit named inputs, and empty operands.


### L2059 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2060 — Multi-input primitive default-region unions

- Added `TestSVGFilterMultiInputPrimitiveDefaultRegionUsesClippedOperandUnion` to the existing `filter_test.go`.
- Covers omitted `in/in2` defaults, explicit disjoint named operands, the distinct CURRENT versus SourceGraphic defaults, clipping of operands that cross the Filter boundary, and one/both empty named-result inputs.
- This supplements the existing multi-input dispatch and render-equivalence tests for `feBlend`, `feComposite`, and `feDisplacementMap`; no new test file was created.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2061:** verify that multi-input default-region unions are applied consistently by the actual primitive renderer and partial-output dependency analysis, not only by the region helper.


### L2060 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2061 — Multi-input partial dependency propagation

- Added `TestSVGFilterMultiInputPartialDependencyUsesBothProducerSubregions` to the existing `filter_test.go`.
- Exercises the reverse dependency planner for a partial `feComposite` output: both named-result producers must be requested, and each request must be intersected with that producer's committed primitive subregion.
- This complements existing end-to-end SVG render regressions for multi-input primitives and the L2060 input-union helper test. It specifically closes the analysis-side gap rather than merely repeating helper-level union assertions.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2062:** compare partial-region rendering with full rendering cropped to the same requested rectangle for multi-input chains, including a downstream named-result consumer.


### L2061 verification update

- Test source and planning records are committed to `main`. Formatting, compilation, and execution have not been run in this session; no pass is claimed.
- Existing end-to-end rendering tests remain source-level evidence only until executed.
- GitHub Actions failures remain temporarily waived per project instruction and are not counted as feature-test results.


## L2062 — End-to-end multi-input named-result union

- Added `TestSVGFilterMultiInputNamedResultUnionSurvivesDownstreamConsumer` to the existing `filter_test.go`.
- Exercises actual SVG rendering: two disjoint `feFlood` producer regions feed `feBlend` through named `in`/`in2` references; a downstream `feOffset` consumes the named combined result.
- Checks both colored regions survive, the gap remains transparent, and pixels outside the enclosing Filter region do not leak.
- **Status:** test source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2063:** exercise the same union behavior for `feComposite` and `feDisplacementMap`, including omitted-input defaults and explicit named inputs.


### L2062 verification update

- The end-to-end SVG regression and planning records are committed to `main` and read back.
- Formatting, compilation, focused execution, and full-suite execution remain pending.
- Existing CI failures remain temporarily waived per project instruction and are not counted as passing verification.


## L2063 — Composite and DisplacementMap named-input rendering

- Added `TestSVGFilterCompositeAndDisplacementMapNamedInputUnionsRender` to the existing `filter_test.go`.
- Exercises actual `Render` calls for `feComposite operator="over"` and `feDisplacementMap scale="0"`, both consuming two disjoint named `feFlood` results.
- Checks the Composite retains both colored operands; DisplacementMap retains its primary source; both cases preserve the transparent gap and Filter exterior.
- **Status:** test source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2064:** verify nonzero displacement sampling across the map input's own subregion boundaries and compare partial output against a full-render crop.


### L2063 verification update

- End-to-end SVG test and plan records are committed to `main`; files were read back.
- Formatting, compilation, and test execution remain pending; no runtime pass is claimed.


## L2064 — DisplacementMap viewport-crop equivalence

- Added `TestSVGFilterDisplacementMapViewportCropMatchesFullRenderCrop` to the existing `filter_test.go`.
- Exercises a non-zero-scale displacement map whose named primary source and named map occupy different subregions, followed by a named-result consumer.
- Compares every pixel of a cropped viewport render with the corresponding pixels from a full render. This checks that viewport cropping does not alter displacement sampling or named-result propagation.
- **Status:** test source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2065:** add explicit boundary assertions for map samples just inside and outside the map producer's committed subregion, including transparent map pixels and non-zero displacement.


### L2064 verification update

- The crop-equivalence regression and planning records are committed to `main` and read back.
- Formatting, compilation, and focused/full test execution remain pending; no runtime pass is claimed.


## L2065 — DisplacementMap producer-subregion sampling boundaries

- Added `TestSVGFilterDisplacementMapSamplesMapProducerSubregionBoundaries` to the existing `filter_test.go`.
- Models a full-sized intermediate surface whose opaque map pixels are restricted to a committed producer subregion; all pixels outside it remain transparent black.
- Checks non-zero displacement at the four subregion edges: immediately inside samples the positive half-scale offset, while immediately outside samples the negative half-scale offset. Both selected channels are exercised, including top/bottom boundaries.
- No new test file was created and no production behavior was changed without evidence of a defect.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2066:** compare partial-region execution against a full-render crop for a displacement map whose requested output crosses each edge of its named map producer subregion, including fractional/bilinear source samples.

### L2065 verification update

- Test source and planning records are committed directly to `main`.
- Formatting, compilation, focused execution, and full-suite execution remain pending; no runtime pass is claimed.
- GitHub Actions failures remain temporarily waived and are not counted as passing verification.


## L2066 — Fractional DisplacementMap producer-region crop equivalence

- Added `TestSVGFilterDisplacementMapFractionalProducerRegionCropMatchesFullRender` to the existing `filter_test.go`.
- Uses a fractional-coordinate named `feFlood` map producer, non-zero displacement scale, explicit R/G channel selectors, and a cropped viewport that intersects the producer region. Compares every cropped output pixel with the corresponding full-render pixel.
- Complements L2064's integer-aligned crop and L2065's direct producer-boundary sampling checks.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2067:** add fractional alpha/color map samples and verify premultiplied storage is correctly unpremultiplied for channel selection at producer boundaries.

### L2066 verification update

- Test source committed directly to `main`; formatting, compilation, and execution remain pending.
- GitHub Actions failures remain temporarily waived and are not counted as passing verification.


### L2066 verification update

- The regression source and all five planning/coverage records are committed to `main`.
- GitHub Actions push run `50481954614` was observed in **queued** state at the time of inspection; no result is available yet.
- Formatting, compilation, focused runtime, full-suite runtime, independent renderer comparison, and acceptance are still unverified. A queued workflow is not a passing test.


## L2067 — DisplacementMap premultiplied RGB and alpha selectors

- Added `TestSVGFilterDisplacementMapUnpremultipliesRGBButNotAlpha` to the existing `filter_test.go`.
- Uses explicitly controlled premultiplied RGBA byte samples to distinguish RGB channel unpremultiplication from alpha-channel selection; also checks that a fully transparent map sample behaves as transparent black.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2068:** verify fractional map-coordinate sampling and interpolation around partially transparent map pixels through the public filter pipeline, rather than only the low-level sampler.


### L2067 verification update

- Regression source and planning records are committed directly to `main`; the test was corrected to isolate X-channel displacement so alpha-based Y displacement cannot invalidate the pixel expectations.
- GitHub Actions push run `50482154565` was observed **in_progress** at inspection time; no conclusion is available.
- Local gofmt, compilation, focused runtime, full-suite runtime, independent renderer comparison, and acceptance remain unverified. Do not count the running workflow as a pass.


## L2068 — Fractional displacement sampling with partial alpha

- Added `TestSVGFilterDisplacementMapFractionalSampleKeepsPremultipliedSource` to the existing `filter_test.go`.
- A partially transparent map pixel produces a fractional X displacement after RGB unpremultiplication. The displaced source sample crosses a partially transparent/transparent edge and must retain premultiplied bilinear output.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2069:** exercise the same fractional sample through public SVG rendering and compare sRGB/linearRGB behavior with an independent reference.


## L2069 — Public partial-alpha displacement, color space, and crop parity

- Added `TestSVGFilterDisplacementMapPartialAlphaLinearRGBCropMatchesFullRender` to the existing `filter_test.go`.
- Exercises public `Render` with a fractional `feFlood` map producer at 50% opacity and `feDisplacementMap`; compares every cropped pixel with its full-render counterpart in both sRGB and linearRGB.
- Includes a source color edge so the converted map channel must produce a distinguishable displacement between the two interpolation spaces.
- **CI diagnosis:** run `50482320311` fails before tests execute because `cmd/svg2image/main.go` imports `github.com/jilieryuyi/svg2image`, which is not provided by this module (`go.mod` declares `github.com/jilieryuyi/go-svg`). This is the existing CLI/module-path mismatch; per project instruction it is not a blocker for SVG protocol development.
- **Status:** regression source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no pass claimed.
- **Next L2070:** add public-render coverage for non-zero-alpha map RGB selectors across all R/G/B/A combinations and default Alpha selection, including a transparent-map exterior.


### L2069 verification update

- GitHub Actions push run `50482670717` was observed **queued** for the documentation commit at inspection time; its result is not yet known.
- The previous completed run `50482320311` confirms the existing CI failure occurs before package tests: the CLI import path `github.com/jilieryuyi/svg2image` does not match this module's declared path `github.com/jilieryuyi/go-svg`.
- The L2069 test remains source-reviewed only; no formatting, compile, focused runtime, full-suite, independent browser comparison, or acceptance result is claimed.


## L2070 — All displacement channel selectors and Alpha default

- Added `TestDisplacementMapSelectsEachUnpremultipliedChannel` to the existing `filter_test.go`. It exercises R/G/B/A independently with partially transparent map pixels and computes the expected fractional horizontal sample from each unassociated channel value.
- Added public `Render` coverage proving an omitted `xChannelSelector` matches explicit `A`.
- Test fixture uses multiple identical source rows so the independently selected Y channel cannot accidentally attenuate the horizontal-channel assertion.
- **CI diagnosis confirmed:** run `50482715359` fails in both `go test ./...` and `go vet ./...` before package execution: `cmd/svg2image/main.go:10:2: no required module provides package github.com/jilieryuyi/svg2image`. `go.mod` declares `github.com/jilieryuyi/go-svg`. This is the pre-existing CLI import/module-path mismatch, not a test assertion failure.
- **Status:** test source committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent renderer comparison 0%; acceptance 0%. No pass claimed.
- **Next L2071:** public-render matrix for R/G/B/A selection under partial map alpha, plus transparent map-exterior and zero-alpha behavior; consolidate into this test file.


### L2070 fixture correction

- Follow-up source review caught an incomplete row-loop edit in the new selector fixture. Corrected the fixture so both source and map surfaces cover three rows and the selected Y channel samples equivalent rows; this isolates the horizontal selector calculation. Correction commit: `6da6b28fe83a8f752eb89e89ed250679d83ef8d9`.
- The prior queued run `50483424738` was triggered before this correction and is not evidence for the corrected source. A fresh workflow is expected from the correction commit.


- Additional source-review hardening: the public default-Alpha fixture now declares a user-space filter region covering the rendered viewport, preventing a vacuous equality caused by clipping the source graphic. Commit: `7da4c70987592f8712e08f25e6ec16a1ec97bd43`.
- Workflow `50483518325` was queued for this latest test-source commit at the time of inspection. Its result is pending; formatting and runtime remain unverified.

## L2084 — Reverse primitive/filter color-interpolation precedence

- Added TestSVGFilterBlendPrimitiveSRGBOverridesFilterLinearRGB to the existing filter_chain_region_test.go.
- Filter-level linearRGB is explicitly overridden by primitive-level sRGB for an overlapping mid-gray screen blend. The expected output (about 192) is deliberately distinct from inherited linearRGB (about 167).
- Complements L2083 so both directions of primitive-over-filter precedence have authored regression coverage without creating another test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next:** execute L2083/L2084 together with L2077/L2080 and compare both override directions against an independent renderer.

## L2085 — Public DisplacementMap channel selectors with partial alpha

- Added TestSVGFilterDisplacementMapPublicSelectorsUsePartialAlphaChannels to the existing filter_test.go.
- Exercises public Render with a 50%-opacity #ff8040 feFlood map producer and each R/G/B/A xChannelSelector.
- RGB expectations use the unassociated #ff8040 channels; Alpha uses the map coverage value. An opaque horizontal grayscale ramp makes the fractional source sample observable.
- Keeps all DisplacementMap regression cases grouped in filter_test.go; no new test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2086:** public-render coverage for transparent map exterior and zero-alpha RGB selection, followed by reference-renderer comparison.

## L2086 — Transparent displacement-map exterior selectors

- Added TestSVGFilterDisplacementMapTransparentExteriorUsesZeroChannels to the existing filter_test.go.
- Public Render coverage iterates R/G/B/A xChannelSelector values with a red feFlood restricted to a subregion. Outside that subregion the map is transparent black and therefore contributes zero channel values; an interior pixel checks the opaque red map displacement.
- Keeps DisplacementMap cases grouped in filter_test.go; no new test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2087:** cover zero-alpha input semantics and source sampling at primitive-region edges, then compare with a reference renderer.

## L2087 — Zero-alpha displacement map selectors

- Added TestSVGFilterDisplacementMapZeroAlphaMapSelectorsAgree to the existing filter_test.go.
- Public Render fixture uses a fully transparent feFlood map. Since premultiplied RGB and Alpha are all zero, R/G/B selectors must agree with Alpha and apply the same negative half-scale displacement.
- Test also checks the expected source-ramp sample. No new test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2088:** cover primitive-region boundary sampling, fractional source coordinates, and transparent source-edge behavior.

## L2088 — Transparent source-edge bilinear sampling

- Added TestDisplacementMapBilinearSamplingAcrossTransparentSourceEdges to the existing filter_test.go.
- Uses non-zero source bounds and tests both horizontal edges. A half-pixel sample outside the source must blend the in-bounds edge pixel at 50% with transparent black at 50%, including the resulting Alpha.
- Keeps the test in the existing DisplacementMap test group; no new file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2089:** exercise fractional sampling via public Render using partially transparent SourceGraphic edges and check premultiplied interpolation.

## L2088 review correction and L2089 — fractional source sampling

- **L2088 correction:** map G is now 128 with yChannelSelector=G, yielding approximately zero vertical displacement. This ensures the one-row source-edge test isolates horizontal transparent-edge sampling rather than sampling outside the image vertically.
- **L2089:** added TestSVGFilterDisplacementMapFractionalSamplingPremultipliesSourceAlpha to the existing filter_test.go.
- Uses public Render with a half-pixel displacement between opaque red and half-transparent blue source pixels. Checks premultiplied output channels and alpha (approximately R=128, B=64, A=191).
- No new test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2090:** cover two-dimensional fractional displacement and transparent source corners.

## L2090 — two-dimensional premultiplied displacement sampling

- Added TestDisplacementMapBilinearSamplingTwoDimensionalPremultipliedCorners to the existing filter_test.go (no new test file).
- Samples a 2×2 source at the center of its four-pixel footprint. The corners have distinct premultiplied RGBA values; one corner is fully transparent.
- Expected interpolated result: premultiplied RGBA(64,32,32,128).
- Corrected L2089's explanatory comment to reflect its actual #008000 map: horizontal displacement -0.5, vertical displacement approximately zero.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2091:** public Render coverage for two-axis fractional displacement and transparent source corners.

## L2091 — public two-axis fractional displacement

- Added TestSVGFilterDisplacementMapTwoAxisFractionalTransparentCorners to the existing filter_test.go.
- Uses public Render with an opaque black displacement map, selecting -0.5 on both axes.
- The four source-corner alpha values are 255, 128, 128, and 0; bilinear interpolation at the center should yield alpha approximately 128.
- No new test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2092:** inspect coordinate/rasterization semantics and extend source-boundary coverage to all four sides.

## L2092 — all four source-boundary directions

- Added TestDisplacementMapBilinearSamplingAllFourSourceEdges to the existing filter_test.go.
- Uses a constant 2×2 premultiplied source and tests left, right, top, and bottom independently. Each sample crosses the selected boundary by half a pixel; the orthogonal axis remains fully in-bounds.
- Expected result in each case is half of source RGBA: (50,30,10,100).
- No new test file.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2093:** public Render tests for clipped source/filter subregions interacting with displacement sampling.

## L2093 — Filter region and primitive subregion interaction

- Added TestSVGFilterDisplacementMapRespectsFilterAndMapSubregions to filter_test.go.
- Public Render fixture uses filter region [2,6)×[0,3) and narrower feFlood map subregion [3,5)×[0,3).
- Verifies final output is transparent outside the filter region; outside the flood subregion the map is transparent black and selects a negative half-scale displacement; inside the flood subregion the red map selects a positive half-scale displacement.
- Expected source ramp samples: destination x=2 reads source x=1; destination x=3 reads source x=4.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; expected pixel values still require runtime/spec comparison.
- **Next L2094:** validate SourceGraphic sampling semantics at filter-region boundaries and compare this fixture with an independent renderer.



## L2094 — SourceGraphic input clipping at the Filter boundary

- Added `TestSVGFilterDisplacementMapClipsSourceGraphicAtFilterRegionBoundary` to the existing `filter_test.go`.
- The Filter region is `[2,6)×[0,3)`. An opaque black displacement map samples one pixel left of the region at the first output pixel; the repeated source rows isolate horizontal clipping, and that SourceGraphic sample must be transparent. The adjacent in-region sample remains opaque and retains its grayscale value.
- Covers the distinction between clipping filter primitive input images to the Filter region and clipping the final output. No new test file.
- Specification basis: Filter Effects Level 1 §9.4 says the Filter region is a hard clip on filter primitive input images.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2095:** compare SourceAlpha and SourceGraphic clipping at the Filter boundary and check primitive-subregion input clipping separately.


## L2095 — SourceAlpha input clipping at the Filter boundary

- Added `TestSVGFilterDisplacementMapClipsSourceAlphaAtFilterRegionBoundary` to the existing `filter_test.go`.
- The test uses an opaque black displacement map to sample one pixel outside the Filter region and one pixel inside it. The source includes a partially transparent column to verify that SourceAlpha retains coverage while its RGB channels remain zero.
- Expected outside sample: transparent. Expected in-region sample: black with alpha 128 ±3. Final output outside the Filter region must remain transparent.
- Specification basis: Filter Effects Level 1 §9.2 (SourceAlpha) and §9.4 (Filter region hard-clips primitive input images).
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2096:** isolate primitive-subregion clipping from Filter-region clipping for DisplacementMap's primary and secondary inputs.


## L2096 — DisplacementMap primary input producer-subregion clipping

- Added `TestSVGFilterDisplacementMapClipsPrimaryInputAtProducerSubregion` to the existing `filter_test.go`.
- A grayscale SourceGraphic is passed through a named `feOffset` whose explicit primitive subregion is `[3,5)×[0,3)`. A later DisplacementMap uses that named result as `in` and a separate full-region black Flood as `in2`.
- The black map samples one pixel left/up. Destination x=3 must sample transparent black beyond the primary producer subregion; x=4 samples the in-region gray value 72. Farther samples whose source coordinate is outside the producer region are checked transparent.
- This isolates primary-input clipping; secondary-input clipping is intentionally not tested in this increment.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2097:** test secondary DisplacementMap input clipping with a full-region primary source.


## L2097 — DisplacementMap secondary input producer-subregion clipping

- Added `TestSVGFilterDisplacementMapClipsSecondaryInputAtProducerSubregion` to the existing `filter_test.go`.
- The primary input remains full-region `SourceGraphic`; the secondary input is a white named `feFlood` result restricted to `[3,5)×[0,3)`.
- With R/G selectors and scale=2, white map pixels displace right/down by one pixel; transparent-black pixels outside the producer subregion displace left/up. A repeated-row grayscale source isolates horizontal sample positions and checks expected values 24, 96, and 120.
- This increment isolates secondary-input clipping from primary-input clipping.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2098:** expand map channel and alpha semantics at producer-subregion boundaries and add fractional/edge sampling cases.


## L2098 — DisplacementMap channel selectors at map-subregion edges

- Added `TestSVGFilterDisplacementMapChannelSelectorsRespectMapSubregion` to the existing `filter_test.go`.
- Table-driven subtests cover `xChannelSelector` and `yChannelSelector` values R, G, B, and A. The selected channel is 1 inside the narrow map result and 0 outside; A uses opaque black so alpha is 1 while RGB remain 0.
- For each selector, x=2 outside the map subregion must sample SourceGraphic x=1 (gray 24), while x=3 inside samples x=4 (gray 96). Repeated source rows isolate horizontal expectations despite matching y displacement.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2099:** cover fractional displacement/interpolation at the map-subregion edge and compare the result with an independent renderer.


## L2099 — Fractional displacement sampling at map-subregion edge

- Added `TestSVGFilterDisplacementMapFractionalScaleAtMapSubregionEdge` to the existing `filter_test.go`.
- The secondary named Flood occupies `[3,5)×[0,3)`, uses red=191 inside, and is transparent black outside. R drives a fractional horizontal displacement; A drives a matching half-pixel vertical displacement over repeated identical source rows.
- The test expects gray 36 at x=2 (source x=1.5) and gray 78 at x=3 (source x=3.25), directly exercising bilinear source sampling on both sides of the producer-subregion edge.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2100:** cover partially transparent map pixels, unpremultiplied RGB channel selection, alpha selection, and independent-renderer comparison.


## L2115 — Rendered alpha coverage at transformed filter-region edges

- Added `TestSVGFilterRegionTransformedFractionalEdgesClipRenderedAlpha` to the existing `filter_test.go`.
- Public `Render` coverage asserts exact alpha on both sides of transformed, fractional, half-open filter-region raster bounds for translated non-uniform scaling and horizontal reflection.
- The source rectangle covers the viewport, isolating filter-region clipping from source-shape coverage. Expected pixel bounds are explicit and derived from transformed rectangle edges with outward floor/ceil rounding.
- **Status:** source authored and committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2116:** run focused execution and compare edge alpha coverage with an independent SVG renderer.


## L2116 — Rotated fractional filter-region alpha coverage

- Extended the grouped rendered-alpha test in `filter_test.go` with a translated quarter-turn rotation.
- Explicit transformed bounds `[4.65,6.85)×[2.70,5.80)` must rasterize to `[4,7)×[2,6)`; the test checks opaque interior and transparent exterior pixels.
- **Status:** source committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2117:** execute L2115–L2116 and compare edge pixels with an independent SVG renderer.


## L2117 — Correct rendered-alpha expectations to pixel-center clipping

- Code review identified an expectation error in L2115/L2116: outward-rounded geometric bounds are not equivalent to the set of pixels whose centers pass the filter clip. The compositor evaluates clip predicates at `(x+0.5,y+0.5)`.
- Corrected expected opaque pixel rectangles in the grouped `filter_test.go` test:
  - translated nonuniform scale: `[5,10)×[4,7)`;
  - horizontal reflection: `[6,10)×[4,7)`;
  - quarter-turn rotation: `[5,7)×[3,6)`.
- Kept L2114's geometric outward-rounding checks conceptually separate from rendered pixel-center alpha checks.
- **Status:** correction committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2118:** execute the corrected test and compare edge pixels against an independent SVG renderer.


## L2118 — Reconcile filter-region raster bounds with compositor clipping

- Corrected the L2117 conclusion after tracing the full render path. The compositor's pixel-center predicate applies only to the optional nested-viewport/legacy device clip. Filter-region clipping instead uses the integer surface bounds from `svgFilterRegion` (outward floor/ceil) and `clipFilterSurface(..., region)`.
- Restored the rendered-alpha expectations to the outward-rounded filter rectangle: scale `[5,10)×[4,7)`; reflection `[5,11)×[4,7)`; quarter-turn rotation `[4,7)×[2,6)`. This supersedes L2117's narrower expectations.
- The preceding GitHub Actions run failed before test execution because `cmd/svg2image/main.go` imports the unavailable module path `github.com/jilieryuyi/svg2image`. This unrelated CI issue remains intentionally out of scope.
- **Status:** source-path audit and test-oracle correction committed; focused runtime, full suite, independent-renderer comparison, and acceptance remain unverified.


## L2119 — Filtered nested viewport and legacy clip intersection

- Added one integration test to the existing `filter_test.go`: a translated nested SVG with both its physical viewport clip and SVG 1.1 `clip:rect()`, while the nested SVG itself has a broad user-space `feFlood` filter.
- The test asserts the transformed clip intersection remains opaque and representative pixels outside either clip remain transparent. No new test file.
- **Evidence:** source committed; formatting, compilation, focused runtime, full suite, and independent renderer comparison remain pending. Not Accepted.
- **Next L2120:** negative/fractional filter-region edges intersecting transformed and non-zero-origin viewports.


## L2120 — Negative fractional Filter regions and negative-origin viewport intersection

- Extended the existing Filter region bounds test table in `filter_test.go`, adding two negative-coordinate cases without creating another test file.
- Case 1 checks outward rounding of a fully negative fractional region: `[-8.25,-2.75] × [-6.5,-2.25]` → `image.Rect(-9,-7,-2,-2)`.
- Case 2 checks intersection with a negative-origin viewport: `[-6.25,-1.75] × [-3.5,-1.25]` intersect viewport `[-5,-4,8,9)` → `image.Rect(-5,-4,-1,-1)`.
- **Evidence:** source committed; formatting, compilation, focused runtime, full suite, and independent renderer comparison remain pending. Not Accepted.
- **Next L2121:** transformed skew and non-uniform scale over negative/fractional coordinates.


## L2121 — Skewed Filter bounds under translated non-uniform affine transforms

- Extended the existing Filter-region bounds table; no new test file.
- Added a combined affine transform with translation, non-uniform scale, and skew (`matrix(1.5 0 1 0.75 -2.25 1.5)`) over a fractional negative-coordinate Filter rectangle.
- Expected transformed geometric bounds: `[-6.625,0.375] × [-0.375,2.0625]`; expected outward integer bounds: `image.Rect(-7,-1,1,3)`.
- **Evidence:** source committed; formatting, compilation, focused runtime, full suite, and independent renderer comparison pending. Not Accepted.
- **Next L2122:** intermediate filter-surface and final-composition clipping consistency.


## L2122 — FilterRes resampling and final composition boundary consistency

- Added a single integration-style unit test to the existing `filter_test.go`; no new test file.
- It checks that a non-zero-origin destination, a smaller Filter region, explicit 3×3 filterRes raster, device resampling, and final composition preserve the same half-open clipping boundary.
- Pixel assertions require full alpha inside the Filter region and zero alpha outside.
- **Evidence:** source committed; formatting, compilation, focused runtime, full suite, and independent renderer comparison pending. Not Accepted.
- **Next L2123:** audit unsupported/unverified Filter protocol behavior and prioritize gaps.

## L2131 — non-positive feImage primitive subregion disables output

- Added `TestFeImageNonPositivePrimitiveSubregionDisablesPrimitive` to the existing `filter_test.go`, keeping all feImage/filter regressions grouped in one module.
- Four table cases cover zero/negative width and zero/negative height. Each renders a visibly red referenced nested SVG through feImage and asserts every output pixel is transparent.
- Normative reference: Filter Effects §9.4 — a negative or zero primitive-subregion width or height disables the primitive; the primitive subregion hard-clips the result.
- Commit: `1b7229bde8a48adaa7011968b72ee2d1e04a7137`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending. No conformance claim.
- **Next L2132:** compare fractional feImage primitive-subregion edge coverage with an independent SVG implementation before altering the current outward-rounded raster clipping.

## L2132 — percentage-valued feImage primitive subregion clipping

- Added `TestFeImagePercentagePrimitiveSubregionClipsReferencedSVGOverflow` to `filter_test.go`; no additional test file.
- Covers percentage x/y/width/height resolution on a 12×10 viewport (`1.5, 2, 6, 5` user-space bounds) and overflow-visible referenced SVG content. Verifies intersecting raster edge pixels are retained and wholly external pixels remain transparent.
- Normative reference: Filter Effects §9.4, https://www.w3.org/TR/filter-effects/#FilterPrimitiveSubRegion.
- Commit: `12ebda09f315c85ae5c083693b0f2fde2027e5b1`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending. No conformance claim.
- **Next L2133:** test clipping through a non-identity target transform and filterRes raster mapping; establish reference-renderer edge behavior before production changes.

## L2133 — feImage primitive subregion under target affine transforms

- Added `TestSVGFilterFeImagePrimitiveRegionUnderTargetAffineTransforms` to `filter_test.go`; no additional test file.
- Four exact-bounds cases cover translation, non-uniform scale, shear, and fractional translation, exercising the production `svgFilterPrimitiveRegion` resolver and outward device-pixel rounding.
- Commit: `1e5fd339de789e818acb0e0b6c963da1b1604360`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending. No conformance claim.
- **Next L2134:** verify transformed primitive-region mapping under non-origin filterRes raster coordinates.

## L2134 — feImage primitive region in non-origin filterRes raster space

- Added `TestSVGFilterFeImagePrimitiveRegionUsesNonOriginFilterResRaster` to `filter_test.go`.
- Verifies exact output `image.Rect(13, 16, 19, 21)` for a translated target, nonzero device/user origin, non-origin raster bounds, and independent X/Y raster scales.
- Commit: `29adc1c10eedccd1a6811045c83b9d03cd46a416`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending.
- **Next L2135:** end-to-end feImage positive-filterRes clipping and raster-to-device resampling boundary test.

## L2135 — feImage primitive clipping through positive filterRes resampling

- Added `TestSVGFilterPositiveFilterResFeImagePrimitiveRegionDoesNotLeakOnResample` to `filter_test.go`; no new test file.
- End-to-end Render case uses an oversized referenced SVG fragment, fractional feImage primitive bounds, and `filterRes="32 24"`; verifies interior pixels and transparency beyond all four edges after raster-to-device resampling.
- Boundary antialiasing is intentionally left for independent renderer comparison.
- Commit: `594ba25b95eef23b1d54e0192804bdfbb86c0910`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending.
- **Next L2136:** test non-integer filterRes/device scale ratios and nonzero device destination bounds.

## L2136 — fractional filterRes round-trip with nonzero device origin

- Added `TestSVGFilterFeImageRegionRoundTripsFractionalFilterResWithNonzeroOrigin` to `filter_test.go`; no new test file.
- Checks device bounds `(11,7)-(24,16)`, filter raster `19×13`, expected raster region `(2,2)-(11,8)`, reverse-mapped device region `(12,8)-(19,13)`, and clipping to allocated raster bounds.
- Commit: `fdacbedcd6cf19d58acc8df9901751d8ff58b067`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending.
- **Next L2137:** end-to-end Render coverage with fractional filterRes ratios and a nonzero SVG viewBox origin.

## L2137 — fractional filterRes with nonzero viewBox origins

- Added `TestSVGFilterPositiveFilterResFeImageFractionalViewBoxOriginDoesNotLeak` to existing `filter_test.go`; no new test file.
- Test renders a 13×9 viewport with root viewBox origin (10,20), referenced fragment viewBox origin (100,200), and filterRes 19×13. The feImage subregion uses fractional coordinates and dimensions.
- Checks three interior opaque-red samples and four exterior transparent samples after the raster pipeline.
- Commit: `529f45f2c50d0636e6b62e56215f7be4b4a4d573`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending.
- **Next L2138:** asymmetric fractional clipping on all four edges, including preservation of neighboring content/backdrop under positive filterRes.

## L2138 — asymmetric fractional feImage edges preserve backdrop

- Added `TestSVGFilterPositiveFilterResFeImageAsymmetricFractionalEdgesPreserveBackdrop` to `filter_test.go`; no new test file.
- Uses a 16×12 viewport, `filterRes="37 29"`, fractional feImage bounds (4.25, 3.5, 5.5, 4.25), and an oversized red referenced fragment. feMerge combines SourceGraphic blue with the feImage output.
- Verifies red interior samples and preserved blue backdrop at left/right/top/bottom exterior samples and distant neighbors.
- Commit: `687dcbca54e47b6b41df43c52e7eadc5ef01db6a`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; acceptance pending.
- **Next L2139:** boundary-adjacent pixel expectations grounded in renderer comparison, then affine-transformed target clipping.

## L2139 — fractional feImage clipping under translated targets

- Added `TestSVGFilterPositiveFilterResFeImageFractionalEdgesUnderTargetTranslation` to `filter_test.go`; no new test file.
- Uses a 20×16 output, target translation (2,1), `filterRes="37 29"`, and fractional feImage region (4.25, 3.5, 5.5, 4.25). Checks red interior, blue samples just beyond all four edges, and distant blue neighbors.
- Commit: `dc6d26b1754c6150bb20628da5ecd9ed25f04f3c`.
- **Status:** source committed; gofmt pending; compilation pending; focused runtime pending; full suite pending; independent-renderer comparison pending; boundary-alpha expectations pending; acceptance pending.
- **Next L2140:** establish boundary-pixel alpha/color expectations from an independent renderer before adding assertions.

## L2140 — independent edge-pixel comparison and test-semantic correction

- Corrected L2139 test: explicit `primitiveUnits="userSpaceOnUse"`, named feImage result, and `feMerge` with SourceGraphic. This fixes the prior invalid assumption that SourceGraphic is automatically retained outside the feImage output.
- Added explicit `primitiveUnits="userSpaceOnUse"` to the L2135, L2137, and L2138 end-to-end tests so their fractional primitive bounds are interpreted in the coordinate system used by their expected samples.
- Ran Inkscape 1.4 on an equivalent external-SVG-fragment fixture with target translation and `filterRes="37 29"`. Boundary samples were blended red/blue while distant exterior samples remained blue. Representative pixels: (5,5)=(38,0,252,255); (6,5)=(222,0,141,255); (11,5)=(224,0,137,255); (9,4)=(187,0,187,255); (9,8)=(223,0,138,255). No exact renderer-specific ratios are imposed.
- Comparison limitation: this local Inkscape fixture used an external SVG reference; same-document fragment behavior still needs an independent cross-check.
- Commits: semantic correction `9303122dda9f16149443c94308c8287ad4d6e9a3`; final edge sample alignment `7f551be3c0329d4fc4510e07135b2f9082c42844`.
- **Status:** test changes committed; independent Inkscape fixture executed; gofmt pending; Go compilation pending; focused Go tests pending; full suite pending; same-document renderer comparison pending; acceptance pending.
- **Next L2141:** verify default userSpaceOnUse primitiveUnits against explicit userSpaceOnUse for feImage and related primitives, then add consolidated regressions.
## L2141 — feImage primitiveUnits default and objectBoundingBox regression

- Added `TestSVGFilterFeImagePrimitiveUnitsDefaultAndObjectBoundingBox` to the existing `filter_test.go`; no new test file.
- The first assertion compares omitted `primitiveUnits` against explicit `userSpaceOnUse` pixel-for-pixel, locking down the SVG filter default.
- The second assertion uses percentage-valued feImage subregion coordinates against a non-square target bounding box and verifies the normalized objectBoundingBox region is applied at the expected device pixels, with exterior pixels remaining transparent.
- **Status:** test source committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent-renderer comparison 0%; acceptance 0%. Runtime-unverified; no conformance claim.
- **Next L2142:** compare the same-document fragment fixture with Inkscape or another independent SVG renderer; then extend the objectBoundingBox matrix to non-zero target origins and non-uniform target dimensions.
## L2142 — translated objectBoundingBox primitive subregions

- Extended the L2141 grouped regression in the existing `filter_test.go`; no new test file.
- The fixture now returns `image.Image` (the actual Render API result), correcting the earlier overly concrete `*image.RGBA` helper signature.
- Added a translated-target equivalence check: translating the filtered target by (3,2) must translate the complete rendered objectBoundingBox primitive result by the same device-space offset. The target remains non-square (8×6), exercising non-uniform object-box dimensions.
- **Status:** source committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; independent same-document renderer comparison 0%; acceptance 0%. Runtime-unverified.
- **Next L2143:** run formatting and Go tests in a Go-capable environment; then compare same-document fragment behavior with Inkscape before treating the assertions as conformance evidence.
## L2143 — non-uniform target scaling and objectBoundingBox

- Extended the consolidated L2141 regression in `filter_test.go`; no new test file.
- Added a target transform `scale(1.5 1.25)` to exercise independent X/Y scaling of the non-square object bounding box.
- Added interior and exterior pixel checks for the percentage-defined feImage primitive subregion. Sample coordinates were chosen from the transformed expected subregion, not its mathematical boundary.
- **Status:** source committed; gofmt 0%; compilation 0%; focused runtime 0%; full suite 0%; same-document independent-renderer comparison 0%; acceptance 0%. Runtime-unverified.
- **Next L2144:** validate L2141–L2143 with gofmt and focused/full Go tests; independently compare same-document fragment behavior before accepting pixel expectations.

- L2143 follow-up review: corrected the non-uniform-scale pixel samples to lie strictly inside/outside the transformed primitive subregion (rather than sampling its boundary). This is a test-fixture correction only; runtime validation remains pending.

- L2143 geometry recheck: exterior Y sample moved to y=11 so it lies beyond the transformed objectBoundingBox primitive subregion; previous y=10 could be inside after target scaling. This remains source-only until Go execution.

## L2144 — percent-encoded UTF-8 feImage integration

- Added an end-to-end `Render` regression in the existing `filter_test.go`: an `feImage href="#caf%C3%A9"` resolves an element whose ID contains UTF-8 (`café`) and verifies the rendered pixel.
- Complements the existing fragment-decoder unit test by exercising document ID lookup, href decoding, fragment rendering, and final filter output together.
- No new test file created.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. Runtime-unverified.
- **Next L2145:** validate L2141–L2144 in a Go-capable environment, then compare UTF-8 fragment rendering with an independent SVG renderer.

## L2145 — malformed percent-encoded feImage fragment rejection

- Added a table-driven end-to-end `Render` regression in the existing `filter_test.go` for malformed percent escapes and invalid UTF-8 fragment bytes (`#bad%2`, `#bad%GG`, `#bad%C3%28`).
- Confirms invalid local fragment references fail closed through filter preflight instead of being silently accepted or resolved to a different ID.
- Kept the cases alongside the existing feImage integration tests; no new test file.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance pending. Runtime-unverified.
- **Next L2146:** cover valid UTF-8 fragment references containing reserved characters and confirm percent-decoding does not reinterpret literal plus signs or alter ID matching.

## L2146 — percent-encoded plus in feImage fragment

- Added an end-to-end `Render` regression in the existing `filter_test.go`: the document ID is `icon+name`, while `feImage` references it as `#icon%2Bname`.
- Verifies percent decoding preserves the literal plus sign through document ID lookup and final filter raster output. Complements the existing raw-plus integration case.
- No new test file.
- **Status:** source committed; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance pending. Runtime-unverified.
- **Next L2147:** review percent-encoded reserved delimiters and ensure fragment parsing decodes only the identifier component without accepting external-document references.


## L2147 — encoded reserved feImage delimiters and external references

- Added one grouped integration test to `filter_test.go` (no new test file).
- Positive case: `#ns%3Aicon` resolves the colon-containing same-document ID and checks the rendered pixel.
- Negative cases: relative, root-relative, scheme-relative, and absolute external-document URLs are rejected by the supported static-rendering boundary.
- Commit: `cafbdd6f5800d6de91949243196bf11d25187b32`.
- **Status:** authored and committed; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. No conformance claim.
- **Next L2148:** audit empty/query/whitespace fragment forms and href-over-xlink:href precedence against the relevant URL and SVG rules.


## L2148 — feImage fragment delimiter and whitespace audit

- Audited existing tests first: empty fragment, malformed escapes, trimming of surrounding href whitespace, modern href precedence, explicit empty href, and XLink fallback were already covered.
- Added a compact grouped helper regression in `filter_test.go` for literal query delimiters, percent-encoded equivalents, and preservation of interior whitespace.
- Commit: `e98f26c643d396374cd28bbda95c47ff0a0c75cb`.
- **Status:** authored and committed; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. Runtime-unverified.
- **Next L2149:** inspect fragment decoding and XML ID collection semantics to determine whether non-XML-Name decoded values need explicit rejection or should simply remain unresolved.


## L2149 — shared UTF-8 fragment resolution across use and feImage

- Added one public-Render regression to the existing `filter_test.go`: `use` and `feImage` both reference the same non-ASCII ID (`café`) through `#caf%C3%A9`, and both rendered samples must be opaque green.
- Audited feImage preflight, execution, and cycle validation; all use `svgSameDocumentFragmentID` and the shared strict fragment decoder.
- Commit: `59d7be2488248b3336aec3b07289d2aa05759775`.
- **Status:** authored and committed; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. Runtime-unverified.
- **Next L2150:** audit XML ID parsing/indexing for empty values, duplicate IDs, and non-ASCII values, and compare document-order winner semantics across local-reference consumers.


## L2150 — XML ID parsing and document index audit

- Inspected `parseSVG` in `engine.go`: unqualified `id` values are preserved; namespaced `id` attributes are stored separately and do not alias the SVG ID.
- Inspected root ID collection: document-order traversal skips empty IDs and overwrites earlier entries for duplicate values, making the last occurrence the selected target. The collector does not trim, percent-decode, or validate ID lexical syntax.
- Existing `xml_test.go` already covers whitespace preservation and namespace separation, so no redundant tests were added and no production behavior was changed.
- Open item: normative review of SVG/XML ID lexical validity and explicit invalid-ID recovery behavior.
- **Status:** source audit complete; normative review and cross-consumer duplicate-target audit pending. Not Accepted.
- **Next L2151:** audit all paint-server and resource consumers for consistency with the final document ID map, especially duplicate IDs and stale definition caches.


## L2151 — duplicate-ID consumer audit

- Audited shared document ID map use across clipPath, mask, filter, marker, `use`, and feImage. Gradient and Pattern indexing explicitly require the candidate resource node to be the final node selected by the document map.
- Existing tests cover Gradient and Pattern duplicate-ID shadowing and nested Pattern dependency paths. No stale earlier-target bug was found in the reviewed consumers.
- No production change was made. Missing public-render regression cases for clipPath, mask, filter, marker, and feImage are now tracked as a distinct coverage gap.
- **Status:** source audit complete; integration regression matrix pending; not Accepted.
- **Next L2152:** add compact grouped integration tests for those remaining consumers in existing module test files.


## L2152 — duplicate-ID resource consumer regression matrix

- Added tests in existing files:
  - `clip_test.go`: later non-clipPath target disables earlier clipPath.
  - `mask_test.go`: later non-Mask target disables earlier fully transparent Mask.
  - `filter_test.go`: later non-Filter target disables earlier Filter; feImage samples the final duplicate target.
  - `marker_test.go`: later non-Marker target disables earlier Marker.
- Commits: `4107deaba2b2caf7bc2dde14784c68afdae3822e`, `6eaefbb09e87e19c571399ceb4b3be7df50f43c0`, `598af2b52184df90da20a9ca829b8c3c013dbe09`, `f4946b08c8a34cda7ec959e424bac0b3dd9b5de6`.
- **Status:** tests authored and committed; gofmt, compile, focused tests, full suite, and independent renderer comparison not run in this environment. Not Accepted.
- **Next L2153:** execute/verify the regression matrix and add same-type resource replacement cases if needed.


## L2153 — same-type duplicate resource replacement

- Added tests in existing files:
  - `clip_test.go`: final duplicate clipPath geometry wins.
  - `mask_test.go`: final duplicate Mask content wins.
  - `filter_test.go`: final duplicate Filter primitives win.
  - `marker_test.go`: final duplicate Marker content wins.
- Commits: `cc78e7740ff347a1f9865c3af35a5bef3e1bc81e`, `140c9d6243850f186089f7d3be804dfb41b94f05`, `ba8c152150b4cbf883ff00e9563c74c9de2d161a`, `275f3056d83a4626a245512c658f736dfb963dc3`.
- Existing Gradient and Pattern tests were inspected and already cover same-type duplicate IDs and final-target resolution.
- **Status:** tests authored and committed; gofmt, compilation, focused tests, full suite, and independent renderer comparison not run in this environment. Not Accepted.
- **CI observation:** run queried for earlier L2152 documentation commit `194bd6d` was queued without a conclusion; no push run was returned for `275f305` at query time.
- **Next L2154:** verify all duplicate-ID regressions and continue auditing remaining resource consumers.


## L2154 — use final duplicate-ID target

- Audited shared ID-map use in `use`, Marker bounds, Filter inheritance, clipPath, Mask, Filter, and feImage. Inspected consumers use the final document map and type-check resource targets.
- Added `TestUseUsesFinalDuplicateIDTarget` to existing `use_test.go`.
- Commit: `201efa9ecff0d2af416f062f723ff444de7cea99`.
- **Status:** test authored and committed; gofmt, compilation, focused tests, full suite, and independent renderer comparison not run. Latest GitHub Actions Go workflow was queued, with no result yet.
- **Next L2155:** inspect textPath and remaining fragment-URL consumers, then expand regression coverage only where the audit finds a gap.


## L2155 — textPath and fragment-reference audit

- Confirmed `textPath` is not implemented: no href rendering consumer exists, and the main renderer explicitly rejects `text` with `ErrUnsupportedElement`.
- Audited remaining href handling: `use` resolves against the final shared ID map; embedded SVG image href is treated as an image/document source; other resource references have dedicated consumers.
- Added `TestUseSymbolUsesFinalDuplicateIDTarget` in existing `use_test.go`.
- Commit: `926b8edb8753a562bf1128d6edc6ef55a9636c67`.
- **Status:** source committed; gofmt, compile, focused tests, full suite, and independent renderer comparison not run. Not Accepted.
- **Next L2156:** audit image href/data URI/external-document semantics and establish explicit implementation priorities for unsupported SVG text features.



## L2156 — SVG image href and data-URI audit

- Audited existing `image_element_test.go` coverage; no duplicate tests or additional files were needed.
- Source-selection coverage: SVG 2 `href` precedence, present-empty/whitespace `href` blocking XLink fallback, alternate-prefix XLink recognition, and explicit external-URL rejection.
- Embedded resource coverage: PNG/JPEG/GIF plus SVG data URIs; Base64 and RFC 2397 percent-encoded payloads; MIME parameters and case variants; malformed percent escapes; MIME/decoder mismatch; strict Base64 and padding; decoded-byte limits; pixel/byte-budget cleanup on failure and release.
- **Evidence:** source and test inventory reviewed; tests remain authored/unverified in this work session. No production change was justified by this audit. Runtime execution, full suite, independent-renderer comparison, and acceptance remain pending.
- **Next L2157:** map unsupported SVG text-family elements and requirements (text, tspan, tref, textPath) against the Text/foreignObject plans, while preserving the Pattern acceptance entry gate.



## L2157 — SVG text-family support boundary and parser data-flow audit

- Confirmed main renderer dispatch rejects `text` with `ErrUnsupportedElement`; `tspan`, `tref`, and `textPath` are not independently rendered. All four remain unsupported protocol features.
- Confirmed ordinary SVG character data is not retained in `svgNode.text` or ordered `content`. The parser currently retains character data for `style` and bounded foreignObject mixed content only. Enabling the text dispatch alone would silently lose text.
- Reviewed `TEXT_LAYOUT_PLAN.md`: the initial scope is pre-formatted text with deterministic caller-registered fonts and explicit bounds; shaping, bidi, ligatures, textPath, vertical writing, external fonts, and full browser compatibility remain excluded. Existing font adapter/glyph painter work is not connected evidence of SVG text support.
- No production change or duplicate test file. Next prerequisite is a parser/model representation for ordered mixed text and child elements plus inherited `xml:space` handling. Preserve foreignObject behavior and test in existing `xml_test.go`.
- **Progress:** source boundary audit 100%; implementation 0%; runtime verification 0%; SVG text acceptance 0%. Not Accepted.
- **Next L2158:** specify ordered text-content and XML-space semantics; add grouped parser tests for text/tspan interleaving, CDATA, comments, empty spans, and inherited/default/preserve whitespace behavior.



## L2158 — SVG text parser baseline and implementation gate

- Rechecked `PATTERN_ACCEPTANCE.md` and the Text Layout Plan entry gate. Pattern regression entries remain authored/unverified; full Go tests, vet, race checks, and independent renderer comparison are not evidenced as complete. Production SVG text pipeline work therefore remains gated.
- Added `TestParseSVGTextContentBaselineDoesNotRetainOrderedCharacterData` to existing `xml_test.go`. It captures current behavior for interleaved text/tspan/CDATA/comment input: the parser sets `hasText` and preserves child elements, but does not retain ordinary SVG character payload or ordered content. This is a test source addition only; execution is unverified.
- Confirmed per-element `xml:space` declarations are already retained under their expanded XML namespace key, including alternate-prefix declarations. Effective inherited `default` / `preserve` mode is not yet computed. Existing tests already cover attribute preservation, so no duplicate tests were added.
- No production parser changes were made because the Pattern acceptance gate is not yet satisfied.
- **Progress:** baseline test authored 100%; test runtime 0%; ordered text model 0%; inherited XML-space mode 0%; rendering/acceptance 0%. Not Accepted.
- **Next L2159:** prioritize Pattern acceptance evidence and validation. After gate closure, implement source-ordered text/child content and inherited XML-space processing, while preserving foreignObject content behavior.



## L2159 — Pattern computed opacity cascade

- Found that Pattern opacity was taken directly from the `opacity` presentation attribute, bypassing the shared CSS opacity cascade. This omitted stylesheet, inline-style, and custom-property declarations.
- Updated `patternContentBaseStyle` to retain computed Pattern opacity separately from child content style. Child opacity remains reset to 1; the Pattern opacity is applied once to the completed paint server.
- Added `TestPatternOpacityUsesComputedCSSCascade` to existing `pattern_test.go`, covering presentation attribute, inline override, stylesheet override, and custom-property percentage. No new test file.
- Commits: `56f6bc5b0532a00a1bec64e072fd02c2b2164b88` (implementation), `8f970fc6742da5ca4371d7dd91df08580daa5772` (tests).
- **Status:** source and regression committed; gofmt, focused/full tests, vet, race, and independent renderer comparison not executed. Not Accepted.
- **Next L2160:** inspect CSS-wide opacity keyword / `!important` semantics for Pattern; verify focused and full suites once CI runners become available.



## L2160 — Pattern opacity CSS-wide and importance regressions

- Extended the grouped Pattern opacity cascade test with important stylesheet versus normal inline style, `initial`, non-inherited `unset`, and `revert-layer` fallback to the presentation attribute.
- Added to existing `pattern_test.go`; no new test file and no production change.
- Commit: `b85bdcedc1f234738fa8717b8abc43853dc12a8e`.
- **Status:** authored/committed; runtime, vet, race, and reference-renderer checks pending. Not Accepted.
- **Next L2161:** cover explicit inherited Pattern opacity from a definition ancestor, then resume Pattern acceptance validation.



## L2161 — explicit inherited Pattern opacity

- Found that Pattern-definition collection prematurely reset ancestor computed opacity, making explicit `opacity: inherit` resolve to 1 instead of the immediate definition parent's computed value.
- Removed the premature reset. Ordinary descendants still reset opacity in `styleFor`; only an explicit inherit consumes the parent's computed value.
- Added `TestPatternOpacityExplicitInheritUsesDefinitionParent` to existing `pattern_test.go`; no new test file.
- Commits: `2dbae18d5a52889c60a1ca00e4a40adb0a2d5209`, `bb08f64761a52d06d00d859b0698d8a81baf5895`.
- **Status:** authored/committed; runtime and static validation pending. Not Accepted.
- **Next L2162:** verify opacity inheritance alongside nested Pattern and ancestor Group compositing; then continue Pattern acceptance review.



## L2162 — Pattern opacity inheritance boundary

- Existing tests already cover nested Pattern opacity, ancestor Group opacity composition, and href-derived Pattern opacity inheritance/override; avoided duplicating them.
- Added `TestPatternOpacityInheritUsesImmediateDefinitionParent` to existing `pattern_test.go`. It proves an explicit Pattern `opacity: inherit` takes the immediate intermediate Group's initial opacity rather than leaking a more distant `defs opacity="0.5"` value.
- Commit: `a2d7449cd6aeb1aba9b9381154a309b7b44a7fd5`.
- **Status:** committed, unexecuted; not Accepted.
- **Next L2163:** inspect CSS cascade on href-derived Patterns and monitor queued CI.



## L2163 — href-derived Pattern CSS opacity

- Confirmed href template resolution copies template attributes but keeps derived Pattern style/presentation declarations authoritative.
- Added `TestPatternHrefDerivedOpacityUsesComputedCSSCascade` in existing `pattern_test.go`, covering derived inline style and stylesheet ID selector overriding the template opacity.
- Commit: `955427d994831b473cf9cefd94d33992619e1843`.
- **Status:** source committed, runtime unverified, not Accepted.
- **Next L2164:** test custom-property/CSS-wide opacity on href-derived Pattern and inspect queued CI.



## L2164 — href-derived Pattern custom-property opacity

- Extended the existing href-derived Pattern opacity cascade test with a root custom property consumed by the derived Pattern's stylesheet rule.
- Commit: `25d64a34fa1f1d27492c54c2916cfdf3aebda6d3`.
- **Status:** committed, not executed; not Accepted.
- **Next L2165:** cover invalid custom-property substitution behavior and check CI queue.



## L2165 — derived Pattern opacity variable failure/fallback

- Added derived Pattern opacity cases for invalid custom-property substitution (initial opacity) and missing-variable `var()` fallback (25%).
- Commit: `2c1a1f8be623e8009158573dce9d9f6c7cdcd1de`.
- **Status:** authored/committed, not executed; not Accepted.
- **Next L2166:** review derived Pattern CSS-wide rollback and inspect CI.



## L2166 — href-derived Pattern CSS-wide rollback

- Added derived Pattern `revert-layer` and `revert` cases. The former exposes the derived Pattern's 25% presentation opacity; the latter restores initial 100% opacity.
- Corrected fixtures to use presentation attributes as rollback fallbacks, not inline declarations.
- Commits: `693312a3b41c8b453d3ccd126d4b7ac2ab4634e0`, `9abab9165a095ff4ca739157d3c573e70ae9dfbf`.
- **Status:** authored/committed, not executed; not Accepted. Pause further matrix expansion until CI starts.


## 2026-12-19 — CI-1 CLI module import correction

- Confirmed `go.mod` declares `github.com/jilieryuyi/go-svg`, while `cmd/svg2image/main.go` imported the nonexistent module path `github.com/jilieryuyi/svg2image`.
- Corrected the CLI import to use the declared module path with the existing `svg2image` package alias.
- Commit: `3b9fccc3af577f4f99d913bc6899648d8db5a860`.
- GitHub Actions Go run #17234 (run ID 50501411381) was created for this exact commit and is currently queued; its test job has not started, so validation is pending, not passing.
- Next: inspect the workflow result, run focused CLI/package checks, and continue SVG clause-level implementation only after reconciling existing source/tests to avoid duplicate coverage.

**Progress:** diagnosis 100%; source correction 100%; documentation 100%; CI execution pending; acceptance pending.


## 2026-12-19 — CI policy reconciliation and queue recheck

- Rechecked Go run #17234 (run ID `50501411381`): its `test` job remains `queued`, with no steps or conclusion. No test or vet output is available to diagnose.
- The latest push run observed for the subsequent documentation commit is Go run #17244 (run ID `50501708765`); its `test` job is also `queued`, with no steps or conclusion.
- Confirmed `.github/workflows/go.yml` still runs `go test ./...` and `go vet ./...`; no workflow gates were weakened.
- Confirmed `go.mod` declares `github.com/jilieryuyi/go-svg` and `cmd/svg2image/main.go` now imports that exact module path using the `svg2image` alias.
- Corrected the Text Layout Plan's obsolete statement that a temporary CI runner waiver remained in effect. GitHub Actions is an active gate; queued status is not a pass.
- Historical progress notes that describe a prior waiver remain historical records only and do not override the current working rules.
- **Status:** module-path source correction committed; workflow definition inspected; CI execution still pending; Pattern acceptance and SVG protocol 100% acceptance remain open.
- **Next:** monitor the queued workflow until a job starts; then inspect actual Test/Vet results. Do not add more Pattern opacity cases before executing the existing grouped matrix.


## L2167 — empty feMerge default primitive subregion

- Static audit against Filter Effects Level 1 §9.4 found that an empty `feMerge` (permitted to have any number of `feMergeNode` children) has no referenced input images and therefore defaults its primitive subregion to the complete filter region.
- Fixed the empty-`feMerge` fallback in `filterPrimitiveInputRegion`; non-empty merge input union behavior is unchanged.
- Added one boundary regression to existing `filter_test.go`; test files were not proliferated.
- **Status:** implementation and regression committed next; runtime verification, full suite, vet, and reference-renderer comparison pending. Not Accepted.
- **Next L2168:** continue Filter Effects clause audit for primitives whose input list can be empty or contain only descriptive children; distinguish normative default-region rules from the implementation's bounded resource behavior.


## 2026-12-19 — L2167 local validation environment check

- Confirmed a Go 1.23.2 toolchain is installed in the editing container, matching the module's Go 1.23 requirement.
- Attempted to obtain a fresh checkout of the repository to run the focused regression and `go test ./...`; the container could not resolve `github.com`, so clone failed before any source or test command could run.
- This is an environment/network limitation, not a test failure and not a passing result. The source and test remain unexecuted until a runner can check out the commit.
- GitHub Actions Go run #17247 (run ID `50501972484`) for the L2167 source change is still queued with no job steps or conclusion.


## L2168 — feMerge zero-node content-model regression

- W3C Filter Effects Level 1 §9.16 says feMerge may contain any number of feMergeNode children; zero nodes is valid. §9.4 defines the full filter region as the default primitive subregion when there are no referenced nodes.
- Corrected an existing empty-geometry negative test that incorrectly treated a zero-node feMerge as malformed. Added a positive preflight regression, `TestSVGFilterAllowsEmptyMergeForEmptyRegion`, to the existing `filter_test.go`.
- L2167's helper-level region regression remains in place. Both changes are authored, not executed; no conformance acceptance is claimed.
- **Next L2169:** audit feMerge's empty-input rendering and named-result propagation, then compare empty output semantics against an independent SVG renderer.


## L2169 — empty feMerge input-region regression alignment

- Found and corrected a stale test that still expected an empty `feMerge` to inherit the previous primitive's region after L2167 changed the normative default to the full filter region.
- The replacement grouped test covers both zero children and descriptive-only children, ensuring inert descriptive nodes do not count as referenced input images.
- No production code changed in L2169. Runtime tests, vet, and independent renderer comparison remain pending.
- **Next L2170:** inspect named-result propagation and clipping for transparent empty-merge outputs, including a downstream primitive that references the empty result.


## L2170 — empty feMerge named-result propagation

- Confirmed by source inspection that `commitPrimitive` stores the empty merge's transparent raster and its full default primitive region as both CURRENT and the named result.
- Extended the consolidated zero-node merge rendering test with a downstream `feOffset` that consumes the named result after all conditional merge nodes are excluded. The output must remain transparent.
- No new test file and no production change. Runtime tests, vet, and independent renderer parity are still pending.
- **Next L2171:** continue auditing default subregion and clipping interactions for empty named results produced by empty merge, especially when explicit primitive subregion attributes narrow the full default region.


## L2171 — empty feMerge explicit primitive-subregion cases

- Confirmed explicit/omitted component resolution in `svgFilterPrimitiveRegion`: omitted x/y/width/height components inherit the input region, so empty `feMerge` must inherit the full filter region from L2167.
- Added grouped helper coverage for width-only override, explicit region outside the filter region, zero width, and zero height in the existing `filter_test.go`.
- No production change. Runtime tests, vet, and independent renderer comparison remain pending.
- **Next L2172:** inspect the renderer's actual pixel clipping for explicit empty-merge subregions and ensure no transparent output can be resurrected by a downstream primitive.


## L2172 — empty explicit feMerge result through downstream consumers

- Inspected the raster invocation commit boundary: `commitPrimitive` clips the completed surface to the resolved primitive region before updating CURRENT and named results. This preserves transparent pixels for an empty region.
- Added one grouped integration test covering downstream `feOffset`, `feComposite`, and `feBlend` consumers of a zero-width explicit empty-merge named result.
- No production change. Runtime tests, vet, and independent renderer parity remain pending.
- **Next L2173:** audit downstream input-region union when all named operands are empty, and compare with mixed empty/non-empty operand cases without conflating intentional SourceGraphic inputs with empty-result resurrection.


## L2173 — multi-input empty named-result region union

- Confirmed the shared input-region resolver distinguishes defined-empty names from unresolved/forward references, unions actual multi-input regions, and applies the SVG default for omitted `in2` (`SourceGraphic`).
- Added one grouped table-driven test for `feBlend`, `feComposite`, and `feDisplacementMap`, covering all-empty operands, mixed empty/non-empty operands, and omitted-secondary defaulting.
- No production change. Runtime tests, vet, and independent renderer parity remain pending.
- **Next L2174:** verify rendered pixels for mixed empty/non-empty operand pairs and ensure an empty operand cannot erase the visible peer or expand it beyond the peer's region.

## 2026-12-19 — L2185 verification-first checkpoint

- Current `main` head: `74b7950b6f870367c92857b4205c73ee21b0cc35` (`fix: reject empty filter primitive enum attributes`).
- Recent Filter Effects parser work is present through L2184: explicit-empty rejection for ConvolveMatrix, Turbulence, DisplacementMap, shared numeric parameters, ComponentTransfer, ColorMatrix, Composite, Morphology, and Blend; DropShadow offsets are validated before transform normalization.
- GitHub Actions Go run #17301 (ID `50508034523`) is queued. Its `test` job is also queued with no steps; combined commit status has no completed status checks. There are no failure logs to diagnose yet.
- `.github/workflows/go.yml` remains intact: `go test ./...` followed by `go vet ./...`; diagnostics are uploaded even when validation fails. No CI gate was weakened.
- **Progress:** code authoring through L2184 committed; local Go execution unavailable in this environment; CI execution 0%; conformance acceptance pending. Do not count unexecuted tests as passing.
- **Next:** wait for a runnable Actions result and repair any evidenced failures. Then audit remaining Filter Effects computed/presentation attributes across preflight, render, and region analysis; keep related regressions in `filter_test.go`.

## L2186 — flood presentation attribute empty-value regression

- Added `TestSVGFilterFloodPresentationAttributesIgnoreExplicitEmptyValues` to the existing `filter_test.go` (four public Render cases). Empty/whitespace `flood-color` must resolve to initial black; empty/whitespace `flood-opacity` must resolve to initial opacity 1.
- Source audit: `resolveSVGFilterColorProperty` filters invalid/empty candidates before cascade resolution; `resolveSVGOpacityCascade` likewise excludes empty and invalid opacity candidates. `computedSVGFilterFloodColor`/`computedSVGFilterFloodOpacity` apply the initial values when no valid declaration wins.
- **Status:** committed test source; no local Go runtime available. Test and vet results pending CI; independent browser/reference renderer comparison pending. No conformance acceptance claimed.
- Current CI queue from prior documentation commits: run #17304 (`50508303233`) and #17301 (`50508034523`) were both queued with no job steps. New test commit must receive its own CI run.
## L2187 — Filter Effects enum/presence consistency audit

- Inspected preflight and render paths for turbulence, convolve matrix, blend, and morphology. Presence-aware validation is shared for `feBlend`/`feMorphology`; turbulence explicitly distinguishes omitted from empty `baseFrequency`, `numOctaves`, `seed`, `type`, and `stitchTiles`; convolve matrix distinguishes omitted from empty required numeric/enum/boolean values.
- No additional regression was added because existing grouped cases already cover these attribute families; avoid redundant tests and file proliferation.
- Latest visible run #17308 (`50508536821`) is queued for `30418fe979ab29c19623127e26cdc78f8d138baa`; its only `test` job has no steps yet. This commit is a docs commit after the L2186 source test commit, so the queued run's checked-out tree includes L2186. No execution result exists.
- **Progress:** source inspection checkpoint recorded; L2186 test execution 0% verified; vet 0% verified; independent renderer comparison pending.
## L2188 — Component transfer empty-table correction

- Found and fixed an attribute-semantics mismatch: empty `tableValues` is explicitly identity for `type="table"`; `type="discrete"` needs at least one step entry. Parser now rejects omitted, empty, and whitespace-only discrete lists while retaining empty-table identity behavior.
- Tests remain consolidated in `filter_test.go`: added parser-level table/discrete distinction and removed stale public-render expectations that an omitted table list is invalid.
- Commits: `5895a71` (parser fix), `ebdffc4` (focused regression), `a15fc6b` (remove contradictory cases).
- Verification: source/test edits committed on `main`; no test run result is available. Latest SHA has no associated Actions run returned by GitHub; prior #17308 was queued without steps. `go test ./...`, `go vet ./...`, and external renderer comparison remain pending.
## L2189 — Duplicate transfer-function test correction

- Verified Filter Effects §9.7 rule: for repeated `feFuncR/G/B/A` channel elements, the last occurrence is used. Parser already overwrites each channel in document order, and `TestRenderComponentTransferDefaultsAndLastDuplicateWin` explicitly tests it.
- Removed the contradictory duplicate-element fixture from `TestSVGFilterComponentTransferRejectsInvalidFunctions`, where it was incorrectly classified as invalid. No source implementation change; tests remain grouped in `filter_test.go`.
- Commit: `f493d04a910df3310f08979b8c78cb0a09008533`.
- **Verification:** test expectation aligned with normative behavior; suite not executed. CI execution remains pending.
## L2190 — Lighting kernelUnitLength default semantics

- W3C Filter Effects §9.10 states that zero or negative `kernelUnitLength` values use the default. The previous parser rejected zero and inherited negative rejection from the generic deviation parser.
- Added a lighting-specific parser: non-positive X/Y components independently fall back to `1`; positive components remain unchanged. Shared deviation parsing for other SVG primitives is untouched.
- Added coverage for both `feDiffuseLighting` and `feSpecularLighting`, including zero/negative scalar and mixed-axis inputs; removed the contradictory zero-is-invalid case.
- Commits: implementation `871a78c358faeab889132f1806fb6a3f11362f28`; tests `24f5ce1820b8564432d609076c88e3d18bc5c669`.
- **Verification:** source/test changes committed; suite execution and CI confirmation pending.
## L2191 — Allow signed surfaceScale values

- Spec defines `surfaceScale` as `<number>` with initial value 1; it does not impose a non-negative constraint. The non-negative restriction is explicit for `diffuseConstant` and `specularConstant`, not `surfaceScale`.
- Removed `surfaceScale < 0` rejection from parsing, lighting sampling validation, integer/bilinear height sampling, and transformed surface-normal validation. Negative scale now changes height polarity and participates in normal calculation; NaN/Inf remain invalid.
- Added parser coverage for both lighting primitives and rendering coverage for diffuse/specular paths. Invalid-sampling preflight regressions now use NaN.
- Commits: parser `588b8875262234afd8ab66f6fb871cc169f84e04`; geometry `4c707aba381bd483068f6891e6d03764c7e0fdae`; tests `ee3314f9bb20ac7b12d634e2159aa47fd78ccc9b`.
- **Verification:** committed only; runtime and CI confirmation pending.
## L2192 — Correct `feSpotLight.specularExponent` range

- The W3C note explicitly says the `feSpotLight` exponent serves a different use case from the `feSpecularLighting` exponent. Its attribute definition is `<number>` with no 1–128 bound.
- Removed 1–128 checks from spot-light parser, preflight validation, and attenuation calculation. Retained finite-number validation. The `feSpecularLighting` primitive exponent remains constrained to 1–128.
- Added parser tests for `0`, `0.5`, `129`, and `-1`, and direct formula tests for zero, fractional, large, and negative exponents.
- Commits: parser `8f82718274fb0fb935ad35e4a27c0d8375dd34e4`; geometry `09657333bba9ff2134c10a35951f83e484af0b57`; tests `d9e60382537b0584875368e7e800c11b713d7d92`.
- **Verification:** changes committed; Go execution and renderer comparison pending.


## 2026-12-20 — L2193 validation-first checkpoint

- Current `main` HEAD: `e36275362fc7b2489501516dd81bd38d76b1782f`; branch inventory currently contains only `main`.
- L2192 is the latest implementation increment: `feSpotLight.specularExponent` accepts unrestricted finite `<number>` values, distinct from the 1–128 surface-highlight exponent on `feSpecularLighting`.
- Latest Actions push run #17344 (ID `50510157153`) targets this HEAD. Workflow `Go` is active; the single `test` job is queued with no steps. No CI diagnostics exist yet, so there is no evidenced runner/compiler/test failure to patch.
- The previous CLI module import mismatch was corrected on 2026-12-19, but no successful CI result has verified that correction.
- L2186–L2192 source/test changes remain authored and committed but unverified: gofmt/compile, focused/full Go tests, vet, independent renderer parity, and acceptance are pending.
- **L2193 plan:** re-check the latest run/job; when a runner starts, inspect test and vet results and fix concrete errors. If the queue remains unavailable, use a verified Go-capable checkout for focused tests and then `go test ./...` / `go vet ./...`. Do not add redundant parser cases until the existing batch is executed. Keep related tests in `filter_test.go`; no new test file.
- No CI workflow gates were changed or bypassed; no test pass or protocol acceptance is claimed.


## 2026-12-20 — L2193 validation-first checkpoint

- Current `main` HEAD: `77ff65e0a223b9b64823e53e5f7824ad6b205bc5`; branch inventory currently contains only `main`.
- L2192 is the latest implementation increment: `feSpotLight.specularExponent` accepts unrestricted finite `<number>` values, distinct from the 1–128 surface-highlight exponent on `feSpecularLighting`.
- Latest Actions push run #17346 (ID `50510604094`) targets this HEAD. Workflow `Go` is active; the single `test` job is queued with no steps. No CI diagnostics exist yet, so there is no evidenced runner/compiler/test failure to patch. Run #17345 and earlier recent pushes are also queued.
- The previous CLI module import mismatch was corrected on 2026-12-19, but no successful CI result has verified that correction.
- L2186–L2192 source/test changes remain authored and committed but unverified: gofmt/compile, focused/full Go tests, vet, independent renderer parity, and acceptance are pending.
- **L2193 plan:** re-check the latest run/job; when a runner starts, inspect test and vet results and fix concrete errors. If the queue remains unavailable, use a verified Go-capable checkout for focused tests and then `go test ./...` / `go vet ./...`. Do not add redundant parser cases until the existing batch is executed. Keep related tests in `filter_test.go`; no new test file.
- No CI workflow gates were changed or bypassed; no test pass or protocol acceptance is claimed.


## 2026-12-20 — L2193 Spotlight negative-exponent overflow

- **Finding:** `feSpotLight.specularExponent` is an unrestricted finite SVG `<number>`. A large negative value can produce a mathematically valid but unrepresentable positive focus factor. The specular renderer previously discarded non-finite highlights, turning saturated illumination transparent.
- **Implementation:** commit `2ed2167` caps only factors that overflow or exceed a finite safety bound. The bound accounts for the maximum supported lighting coefficient and the 16-sample cone integration; representable factors are unchanged. Downstream output conversion saturates to the channel range.
- **Regression:** commit `aa7148d` extends existing `filter_test.go` with an exponent `-1e6` helper case and diffuse/specular render-path checks for saturated off-axis white. No new test file.
- **Plan status:** implementation 100%; regression authoring 100%; gofmt/compile 0%; focused/full test execution 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** L2193 source and documentation push runs #17349–#17352 remain queued; latest observed #17352 (`50511026254`) has zero job steps and no logs. Do not treat queued runs as successful.
- **Next:** execute focused Spotlight/Lighting regressions, `go test ./...`, and `go vet ./...`; compare extreme negative exponent behavior against an independent renderer. Continue SVG 1.1 Filter Effects clause audit only after the validation evidence is recorded.


## 2026-12-20 — L2194 SpotLight perpendicular boundary

- **Finding:** the Filter Effects formula suppresses light when `L·S` is positive. The exact perpendicular boundary (`L·S == 0`) must still flow through `pow((-L·S), specularExponent)`; it must not be collapsed into the strictly outside-axis case.
- **Implementation:** commit `b586b9f` changes the spotlight guard from `cosine <= 0` to `cosine < 0`, so exponent semantics decide the zero-base case. Negative exponents use L2193's finite headroom handling.
- **Regression:** commit `f77c725` adds grouped tests for negative, zero, and positive exponents at exact perpendicular alignment in existing `filter_test.go`. No new test file.
- **Plan status:** implementation 100%; regression authoring 100%; gofmt/compile 0%; focused/full test execution 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** L2193/L2194 push runs #17349–#17356 remain queued. Latest observed pre-documentation run #17356 (`50511237738`) has zero job steps and no logs.
- **Next:** validate L2193/L2194 with focused Lighting tests, `go test ./...`, `go vet ./...`, and an independent renderer; then continue the Filter Effects clause audit.


## 2026-12-20 — L2195 inclusive 90° SpotLight cone boundary

- **Finding:** Filter Effects §9.10 excludes a sample only when `-L·S < cos(limitingConeAngle)`; the boundary is inclusive. At exactly 90°, floating-point `cos(π/2)` is a tiny positive value, so the strict comparison rejected a mathematically exact perpendicular sample.
- **Implementation:** commit `f5395f8` normalizes only the exact 90° threshold to zero, avoiding a broad epsilon that could admit samples just outside narrow cones.
- **Regression:** commit `0b4c472` extends the existing cone-boundary test with a 90° perpendicular sample and exponent zero, asserting the exact `pow(0,0)=1` boundary behavior, plus a clearly distinguishable off-axis sample rejected by a zero-degree cone. No new test file.
- **Plan status:** implementation 100%; regression authoring 100%; gofmt/compile 0%; focused/full test execution 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** L2195 source run #17359 (`50511513119`) and regression run #17360 (`50511533504`) are queued; no execution logs are available. Earlier runs also remain queued.
- **Next:** validate L2193–L2195 with focused Spotlight/Lighting tests, `go test ./...`, `go vet ./...`, and an independent renderer; then continue the Filter Effects clause audit.

- **Numerical precision refinement:** the initial absolute epsilon was removed after review because it could widen narrow cones. The implementation now corrects only the exact 90° cosine residue; a second regression protects the zero-degree cone edge.


## 2026-12-20 — L2196 inclusive zero-degree SpotLight axis

- **Finding:** a mathematically collinear target-axis and surface direction can normalize independently to a dot product a few ULPs below 1. A strict comparison against `cos(0°)=1` can reject the exact axis.
- **Implementation:** commit `28c7ef6` lowers the threshold by four representable steps only when the cone angle is exactly zero. Other narrow cone angles retain their unmodified cosine threshold.
- **Regression:** commit `33063fa` adds a nontrivial collinear-vector case with different magnitudes and improves the outside-axis test offset from `1e-7` (below reliable angular resolution at the chosen distance) to `1e-3`, so the test asserts a real, distinguishable out-of-cone direction.
- **Plan status:** implementation 100%; regression authoring 100%; gofmt/compile 0%; focused/full test execution 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** source and regression pushes trigger new queued runs; verify latest run after documentation commit. Queued does not mean pass.
- **Next:** validate L2193–L2196 with focused Spotlight/Lighting tests, `go test ./...`, `go vet ./...`, and an independent renderer; continue Filter Effects clause audit afterward.

## 2026-12-20 — L2197 unrestricted finite distant-light elevation

- **Finding:** SVG 1.1 §15.8.2 defines `feDistantLight.elevation` as `<number>` without a stated ±90° restriction. The specified direction formula uses sine and cosine, so finite values outside that interval remain meaningful.
- **Implementation:** commits `7b8eda` and `46a2697` remove the parser and runtime range checks. Commit `f5638c2` reduces finite azimuth/elevation modulo 360 before converting to radians, avoiding intermediate overflow for very large finite degree values. Commit `6fd29f9` exempts only distant-light azimuth/elevation from the generic 1e6 spatial numeric safety cap; non-finite values remain invalid.
- **Regression:** commits `d7d3acb`, `9760b5b`, `146fc60`, and `b60df75` add grouped parser acceptance for -120°, 120°, 450°, and 1e308 in elevation, plus -1e308 azimuth; verify periodic direction equivalence; retain rejection of non-finite NaN; and assert huge finite values yield a finite unit vector.
- **Files:** existing `filter_lighting_parse.go`, `filter_lighting_geometry.go`, and `filter_test.go`; no new files.
- **Plan status:** implementation 100%; regression authoring 100%; standalone Go math smoke-check 100%; gofmt/whole-package compile 0%; focused/full tests 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** latest observed run #17384 (`50513060226`) remains queued with no job steps or logs. Queued does not mean pass.
- **Next:** validate L2193–L2197 together; continue checking other light-source and Filter Effects attributes for implementation-imposed constraints absent from SVG 1.1.

## 2026-12-20 — L2198 unrestricted finite SpotLight focus exponent

- **Finding:** SVG 1.1 §15.8.4 defines `feSpotLight.specularExponent` as `<number>` with initial value 1 and no 1e6 limit. The generic lighting parser incorrectly reused the spatial-coordinate safety cap, even though the focus calculation already saturates extreme negative exponents safely.
- **Implementation:** commit `483e362` exempts only `feSpotLight.specularExponent` from `maxSVGFilterLightCoordinate`. Distant-light azimuth/elevation exemptions remain unchanged; spatial light coordinates and other bounded coefficients retain their safety cap. Non-finite numeric syntax remains rejected.
- **Regression:** commit `42610e4` extends grouped parser tests to `1e308` and `-1e308`, checks the finite saturated focus factor at `-1e308`, and exercises diffuse and specular render paths with the extreme negative exponent. The separate `feSpecularLighting.specularExponent` 1–128 validation remains tested.
- **Files:** existing `filter_lighting_parse.go` and `filter_test.go`; no new files.
- **Plan status:** implementation 100%; regression authoring 100%; standalone Go math smoke-check 100%; gofmt/whole-package compile 0%; focused/full tests 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** previous latest observed run #17385 (`50513128963`) remained queued; L2198 pushes trigger newer runs. Queued does not mean pass.
- **Next:** validate L2193–L2198 together; continue the clause-by-clause Filter Effects audit.


## 2026-12-20 — L2199 unrestricted finite diffuse/specular constants

- **Finding:** SVG 1.1 defines `diffuseConstant` and `specularConstant` as non-negative numbers without the implementation's 1e6 upper bound. The shared lighting parser had incorrectly treated them as spatial coordinates.
- **Implementation:** commit `5092bb9` exempts only `feDiffuseLighting.diffuseConstant` and `feSpecularLighting.specularConstant` from the coordinate cap. Existing non-negative and finite-value checks remain active.
- **Numerical output:** the specular renderer now treats a positive-infinite highlight intermediate from a huge finite coefficient as saturated light, not as an invalid transparent sample. NaN and non-positive values remain skipped; existing color-channel clamping saturates the positive infinity.
- **Regression:** grouped parser cases verify both coefficients accept `1e308`; tests remain in `filter_test.go`, with no new file.
- **Plan status:** implementation 100%; parser regression authoring 100%; pixel-level render saturation regression authored in `filter_test.go` commit `585cad4`; gofmt/compile 0%; focused/full tests 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** the pre-L2199 runs #17386–#17388 were still queued; check the new push run separately. Queued does not mean pass.
- **Next:** add a pixel-level saturation regression for extreme specularConstant, validate L2193–L2199 together, and continue the Filter Effects clause audit.

- **Regression refinement:** commit `585cad4` changes the existing extreme negative SpotLight exponent render regression to use `specularConstant=1e308`, forcing the intermediate highlight to positive infinity and asserting that the output remains saturated opaque white.


## 2026-12-20 — L2200 unrestricted finite lighting surfaceScale

- **Finding:** SVG 1.1 defines `surfaceScale` as a `<number>` without a non-negative restriction or upper bound. The generic parser's 1e6 spatial cap was therefore incorrect. W3C source: https://www.w3.org/TR/SVG11/filters.html#feDiffuseLightingElement.
- **Parser:** exempt `surfaceScale` on both diffuse and specular lighting from the coordinate cap. Finite parsing remains; negative values are accepted.
- **Numerics:** introduced `svgFilterLightingSurfaceNormalForScale`, which scales the full candidate normal before normalization so large finite surfaceScale values do not overflow gradient multiplication. Both Sobel and singleton-dimension paths now pass unscaled derivatives to this helper.
- **Regression:** parser tests cover `-1e308`, zero, and `1e308`; normal tests cover both signs of `1e308`. Tests are grouped in `filter_test.go`.
- **Plan status:** implementation 100%; parser and normal regression authoring 100%; gofmt/compile 0%; focused/full tests 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **Commits:** `2353b10` geometry; `f00026a` parser; `998573e` tests.
- **CI:** pre-L2200 latest run #17392 was queued with no job logs; check new push runs after the documentation commit.
- **Next:** audit PointLight/SpotLight coordinates separately from true lighting coefficients, and validate L2193–L2200 together.


## 2026-12-20 — L2201 unrestricted finite PointLight/SpotLight coordinates

- **Finding:** SVG 1.1 defines PointLight `x/y/z` and SpotLight `x/y/z/pointsAtX/pointsAtY/pointsAtZ` as `<number>` coordinates, without a generic 1e6 numeric bound. W3C sources: https://www.w3.org/TR/SVG11/filters.html#fePointLightElement and https://www.w3.org/TR/SVG11/filters.html#feSpotLightElement.
- **Parser:** exempt exactly those light-source attributes from the spatial safety cap while retaining finite-number validation.
- **Numerics:** the existing vector-direction helper divides both endpoints by a shared maximum magnitude before subtraction. This avoids subtraction overflow and yields a finite normalized direction even if the true distance is +Inf in float64.
- **Regression:** grouped parser tests cover all PointLight and SpotLight coordinates at ±1e308; direction tests cover point and spot vector math at the same scale. No new test file.
- **Plan status:** parser and vector math implementation 100%; regression authoring 100%; gofmt/compile 0%; focused/full tests 0%; vet 0%; independent renderer comparison 0%; acceptance 0%.
- **Commits:** `9d5fe60` parser; `8b1e95a` tests.
- **Runtime boundary:** an affine transform producing a non-finite transformed coordinate remains rejected; this is a float64 representability boundary, not a parser-level arbitrary cap.
- **Next:** inspect the exact transformed-position behavior and test identity/non-identity transforms; validate L2193–L2201 together.

- **CI recheck after L2201:** push run #17399 (`50514687262`, HEAD `9b33099`) is still `queued`; its `test` job has no steps or logs yet. This is not a pass. Earlier queued runs #17396–#17398 are also not evidence of test success.


## 2026-12-20 — L2202 transformed unrestricted lighting coordinates

- **Finding:** L2201 removed the parser's arbitrary numeric cap for finite PointLight/SpotLight coordinates. Forward rendering then maps their XY positions through the effective primitiveUnits affine transform. The contract must distinguish finite source coordinates that remain representable after transformation from values whose transformed result overflows float64.
- **Implementation review:** both diffuse and specular paths transform PointLight/SpotLight XY coordinates before validating the resulting light position; SpotLight target XY coordinates follow the same transform and are validated through target-direction construction. Z remains in the filter's lighting coordinate system. No production defect was confirmed in this review.
- **Regression:** commit `128cd53` adds one grouped test in the existing `filter_test.go`: PointLight and SpotLight with finite coordinates at 1e308 must pass under identity transform for both diffuse and specular rendering; a scale-2 transform that makes transformed XY unrepresentable must fail safely. No new test file.
- **Plan status:** implementation review 100%; regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; independent renderer comparison 0%; acceptance 0%.
- **CI:** the latest observed main push run before this regression was #17400 (`50514801070`, HEAD `aa53800`), queued with no completed job evidence. Check the new test commit's push run; queued is not a pass.
- **Next:** verify the L2202 regression against the actual CI result; then audit transformed SpotLight target coordinates separately (including finite-to-infinite affine overflow), followed by the combined L2193–L2202 Lighting regression suite.


## 2026-12-20 — L2203 SpotLight transformed target overflow

- **Audit finding:** SpotLight light position and target are transformed independently in both diffuse and specular renderers. L2202 covered overflow of the light position, but its target remained at zero; that left the transformed `pointsAtX`/`pointsAtY` overflow path without a direct regression.
- **Regression:** commit `c6dc5b1` adds `TestSVGFilterSpotLightTransformedTargetCoordinateOverflow` to the existing `filter_test.go`. It verifies a finite `pointsAtX=1e308` target renders with identity transform, but is rejected when a scale-2 primitive transform makes the transformed target non-finite. Both feDiffuseLighting and feSpecularLighting are covered. No new test file and no production change were needed: current validation rejects the transformed invalid direction.
- **Plan status:** audit 100%; regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **CI observation:** the previously inspected Actions queue had #17401 and #17402 still queued, along with older runs. This indicates a repository-wide runner/queue delay, not a confirmed test failure. Check the push run for `c6dc5b1` before drawing a conclusion.
- **Next:** audit transformed target coordinates for underflow/cancellation and very small affine scales; then consolidate L2202–L2203 into the lighting edge-case regression review.


## 2026-12-20 — L2204 tiny-scale affine lighting transforms

- **Audit finding:** the lighting normal transform normalizes the affine matrix before determinant evaluation, and point/spot direction construction scales both endpoints before subtraction. These paths are intended to preserve direction under very small but invertible scales; a direct renderer regression was missing.
- **Regression:** commit `1eda2b9` adds `TestSVGFilterLightingTinyScaleAndCancellation` to the existing `filter_test.go`. PointLight and SpotLight are exercised through both diffuse and specular paths with (1) a uniform `1e-300` scale mapping `1e308` XY coordinates to finite ordinary-sized positions, and (2) an invertible affine transform combining a `1e-308` product with a `-1` translation. These cases must render without error. No new test file and no production change were made.
- **Plan status:** numerical-path audit 100%; regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** verify L2202–L2204 under executable tests when Actions runners become available; then review cancellation-sensitive transformed XY calculations and coordinate consistency between point and spot targets.


## 2026-12-20 — L2205 preserve adjacent large-coordinate lighting vectors

- **Audit finding:** `svgFilterVectorDirection` previously divided both endpoints by their shared maximum magnitude before subtracting. For distinct adjacent float64 values near 1e308, both quotients can round to the same value, incorrectly turning a valid non-zero direction into a zero vector. This is a precision-loss defect, distinct from overflow protection.
- **Production fix:** commit `a347dc8` changes vector construction to subtract first when all three component differences remain finite, then scale the delta for safe normalization and distance calculation. Only when direct subtraction overflows (for example opposite-sign extreme endpoints) does it fall back to the prior shared-endpoint scaling strategy. This preserves close-coordinate precision without reintroducing overflow.
- **Regression:** commit `96a081c` adds `TestSVGFilterVectorDirectionPreservesAdjacentLargeCoordinates` to the existing `filter_test.go`. It checks forward/reverse adjacent values around 1e308, exact direction and representable distance, plus the opposite-sign MaxFloat64 fallback whose true distance is +Inf. No new test file.
- **Plan status:** defect reproduced by numerical analysis; implementation 100%; regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** exercise the corrected vector helper through PointLight and SpotLight renderer paths, and inspect near-coincident target/light vectors after affine transforms. Then execute focused and full tests when Actions runners become available.


## 2026-12-20 — L2206 SpotLight near-coincident large target direction

- **End-to-end numerical follow-up:** the L2205 helper regression proves the vector direction survives adjacent large coordinates. This additional case verifies the same geometry through SpotLight validation and angular attenuation, where the target and light are distinct by exactly one representable float64 step near 1e308.
- **Regression:** commit `9adb1d8` adds `TestSVGFilterSpotLightAdjacentLargeTargetDirection` to `filter_test.go`. It requires the target direction to validate and the forward-collinear attenuation factor to remain 1. No new test file or production change.
- **Plan status:** targeted regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** once CI runners start, run the L2202–L2206 focused Lighting set and full suite; inspect any failure before changing implementation. Continue the SVG 1.1 filter-lighting clause matrix after numerical validation.


## 2026-12-20 — L2207 affine lighting coordinate consistency

- **Audit finding:** diffuse and specular renderers both map PointLight XY and SpotLight target XY through the same effective affine transform, while retaining each light's Z coordinate. This is consistent with the two-dimensional transform model; translation cancels from direction vectors, while non-uniform scale and shear legitimately change their direction.
- **Regression:** commits `5b6b212` and `5fcd0a0` extend the existing `filter_test.go` with `TestSVGFilterLightingAffineCoordinateConsistency`. It covers non-uniform scale, quarter-turn rotation, and combined shear; verifies the expected transformed SpotLight axis from the affine linear components with unchanged Z; and exercises PointLight/SpotLight through both diffuse and specular renderers. No new test file or production change.
- **Plan status:** renderer audit 100%; regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** execute and format the consolidated L2202–L2207 cases when Actions runners are available; continue reviewing the SVG 1.1 Filter Effects lighting rules, particularly coordinate systems, normal transformation, and the interaction of `kernelUnitX`/`kernelUnitY` with non-uniform transforms.


## 2026-12-20 — L2208 inverse-transpose Lighting surface normals

- **Audit finding:** the renderer's transformed surface normal must apply the inverse transpose of the affine linear transform to the height gradient. This is not equivalent to applying the forward transform, especially under non-uniform scale, shear, and reflection. Translation has no role in the normal matrix.
- **Regression:** commit `90e9d8a` adds `TestSVGFilterLightingNormalInverseTransposeAffine` to the existing `filter_test.go`. It checks non-uniform scale, quarter-turn rotation, shear, and reflection combined with scale. Expected vectors are calculated directly from the original matrix inverse-transpose formula, independently of the scale-normalized production helper. No production change or new test file.
- **Plan status:** inverse-transpose implementation audit 100%; independent expected-value regression authoring 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** inspect kernelUnitX/kernelUnitY sampling against the primitiveUnits transform, add numerical regressions for axis-specific spacing under anisotropic transforms, and execute the accumulated L2202–L2208 suite when runners become available.


## 2026-12-20 — L2209 transformed kernel axes on singleton rasters

- **Defect found:** the singleton-width/height fallback inferred whether `du` or `dv` existed from raster width/height. Under rotation or shear, user-space kernel axes map through the affine transform and can have support along the other device axis; the old branch could therefore erase a valid height gradient and produce an incorrectly flat normal.
- **Production fix:** commit `6153fec` estimates each derivative independently along its transformed `(a,b)` or `(c,d)` kernel vector. It selects centered, forward, backward, or zero difference based on whether the corresponding sample positions lie within the source pixel-edge bounds. It no longer assumes user X corresponds to raster X or user Y to raster Y.
- **Regression:** commits `09bb635` and `606d2b3` add `TestSVGFilterLightingSingletonDimensionRespectsTransformedKernelAxes` to the existing `filter_test.go`. A 1x3 alpha ramp under 90-degree rotation must retain a non-flat normal; identity behavior is also checked. No new test file.
- **Plan status:** defect reproduction and affine-axis audit 100%; implementation 100%; regression authoring 100%; gofmt 0%; focused test 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** inspect singleton 3x1 symmetry, fractional and sheared kernel offsets near image boundaries, and compare the edge fallback with SVG 1.1 lighting kernel rules. Run formatting and the accumulated suite when a runner is available.


## 2026-12-20 — L2210 singleton kernel-axis symmetry and shear

- **Coverage extension:** added a 3x1 counterpart to the existing 1x3 singleton regression under quarter-turn rotation, checking that the retained gradient rotates to the corresponding device-space normal. Added a 1x3 shear case with fractional `kernelUnitX`/`kernelUnitY` offsets; bilinear samples remain supported and the transformed normal remains finite and correctly oriented.
- **Regression:** commits `84d4492` and `054d271` extend the existing `filter_test.go`; no additional test file. The assertions account for the inverse-transpose mapping: the rotated row faces -X, while the sheared vertical ramp remains -Y-facing in device space.
- **Plan status:** 3x1/1x3 symmetry coverage 100%; fractional/sheared kernel sampling coverage 100%; gofmt 0%; focused tests 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** validate the numerical expected values against the SVG 1.1 edge/corner Sobel tables, inspect degenerate/near-singular transformed kernel vectors, then run focused and full tests when Actions runners become available.


## 2026-12-20 — L2211 near-singular affine Lighting normal path

- **Audit:** the normal-transform helper normalizes the affine linear matrix before determinant evaluation, so a near-parallel but representably nonsingular basis can be distinguished from an exactly singular matrix. Existing tests covered the helper's near-singular arithmetic but not the complete transformed Sobel sampling path.
- **Regression:** commit `35fe561` adds `TestSVGFilterLightingSurfaceNormalNearSingularAffineSampling` to the existing `filter_test.go`. It exercises fractional anisotropic kernel units, a matrix with `d=Nextafter(1,2)` and nearly parallel basis vectors, finite unit-normal output, and rejection of an exactly singular matrix. No production change or new test file.
- **Plan status:** full-path near-singular regression authoring 100%; production audit 100%; gofmt 0%; focused test 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** audit how transformed 3x3 kernel support intersects source boundaries under quarter-turn and shear transforms. Current edge/corner coefficient selection is keyed to device raster edges, while sample positions are transformed kernel offsets; add an independent reference for boundary-crossing affine kernels before deciding whether a production correction is needed.


## 2026-12-20 — L2212 rotated Sobel support at image boundaries

- **Audit risk:** the 3x3 sampling positions are mapped through the affine transform, but edge/corner coefficient selection is classified using device raster `x/y` boundaries. A quarter-turn exchanges the user-space kernel axes relative to those device edges, so the existing mild-shear plane regression does not fully exercise rotated boundary support.
- **Regression:** commits `bdc222f` and `af998fb` add `TestSVGFilterLightingRotatedSobelKernelAtAllImageEdges` to the existing `filter_test.go`. It uses a non-zero-origin planar alpha ramp, quarter-turn rotation, and checks the independently derived plane normal at every pixel, including all edges and corners. The ramp stays within the 8-bit alpha range. No production change pending test evidence.
- **Plan status:** rotated boundary regression authoring 100%; production behavior verdict pending execution; gofmt 0%; focused test 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** run the L2212 case as soon as a runner is available. If it fails, replace device-edge table selection with support-aware affine edge handling while preserving the exact SVG 1.1 tables for axis-aligned transforms; add quarter-turn and shear reference cases before accepting a production change.


## 2026-12-20 — L2213 sheared anisotropic Sobel boundary coverage

- **Regression:** commit `b593e5a` adds `TestSVGFilterLightingShearedAnisotropicSobelAtAllImageEdges` to the existing `filter_test.go`. It exercises a non-zero-origin planar alpha field at every pixel with a non-orthogonal affine shear and unequal fractional kernel units, asserting a constant independently derived plane normal. The alpha ramp remains within 8-bit range.
- **Purpose:** combine the previously separate affine-shear and anisotropic-kernel edge checks. The test is intended to expose any mismatch between device-edge/corner coefficient selection and transformed sampling support; it is not yet evidence of a production defect until executed.
- **Plan status:** sheared anisotropic boundary regression authoring 100%; production verdict pending test execution; gofmt 0%; focused test 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; acceptance 0%.
- **Next:** obtain an Actions runner result for L2212/L2213, then derive support-aware coefficients from the actual transformed sample footprint if the independent plane tests fail. Preserve normative SVG 1.1 coefficient tables for identity/axis-aligned cases and add targeted comparisons before modifying production logic.


## 2026-12-20 — L2213 validation and CI queue checkpoint

- **Source audit:** current main contains grouped lighting regressions through L2213 in filter_test.go, including singleton transformed kernel axes, singleton-axis symmetry/shear, near-singular affine sampling, rotated Sobel boundaries, and sheared anisotropic Sobel boundaries.
- **Plan reconciliation:** L2212/L2213 remain regression-authoring evidence only. No production correction is justified until the plane-field expectations are executed against the current implementation.
- **GitHub Actions:** current main is 6c7e918219cad14f1111b02348de3a2cafdc2fbc; push run #17430 (50516641506) is queued. Earlier consecutive push runs #17421 and #17429 are also queued. No job has started, so there are no step logs and no pass/fail verdict to diagnose. This is runner queueing, not an observed test failure.
- **Validation status:** local Go execution unavailable in this remote editing pass; gofmt, focused tests, go test ./..., go vet ./..., and independent renderer comparison remain unverified. Do not mark the new cases accepted.
- **Next:** monitor #17430 until it starts; inspect Test and Vet logs if either fails. Once executable CI evidence exists, run/compare the L2212/L2213 lighting edge fixtures and only then decide whether support-aware affine Sobel coefficients need a production change. Keep all regressions in filter_test.go.


## 2026-12-20 — L2214 affine-boundary coefficient audit

- **Current main at audit:** a122d928121eb22fad432c4f2ea64c490ccb8caf. The repository has only the main branch; no feature branch was created.
- **Independent numerical audit:** reimplemented the currently documented 3x3 sampling positions, edge/corner coefficient selection, transparent out-of-bounds sampling, and inverse-transpose normal conversion in a standalone numerical check. For the L2212 quarter-turn planar fixture, the current device-edge coefficient selection does not preserve the expected user-space kernel support at boundaries; the modeled result deviates substantially from the independently derived plane normal. This is a diagnostic model, not execution of the Go test and not a substitute for CI.
- **Likely defect boundary:** device-space top/left/right/bottom classification is insufficient after a rotation exchanges the transformed kernel axes. L2213's shear plus anisotropic kernel requires a separate executed verdict; do not infer its outcome from L2212.
- **Implementation direction to evaluate after Go execution:** preserve normative coefficient tables for identity/axis-aligned cases; for non-axis-aligned transforms, derive edge support from the actual transformed sampling footprint and validate the derivative estimator against planar fields, all edge orientations, corners, reflection, and anisotropic units. Do not land a heuristic solely from this model.
- **CI:** latest observed run #17434 for the then-current main head remained queued, as did #17430–#17433. No job logs exist; no CI failure has yet been observed. Local Go toolchain execution was unavailable in this pass.
- **Status:** audit hypothesis 100%; production fix 0%; Go focused/full tests 0%; vet 0%; CI confirmation 0%; independent renderer comparison 0%; conformance acceptance 0%.
- **Next:** wait for an executable runner result. If L2212 fails, implement support-aware affine boundary handling in filter_lighting_geometry.go, retain grouped regressions in filter_test.go, then run gofmt, focused test, go test ./..., go vet ./..., and reference-renderer comparison before acceptance.


## 2026-12-20 — L2215 normative sampling-grid clarification

- Re-read SVG 1.1 Second Edition §15.14 (W3C Recommendation, 2011-08-16), especially the implicit pixel-grid and resampling requirements and the complete interior/edge/corner Sobel tables.
- Normative detail: `kernelUnitLength` defines an implicit pixel grid in filter-effects coordinates. When it does not match `filterRes`, the input is temporarily resampled to that grid, the 3×3 Sobel operation is applied there, and the result is resampled back. The tables classify interior, edge, and corner pixels in that calculation grid. This is more precise than describing the issue only as device-space edge classification.
- Current implementation instead evaluates transformed kernel offsets directly against the existing device raster and selects Sobel tables from that raster's axis-aligned bounds. That is a potential mismatch with the specified implicit-grid/resampling model for rotated or sheared transforms. The exact expected behavior still needs a reproducible renderer comparison; do not label it a confirmed browser bug.
- L2212/L2213 remain source-authored tests only. Their planar-ramp expectations are useful diagnostics, but they do not alone prove SVG conformance because the input raster boundary, transformed sample footprint, and normative intermediate-grid resampling must be modeled consistently.
- CI runs #17430–#17438 remain queued in the latest observed Actions listing; no runner or step logs are available. No local Go toolchain result is available in this environment.
- **Status:** normative clarification 100%; implementation 0%; Go execution 0%; CI 0%; independent renderer comparison 0%; acceptance 0%.
- **Next:** construct a fixture whose input field and clipping are defined in filter-effects coordinates, derive its implicit kernel grid, then compare output with librsvg/browser. Prefer an explicit intermediate-grid resampling path if required by evidence; preserve the normative edge/corner kernels on that grid.


## 2026-12-20 — L2217 rotated edge-classification candidate

- Source review isolated a specific coordinate-frame mismatch candidate in `svgFilterSurfaceNormalForTransform`: kernel taps are positioned along transformed kernel axes, while the Sobel edge/corner table is selected from axis-aligned device-raster bounds.
- At a 90° rotation, device top/left support maps to different kernel-grid row/column sides. Under shear, the clipped rectangle becomes a parallelogram in kernel coordinates, so a simple edge-label swap is insufficient.
- This is a source-level candidate only. No claim of a reproduced rendering failure is made. Next test: enumerate the 3×3 tap support mask for rotated and sheared transforms, assert its correspondence with the selected table, then model normative intermediate-grid resampling.
- CI latest run #17442 remains queued without a runner; Go tests, vet and renderer comparison remain unexecuted.
- **Status:** source audit 100%; focused reproduction 0%; production correction 0%; Go execution 0%; CI 0%; renderer comparison 0%; acceptance 0%.


## 2026-12-20 — L2218 rotated support-mask regression authored

- Added one focused test to the existing `filter_test.go`: constant alpha height field + 90° rotation + all four corners and four edge midpoints; expected surface normal is +Z everywhere.
- This isolates boundary-table/support mismatch without conflating it with a planar-ramp gradient or fractional interpolation error.
- No new test file and no production algorithm change.
- Test is authored but not executed. The GitHub Actions queue has not started runners in the latest observation; local repository clone remains unavailable in this environment.
- **Status:** authored 100%; local execution 0%; CI 0%; production fix 0%; renderer comparison 0%; conformance acceptance 0%.


## 2026-12-20 — L2218 quarter-turn support derivation

- Derived the exact top-left 3×3 in-bounds mask for the 90° matrix: rows 0–1, columns 1–2.
- Compared it with the currently selected device-space top-left Sobel table. Its nonzero `ky` taps overlap the valid constant-alpha samples asymmetrically, producing `sumY=-3h`; the corner factor yields `dv=-2h`. The expected normal therefore has a nonzero X component (about -0.708 for alpha 128/255).
- This is a hand-derived source-level prediction, **not** a test execution or CI failure report. L2218 is expected to expose the mismatch once a runner starts.
- Do not apply a simple corner-label swap as a general affine fix; arbitrary rotation/shear requires a correct implicit sampling-grid and resampling model.
- CI run #17445 remains queued at last check; no job logs are available.
- **Status:** derivation 100%; runtime reproduction 0%; general affine model 0%; production fix 0%; CI 0%.


## 2026-12-20 — L2219 aligned-grid Lighting kernel control

- Added `TestSVGFilterLightingAlignedKernelSupportKeepsFlatSurface` to the existing `filter_test.go`.
- The constant-alpha fixture checks all nine normative Sobel support classes (interior, four edges, four corners) on the identity/aligned grid. This establishes a control before interpreting L2218's quarter-turn support result.
- No production algorithm change and no new test file.
- **Plan status:** aligned-grid regression authoring 100%; gofmt 0%; focused test 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; independent renderer comparison 0%; acceptance 0%.
- **Next:** obtain an executable Actions runner result; run L2218/L2219 together. Preserve the identity-grid Sobel tables, then implement a normative implicit kernel-grid/resampling path only after the affine boundary fixture has an executed, independently justified failure.


## 2026-12-20 — L2220 bilinear boundary support audit and CI queue checkpoint

- Re-inspected `svgFilterAlphaHeightAt`: sampling coordinates are in pixel-edge space and each tap is bilinearly reconstructed from up to four integer pixel samples. Out-of-bounds source pixels contribute transparent zero; a tap whose center is outside the source can still have a non-zero interpolation footprint inside it.
- Therefore a binary 3×3 tap-center in-bounds mask is insufficient as a general support oracle for fractional offsets, anisotropic kernel units, and affine transforms. The next reference model must record the four bilinear weights per tap, sum the effective source support, and compare the resulting discrete derivative against the specified intermediate kernel-grid operation.
- This refines (does not invalidate) the L2218 quarter-turn hand derivation: its integer-aligned quarter-turn fixture has exact pixel-center tap positions, while fractional/sheared cases require weighted support analysis.
- No production change made; no new test file added. Avoid changing edge coefficients from a boolean mask or a heuristic label swap.
- **CI checkpoint:** the latest Actions listing still shows the newest main runs queued with no executable job logs. This is runner availability/queueing, not an observed test failure. Local Go execution remains unavailable in this pass.
- **Plan status:** bilinear sampler audit 100%; weighted support reference model 0%; focused test execution 0%; production correction 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; independent renderer comparison 0%; acceptance 0%.
- **Next:** implement a small test-only weighted-footprint oracle alongside the existing Lighting tests in `filter_test.go`; use it to distinguish aligned integer-grid controls from fractional/rotated/sheared cases. Then wait for Actions to start and execute the focused tests before any production algorithm change.


## 2026-12-20 — L2221 existing bilinear boundary-test reuse audit

- Before adding another helper or test file, searched the existing grouped `filter_test.go` coverage.
- Existing `TestSVGFilterAlphaHeightAtFractionalSamplesAcrossAllBoundaries` already provides an independent set of expected values for fractional samples at all four edges and corners, including transparent out-of-bounds contributions and a non-zero source origin.
- Existing `lightingTestBilinearAlpha` independently evaluates bilinear interpolation for in-bounds fractional samples used by the non-planar anisotropic Lighting reference. It deliberately does not cover out-of-bounds taps, so it must not be reused as the boundary oracle without extending its bounds behavior.
- Decision: reuse and extend the existing grouped Lighting reference tests rather than introduce a separate test file or duplicate the lower-level interpolation cases. The missing test should compare the 3×3 transformed kernel's boundary samples against an independent transparent-outside weighted sampler, then verify the derivative/normal expectation.
- **Plan status:** existing-test inventory 100%; duplicate-test avoidance 100%; affine boundary weighted oracle 0%; focused/full test execution 0%; CI confirmation 0%; production correction 0%; acceptance 0%.
- **Next:** extend the existing independent Lighting reference helper with transparent-outside support (or add a narrowly scoped companion helper next to it), then author one grouped regression for fractional quarter-turn and shear boundary sampling. Do not alter production code until executable results and the normative intermediate-grid model agree.


## 2026-12-20 — L2222 fractional affine Lighting weighted-support regression

- Extended the existing `filter_test.go` Lighting reference group; no new test file.
- Added `lightingTestBilinearAlphaTransparent`, an independent test-only bilinear sampler that assigns zero alpha to taps outside the source rectangle.
- Added `TestSVGFilterLightingFractionalAffineBoundaryUsesWeightedTapSupport`: a nonuniform alpha field, non-zero source origin, fractional anisotropic kernel units, and a sheared transform place the Sobel footprint across the left source boundary. The expected normal is derived from the existing left-edge normative table and independently weighted four-pixel bilinear samples.
- Scope is deliberately narrow: this locks the current left-edge coefficient table and fractional transparent-outside interpolation behavior for this fixture. It does not establish full SVG implicit-grid/resampling conformance and is not evidence that the general affine issue is resolved.
- **Plan status:** test/reference authored 100%; gofmt 0%; focused test 0%; `go test ./...` 0%; `go vet ./...` 0%; CI confirmation 0%; renderer comparison 0%; conformance acceptance 0%.
- **Next:** obtain an Actions runner and execute the focused Lighting tests. If the fixture passes, use it as a sampler control while separately testing the normative implicit kernel-grid resampling behavior. If it fails, inspect the actual Go assertion before changing production code.


## 2026-12-20 — L2223 weighted-support fixture range review

- Reviewed the new fixture's generated alpha range and adjusted its polynomial so every source alpha remains within the intended 8-bit range. This avoids accidental uint8 wraparound becoming an unintended discontinuity in the test field.
- No production code changed; all related Lighting coverage remains grouped in `filter_test.go`.
- **Plan status:** fixture range review 100%; Go formatting/execution 0%; CI 0%; renderer comparison 0%; acceptance 0%.


## 2026-12-20 — L2224 Filter Background Phase C status reconciliation

- Audited the implementation against the phase plan rather than relying on its old top-line status.
- Confirmed source-level BackgroundImage/BackgroundAlpha support in `filter.go`: both names are resolved through the same invocation path, and `materializeBackgroundInputs` materializes the paired raster/alpha inputs from one captured backdrop.
- Confirmed `background_filter_inputs.go` derives alpha-only pixels from the same backdrop image, charges the allocation to `temporarySurfaceBudget`, and registers the surface with invocation-owned cleanup.
- Confirmed the existing `background_test.go`, `enable_background_test.go`, and Phase C progress documents contain broad source-level regression coverage for scope selection, nested/unavailable scopes, budget failures, retries, region transforms, and Filter input reuse.
- Corrected stale documentation: the original design document is now marked as historical architecture rationale, and the Phase C plan now records C1-C4 as implemented at source level while keeping C5 acceptance open. This is not a claim of full conformance.
- **Validation status:** no local Go execution available; latest Actions run #17457 has a queued job with no runner/logs. Focused tests, full suite, vet/race, and independent renderer comparison remain unverified.
- **Plan status:** C1-C4 source-path audit 100%; C5 executed regression acceptance 0%; full SVG 1.1 clause audit remains ongoing.
- **Next:** prioritize obtaining an executable Go test run. Once available, run Background/Filter focused tests first, then `go test ./...`, `go vet ./...`, race checks, and independent renderer fixtures. Do not add more near-duplicate tests until these authored regressions have runtime feedback.


## 2026-12-20 — L2225 protocol inventory reconciliation

- Updated the Filter Background Inputs row in `docs/SVG_PROTOCOL_COVERAGE.md`: source-level C1-C4 paths are present, while C5 execution and independent-renderer acceptance remain open.
- Updated the immediate priority so the roadmap no longer describes all of Phase C as unimplemented. The next work is validation of C3 final-compositing boundaries and C4 input semantics, not duplicating already-present resolver/materialization code.
- The inventory still intentionally publishes no overall percentage: the SVG edition/profile denominator and per-clause executed evidence are not yet closed.
- **CI checkpoint:** latest three main runs remain `queued` with no conclusion; no runner logs or test output exist. This is neither a pass nor a failure.
- **Plan status:** Filter Background source/inventory reconciliation 100%; executable C3/C4 acceptance 0%; complete SVG 1.1 denominator and clause closure 0%; full Go/vet/race and renderer acceptance 0%.
- **Next:** use the first available runner to execute the existing Background, Filter, Pattern, and Lighting test groups; triage actual output before authoring more overlapping regressions.


## 2026-12-20 — L2226 Filter inventory stale-status cleanup

- Cross-checked the top-level Filter Effects row against the dedicated Background Inputs row and Phase C plan.
- Removed the obsolete statement that Phase C Background inputs are still under development. The Filter Effects row now distinguishes the broader incomplete Filter Effects module and unaccepted Lighting implementations from the separately tracked Background C1-C4 source paths / C5 validation gate.
- No runtime behavior or test source changed; this is a consistency correction so the protocol inventory does not simultaneously claim C1-C4 implemented and Background Phase C generally unimplemented.
- **Validation:** latest main Actions runs are still queued without runner assignment or logs. No Go test result can be inferred.
- **Plan status:** inventory consistency correction 100%; Filter Effects runtime acceptance remains open; SVG 1.1 clause denominator and full conformance closure remain open.
- **Next:** resume clause-level implementation only after executable feedback becomes available; prioritize the already-authored Lighting affine-boundary probes and Background/Filter focused suites rather than expanding duplicate source-only tests.


## 2026-12-20 — L2227 Lighting implicit-grid conformance finding

- Re-read the normative SVG 1.1 Second Edition §15.14 text rather than treating transformed tap sampling as equivalent to the prescribed grid model.
- The specification says `kernelUnitLength` establishes an implicit pixel grid in filter-effects coordinates; when it differs from the filter image grid, the input is temporarily rescaled, the Sobel filters run on that resampled image, and the result is resampled back. Bilinear/bicubic interpolation is recommended for high-quality output.
- The current helper samples at transformed kernel offsets but chooses Sobel edge/corner tables from device-space bounds. A static numerical mirror of the existing quarter-turn flat-field L2218 fixture yields a non-zero derivative at the device top-left corner. This is a source-level diagnostic, not a Go test result or renderer comparison.
- This confirms that a table permutation alone is not a complete fix: arbitrary affine shear and fractional anisotropic units require an explicit kernel-grid mapping/resampling design.
- Updated the Lighting plan with L8. Production algorithm unchanged pending the grid mapping, allocation-budget design, and a defensible test oracle.
- **Status:** normative requirement audit 100%; diagnostic reproduction 100%; production implementation 0%; Go execution 0%; independent renderer comparison 0%; conformance acceptance 0%.
- **Next:** design the bounded resampling surface and coordinate mapping; then implement it in the existing Lighting geometry path and keep tests consolidated in `filter_test.go`.


## 2026-12-20 — L2228 Lighting L8 coordinate contract

- Audited the active filterRes path: lighting dispatch obtains `primitiveUnitsTransform`, then composes it with `svgFilterRasterMatrix` to obtain primitive-unit-to-active-raster mapping. This is the correct bridge for a future explicit implicit-kernel-grid sampler.
- Recorded the required separation: `kernelUnitLength` defines lattice spacing in primitive units; `filterRes` defines the active intermediate raster density. The implicit grid must have its own origin, pixel-center convention, finite extent, edge classification, and resampling path.
- Proposed pipeline: active filter raster alpha → resample onto primitive-unit kernel lattice → normative Sobel on lattice (edge tables classified in lattice space) → resample lighting field back to active filter raster → existing primitive clipping/composition.
- Identified open spec questions that must not be guessed: lattice origin and pixel-center alignment for fractional filter-region origins; finite support for affine-mapped parallelogram regions; which boundary defines Sobel edge tables; interpolation choice and tolerances.
- No production code changed. This avoids hard-coding an unverified grid origin or treating the transformed direct-tap sampler as normative.
- **Status:** transform plumbing audited 100%; coordinate contract drafted 100%; unresolved grid-origin/boundary semantics 0%; production implementation 0%; runtime tests 0%; independent renderer acceptance 0%.


## 2026-12-20 — L2229 Lighting omitted-kernelUnitLength default audit

- Current `parseSVGFilterLighting` sets `kernelUnitX/kernelUnitY = 1` when `kernelUnitLength` is absent, without preserving an explicit/implicit distinction.
- SVG 1.1 §15.13 states that an omitted `kernelUnitLength` defaults to one pixel in the offscreen bitmap, i.e. a pixel-based coordinate system. §15.14 defines Lighting's implicit sampling grid and says Sobel deltas come from explicit or implicit `kernelUnitLength`.
- With explicit `filterRes`, one offscreen pixel need not equal one primitive unit. The default therefore has to be resolved using the active invocation raster mapping, not fixed in the parser.
- Under general affine transforms, a raster-aligned default lattice cannot be modeled safely as two scalar primitive-unit spacings while reusing the same transform for gradient normals.
- Next change should preserve an explicit “attribute specified” flag in parsed lighting parameters and resolve the omitted case at dispatch. Tests must cover omitted/explicit kernelUnitLength × default/explicit filterRes × identity/scale/rotation/shear, including non-zero filter-region origins.
- **Status:** source discrepancy audited; implementation 0%; runtime tests 0%; independent renderer acceptance 0%.


## 2026-12-20 — L2230 correction and parser-state implementation

- Corrected the previous L2229 interpretation: SVG 1.1 §15.13's exact “default is one pixel in the offscreen bitmap” wording is for feConvolveMatrix, not a mandatory fixed default for Lighting.
- SVG 1.1 §15.14 Lighting describes omitted dx/dy as very small deltas and says implementations may use one pixel in the intermediate offscreen bitmap. Treat this as an implementation possibility, not a universal primitive-unit value.
- Implemented parser-state preservation: svgFilterLightingParameters now carries kernelUnitXSpecified and kernelUnitYSpecified; positive explicit axis values set their corresponding flags, while omitted or non-positive axes retain implicit/default state. The legacy numeric fallback placeholders remain 1 for now and are not treated as a resolved runtime sampling distance.
- Added grouped assertions in the existing filter_test.go for omitted, positive explicit, and per-axis non-positive cases. No new test file.
- Verification: source edits committed; Go tests and CI execution remain unverified.
- Next: resolve the implicit delta against the active filter raster in the lighting invocation, with affine coordinate and budget semantics specified before implementing resampling.


## 2026-12-20 — L2231 Lighting kernelUnitLength error semantics corrected

- W3C SVG 1.1 Second Edition §15.14 explicitly says a negative or zero Lighting kernelUnitLength value is an error.
- Corrected the prior implementation and test assumption that zero/negative components should fall back to 1. Omitted attribute remains a separate implicit-sampling case; supplied non-positive x or y now returns a parse error.
- Updated the existing grouped filter_test.go coverage for both feDiffuseLighting and feSpecularLighting: zero/negative scalar, first-axis, and second-axis cases must be rejected.
- Positive explicit values still preserve per-axis specified state. Runtime resolution of omitted sampling increments remains open; no renderer behavior is claimed fixed.
- Source: https://www.w3.org/TR/SVG11/filters.html#feDiffuseLighting and #feSpecularLighting.


## 2026-12-20 — L2232 Lighting kernelUnitLength ledger reconciliation

- Rechecked the current implementation against the SVG 1.1 Second Edition Lighting definition and the authoritative specification text: zero or negative supplied `kernelUnitLength` is an error for both diffuse and specular Lighting.
- Found an older contradictory L2190 statement in `SVG_PROTOCOL_COVERAGE.md` claiming zero/negative values fall back. Added an explicit supersession note so historical progress is not mistaken for current normative behavior.
- The current parser's non-positive rejection is consistent with the SVG 1.1 Lighting rule; omission remains a distinct implicit-sampling case. This does not resolve the outstanding implicit-grid resampling algorithm.
- No production source changed in this documentation reconciliation. Runtime tests and CI remain unverified; do not count this as conformance acceptance.
- **Status:** normative contradiction reconciled 100%; parser runtime verification pending; affine implicit-grid implementation 0%; independent renderer acceptance 0%.


## 2026-12-20 — L11 Lighting implicit sampling state wired into renderers

- Implemented a shared resolver for omitted Lighting sampling intervals. It derives one active filter-raster-pixel step independently along the transformed primitive X/Y basis vectors; explicit positive intervals remain unchanged.
- Wired the resolver into both diffuse and specular rendering paths, replacing reliance on parser placeholder values when `kernelUnitLength` is omitted.
- Added focused table-driven tests to the existing `filter_test.go` for identity, nonuniform scale, rotation, shear, reflection, and explicit-value preservation. No new test file created.
- Runtime execution and CI are still pending. This change does not claim completion of the full implicit-grid resampling algorithm: the Sobel stencil remains evaluated on the destination raster, and intermediate lattice alignment/boundary semantics remain open.
- **Status:** implementation committed; test evidence pending; full SVG 1.1 §15.14 implicit-grid conformance not yet achieved.



## 2026-12-20 — L12 Lighting renderer-level parity regression

- Added a single grouped regression to `filter_test.go` that exercises both Diffuse and Specular production renderers. It compares omitted sampling intervals with equivalent explicit primitive-unit intervals under non-uniform scale, checking all RGBA channels.
- This supplements the L11 resolver-level cases and verifies the parser-state resolution is actually consumed by both renderer entry points.
- The regression is committed; CI remains queued and the test has not been executed locally. No test-pass claim is made. Full implicit-lattice resampling remains outstanding.



## 2026-12-20 — L13 filterRes-aware Lighting sampling regression

- Added a grouped test in the existing `filter_test.go` that builds a non-zero-origin filter raster space with anisotropic filterRes, composes the primitive-unit transform through `svgFilterRasterMatrix`, and verifies omitted kernel intervals use the final raster-space basis.
- The test also verifies explicit kernelUnitLength values remain unchanged under the same filterRes mapping.
- Test execution is pending. This does not yet implement a separate intermediate Sobel lattice or settle affine lattice-edge support.


## 2026-12-20 — L14 Lighting renderer parity under filterRes affine mapping

- Updated the existing grouped Diffuse/Specular renderer parity test to use anisotropic filterRes composed with a rotated/sheared primitive-unit transform.
- Equivalent explicit intervals are now resolved from the exact composed transform rather than hard-coded for a simple scale matrix.
- Test execution remains pending; the independent implicit lattice and its resampling stages are still outstanding.


## 2026-12-20 — L15 affine Lighting sampling-lattice geometry

- Added `svgFilterLightingSamplingLattice` and its constructor to represent the independent affine lattice using both forward and inverse mappings.
- Bounds are conservatively derived from all four raster corners. Geometry validation covers singular/non-finite transforms, integer bounds, and temporary pixel budget before surface allocation.
- Added tests in existing `filter_test.go` for pixel-center anchoring, round trips under rotation/shear/reflection/nonuniform scale, invalid geometry, and budget rejection.
- This is a geometry foundation only; renderer integration and all three resampling/Sobel stages remain incomplete. Tests have not yet been executed.


## 2026-12-20 — L16 affine Lighting alpha height-map resampling

- Implemented an alpha-only height-map resampling helper that maps lattice pixel centers into source raster coordinates and uses the established bilinear transparent-black sampler.
- Added tests in `filter_test.go` for affine pixel-center results, RGB-zero height-map storage, nil surfaces, empty geometry, and destination-bounds mismatch.
- This helper is not yet integrated into the renderer; lattice Sobel, lighting evaluation on the lattice, and output resampling remain outstanding. Tests have not been executed.


## 2026-12-20 — L17 Sobel normals on affine Lighting lattice

- Added `svgFilterLightingLatticeSurfaceNormal`, applying Sobel in lattice pixel coordinates and transforming its gradient with the inverse-transpose affine basis.
- Added grouped tests in `filter_test.go`: identity lattice matches the existing normal path, affine lattice produces finite unit normals, and mismatched geometry is rejected.
- Renderer integration and output resampling remain outstanding. Tests have not been executed.


## 2026-12-20 — L18 Lighting result resampling from affine lattice

- Added `resampleSVGFilterLightingResult` to map lattice-rendered premultiplied RGBA back to raster pixel centers using bilinear interpolation and transparent-black out-of-bounds sampling.
- Added grouped tests in `filter_test.go` for identity exactness, affine output resampling/premultiplied channels, and invalid geometry.
- Renderer integration remains pending, including consistent light-position and surface-coordinate mapping. Tests have not been executed.


## 2026-12-20 — L36 current-main CI and protocol acceptance checkpoint

- Current `main` HEAD: `23560c6b1b4b9d0c21907c8711acdaa616292b74`. Branch inventory returns only `main`; no branch or PR was created.
- Current push Actions run #17570 (run ID `50524368882`) is `pending`. The workflow-run job listing is empty: no hosted runner has started, no Test/Vet steps exist, and no job logs can be inspected. This is a runner-availability wait, not a passing result and not a reproduced code failure.
- The immediately preceding progress note (#17569) was associated with an earlier main head; #17570 is the run attached to the current head. Superseded/cancelled runs are not treated as failures or passes.
- Source audit of the latest Filter Lighting path confirms production Diffuse/Specular dispatch uses the affine sampling-lattice pipeline, including alpha resampling, lattice Sobel normals, device-space surface mapping, light evaluation, and output resampling. Existing grouped `filter_test.go` cases cover identity parity, all light-source kinds, affine transforms, anisotropic `filterRes`, primitive subregions, negative raster origins, transparent-black edges, degenerate/extreme transforms, and temporary-surface budget rollback.
- This source audit does not establish execution or full SVG 1.1 §15.14 conformance. The normative implicit-grid/resampling and boundary semantics still require runtime verification and independent-renderer comparison.
- **Status:** main-only constraint 100%; current CI run observed 100% / runner execution 0%; source-path audit 100%; focused/full Go test execution 0%; vet/race 0%; independent renderer comparison 0%; Lighting acceptance 0%; overall SVG protocol 100% target remains open.
- **Next:** wait for #17570 to acquire a runner; inspect Test and Vet job steps/logs immediately when available. Fix any reproduced repository defect without weakening workflow gates. Once the Go suite runs, prioritize the existing Lighting, Background Filter, Pattern, and parser regression groups; do not add duplicate source-only tests before receiving runtime feedback.


## 2026-12-20 — L37 SVG Lighting kernelUnitLength edition reconciliation

- Rechecked the current parser and consolidated tests after the previous historical L2190 note claimed non-positive values should fall back. Current `filter_lighting_parse.go` rejects zero/negative components, and `filter_test.go` contains a grouped rejection matrix for both `feDiffuseLighting` and `feSpecularLighting`.
- Verified the normative split: SVG 1.1 §15.14 treats non-positive values as errors; Filter Effects Module Level 1 §9.10 says to use the default sampling interval instead.
- Preserved SVG 1.1 baseline behavior. A future Level 1 behavior must be separately selected by an explicit profile/version contract; no mixed-edition coverage claim is allowed.
- Corrected the inaccurate L2190 gap-matrix statement and reconciled the Lighting plan's stale concurrency description with the current workflow (`cancel-in-progress: false`).
- **Status:** source audit and documentation reconciliation committed; Go tests, vet, race, and independent-renderer comparison remain unverified. No runtime pass is claimed.


## 2026-12-20 — L38 feComponentTransfer numeric-domain conformance correction

- Audited Filter Effects §9.7 against `parseComponentTransferFunction` and found implementation-only restrictions: a [-16, 16] cap on transfer coefficients/table entries and rejection of negative gamma exponents. The normative definitions specify ordinary SVG `<number>` values and do not state those restrictions.
- Removed those restrictions for component transfer. Added a dedicated table-values parser that accepts finite SVG numbers and valid comma-wsp/adjacent-sign separators while retaining a 256-entry resource bound. Other filter number-list parsers retain their existing guards.
- Updated the existing invalid fixture list and added a grouped parser regression for negative exponent, large slope, and table values above 16. No new test file created.
- Commits: `31d4ead122ae0208c89e563c20f7c7c05795f825` (implementation), `5979fb009ea84aca1cf6cb3ed6f60ebde08059f1` (tests).
- **Status:** implementation and test authoring committed; Go tests, vet/race, and independent renderer parity not yet verified. ComponentTransfer remains open for runtime and pixel-level acceptance.


## 2026-12-20 — L39 ComponentTransfer color-space regression

- Audited the existing execution path against Filter Effects §9.1/§9.7: computed `color-interpolation-filters` selects linearRGB by default; the primitive converts to linear light before transfer and converts the result back. Explicit sRGB is retained.
- Added a paired pixel-render test to existing `filter_test.go` that verifies the same mid-gray linear transfer produces distinct, correctly ordered outputs for default linearRGB versus explicit sRGB.
- Commit: `4804c1b563193299064b5c43d0e78b79feea35b0`.
- **Status:** regression authored and committed; CI has not yet executed the test. Runtime acceptance remains pending.


## 2026-12-20 — L40 ComponentTransfer color-space CI follow-up

- The color-space regression source was committed as `4804c1b563193299064b5c43d0e78b79feea35b0`.
- Associated Actions run #17589 (`50525211561`) is `cancelled`; GitHub reports no jobs for the run, so neither Go Test nor Go Vet started. This is infrastructure/run scheduling status, not a test failure and not a pass.
- Subsequent documentation-only commits are at HEAD `67464b82ada9ee73f31e581a78f127ad7cc6ae76`; no push run was returned for that docs-only head when checked.
- Keep ComponentTransfer pixel acceptance open until the regression and full package suite actually execute.


## 2026-12-20 — L41 feColorMatrix numeric-domain correction

- Found that `feColorMatrix` incorrectly inherited the generic filter-number [-16,16] restriction. SVG 1.1 defines matrix coefficients and hueRotate angles as SVG `<number>` values without that artificial cap.
- Added a dedicated finite number-list parser with SVG comma-wsp/adjacent-sign grammar and a 20-value maximum. Enforced the SVG 1.1 saturate [0,1] range separately; later Filter Effects Level 1 semantics remain a distinct profile.
- Added consolidated tests for ±100 matrix coefficients, large hueRotate angle, saturate endpoints, and out-of-range rejection in `filter_test.go`.
- Commits: `10cb325ddbec3ad2948e88b8d6c4e1033a12dd4c` (implementation), `a8ca8826e79062aa433ab74eedab99f4af2bd959` (tests).
- **Status:** source and regression tests committed; Go test/vet/race and independent-renderer comparison have not yet executed.


## 2026-12-20 — L42 feColorMatrix output clamping regression

- Source audit confirmed the existing matrix execution order is unpremultiply RGB, apply the 4x5 matrix, clamp RGBA to [0,1], and premultiply RGB by output alpha.
- Added a grouped direct-pixel regression to `filter_test.go` for negative and >1 channel results. Expected output: opaque magenta from a source pixel transformed by oversized red/blue and negative green rows.
- Commit: `87bda2a91a9afbcc858379505ca306f247cf07f5`.
- **Status:** source and test committed; runtime tests/vet/race and independent renderer comparison pending.


## 2026-12-20 — L43 feColorMatrix color-space regression

- Added `TestSVGFeColorMatrixHonorsColorInterpolationFilters` in the existing `filter_test.go`. It compares the default linearRGB matrix result with explicit sRGB using a 0.5 RGB matrix over #808080 and asserts pixel ranges and ordering.
- Test commit: `453ffe91d4983640d7bc092fd830a329d0958821`.
- **Status:** regression source committed; Go test/vet/race and cross-renderer checks pending.


## 2026-12-20 — L44 feComposite color-space regression

- Added `TestSVGFeCompositeHonorsColorInterpolationFilters` to the existing `filter_test.go`. Public Render checks `over` and `lighter` under default linearRGB and explicit sRGB, including exact expected pixel values within a two-byte rounding tolerance.
- Commits: `53526820b5f90513575b959f6d94b8cbecc50a34`; corrected the independently calculated linearRGB `over` expected pixel in `f78d18ea91e9a6f035bc7749a85173817561fb2c`.
- **Status:** regression source committed; runtime Go test/vet/race and cross-renderer checks pending.


## 2026-12-20 — L45 feComposite arithmetic component semantics

- Audited feComposite operator=arithmetic against Filter Effects §9.8: the polynomial is evaluated independently for R, G, B, and A, and each channel is clamped to [0,1]. Unlike Porter-Duff operators, arithmetic output must not be forced back into the premultiplied RGB<=alpha invariant.
- Added two grouped regressions to the existing filter_test.go: a negative-coefficient case whose valid RGB outputs exceed its independently calculated alpha, and an sRGB/linearRGB round trip preserving non-zero RGB values when alpha is zero (a possible arithmetic intermediate).
- No production change was justified by this source audit; current compositeFilterSurfaces already clamps arithmetic channels independently, and convertFilterSurfaceColorSpace has explicit zero-alpha preservation.
- Test commit: 74c43c7c5976ad44079b589b7aa9d6f881de1d3e.
- Status: normative/source audit 100%; regression authoring 100%; runtime execution 0%; full Go tests/vet/race 0%; independent renderer comparison 0%; feComposite arithmetic acceptance remains open.
- Next: execute both new regressions and the complete Filter Effects test group; if CI starts, inspect Test and Vet job logs before further source changes. Then compare arithmetic cases with a browser/reference renderer, especially negative coefficients, transparent RGB, and linearRGB/sRGB transitions.


## 2026-12-20 — L45 CI checkpoint

- The test commit 74c43c7c5976ad44079b589b7aa9d6f881de1d3e was associated with Go Actions run #17617 (ID 50526619060), which is cancelled; its job list is empty, so no Test/Vet step started and no diagnostic log exists.
- The prior run #17616 (ID 50526223498) remains pending with an empty job list. The documentation-only follow-up commits do not have a push run returned.
- This is unavailable/cancelled runner execution, not a reproduced code failure and not a passing result. The new regressions remain unexecuted; do not mark them accepted. Main remains the only branch.


## 2026-12-20 — L45 arithmetic test expectation correction

- Recomputed the arithmetic fixture against filterByte: it uses math.Round, so 127.5-80 rounds to 48 and 127.5-100 rounds to 28. Corrected the expected pixel from [47,108,118,27] to [48,108,118,28]. This is a test expectation correction, not a production-code change.
- Correction commit: cd484ff8189120775c0222deb71703b1cb76b9ca.
- CI remains pending with no jobs exposed on run #17623; this test correction itself has not yet been executed.


## 2026-12-20 — L37 CI recovery checkpoint

- Added a manual `workflow_dispatch` trigger; the 30-minute job timeout is applied in the follow-up correction to the existing Go workflow. Existing `go test ./...`, `go vet ./...`, permissions, and same-ref concurrency remain unchanged.
- Recent Actions records have pending/cancelled conclusions with empty job lists. The evidence points to unavailable runner/queue execution, not a reproduced Go failure. The latest pending run is the only useful candidate to await; repeated pushes can supersede an older pending run in the same concurrency group.
- Runtime execution, vet, race, and independent SVG renderer comparison remain unverified. No coverage acceptance percentage is increased.


## 2026-12-20 — L45 arithmetic per-channel saturation edge case

- Extended the existing grouped arithmetic regression in `filter_test.go` with a valid premultiplied source fixture whose arithmetic outputs independently exercise lower saturation, in-range values, and upper saturation across RGBA.
- Expected pixel is `[0,129,1,255]` for `k2=4, k4=-1`; no new test file was added.
- This is authored source coverage only. The current Actions run remains queued with zero jobs, so compilation and execution are still unverified.

## 2026-12-20 — feColorMatrix preserves arithmetic intermediate values

- Found that `applyColorMatrix` clamped unassociated RGB to 1 before applying the 4x5 matrix. This changes valid `feComposite operator="arithmetic"` intermediates whose independently clamped RGB channel exceeds alpha.
- Removed the premature upper clamp. The matrix now receives the unassociated channel value; its existing post-matrix [0,1] clamp remains the output clamp.
- Added `TestApplyColorMatrixDoesNotClampArithmeticInputBeforeMatrix` to the existing `filter_test.go`. The fixture uses premultiplied-storage bytes [128,0,0,64] and a red-channel -1 offset; correct output is [64,0,0,64], while premature input clamping incorrectly yields transparent red.
- **Status:** source audit and regression authored; Go execution, full test/vet/race, and independent renderer comparison remain unverified. This correction does not imply feColorMatrix or SVG protocol acceptance is complete.




## 2026-12-20 — feComponentTransfer arithmetic-intermediate input boundary

- Found the same premature upper clamp in `applyComponentTransfer`: unassociated RGB was limited to 1 before applying the transfer function. This corrupts valid `feComposite operator="arithmetic"` intermediates whose RGB channel exceeds alpha.
- Removed the input upper clamp; the existing [0,1] clamp after each transfer function remains in place, followed by re-premultiplication using the transferred alpha.
- Added `TestApplyComponentTransferPreservesArithmeticRGBAboveAlpha` to the existing `filter_test.go`. Input storage [128,0,0,64] represents unassociated red 2; a linear red function with slope 1 and intercept -1 must produce premultiplied output [64,0,0,64].
- **Status:** source correction and regression authored; runtime Go tests, vet/race, and independent renderer comparison remain unverified.


## 2026-12-20 — feComponentTransfer linearRGB extended-range precision

- Found that the previous linearRGB path converted arithmetic intermediates into an 8-bit premultiplied temporary surface. An unassociated sRGB channel above 1 can decode to a linear-light value above 1 and be clipped by that temporary before the transfer function runs.
- Reworked component transfer to decode unassociated RGB to linearRGB in float64, evaluate and clamp the transfer function, encode back to sRGB, and premultiply by the transformed alpha. This avoids intermediate 8-bit clipping.
- Added `TestApplyComponentTransferLinearRGBPreservesExtendedArithmeticInput` to the existing `filter_test.go`.
- **Status:** source and regression authored; runtime Go tests, vet/race, and independent renderer comparison remain unverified.


## 2026-12-20 — feColorMatrix linearRGB extended-range precision

- Replaced the 8-bit premultiplied linearRGB scratch path with direct float64 matrix evaluation in the selected interpolation space. This avoids clipping arithmetic-composite inputs before the 4x5 matrix runs.
- Added `TestApplyColorMatrixLinearRGBPreservesExtendedArithmeticInput` to `filter_test.go`.
- **Status:** source and regression authored; Go tests, vet/race, and independent renderer comparison remain unverified.


## 2026-12-20 — L2202 feColorMatrix linearRGB formatting / validation checkpoint

- Re-reviewed the latest float64 feColorMatrix path for extended arithmetic inputs. Its helper and the matching regression were reformatted in-place; no new test file and no intended semantic change.
- Commits: b84344703f66bbd95d6f802ebc04d842bc304e70 (filter.go) and f330b2ef8c145a783fe8e6b012832fba074573f8 (filter_test.go).
- Status: source review 100%; gofmt execution pending; focused/full Go tests, vet/race, and independent renderer comparison all 0% executed. Authored regression is not accepted until it runs.
- Actions run #17625 (50528672971) is pending with no job evidence; earlier attempts are cancelled. No CI failure log exists to repair and no passing result is claimed.
- Next: get a real test run for the current main head, then add one public-Render integration regression for arithmetic output consumed by color matrix and component transfer, keeping it in filter_test.go.


## 2026-12-20 — L2202 linearRGB expected-pixel correction

- Independently recomputed the new feColorMatrix linearRGB extended-input fixture. For unassociated sRGB red 2, linear input is approximately 4.95385; multiplying by 0.2 gives 0.99077; encoding and premultiplying by alpha 64/255 rounds to 64.
- Corrected the expected red channel from 43 to 64 in filter_test.go. Commit: 567dc2502b16ee7dcfe419db3622364ee43cc789.
- This fixes the test oracle only; the regression remains unexecuted and is not accepted. Full Go validation and independent renderer comparison remain pending.


## 2026-12-20 — Current main / CI queue checkpoint

- Latest observed main HEAD: `d5ee119d278ccb577b31688c804277b322406153` (commit message: `docs: record initial core and structure audit`). Branch inventory contains only `main`.
- Latest observed prior push run: #177xx, Actions run ID `50532265487`, created 2026-12-19 19:52:13Z, now cancelled with an empty job list. The immediately preceding push attempts are also cancelled and expose no jobs.
- The documentation checkpoint commit `53a29c273b27d22d388b4b47e05983ab13c6f4c0` is the current main HEAD; its commit-specific push-run lookup returned no run. No Test/Vet job has started and there is no failing step log to diagnose. This is runner/queue unavailability, not a reproduced source defect and not a passing result.
- The current Filter Effects work has unexecuted source/regression changes through L2204. Lighting L2230–L2231 establishes parser-side explicit/implicit kernelUnitLength state and positive-value validation; the normative L8 implicit-grid resampling pipeline is still open.
- Local Go validation was not possible in this remote GitHub-only editing session because no working repository checkout is mounted. Do not mark formatting, compilation, tests, vet, race, or renderer acceptance as complete.
- Next gate: obtain a real Go execution result for current main before further production edits; meanwhile continue specification-led clause reconciliation without inflating the coverage percentage.


### L38 — Reconcile affine Lighting lattice implementation status

- Corrected the Filter Effects plan after inspecting current production dispatch: both Diffuse and Specular use the affine kernel lattice and shared resample → Sobel → resample-back renderer. Earlier statements that the production switch was still open were stale.
- Re-audited the existing grouped `filter_test.go` inventory; it already covers affine mappings, anisotropic kernel spacing, negative raster origins, filterRes, primitive subregions, transparent-edge interpolation, failure atomicity, SpotLight cone sampling, and temporary-budget rollback. No redundant tests or files were added.
- The next blocker is evidence: omitted-kernel-unit grid semantics and affine edge/corner behavior need independent-renderer comparison, and all authored regressions need actual execution.
- Actions run #17709 (`50532375779`) for main HEAD `3018ef858e7ca5ace052fa5023f664ac033ff60e` remains pending with zero jobs. No Test/Vet result or failure log exists.
- **Status:** production lattice integration present; regression source present; formatting/compile/full Go tests/vet/race/renderer parity/acceptance unverified. No SVG coverage percentage is increased.


### L39 — Reconcile Lighting implicit-grid implementation and stale clause notes

- Re-inspected the production call chain in `filter.go`, `filter_lighting_geometry.go`, and `filter_lighting_render.go`. Both Lighting primitives resolve effective kernel spacing, construct an affine lattice using the active raster transform, resample the alpha height map, evaluate the normative lattice Sobel neighborhood, transform normals/light positions, and resample the lighting output back.
- For omitted axes, `svgFilterLightingKernelUnits` resolves one active raster-pixel step along each transformed primitive-unit basis vector using the effective transform (which includes `filterRes`). Explicit positive values remain primitive-unit distances. This is an implementation choice within the SVG 1.1 allowance for an intermediate offscreen pixel; independent renderer evidence is still required to validate pixel-center/origin and affine edge semantics.
- Corrected the stale wording in the clause ledger by adding L2232, which supersedes the old L2228/L2231 statements that production lattice resampling was absent. Historical entries remain intact for audit traceability.
- Reviewed existing `filter_test.go` coverage for implicit-vs-equivalent-explicit units under anisotropic `filterRes` and affine transforms, explicit primitive-unit preservation, affine pixel-center resampling, lattice Sobel normals, edge/corner support, negative/fractional origins, SpotLight subpixel sampling, and failure atomicity. No duplicate tests or files were added.
- Latest observed Actions run #17711 (`50532463302`) is pending with zero jobs; no Go test or vet step has started. Do not treat it as pass/fail. This session has no working Go checkout, so local tests cannot be honestly reported.
- **Status:** source path present; grouped regression source present; runtime/compile/vet/race/renderer parity/acceptance unverified. No global SVG coverage percentage change.
- **Next:** obtain a completed Go Actions run; compare Lighting fixtures in an independent SVG renderer; then resolve any observed omitted-grid origin or edge discrepancies before closing the clause slice.


### L40 — Verify SVG 1.1 implicit Lighting sampling-grid contract (2026-12-20)

- Rechecked SVG 1.1 Second Edition §15.14 against the production default resolver. The normative text says omitted `kernelUnitLength` uses very small deltas and may be implemented as one pixel in the intermediate offscreen bitmap; when the kernel grid and `filterRes` grid do not match, the input is resampled, the 3×3 filters run on the resampled image, and the result is resampled back.
- Current `svgFilterLightingKernelUnits` derives omitted X/Y intervals from the effective raster transform, so each transformed primitive-axis step has one active-raster-pixel magnitude. Explicit values remain in primitive units. This is a documented implementation choice, not proof of exact pixel-grid equivalence under every affine transform.
- Re-inspected the grouped tests: they assert identity, scale, rotation, shear, reflection, anisotropic `filterRes`, explicit-unit preservation, affine lattice round trips, pixel-center anchoring, edge/corner Sobel support, and transparent-black output interpolation. They are source-authored but still not executed.
- The SVG 1.1 recommendation to align temporary-image and kernel pixel grids where possible makes global lattice origin and affine edge behavior important independent-renderer acceptance cases. Do not infer acceptance from the current unit tests.
- **Status:** normative default behavior cross-checked; implementation present; runtime, renderer parity, and acceptance remain open. No coverage percentage change.
- **Next:** once a runner starts, execute focused Lighting tests and full suite. Compare identical filterRes/kernelUnitLength fixtures in at least one independent renderer, including translation, rotation, shear, and fractional origins; adjust origin/bounds only where observed behavior and the specification justify it.


### L41 — Tighten implicit Lighting grid normative wording (2026-12-20)

- Rechecked the actual SVG 1.1 Second Edition §15.14 text in the W3C Recommendation PDF. For omitted `kernelUnitLength`, the recommendation says `dx`/`dy` should be very small and might in some cases be implemented as one intermediate offscreen pixel; it does not prescribe a universal affine origin/phase.
- Kept the resampling rule distinct: the section describes resampling when the implicit grid established by `kernelUnitLength` does not match `filterRes`. Do not infer a unique omitted-grid phase from that rule.
- Tightened L39 and L2233 so the current one-active-raster-pixel-per-transformed-primitive-axis resolver is recorded as an implementation strategy requiring independent comparison, not as a uniquely dictated normative result.
- **Status:** source/spec wording audit corrected; no production code or coverage percentage changed. Runtime and independent-renderer acceptance remain blocked.


### L42 — Correct feComposite arithmetic coefficient conformance test (2026-12-20)

- Audited SVG 1.1 §15.12 and the current `parseCompositeCoefficient` implementation. The specification defines `k1`–`k4` as `<number>` without an absolute magnitude cap; the [0,1] clamp applies to the computed result channels.
- Removed the erroneous `k1="17"` rejection case from the invalid-primitive table and added an explicit parser regression accepting the finite coefficient 17. Kept malformed/non-finite number rejection.
- No production code change was needed: the parser already accepted the normative value. This increment corrects the test contract so future work does not add an unsupported limit.
- **Status:** source/spec and regression expectation reconciled; Go execution and independent-renderer verification pending.


### L43 — Correct feComposite arithmetic alpha invariant regression (2026-12-20)

- Found a contradictory test, `TestSVGFilterCompositeArithmeticPreservesPremultipliedAlpha`: its fixture/comment deliberately generated RGB above alpha, while its assertions incorrectly demanded RGB be clamped to alpha.
- SVG 1.1 §15.12 requires component-wise arithmetic with per-channel [0,1] clamping; it does not impose the Porter–Duff RGB≤alpha invariant on arithmetic results. Renamed and rewrote the regression to expect `{191,255,255,127}`.
- Production `compositeFilterSurfaces` already applies the per-channel clamp and deliberately avoids the Porter–Duff normalization for arithmetic; no production change made.
- **Status:** specification, implementation, and regression expectation now agree by source inspection. Runtime execution and cross-renderer verification remain pending.


### L44 — Qualify feComposite arithmetic intermediate-alpha semantics (2026-12-20)

- Followed the SVG 1.1 §15.12 arithmetic rule into the 2012 www-svg discussion on invalid premultiplied RGBA results. The Recommendation defines per-channel arithmetic and [0,1] clamping, but the discussion documents that behavior for RGB>alpha / nonzero-RGB zero-alpha intermediate samples was not clearly specified for subsequent primitives or final output.
- Kept the direct arithmetic regression from L43: the primitive result is independently clamped per channel. Tightened L2235 to separate that immediate result from later pipeline normalization.
- Audited current production policy: arithmetic surfaces retain extended channels; color-space conversion preserves RGB>alpha and zero-alpha RGB; blend/merge/component-transfer paths have dedicated regression coverage. This is a deliberate compatibility policy, not yet proven universal conformance.
- **Status:** normative scope clarified; independent browser fixtures are required for the chained arithmetic → color conversion → blend/merge/component-transfer and final-output cases. No production behavior changed in this increment.


### L45 — Separate arithmetic intermediate pixels from final device output (2026-12-20)

- Audited `compositeSVGFilterDeviceSurface`: it is a distinct boundary after all filter primitives. It skips alpha-zero samples and converts nonzero-alpha channels to unassociated color with a [0,1] cap before compositing into the ordinary device RGBA surface.
- Added `TestSVGFilterArithmeticFinalDeviceCompositeNormalizesExtendedChannels` to distinguish the two stages: an intermediate `{255,0,0,128}` becomes final premultiplied `{128,0,0,128}`; `{128,64,32,0}` contributes transparent black to the final device surface. Added a clarifying production comment; no algorithm changed.
- This is an implementation-boundary regression, not a claim that the 2012 discussion resolved the normative SVG 1.1 interoperability question. The proposed normalize-before-next-primitive behavior and actual browser outputs still need independent validation.
- **Status:** source inspection and test authored; Go test execution and cross-renderer comparison pending.


### L46 — Add the canonical five-step feComposite arithmetic chain (2026-12-20)

- Added `TestSVGCompositeArithmeticFiveStepPremultipliedIntermediateExample` in the existing consolidated `filter_test.go`, based on Stephen Chenney's 2012 www-svg example and its published intermediate values.
- The five operations create `rgba02=(0,0.2,0,0.2)`, `alpha05=(0,0,0,0.3)`, `tmp=(0,0.2,0,0.5)`, then the subtraction result `(0,0.8,0,0.5)` (RGB exceeds alpha), and finally restore opaque green `(0,1,0,1)`.
- The final step spells out `in2="SourceGraphic"` explicitly to avoid relying on implicit input defaults while preserving the canonical arithmetic sequence.
- This is a high-value regression for retaining component-wise arithmetic intermediates across later primitives. It is source-authored only; Go execution and independent browser comparison remain pending.


## 2026-12-20 — L47 current-main CI and execution gate

- Rechecked the latest observed code commit on main: `310cf97d9b8cdab7532854c862eec8ece23f8919` (feComposite arithmetic coefficient grammar regression). The only discovered branch remains `main`.
- Its push workflow is run #17717 (ID `50533020832`), completed with conclusion `cancelled`; the workflow exposes an empty job list. There is no Test/Vet step log and therefore no actionable source failure to repair. This is not a passing result.
- The earlier observed run #17707 (ID `50532265487`) is also cancelled with no jobs. Repeated queue cancellation is an infrastructure/runner execution blocker, not evidence that tests pass or fail.
- The arithmetic-intermediate work through L2204 and the five-step canonical arithmetic chain (L46) remains source-authored and unexecuted. Do not increase the SVG protocol coverage percentage or mark Filter Effects acceptance complete.
- Local Go execution remains unavailable in this GitHub-only session (no working checkout/runtime attached). Required evidence remains: gofmt check, focused Filter Effects tests, `go test ./...`, `go vet ./...`, race tests, then independent-renderer comparisons.
- **Next implementation/verification slice:** continue the consolidated arithmetic-intermediate chain through `feColorMatrix` and `feComponentTransfer`, then exercise named-result and color-space boundaries in public `Render` fixtures. Keep all related tests in `filter_test.go`; first seek a runnable CI job and inspect any actual failed step before modifying source based on a presumed error.


### L48 — Public Render arithmetic → ColorMatrix → ComponentTransfer reveal (2026-12-20)

- Added `TestSVGCompositeArithmeticColorMatrixThenComponentTransferRevealsZeroAlphaRGB` to the existing consolidated `filter_test.go`.
- The fixture creates a zero-alpha, non-zero-red intermediate with `feComposite operator="arithmetic"`, then uses the ColorMatrix alpha row to make it visible and passes the result through identity ComponentTransfer. Expected final pixel is opaque red.
- Commit: `591fa881d18a19b1aa14f5a87067876884a7b410`.
- This is authored public-Render coverage only. It has not been executed; expected pixel is a source-derived oracle pending runtime confirmation and independent-renderer comparison. No acceptance or coverage percentage is upgraded.
- Actions lookup for the new commit returned no push workflow run. Continue monitoring CI; do not treat absent workflow data as success.
- Next: obtain a runnable CI/local Go execution; if this test fails, inspect actual job output and correct the implementation or oracle based on evidence. Then compare the same SVG fixture in an independent renderer.


### L49 — CI execution-gate recheck (2026-12-20)

- Re-read active workflow `.github/workflows/go.yml`: it has push/pull_request triggers for `main`, a `workflow_dispatch` trigger, one `ubuntu-latest` test job, a 30-minute timeout, `go test ./...`, and `go vet ./...` with diagnostics artifact upload. Concurrency is configured with `cancel-in-progress: false`; no workflow configuration defect explaining the cancellations was established by this inspection.
- Latest observed run for the L48 test commit #17725 (ID `50533875581`) is cancelled with zero jobs. The subsequent docs-triggered run #17728 (ID `50533911681`) remains pending and also exposes zero jobs at recheck time.
- The workflow is active. Since no workflow-dispatch/write action is available in this session and no job has started, do not claim to have retried CI or run tests. No code modification is justified by these infrastructure-only observations.
- L48 remains authored/unexecuted. Next gate is an actual runner/job: inspect Test/Vet logs and fix any demonstrated code failure; otherwise keep acceptance pending. Do not inflate coverage counts.


### L50 — Correct arithmetic → ColorMatrix → ComponentTransfer fixture oracle (2026-12-20)

- Source-level review found that the L48 fixture used two 50%-opacity floods but expected full-intensity opaque red after alpha replacement. That expected value did not follow the current linearRGB conversion path.
- Corrected only the L48 fixture inputs to opaque red and opaque blue floods. With arithmetic coefficients k2=1 and k3=-1, the intermediate has full red RGB and zero alpha; the ColorMatrix alpha row makes it opaque, and identity ComponentTransfer preserves it. The authored expected final pixel (255,0,0,255) is now consistent with this constructed full-intensity case.
- Final corrective commit: ac4515ce05036f9b5640a81ad91f22a503118627. The immediately preceding edit commit 6a13567ff97990a9bde994547bc72428dd6cd5fc briefly changed two unrelated fixtures; the corrective commit restored those exact unrelated values. Its diff confirms the final net change is limited to the intended L48 fixture.
- No production implementation change was made. The test is still unexecuted; this is a source-level oracle correction, not a test pass or protocol acceptance.
- CI must be checked on the corrected head. Keep coverage percentage and acceptance status unchanged until focused/full tests, vet/race, and independent-renderer comparison have real evidence.


### L51 — Corrected-head CI status (2026-12-20)

- Rechecked Actions after the L50 fixture correction. Push run #17732 for commit ac4515ce05036f9b5640a81ad91f22a503118627 started and completed as cancelled; the jobs endpoint returned an empty list. The subsequent documentation push run #17733 was also cancelled. Recent push runs #17725–#17733 consistently expose cancellation without Test/Vet jobs.
- This confirms the current blocker is before job execution; no Go compiler/test/vet output is available. It is not evidence of source failure or success. Workflow config already declares main push/PR triggers and cancel-in-progress=false; no repository-side cause has been established.
- The L48/L50 public Render regression remains authored but unexecuted. No production code change and no protocol coverage/acceptance increase this turn. Continue only with source/spec audits that can be grounded; do not accumulate more unexecuted tests.


### L52 — README Filter Effects inventory reconciliation (2026-12-20)

- Audited the implemented Filter Effects primitive dispatch and structural validation against the README's supported-primitives inventory. The renderer and validation code include `feDiffuseLighting` and `feSpecularLighting`, with `feDistantLight`, `fePointLight`, and `feSpotLight` light-source children, but the README list omitted them.
- Updated README to include both lighting primitives and all three light-source element names (commit c3450d5d230795d2588d49801c2342a39c0b4ac0). This is documentation accuracy only; it does not add runtime coverage or claim conformance acceptance.
- Source-level inventory confirms this implementation area exists, but its numeric/visual behavior remains subject to executable tests and independent-renderer comparisons. SVG 1.1 coverage percentage remains unchanged.


### L53 — Filter lighting implementation/test inventory audit (2026-12-20)

- Re-audited `filter.go` dispatch and validation: both `feDiffuseLighting` and `feSpecularLighting` are recognized; supported light-source elements are `feDistantLight`, `fePointLight`, and `feSpotLight`.
- Counted 223 `Test...` declarations in the existing `filter_test.go` whose names identify lighting, diffuse/specular lighting, or the three light-source families. The grouped file already exercises parsing/defaults, source alpha as height, color interpolation, affine transforms, surface normals, kernel units, primitive/filter regions, clipping/masks, spotlight cones, extreme finite coordinates, and public filter-pipeline paths. No new test files were added.
- These are authored test declarations, not executed results. The latest Actions push run #17739 (ID 50534476818, head 876593e532fb3d55cd14e1435408e67d970d6b3d) remains `pending` with zero jobs at recheck; there are no Test/Vet logs. Therefore this audit improves inventory visibility only; it does not establish lighting conformance, independent-renderer parity, or a coverage percentage.
- **Next:** once a runner job exists, run the focused lighting tests first, then the complete suite and vet. Prioritize observed divergences against a browser/reference renderer rather than adding more unexecuted cases.


### L54 — SVG text boundary audit and implementation gate (2026-12-20)

- Reconciled README, `engine.go`, `svg2image.go`, `font.go`, the x/image font adapter, and `docs/TEXT_LAYOUT_PLAN.md`. The renderer explicitly rejects ordinary SVG `<text>`; the font provider/glyph contracts and font adapter are infrastructure used by the bounded `foreignObject` path, not evidence of SVG `<text>` rendering. `<tspan>`, `<tref>`, and `<textPath>` therefore remain unavailable as SVG text features.
- The generic SVG parser does not retain ordinary SVG character data as an ordered mixed sequence around child elements. It records only a text-presence flag for generic nodes; `xml:space` declarations are preserved by expanded XML name, but effective inherited `default`/`preserve` whitespace is not computed. The existing `xml_test.go` baseline pins this limitation and is explicitly intended to change with the future model.
- The next parser increment is already specified in `TEXT_LAYOUT_PLAN.md`: ordered text segments/child references, source character offsets, CDATA/comment behavior, and inherited `xml:space` processing. Keep the implementation fail-closed until the Pattern acceptance entry gate is satisfied.
- Pattern Phase 1 remains open: the acceptance matrix still records Go test/vet execution and independent-renderer comparison as missing. Therefore this turn makes no SVG text production-code change and does not claim text support or acceptance.
- **Evidence level:** source/document audit only. No Go test, vet, race, or renderer comparison executed. SVG 1.1 coverage percentage unchanged.


### L55 — Current main HEAD and CI runner gate (2026-12-20)

- Branch inventory contains only `main`; current HEAD is `33870b08349ec1f5bb53b086302a512972ff95b6`.
- Latest push Actions run #17744 (ID `50534725090`) targets this exact commit and remains pending; the Jobs endpoint currently returns no jobs. Combined commit status is pending with zero status checks.
- Recent runs #17735–#17743 repeatedly cancelled before exposing any jobs. No Test/Vet step or failure log exists; this is an execution/runner allocation blocker, not evidence of a code defect or successful validation.
- Workflow audit: `.github/workflows/go.yml` still runs `go test ./...` and `go vet ./...`, has `workflow_dispatch`, and sets `cancel-in-progress: false`. No repository-side cause for the empty/cancelled jobs was established. This session has no workflow-dispatch action; no retry is claimed.
- **Status:** local Go execution unavailable; latest CI pending with no job; all authored regressions remain unexecuted unless explicitly recorded otherwise. No protocol coverage percentage or acceptance upgrade.
- **Next:** monitor the exact-head run for job allocation; inspect and repair actual Test/Vet failures as soon as logs exist. Until execution is available, prioritize source/spec reconciliation and do not add more unexecuted tests.


### L56 — Pattern Phase 1 evidence and stale CI reference reconciliation (2026-12-20)

- Re-read `docs/PATTERN_ACCEPTANCE.md` and `docs/PATTERN_SLICE_CLIPPING.md`. The Pattern regression inventory is extensive, but its own acceptance matrix still correctly leaves Go execution, vet, specification review, resource/race validation, and independent-renderer comparison open.
- Corrected the current acceptance checkpoint to the actual main HEAD `bfd84f5e37e46c32ae32bfb0953647b638c98a8b` and exact-head Actions run #17747 (ID `50537426829`), which is pending with zero jobs. Earlier run #17234 references are historical, not the current CI gate.
- Clarified that runner allocation is not waived: cancelled/pending runs with no jobs provide neither passing evidence nor a source failure log. The workflow remains enabled with Test and Vet steps.
- Reviewed the Pattern implementation entry points and existing grouped `pattern_test.go`; no new test file or speculative production change was added. Keep Pattern Phase 1 open and do not start SVG Text production work before its entry gate is met.
- **Status:** documentation/evidence reconciliation complete; no Go tests, vet, race, or independent renderer was executed in this session. No protocol coverage percentage or acceptance status is increased.
- **Next:** monitor for a real CI job. Once available, inspect exact Test/Vet logs, repair only reproduced defects, then run the Pattern fixture corpus against a named/versioned independent renderer and record pixel tolerances.


### L57 — Main-head source audit and execution gate recheck (2026-12-20)

- Rechecked branch inventory and exact-head Actions state: `main` is the only branch; HEAD remains `8b4b9b734c5bee85670469930175dbd9d791a612`; push run #17750 (ID `50537560197`) is pending with zero jobs. Runs #17747–#17749 were cancelled without Test/Vet jobs.
- Re-read the roadmap, SVG 1.1 clause ledger, README, Pattern implementation, Filter Effects implementation, and Text Layout plan. The source inventory and regression declarations do not provide executable conformance evidence. Pattern acceptance is open; SVG Text remains intentionally fail-closed pending that gate.
- The roadmap and clause ledger contain older historical CI checkpoints; the incremental progress summary is now corrected to the current exact-head run. Historical checkpoints are not current status.
- No manual dispatch, local Go execution, test/vet/race run, or independent renderer comparison was possible in this session. No source-level failure log exists, so no speculative production patch was made.
- **Status:** source/document audit only; implementation and authored-test counts unchanged; executed tests and accepted SVG 1.1 clauses unchanged. Keep the 100% coverage goal unclaimed until the normative denominator and all execution/comparison evidence are established.
- **Next:** obtain an actual Actions job or a working Go checkout, execute focused Pattern and Filter Effects groups, then full tests/vet/race and renderer comparisons. Fix only defects reproduced by those results.


### L58 — Acceptance-document current-head reconciliation (2026-12-20)

- Replaced stale #17234-as-current wording in the Pattern acceptance gates; retained it only as historical CI context.
- Added the exact current-main checkpoint: HEAD `a3743f703d9c7d4b65b561d65f1e12181d17df0d`, run #17751 / ID `50537653952`, pending with zero jobs and zero completed checks.
- Confirmed workflow Test/Vet commands and `cancel-in-progress: false`. No workflow dispatch action is exposed in this session, and no Test/Vet log exists to support a source fix.
- Pattern acceptance remains open; no runtime validation, independent-renderer comparison, or protocol coverage percentage is claimed.


### L59 — Exact-main CI and acceptance-ledger reconciliation (2026-12-20)

- Rechecked repository head and branches: only `main` exists; HEAD is `ed6a0f41c14432087e4da5956e3be0940cefb5be`.
- Exact-head push run #17754 (ID `50537760327`) is pending with zero jobs; commit status is pending with zero checks. Runs #17747–#17753 completed as cancelled without exposed jobs.
- Reconciled the SVG 1.1 clause ledger through L2243 and refreshed the roadmap/Pattern acceptance checkpoint. Older run IDs are explicitly historical and must not be presented as current validation.
- Reconfirmed workflow commands `go test ./...` and `go vet ./...`, and `cancel-in-progress: false`. Workflow declares manual dispatch, but no dispatch operation is exposed by the available GitHub tools. No dispatch/retry or local Go execution occurred.
- No source-level failure log exists; no speculative production patch or additional unexecuted test assertions were added. Pattern Phase 1 remains open; SVG Text remains gated; no protocol coverage percentage or acceptance state changes.
- **Next:** obtain a real runner job or working Go checkout; prioritize executing existing Pattern/Filter Effects groups and full Test/Vet before expanding regression inventory.


### L60 — XML Base / IRI reference audit and current-head reconciliation (2026-12-20)

- Rechecked `main`: HEAD `abea51bb9450ec932dacf9c5122e06744b08e1c8`; the branch inventory contains only `main`.
- Exact-head Actions #17758 (ID `50537993273`) is still pending with zero jobs and zero commit checks. Runs #17747–#17757 were cancelled without exposed jobs. Workflow Test/Vet steps remain configured; no execution logs exist.
- Audited `xml:base` preservation and reference consumers. XML Base is retained per node but not resolved into effective inherited base URIs. Local fragment references use the document ID map; external/relative paint IRIs remain unresolved and can use SVG 2 fallback paint. No document-base-aware resolver or external SVG document loader was found in the audited paths.
- This establishes an explicit URI/base-resolution capability gap; it does not automatically make all external-resource loading part of the SVG 1.1 static-rendering target. Keep no-network-by-default behavior and define explicit resource-loader/security/budget policy before external loading.
- No production code or tests changed in this checkpoint. Go tests, vet, race, and independent renderer comparison remain unexecuted. Pattern Phase 1 remains OPEN; Filter Effects acceptance pending; SVG Text remains gated; global protocol coverage remains unmeasured.
- **Next:** specify the base-URI/IRI contract and scope; continue monitoring for an actual Actions job. Avoid adding more unexecuted tests while CI has no jobs.


### URI-1 design and implementation gate (2026-12-20)

- docs/ENGINE_DESIGN.md now defines URI-1 as resolution-only: optional absolute Options.BaseURI, inherited effective xml:base, shared URI-reference classification, exactly-once fragment decoding, and no network/filesystem I/O.
- External loading remains out of scope until separately approved and protected by an explicit loader/security/budget contract. Do not classify all external references as an automatic SVG 1.1 static-rendering requirement.
- No production API or resolver has been added yet. Existing local-reference consumers remain unchanged. Tests/vet/race and renderer comparison are unexecuted; acceptance and coverage values are unchanged.
- Next implementation step: add focused tests in existing xml_test.go and reference_test.go, then implement URI-1. Preserve legacy standalone fragment behavior when BaseURI is empty.


### L61 — Exact-main Actions run #17761 recheck (2026-12-20)

- HEAD `0c1abbdb123cc1e6bd5347836ca21efa44ebc488`; only branch is `main`.
- Push run #17761 / ID `50539229919` is pending; jobs endpoint returned zero jobs. Test/Vet has not started; there are no logs to diagnose.
- No workflow dispatch operation or local Go execution is available in this pass. Do not report CI as passing and do not invent a source fix.
- URI-1 implementation remains queued behind executable validation capacity. No new unexecuted tests were added. Resume the existing-file implementation plan when a runner/job or working Go environment is available.


### L62 — URI-2 Pattern dependency completion and exact-main CI checkpoint (2026-12-20)

- **Branch inventory:** `main` only. **Exact HEAD:** `8516e054df2990a88c28dd9afa831560fc0829b8`.
- **Latest implementation slice:** nested Pattern paint dependency discovery now uses the paint-aware CSS URL classifier, so `url(#inner) blue` dependencies are retained while preserving same-document/XML Base identity rules. A grouped render regression is in the existing `pattern_test.go`; no new test file was created.
- **URI-2 status:** migrated consumers include `use`, Gradient/Pattern/Filter href inheritance and discovery, CSS paint servers, Marker, Mask, ClipPath, and `feImage` paths covered by the preceding checkpoints. The nested Pattern fallback discovery gap is now addressed. **Remaining audit:** Gradient shadow-tree dependency discovery for CSS custom properties inherited from a `use` host, plus a final repository-wide scan for any resource consumer bypassing the shared node-aware resolver. External resource loading remains deliberately disabled.
- **Execution gate:** exact-head Go Actions run #17819 (ID `50541681687`) is `pending`; its Jobs endpoint is empty. Combined commit status is `pending` with zero checks. Earlier runs #17815–#17818 were cancelled before exposing jobs. There are no Test/Vet logs and therefore no demonstrated CI code failure to patch.
- **Workflow audit:** `.github/workflows/go.yml` still runs `go test ./...` and `go vet ./...`; `cancel-in-progress: false`. Do not weaken CI, infer a pass from an empty job list, or claim a source failure without logs.
- **Plan status:** URI-1/URI-2 design and source integration are progressing; latest Pattern dependency fix is committed. Runtime tests, vet, race, and independent browser/reference-renderer comparison remain unverified for this exact code line. No SVG protocol coverage percentage or acceptance status is increased.
- **Next actions:** (1) complete the Gradient shadow-tree/`use` custom-property dependency audit; (2) wait for an exact-head runner and inspect Test/Vet logs; (3) fix only reproduced failures; (4) execute grouped Pattern and URI/reference tests, then full tests/vet/race; (5) record independent-renderer results and only then update clause acceptance/coverage. Keep related tests in existing module test files.


### L63 — Use-host CSS variable Gradient dependency fix (2026-12-20)

- **Main HEAD:** `819f0f01c817c868214c12cf22700371ae98555c`; development remains directly on `main`.
- **Source defect found:** `gradientTemplateFallbackNodes` scanned raw `fill`/`stroke` values. When a referenced `<use>` subtree used `fill="var(--instance-paint)"` and the custom property was declared on the `<use>` host, dependency discovery skipped the external Gradient even though the render-time cascade could resolve that variable.
- **Fix committed:** dependency discovery now resolves CSS custom properties using the active inherited instance scopes before validating and classifying the CSS paint URL. The `<use>` caller supplies `useContext.customPropertyFallback`; nested SVG callers supply their inherited fallback scopes. URI/document identity classification remains node-aware and external resource loading remains disabled.
- **Regression committed:** added `TestGradientUseHostCustomPropertyDiscoversExternalPaintServer` to the existing `gradient_test.go`. It renders two instances of one referenced subtree, with each Use host supplying a distinct paint URL/stop color; both must render their own host-specific color. No test file was added.
- **Commits:** `0ee139c` (resolver), `5cf052d` (scope propagation), `819f0f0` (grouped regression).
- **CI:** exact-head run #17824 (ID `50541862582`) is queued; Jobs endpoint currently returns no jobs. Previous intermediate runs #17822–#17823 were cancelled/superseded before exposing test logs. This is not a test pass or a failure diagnosis.
- **Acceptance/progress:** source fix and regression authoring complete; formatting/compiler/focused test/full test/vet/race/reference-renderer execution remain unverified. No SVG protocol coverage percentage or conformance acceptance is increased until evidence exists.
- **Next:** inspect exact-head CI when a job is assigned; fix any reproduced Test/Vet issue. Then execute grouped Gradient/Use/URI regressions and the full suite. Continue the final resource-consumer audit without creating separate test files for related cases.

### L64 — URI-1 source integration and exact-main CI reconciliation (2026-12-20)

- Source audit corrected the earlier design-only status: Options.BaseURI / ErrInvalidBaseURI are implemented in svg2image.go; uri.go computes effective XML Base, classifies references against the current document identity, decodes fragments once, and performs no I/O. Grouped tests are present in existing xml_test.go and reference_test.go.
- Consumer audit confirmed node-aware local-reference helpers in engine.go, gradient.go, pattern.go, filter.go, and marker.go. Recent fixes also cover Gradient dependencies discovered through use-host custom properties and nested Pattern paint fallback dependencies.
- Progress: URI-1 source integration/source review 100%; formatting/compiler/focused tests/full tests/vet/race 0% verified; independent browser/WPT comparison 0%; clause acceptance 0%. These are evidence gates, not feature-count estimates.
- Latest inspected source HEAD: f7b312b152d2af46d1fcfd9d215c1796f4987092. Exact-head push run #17827 / ID 50541911973 is pending with zero jobs and zero reported checks. No Test/Vet step has started; no failure log exists.
- Next: complete the remaining repository-wide consumer bypass audit, then execute existing grouped tests and full validation when a runner is allocated. Do not add duplicate test files or count unexecuted regressions as passing. External resource loading remains disabled and out of URI-1 scope.


### L65 — URI resource-consumer bypass audit and exact-main CI checkpoint (2026-12-20)

- **Branch / HEAD:** only `main`; inspected source HEAD `93fe696a7c7b9591fc22de381049bf87093d6b74`. No development branch was created.
- **Repository-wide consumer scan:** reviewed URI-related paths in `engine.go`, `gradient.go`, `pattern.go`, `filter.go`, `marker.go`, and `image_element.go`. Local fragment lookups in Use, Gradient, Pattern, Filter inheritance, ClipPath, Mask, Marker, and `feImage` route through `svgNodeLocalFragmentReference`; CSS URL consumers route through the shared CSS URL helpers. Gradient and Pattern dependency discovery use the paint-aware classifier where SVG 2 fallback paint is supported. `image`/embedded SVG handling has a separate data-URI decode path; it is not treated as permission to fetch arbitrary external URLs. No new bypass was established by this scan; continue auditing any newly added consumers against the shared helpers.
- **Scope boundary:** `Options.BaseURI` and inherited `xml:base` support remain resolution-only. External resource loading/network I/O is intentionally disabled; SVG 1.1 static coverage must not be conflated with SVG 2 external-resource behavior.
- **Plan progress:** URI-1 source integration = implemented/source-reviewed; URI consumer migration = broad audit complete for the inspected modules; formatting/compiler/focused tests/full tests/vet/race/resource-budget validation = unverified; independent browser/WPT comparison = unverified; normative clause acceptance = unchanged. No 100% protocol coverage percentage is claimed.
- **CI:** exact-head Go Actions run #17831 (ID `50544524639`) targets this HEAD and is `pending`; its Jobs endpoint returns zero jobs. Combined commit status is `pending` with zero checks. The active `.github/workflows/go.yml` still runs `go test ./...` and `go vet ./...`; `cancel-in-progress: false`. No Test/Vet step or failure log exists, so there is no demonstrated code error to patch and no pass to report.
- **Next plan:** (1) once a runner is allocated, inspect exact Test/Vet logs and fix only reproduced failures; (2) execute focused URI/XML/Reference/Gradient/Pattern/Filter groups, then `go test ./...`, `go vet ./...`, race/resource-budget checks; (3) compare named URI and resource fixtures with an independent browser/WPT oracle; (4) resume SVG 1.1 clause ledger by normative section, retaining explicit unsupported/profile-specific items; (5) update clause status and coverage only from executed evidence. Keep tests in existing module files.



### L66 — URI identity normalization audit and exact-main CI checkpoint (2026-12-20)

- **Branch / HEAD:** development remains directly on `main`; inspected HEAD `7a84f6975f226a855605d7e2a40eda178a659625`. Branch inventory contains only `main`; no open pull requests.
- **Current URI implementation:** `Options.BaseURI`, `ErrInvalidBaseURI`, inherited effective `xml:base`, fragment decoding, and shared node-aware local-reference/CSS URL helpers are present. The inspected consumers include Use, Gradient, Pattern, Filter inheritance/discovery, Marker, ClipPath, Mask, and `feImage`; external resource loading remains disabled. The existing grouped URI tests in `reference_test.go` cover same-document/external identity, percent-decoding exactly once, malformed fragments, and unknown document identity under `xml:base`.
- **New audit item (not yet a confirmed defect):** expand same-document identity tests to equivalent URI spellings and normalization boundaries (dot segments, scheme/host case, escaped unreserved path characters, query preservation, and explicit ports). Confirm RFC 3986-equivalent document references do not miss the local ID map, while genuinely different resources remain external. Keep these cases in `reference_test.go`; do not create a new test file. Only change resolver behavior after the tests and normative comparison establish the required equivalence.
- **Protocol priority remains:** complete Filter Effects / Filter Background Inputs acceptance with executed evidence; then continue the clause-by-clause SVG 1.1 static profile audit. Keep SVG 2-only additions separately classified. Do not publish a percentage until the normative denominator is complete and evidence states are reconciled.
- **Exact-head CI:** Go Actions run #17834 (ID `50544729800`) targets this HEAD and is `pending`; its Jobs endpoint returns `total_count=0`. The prior run #17833 was cancelled before jobs were exposed. The workflow still contains `go test ./...` and `go vet ./...`, but neither step has started and there are no logs. This is runner/job allocation blockage, not a demonstrated code failure and not a passing validation result.
- **Validation status:** no local checkout or Go execution was available in this pass (network clone could not resolve GitHub). Formatting/compiler, focused tests, full tests, vet, race/resource-budget checks, and independent browser/WPT comparison remain unverified. No source code behavior was changed and no test was claimed as executed.
- **Next actions:** (1) inspect exact-head Actions jobs/logs as soon as a runner appears and fix only reproduced failures; (2) add the grouped URI identity normalization matrix and run focused URI/reference tests; (3) run `go test ./...`, `go vet ./...`, race/resource-budget checks; (4) complete Filter Effects normative primitive/attribute/region matrix and compare fixtures with an independent renderer; (5) continue the remaining SVG 1.1 clause ledger and update acceptance only from executed evidence.


### L67 — URI audit handoff and exact-main CI queue checkpoint (2026-12-20)

- **Branch / HEAD:** repository default branch is `main`; branch search returns only `main`. Current HEAD: `a01b832224c31c824b7bb259d8500794469b93ba` (`docs: record SVG protocol and URI audit checkpoint`). No source files changed in this checkpoint.
- **Plan reconciliation:** the prior table's CI status was stale (it still named run #17754 / HEAD `ed6a0f4`). It now points to exact-head push run #17835 / ID `50547293830`. The Actions run has one `test` job in `queued` state; Test and Vet have not started and no failure logs exist. This is neither a pass nor a source failure.
- **Current source scope:** URI-1 BaseURI/XML Base resolution and URI-2 shared local-reference routing are source-integrated in `svg2image.go`, `uri.go`, and the audited resource consumers. External resource fetching remains disabled. Existing URI regressions are grouped in `reference_test.go` and `xml_test.go`.
- **Next implementation slice:** after exact-head CI runs, add the URI document-identity normalization matrix to the existing `reference_test.go`: RFC 3986 dot-segment resolution, scheme/host case normalization, percent-encoded unreserved path characters, query preservation, and explicit-port distinction. Change `uri.go` only where a failing normative case demonstrates the resolver's current comparison is wrong. Keep external resources classified as external and preserve no-I/O behavior.
- **Validation gates:** focused URI/reference/XML/Gradient/Pattern/Filter tests; `gofmt`; `go test ./...`; `go vet ./...`; race/resource-budget checks; independent browser/WPT or named renderer comparisons. All remain unverified for this exact HEAD until job logs or a working Go environment provide evidence.
- **Protocol status:** Pattern acceptance and Filter Effects acceptance remain open; SVG Text remains a separate planned workstream; SVG 1.1 clause acceptance and global protocol percentage are unchanged. No test is counted as passing merely because its source exists.


### L68 — RFC 3986 URI document-identity normalization (2026-12-20)

- **Branch / HEAD:** direct development on the only branch, `main`. Source/test HEAD after this increment: `da9fd837d2994f057d363ff14c95564acf60663b`.
- **Implementation:** `uri.go` now compares fragment-free resource identities using normalized scheme/host case and percent-encoding normalization. Unreserved escaped octets are decoded; remaining escapes are canonicalized to uppercase hex. Query strings and explicit port values remain identity-significant. URI resolution still performs no I/O and does not enable external resource loading.
- **Grouped regressions:** extended the existing `reference_test.go` with one table-driven matrix covering scheme/host case, relative dot-segment resolution, escaped unreserved path octets, query distinction, equivalent query escape spelling, and a different explicit port. No new test file was created.
- **Progress separation:** implementation source = authored; regression source = authored; gofmt/compiler/runtime tests = unverified; independent browser/WPT comparison = unverified; normative acceptance = pending. No SVG protocol coverage percentage is increased.
- **CI:** exact-head push run #17839 (ID `50549328661`) is `pending`; Jobs endpoint returned zero jobs. Run #17838 for the preceding source commit was cancelled before exposing a job; older #17835 remains queued. No Test/Vet log exists, so there is no concrete CI failure to patch and no pass to report.
- **Next:** execute the URI/reference table and existing URI/XML/Gradient/Pattern/Filter groups; inspect Test and Vet logs; correct only reproduced failures. Add a reserved-escape boundary case if the first execution indicates a gap. Then run full tests, vet, race/resource-budget checks, and compare URI/resource fixtures with a named independent renderer. Keep related cases in `reference_test.go`.


### L1724 — URI reserved-escape and empty-query boundaries (2026-12-20)

- **Branch / HEAD:** direct on the only branch, `main`; source HEAD `b5f4d17ae6ee60a7de7468d836351a11425a69f9`.
- **Grouped tests:** extended the existing `reference_test.go` matrix with reserved escape hex-case equivalence (`%2f` vs `%2F`), a non-equivalence check proving escaped slash is not a path separator, and an empty-query-marker distinction. No new test file.
- **Independent local micro-check:** Go 1.23.2 ran a standalone reproduction of the URI identity helper against these four URI cases (including the earlier unreserved path case); all expected equivalence/non-equivalence outcomes matched. This does not compile or execute the repository package and is not a substitute for its tests.
- **CI:** exact-head run #17842 (ID `50549559203`) is pending and exposes zero jobs. Prior exact-head runs #17841 and #17839 were cancelled before jobs appeared. Workflow configuration is intact: `go test ./...`, `go vet ./...`, Vet runs with `if: always()`, and diagnostics are uploaded. There are no Test/Vet logs and no reproduced repository error to patch.
- **Validation:** repository gofmt, compilation, focused tests, full suite, vet, race/resource checks, and independent browser/WPT comparison remain unverified. No SVG clause acceptance or global coverage percentage changes.
- **Next:** inspect Filter Effects acceptance matrix and current primitive dispatch for remaining concrete gaps; continue clause-driven implementation in existing module/test files. Recheck exact-head Actions before declaring any test result.


### L1725 — feColorMatrix values attribute presence semantics (2026-12-20)

- **Normative basis:** SVG 1.1 Second Edition §15.10 gives type-specific defaults when `values` is omitted. Explicitly present but empty is not the same as omitted.
- **Implementation:** `filter.go` now passes the `values` map-presence bit into `parseColorMatrixValuesWithPresence` from both preflight validation and execution. The omitted defaults remain identity matrix / saturation 1 / hue rotation 0; explicit empty lists fail validation.
- **Grouped tests:** existing `filter_test.go` adds helper-level omitted-vs-empty cases and public-Render coverage for omitted type/default values and explicit empty values on matrix, saturate, hueRotate, and luminanceToAlpha. No new test file.
- **Matrix reconciliation:** `docs/FILTER_EFFECTS_GAP_MATRIX.md` now records existing feColorMatrix authored coverage: number-list grammar, malformed separators/counts, numeric domains, four operation types, defaults, color space, alpha, and primitive subregion. Status is Authored; unverified.
- **Validation:** code and test source are committed; repository gofmt, compilation, focused/full tests, vet, race/resource checks, and independent renderer comparison are unverified. No acceptance or global SVG percentage changes.
- **CI:** exact-head run #17848 (ID `50549754851`) is queued with zero jobs exposed; #17847 is pending. No Test/Vet logs exist.


### L1726 — feComponentTransfer empty-table test contract (2026-12-20)

- **Normative basis:** SVG 1.1 Second Edition §15.11: empty `tableValues` for `type="table"` is identity; `discrete` requires at least one value to define its step intervals.
- **Finding:** the parser already rejected empty discrete lists, but three existing test groups contradicted it by expecting empty discrete to be identity (helper omitted values, whitespace-only values, and public-Render identity comparison). Another test group already expected empty discrete rejection.
- **Correction:** changed only existing `filter_test.go` cases: empty/whitespace-only identity assertions now cover `table` only; public-Render empty-table identity no longer constructs an invalid empty-discrete primitive. Kept implementation unchanged. No new test file.
- **Commit:** `7b6687a453ac51f393fbea95b4d954cca8e85ddf`.
- **CI:** exact-head run #17853 (ID `50549983343`) pending; job result not available at documentation update. Do not claim tests pass until Test and Vet logs exist.
- **Remaining:** execute focused/full suite, gofmt, vet, race/resource checks; finish short/single-entry table, channel/color-space/alpha/region matrix and independent renderer comparison. No global SVG coverage percentage or acceptance status changes.


### L1727 — feMorphology zero-radius SVG 1.1 correction (2026-12-20)

- **Normative basis:** SVG 1.1 Second Edition §15.20 states that a zero radius disables the primitive and yields transparent black; omitted radius behaves as zero.
- **Confirmed mismatch:** public rendering previously copied the input when both radii were zero and performed a one-axis morphology when only one radius was zero. Neither matches the SVG 1.1 rule.
- **Production correction:** `filter.go` now clears the primitive output whenever either raster-space radius is zero; the two-axis morphology algorithm runs only when both radii are positive.
- **Grouped regressions:** `filter_test.go` now checks explicit `0`, `1 0`, `0 1`, and omitted radius via public Render. Existing SourceAlpha, color-interpolation, and transparent-gap render tests were moved to positive two-axis radii so they continue testing the intended behavior. No new test file.
- **Commits:** source `94e1db53f08e29350a4a738e8bbfe57fb15d9438`; test corrections `bf47d20fbee4e2f6d0d5435bf0134031b60a5353`; fixture syntax correction `b78037e398810abf442f1fefa944f0a36f830f9d`.
- **CI:** exact-head run #17860 (ID `50550340228`) pending with no jobs exposed. Tests, gofmt, compiler, vet, race/resource and renderer comparison remain unverified.
- **Remaining:** rotated/sheared primitive-coordinate morphology kernels are explicitly unsupported; audit infinite constant/tile inputs and non-origin primitive-region interactions. Keep overall Filter Effects and SVG 1.1 acceptance open.

### L1970 — feMorphology non-origin raster-bounds regression (2026-12-20)

- Added `TestMorphologyRGBAWithNonOriginBoundsMatchesTranslatedImage` to the existing `filter_test.go`; no new test file. It compares all output pixels for equivalent origin and translated image bounds after `feMorphology`'s separable passes.
- Commit: `41f107c6654517216ac7948599e87e847abe825e`.
- Scope: regression coverage for non-origin intermediate-raster indexing only; morphology remains unaccepted.
- Validation: authored, not executed. Exact-head Actions Test/Vet results and independent renderer comparison are still required.
- Next: specify and implement correct general-affine morphology kernel sampling/dependency bounds; retain explicit unsupported behavior rather than silently approximating rotated/sheared kernels. Then audit infinite input and primitive-region clipping.

### L1970 follow-up — erosion and dilation offset-bounds coverage (2026-12-20)

- Expanded `TestMorphologyRGBAWithNonOriginBoundsMatchesTranslatedImage` in the existing `filter_test.go` to exercise both `erode` and `dilate` with equivalent origin and translated non-origin bounds.
- The fixture now has a nonzero neighborhood and a distinct center pixel, so erosion remains observable rather than collapsing the entire sparse fixture to transparent output. Every output pixel is compared under the coordinate translation.
- Commits: `3c2bf1bb29ff554431c4371af055f7b8485b43d2`, `b83c3abf342bebaaf6e8259a46f385569b95764c`; ledger updated in `6d52ad34075956b43bf29859f40d8c2e0f2788c8`.
- Validation remains pending: GitHub Actions runs associated with intermediate commits were cancelled by workflow concurrency/superseding activity; the latest run is queued. No successful Go test/Vet result is available yet.
- Status remains Authored; unverified. This is not SVG 1.1 morphology acceptance and does not close transformed-kernel, infinite-input, or primitive-region gaps.

### L1970 follow-up — transformed morphology rejection tests (2026-12-20)

- Added two cases to the existing transform-mapping table in `filter_test.go`: isotropic rotated morphology and anisotropic rotated morphology must both fail closed with `ErrUnsupportedTransform`.
- Kept the neighboring isotropic rotated Gaussian-blur acceptance case, documenting the deliberate semantic difference; morphology uses a rectangular structuring element and must not inherit the blur shortcut.
- Commit: `8aeed3ccc5d65cbfee8b1a732ae9017c653ac56a`.
- No new test file and no production code change. Validation: authored, unverified; waiting on Actions.
- Remaining morphology work: define and implement exact transformed rectangular-kernel sampling and dependency bounds, then validate infinite input and primitive-subregion clipping.

### L1970 follow-up — morphology deque oracle test (2026-12-20)

- Added a table-driven reference-oracle test in existing `filter_test.go`: both erosion/dilation, line lengths 1–19, radius 0 through `length+2`, repeated/non-monotonic sample values.
- It checks the deque's clipped dilation windows and transparent-outside erosion rule, including the large-radius fast path, against a simple direct scan.
- Commit: `1aefc6b84a00b1b1eefcc5894b8b73d7df45941e`. No new test file or production change.
- Validation remains authored/unverified; exact-head Actions Test/Vet still required.

### L1970 follow-up — full RGBA rectangular morphology oracle (2026-12-20)

- Added a direct 2D rectangular-window oracle test in existing `filter_test.go`, separate from the deque-specific oracle. It checks the whole horizontal-plus-vertical RGBA pass.
- Includes non-zero-origin images, small and degenerate dimensions, independent X/Y radii, both operators, premultiplied channel samples, and transparent out-of-bounds neighborhoods.
- Commit: `449b581de95f1491c8fc2fce16bee8f9fbbf379e`. No production code changed and no new test file created.
- Validation state: authored/unverified; exact-head Actions result required.

### CI failure investigation and compile repair (2026-12-20)

- Retrieved the job log for failed run `50552185971`; both Test and Vet failed at Go parsing, not in morphology assertions.
- Fixed two malformed CSS quote predicates in `engine.go` and a missing line break between a loop close and assertion in `background_test.go`.
- Commits: `5fe9835`, `ce7dc1c`, `968e0f8`.
- Exact-head CI pending; test success is not yet claimed.

### Repository-wide syntax recovery follow-up (2026-12-20)

- CI logs exposed additional parser blockers in `filter.go`, `engine.go`, and `clip_test.go`; repaired CSS escape rune literals, a duplicated filter switch fragment, malformed subpath rasterizer statement boundaries, `floatBounds.height`, `preserveAspectRatio` alignment statements, and nested clip fixture braces.
- Commits include `dd549a6`, `f361a05`, `3a3ea9a`.
- Current exact-head run `50552983110` is queued/pending. No Go Test/Vet pass is claimed. Morphology coverage remains authored but not yet validated by CI.

- Follow-up source review found one additional unmatched closing brace left after restoring `floatBounds.height()`; removed it in `6bb0247`. The new exact-head CI run `50553151460` is queued, so this is not yet validated by Go Test/Vet.

- Additional source audit found `trimCSSWhitespace` contained double-escaped Go string contents (`\\t`, `\\n`, etc.), which would trim literal backslash sequences rather than CSS whitespace. Restored the intended Go escapes in `filter.go` (`c540a47`). The exact-head Actions run `50553281008` is pending with no jobs reported yet; test/vet validation remains outstanding.


### L1971 — morphology scanline statement-boundary cleanup (2026-12-20)

- Source review found two compressed statement/brace boundaries in existing morphology helpers in `filter.go`; restored explicit line breaks in `morphologyLineWithDeque` and `morphologyRGBAOneAxis` without intended behavior change.
- Commit: `09a4c6b5efdc50d346cdf35f1f882a01ec086f90`. No new test file added.
- This is source hygiene/compile-risk cleanup, not morphology protocol acceptance. Exact-head GitHub Actions validation is pending; no Go Test/Vet pass is claimed.
- Next: validate the new head, then continue transformed-kernel, infinite-input, and primitive-region semantics for `feMorphology`.


### L1972 — feMorphology affine-kernel contract regression (2026-12-20)

- Added focused cases to the existing `filter_test.go` module: identity, non-uniform scale, axis reflection, quarter-turn with isotropic and anisotropic radii, and shear.
- The tests pin the current fail-closed contract: axis-aligned transforms scale the rectangular radii; rotated/sheared morphology kernels return `ErrUnsupportedTransform`. A quarter-turn is rejected even for equal radii because a rectangular morphology neighborhood is not rotation-invariant (unlike an isotropic Gaussian).
- Commit: `2ab35cb07aa053043a2c146355e714dea0bbdee2`. No new test file created.
- Validation: authored, not yet executed. Keep the feature marked partial until Go Test/Vet and independent-renderer semantics are verified.


### L1973 — feMorphology SVG-level affine rejection regression (2026-12-20)

- Added an input-to-render regression table to the existing `filter_test.go` for quarter-turn rotation, arbitrary rotation, and shear on the filtered target.
- The test asserts `Render` returns `ErrUnsupportedTransform`, verifying the public SVG path propagates the kernel limitation rather than only checking the internal radius helper.
- Commit: `cba3c177ef37d75d5195a2f1e26b7e9e22e754ae`. No new test file created.
- Validation: authored, not executed. CI for the preceding morphology contract/doc commits remains pending or cancelled; this test is not accepted until a current-head run executes.


### L1974 — feMorphology explicit-empty radius validation (2026-12-20)

- Extended the existing `TestSVGFilterMorphologyRejectsInvalidParameters` SVG-render regression with explicitly empty and whitespace-only `radius` attributes. Omitted radius remains a distinct valid default; explicit empty values must fail.
- This closes the attribute-presence distinction at the SVG input boundary without creating another test file.
- Commit: `7496c247c4a1d79755d93ecd3c03de0126013e72`.
- Validation: authored, not executed; CI has not provided an executable job for the current commits.


### L1975 — feMorphology axis-aligned target scale regression (2026-12-20)

- Added `TestSVGFilterMorphologySupportsAxisAlignedTargetScale` to the existing `filter_test.go`.
- The SVG-level test verifies a `scale(2)` target remains supported and that a radius-one dilation expands by two device pixels. This complements the fail-closed rotation/shear cases with a positive axis-aligned affine case.
- Commit: `0a88834ca5010660ba13693221f2e5d649d43ada`.
- Validation: authored, not executed; no current-head CI job result is available yet.


### L1976 — feMorphology transformed device-radius limit (2026-12-20)

- Added `TestSVGFilterMorphologyRejectsDeviceRadiusOverLimit` to the existing `filter_test.go`.
- The SVG fixture uses a primitive radius of 17 under a 2× target transform; the resulting device-space radius is 34 and must be rejected by the implementation's 32-pixel safety limit.
- This covers the post-transform guard separately from the raw-attribute `radius="33"` validation case.
- Commit: `2fced48d8a515da1153ef4be538b0c2fdc8a60e6`.
- Validation: authored, not executed; Actions runs #17913/#17915 have not yielded an executing test job.


### L1977 — feMorphology objectBoundingBox primitiveUnits (2026-12-20)

- Added `TestSVGFilterMorphologyObjectBoundingBoxPrimitiveUnits` to the consolidated `filter_test.go`.
- The filtered target has a 4×2 user-space bounding box and `primitiveUnits="objectBoundingBox"`; radii `0.25 0.5` must map through the target bbox to one user/device pixel on both axes. The test checks dilation beyond the left and top edges while the filter region is explicitly controlled in user space.
- This exercises the shared primitive-unit transform in the SVG render path, beyond direct helper tests and userSpaceOnUse scale cases.
- Commit: `5f671c2a8de861770bb09c1f5a33f85eb732c492`.
- Validation: authored, not executed. The workflow definition has `cancel-in-progress: false`; the observed long-queued run is not explained by automatic cancellation, and no runner/test result is available.


### L1978 — feMorphology objectBoundingBox with negative user-space origin (2026-12-20)

- Added `TestSVGFilterMorphologyObjectBoundingBoxNegativeOrigin` to the existing `filter_test.go`.
- The fixture uses a negative-origin `viewBox`, a negative-coordinate target rectangle, explicit user-space filter region, and `primitiveUnits="objectBoundingBox"` with non-square target bounds. It checks dilation just beyond the mapped left and top edges.
- This guards against treating objectBoundingBox radii as absolute lengths or losing the bbox origin while mapping primitive coordinates.
- Commit: `57d0473b90c7992f869a67f69850810cf82cf88d`.
- Validation: authored, not executed; Actions has not allocated an executing job for the outstanding push run.


### L1979 — primitiveUnits geometry dependency separation (2026-12-20)

- Fixed `convolvePrimitiveUnitMatrix` to return the incoming effective matrix immediately for omitted/default `userSpaceOnUse`; user-space primitive lengths no longer trigger an unnecessary target geometry/bounding-box traversal.
- `objectBoundingBox` continues to require a valid positive-area target bounding box and now reports that requirement with a unit-neutral filter error instead of the misleading `feConvolveMatrix` message.
- Added grouped helper regressions to `filter_test.go`: omitted and explicit `userSpaceOnUse` work with an empty geometry node, while `objectBoundingBox` rejects that degenerate target.
- Commits: `025f7a219e8244eaf8eb1f2b7618c4078459f35e` (fix), `e24cc6a87c31a0b9ec555dba727ef76f7b4374c0` (tests).
- Validation: authored, not executed; GitHub Actions has not allocated an executing test job for the outstanding run.



## 2026-12-20 — Current-main Filter Effects and CI reconciliation (L2254)

- Branch inventory: only `main`. Source HEAD before this documentation reconciliation: `2e23bbdb529e0e1c2f77f6171ec21da162b8e721`.
- Exact-head push Actions run #17940 (ID `50556274487`) is pending; the Jobs endpoint exposes zero jobs and combined commit status exposes zero checks. No Test/Vet step has run and no failure log is available. This is unverified infrastructure state, not a pass and not a reproduced code failure.
- Recent additions remain grouped in the existing `filter_test.go`: finite-surface morphology corner semantics; morphology translation invariance for non-origin bounds; periodic `feTile` phase with negative destination bounds and clipped source regions; named morphology result feeding `feTile`; non-square tile periods; output-subregion phase; and partial alpha through `SourceAlpha`.
- The morphology affine contract deliberately rejects rotated/sheared rectangular kernels with `ErrUnsupportedTransform`; this avoids silently substituting an incorrect axis-aligned approximation. Infinite constant/tile input semantics and broader primitive-region interactions remain open.
- **Evidence state:** regression authoring is present; repository gofmt/compiler, focused/full Go tests, vet, race/resource checks, and independent-renderer comparison remain unverified. No Filter Effects clause is accepted and no global SVG coverage percentage is claimed.
- **Next:** wait for an executing runner or a usable local Go environment; inspect exact Test/Vet logs and fix only reproduced defects. Then run the consolidated Filter tests, `go test ./...`, `go vet ./...`, race/resource checks, and named independent-renderer comparisons. Do not add redundant source-only tests while execution is blocked.


## 2026-12-20 — CI queue and morphology source audit (L2255)

- Latest documentation HEAD at inspection: `1fb88465c547adf9668ba1a78853a84e93d25ce8`; only branch is `main`.
- Push Actions run #17945 (ID `50556419971`) now exposes one `test` job, but its status is `queued`, runner is unassigned, and there are no steps or logs. The prior source-head run #17940 (ID `50556274487`) remains pending without jobs. Neither provides Test or Vet evidence.
- Re-inspected the current Filter implementation path: Morphology preflight validates radius/operator/color-interpolation and device-transform limits; execution separately maps primitive radii into raster space, applies the SVG 1.1 zero-radius transparent-black rule, and uses the grouped separable RGBA morphology helper. The existing explicit rejection of unsupported rotated/sheared kernels remains intentional. This source review alone does not establish runtime correctness.
- No new source/test edits are made in this increment because no Go test execution is available and the existing module already has a broad source-only morphology/tile inventory. Avoid duplicating unexecuted test cases.
- **Evidence:** source-reviewed only. Formatting, compile, focused/full Go tests, Vet, race/resource checks, independent-renderer comparison, and clause acceptance remain unverified.
- **Next:** obtain an executing Runner for #17945 or a newer exact-head run; inspect the actual Test and Vet output, repair reproduced failures, and then resume protocol work with executed evidence.


## 2026-12-20 — Current-main Filter inventory and CI checkpoint (L2256)

- Latest inspected main HEAD before this documentation reconciliation: `cc44ddc1570bdce0e3c3ba873a9f854ac0456ce5`; branch inventory contains only `main`.
- Exact-head Actions run #17948 (`50556588718`) is pending with zero jobs exposed; run #17945 (`50556419971`) remains queued without a runner. No Test/Vet steps or logs exist.
- Reconciled current `filter_test.go` inventory: displacement-map input/map bounds, four-edge bilinear sampling, fractional scaling and color-space; feImage href precedence, fragment decoding, nested SVG viewBox alignment and primitive-region clipping; affine Lighting lattice, transformed normals and resource-budget restoration; Morphology finite-surface/oracle and explicit unsupported-transform behavior; feTile negative-origin phase, source clipping, named-result and output-subregion phase. All are authored evidence only until executed.
- Morphology rotated/sheared rectangular kernels remain fail-closed; infinite constant/tile inputs and full primitive-region interactions remain open. No clause acceptance or global SVG percentage changes.
- **Next:** obtain actual Test/Vet logs before adding more unexecuted tests; fix demonstrated failures, run focused Filter groups and then `go test ./...`, `go vet ./...`, race/resource checks, and independent-renderer comparisons.


## 2026-12-20 — G.8 compressed SVG streams (L2257)

- Implemented gzip and zlib-wrapped DEFLATE input decoding in `svg2image.go`; RenderReader and ConvertReader reuse the Render path.
- Both compressed input and expanded SVG are bounded by `Options.MaxInputBytes`; decompression reads at most limit+1 bytes before returning `ErrInputTooLarge`.
- Added grouped tests in existing `svg2image_test.go`: valid gzip/zlib streams, Render/RenderReader parity, expanded input limit, and truncated stream rejection. No new test file.
- Classification: implemented-unverified. Exact pre-change HEAD `f47387c1e056ac3eb2c28e0b9aecaab07490679c` Actions #17949 remained pending with zero jobs. No tests, Vet, race checks, or independent renderer comparison have executed.
- HTTP Content-Encoding negotiation remains out-of-profile; this library accepts byte/reader inputs and is not an HTTP client.
- Next: obtain actual CI Test/Vet evidence; then close the G.8 image-rendering algorithm matrix and continue the XML 1.0/DTD secure-profile audit.


## 2026-12-20 — G.8 image-rendering sampling hint (L2258)

- `<image>` previously always used bilinear interpolation even though `image-rendering` was recognized as a property. Added inherited property resolution and nearest-neighbor sampling for `optimizeSpeed`; `auto` and `optimizeQuality` retain bilinear sampling.
- Added grouped rendered-output tests to existing `image_element_test.go`: presentation attribute, inline style, inherited group value, auto/quality behavior, non-zero source bounds, and extreme-coordinate clamping.
- Status: partially implemented-unverified. Tests have not executed; no independent renderer or one-device-pixel visual acceptance is claimed. `optimizeQuality` remains bounded by the current bilinear implementation.
- Next: run actual CI Test/Vet jobs when a runner is assigned, then continue XML 1.0/DTD secure-profile and G.8 image-format context audits.


## 2026-12-20 — XML 1.0 UTF-16 input (incremental progress)

- `parseSVG` now decodes UTF-16BE/LE streams with BOM using a bounded-memory reader and rejects malformed surrogate pairs, odd trailing bytes and conflicting XML declarations.
- Added tests in the existing `xml_test.go` for both encodings and malformed inputs.
- Status: source and test authoring complete, execution pending. DTD/declared general entities remain excluded; this is not a complete XML 1.0 conformance claim.


- XML Appendix F autodetection follow-up (2026-12-20): UTF-16BE/LE are now also detected from the initial byte signatures without a BOM (`00 3C 00 3F` / `3C 00 3F 00`). Existing grouped XML tests cover both BOM and no-BOM forms. Status remains implemented-unverified pending CI execution.


## 2026-12-20 — L2259 exact-main CI compiler repair checkpoint

- Reconciled the latest CI diagnostics from run #17958: `filter_test.go` had a newline-separated `}` / `)` closure that triggered semicolon insertion; `engine.go` had a 4-vs-5 return mismatch, a misspelled specificity helper, a CSS length enum/function identifier collision, an invalid struct literal field, an unused viewport pair, and duplicate `parseSVGCSSMathValue` declarations. Cross-file redeclarations also affected `isSVGWhitespace`, `srgbToLinear`, `linearToSRGB`, and `cssCustomPropertyValue`.
- Fixed those source issues directly on `main`; preserved the existing consolidated Filter test file and renamed the separate data-URI animation test rather than dropping coverage.
- Exact-head CI for the latest test-file commit is queued/pending with no job exposed yet. No green test or vet result exists.
- **Status:** CI defects patched; execution and conformance acceptance remain unverified. Do not advance protocol coverage percentages.
- **Next:** inspect the exact-head runner logs, repair any remaining compiler/runtime defects, then execute CSS selector/math and Filter test groups, `go test ./...`, `go vet ./...`, race/resource checks, and independent-renderer comparisons.


## 2026-12-20 — L2260 render-scope and filter-region repair checkpoint

- Run #17962 executed against an intermediate engine-only commit and reported further source errors: a Mask `bounds` name collision, missing `containerStyle` in the outer `renderNode` scope, and a malformed lightweight reverse-filter helper that referenced variables available only to the richer clipped helper.
- Fixed the Mask raster rectangle naming, resolved the group computed style/x-height in the correct scope, and rewrote the lightweight helper to propagate only provably local bounds. `feTile` and wrapped blur conservatively request fallback when the complete input region is unavailable.
- Existing grouped tests are retained; no additional test file was created. Latest complete source commit `92988f6` has Actions run #17968 queued with one `test` job and no runner assigned yet.
- No successful build/test/vet result is available; protocol acceptance and coverage percentage remain unchanged.
- **Next:** inspect exact-head CI diagnostics, then run focused Mask/Filter/CSS and full repository checks before adding more source-only tests.


## 2026-12-20 — L2261 current-main CI and protocol audit checkpoint

- Current inspected main HEAD: 7d8cfdbf5396ef8c8e1259fbd7c50417a73dd02e; repository branch inventory is still restricted to main.
- Exact-head push Actions run #17967 (ID 50572194283) is pending; the Jobs endpoint currently returns zero jobs. The preceding runs for intermediate commits are cancelled or have no executable job. No Test/Vet pass or actionable failure log is available.
- The preceding increments restored SVG 2 image href presence semantics during intrinsic sizing and added the empty-href transparency regression, plus repaired tile-surface test helper call signatures. These commits remain source-authored evidence only until CI executes.
- Re-audited the XML 1.0 secure-profile boundary in engine.go: UTF-8/UTF-16 decoding, XML 1.0 character validation, expanded namespace identity, reserved namespace bindings, duplicate expanded attributes, and unconditional DTD/directive rejection are explicit. This is not full XML conformance; external encodings, DTDs, entities, and external resource resolution remain excluded.
- No source/test changes are made while exact-head compilation and runtime validation are blocked. Avoid increasing the already large unexecuted test inventory.
- Evidence: current-head CI pending with zero jobs; gofmt, compilation, focused/full tests, vet, race/resource checks, and independent-renderer comparison remain unverified. No SVG clause is promoted to accepted and no global coverage percentage is claimed.
- Next execution order: (1) inspect #17967 again for a runner and fetch Test/Vet logs immediately if jobs appear; (2) repair only reproducible CI defects; (3) run grouped image/XML/Filter tests, then go test ./..., go vet ./..., and applicable race/resource checks; (4) compare representative image-rendering and XML fixtures with a named independent renderer; (5) resume the clause ledger at L2262 only after the validation gate yields evidence.


## 2026-12-20 — L2262 CI queue diagnosis and validation gate

- Rechecked the latest main push workflow, run #17978 (ID 50572306462, head d24a709). GitHub still reports `pending`; the run-jobs endpoint returns an empty job list. The workflow definition has one `ubuntu-latest` job (`test`) with `go test ./...` followed by `go vet ./...`, and no job-level matrix or conditional that explains the missing job.
- No job ID exists, so there is no log to download and no failed job that can safely be rerun. The available GitHub Actions integration exposes job/run inspection and failed-job rerun, but no workflow-dispatch operation. Do not create artificial source commits merely to trigger more duplicate queued runs.
- The repository tree currently keeps tests grouped by feature (for example `image_element_test.go`, `xml_test.go`, `filter_test.go`); preserve this layout and add no new test files until the existing suite can execute.
- **Status:** CI infrastructure/queue is blocking runtime evidence; this is not a source-level test failure. No pass/fail result, protocol clause acceptance, or coverage percentage is inferred.
- **Next:** monitor the same run until the `test` job is assigned; then inspect step results and logs, fix only reproducible source/test failures, and run the full suite and Vet. After a green baseline, resume clause-by-clause Filter Effects and image-rendering verification with grouped regression tests and independent-renderer comparisons.

## 2026-12-20 — feComposite default operator regression

- Added a grouped regression to `filter_test.go` comparing an omitted `feComposite@operator` with explicit `operator="over"` using identical translucent SourceGraphic and backdrop inputs.
- The test checks pixel-for-pixel equivalence across the full output surface; it complements existing tests for omitted arithmetic coefficients (k1–k4 default to zero) and omitted first-primitive `in2` (defaults to SourceGraphic).
- Source audit confirms the preflight and execution paths both currently choose `over` when the operator attribute is absent; an explicitly present empty value remains rejected.
- **Status:** test authored and committed; not executed because the current GitHub Actions run remains queued with no jobs. No acceptance or coverage percentage change.
- **Next:** once CI obtains a runner, inspect Test/Vet output; then continue feComposite normative review for all Porter–Duff operators, arithmetic component bounds, input ordering, color space, and primitive subregions.

## 2026-12-20 — feComposite matrix audit

- Audited the current `feComposite` dispatch and the existing grouped tests. The repository already has broad pixel-level coverage for Porter–Duff operators, overlap/disjoint regions, omitted inputs, arithmetic coefficients, and linearRGB/sRGB behavior.
- Avoided adding duplicate cases. Recorded the source-level audit and validation gaps in `docs/SVG11_STATIC_CLAUSE_LEDGER.md` (L2264).
- Latest visible Actions run #17983 is pending; no runner logs are available. The omitted-operator regression and all existing tests remain unverified on this exact main head.
- **Progress:** source/test inventory audit completed; runtime, Vet, and independent-renderer comparison pending. No global coverage percentage change.
- **Next:** obtain a runnable CI baseline, then run the existing `feComposite` public pixel matrix against an independent SVG renderer and investigate only reproducible discrepancies.

## 2026-12-20 — SVG 1.1 filter primitive handler inventory

- Audited the filter execution switch: all 16 SVG 1.1 filter primitive names have handlers; the additional `feDropShadow` handler is an SVG 2 feature. Unknown names return `ErrUnsupportedElement`.
- This only confirms handler presence. Attribute grammar, defaults, algorithmic details, rendering fidelity, and edge-case acceptance remain to be audited per primitive. Recorded the inventory and explicit non-acceptance caveat in ledger L2265.
- Existing primitive-region/input-dependency tests are already extensive; no duplicate test or new file was added.
- Latest known Actions run #17985 remains pending with no job evidence; Test/Vet have not been observed executing. No coverage percentage change.
- **Next:** obtain a runnable CI baseline; then perform per-primitive normative audits, starting with convolution, lighting, displacement mapping, and turbulence, using independent renderer comparisons for pixel behavior.
## 2026-12-20 — feConvolveMatrix 180-degree kernel orientation

- Normative source review found a real mismatch: Filter Effects defines the convolution kernel rotated 180 degrees relative to the input image. The public renderer had been sampling with the un-reversed row-major kernel, affecting asymmetric kernels.
- Corrected the renderer to reverse kernel values only for execution, leaving parser output in source order. Both ordinary and kernelUnitLength paths use the corrected orientation.
- Added an asymmetric public-render regression and aligned existing render fixtures for target offsets, mirror edge sampling, preserveAlpha output, and kernelUnitLength sampling.
- Recorded the clause-level correction in ledger L2266. CI run #17990 was pending with no logs; no test or Vet execution is claimed.
- **Progress:** one concrete normative defect corrected at source level; tests authored/adjusted but runtime-unverified. No percentage change.
- **Next:** wait for executable CI and validate preserveAlpha's unpremultiply/re-premultiply steps, alpha bias, and fractional kernelUnitLength sampling against an independent SVG renderer.
## 2026-12-20 — feConvolveMatrix preserveAlpha and bias

- Fixed preserveAlpha=true to unpremultiply sampled RGB values before convolution and re-premultiply the result using the original center alpha. Applied to both ordinary pixel-grid and kernelUnitLength sampling, including bilinear samples.
- Fixed bias formulas: RGB bias is scaled by center source alpha; alpha bias is applied independently only when alpha is convolved.
- Added grouped regressions for differing neighbor alpha, both sampling paths, and bias with translucent input.
- Clause-level details recorded in ledger L2267. No Go test/Vet pass is claimed because Actions jobs have not supplied execution logs.
- **Progress:** one additional normative feConvolveMatrix semantic gap corrected at source level; test verification pending.
- **Next:** validate fractional edgeMode=none behavior and parser handling of order, kernelMatrix, and divisor edge cases.
## 2026-12-20 — feConvolveMatrix divisor and alpha-scaled bias

- Corrected explicit divisor=0: SVG 1.1 treats it as an error. The fallback divisor 1 applies only when divisor is omitted and the kernel sum is zero.
- Corrected the alpha output bias term to use the destination pixel's original center alpha, consistent with the SVG 1.1 convolution formula; updated the translucent-pixel expected result.
- Added parser coverage distinguishing omitted zero-sum divisor from explicit zero, and public invalid-parameter coverage for divisor=0.
- Actions for the source commit were cancelled and the latest test commit has no job logs. Do not treat the tests as executed or passed.
- **Progress:** two further SVG 1.1 convolve semantics corrected at source level; verification pending.
- **Next:** audit order/kernelMatrix invalid-value behavior and version-specific SVG 1.1 versus Filter Effects rules.
## 2026-12-20 — feConvolveMatrix SVG whitespace grammar

- Replaced broad Unicode trimming in convolution numeric parsing with SVG XML whitespace trimming for order, kernelMatrix, divisor/bias and targetX/targetY.
- Added grouped regression cases rejecting NBSP around numeric tokens while accepting XML whitespace.
- Source/test commits: 926eba5, be80876, a17e5ae, 828bddf.
- CI runs #18003–#18005 cancelled with no job logs; no test or vet pass is claimed.
- **Progress:** one more lexical conformance gap closed; verification pending.


## 2026-12-20 — feConvolveMatrix enum whitespace follow-up

- Extended `trimConvolveSVGWhitespace` to `edgeMode` and `preserveAlpha`; their token parsing no longer treats NBSP or other non-SVG Unicode whitespace as ignorable.
- Added NBSP rejection and XML-whitespace acceptance cases to the existing grouped parser test in `filter_test.go`; no new test file created.
- Commits: source `61f4a9f`, tests `f642209`.
- Latest known Actions run #18008 is pending with no jobs assigned. No gofmt, compile, test, Vet, or renderer-comparison success is claimed.
- **Progress:** one additional lexical conformance gap corrected at source level; runtime verification and clause acceptance pending.
- **Next:** audit `order` number-optional-number boundaries and `kernelMatrix` comma-wsp/sign-delimited token boundaries, then inspect `kernelUnitLength` whitespace/invalid values.


## 2026-12-20 — feConvolveMatrix comma-wsp boundary correction

- W3C SVG 1.1 grammar review found that the `order` pair and `kernelMatrix` list require comma-wsp between numbers; a leading sign on the next number does not replace that separator.
- Updated `filter.go` to reject `order="3+2"` and kernel lists such as `1-1`; added grouped accepted/rejected cases to `filter_test.go` for comma and whitespace forms.
- Commits: source `f1fef04`, tests `5bcb072`.
- Actions continue to be cancelled before job assignment; formatting, compilation, focused/full tests, Vet and renderer comparison are unverified.
- **Progress:** one additional SVG lexical grammar gap corrected at source level; runtime verification pending.
- **Next:** audit `kernelUnitLength`, then resume edgeMode sampling boundaries and version-specific invalid-value behavior.


## 2026-12-20 — Convolve grammar CI reconciliation

- Rechecked source run #18014 (ID `50573701431`) and regression run #18015 (ID `50573717161`): both were cancelled; the latest run's Jobs endpoint is empty and combined commit status has no checks.
- This is an Actions scheduling/cancellation gap, not evidence of a Go test failure or success. No logs exist to diagnose a source error. Do not mark gofmt, compilation, tests, Vet, or protocol acceptance complete.
- Avoided triggering additional duplicate runs with documentation-only commits. Continue source-level audit while preserving the explicit verification gate; resume execution as soon as GitHub assigns a job.


## 2026-12-20 — L2277 feDisplacementMap omitted in2 default regression

- Confirmed by source audit that both the dependency planner and execution path resolve omitted feDisplacementMap in2 as SourceGraphic.
- Added a public-Render regression to the existing filter_test.go. A preceding blue feFlood result deliberately differs from the target SourceGraphic; the omitted-in2 rendering must match explicit in2="SourceGraphic". No new test file.
- Test commit: 7dee55852ac94efbaa52a06cd3ba5c66011869f6.
- Validation: authored/committed only. gofmt, compile, focused/full tests, vet, race, and independent-renderer comparison are not verified. No acceptance or verified coverage percentage is increased.
- CI: latest query did not yet return a push run for the test commit; previous run #18038 remains pending with zero jobs exposed. This is not evidence of pass or failure.
- Next: secure runner-backed validation, then audit feDisplacementMap scale/channel sampling, affine transforms, and region clipping against SVG 1.1 / applicable Filter Effects requirements. Keep related cases grouped in filter_test.go.


## 2026-12-20 — L2278 normative correction: in2 defaults like in

- Re-read Filter Effects Module Level 1 §9.2: in2 refers to the common in attribute definition. Omitted in2 therefore means SourceGraphic on the first active primitive and the preceding primitive result on later primitives.
- Corrected feBlend, feComposite, and feDisplacementMap execution defaults to invocation.current; corrected the dependency planner's in2 edge to defaultPrevious=true so execution, graph planning, and region analysis agree.
- Corrected the grouped public-Render regression oracles in filter_test.go. The displacement-map case now distinguishes the preceding named result from SourceGraphic; first-primitive default coverage remains a separate valid case.
- Commits: source 621a51240ddb7b71e2d96befe14581a2915568c8; test 0ee3bf66eb3a8b9e75acc30694e3d8e872ce9d51; oracle correction 3359e13118e36cffbcb01680dd496630239743b8. final distinguishing-fixture correction a56cedccdfe28a1a4bcab5fb37bbe31f55ec1e94.
- Validation remains pending: no gofmt, compile, focused/full tests, vet, race, or independent-renderer pass is verified. Previous Actions runs #18038–#18042 were cancelled before jobs started; newest exact-head run must provide actual jobs/logs.
- Next: validate the corrected defaults on a runner, then continue Filter Effects clause auditing without treating authored tests as passing evidence.


## L2279 — feDisplacementMap clause audit (2026-12-20)

- Audited the execution path, parser defaults, transform composition, color-space handling, input-region propagation, and existing grouped tests for SVG 1.1 Second Edition §15.15 / corresponding Filter Effects displacement-map requirements.
- Source behavior: scale is expressed in primitiveUnits; x/y selectors default to alpha; map channels are unpremultiplied before displacement calculation; the source image remains in its existing color space; color-interpolation-filters is applied only to in2; displacement vectors are transformed without applying affine translation; output sampling uses premultiplied source pixels with bilinear interpolation.
- Existing filter_test.go coverage includes selector validation, alpha and RGB selectors, transparent map pixels, partial-alpha map unpremultiplication, fractional source sampling, affine scale/shear/rotation/reflection, target transform composition, map/source subregion boundaries, viewport crop equivalence, LinearRGB map-only conversion, and allocation rollback.
- No new production defect was confirmed in this source-level pass. Status: implemented with broad authored regression coverage, but **unverified** because focused/full Go tests, vet/race, and independent renderer comparison have not run successfully. Do not count as accepted or increase verified coverage.
- CI run #18049 (ID 50578016211) remains pending with zero jobs; previous runs #18043–#18048 were cancelled before execution. This is runner scheduling blockage, not a code failure or pass.
- Next workstream: clause-audit feConvolveMatrix, especially kernelUnitLength under affine transforms, edgeMode sampling, preserveAlpha, bias/divisor ordering, and combined filterRes behavior. Keep related cases in filter_test.go.


## L2280 — feConvolveMatrix filterRes default kernel grid (2026-12-20)

- Normative basis: SVG 1.1 Second Edition §15.13 states that absent kernelUnitLength defaults to one pixel in the offscreen bitmap. Explicit kernelUnitLength is instead measured in primitiveUnits and transformed into the active raster.
- Confirmed defect: the execution path entered the transformed-unit branch whenever filterRes was present and treated the absent-attribute fallback (1,1) as one user-space unit. At non-1:1 filterRes this produced a multi-pixel raster step instead of one offscreen pixel.
- Fix committed in filter.go: when kernelUnitLength is absent, use identity one-pixel steps in raster coordinates; only transform primitive-space units when kernelUnitLength is explicitly specified. This preserves the existing no-filterRes/default path and explicit-kernelUnitLength path.
- Added TestSVGConvolveFilterResDefaultsKernelUnitLengthToRasterPixel to the existing filter_test.go. It compares omitted kernelUnitLength against an explicit 0.5 user-unit interval on a 2x filterRes grid. No new test file.
- Commits: implementation ced08319c2f461d74947dc889cc1f26f04533094; regression test 5919b2218c245351b4bef674ee66215c3dab53bb; fixture quoting correction 39789cebb55c881ffb1989fb99873891c8163920.
- **Status:** implementation and regression source committed; local test execution unavailable because the environment cannot resolve github.com for a clone. gofmt, compile, focused/full tests, vet, race, and independent renderer comparison remain unverified. Do not mark accepted or increase verified coverage.
- **CI:** exact-head run #18055 (ID 50578288827) is pending; previous runs #18050–#18054 were cancelled before jobs started. Check actual jobs/logs before treating validation as complete.
- Next: validate L2280 on a runner, then continue feConvolveMatrix audit for explicit filterRes + anisotropic kernelUnitLength, fractional/sheared resampling, edgeMode and preserveAlpha combinations, and SVG 1.1 versus later extension values.


## L2281 — feConvolveMatrix anisotropic kernel grid with filterRes (2026-12-20)

- Rechecked the normative SVG 1.1 Second Edition §15.13 text: kernelUnitLength defines an implicit grid in primitiveUnits; when it does not align with filterRes, the input is resampled to the kernel grid, convolution is performed there, and the result is resampled back. The absent-kernelUnitLength default remains one pixel in the offscreen bitmap. Source: W3C SVG 1.1 filters, https://www.w3.org/TR/SVG11/filters.html.
- Added TestSVGConvolveKernelUnitLengthWithAnisotropicFilterRes in the existing filter_test.go. The fixture fixes filterUnits to userSpaceOnUse and sets a 5x6 user-unit filter region with filterRes=20x54, yielding 2x3 raster scale after the target's scale(2,3) transform. Explicit kernelUnitLength=1 2 must sample the same device-space (+2,+6) source offset as the equivalent transform-only regression.
- Test is grouped in filter_test.go; no new test file. Commits: initial case ac82db18b906eb7d0f294f0ea4826343e6c4217a; exact source-coordinate assertion 4df06ac78915fd8a66b6ac020d7deb75f5b9a468; exact filter region 4574c43c3eb9542df4b87622948c623c59164598.
- **Status:** regression authored and committed; execution is pending. The exact-head Actions run #18061 (ID 50578540757) was pending at the time of this update. Prior run #18058 is still queued, and #18059–#18060 were cancelled as newer commits arrived. No test, vet, race, or renderer-comparison pass is claimed.
- Next: wait for an exact-head runner result; if CI remains queued, diagnose runner availability/workflow concurrency rather than generating more commits. Once validated, expand mismatch-grid coverage (non-aligned anisotropic KUL + filterRes, fractional/sheared sampling) and review SVG 1.1 edgeMode and preserveAlpha combinations.


## L2282 — feConvolveMatrix explicit kernel-grid resampling audit (2026-12-20)

- Confirmed against the normative SVG 1.1 Second Edition §15.13 text: when the implicit grid defined by kernelUnitLength does not align with the filterRes grid, the input must be temporarily resampled to the kernel grid, convolved there, and resampled back to the original resolution. Bilinear or bicubic interpolation is recommended for high-quality implementations. W3C source: https://www.w3.org/TR/SVG11/REC-SVG11-20110816.pdf#page=453.
- Source audit: feConvolveMatrix currently calls convolveMatrixRGBAWithUnitLength on the existing invocation raster. That function samples offsets directly from the original raster and writes directly to the same-resolution output; it does not materialize the implicit KUL grid or perform the post-convolution resampling stage. The L2281 anisotropic case therefore does not establish full mismatch-grid conformance.
- Existing reusable infrastructure: svgFilterRasterSpace provides forward/inverse transforms; materializeSVGFilterRasterInput, resampleFilterSurfaceToRaster, and resampleFilterSurfaceToDevice implement the filterRes input/output resampling path; invocation-owned surface allocation is budgeted. These helpers do not yet implement an independent KUL lattice.
- Required implementation design before production edits: compose the primitiveUnits-to-raster affine transform (including translation/phase); invert it to determine a bounded KUL lattice covering the required input region; derive lattice dimensions with overflow and temporary-pixel-budget checks; resample input onto that lattice; run the existing convolution arithmetic there with edgeMode and preserveAlpha semantics; resample the result back onto the original invocation raster; preserve primitive subregion clipping, LinearRGB conversion, cleanup ownership, and transparent out-of-region behavior. The aligned-grid case should retain a no-extra-resampling fast path only when equivalence is proven.
- Tests must remain grouped in filter_test.go. Add non-aligned anisotropic KUL/filterRes cases with fractional lattice phase, non-square kernels and non-central targets; assert both pre-convolution interpolation and post-convolution restoration. Then exercise duplicate/wrap/none and preserveAlpha on the temporary lattice, plus allocation-budget failure cleanup.
- **Status:** normative/source audit complete; implementation and regression cases not yet committed; no conformance percentage increase. Existing L2281 test remains authored but unexecuted.
- **CI:** exact-head run #18064 (ID 50578602572, HEAD dcdf1aeacf3be46f1f0149c6e1d2c771bf29017f) remains pending with no jobs; earlier #18058 (ID 50578341774) remains queued with its test job queued. Neither has produced test logs. Do not claim CI, test, vet, race, or renderer-comparison success.
- Next: implement the bounded affine KUL lattice and its budgeted resampling helpers, then add focused tests in filter_test.go; keep commits batched so the workflow concurrency group does not continually replace pending runs.


## L2282 — feConvolveMatrix explicit kernel-grid resampling implementation (2026-12-20)

- Implemented an explicit affine kernelUnitLength lattice for feConvolveMatrix. The path reuses the established SVG Lighting lattice geometry (including transformed X/Y axes, lattice phase anchored to the first input-raster pixel center, affine inversion, integer-bound checks, and temporary-pixel limits).
- Added budget-accounted lattice input/output surfaces. Input is bilinearly resampled from the current filter raster onto the KUL lattice; convolution then runs on integer adjacent lattice pixels using the existing kernel reversal, edgeMode, preserveAlpha, divisor, bias, and channel code; the result is bilinearly resampled back to the original filter raster. LinearRGB input conversion remains before the resampling/convolution path and output conversion remains after restoration.
- No explicit KUL retains the one-offscreen-raster-pixel default, including with filterRes. No new test file was created.
- Added TestConvolveMatrixKernelUnitLengthUsesIndependentAffineLattice to filter_test.go. It covers a non-axis-aligned, anisotropic affine lattice, checks the restored bilinear output against an independently calculated interpolation, and distinguishes the two-stage resampling result from the former direct fractional-tap path.
- Commits: production implementation 96eed9d0b3b9ab9d67d3e990fc7b0adece60f045; source-bounds validation 585d1b86bd20defe1c32cac93907300b233cf763; affine lattice regression e60a768f32fc3709dd7658c5b4c1fa2f7de42c63; stronger non-linear fixture cddd2f5e49dd74c867100bc51c168d439eb31ccf.
- **Status:** implementation and regression source committed; execution remains unverified. This is not a claim of full feConvolveMatrix conformance. Follow-up must validate lattice edge semantics at non-rectangular affine bounds, primitive subregion interactions, preserveAlpha and LinearRGB on the new lattice, and temporary-budget rollback on each allocation failure.
- **CI:** earlier exact-head runs were cancelled before jobs started. The latest run for HEAD cddd2f5e49dd74c867100bc51c168d439eb31ccf was pending at the time of this entry. Check exact-head jobs/logs before claiming any test or vet result; race and independent-renderer comparisons remain unverified.
- Next: add allocation rollback coverage for the two new lattice surfaces, run focused and full tests plus vet/race on a functioning runner, then review edgeMode behavior for affine lattice bounds and compare with an independent renderer.

## L2289 — feConvolveMatrix KUL lattice edgeMode regression (2026-12-20)

- Added TestConvolveMatrixKernelUnitLengthLatticeEdgeModes to the existing filter_test.go; no new test file.
- The test resamples a non-zero-origin source onto the explicit KUL lattice, convolves at the final lattice column, restores the output raster, and checks the edge extension outcomes: none yields transparent black, duplicate repeats the final sample, and wrap reads the first sample.
- Commit: cdde2a4e1962423e878cef1f2990f8f251687085.
- **Status:** regression source committed; execution, gofmt, full tests, vet, race, and independent-renderer comparison remain unverified. No conformance percentage or accepted-clause count is increased.
- **CI:** exact-head Actions run for this commit has not yet appeared in the latest run listing. Run #18084 (ID 50584149044) for the prior syntax-fix commit remains queued with its single test job queued and no runner assigned; the subsequent documentation-only run #18085 was cancelled. Treat runner scheduling as blocked, not as a code pass or a new source failure.
- Next: obtain an exact-head Test/Vet run; then add primitive-subregion and LinearRGB KUL interaction checks and compare edge behavior with an independent SVG renderer. Keep all related tests in filter_test.go.

## L2290 — feConvolveMatrix KUL color-interpolation regression (2026-12-20)

- Added TestConvolveMatrixKernelUnitLengthPreservesColorInterpolation to the existing filter_test.go; no new test file.
- The public-render fixture compares implicit one-raster-pixel convolution with explicit kernelUnitLength=1 under both linearRGB and sRGB, and verifies that the two interpolation spaces remain observably distinct.
- Commit: 773f7e450ae09d941b262c3b15e5e78d922daf11.
- **Status:** test source committed; execution and formatting remain unverified. No accepted clause or verified protocol coverage increase is claimed.
- **CI:** runner scheduling remains blocked: run #18084 is queued without a runner, while later runs were cancelled or pending without jobs. Check the exact-head run before reporting any Test/Vet result.
- Next: inspect exact-head CI diagnostics; then cover KUL interaction with primitive subregion clipping and compare the affine lattice behavior with an independent renderer. Keep related cases grouped in filter_test.go.

## L2291 — feConvolveMatrix KUL primitive-subregion regression (2026-12-20)

- Added TestSVGConvolveMatrixKernelUnitLengthClipsToPrimitiveSubregion to the existing filter_test.go; no new test file.
- The render-level fixture uses an explicit anisotropic KUL lattice and a bounded primitive subregion, asserting that output is present inside the declared region and transparent everywhere outside it.
- Commit: d758320ef69e02410efc126c2b3f89fd5d08a106.
- **Status:** regression source committed; test execution, gofmt, full suite, vet, race, and independent-renderer comparison remain unverified. This does not increase the verified SVG conformance count.
- **CI:** latest exact-head run before this commit remained pending without a job/runner; earlier runs were cancelled by the workflow concurrency behavior. Recheck the new exact-head run and avoid treating pending/cancelled as pass.
- Next: validate temporary-surface allocation rollback for the KUL input/output lattice and test fractional affine bounds at primitive-region edges. Keep all related tests grouped in filter_test.go.


## L2292 — feConvolveMatrix KUL parser and edge-mode coverage reconciliation (2026-12-20)

- Reviewed existing parser tests and found the table helper previously conflated an omitted attribute with an explicitly empty attribute. Added an explicit presence flag and regression cases for empty, XML-whitespace-only, and non-XML Unicode-whitespace-only `kernelUnitLength` values.
- Extended the grouped KUL lattice edge-mode regression to include the SVG 2 edge-inclusive `mirror` extension; SVG 1.1 baseline conformance and SVG 2 extension coverage remain separately classified.
- Reconciled the feConvolveMatrix row in `docs/FILTER_EFFECTS_GAP_MATRIX.md` to include the now-authored affine lattice, interpolation, clipping, and rollback coverage without treating source tests as executed evidence.
- **Status:** test and inventory updates authored; gofmt, compile, focused/full tests, vet, race, and independent-renderer comparison remain unverified. No conformance percentage or accepted-clause count changes.
- **CI:** previous exact-head run #18091 remains pending with no jobs exposed. This grouped update is intended to be the next single validation head; inspect its Test/Vet jobs before further commits.
- Next: obtain runner-backed results, then compare fractional affine edge behavior with an independent renderer and complete the remaining order/kernel/divisor/bias cross-product.


## L2293 — Correct feConvolveMatrix edgeMode vocabulary to the normative set (2026-12-20)

- Rechecked W3C SVG 1.1 and Filter Effects Module Level 1: `feConvolveMatrix edgeMode` is exactly `duplicate | wrap | none`; `mirror` is not a permitted value. Sources: https://www.w3.org/TR/2011/WD-SVG11-20110512/ and https://www.w3.org/TR/filter-effects-1/#element-attrdef-feconvolvematrix-edgemode.
- Removed `mirror` from feConvolveMatrix parsing and convolution sampling paths. Kept the shared edge-inclusive reflection helper for feGaussianBlur's separate implementation path; it is not accepted as feConvolveMatrix syntax.
- Replaced prior tests that incorrectly accepted/rendered `edgeMode="mirror"` with parser-level and public Render rejection regressions. Removed mirror-only convolution unit cases and the mirror row from KUL lattice coverage; normative duplicate/wrap/none cases remain.
- Updated the Filter Effects gap matrix to list only normative values and explicitly track invalid mirror rejection.
- **Status:** source/docs authored; gofmt, compile, focused/full tests, vet, race, and browser/reference-renderer comparison remain unverified. No verified conformance percentage change.
- **CI:** previous latest-head run #18092 remained pending with no jobs exposed; check the exact new-head run before further changes.
- Next: obtain runner-backed results, then test KUL affine edge rounding and the normative three edge modes against a browser/reference renderer.


## L2294 — Restore draft-profile feConvolveMatrix mirror support (2026-12-20)

- Corrected the previous checkpoint after checking both specification tracks: the published Filter Effects Level 1 Recommendation defines `edgeMode` as `duplicate | wrap | none`, while the current CSSWG Filter Effects editor's draft defines `duplicate | wrap | mirror | none`.
- Restored the `mirror` parser and sampling branches, plus parser, public Render, fractional sampling, non-zero bounds, and KUL edge regressions from the pre-correction implementation. `mirror` is therefore treated as an editor's-draft profile extension, not as a value in the published Level 1 baseline.
- The gap matrix now records both profiles explicitly; no unsupported claim of a single universal value set is made.
- Sources: https://www.w3.org/TR/filter-effects-1/#element-attrdef-feconvolvematrix-edgemode and https://drafts.csswg.org/filter-effects-1/#element-attrdef-feconvolvematrix-edgemode.
- **Status:** source/tests/docs restored and authored; gofmt, compile, focused/full tests, vet, race, and independent renderer comparisons remain unverified. No conformance percentage change.
- **CI:** run #18093 for the intermediate strict-baseline commit remains pending without jobs; this correction creates a new validation head. Inspect its runner jobs before claiming results.


## L2295 — Assert fractional affine KUL lattice bounds (2026-12-20)

- Added a grouped regression in `filter_test.go` for exact outward-rounded lattice rectangles under fractional anisotropic axis scale, fractional shear with a non-zero raster origin, and the identity-grid integer-boundary case.
- Each case asserts the exact integer lattice bounds and verifies that all four transformed raster corners remain enclosed by the lattice rectangle.
- This closes a source-level test-authoring gap around floor/ceil boundary rounding; it does not establish runtime correctness until the Go test suite executes.
- **Status:** authored; gofmt, compile, focused/full tests, vet, race, and independent renderer comparison remain unverified. No conformance percentage change.
- **Next:** run focused KUL tests on CI, then compare edge pixels and fractional translations against independent renderers.


## L2296 — Correct KUL identity-grid expected bounds (2026-12-20)

- Re-evaluated the lattice constructor's pixel-center anchoring: for an identity transform and a raster rectangle with non-zero origin, the lattice coordinate origin is anchored at the first raster pixel center, so the expected lattice bounds are `image.Rect(0, 0, width, height)`, not the original raster coordinates.
- Corrected the identity-grid case in `TestConvolveMatrixKernelUnitLengthLatticeFractionalBounds` to expect `image.Rect(0, 0, 11, 8)` for the 11-by-8 raster.
- This is a test expectation correction based on the constructor's affine mapping; runtime verification is still pending.


## L2297 — Match kernelUnitLength non-positive fallback semantics (2026-12-20)

- The current CSSWG Filter Effects editor's draft states that a zero or negative `kernelUnitLength` value uses the default instead of making the filter invalid: https://drafts.csswg.org/filter-effects-1/#element-attrdef-feconvolvematrix-kernelunitlength.
- Replaced the positive-only deviation parser for this attribute with a dedicated SVG number-optional-number parser that preserves signed values long enough to apply the specified fallback.
- A zero/negative component now returns the implicit default (1,1) and disables the explicit KUL resampling path; if either axis is non-positive, the pair falls back together. Empty/whitespace-only values, malformed separators, unit suffixes, non-finite numbers, and overflow remain errors.
- Updated parser table coverage for zero, negative, and mixed-axis fallback. Existing positive grammar cases remain unchanged.
- **Status:** authored only; gofmt, compile, focused/full tests, vet, race, and independent renderer comparison remain unverified. No conformance percentage change.

- Follow-up parser-table correction: `2 -3` is syntactically a valid number-optional-number pair separated by XML whitespace; its negative second component must trigger the default fallback, not a syntax error. The test now asserts that behavior.


## L2298 — Restore SVG 1.1 kernelUnitLength error semantics (2026-12-20)

- Correction to L2297: the project `SVG11_CONFORMANCE_LEDGER.md` explicitly fixes SVG 1.1 Second Edition as its normative baseline. SVG 1.1 §15.13 and §15.14 state that a negative or zero `kernelUnitLength` value is an error. The current CSSWG Filter Effects editor's draft has different default-fallback wording; that is a separate profile difference, not the project's selected baseline.
- Restored `parseConvolveKernelUnitLength` to the SVG 1.1 positive-value validation path (`parseFilterDeviation` plus `x > 0` and `y > 0` checks); removed the draft-only signed-number parser.
- Restored parser regressions asserting that zero and negative values, including either axis of a pair, are rejected under the declared SVG 1.1 target.
- Updated the gap matrix to explicitly distinguish the SVG 1.1 baseline from the current editor's draft. L2297's draft-fallback implementation note is superseded by this correction.
- Sources: https://www.w3.org/TR/SVG11/filters.html and https://drafts.csswg.org/filter-effects-1/#element-attrdef-feconvolvematrix-kernelunitlength.
- **Status:** source/tests/docs authored; gofmt, compile, focused/full tests, vet, race, and independent renderer comparisons remain unverified.


## L2299 — Repair exact-head CI syntax blocker in gradient regression (2026-12-20)

- Inspected the diagnostics artifact from Actions run #18107 (run ID 50587198235; head db2275414bb0ef1229c8a39f0d8c1398e570d318). Both `go test ./...` and `go vet ./...` failed during package setup on the same parser error: `gradient_test.go:2480:39: illegal character U+005C '\\'`.
- The failing regression used escaped backticks (\\`) around a Go raw string literal. Removed the unnecessary backslashes so the SVG fixture is a valid raw string; no test semantics or production code changed.
- Fix commit: d209189d4da00b36f227bacc51de5e285bc9a821 (`fix: repair gradient custom property test syntax`).
- **Status:** syntax repair committed to `main`; new exact-head CI validation is required. The failed run does not indicate a filter behavior regression; it never reached test execution because package parsing failed. No conformance percentage change.
- **Next:** inspect the new run's Test and Vet steps and diagnostics. If parsing succeeds, continue with the KUL affine edge/order/kernel/divisor/bias matrix and keep related tests in `filter_test.go`.

## L2300 — Exact-main morphology infinite-input checkpoint (2026-12-20)

- Reconciled the latest main source head `07c34f1edf176c75bc619f29675738786accc354` with the implementation roadmap. The latest concrete Filter Effects gap is documented in `docs/FILTER_EFFECTS_GAP_MATRIX.md` L2235: conceptually infinite `FillPaint`/`StrokePaint` inputs are currently rasterized through target geometry, and morphology uses finite-surface boundaries before `feTile` wrapping.
- The required follow-up is not another finite-window test: implement explicit input-extent/constantness metadata, preserve paint-server coordinate context while materializing the paint over the filter input region, preserve constant infinite paint through morphology, and use periodic sampling only for infinite morphology results consumed by `feTile`. Keep finite named-result behavior unchanged.
- Updated `docs/ROADMAP.md` with the ordered implementation and acceptance gates. No new test file was added; related tests remain consolidated in `filter_test.go`.
- Exact-head Actions run #18111 (ID `50587832796`) remains queued with one queued `test` job and no runner/logs. No formatting, compilation, Go tests, Vet, race, or independent-renderer result is claimed. No clause acceptance or global coverage percentage changes.
- Next: inspect the queued Test/Vet job when assigned; then implement the input metadata/materialization slice and add only focused public-Render regressions in the existing filter test file. Preserve the CI gate and report runtime evidence separately from authored tests.

## L2301 — Solid infinite morphology paint slice (2026-12-20)

- Implemented a bounded first slice in `filter.go`: solid, non-contextual `FillPaint`/`StrokePaint` inputs now materialize as constant paint over the filter input surface, with fill/stroke opacity retained, instead of being rasterized only through target geometry.
- Added one grouped public-`Render` regression in existing `filter_test.go` for both FillPaint and StrokePaint through erode morphology. No test file proliferation.
- Gradient/pattern paint servers, context paints, intermediate input extent/constantness metadata, and periodic infinite morphology-to-feTile behavior remain open. Existing finite named-result tests remain controls.
- Validation: source and regression are committed; no local Go execution is available in this GitHub workflow. The prior Actions run #18113 was still pending/queued at last inspection, and no Actions run has yet been returned for the new test commit. Do not claim formatting, compile, focused/full tests, Vet, race, or renderer parity.
- Next: add translucent solid-paint alpha cases in the same test; confirm the public-render output extent against the SVG normative behavior and an independent renderer; then design explicit finite/infinite metadata and periodic morphology handling. Fix any concrete CI diagnostics before expanding the implementation.

- L2301 follow-up: extended the same grouped `TestSVGFilterMorphologyPreservesInfiniteSolidPaintInputs` matrix with a half-opacity FillPaint case (expected alpha 128); no additional test file. Source-level expected opacity comes from computed `fill-opacity` and is retained when painting the infinite input.
- CI reconciliation: prior Actions run #18113 (ID `50588085412`) has now completed as **cancelled**; its only test job was cancelled before steps/logs were exposed. A new run has not been returned for the current test commit `385f3c66`. This is not a test failure or a pass. Exact-head execution remains a blocking gate.

## L2302 — Spatial Paint field audit and CI checkpoint (2026-12-20)

- Confirmed that the remaining non-solid FillPaint/StrokePaint fallback still renders only target geometry. Gradient and Pattern paints therefore remain incorrect as infinite filter inputs even though their paint-server coordinate context is already available to normal shape rendering.
- Recorded the required implementation inputs: computed fill/stroke style, target local geometry bounds, node transform resolved in the active viewport/font/use-instance context, caller transform, and the actual `svgPaint.colorAt` sampler. Sample over filter input pixels with real bounds and transform; do not replace spatial paint with a flat representative color.
- Pattern's `patternSVGPaint.colorAt` delegates to `sampleWithBounds`, confirming that object bounds and transform are semantically required. Gradient and Pattern test matrix remains open; keep cases grouped in `filter_test.go`.
- Actions run #18120 (ID `50588287134`) on HEAD `9d06c10b` is pending; the single test job is queued without a runner/steps. No tests, Vet, race checks, or renderer comparison are claimed. No clause acceptance/global coverage increase.
- Next: implement shared spatial paint-field materialization with exact bounds/transform context; cover objectBoundingBox and userSpaceOnUse Gradient/Pattern, fill/stroke, opacity and transforms; then continue finite/infinite metadata and morphology-to-feTile periodic sampling.

## L2303 — Spatial paint field source implementation and validation state (2026-12-20)

- Replaced the geometry-clipped non-solid FillPaint/StrokePaint fallback with actual paint-field sampling. The implementation uses the shared Gradient/Pattern/contextual `svgPaint` interface and preserves local object bounds, viewport/font-aware target transform, filter caller transform, fill/stroke opacity, filter-region clipping and invocation ownership.
- Added `TestSVGFilterSpatialPaintInputsPreserveGradientField` in the existing `filter_test.go`: FillPaint and StrokePaint each sample a red-to-blue userSpaceOnUse linear gradient outside the target geometry. Tests are authored, not executed.
- Current test commit `4353553d` has Actions run #18125 (ID `50588565494`) pending with the only `test` job queued and no runner/steps. Source commit run #18124 was cancelled. No gofmt, compilation, tests, Vet, race/resource, or renderer parity result is claimed.
- Remaining validation: Pattern; objectBoundingBox and radial gradients; gradient/pattern transforms and spread; contextual paint; alpha; transformed targets; independent renderer. The next algorithmic slice remains explicit finite/infinite extent and constantness metadata, then periodic morphology input sampling only for infinite-extent results consumed by `feTile`. No clause acceptance/global coverage percentage is advanced.

## L2304 — Gradient/Pattern regression expansion and SVG viewport correction (2026-12-20)

- Added two grouped public-`Render` tests to existing `filter_test.go`: objectBoundingBox gradient sampling through both FillPaint and StrokePaint with a translated target, and a repeating userSpaceOnUse Pattern sampled outside the target geometry. No test files were added.
- Refined `filter.go` spatial paint materialization to follow ordinary renderer viewport semantics: computed x-height, correct parent viewport for target transforms, nested SVG viewport dimensions, viewBox transform and viewport clipping matrix. This was needed because the first implementation's generic target transform did not fully reproduce nested SVG's render path.
- Current source HEAD `97eedd8868d3af33b6b94996897cc9536cd8bac8` has Actions run #18130 (ID `50588709332`) pending; its only test job is queued without runner/steps. Prior test-only run #18125 was cancelled. No tests, gofmt, compilation, Vet, race/resource checks or independent renderer comparison are claimed.
- Remaining paint validation: Pattern and objectBoundingBox cases must execute; radial gradients; gradientTransform/spread; patternTransform and objectBoundingBox; contextual paint; opacity; target transform parity; independent renderer. After that, explicit finite/infinite extent and constantness metadata, constant infinite morphology handling, and periodic sampling for infinite morphology-to-feTile remain the next algorithmic work. No clause acceptance or global coverage percentage is advanced.

## L2305 — Radial / transformed Gradient test expansion and CI blocker (2026-12-20)

- Added `TestSVGFilterSpatialRadialGradientPaintField` and `TestSVGFilterSpatialGradientTransformAndReflectSpread` to existing `filter_test.go`; no new test file created. The former checks radial objectBoundingBox paint at the center and beyond target geometry. The latter checks userSpaceOnUse `gradientTransform` with reflect spread.
- Latest test commit: `9b19a6ab2fd87795401a459555fcb1cc93ce937c`. Previous Actions run #18133 (ID `50588766272`) ended cancelled before steps; no push run was returned for this test commit. Workflow config declares `push: branches: [main]`, but no exact-head run is available to inspect. No gofmt, compilation, tests, Vet, race/resource or renderer parity is claimed.
- Remaining validation: obtain exact-head CI; Pattern transforms/units; contextual paint; opacity; independent renderer comparison. Paint-server acceptance remains open.

## L2306 — Pattern transform phase test and CI status (2026-12-20)

- Added `TestSVGFilterSpatialPatternTransformShiftsTilePhase` to existing `filter_test.go`; verifies a translated two-color userSpaceOnUse Pattern repeats with the expected phase across the filter region beyond the target geometry. No new test file.
- Test commit: `00ef80990c27c427dea89aa22ca9931b3fd83a95`. The push workflow lookup returned no run. Prior known Actions runs were cancelled before steps. The GitHub connector does not expose local Go execution or a workflow-dispatch action in the available tools; no gofmt, compile, test, Vet, race/resource or renderer parity pass is claimed.
- Remaining: Pattern objectBoundingBox/mixed content units and CSS transform cascade; contextual paint; alpha; exact-head CI; independent renderer comparison.
