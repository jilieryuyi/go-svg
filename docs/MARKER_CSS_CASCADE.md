# Marker CSS cascade conformance

Date: 2026-12-17

## Increment: CSS-wide `revert`

The Marker longhand/shorthand cascade now treats `revert` as a rollback from the author origin to the user-agent origin. Since this renderer does not model user-origin stylesheets, the effective user-agent value for `marker-start`, `marker-mid`, and `marker-end` is their initial value, `none`. It must not preserve an inherited marker from an ancestor.

Implementation:
- `markerCascadeProperty` resolves `revert` to `none`.
- Regression cases are grouped in the existing `marker_test.go`; no new test file was added.
- Coverage includes an inline longhand declaration and a stylesheet shorthand declaration, both overriding an inherited marker and a presentation hint.

## Validation status

**Committed; not locally executed in this environment.** Commit success is not evidence that Go tests pass. Run the focused Marker cascade tests, then `go test ./...` and `go vet ./...` when a Go environment is available. GitHub Actions failures remain intentionally outside this development pass.

## Next Marker protocol increments

1. Audit CSS-wide `revert` and `revert-layer` for all three marker longhands and the `marker` shorthand, including important declarations, nested layers, inline styles, and presentation hints.
2. Check inheritance boundaries through `<g>`, `<use>`, nested `<svg>`, and marker definition subtrees.
3. Compare representative cascade results with an independent SVG/CSS implementation and record its name/version.
4. Continue the broader SVG 1.1/SVG 2 gap matrix; do not claim 100% protocol coverage from implementation-specific regression counts alone.

Keep related Marker cases together in `marker_test.go` unless a genuinely separate fixture or helper module justifies another file.


## Increment: `revert-layer` restores presentation hints

A cascade audit found that Marker presentation attributes were grouped into the same synthetic unlayered bucket as stylesheet and inline declarations. When an unlayered stylesheet declaration used `revert-layer`, excluding that bucket also discarded the presentation hint, even though presentation attributes are lower-priority author declarations that should become visible again.

Implementation:
- Give presentation hints a distinct synthetic cascade bucket below author stylesheet layers.
- Keep the shorthand presentation attribute `marker` in that bucket alongside the three longhand presentation attributes.
- Add four focused cases to the existing `marker_test.go`: `marker-start`, `marker-mid`, `marker-end`, and the `marker` shorthand. Each checks that unlayered `revert-layer` exposes the presentation hint rather than retaining an inherited value.

Validation:
- **Committed; not locally executed.** The regression cases are authored but have not been run in this environment.
- This increment does not establish complete `revert-layer` conformance. Important declarations, named/nested layers, inline declarations, and interactions among shorthand and longhand declarations remain in the audit queue.

## Updated next steps

1. Extend the `revert-layer` matrix to important declarations and named/nested layers for all three longhands and shorthand.
2. Verify inline `revert-layer` behavior with both stylesheet and presentation-hint fallback.
3. Test shorthand/longhand ordering and inheritance through `<g>`, `<use>`, and nested `<svg>`.
4. Run focused Marker tests, the complete Go suite, and `go vet` when execution is available; compare representative cases with a named independent SVG renderer.


## Increment: important declarations with `revert-layer`

Added a focused cascade matrix in the existing `marker_test.go` for important Marker declarations:
- `marker-start`, `marker-mid`, and `marker-end` each roll back from the first (higher-priority for important declarations) named layer to the next important layer.
- The `marker` shorthand is checked against the same reversed layer ordering.
- When the reverted important layer has no lower important declaration, the presentation attribute becomes the winning normal declaration.

The tests exercise `markerCascadeProperty` directly and are committed but have **not** been executed in this environment. This is targeted regression coverage, not proof of full CSS Cascade conformance.

## Next steps

1. Add nested named-layer and anonymous-layer Marker cases for important `revert-layer`.
2. Check shorthand/longhand interactions where the reverted declaration and fallback declaration use different property forms.
3. Verify inline-style rollback against stylesheet declarations, based on CSS Cascade's treatment of element-attached declarations.
4. Exercise the computed Marker property path and end-to-end rendering, not only the cascade helper.
5. Run focused tests and the full Go test/vet suites when an execution environment is available.


## Increment: nested and anonymous layer rollback

Extended the existing Marker cascade test file with three nested-layer cases:
- A later nested normal layer using `revert-layer` exposes the preceding sibling layer.
- An earlier nested important layer using `revert-layer` exposes the next sibling in the reversed important-layer order.
- An anonymous nested important layer rolls back to a following named sibling layer.

These cases specifically exercise the nested-layer flattening performed by `collectCSSRules`, including anonymous layer identity. They are committed as regression tests but have **not** been executed. The parser's current flattening strategy still needs broader conformance checks for complex nested ordering and repeated layer statements.

## Next steps

1. Cover repeated nested layer statements and nested layer-order statements.
2. Test shorthand/longhand interactions across different layers.
3. Clarify and test inline-style `revert-layer` behavior against layered and unlayered stylesheet declarations.
4. Exercise computed Marker resolution and end-to-end SVG rendering.
5. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: shorthand/longhand and inline unlayered rollback

Added four regression cases to the existing `marker_test.go`:
- A longhand `revert-layer` exposes a lower-layer `marker` shorthand.
- A shorthand `revert-layer` exposes a lower-layer longhand for the affected component.
- Reverting the shorthand does not manufacture values for unrelated longhands; those continue to inherit.
- An inline style-attribute `revert-layer` removes the unlayered author layer and exposes a named-layer declaration beneath it.

The tests target the per-longhand cascade path in `markerCascadeProperty`. They are committed but have **not** been executed; the shorthand expansion and style-attribute layer model still require validation against a standards-conformant browser or SVG renderer.

## Next steps

1. Cover repeated nested layer statements and layer-order statements, including dotted nested names.
2. Verify inline important declarations against layered important declarations.
3. Exercise computed Marker resolution and end-to-end rendering for shorthand rollback.
4. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: repeated nested and dotted layer ordering

Added four cases to the existing Marker test suite:
- Reopening a parent layer preserves the order of its previously declared nested children.
- A dotted nested layer-order statement establishes the expected important-layer rollback order.
- The same dotted statement establishes the expected normal-layer winner and rollback behavior.
- Repeating a nested named layer reuses the same layer identity; it does not create a second cascade layer.

These cases cover the parser's `ensureLayer` identity reuse and nested layer-order flattening through the Marker property cascade. They are committed but have **not** been executed. In particular, the repeated-layer test is intended to detect accidental creation of duplicate layer identities.

## Next steps

1. Verify inline `!important` against layered important declarations and the style attribute's special cascade position.
2. Check repeated dotted statements and anonymous nested layers together.
3. Exercise computed Marker resolution and end-to-end SVG rendering for rollback cases.
4. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: inline important declarations and layer precedence

Added three inline-important cases to `marker_test.go`:
- A named-layer important Marker declaration outranks an inline important declaration in the unlayered style attribute.
- Inline `revert-layer !important` removes the unlayered layer and exposes a named-layer important declaration.
- If the exposed named-layer declaration is normal (not important), it becomes the winner after the inline important declaration is rolled back.

These tests document the implementation's intended distinction between importance, layer precedence, and inline specificity. They are committed but have **not** been executed; the cascade ordering still needs independent renderer verification.

## Next steps

1. Test important declarations across repeated dotted layer-order statements and anonymous layers.
2. Exercise the full computed Marker resolution path and end-to-end SVG rendering for these cascade cases.
3. Audit other SVG presentation properties for shared cascade helper inconsistencies.
4. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: computed Marker rollback coverage

Extended the existing test suite to exercise `computedMarkerProperty`, not only the lower-level cascade selector:
- A nested `revert-layer` exposes a lower nested layer's Marker value, then resolves its CSS custom property.
- Inline `revert-layer !important` exposes a named-layer important Marker value through the computed-property path.
- Reopening the same nested layer reuses its identity; rolling back that layer excludes all declarations in it, including earlier declarations from the same named layer, and therefore falls through to inheritance when no lower layer supplies a value.

The last case deliberately expects the inherited value: `revert-layer` rolls back the entire current layer, not merely the latest declaration in that layer. This guards against treating repeated declarations of the same layer name as distinct cascade layers.

These tests are committed but have **not** been executed. They validate computed-value plumbing but do not replace raster-level end-to-end verification.

## Next steps

1. Add a render-level SVG fixture proving that a computed Marker selected through nested-layer rollback is actually painted.
2. Check marker inheritance and cascade on `g`, `use`, and nested `svg` boundaries.
3. Audit shared presentation-property cascade paths for differences from the Marker-specific path.
4. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: render-level nested-layer rollback

Added `TestMarkerNestedLayerRollbackRendersSelectedMarker` to the existing Marker test file. The SVG fixture selects a marker through a nested `base` layer, rolls back a later nested `theme` layer, resolves the selected marker URL through a CSS custom property, and asserts the rendered marker pixel is opaque red.

This closes the test-coverage gap between:
- layer selection in `markerCascadeProperty`;
- custom-property resolution in `computedMarkerProperty`;
- the actual marker painting path in `Render`.

The test is committed but has **not** been executed, so the expected raster coordinate and output remain unverified at runtime.

## Next steps

1. Cover inherited Marker values across `g`, `use`, and nested `svg` boundaries, including CSS rollback on ancestors.
2. Add render-level cases for shorthand rollback and presentation-attribute restoration.
3. Compare Marker cascade behavior with the generic presentation-property cascade implementation and consolidate shared logic only where semantics match.
4. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: inherited Marker rendering across SVG tree boundaries

Added render-level fixtures in the existing `marker_test.go`:
- A Marker inherited from a `g` ancestor is painted by its child path.
- A Marker inherited through a nested `svg` viewport is painted by the descendant path.
- A `use` host's Marker property is applied to the referenced path instance.

The fixtures assert a concrete raster pixel, extending coverage beyond style-value selection. These tests are committed but have **not** been executed; in particular, the `use` instance inheritance behavior and raster sample coordinate require runtime confirmation.

## Next steps

1. Test ancestor stylesheet `revert-layer` and presentation-attribute restoration through descendants.
2. Test inherited Marker shorthand and independent longhand overrides on `g`, `use`, and nested `svg`.
3. Audit generic presentation-property cascade against Marker cascade and document any intentional differences.
4. Run focused Go tests and the full test/vet suites when execution is available.


## Increment: ancestor rollback and inherited rendering

Added `TestMarkerAncestorRollbackIsInheritedByDescendant` with two end-to-end cases:
- A group-level declaration in a nested named layer is rolled back, exposing the lower named-layer Marker; its child path inherits and paints that marker.
- A group-level unlayered `revert-layer` exposes the group's SVG presentation-attribute Marker hint; the child path inherits and paints the hint.

This verifies that cascade resolution happens on the ancestor before the inherited computed Marker value reaches the descendant renderer. The tests are committed but have **not** been executed.

## Next steps

1. Add group-level shorthand inheritance with child longhand overrides, and the reverse direction.
2. Verify `use` host inheritance when the referenced element has its own Marker declarations.
3. Audit the generic presentation-property cascade for origin/layer ordering differences.
4. Run focused Go tests and full test/vet suites when execution is available.


## Increment: shorthand inheritance and `use` instance precedence

Added render-level tests to the existing Marker suite:
- A child `marker-end` longhand overrides a Marker shorthand inherited from its group.
- A child Marker shorthand overrides an inherited group-level `marker-end`.
- A referenced element's own Marker declaration overrides the Marker inherited from its `use` host.
- A referenced element with no Marker declaration inherits the host's Marker value.

The tests assert final raster colors, covering both shorthand expansion and the style inheritance boundary of referenced instances. They are committed but have **not** been executed; the `use` precedence cases especially need runtime confirmation against the renderer's instance-tree implementation.

## Next steps

1. Add `use` cases where the referenced element has an explicit `revert-layer` declaration and where its own declaration is inherited from a referenced ancestor.
2. Check shorthand/longhand interaction with presentation attributes at the child boundary.
3. Compare Marker cascade behavior with generic presentation-property cascade and fix only demonstrated inconsistencies.
4. Run focused Marker tests and full test/vet suites when execution is available.


## Increment: referenced-element rollback inside `use` instances

Added `TestMarkerUseReferencedElementRevertLayerOverridesHostInheritance`. The `use` host supplies a red inherited Marker, while the referenced group has a layered Marker declaration and a later-layer `revert-layer`. The referenced instance must resolve the rollback against its own author cascade and expose the lower-layer blue Marker, rather than retaining the host's inherited red value.

Together with the preceding tests, this now covers:
- inherited shorthand overridden by a child longhand;
- inherited longhand overridden by a child shorthand;
- explicit Marker on a referenced element overriding host inheritance;
- inherited host Marker when the referenced element has no Marker declaration;
- referenced-element `revert-layer` resolving its own cascade before inheritance.

The tests are committed but have **not** been executed. No implementation change was made because the current render path explicitly seeds the referenced instance with the computed `use` style and then computes the referenced node's own style; this needs runtime tests before deciding whether a code fix is warranted.

## Next steps

1. Verify referenced subtree ancestor inheritance with `revert-layer` on a nested referenced group.
2. Compare Marker shorthand/layer/origin ordering with generic presentation-property cascade using focused equivalence tests.
3. Add render-level presentation-attribute and shorthand rollback combinations.
4. Run focused Marker tests and full test/vet suites when execution is available.


## Increment: nested `use` inheritance and presentation hints

Added render-level coverage for:
- A referenced subtree's nested group resolving its own layered `revert-layer` before its child inherits the computed Marker.
- A longhand Marker presentation attribute surviving an unlayered stylesheet `revert-layer`.
- The Marker shorthand presentation attribute surviving an unlayered stylesheet `revert-layer`.

The tests are committed but have **not** been executed.

## Cascade implementation audit

Compared `markerCascadeProperty` with the generic `stylesheetProperty` / `styleProperty` path in `engine.go`:

- Marker requires a dedicated candidate path because the `marker` shorthand contributes candidates to each of `marker-start`, `marker-mid`, and `marker-end`; the generic property helper resolves one exact property key and does not expand this shorthand.
- Marker explicitly models presentation attributes in a separate low-priority candidate bucket, allowing `revert-layer` to remove an author CSS layer without accidentally removing the SVG presentation hint.
- Marker considers stylesheet and inline declarations together with importance, layer rank, origin, specificity, and declaration order. The generic helper first resolves stylesheet candidates, then applies the inline declaration according to the winning stylesheet importance.
- These are structural differences, not yet demonstrated conformance defects. The new render tests cover the presentation-hint rollback boundary; no production cascade code was changed in this increment.

Potential follow-up: build cross-property conformance fixtures for the shared cascade primitives (importance, layer order, inline style, and rollback) while keeping shorthand expansion and SVG presentation-hint handling explicitly Marker-aware.


## Increment: SVG 1.1 clip CSS-wide keywords and layer rollback

Added `TestMarkerClipCSSWideKeywordsAndLayerRollback` to the existing `marker_test.go`. The grouped computed-style matrix covers:

- Explicit `inherit` taking the parent's computed clip.
- `initial` and `unset` selecting the non-inherited initial value `auto`.
- Author `revert` selecting `auto` rather than exposing the presentation attribute.
- No declaration leaving Marker clip non-inherited.
- `revert-layer` exposing a lower named author layer.
- `revert-layer` exposing the SVG presentation hint only after all author-layer candidates are removed.

The test is committed but has **not** been executed. This is authored/source-reviewed coverage, not runtime acceptance.

## Next steps

1. Run the focused Marker clip cascade test and inspect any failing cascade assumptions.
2. Compare CSS-wide keyword behavior with the shared presentation-property cascade primitives; consolidate only if the property-specific SVG hint semantics remain intact.
3. Continue the SVG 1.1 clip applicability audit for viewport-establishing elements, pattern, and marker without duplicating nested-SVG coverage.
4. Run full Go test/vet suites and independent renderer comparisons when local execution is available.


## Follow-up: remove duplicate SVG 1.1 clip parser declarations

A source audit found that `engine.go` contained two adjacent, identical declarations of `svg11ClipLength`, `svg11ClipRect`, and `parseSVG11ClipValue`. Removed the redundant first block and retained one canonical parser followed by `svg11ClipBounds`. This was a concrete compile-blocking source defect, not a CI-only issue.

**Commit:** `4eb1a5f` on `main`.

Runtime validation has not been performed. Next: run formatting, focused clip/Marker tests, full Go tests, and vet; then continue the SVG 1.1 clip applicability audit.

## Increment: Marker CSS-wide rollback after custom-property substitution

Added two regressions to the existing `marker_test.go` for the computed Marker property path:
- A `var()` substitution that produces `revert-layer` must roll back the layer that supplied the Marker declaration, not the layer that supplied the custom property.
- A failed `var()` substitution computes to `unset` for the inherited Marker property and must not reveal a lower-priority declaration.

This increment verifies the intended hand-off between Marker-specific candidate collection and the shared CSS custom-property/cascade resolver. Tests are committed but have **not** been executed; no runtime or independent-renderer acceptance is claimed.

## Updated next steps

1. Extend the post-substitution rollback matrix to shorthand `marker` declarations and all three longhands.
2. Verify CSS-wide keyword substitution with important declarations and nested/anonymous layers.
3. Continue checking Marker computed-value behavior and rendering through `<use>` and nested referenced groups.
4. Run focused Marker tests, the full Go test/vet suites, and named independent-renderer comparisons when an execution environment is available.

## Increment: computed Marker values with custom-property substitution

Introduced `computedMarkerProperty` as the computed-value entry point for Marker longhands. It passes Marker shorthand and longhand candidates through the shared CSS cascade resolver, substituting `var()` before interpreting CSS-wide keywords while preserving the original candidate's layer and importance metadata.

Regressions now cover both longhand and shorthand declarations where `var()` produces `revert-layer`, and where an unresolved variable makes the winning declaration invalid at computed-value time. The shorthand cases exercise all three Marker longhands. The tests and implementation are committed but have not been executed.

## Updated next steps

1. Audit shorthand value grammar and expansion, including invalid shorthand values and CSS-wide keywords.
2. Cover important declarations, anonymous/nested layers, and interactions between shorthand and longhand declarations.
3. Route actual Marker rendering/computed-style consumers through the computed-value entry point where required, then validate inheritance and `<use>` instances.
4. Run focused Marker tests, the full Go test/vet suites, and independent-renderer comparisons.

### L1821 implementation clarification

The computed-value entry point `computedMarkerProperty` is the existing implementation in `marker.go`, and it already resolves custom properties with fallback scopes while preserving candidate cascade metadata. L1821 adds shorthand-focused regression coverage to that implementation; no duplicate resolver remains in `engine.go`.

## Increment: mixed Marker shorthand and longhand ordering

Added regression coverage for the shared candidate stream when marker is mixed with marker-start, marker-mid, or marker-end. The cases check both declaration orders and inline-style versus stylesheet precedence. Existing cascade ordering is retained: importance, layer order, specificity, rule order, and then declaration order.

No production change was needed for this increment. The tests are committed but have not been executed.

## Updated next steps

1. Cover important shorthand/longhand combinations, including important declarations in named layers and unlayered inline style.
2. Add nested and anonymous layer interactions for Marker shorthand and longhands.
3. Audit invalid shorthand values and CSS-wide keywords against each longhand's computed value.
4. Verify rendered Marker output and use-context/inheritance, then run focused and full Go test/vet suites.

## Increment: important Marker shorthand/longhand interactions

Added tests for mixed shorthand/longhand declarations where importance differs, where both declarations are important, and where named-layer order is reversed for important declarations. The suite also checks named-layer important declarations against unlayered inline important declarations.

The expected ordering follows the important cascade: named layers reverse their declared order, and unlayered important declarations rank below important declarations in named layers. Existing cascade machinery already represents these rules, so no production code change was made. Tests are committed but not executed.

## Updated next steps

1. Cover nested and anonymous layer interactions for important Marker shorthand and longhands.
2. Check important declaration ordering across multiple stylesheet blocks and inline declaration order.
3. Audit invalid shorthand values and CSS-wide keywords across the three longhands.
4. Verify rendered Marker output and use-context/inheritance, then run focused and full Go test/vet suites.

## Increment: important Marker shorthand/longhand interactions

Added tests for mixed shorthand/longhand declarations where importance differs, where both declarations are important, and where named-layer order is reversed for important declarations. The suite also checks named-layer important declarations against unlayered inline important declarations.

The expected ordering follows the important cascade: named layers reverse their declared order, and unlayered important declarations rank below important declarations in named layers. Existing cascade machinery already represents these rules, so no production code change was made. Tests are committed but not executed.

## Updated next steps

1. Cover nested and anonymous layer interactions for important Marker shorthand and longhands.
2. Check important declaration ordering across multiple stylesheet blocks and inline declaration order.
3. Audit invalid shorthand values and CSS-wide keywords across the three longhands.
4. Verify rendered Marker output and use-context/inheritance, then run focused and full Go test/vet suites.

## Increment: nested and anonymous layer coverage

L1824 adds Marker shorthand/longhand regressions for nested named layers and anonymous layers. The cases cover normal layer order, reversed important layer order, parent-versus-child ordering, and layered-versus-unlayered precedence.

The parser constructs hierarchical names for nested layers and unique internal identities for anonymous layers. The tests exercise those identities through the existing Marker cascade candidate stream. No production code change was made; the new tests have not been executed.

## Updated next steps

1. Check layer ordering across multiple stylesheet blocks and repeated declarations of the same named layer.
2. Audit invalid shorthand values and CSS-wide keywords across all three Marker longhands, including revert-layer interactions.
3. Verify rendered Marker output and use-context/inheritance.
4. Run focused and full Go test/vet suites, then compare representative cases with an independent browser renderer.

## Increment: cascade across multiple stylesheet elements

L1825 covers the cascade when declarations are split across separate SVG style elements. Tests exercise unlayered source order, named-layer order shared across style elements, repeated named-layer merging, Important layer precedence, inline Important comparisons, and shorthand/longhand source order.

The source audit shows style elements are traversed in document order and share the layer registry during collection. Repeated named layers retain the same identity and their original layer order. No production code change was indicated by this audit. The new regressions are committed but not executed.

## Updated next steps

1. Audit invalid Marker shorthand values and CSS-wide keywords across all three longhands, including revert-layer interactions.
2. Cover declaration-list edge cases: duplicate properties, comments, whitespace, escaped identifiers, and !important parsing.
3. Verify rendered Marker output and use-context/inheritance.
4. Run focused and full Go test/vet suites, then compare representative cases with an independent browser renderer.

## Increment: Marker specified-value grammar and invalid declarations (L1826)

Marker declarations now pass a shared specified-value grammar check before entering the cascade candidate stream. The accepted forms are none, CSS-wide keywords, var()-deferred values, and URL references without trailing tokens. Invalid static declarations are discarded before importance and layer precedence are compared. This prevents an invalid higher-priority declaration from suppressing a lower valid declaration.

Custom-property substitution remains a computed-value operation: a winning var() that becomes invalid computes as unset and does not cause the cascade to retry a lower declaration. Regression tests cover shorthand/longhand, important, inline, URL, CSS-wide, and deferred-substitution cases. Runtime execution remains pending.

## Increment: Marker var() token boundaries and shorthand CSS-wide expansion (L1827)

The Marker specified-value gate now accepts var() only when the function token occupies the complete value, its parentheses are balanced, and its first argument decodes to a custom-property name. Values such as an identifier ending in var(), a valid var() followed by extra tokens, or an empty var() function are rejected before cascade selection. URL forms with quoted fragment references and surrounding CSS whitespace are included in the grammar regressions.

The shorthand's CSS-wide keywords are tested against all three longhands so that inherit, unset, initial, revert, and revert-layer have consistent expansion semantics. Runtime execution and independent-renderer comparison are still pending.
- Additional boundary check: empty custom-property names such as `var(--)` are rejected; regression coverage includes this malformed reference.

## Increment L1828 — Nested var() fallback and cycles

Marker computed values use the shared CSS custom-property resolver. The resolver recursively substitutes nested fallback functions, tracks custom-property dependency cycles, and uses a fallback when the referenced value is unresolved or cyclic. Marker-specific regression cases now exercise nested custom-property fallbacks, nested fallback expressions, and cyclic references. No production resolver change was required based on this source audit. Runtime execution remains pending.

## Increment L1829 — Marker URL and fragment decoding boundaries

Marker URL references use the shared `parseCSSURLFunction` and `parseGradientReference` path. The parser decodes CSS escapes while tokenizing the URL, then percent-decodes local fragment identifiers as UTF-8 while preserving literal plus signs. Marker-specific regressions now cover quoted and whitespace-surrounded URL forms, CSS hex escapes, encoded Unicode and slash characters, malformed percent escapes, invalid UTF-8, empty and external references, trailing tokens, and unterminated quotes. A render-level test exercises lookup of a percent-encoded Unicode Marker ID. No duplicate URL parser was added.


## Increment: nested cascade layer order correction

The nested-layer order audit exposed a shared cascade defect: the layer registry was flattened parent-first, making nested sublayers outrank direct parent declarations for normal importance. The layer tree is now flattened with an iterative post-order traversal. This places each parent after its descendants in normal layer order; the existing important-rank inversion consequently places nested important declarations before direct parent important declarations. Sibling order and reopened named-layer identity remain unchanged. The fix is committed as `192f28e370ca1ac619743dcc1129b1284c35ea16`. Runtime tests have not been executed; focused and adjacent regressions remain pending.


## Increment: Marker presentation hint separated from author revert-layer rollback

Marker overflow no longer inserts the SVG presentation attribute into the author cascade candidate stream as a synthetic named layer. Author stylesheet and inline declarations are resolved first, including repeated `revert-layer` rollback; only after those candidates are exhausted does the property fall back to the presentation attribute, then the SVG UA marker default. Invalid presentation values continue to use the property's initial value. Commit: `740433c33e1c86c7114ca7dd65ded3a6ecf55ddc`. Runtime validation remains pending.


## Increment: inherited Marker overflow computed on non-rendering ancestors

Marker `overflow:inherit` now resolves the parent's author cascade directly through the shared candidate collector. This avoids filtering stylesheet declarations on non-rendering containers such as `<defs>` solely because they are not SVG graphics elements. The resolver handles invalid values and CSS-wide rollback. Commit: `512642ceab47af1924532a15f36d320f5c5a0a26`. Runtime validation pending; direct stylesheet/inline visible cases remain open.


## Increment: visible Marker overflow bypasses nested viewport compositor

For visible/auto Marker overflow, render the effect group directly using the precomputed Marker content matrix (viewBox, preserveAspectRatio, refX/refY), while retaining Marker viewport dimensions/origin in the render budget for percentage resolution. Hidden/scroll still use the synthetic SVG viewport clipping path. Commit: `d207a8a79011a34e4c78b1b5ab9a969b5adcb6f0`. Runtime validation pending.


## Increment: hidden Marker overflow restores intermediate viewport clipping

Hidden/scroll synthetic Marker SVG now leaves the generic nested-SVG viewport clip enabled (`deferNestedSVGViewportClip=false`), restoring clipping on the intermediate surface before final compositing. Visible/auto retains its direct content-render path. Commit: `26d90998471400ec5bcc286b36119d992f2b9f76`. Runtime validation pending.


## Increment: userSpaceOnUse Mask supports marker-only hosts

Mask preflight now requires a nonzero target geometry bbox only for default/objectBoundingBox units. A userSpaceOnUse Mask can process a host whose own geometry is zero-area while its Marker instances paint visible output. Commit: `517a651f3832bcfe1b7f0dfc6a6d29e905e854aa`. Runtime validation pending.


## Increment: Marker-local Pattern phase

Marker child trees now render in the precomputed Marker content coordinate frame for both visible and clipped overflow. Hidden/scroll clipping remains in the final viewport compositor, avoiding a second nested-SVG viewBox mapping that shifted userSpaceOnUse Pattern phase. Commits: `ce0bcb413a28b62db2dba14880d91ef7fb500c43`, `ee7f6ff70afec003f3e14337cb19758c6d3ee2ca`. Runtime validation pending.


## Increment L1830 — Marker presentation-attribute revert-layer alpha oracle

The reported `A=0x70` sample was caused by the test sampling the lower diagonal edge of its triangular Marker path, not by partial opacity in the resolved presentation attribute. Both the longhand and shorthand presentation-attribute rollback tests now sample a strictly interior pixel. During this investigation an earlier test-only commit was found to have truncated `marker_test.go`; the full 15,126-line parent version was restored before applying the oracle correction. Runtime verification remains pending.


## Increment L1831 — Marker computed-value validity after custom-property substitution

A complete `var()` is valid at specified-value time even when its substituted token stream is not a valid Marker reference. `computedMarkerProperty` now applies the Marker reference grammar to the computed result before CSS-wide keyword handling. Invalid computed values use inherited (`unset`) behavior; valid `initial`, `inherit`, `unset`, `revert`, and `revert-layer` semantics remain on their existing paths. Runtime verification pending.


## Increment L1832 — Marker refX/refY viewBox fixture sample

The reported black `A=0x80` at `(22,10)` is the host path stroke, outside the Marker content rectangle. The fixture maps a 100×50 viewBox into a 10×10 Marker viewport with non-uniform scale; the center reference point maps to `(5,5)`, placing the red content at host bounds `(25,5)`–`(35,15)` around endpoint `(30,10)`. Updated the sample to `(27,10)` inside the Marker rectangle. No renderer transform change was justified by this failure. Runtime verification pending.


## Increment L1833 — Marker reference-point mapping

Marker `refX`/`refY` values are expressed in Marker viewBox user coordinates when a viewBox is present. To align that point with the host vertex, map it through the viewBox transform, including the non-zero viewBox origin and `preserveAspectRatio` meet/slice alignment offset, before applying the translation. The viewport clip must use the same mapped point as the content transform. Implemented shared `markerReferencePointInViewport` and routed both transforms through it. Runtime verification pending.


### Follow-up: percentage and keyword coordinates include viewBox origin

The non-square regression compares `50%` / `center` with explicit viewBox-space values. For `viewBox="10 20 40 20"`, the center is `(30,30)`, not `(20,10)`. Percentage and edge/center keyword values therefore add the viewBox min coordinate before the common preserveAspectRatio mapping; explicit lengths are already absolute viewBox coordinates. Implemented in commit `458a2e0f3fe9f5584aee90b3478fffa0ce08372a`.


## Increment L1834 — Marker reference translation composition

The Marker content matrix already contains the viewBox scale and preserveAspectRatio alignment. Appending a translation expressed in viewport coordinates causes that translation to be transformed again. Content placement now composes `translate(-refX,-refY)` in viewBox user coordinates, while the viewport clip continues to use the separately mapped viewport-space reference point. Commit `9724a758fdc7d7ccb4fabeb60969731dc3b1439e`. Runtime verification pending.


## Increment L1835 — Share the Marker viewBox mapping

Viewport clipping previously recalculated viewBox scale and preserveAspectRatio offsets separately from content painting. The duplicate calculations risked disagreement at alignment edges. `markerReferencePointInViewport` now transforms the reference point through `nestedSVGViewportMatrix`, exactly the mapping used for Marker content. Commit `22e3264462ba33aab1ddeba4559471e0751b1d2e`. Runtime verification pending.


## Increment L1836 — Reference anchoring with a non-zero viewBox origin

The content transform previously composed `viewBoxMatrix * translate(-refX,-refY)`. That does not cancel the viewBox origin translation: for a non-zero origin the reference point remains displaced. The correct composition maps the reference point first, then applies `translate(-mappedRef)` in viewport coordinates before the viewBox mapping. Content painting and viewport clipping now share the same mapped reference point. Commit `a0fbae437f5b0b9ba0aa329244408943b851e86e`. Runtime verification pending.


## Increment L1837 — Shared Marker URL tokenizer test fixture

The quoted URL test had invalid XML: a double-quoted CSS URL was placed inside a double-quoted XML attribute without escaping. The test now uses single quotes for the outer XML attribute, matching the valid pattern used by the ClipPath counterpart. The CSS input remains `URL( "#tip" )`; production tokenizer code was not changed. Commit `1ce046e9271f72a7735a79dc4786d22a3d6233d8`. Runtime verification pending.


## Increment L1838 — Marker root effect custom-property scope

Marker root effects are applied through a detached synthetic `<g>` so they composite over the complete Marker child list. Copying raw `clip-path`, `mask`, and `filter` declarations onto that node loses access to custom properties declared on the original Marker. Resolve each selected value with `resolveCSSCustomPropertiesWithFallbacks` against the original Marker and its computed fallback scopes before detaching it. Invalid substitution maps to `none`. Commit `bed360259c94d393e5bc896c176ef99b61649d6e`. Runtime verification pending.
