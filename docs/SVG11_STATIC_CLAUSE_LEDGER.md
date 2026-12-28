# SVG 1.1 Static-Rendering Clause Ledger

> Audit snapshot: 2026-12-17. Baseline: SVG 1.1 Second Edition. Profile: deterministic static rendering to raster using the repository's pure-Go implementation. This is an initial mapped slice, **not the complete denominator** and not a conformance claim.

## Evidence policy

The status below is deliberately conservative. The repository's Go tests have not been executed in the current work session, so existing tests are recorded as **Authored — unverified**. A test's existence does not establish normative correctness. No independent renderer comparison is claimed by this ledger.

| Evidence state | Meaning |
|---|---|
| Unassessed | Clause not yet reviewed against source and tests. |
| Unsupported (intentional) | Explicitly excluded from this static-rendering profile. |
| Unsupported (gap) | Applicable behavior is not implemented. |
| Implemented — source only | A plausible implementation path is identified, but focused evidence is insufficient. |
| Authored — unverified | Related regression tests exist but have not been executed. |
| Executed — local | Focused tests pass in a recorded local environment. |
| Compared — independent | Output compared with a named independent renderer/version and recorded tolerance. |
| Accepted | Normative review, implementation, boundaries, execution, and required comparison are complete. |

## Initial mapped requirements

| ID | SVG 1.1 Second Edition area | Atomic behavior under review | Implementation path | Existing regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| DOC-001 | §5.1, §5.2 | XML document must be well-formed; malformed/truncated markup is rejected | `parseSVG` in `engine.go` | `xml_test.go`: malformed/truncated XML, mismatched tags, missing root | Authored — unverified | Verify complete document grammar and XML parser edge cases against XML 1.0 requirements applicable to SVG |
| DOC-002 | §5.1, §5.2 | SVG namespace identity is distinguished from foreign namespaces | `parseSVG`, `resolveRawXMLName` in `engine.go` | `xml_test.go`: explicit SVG namespace, foreign root/descendants, prefix scopes | Authored — unverified | Audit namespace defaulting and prefix undeclaration against Namespaces in XML |
| DOC-003 | §5.1 | Namespace declarations are not exposed as ordinary SVG attributes | `parseSVG` in `engine.go` | `TestParseSVGDoesNotExposeNamespaceDeclarationsAsAttributes` | Authored — unverified | Confirm all namespace declaration forms and reserved bindings |
| DOC-004 | §5.1 | Namespaced `xlink:href` remains distinct and available for legacy reference fallback | `parseSVG` attribute normalization in `engine.go` | `xml_test.go`: SVG2/XLink href separation, foreign namespace non-aliasing; `xlink_href_namespace_test.go` | Authored — unverified | Audit precedence when both href forms occur and element-specific reference rules |
| DOC-005 | §5.1 | XML character data and attribute values obey XML 1.0 character constraints | `isValidXML10String`, `parseSVG` in `engine.go` | `xml_test.go`: forbidden characters, legal non-ASCII, entity/character references | Authored — unverified | Check full XML 1.0 Fifth Edition character and reference conformance |
| DOC-006 | §5.1 | Structural input limits reject over-depth, over-count, and over-wide elements | `parseSVG`; `maxSVGElementDepth`, `maxSVGElementCount`, `maxSVGAttributesPerElement` in `engine.go` | `xml_test.go`: depth/element/attribute boundary cases; `parser_limits_test.go` | Authored — unverified | Limits are implementation security policy, not SVG conformance requirements; verify exact boundary and fail-closed behavior |
| VP-001 | §7.5 | A valid viewBox supplies user-space origin and extents | `parseViewBox`, `renderTreeWithBudget` in `engine.go` | `viewbox_parser_test.go`; `svg2image_test.go`: root intrinsic sizing/viewBox cases | Authored — unverified | Audit numeric grammar, negative/zero extents, and exact viewBox-to-viewport transform |
| VP-002 | §7.5 | Malformed viewBox values are rejected; negative extents follow the selected SVG 1.1 profile's normative behavior | `parseViewBox` in `engine.go` | `TestParseViewBoxRejectsMalformedValues`, `TestParseViewBoxNegativeExtentIsAbsent` | Authored — unverified | Reconcile negative-extent handling with SVG 1.1 Second Edition text; current code comment also references SVG 2 and must not be assumed to settle SVG 1.1 |
| VP-003 | §7.6 | preserveAspectRatio defaults to xMidYMid meet and supports alignment/meet/slice/none mapping | `computedPreserveAspectRatio`, `parsePreserveAspectRatio`, `renderTreeWithBudget` in `engine.go` | `viewbox_parser_test.go`: defaults, valid/invalid grammar and meet/slice/none viewport matrices; `svg2image_test.go`: preserveAspectRatio rendering | Authored — unverified | Check all nine alignments, slice clipping, nested viewport behavior, and defaulting |
| VP-004 | §7.7 | Transform lists parse and compose supported SVG transform functions in defined order | `parseTransformList` in `transform.go`; `nodeTransform` in `engine.go` | `transform_test.go`, `svg2image_test.go`: nested affine transforms | Authored — unverified | Audit matrix multiplication order, transform grammar, and transform application to each applicable element |
| VP-005 | §7.4–§7.6 | Nested SVG establishes a new viewport and applies viewBox/preserveAspectRatio mapping | `renderTreeWithBudget` and nested SVG rendering in `engine.go` | `engine_viewport_test.go`, `nested_test.go`, `use_test.go` | Authored — unverified | Finish overflow, percentage basis, viewport restoration, and independent pixel comparison |
| GEO-001 | §8.3 | Path data requires an initial moveto and recognizes the supported command grammar | `tokenizePath`, `parsePathWithTolerance` in `path.go` | `path_parser_test.go`: initial moveto, command arity, token grammar | Authored — unverified | Verify every SVG 1.1 path command, repeated parameter groups, separator grammar, and error handling |
| GEO-002 | §8.3 | Relative and absolute path commands update current/subpath points correctly | `parsePathWithTolerance` in `path.go` | `path_parser_test.go`: relative moveto, repeated pairs, closepath state | Authored — unverified | Complete command-by-command normative cross-check |
| GEO-003 | §8.3 | Smooth cubic/quadratic commands reflect only the compatible preceding control point | `parsePathWithTolerance` in `path.go` | `path_parser_test.go`: smooth curve reflection and state reset tests | Authored — unverified | Check all command transitions and degenerate control-point cases |
| GEO-004 | §8.3 | Arc flags, radii correction, rotation, and endpoint handling follow elliptical-arc rules | `tokenizePath`, arc conversion/bounds helpers in `path.go` | `path_parser_test.go`: compact flags, degenerate arcs, radii and endpoint cases | Authored — unverified | Compare all large-arc/sweep combinations and numerical boundary cases with normative algorithm |
| GEO-005 | §9.2 | Rectangle dimensions and corner radii follow rect geometry rules | rectangle rendering in `engine.go`; `roundedRectPath` in `rounded_rect.go` | `rounded_rect_test.go`; `svg2image_test.go`: primitive shapes | Authored — unverified | Audit omitted/one-axis/negative/zero radius and non-positive width/height semantics |
| GEO-006 | §9.3–§9.4 | Circle and ellipse geometry use their specified center/radius values | primitive geometry in `engine.go` | `svg2image_test.go`: `TestPrimitiveShapes`, `TestRotatedEllipse`; `geometry_bounds_test.go` | Authored — unverified | Audit negative radii, zero radii, invalid lengths, and transform/bounds consistency |
| GEO-007 | §9.5 | Line geometry and its default fill/stroke behavior follow line semantics | line rendering in `engine.go` | `svg2image_test.go`: primitive shapes and stroke cases; `stroke_test.go` | Authored — unverified | Verify line fill behavior, zero-length line, markers, and cap interactions |
| GEO-008 | §9.6 | Polyline and polygon point lists produce open/closed geometry respectively | primitive geometry in `engine.go` | `svg2image_test.go`: primitive shapes; `stroke_test.go`; `geometry_bounds_test.go` | Authored — unverified | Audit points grammar, insufficient point counts, fill closure, and malformed coordinate lists |
| LEN-001 | §7.10 | Supported absolute CSS physical lengths convert at 96 CSS px per inch | `number` and SVG length helpers in `engine.go` | `length_units_test.go` | Authored — unverified | Distinguish SVG 1.1 unit grammar from CSS additions and document unit coverage precisely |

## Initial source/test mapping notes

- `svg2image.go` owns public byte/reader rendering and encoding APIs, input/output budgets, root intrinsic sizing, and output surface creation.
- `engine.go` owns XML-to-node parsing, style computation, root/nested viewport setup, and traversal/render dispatch.
- `path.go` owns path tokenization, command interpretation, curve/arc geometry, and bounded flattening.
- `transform.go` owns transform-list grammar and affine transform construction.
- `rounded_rect.go` owns rounded-rectangle path construction; primitive dispatch remains in `engine.go`.
- Test files are consolidated by module: XML in `xml_test.go`, path grammar in `path_parser_test.go`, viewport parsing/mapping in `viewbox_parser_test.go` and `engine_viewport_test.go`, basic render behavior in `svg2image_test.go`.

## Explicit profile exclusions (initial)

Animation timelines, scripting, event handling, DOM interaction, external document/network loading, and implicit external filesystem access are outside the deterministic static-rendering profile. This list is provisional until every SVG 1.1 chapter is audited. Accessibility and descriptive metadata require separate classification: non-rendering semantics must not be silently counted as rendering support.

## Remaining S0 work

1. Audit styling/presentation and CSS integration (Chapter 6) at property/behavior level.
2. Expand viewport/coordinate-system clauses, including nested viewport overflow and percentage resolution.
3. Audit path and basic-shape clauses against the normative grammar and invalid-value handling.
4. Add stroke/fill/marker clauses and cross-feature composition.
5. Add clipping, masking, paint servers, filters, images, and external-resource security rows.
6. Reconcile SVG 1.1 normative wording with any SVG 2 behavior currently implemented; keep edition-specific differences separate.
7. Do not compute a percentage from this partial slice.


## Chapter 6 — Styling and presentation: initial mapping (L912)

| ID | SVG 1.1 Second Edition area | Atomic behavior under review | Implementation path | Existing regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| STYLE-001 | §6.3, §6.4 | Presentation attributes contribute presentation hints to the style model, subject to element applicability | `svgPresentationAttributeApplies`, `styleProperty` in `engine.go` | `paint_test.go`: presentation-attribute and cascade cases; `marker_test.go`: presentation-attribute rollback cases | Authored — unverified | The current eligibility matrix is explicitly documented as SVG 2 §6.6; build a separate SVG 1.1 mapping rather than treating the SVG 2 whitelist as proof |
| STYLE-002 | §6.3 | Inline style declarations are parsed and participate in author cascade | `cssDeclarationValue`, `styleProperty`, `styleFor` in `engine.go` | `paint_test.go`: inline style/inheritance, L914 declaration recovery/duplicate order, L915 importance/source order; `visibility_test.go`: style-attribute visibility | Authored — unverified | No general shorthand expansion stage is present in `styleFor`; shorthand-derived longhands remain explicit gaps where applicable to the SVG 1.1 static profile |
| STYLE-003 | §6.4 | Embedded style rules select elements and apply declarations with specificity and source order | `collectCSSRules`, `matchCSSSelector`, `stylesheetProperty` in `engine.go` | `color_test.go`: selector/specificity matrix, L917 stylesheet recovery, L918 all-or-nothing invalid selector-list regression, L919 namespace-prefix validation, L920 XML case-sensitive type selector | Authored — unverified | Continue namespace-qualified local-name/wildcard/empty-namespace matching audit; namespace selector behavior requires separate baseline classification |
| STYLE-004 | §6.3–§6.4 | Cascaded property values resolve presentation hints, stylesheet rules, inline declarations, importance, and specificity | `styleProperty`, `stylesheetPropertyExcludingLayers` in `engine.go` | `paint_test.go`, `color_test.go`, `marker_test.go`: cascade, important, source-order and shorthand/longhand cases | Authored — unverified | Audit full origin/layer behavior separately; cascade layers and revert-layer are modern CSS extensions, not baseline SVG 1.1 requirements |
| STYLE-005 | §6.1, §6.2 | Inherited presentation properties propagate computed values through the SVG element tree | `styleFor` in `engine.go` | `paint_test.go`: inherited fill/stroke/currentColor; `visibility_test.go`: visibility inheritance; `marker_test.go`: marker inheritance | Authored — unverified | Build a property-by-property inheritance/initial-value table; do not infer all properties from shared style copying |
| STYLE-006 | §6.1 | display:none suppresses the element and its descendants; visibility is inherited and may be overridden | traversal/render dispatch and `styleFor` in `engine.go` | `visibility_test.go`: `TestDisplayNoneSuppressesElementAndDescendants`, `TestVisibilityIsInheritedButCanBeOverridden`, `TestVisibilityCanBeSetThroughStyleAttribute` | Authored — unverified | Audit display and visibility behavior for resource elements, referenced subtrees, and nested SVG |
| STYLE-007 | §11.2, §11.3 | fill/stroke paint values and currentColor resolve to the appropriate computed paint/color | `styleFor`, `parsePaintColor`, `resolveSVGPaint` in `engine.go` / `paint.go` | `paint_test.go`: fill/stroke fallback, currentColor, initial/inherit and invalid-at-computed-value behavior; `context_paint_test.go` | Authored — unverified | SVG 1.1 paint grammar and fallback semantics need clause-by-clause audit; context-fill/context-stroke are tracked as SVG 2 extensions |
| STYLE-008 | §7. opacity/presentation semantics; §6 cascade | Element/group opacity is applied at the appropriate compositing boundary rather than multiplied independently into descendants | `styleFor`, group/root layer composition in `engine.go` | `group_opacity_test.go`, `surface_compositing_test.go` | Authored — unverified | Confirm SVG 1.1 opacity group isolation and interaction with clipping, masks, and filters |
| EXT-CSS-001 | SVG 2 / modern CSS extension | CSS custom properties and var() substitution, including fallback/cycle behavior | `cssCustomPropertyValue`, `resolveCSSVariablesWithStack` in `engine.go` | `color_test.go`, `paint_test.go`, `marker_test.go` | Authored — unverified; extension ledger only | Keep outside SVG 1.1 denominator; verify CSS Variables grammar and scope independently |
| EXT-CSS-002 | modern CSS cascade extension | Cascade layers and revert-layer behavior | `collectCSSRules`, `stylesheetPropertyExcludingLayers` in `engine.go` | `color_test.go`, `marker_test.go`: layer ordering and rollback cases | Authored — unverified; extension ledger only | Keep outside SVG 1.1 denominator; document supported subset and avoid counting layer tests as SVG 1.1 requirements |

### Chapter 6 mapping notes

- Embedded style rules are parsed from the SVG document tree; external stylesheets are not fetched and remain outside the resource profile.
- The implementation includes a substantial modern CSS selector/cascade surface. This must be partitioned into baseline SVG 1.1 requirements versus later CSS/SVG extensions before coverage counting.
- The existing style model copies parent state and then computes selected properties in `styleFor`; this is not sufficient evidence that every property has the correct inherited/initial behavior. A per-property table remains required.
- All listed test evidence remains **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## L913 — Presentation-property inheritance and initial-value matrix (2026-12-17)

Audited the supported computed-style paths in `styleFor` and the initial style seed in `inheritedSVGStyleForNode`. Added two consolidated regressions to the existing `paint_test.go`:

- `TestSVGPresentationPropertiesInheritComputedValues` checks inherited fill/stroke/currentColor, stroke geometry, opacity subproperties, fill/clip rules, dash pattern, visibility, font size, and filter color interpolation. It also asserts that group opacity and vector-effect/non-scaling-stroke do not inherit.
- `TestSVGPresentationPropertiesInitialValueMatrix` checks explicit `initial` for the same implemented property families.

### Audited property matrix (source review; not a complete CSS property inventory)

| Property | Inherited | Initial value represented by implementation | Source/evidence note |
|---|---:|---|---|
| fill | yes | black | `styleFor`; paint tests |
| stroke | yes | none | `styleFor`; paint tests |
| color | yes | black | `styleFor`; currentColor tests |
| stroke-width | yes | 1 | `styleFor`; stroke tests |
| fill-opacity / stroke-opacity | yes | 1 / 1 | `styleFor`; paint tests |
| fill-rule / clip-rule | yes | nonzero / nonzero | `styleFor`; path/clip tests |
| stroke-linecap / stroke-linejoin | yes | butt / miter | `styleFor`; stroke tests |
| stroke-miterlimit | yes | 4 | `styleFor`; stroke tests |
| stroke-dasharray / stroke-dashoffset | yes | none / 0 | `styleFor`; stroke tests |
| visibility | yes | visible | `styleFor`; visibility tests |
| font-size | yes | medium (renderer seed: 16 CSS px) | `styleFor`; text tests |
| color-interpolation-filters | yes | linearRGB | `styleFor`; filter tests |
| opacity | no | 1 | reset before per-node computation; group compositing |
| vector-effect | no | none | reset before per-node computation; SVG 2 extension |
| marker-start/mid/end | yes | none (empty reference) | computed marker helper; SVG 1.1 marker properties |
| mask-type | yes | luminance | SVG 2 / Masking extension; not counted as SVG 1.1 baseline |

The matrix records implementation behavior, not proof that every listed property is fully conformant. Shorthand expansion, malformed declaration recovery, unsupported property handling, percentage/unit bases, and CSS-wide keyword behavior still require clause-specific review. In particular, the repository supports modern CSS extensions; these must remain outside the SVG 1.1 denominator unless separately justified by the selected baseline.

Status: **Authored — unverified**. The two new tests are committed but have not been executed, formatted, compiled, vetted, or compared with an independent renderer in this environment. No production behavior was changed because this audit has not yet demonstrated a normative mismatch.

Next L914: audit declaration parsing and cascade recovery against the SVG 1.1/CSS profile. Trace duplicate declarations, malformed declarations, !important, shorthand/longhand interactions, and unsupported selectors from tokenization through winner selection; separate modern cascade layers/revert-layer and custom-property extensions. Add only the missing bounded regressions to existing `paint_test.go` / `color_test.go`.

## L914 — CSS declaration recovery evidence (2026-12-17)

The Chapter 6 declaration/cascade audit now has focused implementation evidence in the existing `paint_test.go`:

- `TestCSSDeclarationParsingRecoveryAndDuplicateOrder`: malformed declaration recovery, unknown/empty property skipping, and last-valid-declaration source order.
- `TestCSSImportantDeclarationPriorityAndSourceOrder`: important-over-normal precedence, equal-importance source order, malformed priority suffix rejection, whitespace after `!`, and CSS-escaped `important` token recognition.

Implementation path: `splitCSSDeclarations`, `splitCSSPropertyValue`, `decodeCSSPropertyName`, `stripCSSImportantDeclaration`, `cssDeclarationValue`, `collectCSSRules`, and `styleProperty` in `engine.go`.

Evidence state: **Authored — unverified**. These cases have not been executed locally or compared against an independent browser/renderer. They do not close the broader CSS/SVG 1.1 styling rows. Presentation-hint versus author-origin precedence, shorthand/longhand coverage beyond marker, and the normative element-applicability crosswalk remain open.

## L915 — Presentation hints and author cascade precedence (2026-12-17)

Added the consolidated `TestSVGPresentationHintStylesheetAndInlineCascade` table to the existing `paint_test.go`. It covers six cascade cases: stylesheet over presentation attribute; inline normal style over normal stylesheet; stylesheet `!important` over normal inline style; class selector over type selector; ID selector over class selector; and later source order for equal-specificity rules.

This complements the existing invalid-at-computed-value and inheritance regressions (`TestStrokeInvalidAtComputedValueUsesInheritedValue`, `TestColorCustomPropertyComputedValueCascade`) and the L914 declaration-token tests. The focused cases exercise rendering through `Render`, rather than only testing helper functions. No production code changed because the source audit did not isolate a normative implementation defect.

Evidence state: **Authored — unverified**. The test file and documentation update are committed, but Go execution, formatting, compilation, vet, and independent renderer comparison have not been performed. This is not a closure of CSS cascade conformance: namespace-qualified selectors, selector grammar boundaries, element/property applicability, shorthand expansion beyond marker, and full normative origin/layer behavior remain open.

Next L916:
1. Audit selector tokenization and matching against the chosen SVG 1.1 embedded-CSS profile: type, universal, ID, class, attribute selectors, descendant/child combinators, grouping, escapes, and malformed-selector recovery.
2. Explicitly test SVG namespace handling and avoid treating unsupported namespace syntax as a successful match.
3. Keep modern selectors and cascade-layer extensions separately classified from the SVG 1.1 baseline.
4. Extend existing `paint_test.go` selector tables only where a concrete gap is found; keep tests for the same selector module together.

## L916 — Embedded stylesheet selector matching (2026-12-17)

Added `TestSVGStylesheetSelectorMatching` to the existing `paint_test.go` as one table-driven suite. The 13 authored cases cover type and universal selectors; combined ID/class matching; exact, token, and prefix attribute selectors; descendant and child combinators; adjacent and general sibling combinators; escaped class identifiers; selector-list grouping; and an SVG namespace-qualified type selector using `@namespace`.

These tests exercise the selector path through stylesheet collection and rendering rather than invoking parser helpers directly. The existing implementation paths reviewed include `parseCSSSelector`, `matchCSSSelector`, `matchCSSCompound`, `matchCSSAttribute`, `resolveCSSNamespaceSelectors`, `cssSpecificity`, and `collectCSSRules`.

Evidence state: **Authored — unverified**. The tests have not been run, formatted, compiled, vetted, or compared against a browser/reference renderer. The table demonstrates intended cases only; it does not establish full Selectors Level 3/4 or SVG 1.1 CSS conformance. Pseudo-class applicability, namespace edge cases, malformed-selector recovery, and full attribute-selector flag semantics remain open.

Next L917:
1. Audit pseudo-class matching and structural position semantics (`:root`, `:empty`, child/type position, `:first-child`, `:last-child`, `:only-child`, `:nth-*`, and supported negation/list forms).
2. Check selector-list invalidation and unsupported pseudo behavior separately from syntactically invalid selectors.
3. Verify namespace behavior for default, empty, wildcard, and prefixed namespaces, including attributes versus element names.
4. Extend the existing `paint_test.go` selector suite only with verified gaps; keep selector cases consolidated.

## L917 — Structural pseudo-class character-data semantics (2026-12-17)

Auditing the existing structural pseudo-class implementation found a concrete `:empty` defect: it used `strings.TrimSpace(n.text) == ""`, which treats whitespace-only character data as absent. CSS `:empty` counts character data even when it consists entirely of whitespace; comments do not count. In addition, the XML parser previously retained character data only for `<style>` elements, so the selector engine lacked the information needed to implement this distinction.

Production fix in `engine.go`:
- Added `svgNode.hasText` to preserve the presence of character data independently of the style-text buffer.
- Marked the flag for every non-empty XML character-data token while retaining the existing `<style>` text accumulation.
- Changed `:empty` to require zero element children and no character-data token. XML comments remain ignored.

Added `TestCSSStructuralPseudoClassEmptyCharacterData` to the existing `paint_test.go` with five parser-backed cases: empty element, whitespace-only character data, non-whitespace character data, comment-only content, and an element child.

Evidence state: **Authored — unverified**. No local Go test, formatting, compile, vet, or reference-renderer execution is claimed. The fix is narrowly scoped to character-data presence; broader structural pseudo-class behavior remains to be audited.

Next L918:
1. Add table-driven structural pseudo-class coverage for `:root`, first/last/only child, first/last-of-type, and `:nth-*` positions.
2. Audit `:nth-child(... of selector-list)` filtering and malformed formula recovery against the supported selector baseline.
3. Verify `:not()`, `:is()`, and `:where()` matching and specificity behavior, distinguishing legacy SVG 1.1 baseline from later selector extensions.
4. Keep the tests consolidated in `paint_test.go` and document unsupported selector features explicitly.

## L918 — Namespace-aware structural type positions (2026-12-17)

The structural selector audit found that `cssNthPosition(..., ofType=true)` compared sibling elements by local name only. XML element type identity includes both namespace URI and local name, so a foreign-namespace `<foreign:rect>` must not affect the `:first-of-type`, `:last-of-type`, or `:nth-of-type()` positions of SVG `<rect>` siblings (and vice versa).

Production fix in `engine.go`: type-position filtering now compares both `svgNode.name` and `svgNode.namespaceURI`.

Added `TestCSSOfTypePseudoClassesRespectNamespaces` to the existing `paint_test.go`. It parses an SVG group containing two SVG-namespace `rect` elements separated by a foreign-namespace `rect`, then checks first/last-of-type and nth-of-type positions for both expanded names.

Evidence state: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or browser/reference comparison are claimed. Other structural pseudo-class and nth-filter semantics remain to be validated.

Next L919:
1. Add a consolidated structural-pseudo test matrix for root/first/last/only-child and first/last-of-type across mixed namespaces.
2. Exercise nth-child and nth-last-child with odd/even, positive and negative An+B, and `of selector-list` filtering.
3. Audit overflow and malformed An+B parsing; invalid expressions must not accidentally match.
4. Verify `:not()`, `:is()`, and `:where()` matching, forgiving selector-list behavior, and specificity in cascade tests.

## L919 — Filtered nth positions and overflow-safe arithmetic (2026-12-17)

The structural selector audit found two issues in nth-position handling. First, the reverse `*-of-type` count used by `:last-of-type` and `:nth-last-of-type()` still compared only local names, despite the forward scan having been corrected in L918. It now compares namespace URI and local name consistently. Second, `cssNthMatches` used signed subtraction and division directly; extreme valid An+B coefficients/offsets could overflow and produce an incorrect match. The predicate now uses direction-aware unsigned differences and computes the magnitude of a negative coefficient without negating the minimum signed integer.

Added tests to the existing `paint_test.go`: `TestCSSNthChildFilteredPositionsAndArithmetic` covers filtered `nth-child`/`nth-last-child`, selector-list filters, odd/even positions, malformed formulas, and signed integer boundaries. `TestCSSBasicStructuralPseudoClassPositions` covers `:root`, first/last/only-child, and first/last-of-type.

Evidence state: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent browser comparison are claimed.

Next L920:
1. Audit `:not()`, `:is()`, and `:where()` selector-list matching, invalid-branch handling, and specificity.
2. Add focused cascade tests proving `:where()` contributes zero specificity and `:is()`/`:not()` use the maximum valid argument specificity.
3. Verify malformed selector-list behavior against the intended static CSS baseline; keep unsupported dynamic/state pseudo-classes explicitly classified.

## L920 — Functional selector-list matching and specificity (2026-12-17)

Audited the existing `:not()`, `:is()`, and `:where()` implementation. The selector matcher evaluates each argument selector against the candidate element; invalid branches naturally fail matching. Specificity handling distinguishes forgiving lists (`:is()` and `:where()`) from the unforgiving `:not()` list. `:is()` contributes the maximum valid argument specificity, `:not()` contributes the maximum argument specificity only when its complete list is valid, and `:where()` contributes zero while still validating that at least one valid argument exists.

Added five cascade regression cases to `TestSVGStylesheetSelectorMatching` in `paint_test.go`: zero specificity for `:where()`, maximum argument specificity for `:is()` and `:not()`, invalid-branch recovery for `:is()`, and rejection of an unforgiving invalid `:not()` list. These exercise computed paint rather than only helper return values.

Evidence state: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent browser comparison are claimed. The test cases document the intended selector behavior; runtime conformance remains to be established.

Next L921:
1. Review nested functional pseudo-classes and selector-list splitting with commas inside attributes, strings, and nested functions.
2. Test escaped identifiers and namespace-qualified selectors inside `:is()`/`:not()`/`:where()`.
3. Audit specificity overflow/accumulation and malformed nested selector recovery.
4. Separate SVG 1.1 baseline selector requirements from Selectors Level 4 functional extensions in the conformance classification.

## L921 — Nested functional selectors and selector-list tokenization (2026-12-17)

Reviewed the selector-list splitter and functional pseudo-class path. The splitter tracks quoted strings, CSS escapes, bracket nesting, and parenthesis nesting so commas inside attribute values and nested functional selectors are not treated as top-level separators. Added three cases to the existing `TestSVGStylesheetSelectorMatching` matrix: nested `:is()`/`:where()` grouping, a comma inside a quoted attribute value, and a comma inside an attribute selector nested under `:not()` within `:is()`.

The cases are regression coverage for grouping/tokenization behavior; they do not establish complete Selectors Level 4 conformance. Escaped identifiers, namespace-qualified functional arguments, malformed nested recovery, and specificity accumulation still require targeted coverage.

Evidence state: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent browser comparison are claimed.

Next L922:
1. Add escaped-identifier and namespace-qualified selector cases inside `:is()`, `:not()`, and `:where()`.
2. Probe malformed nested parentheses/brackets, dangling escapes, and empty selector-list members.
3. Audit namespace rewriting and default namespace propagation through nested functional arguments.
4. Check specificity accumulation boundaries and classify Level 4 behavior separately from SVG 1.1 baseline support.

## L922 — Escaped and namespace-qualified functional selector arguments (2026-12-17)

Added focused tests for escaped class identifiers inside `:is()`, `:where()`, and `:not()`, including a non-matching escaped identifier. Added a nested namespace-resolution assertion covering prefixed type selectors inside `:is()` and `:not()`. Added malformed functional-argument cases for unbalanced parentheses, unterminated quoted attribute values, and dangling identifier escapes; these must not match or produce a valid specificity.

The audit confirms that namespace resolution recursively visits `:is()`, `:where()`, and `:not()` arguments, while the matcher decodes escaped identifiers through the shared CSS identifier parser. The tests do not establish complete namespace/default-namespace conformance or exhaustive malformed-input recovery.

Evidence state: **Authored — unverified**. No local Go tests, gofmt, compilation, vet, or independent browser comparison are claimed.

Next L923:
1. Exercise default namespace propagation through nested functional arguments using stylesheet-level `@namespace` cases.
2. Cover empty selector-list members under forgiving and strict functional pseudo-classes.
3. Audit CSS nesting-depth limits and specificity accumulation overflow behavior.
4. Separate Selectors Level 4 extension coverage from SVG 1.1 baseline accounting.

## L923 — Empty functional-list members and nested default namespaces (2026-12-17)

Added tests distinguishing forgiving `:is()`/`:where()` lists from unforgiving `:not()` lists when leading or trailing empty members are present. The matcher previously evaluated only members that happened to match and could therefore accept a malformed `:not()` list; it now validates every `:not()` member with the selector specificity parser before matching. Added a direct assertion that the default SVG namespace is propagated recursively through nested `:is()` and `:not()` arguments.

The `:not()` matcher correction is an implementation change. The tests and documentation are **Authored — unverified**; no local Go tests, gofmt, compilation, vet, or independent browser comparison are claimed.

Next L924:
1. Test the configured CSS nesting-depth boundary at and beyond the limit.
2. Probe specificity accumulation boundaries and pathological selector lengths.
3. Verify malformed list behavior through stylesheet parsing and namespace resolution, not only helper-level tests.
4. Continue separating SVG 1.1 baseline clauses from Selectors Level 4 extensions.


## L924 — CSS functional-selector nesting boundary and recovery (2026-12-17)

Added `TestCSSFunctionalSelectorNestingDepthBoundaryAndRecovery` to the existing `paint_test.go` suite. It verifies that a nested `:is()` selector at `maxCSSNestingDepth` remains matchable and has valid specificity, while a selector one level beyond the configured limit is rejected by both matching and specificity parsing. An end-to-end stylesheet case places an over-depth selector between two valid rules and checks that the later valid rule still determines the rendered pixel.

This is a bounded parser/conformance regression; it does not claim complete Selectors Level 4 support or establish a global SVG coverage percentage. No production change was made because the inspected parser already enforces the nesting limit in `parseCSSPseudoAt`.

Evidence state: **Authored — unverified**. No Go test, gofmt, compile, vet, fuzz, or independent browser/reference-renderer execution is claimed.

Next L925:
1. Audit specificity accumulation and selector-length handling against the input and structural budgets; add a bounded regression only where it exercises a distinct failure mode.
2. Verify the stylesheet-level recovery fixture with executable Go tests and compare the functional-selector behavior with a current browser/WPT case when a runnable reference path is available.
3. Crosswalk the current selector extensions against SVG 1.1's required selector baseline; keep Selectors Level 4 features separately classified.
4. Continue the clause ledger across styling, coordinate systems, geometry, paint, clipping, masking, filters, markers, and embedded images before publishing any coverage percentage.


## L925 — CSS specificity accumulation boundaries (2026-12-17)

The selector audit found that specificity components were accumulated with unchecked signed `int` additions in both compound functional-pseudo handling and the top-level selector tuple. Although overflowing a counter would require an input too large to practically allocate, relying on wraparound is unnecessary and makes the invariant implicit.

Added `addCSSSpecificity` and routed tuple accumulation through checked additions. Overflow or a negative increment now invalidates specificity rather than wrapping. The existing `paint_test.go` suite gains `TestCSSSpecificityAccumulationBoundaries`, covering the largest representable addition, overflow rejection, negative increments, an 8,192-class selector, and lexicographic tuple ordering (an ID component outranks any number of class components).

No arbitrary maximum selector-length limit was introduced: CSS selector syntax does not define a small fixed length ceiling, and this repository does not yet have a separately specified CSS source-byte budget. Adding a local length cap without aligning it to a documented whole-document resource budget would reject otherwise valid input inconsistently. Selector length remains a resource-budget follow-up, not a claimed conformance limit.

Evidence state: **Authored — unverified**. The implementation and regression test have been committed, but no local Go test, gofmt, compile, vet, fuzz, or independent browser/reference-renderer execution is claimed.

Next L926:
1. Inspect CSS declaration and selector-list processing for allocation amplification and malformed delimiter recovery.
2. Add a documented stylesheet byte/token budget only if it can be enforced consistently at the document-input boundary; avoid isolated arbitrary selector caps.
3. Verify specificity behavior against CSS Selectors Level 4 rules and SVG styling integration, including nested `:is()`, `:not()`, `:where()`, and `:nth-child(... of ...)`.
4. Continue the SVG 1.1 clause crosswalk and keep newer selector syntax clearly labeled as an extension.


## L926 — CSS over-depth block recovery (2026-12-17)

The stylesheet parser previously stopped processing the remainder of a style element when `cssRuleBlockBounds` encountered a balanced brace block deeper than `maxCSSNestingDepth`. The bound check returned immediately without retaining the matching closing-brace position. This allowed one malformed, over-depth qualified rule or at-rule to suppress later independent rules.

Updated the block scanner to continue bounded-state scanning to the matching close while recording that the block exceeded the supported nesting budget. The parser now discards that complete malformed block and resumes at the following rule. The same recovery path is used for skipped at-rules and nested layer blocks; genuinely unterminated blocks or malformed escapes still stop recovery when no safe boundary is available.

Added `TestCSSOverDepthBalancedBlocksRecoverFollowingRules` to the existing `paint_test.go`. It places an over-depth qualified rule and an over-depth unknown at-rule before a valid rule, then checks the final rendered pixel to ensure the valid rule is not suppressed.

This is parser error-recovery behavior, not support for nested CSS rule syntax. No arbitrary stylesheet-byte limit was introduced: a consistent document-level input budget remains a separate design task.

Evidence state: **Authored — unverified**. No Go test, gofmt, compile, vet, fuzz, or independent browser/reference-renderer execution is claimed.

Next L927:
1. Review at-rule prelude scanning and CSS namespace prelude recovery for balanced-but-over-budget parentheses/brackets.
2. Audit declaration splitting for mismatched delimiter and raw-newline recovery, retaining later declarations only where CSS tokenization permits it.
3. Define a document-level CSS/style-text byte budget before introducing any per-selector or per-rule length caps.
4. Continue the SVG 1.1 clause crosswalk; keep modern CSS parser extensions separate from the static SVG 1.1 baseline.


## L927 — CSS at-rule and namespace prelude delimiter validation (2026-12-17)

Audited the generic at-rule skipper and the leading `@namespace` prelude scanner. Both previously tracked opening parentheses/brackets with independent counters (and the namespace scanner only tracked parentheses), so crossed delimiter pairs such as `([)]` could be mistaken for balanced input. The namespace scanner could also treat a semicolon inside square brackets as the end of a declaration.

Both scanners now use a typed delimiter stack and enforce `maxCSSNestingDepth`. A mismatched closing delimiter marks the current prelude invalid and resets the delimiter state so a subsequent top-level semicolon or rule block can provide a recovery boundary. Invalid at-rule preludes are not accepted; malformed namespace declarations are skipped while later valid namespace declarations remain eligible for parsing.

Added `TestCSSAtRuleAndNamespacePreludeDelimiterValidation` to `paint_test.go`, covering crossed delimiters, at-rule recovery without losing a following qualified rule, and a valid namespace declaration after a malformed one.

No stylesheet byte budget was added: the repository still needs a consistent document-input boundary budget before any per-rule or per-selector byte cap can be justified.

Evidence state: **Authored — unverified**. Go tests, gofmt, compile, vet, fuzzing, and independent browser/reference-renderer checks have not been run in this workflow.

Next L928:
1. Audit namespace URI token parsing, including escaped URL/string terminators and comment boundaries.
2. Review declaration splitter recovery when delimiter mismatches occur inside nested function/bracket combinations; prove later declaration preservation with rendered-output tests.
3. Continue CSS selector conformance checks against the SVG styling integration, keeping Selectors Level 4 extensions labeled separately from the SVG 1.1 baseline.
4. Continue the SVG 1.1 clause crosswalk and record unsupported clauses explicitly rather than inferring coverage from parser presence.


## L928 — CSS namespace URL token boundaries (2026-12-17)

Reviewed namespace URI tokenization for quoted strings, `url(...)` forms, escapes, and nesting. The URL-token scanner previously had no nesting-depth bound and accepted raw CSS newlines while inside a quoted URL string, unlike the standalone namespace string-token path.

The scanner now rejects URL-function nesting beyond `maxCSSNestingDepth` and rejects unescaped LF, CR, or form-feed inside a quoted URL argument. Existing CSS escape consumption remains responsible for escaped delimiters and escaped line continuations.

Added `TestCSSNamespaceURLTokenBoundaries` to `paint_test.go`. It covers a valid quoted URL namespace, raw-newline rejection, over-budget nested URL parentheses, and an escaped closing parenthesis in an unquoted URL token.

This change bounds parser nesting but does not introduce an independent URL length cap or stylesheet byte budget. Those limits must be designed at the shared document-input boundary.

Evidence state: **Authored — unverified**. No Go test, gofmt, compile, vet, fuzz, or independent browser/reference-renderer execution has been run.

Next L929:
1. Audit escaped newline handling in quoted CSS URL and namespace string tokens, including CRLF continuation semantics.
2. Verify declaration splitter recovery for mismatched nested delimiters and ensure a later declaration is preserved only at a valid top-level separator.
3. Add rendered-output regression coverage for declaration recovery rather than relying only on tokenizer return values.
4. Continue SVG 1.1 styling and presentation-attribute clause crosswalk; distinguish CSS extensions from normative SVG 1.1 requirements.


## L929 — CSS declaration recovery and escaped line continuations (2026-12-17)

Audited `splitCSSDeclarations` and `splitCSSPropertyValue` for delimiter mismatch recovery and quoted-string line continuations.

The existing declaration splitter marks a declaration invalid when a closing parenthesis/bracket does not match the delimiter stack, clears the malformed nesting state, and resumes at the next top-level semicolon. The property/value scanner accepts escaped LF/CR/CRLF continuations inside quoted strings and rejects raw newlines. This pass adds regression coverage for those existing behaviors rather than changing parser semantics without evidence of a production defect.

Added `TestCSSDeclarationRecoveryAndEscapedLineContinuation` to `paint_test.go`. It checks that a malformed nested color declaration is discarded while later declarations survive, verifies escaped CRLF acceptance and raw CRLF rejection, and renders an SVG whose later inline `fill: lime` declaration must remain effective.

Evidence state: **Authored — unverified**. The test has been authored but Go tests, formatting, compilation, vet, fuzzing, and browser/reference rendering have not been executed.

Next L930:
1. Inspect whether delimiter mismatch recovery can accidentally reinterpret semicolons inside a malformed but still-open nested construct as top-level recovery points; add adversarial tests for balanced and unbalanced suffixes.
2. Check escaped newline behavior for LF, CR, and FF separately, including CRLF consumption boundaries.
3. Expand SVG 1.1 presentation-attribute and stylesheet cascade clause crosswalk, keeping Selectors Level 4 extensions explicitly separate from normative SVG 1.1 coverage.


## L930 — CSS escaped line endings and SVG presentation cascade (2026-12-17)

Expanded CSS string-continuation coverage to LF, CR, FF, and CRLF. The regression test checks both the shared escape consumer's byte boundary and declaration property/value scanning. CRLF is represented as one escaped continuation (backslash + CR + LF), not two independent escapes.

Added a rendered SVG cascade check covering:
- a stylesheet rule overriding a presentation attribute (`rect { fill: lime }` over `fill="red"`);
- a style attribute overriding the stylesheet rule;
- an important style declaration retaining its winning status.

The new test is `TestCSSLineContinuationFormsAndSVGPresentationCascade` in `paint_test.go`. This adds implementation-focused evidence for SVG 1.1 presentation attributes being mapped into the author cascade at lower priority than author stylesheet declarations. CSS `!important` and inline style precedence are recorded as CSS cascade behavior, not independent SVG 1.1 rendering features.

Evidence state: **Authored — unverified**. No Go test, gofmt, compilation, vet, fuzz, or external renderer comparison has been executed.

Next L931:
1. Audit presentation-attribute mapping for SVG 1.1 properties that have special initial/inherited behavior, and cross-check each against the property tables.
2. Verify stylesheet-vs-presentation precedence for inherited properties and group-level declarations with rendered tests.
3. Continue adversarial declaration recovery tests where mismatched delimiters are followed by additional open delimiters and semicolons.
4. Keep CSS Selectors Level 4 support and other post-SVG-1.1 CSS extensions separately tagged in the clause ledger.


## L931 — inherited presentation attributes and descendant cascade (2026-12-17)

Reviewed the boundary between XML presentation-attribute mapping and CSS property inheritance. The renderer's SVG presentation-attribute lookup supplies a low-priority presentation hint; inherited values are then available to descendants, while declarations on the descendant participate in that element's own cascade and override the inherited computed value.

Added `TestSVGPresentationAttributeInheritanceAndAuthorOverride` to `paint_test.go`. A parent `g` supplies `fill="red"`; the first child inherits red, a child matched by an author stylesheet rule computes lime, and a child with an inline style computes blue. Pixel assertions exercise the rendered result for all three cases.

Scope note: the mapping helper is documented against SVG 2 §6.6 and contains modern host-language mappings. This test establishes inheritance/cascade behavior only; it does not claim that the entire mapping whitelist is normative SVG 1.1. SVG 1.1 presentation-attribute clauses and SVG 2 mapping extensions remain separately tracked.

Evidence state: **Authored — unverified**. No Go test, gofmt, compilation, vet, fuzz, or independent renderer comparison has been executed.

Next L932:
1. Build a clause-by-clause SVG 1.1 presentation-attribute inventory from the SVG 1.1 styling chapter and property definitions; tag SVG 2-only mappings separately.
2. Add focused rendering checks for group inheritance and element-local overrides for fill, stroke, visibility, and opacity where supported.
3. Audit namespace-qualified and case-sensitive XML attributes to ensure only valid unqualified presentation attributes enter the CSS cascade.
4. Continue declaration-recovery adversarial cases and maintain the shared document-level CSS budget as a separate architecture task.


## L932 — SVG 1.1 inherited paint, visibility, and XML name case (2026-12-17)

The SVG 1.1 Second Edition attribute index lists the presentation attributes and their applicable SVG element set; its styling chapter defines presentation attributes as low-priority author hints. The SVG 1.1 property tables identify inherited properties individually. In particular, fill and stroke-related paint properties and visibility are inherited; opacity is a distinct group/element compositing property and must not be treated as an inherited paint value.

Added two focused rendered regressions to the existing `paint_test.go`:
- `TestSVG11InheritedPaintAndVisibility`: verifies inherited group fill and stroke, descendant inline fill override, inherited hidden visibility, and descendant visibility override.
- `TestSVGPresentationAttributeXMLNameCaseSensitivity`: verifies uppercase XML `FILL` does not alias the lowercase SVG presentation attribute `fill`.

Normative scope is SVG 1.1 Second Edition. The modern SVG 2 §6.6 whitelist is not used as the SVG 1.1 conformance inventory. The case-sensitivity test addresses XML attribute names; namespace-qualified attribute behavior remains a separate audit item.

Evidence state: **Authored — unverified**. Go tests, formatting, compilation, vet, fuzzing, and external-renderer comparison have not been executed.

Next L933:
1. Audit the SVG 1.1 Appendix M.2 presentation-attribute element matrix against parser attribute handling; keep SVG 2-only properties separate.
2. Cover initial values and inherited-vs-non-inherited distinctions for paint, visibility, opacity, and stroke properties.
3. Test namespace-qualified lookalike attributes and ensure they cannot shadow unqualified presentation attributes.
4. Continue adversarial CSS recovery tests and document-level resource-budget design.


## L933 — restore omitted SVG 1.1 presentation properties (2026-12-17)

Compared the presentation-property whitelist with the normative SVG 1.1 Second Edition Appendix M.2 table. The implementation omitted five legacy property names that appear in that table: `clip`, `color-profile`, `color-rendering`, `glyph-orientation-horizontal`, and `kerning`. Added these names to `svgPresentationAttributeApplies` without changing the SVG 2 geometry mapping or treating the full SVG 2 whitelist as an SVG 1.1 inventory.

Added `TestSVG11LegacyPresentationPropertyWhitelist` to `paint_test.go`. It checks that all five names are recognized on an SVG-namespace element, rejected on a foreign-namespace element, and that an unknown property is not accepted.

Normative source: W3C SVG 1.1 Second Edition, Appendix M.2, “Presentation attributes” (the table enumerates the property names and applicable SVG element set). See https://www.w3.org/TR/SVG11/attindex.html. This change restores property-name recognition only; it does not claim that every SVG 1.1 property has complete value parsing, computed-value behavior, or rendering support. The SVG 1.1 element applicability matrix remains to be checked separately from SVG 2 §6.6 extensions.

Evidence state: **Authored — unverified**. Go tests, formatting, compilation, vet, fuzzing, and external-renderer comparison have not been executed.

Next L934:
1. Compare the complete Appendix M.2 element set against the renderer's element/namespace model, including filter primitives, text content elements, gradients, and animation elements.
2. Verify whether SVG 1.1 properties whose values are currently not rendered are parsed, ignored, or incorrectly affect other properties.
3. Add namespace-qualified attribute collision tests and confirm XML namespace identity is retained by the XML parser.
4. Keep SVG 2-only geometry and modern CSS properties separately labeled in the ledger.


## L934 — SVG 1.1 legacy presentation-property element applicability (2026-12-17)

Compared the five restored legacy property names against the shared element column in SVG 1.1 Second Edition Appendix M.2. Their SVG 1.1 applicability is not every SVG-namespace element; it is the explicit Appendix M.2 set. The renderer now keeps this legacy set separate from the broader SVG 2 presentation-attribute mapping.

Added two consolidated regressions to paint_test.go: TestSVG11LegacyPresentationAttributeElementApplicability checks all five legacy properties across the Appendix M.2 element set and representative SVG elements outside that set; TestSVGPresentationAttributeIgnoresNamespacedLookalike verifies a foreign-namespace fill lookalike cannot shadow the unqualified SVG fill presentation attribute.

Normative source: SVG 1.1 Second Edition Appendix M.2, Presentation attributes: https://www.w3.org/TR/SVG11/attindex.html. SVG 2 any-SVG-namespace-element mapping is a separate extension and is not used to expand these legacy SVG 1.1 properties.

Evidence state: Authored — unverified. No Go test, gofmt, compilation, vet, fuzz, or independent renderer comparison has been executed. This is a source-level applicability correction with focused regression coverage, not full value/rendering support for the five properties.

Next L935:
1. Audit the complete SVG 1.1 Appendix M.2 property-to-element applicability table and reconcile every existing presentation-attribute mapping, not only the five legacy names.
2. Verify SVG 1.1 properties that the renderer does not visually implement are parsed as valid CSS values but do not leak into unrelated rendering behavior; preserve explicit unsupported-feature reporting where applicable.
3. Extend namespace-collision coverage to XML namespace attributes and namespaced style/class/id lookalikes where the XML parser exposes expanded names.
4. Keep SVG 2-only properties and any-element mapping explicitly separate; keep all presentation-attribute tests in paint_test.go.


## L935 — Complete SVG 1.1 Appendix M.2 property/element matrix (2026-12-17)

Normative cross-check against the W3C SVG 1.1 Second Edition Appendix M.2 table confirms that its complete property-name column shares one common element set. The earlier L934 correction scoped only five legacy names; the broader SVG 1.1 properties were still falling through to the SVG 2 any-SVG-element whitelist. This was a conformance boundary defect: baseline properties such as fill, stroke, display, visibility, and marker properties could be accepted on SVG-namespace elements outside the Appendix M.2 set.

Added svg11PresentationAttributeProperty as the complete Appendix M.2 property inventory and route those properties through the shared element-set predicate. Geometry attributes remain handled by their separate element-specific mapping; SVG 2-only properties such as paint-order remain on the extension path. The existing fill timing-attribute collision on animation elements is retained as an explicit exception pending a dedicated animation-attribute crosswalk.

Added TestSVG11PresentationAttributePropertyAndElementMatrix to paint_test.go. It checks every Appendix M.2 property against every listed allowed element and representative excluded elements, and protects the separate SVG 2 paint-order extension. No new test file was created.

Normative source: W3C SVG 1.1 Second Edition Appendix M.2: https://www.w3.org/TR/SVG11/attindex.html. SVG 2 §6.6 has a different, broader rule and remains a separate extension path: https://www.w3.org/TR/SVG2/styling.html#PresentationAttributes.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or independent renderer comparison has been performed. The property/element mapping is source-reviewed, not yet accepted.

Next L936:
1. Resolve animation-element attribute name collisions (`fill` timing versus fill presentation property) against SVG 1.1 animation attribute rules and add focused element-specific tests.
2. Audit SVG 1.1 Appendix N property definitions against `styleFor` for initial values, inheritance, computed values, and unsupported properties; do not infer support from presentation-attribute recognition.
3. Check CSS2/SVG1.1 cascade requirements against current stylesheet behavior, explicitly excluding later cascade layers/custom properties from the SVG 1.1 baseline.
4. Continue the same-file test policy: extend paint_test.go and color_test.go rather than creating per-clause test files.


## L936 — SVG 1.1 core paint initial and inherited values (2026-12-17)

Audited the renderer’s implemented core paint fields against the SVG 1.1 Second Edition property index (Appendix N, informative summary) and the corresponding property definitions. The important implementation distinction is that presentation-attribute eligibility under Appendix M.2 is not equivalent to a property applying to every listed element; Appendix N records property-specific applies-to and inheritance metadata. L935 tests the M.2 presentation-attribute allowance only and must not be read as proof that every property has universal rendering applicability.

Added TestSVG11CorePaintPropertyInheritanceAndInitialValues to paint_test.go. It verifies the current computed-style behavior for core paint properties: opacity resets at each element (non-inherited, initial 1), while fill-opacity, stroke-opacity, stroke-width, fill-rule, visibility, stroke-linecap/join/miterlimit, stroke-dasharray/offset inherit; explicit initial keywords restore their defined initial values. The test deliberately focuses on fields currently represented by svgStyle rather than claiming coverage of all Appendix N properties.

Normative/source cross-check: SVG 1.1 Second Edition Appendix N property index https://www.w3.org/TR/SVG11/propidx.html (informative summary); property definitions include SVG painting https://www.w3.org/TR/SVG11/painting.html, masking/compositing https://www.w3.org/TR/SVG11/masking.html, and styling https://www.w3.org/TR/SVG11/styling.html. Appendix M.2 presentation-attribute eligibility remains a separate table: https://www.w3.org/TR/SVG11/attindex.html.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L937:
1. Expand the initial/inherited matrix to color/currentColor, font properties, text properties, filter properties, and marker properties, using each normative property definition rather than the informative index alone.
2. Audit per-property applies-to constraints separately from Appendix M.2 attribute eligibility; prevent properties such as clip-rule or lighting-color from affecting unrelated element rendering.
3. Add invalid-at-computed-value tests for supported properties; inherited properties must fall back to inherited computed values, non-inherited properties to initial values.
4. Keep tests in paint_test.go and color_test.go; do not create one file per property or clause.


## L937 — SVG 1.1 color and font-size computed inheritance (2026-12-17)

Added TestSVG11ColorAndFontSizeComputedInheritance to the existing paint_test.go. It checks that color/currentColor and font-size preserve inherited computed values, that a font-size percentage computes relative to the parent font size, and that explicit initial values reset to the renderer baseline (16 user units for the current medium-font assumption; black for currentColor). This records the renderer's current default assumptions explicitly; font-family remains user-agent-dependent in SVG 1.1 and is not assigned a fabricated universal initial value.

Normative cross-check: SVG 1.1 Second Edition §12.2 defines color as inherited, with a user-agent-dependent initial value and applicability tied to fill/stroke/stop-color/flood-color/lighting-color https://www.w3.org/TR/SVG11/color.html. §10.10 defines font-size as inherited, applies it to text content elements, and defines percentages against the parent font size https://www.w3.org/TR/SVG11/text.html. Appendix N is informative and summarizes (rather than replaces) the normative property definitions https://www.w3.org/TR/SVG11/propidx.html.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L938:
1. Audit property-specific applies-to constraints against actual style consumption, starting with clip-rule, color-interpolation-filters, stop-color/stop-opacity, flood-color/flood-opacity, and marker properties.
2. Do not mistake parsing a presentation attribute for applying its value to an element outside the property definition's applies-to set.
3. Add focused element/property matrix tests to paint_test.go; keep shared color and paint cases in color_test.go only when they require rendered pixel assertions.
4. Separate unsupported-but-recognized SVG 1.1 properties from implemented rendering semantics in the conformance ledger.


## L938 — SVG 1.1 property-specific applicability (2026-12-17)

Implemented a narrow applicability gate in styleProperty for property definitions whose target element/context is explicit and currently relevant to the renderer: clip-rule is accepted only on graphics elements descended from clipPath; color-interpolation-filters only on filter primitive elements; stop-color/stop-opacity only on stop; flood-color/flood-opacity only on feFlood; and marker-start/mid/end only on graphics elements. This gate applies to presentation attributes and author CSS alike, because the property applies-to definition is independent of declaration origin. It intentionally does not infer general property applicability from Appendix M.2's shared presentation-attribute element list.

Added TestSVG11PropertySpecificAppliesToConstraints to paint_test.go, covering positive and negative examples for the above property families. This is a targeted first slice, not a claim that the full Appendix N matrix has been completed. SVG 1.1 §14.4 defines clip-rule's restriction to graphics elements within clipPath; §15.16 defines flood properties on feFlood; §13.2 defines stop properties on stop; filter primitive definitions establish the filter color-interpolation behavior.

Normative references: SVG 1.1 Second Edition clipping and masking https://www.w3.org/TR/SVG11/masking.html; filters https://www.w3.org/TR/SVG11/filters.html; gradients https://www.w3.org/TR/SVG11/pservers.html; Appendix M.2 https://www.w3.org/TR/SVG11/attindex.html. The W3C filter-effects reference confirms feFlood as the consumer of flood-color/flood-opacity https://www.w3.org/TR/SVGFilter/.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L939:
1. Verify the graphics-element set and clipPath ancestry semantics for clip-rule, including nested groups and referenced clip paths.
2. Audit color-interpolation-filters and color-interpolation consumers against every filter primitive and non-filter paint operation.
3. Audit stop and flood style values at the rendering consumer; currently this gate only prevents out-of-scope declarations and does not claim complete paint-server/filter output support.
4. Extend the per-property applies-to table to filter, mask, marker and viewport-only properties, with tests grouped in paint_test.go.


## L939 — SVG 1.1 color and filter property applicability (2026-12-17)

Extended the property-specific applicability gate beyond the L938 first slice. color-interpolation is now limited to graphics elements, the SVG container-element subset modeled by this renderer, and animateColor; filter is limited to graphics and container elements; lighting-color is limited to feDiffuseLighting/feSpecularLighting; color-profile is limited to image; and color-interpolation-filters uses the explicit SVG 1.1 filter-primitive element set. The prior stop, flood, clip-rule, and marker restrictions remain in place.

Added TestSVG11ColorAndFilterPropertyApplicability to the existing paint_test.go. This tests representative positive and negative element classes. The color-profile gate checks the SVG element class only; whether the referenced image is raster and whether its profile can be resolved remain separate resource/decoding concerns. Likewise, this change constrains declaration applicability; it does not claim full filter color-space conversion or embedded profile rendering.

Normative references: SVG 1.1 Styling §6.1 enumerates the shared property families https://www.w3.org/TR/SVG11/styling.html; Painting §11.7.1 defines color-interpolation and color-interpolation-filters applies-to and their distinct operation domains https://www.w3.org/TR/SVG11/painting.html; Filters §15 defines filter primitives and their processing https://www.w3.org/TR/SVG11/filters.html; Property Index provides a consolidated (informative) cross-check https://www.w3.org/TR/SVG11/propidx.html.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L940:
1. Verify the SVG 1.1 container-element set against normative element categories; avoid treating every child-bearing element as a container.
2. Audit viewport-only properties (clip and overflow) and image-only color-profile behavior, including resource type.
3. Check marker applicability and inherited marker values through text and use-instance rendering paths.
4. Trace color-interpolation and color-interpolation-filters from computed values to actual gradient/compositing/filter consumers; do not equate accepted declarations with implemented color-space conversion.


## L940 — SVG 1.1 viewport property applicability (2026-12-17)

Added property-specific applicability for the SVG 1.1 clip and overflow properties: they are accepted only on svg viewport elements, pattern, and marker, rather than arbitrary graphics elements. This is distinct from clip-path, which is a separate property with a broader applicability model. Added TestSVG11ViewportPropertyApplicability to the existing paint_test.go with positive and negative cases.

Corrected the previous L939 over-restriction for color-profile: SVG 1.1 §12.3.5 applies it to image elements that refer to raster images, not every image element indiscriminately. The style lookup layer knows the element name but does not establish the referenced resource's decoded media type, so it must not claim that the element-only gate fully validates this property. The property is therefore left available at the element-style layer; a later resource-aware consumer must decide whether the referenced content is raster and whether a profile can be applied.

Normative references: SVG 1.1 Second Edition §14.3.3 states that clip and overflow apply to elements establishing a new viewport, pattern, and marker https://www.w3.org/TR/SVG11/masking.html; SVG 1.1 §12.3.5 limits color-profile to image elements referring to raster images https://www.w3.org/TR/SVG11/color.html; SVG 1.1 Viewport Attribute Module lists the corresponding host attributes https://www.w3.org/TR/SVG11/attindex.html.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L941:
1. Verify which SVG 1.1 elements establish new viewports in this renderer and whether image/foreignObject references need distinct handling.
2. Trace overflow clipping behavior for nested svg, pattern, and marker; property applicability alone does not implement clipping.
3. Audit clip value parsing and its viewport coordinate interpretation.
4. Trace marker-start/mid/end computed values through text, path, and use-instance rendering.
5. Add resource-aware raster-image handling for color-profile only when decoded resource metadata is available.


## L941 — Complete SVG 1.1 viewport-element applicability (2026-12-17)

Refined the L940 element gate after checking SVG 1.1 §6.17's normative user-agent stylesheet and viewport discussion. The viewport-establishing element set includes svg, symbol, image, and foreignObject; §14.3.3 additionally applies clip and overflow to pattern and marker. Both properties now accept all six element names. This corrects the overly narrow L940 implementation, which had omitted symbol, image, and foreignObject. The rule remains SVG 1.1-specific: mask is not added to the clip set merely because later SVG/CSS specifications broaden related behavior.

Extended TestSVG11ViewportPropertyApplicability in paint_test.go with positive cases for symbol, image, and foreignObject. This is an applicability correction only: it does not claim that all six elements' clipping rectangles are already implemented in rendering.

Normative references: SVG 1.1 Styling §6.17 identifies svg, symbol, image, marker, pattern, and foreignObject as elements whose default overflow clipping is established https://www.w3.org/TR/2002/PR-SVG11-20021115/styling.html; SVG 1.1 Masking §14.3.3 defines the applies-to sets and clipping semantics for overflow and clip https://www.w3.org/TR/SVG11/masking.html.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L942:
1. Trace each of the six element types to its viewport/reference rectangle construction and determine where overflow hidden/scroll clipping is actually applied.
2. Verify clip shape parsing and coordinate conversion against SVG 1.1 §14.3.3, including unitless user-coordinate values.
3. Add rendered pixel tests for nested svg, image viewports, foreignObject bounds, symbol instances, pattern tiles, and marker viewports where renderer support exists.
4. Continue tracing marker property inheritance and use-instance style computation without conflating definition-tree inheritance with instance-tree rendering.


## L942 — Runtime viewport clipping audit (2026-12-17)

Traced the existing render pipeline rather than treating the L941 property-acceptance gate as rendering support. The current runtime has a nested-svg viewport transform and a nested-svg overflow decision helper, and existing pixel tests cover nested svg clipping plus overflow=visible. The helper resolves hidden/scroll to clipping, visible/auto to no clipping (the renderer has no scrolling UI), and CSS-wide initial/unset/invalid values to the visible initial behavior. Added TestNestedSVGViewportOverflowComputedClippingValues to nested_test.go for this computed-value matrix and presentation-attribute versus inline-style precedence.

The audit also identifies concrete unimplemented scope: the runtime viewport clip is currently specialized to nested svg. There is no corresponding rectangular viewport clipping wrapper for image, foreignObject, symbol instances, pattern tiles, or marker viewports; the legacy clip property itself is not parsed into a clipping rectangle. Therefore L941's broader element applicability must not be interpreted as complete pixel rendering support. The SVG 1.1 clip property requires shape syntax with unitless user-coordinate values; its auto value clips to the element's viewport/reference rectangle. SVG 1.1 §14.3.3 and §14.3.4 also distinguish viewport clipping from viewBox clipping.

Normative references: SVG 1.1 Second Edition §14.3.3–§14.3.4 https://www.w3.org/TR/SVG11/masking.html; the specification states hidden/scroll create rectangular clipping paths and clip:auto clips to the viewport/reference rectangle. SVG 2 rendering notes also describe image, symbol, foreignObject, pattern, and marker overflow defaults, but this ledger task retains the SVG 1.1 baseline.

Evidence state: Authored — unverified. No local Go execution, gofmt, compilation, vet, fuzzing, or browser comparison has been performed.

Next L943:
1. Implement a reusable transformed rectangular-clip scope and integrate it first for image and foreignObject positioning rectangles.
2. Add equivalent viewport clipping for symbol use-instances, marker viewports, and pattern tiles, preserving each element's reference rectangle and viewBox transform order.
3. Implement SVG 1.1 clip shape parsing (rect/auto and unitless user coordinates) and its intersection with overflow clipping.
4. Add pixel-level regressions for each element class and for CSS override/initial-value behavior before marking runtime coverage implemented.


## L943 — Symbol instance viewport overflow clipping (2026-12-17)

Added `TestSymbolUseInstanceViewportOverflowClipping` to the existing `nested_test.go` suite. The regression instantiates one symbol through `use`, applies a transform to the instance, and distinguishes `overflow:hidden` from `overflow:visible` at the symbol viewport edge. This specifically verifies that the symbol-to-SVG instance promotion preserves the symbol's overflow value and that clipping follows the composed instance transform.

This closes one focused source-level question raised in L942; it does not establish complete rectangular clipping for marker viewports, Pattern tiles, or foreignObject. At this L943 checkpoint, positive-sized foreignObject HTML layout and legacy `clip` rendering were not yet implemented. These are historical status statements: later work connected the bounded foreignObject renderer in L984–L990 and added its legacy viewport clip integration in L1494 / CLIP-DB-060–061. The implementation remains a deliberately restricted XHTML/layout subset, not a general browser HTML engine; its current limits are reconciled in L1705. Evidence: **Authored — unverified**. Go execution, formatting, compilation, vet, and independent renderer comparison remain pending. Next: audit marker viewport clipping and Pattern tile clipping with transformed bounds, then implement a shared rectangular clip scope where the existing per-element paths diverge.


## L944 — Marker and Pattern viewport clipping audit (2026-12-17)

Audited the existing Marker and Pattern runtime paths and their consolidated tests before making further changes.

**Marker:** `renderMarkers` renders each marker into an isolated temporary surface. The marker definition is promoted to an SVG viewport for `nestedSVGViewportMatrix`; the viewBox transform and refX/refY offset are composed before descendants render. Hidden/scroll overflow composites through `compositeNestedSVGViewport` using the marker placement transform and markerWidth/markerHeight rectangle. Visible/auto bypasses that viewport clip. Existing `marker_test.go` coverage includes default hidden behavior, visible/auto/scroll, CSS cascade and CSS-wide keywords, transformed and viewBox-aligned bounds, context paint backed by Pattern tiles, and composition with ancestor nested-SVG clipping.

**Pattern:** normal and contextual Pattern content is rasterized into a tile-sized surface before repeated sampling. The tile surface therefore bounds positive/negative content overflow independently of child transforms. Existing `pattern_test.go` cases cover nested group transforms, negative overflow, multiple children/group opacity, rotation, skew, and Pattern tile isolation. Cross-resource regressions in `marker_test.go` additionally exercise Pattern-backed context-fill/context-stroke through Marker viewport clipping, including transformed/href Pattern cases.

No production change or duplicate regression was added: the audited paths already have focused runtime implementation and substantial pixel-level coverage in their existing module test files. This audit did **not** close the SVG 1.1 viewport inventory at L944: Image viewport clipping and foreignObject layout/clipping remained unsupported, and the SVG 1.1 `clip` shape parser had not yet been added. The parser and per-resource integrations were added later in L945–L951. At the L944 checkpoint, positive-sized foreignObject HTML layout/clipping remained unsupported. Later implementation connected a bounded XHTML painter and nested-SVG delegation (L984–L990), with foreignObject viewport `clip:rect()` integration recorded at L1494 / CLIP-DB-060–061. This later work is partial foreign-content support, not complete HTML/CSS conformance. Pattern tile raster isolation is not treated as proof of every CSS overflow cascade edge case for Pattern.

Normative references: SVG 1.1 Second Edition §6.17 and §14.3.3–§14.3.4, https://www.w3.org/TR/SVG11/masking.html and https://www.w3.org/TR/2002/PR-SVG11-20021115/styling.html.

Evidence: **Authored — unverified**. Source and test suites were inspected; no Go test, gofmt, compilation, vet, fuzzing, or independent renderer comparison was run.

Next L945:
1. Define a bounded SVG 1.1 `clip` value parser for `auto` and `rect(top right bottom left)`, including unitless user-coordinate values and the specification's auto/reference-rectangle behavior.
2. Resolve clip coordinates in the element's applicable user coordinate system and compose with the element/viewport transform without changing existing nested-SVG clipping.
3. Add consolidated positive, negative, malformed-value, and transformed-pixel tests to the existing viewport/paint test suites.
4. Keep image and foreignObject viewport implementation explicitly separate; do not claim full six-element coverage from Marker/Pattern results.


## L945 — SVG 1.1 `clip` value parser groundwork (2026-12-17)

Added `parseSVG11ClipValue` and a consolidated table-driven test in the existing `clip_test.go`. The parser recognizes `auto` and four comma-separated `rect(top, right, bottom, left)` components, including per-side `auto`. It preserves numeric values and units for a later rendering stage, accepts unitless coordinates plus px/cm/mm/in/pt/pc/em/ex, and rejects percentages, unknown units, malformed component counts, whitespace-only separators, non-finite numbers, and malformed function syntax.

**Important scope boundary:** this parser is not yet connected to `renderNode`; it does not clip pixels and must not be counted as completed rendering support. Remaining work includes CSS cascade/computed-value integration, resolving auto to the applicable reference rectangle, unit conversion using viewport/font context, transform composition, intersection with overflow and clip-path, and pixel-level regressions.

Evidence: **Authored — unverified**. Go execution, gofmt, compilation, vet, fuzzing, and independent renderer comparison remain pending.


## L946 — nested SVG rendering for SVG 1.1 `clip:rect()` (2026-12-17)

Added non-inherited computed-style handling for the `clip` property, including CSS custom-property resolution and explicit `inherit`. Nested `<svg>` content is rendered to an isolated surface when `clip:rect()` is present; the clip rectangle is resolved against the viewBox (or viewport when no viewBox exists), mapped through the same nested viewport and element transform, then intersected with the existing overflow viewport clip where applicable. Pixel tests cover stylesheet cascade, non-zero viewBox origin, transform composition, and overflow intersection.

Not covered by this slice: the remaining applicable elements (`symbol`, `image`, `foreignObject`, `pattern`, `marker`), `clip:auto` behavior independent of overflow, animation of `clip`, and comprehensive CSS unit/edge behavior. Evidence: **Authored — unverified**.


## L947 — SVG 1.1 `clip:auto` viewport semantics (2026-12-17)

Nested `<svg>` now applies the viewport-bounds clip from `clip:auto` independently of `overflow`; explicitly visible overflow no longer suppresses the `clip:auto` clipping path. Added a pixel-level regression using child geometry extending beyond all four viewport edges. This is a focused nested-`svg` implementation and does not establish completion for `pattern`, `marker`, `image`, `symbol`, or `foreignObject`. Evidence: **Authored — unverified**.


## L948 — SVG 1.1 Marker clipping (2026-12-17)

The isolated Marker instance compositor now applies the legacy `clip` property after Marker viewBox and refX/refY mapping. `clip:auto` clips to the Marker viewport independently of `overflow:visible`; `clip:rect()` clips in Marker content user coordinates and intersects the viewport when Marker overflow clips. Added pixel regressions to the existing `marker_test.go`. Pattern, Image, Symbol, and foreignObject clipping remain open. Evidence: **Authored — unverified**.


## L949 — SVG 1.1 Pattern clipping (2026-12-17)

Pattern tile rasterization now applies `clip:rect()` in content user coordinates after `patternContentUnits` or `viewBox` mapping, for both shared and contextual tile builds. `clip:auto` is bounded by the repeated tile viewport; regression tests cover repeated tile interiors and clipping boundaries. Image, Symbol, and foreignObject remain open. Evidence: **Authored — unverified**.


## L950 — SVG image viewport legacy clip property (2026-12-17)

Implemented image viewport handling for the SVG legacy `clip` property. The image renderer now applies `clip:auto` as the image positioning viewport and applies `clip:rect()` in the image element's local coordinate system, so the clipping rectangle follows the image's affine transform. CSS custom properties are resolved before the value is parsed, explicit `inherit` uses the parent's computed clip value, and invalid computed values fall back to the initial `auto` value. Added pixel regressions in the existing `image_element_test.go`; no new test file was created.

Normative scope: viewport clipping and the legacy `clip` property are specified by SVG 1.1 §14.3.3–§14.3.4; SVG 2 delegates relevant clipping behavior to CSS Masking. The image viewport implementation is a compatibility extension tracked alongside the SVG 1.1 baseline and SVG 2 profile, not a claim that every SVG 1.1 viewport/reference element is complete.

Evidence: **Authored — unverified**. No Go execution, gofmt, compilation, vet, fuzzing, or independent renderer comparison is claimed. Next L951: verify the existing Symbol-to-SVG instance viewport compositor with explicit `clip:auto` and `clip:rect()` regressions, including viewBox mapping, use x/y placement, transform composition, and intersection with the instance viewport. Keep regressions in `nested_test.go`.


## L951 — SVG legacy clip property on Symbol instances (2026-12-17)

Added pixel regressions in the existing `nested_test.go` for `clip:rect()` and `clip:auto` on a Symbol instantiated through `use`. The tests cover Symbol viewBox user coordinates, use width/height overrides, non-zero use x/y, and a transformed use host. A Symbol instance is promoted to an SVG viewport by the existing `use` renderer, so its computed clip value is handled by the nested-SVG viewport compositor. No separate clipping implementation was added.

Coordinate distinction: Symbol placement is controlled by the referencing `use` element and its viewport mapping. `refX`/`refY` belong to Marker semantics, not Symbol. Normative references: SVG 1.1 §14.3.3–§14.3.4 and SVG 2 §5.4.2 / §5.5.1.

Evidence: **Authored — unverified**. The tests have not been executed, and no gofmt, compilation, vet, fuzzing, or independent renderer comparison is claimed. Next L952: audit and implement the legacy `clip` property for `foreignObject`, including its CSS viewport sizing, transform mapping, and interaction with the HTML fragment compositor. Keep regressions in the existing `foreign_object_test.go`.


## L952 — zero-sized foreignObject is non-rendering (2026-12-17)

Implemented the SVG geometry rule that a `foreignObject` with a zero used width or height establishes an empty rendering region. The renderer now resolves its CSS/XML geometry dimensions and existing min/max constraints before deciding whether it can contribute content. A zero-sized viewport returns without traversing HTML descendants; a positive-sized viewport still reports `ErrUnsupportedElement` with an explicit HTML-integration diagnostic.

Added grouped cases in the existing `engine_viewport_test.go`: zero XML width, zero XML height, zero CSS width, and positive-size unsupported behavior. No separate test file was created.

Normative scope: SVG 2 Geometry Properties §7.8 specifies zero as the used value for auto-sized foreignObject dimensions; SVG 1.1 §5. foreignObject establishes a viewport for foreign content. This slice covers empty used dimensions only. It does not implement HTML parsing, CSS layout, replaced-content sizing, transformed viewport clipping, or the legacy `clip` property on positive-sized foreignObject.

Evidence: **Authored — unverified**. Tests, gofmt, compilation, vet, and independent renderer comparison have not been executed. Next L953: define and implement the minimum bounded foreign-content integration architecture (namespace-aware HTML fragment parsing, CSS/layout subset, viewport clipping/compositing, and resource limits) before adding positive-size foreignObject pixel tests. Keep tests consolidated in existing viewport/render test files.


## L953 — foreignObject ordered fragment content capture (2026-12-17)

Extended the XML node model with an ordered mixed-content sequence for descendants of SVG `foreignObject`. Text runs and child elements are retained in document order; namespace URIs remain attached to each element so XHTML elements cannot alias SVG elements by local name. The parser enforces a 1 MiB aggregate character-data limit across foreignObject subtrees in addition to existing document depth/count/input limits.

Grouped regressions in `engine_viewport_test.go` cover text/element interleaving, nested XHTML text, nested SVG namespace identity, and text-budget rejection. This is not an HTML parser or renderer: HTML error recovery, CSS cascade/layout, text shaping, painting, viewport compositing, and positive-size foreignObject support remain unimplemented.

Evidence: **Authored — unverified**. No Go test execution, gofmt, compilation, vet, fuzzing, or independent renderer comparison is claimed. Next L954: add a namespace-filtered, bounded XHTML layout tree and initial block/inline formatting primitives without changing positive-size foreignObject's explicit unsupported result.


## L954 — bounded XHTML layout-tree foundation (2026-12-17)

Introduced `foreignLayoutNode` and `buildForeignLayoutTree` to convert ordered foreignObject mixed content into a bounded XHTML-oriented structure. The builder accepts XHTML namespace nodes, preserves text and child order, classifies a small block-tag set and inline tags, keeps a small inline-style allowlist, and retains nested SVG as an atomic item. Resource limits: 10,000 layout items, depth 128, 64 declarations per style attribute, and 16 KiB per style attribute. Active/embedding HTML elements and non-XHTML/non-SVG namespaces fail explicitly with `ErrUnsupportedElement`.

This stage does not compute layout or render content. CSS cascade, inherited computed values, line breaking, text shaping, box geometry, SVG nested-content painting, and viewport compositing remain open. Positive-sized foreignObject still returns `ErrUnsupportedElement` from the renderer.

Tests added to existing `engine_viewport_test.go` cover mixed content classification, inline style retention/filtering, resource budget, namespace rejection, and active-element rejection. Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, fuzz, or browser-comparison result is claimed. Next L955: deterministic block/inline box construction and bounded text-run wrapping, with no renderer activation yet.


## L955 — deterministic foreignObject box-layout primitives (in progress, 2026-12-17)

Introduced `foreignLayoutBox`, `foreignLayoutLine`, `layoutForeignObject`, absolute-length parsing, and bounded margin/padding edge parsing. The pass creates block boxes in document order, forms simple inline text lines, collapses normal/nowrap whitespace, handles pre/pre-wrap newlines, and wraps using a deterministic provisional character-advance estimate. Supported lengths are non-negative absolute values in unitless px, px, in, cm, mm, pt, and pc. Limits include a 4,096-line cap and a 1,000,000 CSS-pixel layout extent cap.

Not browser-equivalent: no font metrics/shaping/fallback, no CSS cascade, no percentage/em/rem lengths, no complete box sizing, no painting, and nested SVG layout returns an explicit unsupported error. Positive-size foreignObject rendering remains disabled. Tests authored but not run; evidence **Authored — unverified**.


## L956 — foreignObject inline metric inheritance (2026-12-17)

The bounded XHTML layout primitive now resolves the allowlisted font-size and white-space properties on inline descendants and carries those computed provisional metrics through nested inline descendants. Text advance estimation and wrapping use the effective inline font size rather than silently applying the containing block's metric. Invalid/unsupported inline metric values fail closed. This remains a layout-model improvement only: it does not implement CSS cascade, font shaping, bidi, or pixel painting, and positive-sized foreignObject remains explicitly unsupported.

Grouped tests were added to engine_viewport_test.go; no new test file was created. Evidence: **Authored — unverified**; no local Go execution, formatting, compilation, vet, fuzzing, or browser comparison is claimed.


## L957 — foreignObject inline whitespace continuity (2026-12-17)

The bounded XHTML formatter now preserves a pending collapsed-space token across text-node and nested-inline boundaries, avoiding independent per-node trimming. Leading/trailing collapsible whitespace is omitted at the formatting-context edges; block boundaries terminate pending whitespace. pre/pre-wrap preserve tabs and spaces, with a deterministic four-cell tab advance and provisional pre-wrap line wrapping. This is not full CSS Text conformance, shaping, or browser line layout.

Grouped coverage is in engine_viewport_test.go. Evidence: **Authored — unverified**; tests, formatting, compilation, vet, and browser comparison have not been run. Positive-sized foreignObject remains explicitly unsupported.


## L958 — foreignObject forced line breaks and line budgets (2026-12-17)

The layout primitive distinguishes explicit pre/pre-wrap breaks from soft wraps. Repeated and trailing explicit newlines retain empty line boxes; empty lines count toward maxForeignObjectLayoutLines and trigger ErrDocumentTooComplex when the cap is exceeded. Soft wraps at collapsible whitespace do not carry a leading separator to the next line. This remains provisional text layout, not full CSS Text conformance.

Tests are grouped in engine_viewport_test.go. Evidence: **Authored — unverified**; no Go execution, formatting, compilation, vet, or browser comparison is claimed. Positive-sized foreignObject remains unsupported.


## L959 — foreignObject bounded height and overflow geometry (2026-12-17)

Explicit CSS height now bounds the layout box's content height; descendant line and block geometry remains available as overflow content. overflow:hidden records a padding-box clip rectangle, and overflow:visible leaves clipping disabled. Nested block flow includes bottom margins in the parent's next-child position. Clip rectangles are metadata only at this stage and are not yet applied by the raster renderer.

Tests are grouped in engine_viewport_test.go. Evidence: **Authored — unverified**; no Go tests, formatting, compilation, vet, or browser comparison are claimed. Positive-sized foreignObject remains unsupported.


## L960 — foreignObject nested clip intersection (2026-12-17)

Each layout box now carries an effective clip rectangle. The foreignObject viewport seeds the clip chain; overflow:hidden intersects its padding-box bounds with the inherited clip, and descendants inherit the resulting rectangle. Empty intersections remain zero-area. This is metadata only and is not yet consumed by the raster renderer.

Tests are grouped in engine_viewport_test.go. Evidence: **Authored — unverified**; no Go tests, formatting, compilation, vet, or browser comparison are claimed. Positive-sized foreignObject remains unsupported.


## L961 — foreignObject affine clip mapping (2026-12-17)

An effective axis-aligned layout clip can now be mapped through an affine matrix as a four-corner polygon. The helper preserves rotated/skewed geometry rather than widening it to an axis-aligned bounding rectangle and rejects invalid or overflowing inputs. It is not yet connected to the renderer or polygon clipping.

Tests are grouped in engine_viewport_test.go. Evidence: **Authored — unverified**; no Go tests, formatting, compilation, vet, or browser comparison are claimed. Positive-sized foreignObject remains unsupported.

## L967 plan — foreignObject paint operations and nested SVG surface boundary (2026-12-17)

L966 completed device-space clip propagation and shared-budget intermediate-surface ownership. L967 now specifies the next end-to-end bridge: an ordered paint-operation representation for layout boxes, text runs, and nested SVG; explicit source-order preservation; finite local geometry; inherited clip metadata; and isolated nested-SVG rendering into a budget-owned intermediate surface. Unsupported operations must fail explicitly rather than disappear. Positive-size foreignObject remains unsupported until painting, nested SVG, clipping, opacity, and cleanup are integrated. Regressions remain in engine_viewport_test.go; no new test file is planned. Status: **Planned**; no code or test execution is claimed yet.

## L967 progress — preserve source nodes for foreignObject paint planning (2026-12-17)

Extended foreignLayoutNode with a reference to its originating svgNode. XHTML layout nodes and nested-SVG atomic items now retain the exact source node; nested SVG therefore keeps its original descendants and attributes available for a later isolated render operation. Added a grouped regression in engine_viewport_test.go covering XHTML namespace identity, nested SVG identity, and retained nested SVG child content. This does not yet create paint operations or render HTML/SVG content. Positive-size foreignObject remains explicitly unsupported.

Evidence: **Authored — unverified**. Go tests, gofmt, compilation, vet, fuzzing, and independent browser comparison have not been run. Next L967 increment: define the ordered paint-operation representation and validate layout/source-tree correspondence before adding raster painting.

L967 progress — introduced ordered `foreignLayoutPaintItem` records for box entry, finalized text lines, and block-child placement. Each layout box retains the sequence in which these items occur, while the aggregate count is bounded by a layout-wide counter. A grouped regression verifies that inline text surrounding a block child remains ordered. This preserves information needed by a later painter but does not paint backgrounds or glyphs. Nested SVG integration remains unsupported. Positive-size foreignObject remains disabled. Evidence: authored — unverified.

L967 follow-up — box paint items now retain the owning layout box, whose metadata includes original source-node identity and parsed inline styles. The grouped regression verifies the original XHTML element, background-color declaration, and box-operation ownership. This is still preparatory metadata; no visible rendering behavior is enabled.

L968 progress — added standalone XHTML box background painting for supported `background-color` values. The primitive transforms box geometry, intersects inherited device-space clipping, uses the bounded antialiased mask path, and releases temporary mask budget. Tests cover clipping and invalid input. No end-to-end foreignObject paint traversal is enabled; text, nested SVG, and group compositing integration remain pending. Positive-size foreignObject remains disabled. Evidence: authored — unverified.

L968 follow-up — ordered box-background paint traversal now dispatches box operations and nested block boxes in source order, applying accumulated device-space clipping. Rendering is transactional through a budget-owned staging surface; unimplemented text and unknown operations fail closed before destination composition. Tests cover nested backgrounds and rollback/resource release. No positive-size foreignObject rendering is enabled.

L969 groundwork: additional regression cases cover transformed translucent box backgrounds and failure-before-commit for invalid accumulated clips. Text rendering is still unsupported; no new SVG 1.1 conformance claim is made.


## L983 plan — reachable foreignObject text integration (2026-12-17)

L982 provides an internal glyph-backed line painter and ordered font-family fallback, but the ordinary SVG traversal still rejects positive-size `foreignObject` before layout construction. L983 is therefore a planned integration phase, not completed rendering support.

The implementation sequence is: (1) resolve x/y/width/height, active viewport, CSS/user-unit mapping, element transforms, and inherited/viewport clip intersection exactly once; (2) define deterministic inherited/computed XHTML values for the bounded properties consumed by layout and paint; (3) make font metrics and raster-mask units explicit through a backward-compatible optional metrics contract rather than guessing scale from glyph bounds; (4) connect layout and ordered paint operations transactionally through the budget-owned staging surface, preserving render-scoped font-face cleanup; and (5) keep nested SVG unsupported until its isolated rendering, ID/resource scope, transforms, clipping, opacity, and cleanup are integrated.

Tests remain grouped in `engine_viewport_test.go`, with additions to common renderer tests only when needed. Required end-to-end cases include zero/positive dimensions, x/y and transforms, clipping, style inheritance, registered-font success, missing-font/fallback behavior, unsupported nested SVG, destination atomicity, provider cleanup, and budget boundaries. Acceptance requires focused/full Go tests, vet, race checks where supported, separate adapter-module tests, and independent-renderer comparison with the same explicit font.

Non-goals: general HTML parsing, browser CSS, shaping, bidi, ligatures, textPath, vertical writing, external fonts, network/filesystem access, and arbitrary nested SVG rendering. Root runtime remains standard-library-only.

**Status: Planned — authored only.** Positive-size foreignObject remains fail-closed; no user-visible rendering support or test pass is claimed.


L983 progress — added a bounded local geometry resolver for SVG foreignObject x/y/width/height using the active viewport and computed font context. It applies existing SVG geometry size constraints, retains zero-size geometry, and rejects invalid context/results and excessive extents. Grouped tests cover percentage/em resolution and invalid/zero cases. This helper is not yet connected to renderNode; positive-size HTML integration remains unsupported. Evidence: authored — unverified; no Go validation or browser comparison claimed.


L983 progress — added a transformed device-space foreignObject viewport clip helper. It retains the transformed quadrilateral and intersects it with destination bounds; ancestor SVG clipping remains the responsibility of the surrounding render layer. Tests are grouped in engine_viewport_test.go. The helper is not yet connected to ordinary SVG traversal, so this is not a protocol support claim. Evidence: authored — unverified.


L983 progress — the foreign layout painter now has a clipped entry point that intersects the outer transformed foreignObject viewport polygon with XHTML box/overflow clips before staging-layer commit. Invalid clips fail before destination mutation. Grouped pixel/rollback tests were added to engine_viewport_test.go. This helper is not yet wired into ordinary SVG traversal; no positive-size foreignObject support claim is made. Evidence: authored — unverified.


L983 progress — added a bounded bridge for inherited SVG text properties (font size, family, style, weight, white-space, and color) into XHTML layout metrics. It excludes SVG fill/stroke paint properties and rejects unsupported values. Grouped tests cover inheritance and fail-closed behavior. The helper is not connected to normal SVG traversal; no foreignObject protocol support claim. Evidence: authored — unverified.


L983 progress — added affine device-font metrics (transformed CSS-em axis lengths and minimum/maximum singular scales), with tests for identity, anisotropic scale, rotation, shear, and invalid transforms. This is a geometry contract only, not connected to font rasterization or SVG traversal. The existing glyph API lacks an explicit requested-size parameter; no font-size scaling or protocol support is claimed. Evidence: authored — unverified.


L983 update — introduced optional `FontFaceAtSize` with CSS-pixel glyph-mask, bounds, advance, and kerning units. foreignObject painter requests this contract using computed CSS font-size; legacy faces remain source-compatible but are rejected for sized foreignObject painting. This does not connect foreignObject to ordinary SVG traversal or increase protocol coverage. Authored — unverified.


L983 update — added authored painter-level tests for explicit CSS font size, non-uniform affine raster coverage, and fail-closed legacy-face rollback. These tests are not locally executed; ordinary SVG traversal remains unconnected and protocol support is unchanged.


L983 update — introduced an optional explicit-size vertical font metrics contract (ascent, descent, line gap) with bounded validation and consolidated tests. It is provider groundwork only; current line baseline is unchanged and the normal SVG traversal remains disconnected.


L983 update — the painter now consumes explicit-size ascent/descent/line-gap metrics to calculate a shared baseline for mixed inline runs, and rejects insufficient line boxes before glyph painting. Consolidated tests cover aggregation, rejection and measured affine paint. Per-glyph fallback metrics remain unresolved; ordinary SVG traversal remains disconnected.


L983 follow-up — line baseline metrics now follow the actual per-glyph fallback face selected by the supported glyph lookup, and unused fallback faces are excluded. Added tests for primary/fallback aggregation and unused-face isolation. Shaping/cluster fallback remains out of scope; ordinary SVG traversal is still disconnected.


L984 progress — connected positive-size foreignObject traversal to bounded XHTML tree construction, inherited text metrics, layout and the clipped transactional painter. The x/y viewport translation is composed once with the active SVG transform; transformed viewport clipping is passed to the painter; group opacity is applied at the single staging commit. Grouped end-to-end tests were authored for Render traversal, viewport clipping and fail-closed font-provider absence. Tests are unverified. Nested SVG rendering and complete reference/compositing interaction coverage remain open.


L985 update — added end-to-end authored tests for foreignObject clip-path, mask, and opacity composition. They verify that SVG effects wrap the complete XHTML surface rather than being independently applied to child boxes. The tests are unverified. Nested SVG content remains explicitly unsupported by the XHTML flow stage and is the next integration item; no complete foreignObject conformance claim is made.


L985 follow-up — foreignObject `<use>` reference traversal has a new authored Render regression for x/y placement. L986 guard coverage confirms nested SVG node identity/subtree retention and explicit fail-closed layout rejection. These tests are unverified. Nested SVG painting, viewport mapping and rollback remain outstanding.


L986: added a bounded fixed-size nested SVG layout paint item. The implementation retains the source subtree, places the nested viewport in mixed XHTML flow order, and advances flow by its explicit viewport height. Percentage/intrinsic sizing and actual delegated painting remain unsupported and fail closed. Regression authored, not executed.


L986/L987 — foreignObject nested SVG: the XHTML layout tree retains SVG-namespaced descendants as ordered replaced-content items and accepts only explicit positive fixed width/height. L986 adds finite/non-negative flow-position checks and caps the aggregate flow end at the existing one-million-CSS-pixel layout extent. Grouped regression cases live in `engine_viewport_test.go`. Actual nested SVG delegation remains unsupported: `paintForeignLayoutTreeClippedOpacity` fails closed for `foreignPaintNestedSVG`. L987 plans a budget-owned delegated render transaction with ordinary `renderNode` traversal, shared document references/resources, viewport mapping, clip intersection, source-order preservation, and rollback tests. Evidence: **Authored — unverified**; no Go execution or independent renderer comparison is claimed.


L987 — foreignObject nested SVG paint delegation: the ordered painter accepts a narrow delegate callback. The SVG traversal allocates a budget-owned nested render surface, calls the existing `renderNode` with the current document IDs, gradients/patterns, use/clip stacks, inherited SVG style, and shared temporary-surface budget, then clips the completed result to the inherited XHTML polygon before compositing it into the foreignObject staging layer. The outer foreignObject destination is committed only after the complete tree succeeds. A grouped end-to-end red-rectangle regression checks flow placement and the outer viewport boundary in `engine_viewport_test.go`. Evidence: **Authored — unverified**.

L988 follow-up: verify nested x/y and viewBox/preserveAspectRatio mapping, transformed viewport clipping, CSS inheritance/custom properties across namespace boundaries, local and outer references/paint servers, use cycles, clip/mask/filter, byte-for-byte rollback, and resource-scope release. No full foreignObject conformance claim until these tests and browser comparisons are complete.


L988 — nested SVG viewport integration: grouped end-to-end pixel tests cover a non-zero viewBox origin with preserveAspectRatio `xMidYMid meet`, `xMidYMid slice`, and `none`. The cases combine nested SVG x/y with foreignObject translation and assert viewport clipping. The existing nested SVG `renderNode` path remains responsible for viewBox and preserveAspectRatio mapping; the foreignObject delegate supplies the flow translation and inherited XHTML clip only. Tests are grouped in `engine_viewport_test.go` and configure the required font provider. Evidence: **Authored — unverified**. L989 will cover local/document references, use cycles, clip/mask interactions, CSS inheritance boundaries, byte-for-byte rollback, and temporary-surface accounting.


L989 — nested SVG paint-server and transaction coverage: added a nested-local linearGradient rendering case and an injected delegate-failure rollback test. The latter verifies earlier XHTML background paint remains staged, destination bytes remain unchanged on error, and temporary pixel accounting returns to zero. Tests are grouped in `engine_viewport_test.go`. Evidence: **Authored — unverified**. L990 covers outer/nested reference boundaries, cyclic use, clipPath/mask intersection, inherited style, and allocation-failure accounting.


L990 — cross-boundary nested SVG references and inherited paint: tests now cover an outer-document linearGradient referenced inside nested SVG, host `currentColor` inheritance with XHTML background isolation, and termination of a cyclic nested `use` graph. Tests are grouped in `engine_viewport_test.go`. Evidence: **Authored — unverified**. L991 covers clipPath/mask intersections, CSS custom-property scope, and failure-path temporary resource accounting.


## 2026-12-18 — feImage empty same-document fragment subregion

For SVG 1.1 Filter Effects §§15.7.3 and 15.18, an empty primitive subregion produces no visible fragment pixels. filter.go now retains the transparent primitive result surface but skips nested fragment rasterization when the computed region is empty. Preflight still checks fragment validity, target existence, cycles, and reference-depth limits. Grouped regression: TestSVGFilterFeImageEmptyPrimitiveRegionSkipsFragmentRasterization in filter_test.go.

Evidence: authored — unverified. Local Go tests and independent renderer comparison have not been run.


## 2026-12-18 — transformed/clipped empty feImage subregions

SVG 1.1 §15.7.3: primitive subregion coordinates are transformed into device space and hard-clipped to the filter region. Added `TestSVGFilterFeImageTransformedEmptyPrimitiveRegion` in `filter_test.go` for a translated positive-area region wholly outside the viewport and an explicitly positioned region wholly outside the filter region. Both must resolve to empty rectangles before feImage subtree rasterization.

Evidence: authored — unverified; no local Go execution or independent renderer comparison claimed.


## 2026-12-18 — raster payload validation parity for empty filters

Added valid and truncated JPEG/GIF data-URI cases to `TestSVGFilterJPEGAndGIFPayloadValidationForEmptyRegion` in `filter_test.go`. The empty-overall-filter path must fully decode supported raster payloads, reject incomplete streams, and release temporary pixel reservations and embedded-resource accounting.

Evidence: authored — unverified; no local Go execution or independent renderer comparison claimed.


## 2026-12-18 — reference-depth validation with empty feImage subregion

Added `TestSVGFilterFeImageReferenceDepthIsBoundedForEmptyPrimitiveRegion`: a same-document feImage chain exceeding the configured reference depth remains rejected even though its terminal primitive has zero area. Empty raster output does not waive structural reference validation.

Evidence: authored — unverified; no local Go execution or independent renderer comparison claimed.


## 2026-12-18 — embedded raster exact decoded-byte boundary

L1088 adds a valid PNG fixture with a CRC-correct ancillary text chunk sized so the complete decoded payload is exactly the configured embedded-resource byte ceiling. The regression exercises `decodeEmbeddedSVGImage`, verifies the 1×1 raster result, and checks that releasing it restores temporary pixel and embedded-source-byte accounting. Test is grouped in the existing `image_element_test.go`.

Evidence: **Authored — unverified**. This does not establish execution, visual parity, or complete SVG 1.1 image conformance.


L1089 — extended the valid exact-limit embedded PNG regression to cover both Base64 and percent-encoded RFC 2397 payloads using the same byte-identical decoded image stream. Both paths assert successful production decode and complete temporary budget release. Grouped in `image_element_test.go`. Evidence: **Authored — unverified**.


L1090 — image `meet` plus `overflow:visible`: added a grouped raster render regression confirming the intrinsic image is centered and its unused letterbox bands remain transparent. Existing `slice` overflow cases continue to cover actual source overflow. Test is in `image_element_test.go`. Evidence: **Authored — unverified**.


L1091 — image `none` scaling with visible overflow: added an end-to-end regression confirming non-uniform scaling fills the positioning rectangle and paints nothing outside it. Grouped in `image_element_test.go`. Evidence: **Authored — unverified**.


L1092 — transformed image meet geometry: added a render regression combining `xMidYMid meet`, element translation, and non-uniform scaling. It checks transformed source-color placement and transparent letterbox/outside pixels. Grouped in `image_element_test.go`. Evidence: **Authored — unverified**.


L1093 — rotated image viewport: added a `meet`-mode render regression for a rotated image element. It asserts transformed source samples and transparent axis-aligned bounding-box corners, exercising inverse mapping rather than bounding-box fill. Test is grouped in `image_element_test.go`. Evidence: **Authored — unverified**.


L1094 — ancestor clipPath/image transform intersection: added a rotated raster-image regression beneath a user-space ancestor clipPath. It checks visible intersection pixels and transparency on both sides of the intersection. Grouped in `image_element_test.go`. Evidence: **Authored — unverified**.


L1095 — nested ancestor clipPaths: added a translated/scaled raster-image test under two nested user-space clipPaths. It checks intersection pixels and transparent pixels outside the nested clipping result. Grouped in `image_element_test.go`. Evidence: **Authored — unverified**.


L1096 — direct image clipPath parity: added `TestDrawSVGImageDirectClipPathMatchesAncestorClipPath` to the existing `image_element_test.go` group. The direct image clip uses image-local user-space coordinates; a separately defined ancestor clip uses the corresponding transformed parent-space rectangle. The fixture compares complete raster output and checks intersection and exterior pixels. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison are still required.



L1097 — image objectBoundingBox clipPath transform mapping: added `TestDrawSVGImageObjectBoundingBoxClipPathMatchesParentSpaceClip` to the existing `image_element_test.go` group. A fractional object-bounding-box clip on a non-square image is compared pixel-for-pixel with its equivalent parent-space clip after translation and non-uniform scaling. Interior and exterior pixels are asserted. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.



L1098 — fractional image object bounds under nested transforms: added `TestDrawSVGImageFractionalObjectBoundsClipPathWithNestedTransforms` to `image_element_test.go`. A non-zero-origin, fractional-size image is clipped in object-bounding-box units beneath nested affine transforms and compared pixel-for-pixel with the equivalent parent-space clip. Evidence: **Authored — unverified**; exact raster expectations require local Go execution and independent renderer comparison.



L1099 — image objectBoundingBox clipping inside nested SVG viewport: added `TestDrawSVGImageObjectBoundingBoxClipInNestedSVGRestoresOuterViewport` to the existing `image_element_test.go`. The fixture uses a non-zero viewBox origin, non-zero nested viewport position, and an objectBoundingBox clip on an image; it checks transformed clip interior/exterior pixels and a following percentage-sized outer sibling to detect leaked nested viewport state. Evidence: **Authored — unverified**; Go execution and independent renderer comparison remain required.



L1100 — image clip unit parity across nested SVG viewport modes: added `TestDrawSVGImageClipUnitsMatchInsideNestedSVGPreserveAspectRatioModes` to `image_element_test.go`. Table-driven meet, slice, and none cases compare complete raster output for equivalent objectBoundingBox and userSpaceOnUse clips on the same nested image. Evidence: **Authored — unverified**; Go execution and independent renderer comparison remain required.



L1101 — nested image clip and ancestor clip intersection: added `TestDrawSVGImageNestedObjectClipIntersectsAncestorClipAcrossViewportModes` to `image_element_test.go`. For meet, slice, and none, an image-level objectBoundingBox clip is intersected with a parent user-space clip and compared byte-for-byte with the equivalent image-local userSpaceOnUse clip. Assertions cover intersection boundaries and a later unclipped sibling. Evidence: **Authored — unverified**; Go execution and independent renderer comparison remain required.



L1102 — image clip versus nested SVG viewport overflow: added `TestDrawSVGImageClipIntersectsNestedViewportOverflowAcrossModes` to `image_element_test.go`. Meet, slice, and none cases compare objectBoundingBox and equivalent userSpaceOnUse image clips under nested viewport overflow hidden/visible. Assertions distinguish clipped overflow from visible image paint outside the nested viewport and verify a following sibling remains unaffected. Evidence: **Authored — unverified**; Go execution and independent renderer comparison remain required.



L1103 — visible nested image overflow with ancestor clipPath: added `TestDrawSVGImageVisibleNestedOverflowIntersectsAncestorClip` to `image_element_test.go`. Meet, slice, and none cases apply an ancestor user-space clip to a nested SVG with overflow visible and compare image objectBoundingBox clipping against equivalent image-local userSpaceOnUse clipping. Assertions cover visible overflow retained inside the ancestor clip, excluded regions, and following-sibling isolation. Evidence: **Authored — unverified**; Go execution and independent renderer comparison remain required.



L1104 — nested image viewport failure cleanup and retry: added `TestDrawSVGImageNestedViewportFailureReleasesSurfaceAndAllowsRetry` to the existing `image_element_test.go`. A malformed embedded image deterministically fails after the nested SVG viewport staging surface is allocated but before that surface is composited. The test asserts destination atomicity, zero outstanding temporary pixels, restoration of a caller-owned viewport context, and a successful retry with the same budget followed by sibling rendering. Evidence: **Authored — unverified**; local Go execution remains required.



L1105 — nested image transform failure recovery: added `TestDrawSVGImageNestedTransformFailureRestoresClipStackAndAllowsRetry` to the existing `image_element_test.go`. A finite but extremely large image transform causes non-finite transformed paint bounds only after the embedded PNG has decoded successfully. The test then verifies nested and ancestor staging cleanup, viewport restoration, clip-stack cleanup, corrected-transform retry, and sibling rendering. This specifically exercises the image-paint failure point rather than an earlier SVG transform-validation failure. Evidence: **Authored — unverified**; Go execution remains required.



L1106 — nested image temporary pixel-budget exhaustion and retry: added `TestDrawSVGImageNestedViewportAndAncestorClipBudgetFailuresRecover` to `image_element_test.go`. The table-driven cases independently exhaust the budget at nested viewport surface allocation and at the ancestor clip mask allocation after successful 2×2 embedded PNG decoding. Both verify the exact `ErrTemporaryPixelLimit`, destination atomicity, preservation of caller-owned reservations, viewport restoration, clip-reference-stack cleanup, and successful retry after the caller releases its reservation. Evidence: **Authored — unverified**; local Go execution remains required.



L1107 — nested image decode at the aggregate temporary pixel boundary: added `TestDrawSVGImageNestedViewportDecodeExactTemporaryPixelBoundary` to `image_element_test.go`. A 48-pixel nested viewport surface plus the embedded 2×2 image's four decoded pixels is tested at the exact 16 Mi-pixel budget boundary and one pixel beyond it. The test checks exact-boundary success, `ErrTemporaryPixelLimit` one pixel over, unchanged destination on failure, preservation of caller reservations, viewport restoration, release of the viewport layer, and retry. Evidence: **Authored — unverified**; local Go execution remains required.



L1108 — fractional nested viewport budget with non-origin raster bounds: added `TestDrawSVGImageFractionalNestedViewportBudgetWithNonOriginBounds` to `image_element_test.go`. The test uses destination bounds `(-3,5)-(5,11)` (48 allocated raster pixels) and a fractional nested viewport of 4.5×3.25 user units. Exact 52-pixel headroom must succeed; 51 pixels must return `ErrTemporaryPixelLimit`. It verifies destination atomicity on failure, preservation of caller reservations, viewport restoration, clip-stack cleanup, and successful retry. Evidence: **Authored — unverified**; local Go execution remains required.

L1109 — percentage image geometry in fractional nested viewport: added `TestDrawSVGImagePercentagesUseFractionalNestedViewport` to `image_element_test.go`. The embedded image uses percentage x/y/width/height inside a nested SVG whose viewport and viewBox are fractional. Pixel assertions verify percentage resolution against the nested viewBox dimensions rather than the outer viewport. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1110 — percentage image geometry across nested viewBox meet/slice: added `TestDrawSVGImagePercentagesFollowNestedViewBoxMeetSliceMapping` to `image_element_test.go`. Table-driven meet/slice cases use percentage image geometry in a 3×3 viewBox mapped into a fractional 4.5×3.25 nested viewport. Pixel assertions check the resulting image interior and exterior. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1111 — transformed fractional nested viewport, clipping, and sibling isolation: added `TestDrawSVGImagePercentagesUnderTransformedNestedViewportKeepSiblingIsolation` to `image_element_test.go`. The case combines ancestor translation/non-uniform scale, fractional nested SVG viewport, meet alignment, percentage image geometry, and a following sibling. Pixel assertions cover transformed paint, transparent exterior regions, and sibling isolation. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1112 — transformed nested viewport and ancestor clipPath intersection: added `TestDrawSVGImageTransformedNestedViewportIntersectsAncestorClipPath` to `image_element_test.go`. A translated ancestor group applies a user-space clipPath around a nested SVG viewport with overflow clipping and a percentage-sized embedded image. Assertions cover the effective intersection, both non-overlap regions, and following sibling isolation. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1113 — fractional ancestor clip edges under non-uniform transform: added `TestDrawSVGImageNonUniformTransformFractionalAncestorClipEdges` to `image_element_test.go`. The fixture applies a fractional user-space clipPath through a non-uniformly scaled ancestor to an image within a nested SVG viewport. Pixel checks cover interior/exterior clip edges, viewport boundaries, and following sibling isolation. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1114 — fractional translation and clip coverage under non-uniform scale: added `TestDrawSVGImageFractionalTranslationAndScalePreserveClipCoverage` to `image_element_test.go`. The test combines a fractional ancestor translation with non-uniform scaling and intersects a fractional user-space clipPath with nested SVG viewport clipping. It samples fully included/excluded pixel centers and verifies following sibling isolation. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.
L1115 — partial coverage at transformed fractional clip edges: added `TestDrawSVGImageFractionalTransformedClipEdgesRetainPartialCoverage` to `image_element_test.go`. A fractional user-space clip rectangle is transformed by fractional translation and non-uniform scaling around an embedded image in a nested SVG viewport. Assertions inspect partial-alpha boundary pixels, excluded samples, and sibling isolation. Evidence: **Authored — unverified**; local execution and independent renderer comparison are still required.
L1116 — fractional ancestor clip intersecting nested viewport overflow: added `TestDrawSVGImageFractionalClipIntersectionWithNestedViewport` to `image_element_test.go`. The fixture combines a fractional user-space ancestor clipPath, fractional translation, non-uniform scaling, and nested SVG overflow clipping. It checks opaque intersection interior, partial-alpha effective edges, excluded pixels, and sibling isolation. Evidence: **Authored — unverified**; local execution and independent renderer comparison remain required.


L1117 — nested image viewBox meet/slice under transformed ancestor clipping: added `TestDrawSVGImageNestedViewBoxMeetSliceRespectAncestorClip` to `image_element_test.go`. Table-driven `xMidYMid meet` and `slice` cases reuse the same nested viewport and transformed user-space ancestor clip; pixel assertions distinguish meet letterboxing from slice coverage, verify a shared interior sample, transparent pixels beyond the effective clip, and following-sibling isolation. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.


L1118 — non-zero nested viewBox origin with preserveAspectRatio none under ancestor clipping: added `TestDrawSVGImageNonZeroViewBoxOriginNonePreservesAncestorClip` to `image_element_test.go`. The nested viewport maps viewBox `10 20 2 4` into a differently proportioned viewport using `preserveAspectRatio="none"`; an ancestor clip under translation and non-uniform scaling constrains the embedded image. Assertions sample an opaque interior, pixels outside the effective clip/viewport, and following sibling isolation. Evidence: **Authored — unverified**; local Go execution and independent renderer comparison remain required.


L1119 — non-zero nested viewBox origin with meet/slice alignment under ancestor clipping: added `TestDrawSVGImageNonZeroViewBoxOriginMeetSliceRespectAncestorClip` to the existing image test group. Table-driven `xMidYMid meet` and `slice` cases share a non-zero-origin viewBox, anisotropic viewport, transformed user-space ancestor clip, and embedded image; assertions distinguish meet letterboxing from slice coverage and verify clip exterior and sibling isolation. Status: **Authored — unverified**.


L1120 — fractional viewport placement and non-zero viewBox origin with meet/slice: added `TestDrawSVGImageFractionalNonZeroViewBoxMeetSliceClipEdges` to the existing image test group. Both alignment modes use fractional viewport coordinates and dimensions, fractional non-zero viewBox coordinates, and a transformed fractional ancestor clip. The test scans for partial-alpha edge coverage, opaque image content, transparent excluded pixels, and an unaffected following sibling. Status: **Authored — unverified**.


L1121 — fractional `preserveAspectRatio` alignment matrix under nested viewport/ancestor clipping: added `TestDrawSVGImageFractionalViewBoxAlignmentMeetSliceClip` to `image_element_test.go`. Six cases cover `xMinYMin`, `xMidYMid`, and `xMaxYMax` with both `meet` and `slice`, using fractional viewport/viewBox geometry and a transformed user-space ancestor clip. Each case checks partial-alpha clip edges, opaque image content, transparent excluded area, and following sibling isolation. Status: **Authored — unverified**.


L1122 — colored embedded raster bands expose viewBox alignment offsets: added `embeddedAlignmentPatternPNG` and `TestDrawSVGImageColoredBandsExposeViewBoxAlignmentOffsets` to `image_element_test.go`. The generated 8×8 raster varies color across both axes; six nested viewport cases cover min/mid/max alignment with meet/slice. The test samples the rendered viewport, requires multiple opaque raster colors, and verifies that each alignment produces a distinct sampled color signature within its mode. Status: **Authored — unverified**.


L1123 — stable solid raster bands for alignment identity: added `embeddedVerticalBandsPNG` and `TestDrawSVGImageVerticalBandsIdentifyMeetSliceAlignment` to `image_element_test.go`. The fixture uses three broad vertical RGB bands. `meet` uses a wide viewport and a center sample that remains inside the image for all x alignments; `slice` uses a portrait viewport to force horizontal source cropping and samples three interior columns. The test requires opaque samples and distinct sampled color sequences for min/mid/max. Status: **Authored — unverified**.


L1124 — RGB-classified bands and isolated vertical alignment: added `classifyAlignmentBand`, `embeddedHorizontalBandsPNG`, and `TestDrawSVGImageHorizontalBandsIdentifyVerticalAlignment` to `image_element_test.go`. The classifier uses tolerant RGB thresholds for red/green/blue and rejects transparent or ambiguous samples. The new `xMidYMin`, `xMidYMid`, and `xMidYMax` matrix separates vertical alignment from x alignment for both `meet` and `slice`; samples are restricted to the shared visible interior. Status: **Authored — unverified**.


L1125 — explicit RGB band sequences and all nine alignment keywords: added `equalBandSequence` and strengthened `TestDrawSVGImageHorizontalBandsIdentifyVerticalAlignment`. The test now checks expected red/green/blue band IDs for `meet` and `slice`, and runs all nine `xMin|xMid|xMax` × `YMin|YMid|YMax` combinations. The expected vertical sequences are keyed by the Y component so each horizontal keyword is exercised without changing the vertical expectation. Status: **Authored — unverified**.


L1126 — explicit X-axis RGB expectations across all nine alignment keywords: strengthened `TestDrawSVGImageVerticalBandsIdentifyMeetSliceAlignment` to classify the vertical-band fixture and assert expected band sequences for `meet` and `slice`. All nine `xMin|xMid|xMax` × `YMin|YMid|YMax` combinations are exercised; expected sequences are selected by the X component, verifying that changing Y alignment does not change the horizontal raster signature. The `meet` samples lie in the shared overlap of all three aligned image placements; `slice` samples cover the shared cropped viewport interior. Status: **Authored — unverified**.


L1127 — two-dimensional raster-grid identity across meet/slice alignment: added `embeddedAlignmentGridPNG`, `classifyAlignmentGridCell`, and `TestDrawSVGImageAlignmentGridPreservesIndependentAxes` to `image_element_test.go`. The 3×3 raster has nine distinct RGB cells; all nine alignment keywords are exercised in both `meet` and `slice`, with separate horizontal and vertical viewport geometries. Multiple samples verify expected cell coordinates and orthogonal-axis invariance. Status: **Authored — unverified**.




L1128 — two-dimensional raster-grid identity under transformed clipping: added `TestDrawSVGImageAlignmentGridUnderTransformedAncestorClip` to `image_element_test.go`. Reuses the nine-color grid in a nested SVG viewport under a translated/non-uniformly scaled ancestor group and `userSpaceOnUse` clipPath. Verifies multiple visible grid-cell identities, transparency outside the transformed intersection, and isolation of a following sibling. Status: **Authored — unverified**.

L1129 — planned objectBoundingBox clipPath coverage with fractional geometry: compare a transformed ancestor clip using `clipPathUnits="objectBoundingBox"` against an equivalent parent-space `userSpaceOnUse` clip. Sample stable interior grid cells and transparent exterior points; keep all tests in `image_element_test.go`. Status: **Planned**.

L1129 — objectBoundingBox ancestor clip equivalence: added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipMatchesUserSpace` to `image_element_test.go`. The fractional object-bounding-box rectangle is compared pixel-for-pixel with an equivalent `userSpaceOnUse` rectangle on the transformed ancestor. Stable samples check grid-cell identity, transparent exterior pixels, and following-sibling isolation. Status: **Authored — unverified**.




L1130 — objectBoundingBox clipping across nested transforms: added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipWithNestedTransforms` to `image_element_test.go`. A fractional object-bounding-box clip on a doubly transformed ancestor is compared pixel-for-pixel with the equivalent `userSpaceOnUse` rectangle. Center-cell identity, transparent exterior samples, and following-sibling isolation are checked. Status: **Authored — unverified**.




L1131 — nested ancestor clip intersection: added `TestDrawSVGImageAlignmentGridNestedClipIntersectionMatchesSingleClip` to `image_element_test.go`. Combines an outer `userSpaceOnUse` clip and inner fractional `objectBoundingBox` clip on transformed raster content, then compares the complete output against a single clip describing their intersection. Checks stable grid identity, exterior transparency, and sibling isolation. Status: **Authored — unverified**.




L1132 — reversed nested clip coordinate-system order: added `TestDrawSVGImageAlignmentGridNestedObjectBoundingBoxOuterClipIntersectionMatchesSingleClip` to `image_element_test.go`. Combines an outer fractional `objectBoundingBox` clip and inner `userSpaceOnUse` clip, comparing the complete raster with an equivalent single intersection clip. Checks grid identity, exterior transparency, and sibling isolation. Status: **Authored — unverified**.




L1133 — nested non-rectangular ellipse clip intersection: added `TestDrawSVGImageAlignmentGridNestedEllipseClipIntersectionMatchesSingleClip` to `image_element_test.go`. Combines an outer `userSpaceOnUse` ellipse and inner fractional `objectBoundingBox` ellipse on transformed raster content, comparing the complete result with a single equivalent ellipse clip. Checks center-cell identity, exterior transparency, and sibling isolation. Status: **Authored — unverified**.

L1134 — reversed nested ellipse clip coordinate-unit order: added `TestDrawSVGImageAlignmentGridNestedObjectBoundingBoxEllipseClipIntersectionMatchesSingleClip` to `image_element_test.go`. Combines an outer fractional `objectBoundingBox` ellipse and inner `userSpaceOnUse` ellipse on transformed raster content, then compares the complete raster against the equivalent single `userSpaceOnUse` ellipse. Checks center-cell identity, exterior transparency, and following-sibling isolation. Status: **Authored — unverified**.

L1135 — offset nested ellipse intersection: added `TestDrawSVGImageAlignmentGridNestedOffsetEllipseClipIntersection` to `image_element_test.go`. Uses an outer fractional `objectBoundingBox` ellipse and a non-concentric, unequal-radius inner `userSpaceOnUse` ellipse under a translated/non-uniformly scaled nested SVG viewport. Focused samples cover left/center/right overlap, excluded edges, and following-sibling isolation. Status: **Authored — unverified**.

L1136 — nested viewport and offset ellipse clip intersection: added `TestDrawSVGImageAlignmentGridNestedOffsetEllipseClipsRespectNestedViewport` to `image_element_test.go`. Uses a non-zero nested viewport origin, a non-default `viewBox`, `preserveAspectRatio="xMidYMid meet"`, `overflow="hidden"`, and nested `userSpaceOnUse`/`objectBoundingBox` ellipse clips. Checks viewBox grid alignment, viewport/clip exterior transparency, and following-sibling isolation. Status: **Authored — unverified**.

L1137 — nested viewport clipping across viewBox fitting modes: added `TestDrawSVGImageAlignmentGridViewBoxFittingModesRespectNestedViewportClip` to `image_element_test.go`. Runs both `preserveAspectRatio="none"` and `xMidYMid slice` against a 5:4 viewport and square viewBox, with transformed nested ellipse clips and `overflow="hidden"`. Checks visible center content, transparent viewport exterior, and following-sibling isolation. Status: **Authored — unverified**.

L1138 — fractional viewport/ellipse clip alpha edges: added `TestDrawSVGImageAlignmentGridFractionalViewportEllipseClipAlphaEdges` to `image_element_test.go`. Uses fractional viewport geometry and an offset fractional ellipse clip. Requires substantial interior coverage, bounds boundary coverage by the interior sample without assuming partially transparent antialiasing, checks transparent exterior samples, and verifies following-sibling isolation. Status: **Authored — unverified**.

L1139 — viewport overflow versus explicit clip intersection: added `TestDrawSVGImageAlignmentGridViewportOverflowMatchesExplicitClipIntersection` to `image_element_test.go`. Compares a fractional-origin nested SVG viewport with `overflow="hidden"` against an explicit fractional rectangular clip intersected with the same ellipse mask, using full-raster equality. Also checks interior coverage, exterior transparency, and following-sibling isolation. Status: **Authored — unverified**.

L1140 — nested transform accumulation and objectBoundingBox clip geometry: added `TestDrawSVGImageAlignmentGridNestedTransformsPreserveObjectBoundingBoxClip` to `image_element_test.go`. Compares two levels of fractional translate/scale transforms around a nested SVG viewport with their combined affine matrix while retaining an `objectBoundingBox` ellipse clip on the same rectangle. Checks full-raster equality, visible interior, transparent exterior, and following-sibling isolation. Status: **Authored — unverified**.

L1141 — per-element objectBoundingBox clip reference boxes: added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipUsesEachElementsBounds` to `image_element_test.go`. Separate subtests cover an embedded raster image and a vector rectangle with distinct non-zero origins and unequal dimensions. Each objectBoundingBox ellipse result is compared pixel-for-pixel with the equivalent element-local `userSpaceOnUse` ellipse, and its center is checked for visible coverage. Status: **Authored — unverified**.

L1142 — transformed per-element objectBoundingBox reference boxes: added `TestDrawSVGImageAlignmentGridTransformedObjectBoundingBoxClipUsesEachElementsBounds` to `image_element_test.go`. Raster-image and vector-rectangle subtests use distinct local origins/dimensions under two fractional translate/scale ancestors and a nested SVG viewport. Each objectBoundingBox ellipse is compared pixel-for-pixel with its element-local userSpaceOnUse equivalent under the same transform chain. Status: **Authored — unverified**.

L1143 — objectBoundingBox reference-box sizing edge cases: added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipReferenceBoxEdgeCases` to `image_element_test.go`. Subtests cover zero-origin geometry, negative local coordinates, and a stroked rectangle. Each normalized objectBoundingBox ellipse is compared pixel-for-pixel with the equivalent userSpaceOnUse ellipse computed from the rectangle's geometric bounds, excluding stroke expansion. Status: **Authored — unverified**.

L1144 — objectBoundingBox clip child transforms: added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipChildTransform` to `image_element_test.go`. Wide and tall non-square rectangle reference boxes apply a translation to an ellipse in objectBoundingBox coordinates; each result is compared pixel-for-pixel with the explicitly converted userSpaceOnUse ellipse. Status: **Authored — unverified**.

L1145 — clip child transform-list composition: added `TestDrawSVGImageAlignmentGridClipChildTransformComposition` to `image_element_test.go`. It exercises a translate-plus-scale transform list in both `objectBoundingBox` and `userSpaceOnUse` clip coordinate systems and compares the result with explicitly transformed ellipse geometry. This deliberately avoids asserting SVG 1.1 support for a `transform` attribute on the `clipPath` container itself. Status: **Authored — unverified**.

L1146 — clip child rotation and non-uniform scale matrix equivalence: added `TestDrawSVGImageAlignmentGridClipChildRotationScaleMatrixEquivalence` to `image_element_test.go`. Asymmetric path geometry is tested in both `objectBoundingBox` and `userSpaceOnUse`; a `rotate(30) scale(0.6 0.8)` transform list is compared pixel-for-pixel with its equivalent affine `matrix(...)`. Status: **Authored — unverified**.

L1147 — planned clip-child transform pivot coverage: test rotation about a non-origin pivot against an explicitly expanded affine matrix, including fractional pivots and non-square reference boxes. Keep tests grouped in `image_element_test.go`. Status: **Planned**.


L1147 — clip-child rotation about fractional non-origin pivots: added `TestDrawSVGImageAlignmentGridClipChildRotationPivotMatrixEquivalence` to `image_element_test.go`. Four cases cover wide/tall non-square reference geometry in both `objectBoundingBox` and `userSpaceOnUse`, with fractional pivots. Each compares the SVG `rotate(angle, cx, cy)` result pixel-for-pixel against the explicitly expanded affine matrix `T(cx,cy)·R·T(-cx,-cy)`. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1148 — clip-child pivot transform-list composition: added `TestDrawSVGImageAlignmentGridClipChildPivotTransformComposition` to `image_element_test.go`. Combines fractional-pivot rotation, translation, and non-uniform scaling; compares the transform list with the explicitly multiplied affine matrix under nested transformed ancestors. A following sibling assertion checks clip/transform scope isolation. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1149 — pivot clip coordinate-unit parity under ancestor clipping: added `TestDrawSVGImageAlignmentGridPivotClipUnitsMatchUnderAncestorClip` to `image_element_test.go`. Two cases cover wide and tall reference boxes. The objectBoundingBox path is rotated about a fractional pivot and compared pixel-for-pixel with explicitly rotated, user-space-mapped geometry under a translated/scaled/rotated ancestor and an ancestor userSpaceOnUse clip. A following sibling assertion checks local clip isolation. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.\n\nL1150 — reversed nested clip-unit order: added `TestDrawSVGImageAlignmentGridObjectAncestorClipIntersectsUserSpaceLocalClip` to `image_element_test.go`. Wide and tall non-origin targets combine an `objectBoundingBox` ancestor clip with a `userSpaceOnUse` local clip. The ancestor object-box result is compared pixel-for-pixel with equivalent mapped user-space ancestor geometry under a transformed group; a sibling outside the group verifies scope isolation. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1151 — non-rectangular ancestor clip with transformed local clip: added `TestDrawSVGImageAlignmentGridEllipseAncestorClipWithTransformedLocalClip` to `image_element_test.go`. Fractional wide/tall target bounds compare a rotated elliptical `objectBoundingBox` ancestor clip with its affine-mapped `userSpaceOnUse` equivalent, intersected with a translated/scaled local user-space clip. The test checks full-raster parity, partial-alpha edge coverage, and following-sibling isolation. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1152 — independently transformed nested non-rectangular clips: added `TestDrawSVGImageAlignmentGridNestedTransformedNonRectangularClips` to `image_element_test.go`. Fractional wide/tall targets combine a transformed objectBoundingBox ellipse ancestor clip with a separately transformed userSpaceOnUse path clip beneath a transformed group. Both clip transform lists are compared pixel-for-pixel with their explicit affine matrices. Partial-alpha edge coverage and following-sibling isolation are asserted. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1153 — reversed nested clip coordinate units: added `TestDrawSVGImageAlignmentGridUserAncestorObjectLocalClip` to `image_element_test.go`. Fractional wide/tall non-origin targets combine a transformed `userSpaceOnUse` ancestor clip with an independently transformed `objectBoundingBox` local path clip. The object-box transform is conjugated through the target-box mapping and compared pixel-for-pixel with equivalent user-space geometry. Partial-alpha edges and following-sibling isolation are asserted. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1154 — objectBoundingBox clips on non-rectangular element bounds: added `TestDrawSVGImageAlignmentGridObjectClipUsesNonRectangularElementBounds` to `image_element_test.go`. A closed non-rectangular path defines its own exact geometric object bounds; its transformed objectBoundingBox clip is compared pixel-for-pixel with an equivalent userSpaceOnUse clip mapped through those bounds. The comparison runs beneath a separately transformed user-space ancestor clip and checks partial-alpha edges and following-sibling isolation. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

L1155 — Bézier geometric extrema in objectBoundingBox mapping: added `TestDrawSVGImageAlignmentGridObjectClipUsesBezierGeometricBounds` to `image_element_test.go`. The clipped path combines a cubic arch and quadratic return whose control-point hull extends beyond the true curve bounds. The objectBoundingBox clip is compared pixel-for-pixel with a userSpaceOnUse clip mapped through the exact analytic bounds; independent local and ancestor transforms, partial-alpha edges, and following-sibling isolation are included. Status: **Authored — unverified**; local Go execution and independent renderer comparison remain required.

Next L1156: add asymmetric cubic and quadratic segments with interior x- and y-extrema at non-midpoint parameters, so both horizontal and vertical geometric-bound calculations are exercised. Compare objectBoundingBox clip mapping with analytically derived user-space geometry under nested transforms; retain edge and sibling checks. Keep tests in `image_element_test.go`. Status: **Planned**.

## 2026-12-18 — ClipPath geometric-span boundary evidence (L1163–L1164)

Normative mapping: SVG 1.1 Second Edition §14.3 (`clipPath` element and `clipPathUnits`) defines clipping-path resource coordinate behavior; Chapter 7 coordinate-system and `viewBox` rules govern mapping user coordinates into the viewport. These clauses provide the relevant semantic context, but they do not prescribe float64 arithmetic or this implementation's error sentinel.

- `TestClipPathObjectBoundingBoxRejectsUnrepresentableGeometrySpan` exercises finite path endpoints whose derived object bounding-box width is not representable. The renderer is expected to fail closed with `ErrUnsupportedTransform` rather than construct a non-finite clip transform.
- `TestClipPathObjectBoundingBoxPreservesLargeRepresentableGeometrySpan` exercises a large finite and representable span mapped by a large-origin `viewBox` into a bounded raster viewport. It asserts retained interior paint and clipping of the opposite half.
- Evidence state: **Authored — unverified**. These are implementation-boundary regressions, not normative requirements for a particular error type. No local execution or independent renderer comparison is claimed.
- Scope boundary: these tests do not establish behavior for every extreme affine composition, stroked geometry bound, nested referenced resource, or integer-coordinate edge.


## 2026-12-18 — L1165 normative-scope reconciliation for ClipPath bounds

The extreme-span regressions from L1163–L1164 map to the following SVG 1.1 Second Edition requirements:

- **§14.3.2, The `clipPath` element**: defines the clipping resource and the `clipPathUnits` coordinate system (`userSpaceOnUse` versus `objectBoundingBox`). This is the direct normative anchor for the object-bounding-box reference mapping exercised by both tests.
- **Chapter 7, coordinate systems and transformations; §7.7, The `viewBox` attribute**: defines the user-space-to-viewport coordinate mapping relevant to the large-origin fixture. The bounded output dimensions are supplied by the renderer API; the test does not assert an SVG-mandated raster allocation policy.
- **Not normative requirements**: float64 representability, `ErrUnsupportedTransform`, overflow rejection strategy, integer conversion checks, and temporary surface budgets are implementation safety properties. They must be tracked as robustness requirements, not counted as independent SVG syntax/semantic clauses.

| Requirement slice | Normative anchor | Evidence | Deliberate boundary |
|---|---|---|---|
| `objectBoundingBox` clip geometry is interpreted in target object-bounding-box coordinates | SVG 1.1 §14.3.2 (`clipPathUnits`) | L1163/L1164 rendered regressions in `clip_test.go` | Only finite positive-width path bounds in the exercised fixtures; full zero/negative/degenerate reference-box matrix remains open |
| Root `viewBox` maps a large-origin user-space region into the viewport | SVG 1.1 §7.7 (`viewBox`) | L1164 rendered regression in `clip_test.go` | One large-origin, small-output case; all `preserveAspectRatio` alignments and nested viewport combinations remain open |
| Arithmetic overflow fails closed before clip rasterization | Implementation robustness; no direct SVG-mandated error value | L1163 expects `ErrUnsupportedTransform` | Must separately audit transformed, stroked, referenced, and integer-coordinate bounds |

Evidence remains **Authored — unverified**. This reconciliation narrows the clause mapping; it does not promote either test to executed or accepted status.


## L1166 — degenerate clip reference boxes

| ID | SVG 1.1 Second Edition area | Atomic behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| CLIP-DB-001 | §14.3.2, in conjunction with §7.7 | Degenerate target geometry (zero width or height) must not produce non-finite objectBoundingBox clip transforms or leak unclipped paint | objectBoundingBox clip reference-box mapping and clip mask construction in `engine.go` | `clip_test.go`: `TestClipPathObjectBoundingBoxDegenerateTargetBoundsFailClosed` | Authored — unverified | Confirm zero-area handling for all geometry classes and reconcile any implementation fallback with SVG 1.1's undefined mapping behavior; test stroked-only geometry separately from fill geometry |



## L1167 — stroke-independent objectBoundingBox reference geometry

| ID | SVG 1.1 Second Edition area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-002 | §14.3.2, with geometry bounds from the referenced graphics element | Stroke expansion changes painted extent but must not redefine the target's geometric objectBoundingBox used by objectBoundingBox clipPath units; nested transforms preserve the mapping | `clip_test.go`: `TestClipPathObjectBoundingBoxStrokeDoesNotExpandReferenceBounds` | Authored — unverified | Confirm stroke-only edge samples, all geometry families, vector effects (unsupported/unsupported cases), and transform order against SVG 1.1 plus independent renderers |



## L1168 — nested group and use objectBoundingBox targets

| ID | SVG 1.1 Second Edition area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-003 | §14.3.2, with referenced graphics elements and `use` instance geometry | Group object bounds derive from the complete child geometry; a use instance's objectBoundingBox mapping includes its instance placement; clip state remains isolated | `clip_test.go`: `TestClipPathObjectBoundingBoxNestedGroupAndUseBounds` | Authored — unverified | Audit nested groups with mixed empty/hidden children, nested use chains, symbol/svg viewports, and inherited transforms against the clause ledger |


## L1169 — temporary clip surface budget lifecycle

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-004 | Implementation resource-safety invariant supporting §14.3.2 clip mask construction | Temporary pixel reservations are bounded; successful reservations release idempotently; oversized/negative reservations fail without corrupting accounting | `clip_test.go`: `TestClipTemporarySurfaceBudgetReservationLifecycle` | Authored — unverified | Add render-level error-path evidence proving deferred releases after nested clip rendering fails; this budget limit is implementation policy, not an SVG normative requirement |


## L1170 — extreme translated device-coordinate inversion

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-005 | Implementation numeric robustness supporting clip compositing coordinate mapping | Finite nonsingular affine transforms with very large positive/negative translation origins invert finite device probes accurately within float64 representational precision | `clip_test.go`: `TestClipAffineInverseExtremeTranslatedDeviceCoordinates` | Authored — unverified | Add render-level viewport-bounded fixtures; distinguish finite inverse math from raster allocation and SVG normative coordinate requirements |


## L1171 — nested clip allocation failure cleanup

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-006 | Implementation resource-safety invariant during nested §14.3.2 clip composition | If the nested mask allocation fails after outer and inner temporary layers were reserved, deferred releases restore the prior budget baseline and clip reference stacks unwind; a retry can render successfully | `clip_test.go`: `TestNestedClipTemporarySurfaceBudgetFailureRestoresState` | Authored — unverified | Execute the forced-budget test and audit depth/cycle boundaries across mixed use/clip references |


## L1172 — extreme user coordinates in a bounded viewport

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-007 | Root viewBox mapping and §14.3 clip compositing under large finite user-space origins | A large positive user-space origin maps into a small destination viewport; clip inclusion/exclusion and unclipped sibling rendering remain correct without coordinate-sized temporary surfaces | `clip_test.go`: `TestClipExtremeViewBoxCoordinatesStayWithinViewportSurface` | Authored — unverified | Execute and add negative-origin / mixed-sign affine cases |


## L1173 — nested clip cycle termination and sibling reuse

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-008 | §14.3 clip reference recursion and traversal state cleanup | A cyclic outer → inner → outer clip chain fails closed, releases all temporary surfaces and active markers, and does not poison a subsequent valid use of the outer definition | `clip_test.go`: `TestNestedClipReferenceCycleDoesNotLeakIntoSiblingReuse` | Authored — unverified | Exercise exact combined use/clip reference-depth boundary |


## L1174 — negative extreme origins and mixed-sign transforms

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-009 | ViewBox mapping and §14.3 transformed clipping at large negative user-space origins | Negative extreme origin maps into a bounded destination; target and clipPath translations with opposite signs preserve the expected intersection and sibling isolation | `clip_test.go`: `TestClipNegativeExtremeViewBoxWithMixedSignTransforms` | Authored — unverified | Execute and add rotation/shear combinations |

## L1175 — exact combined use/clip reference-depth boundary

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-010 | Combined SVG reference recursion complexity guard | 128 active use scopes plus 127 clip scopes allow one final clip reference at the maximum; an additional active scope causes deterministic `ErrDocumentTooComplex` without leaking clip state or temporary surfaces | `clip_test.go`: `TestClipCombinedReferenceDepthExactBoundary` | Authored — unverified | Repeat via actual nested use expansion and descendant clip references |


## L1176 — actual nested use expansion plus descendant clip depth

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-011 | Combined use/clip reference recursion limit through actual SVG instances | A real nested `<use>` chain of depth max−1 permits its terminal descendant clip reference; a chain of depth max rejects that clip with `ErrDocumentTooComplex`, with all temporary surfaces released | `clip_test.go`: `TestNestedUseExpansionReachesCombinedClipReferenceBoundary` | Authored — unverified | Audit clipped referenced roots and independent use-instance reuse |


## L1177 — mixed-sign affine shear pixel intersection

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-012 | §14.3 clip geometry under affine transforms | Mixed-sign affine shear terms transform the target and clip geometry consistently; known interior/exterior pixels and an unclipped sibling are verified within a bounded surface | `clip_test.go`: `TestClipMixedSignShearTransformPixelIntersection` | Authored — unverified | Add rotation and fractional translation edge cases |

## L1178 — reuse of clipped definitions across independent use instances

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-013 | `<use>` instance tree and clip reference state isolation | Two use instances share one clipped definition but retain independent x placement, clipped pixel regions, and transparent excluded regions without temporary-surface leaks | `clip_test.go`: `TestUseInstancesReuseClippedDefinitionWithoutCrossContamination` | Authored — unverified | Exercise nested use and per-instance transform/clip chains |


## L1179 — nested use inside independently clipped instance groups

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-014 | Nested `<use>` shadow tree and per-instance clip state | Two referenced groups contain nested use of a shared shape, apply independent clip paths, and render at distinct offsets without cross-instance contamination | `clip_test.go`: `TestNestedUseInsideClippedInstancesKeepsIndependentTransforms` | Authored — unverified | Add distinct affine transforms and reflection |

## L1180 — rotated clip geometry and fractional translation

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-015 | §14.3 clipPath transform and device-pixel sampling | A 45-degree clipPath transform with fractional translation yields the expected interior/exterior pixels within an 8×8 viewport and releases all temporary surfaces | `clip_test.go`: `TestRotatedClipWithFractionalTranslationPixelEdges` | Authored — unverified | Cover fractional viewport origins and boundary-aligned pixel centers |


## L1181 — distinct affine transforms including reflection

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-016 | Nested use instance transforms and local clip coordinate systems | Two nested-use instances share a shape but apply independent clip paths; one instance is reflected, and the expected pixels remain isolated | `clip_test.go`: `TestNestedClippedUseInstancesWithDistinctAffineTransforms` | Authored — unverified | Verify transform order and extend to nonuniform scale |

## L1182 — fractional clip bounds at pixel-center edges

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-017 | §14.3 clip geometry boundary sampling | Fractional user-space clip bounds coincide with destination pixel centers; lower edges are inclusive and upper edges exclusive, while the viewport sibling and temporary resource state remain correct | `clip_test.go`: `TestFractionalClipBoundsAtPixelCenterEdges` | Authored — unverified | Test subpixel offsets around each edge and nested viewport intersection |


## L1183 — subpixel clip-edge movement across pixel centers

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-018 | §14.3 clip geometry and destination sampling | Lower and upper clip edges are moved by ±0.01 user units around a destination pixel center; geometric inclusion is asserted independently of antialiasing | `clip_test.go`: `TestClipEdgesStraddlingPixelCentersBySubpixelOffsets` | Authored — unverified | Extend edge offsets to y and all viewport sides |

## L1184 — nested fractional viewport and transformed clip intersection

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-019 | Nested SVG viewport overflow clipping composed with user-space clip paths | Fractional nested viewport origin, viewBox mapping, translated content, and clip path intersect in device space without leaking outside the viewport or disturbing siblings/resources | `clip_test.go`: `TestNestedFractionalViewportIntersectsTransformedClip` | Authored — unverified | Test all four viewport edges and allocation failure cleanup |


## L1185 — nested viewport clipping on all four sides

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-020 | Nested SVG viewport overflow clipping | Fractional-origin nested viewport intersects an oversized child and its user-space clip on all four edges; interior/exterior samples, sibling isolation, and temporary resource cleanup are checked | `clip_test.go`: `TestNestedViewportFractionalOriginClipsAllFourEdges` | Authored — unverified | Exercise allocation failure during nested viewport clipping |


## L1186 — nested viewport clip allocation failure and retry

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-021 | Nested SVG viewport state and temporary-surface resource limits | A nested viewport with active clip rejects an allocation over the shared pixel budget, preserves caller accounting and viewport context, and can be retried without stale state | `clip_test.go`: `TestNestedViewportClipAllocationFailureRestoresBudgetContext` | Authored — unverified | Confirm failure occurs at the intended nested clip allocation stage; extend to each intermediate surface |


## L1187 — independent clip intermediate allocation rollback

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-022 | ClipPath target-layer and clip-mask temporary surfaces | Independently exhausts capacity before the target layer and before the clip mask; both failures preserve caller pixel accounting and viewport context, and a clean retry paints only the clipped interior | `clip_test.go`: `TestClipPathIntermediateAllocationFailuresRestoreBudgetAndRetry` | Authored — unverified | Execute focused/full tests; extend failure injection to nested viewport plus clip composition |


## L1188 — nested viewport and ClipPath multi-stage allocation rollback

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-023 | Nested SVG overflow viewport composed with child ClipPath temporary surfaces | Independently exhausts the budget at the nested viewport surface, ClipPath target surface, and ClipPath mask surface; each failure preserves destination pixels, caller accounting, and viewport context, followed by a successful retry checking both clipping boundaries | `clip_test.go`: `TestNestedViewportClipPathAllocationFailuresRestoreBudgetAndRetry` | Authored — unverified | Execute focused/full tests; confirm each synthetic budget boundary reaches its named allocation |


## L1189 — nested viewport and descendant ClipPath inside referenced clip geometry

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-024 | ClipPath geometry subtree containing a nested SVG viewport and a second descendant clip-path reference | An outer referenced clip contains an overflow-clipped nested SVG whose geometry invokes another ClipPath; two independent target elements reuse the outer reference and verify exact interior colors, transparent exterior pixels, and zero retained temporary surfaces | `clip_test.go`: `TestClipSubtreeNestedViewportAndDescendantClipReuse` | Authored — unverified | Run focused/full tests; add allocation-failure injection at inner reference while outer clip surfaces are active |


## L1190 — descendant ClipPath allocation rollback under active outer references

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-025 | Temporary-surface exhaustion at the innermost descendant ClipPath while an outer ClipPath and nested SVG viewport are active | Fails the fifth one-pixel surface allocation after outer target, outer mask, nested viewport, and inner target allocations; verifies destination atomicity, full pixel-budget rollback, outer/inner reference-stack cleanup, viewport-context preservation, and successful retry of the identical tree | `clip_test.go`: `TestNestedClipSubtreeAllocationFailureUnwindsAllReferences` | Authored — unverified | Confirm the injected failure reaches the inner mask allocation; run focused/full tests and consider failures at each earlier stage |


## L1191 — failure injection across every nested clip-subtree allocation stage

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-026 | Outer ClipPath target/mask, nested SVG viewport, and inner ClipPath target/mask allocation rollback | Table-driven one-pixel budget pressure rejects each of the five sequential allocations independently; each case checks destination atomicity, baseline accounting, both clip reference markers, viewport context, and successful retry of the same tree | `clip_test.go`: `TestNestedClipSubtreeAllocationFailureUnwindsAllReferences` | Authored — unverified | Execute focused tests to confirm each synthetic budget boundary reaches the intended allocation stage |


## L1192 — affine composition with fractional nested viewport in reused clip geometry

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-027 | Transform composition across a transformed outer ClipPath, fractional nested SVG viewport origin, transformed geometry, and descendant ClipPath | Reuses one outer clip definition on two separately colored target rows and compares normalized alpha masks, verifies each row retains its own paint color, requires non-empty output, and checks temporary-surface release | `clip_test.go`: `TestNestedClipSubtreeFractionalViewportAndAffineReuse` | Authored — unverified | Run focused tests and compare edge pixels against an independent SVG renderer; add explicit four-edge viewport assertions if raster behavior exposes gaps |


## L1193 — rotated and non-uniformly scaled nested clip viewport bounds

| ID | SVG 1.1 / implementation robustness area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-028 | Rotation and non-uniform scale composition across outer ClipPath, nested SVG viewport, transformed geometry, and descendant ClipPath | Reuses the transformed definition on two target rows; compares normalized alpha, checks target-specific colors, probes surrounding viewport edges, verifies an unclipped sibling, and checks temporary-surface release | `clip_test.go`: `TestNestedClipSubtreeRotatedNonUniformScaleViewportEdgesAndSibling` | Authored — unverified | Execute the focused test and compare fractional edge coverage with an independent SVG renderer; refine edge probes if the observed raster bounds differ |


## L1272 — ClipPath resource clip-rule inheritance through nested groups

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-029 | §14.3.2 ClipPath child graphics and inherited `clip-rule` | `clip-rule="evenodd"` declared on the ClipPath resource inherits through multiple nested `g` containers to a compound path; ring remains painted while the inner subpath hole and exterior remain transparent | `clip_test.go`: `TestClipPathClipRuleInheritsThroughNestedGroups` | Authored — unverified | Run focused/full tests; add a descendant override and sibling isolation case |


## L1273 — descendant clip-rule override isolation

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-030 | §14.3.2 ClipPath child graphics and inherited `clip-rule` | A descendant graphics element explicitly overrides the resource's inherited `evenodd` to `nonzero`; its sibling retains the inherited evenodd hole, proving the override is local to the descendant | `clip_test.go`: `TestClipPathDescendantClipRuleOverrideIsIsolatedFromSibling` | Authored — unverified | Run focused/full tests; cover group-level nested clip-path intersection |


## L1274 — nested group clip-path intersection inside ClipPath geometry

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-031 | §14.3.2 nested clipping of ClipPath child containers | A group inside the outer ClipPath applies a second ClipPath to its child rectangle; the referencing target is restricted to the intersection, with exterior probes on all four sides | `clip_test.go`: `TestNestedGroupClipPathIntersectsOuterClipPathSubtree` | Authored — unverified | Run focused/full tests; audit `<use>` descendants and their inherited clipping rules |


## L1275 — clip-rule propagation through ClipPath use instances

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-032 | §14.3.2 ClipPath child graphics and referenced content | Two `<use>` children reference the same compound path; one inherits resource-level `evenodd`, while the other overrides to `nonzero`, preserving per-instance hole/fill behavior | `clip_test.go`: `TestClipPathUseInheritsAndOverridesClipRulePerInstance` | Authored — unverified | Run focused/full tests; audit remaining child element categories and explicit unsupported cases |


## L1276 — text graphics as ClipPath child (unsupported capability)

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-033 | §14.3.2 ClipPath child graphics elements | SVG 1.1 permits text graphics as clipping geometry, but renderer dispatch currently returns `ErrUnsupportedElement`; regression locks down explicit deterministic failure and is not counted as implemented support | `clip_test.go`: `TestClipPathTextChildReportsUnsupportedElement` | Authored — unverified; unsupported | Decide whether to implement text layout/clipping or retain a documented limitation; audit image and foreignObject children |


## L1277 — image child excluded by SVG 1.1 ClipPath content model

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-034 | §14.3.5 ClipPath content model | SVG 1.1 ClipPath children do not include image; the renderer rejects image children rather than counting implementation-specific behavior as SVG 1.1 conformance | `clip_test.go`: `TestClipPathImageChildIsRejectedBySVG11ContentModel` | Authored — unverified; rejected by implementation | Confirm error-processing compatibility against SVG 1.1 and keep any SVG 2 extension separately scoped |


## L1278 — foreignObject as ClipPath child (unsupported capability)

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-035 | §14.3.2 ClipPath child graphics, foreignObject | Positive-size foreignObject content is not painted by the current renderer and returns `ErrUnsupportedElement`; regression locks down explicit rejection rather than treating the subtree as empty clip geometry | `clip_test.go`: `TestClipPathForeignObjectChildReportsUnsupportedElement` | Authored — unverified; unsupported | Implement foreignObject painting before claiming clipping support; audit nested SVG viewport behavior separately |


## L1279 — nested SVG viewport/viewBox audit inside ClipPath resources

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-036 | §14.3.2 ClipPath child graphics; nested SVG viewport and overflow clipping | Existing grouped tests cover nested `svg` viewport/viewBox and preserveAspectRatio composition, overflow inheritance and overrides, percentage geometry, degenerate dimensions, shared consumers, and viewport/reference cleanup on error/retry | `clip_test.go`: L1225-L1240, including `TestSharedClipPathNestedViewportOverflowInheritanceMatrix`, `TestThreeLevelNestedClipPathPreserveAspectRatioSharedConsumers`, `TestThreeLevelNestedClipPathDegenerateViewportIsolation`, `TestThreeLevelNestedClipPathPercentageGeometryAndViewportOrigins`, and `TestNestedClipPathPercentageViewportOverflowInheritancePixelEdges` | Authored — unverified; inventory audited | Execute the grouped tests and compare representative edge pixels with an independent renderer; avoid duplicate fixtures unless a concrete uncovered case is found |


## L1280 — switch excluded by SVG 1.1 ClipPath content model

| ID | SVG 1.1 clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-037 | §14.3.5 ClipPath content model | switch is not an allowed SVG 1.1 ClipPath child; reject it instead of implementing first-eligible-child traversal as if it were valid content | `clip_test.go`: `TestClipPathSwitchChildIsRejectedBySVG11ContentModel` | Authored — unverified; rejected by implementation | Keep switch traversal outside the SVG 1.1 ClipPath child coverage denominator; verify error-processing compatibility |


## L1281 — conditional processing on ClipPath resource

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-038 | §5.8.6 applicability of test attributes | requiredFeatures, requiredExtensions, and systemLanguage have no effect on clipPath resources; referenced clip geometry remains available despite mismatching resource-root test attributes | `clip_test.go`: `TestClipPathConditionalAttributesDoNotDisableReference` | Authored — unverified | Execute the existing regression and compare with SVG 1.1 §5.8.6 |


| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| USE-CP-012 | SVG 2 conditional processing in `use` shadow trees | Conditional-processing attributes on the referenced target root do not block successful use instantiation; descendant tests remain active | `use_test.go`: `TestUseReferenceIgnoresTargetRootRequiredFeatures` | Authored — unverified | Verify all conditional attributes and nested referenced descendants against the exact SVG 2 clause |


| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| USE-CP-013 | SVG conditional processing in referenced use shadow-tree descendants | Descendant conditional tests remain active after the referenced target root exception; nested switch skips unsupported feature requirements and selects the next eligible child | `use_test.go`: `TestUseShadowTreeNestedSwitchKeepsDescendantConditionalProcessing` | Authored — unverified | Verify nested switch nesting and language preference ordering across multiple use instances |


| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-039 | §5.8.5 `systemLanguage` | User-preferred language is matched against an equal or more specific `systemLanguage` tag using the specified hyphen-delimited prefix direction; this token-level behavior is independent of ClipPath child content | `clip_test.go`: `TestConditionalProcessingTokenAndLanguageBoundaries` | Authored — unverified | Audit malformed tags and preference ordering against SVG 1.1 language matching |


| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-039 | §5.8.3–§5.8.5 conditional test values | Empty test lists evaluate false; all required tokens must be supported; a preferred language equals or prefixes a listed language tag, not the reverse | `clip_test.go`: `TestConditionalProcessingTokenAndLanguageBoundaries` | Authored — unverified | Audit test-attribute applicability on referenced resource roots and descendants |


| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| REF-CP-014 | §5.8.1 and §5.8.6 conditional test applicability | Conditional attributes on a referenced target root do not suppress the referencing element; conditional attributes on a clipPath resource root do not disable clipping | `use_test.go`: `TestUseReferenceIgnoresTargetRootConditionalAttributes`; `clip_test.go`: `TestClipPathConditionalAttributesDoNotDisableReference` | Authored — unverified | Verify corresponding mask, pattern, and gradient resource-root behavior |

## L1348 — transformed nested viewport and legacy clip intersection

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-040 | Nested SVG viewport clipping; legacy `clip: rect()`; affine transform and non-zero viewBox origin | A transformed nested SVG with a legacy clip rectangle must render identically to equivalent explicit child geometry, proving the clip rectangle intersects the physical viewport in the nested coordinate system before the composed affine mapping | `clip_test.go`: `TestNestedSVGTransformedViewportIntersectsLegacyClipRect` | Authored — unverified | Run focused/full tests; compare antialiased boundary pixels with an independent SVG renderer; extend cascade-source coverage without duplicating geometry fixtures |

## L1349 — nested viewport clip CSS declaration-source parity

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-041 | CSS cascade for SVG legacy `clip: rect()`; presentation attributes, inline declarations, author stylesheets, custom properties | The same transformed nested SVG viewport clip must produce identical pixels when the winning declaration is supplied by each supported CSS source | `clip_test.go`: `TestNestedSVGTransformedViewportClipRectCSSCascadeParity` | Authored — unverified | Run focused/full tests and compare with an independent renderer; test explicit inheritance and CSS-wide keywords separately to avoid conflating ancestor and descendant clip coordinate spaces |

## L1350 — legacy clip CSS-wide keywords and var() fallback

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-042 | SVG 1.1 `clip` (initial `auto`, non-inherited) plus CSS-wide keywords and custom properties | `initial`, `unset`, invalid `var()`, and `var()` fallback resolve to the expected auto or rectangle result on transformed nested SVG viewports | `clip_test.go`: `TestNestedSVGTransformedViewportClipCSSWideKeywordsAndVarFallback` | Authored — unverified | Verify explicit `inherit` separately; it is an explicit CSS-wide request, not normal inherited behavior |
 
## L1351 — explicit inherited legacy clip on nested SVG

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-043 | CSS-wide `inherit` for non-inherited SVG 1.1 `clip` | Explicitly inherits the parent's computed rectangle without treating the parent group's own geometry as another clip operation | `clip_test.go`: `TestNestedSVGClipRectExplicitInheritUsesParentComputedValue` | Authored — unverified | Verify inherited `auto` and `var()`-produced `inherit`; execute and compare with an independent renderer |
 
## L1352 — inherited auto and custom-property substitution

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-044 | CSS-wide `inherit` and CSS Variables substitution for legacy `clip` | Parent computed `auto`, `var()` yielding `inherit`, fallback yielding `inherit`, and invalid substitution yielding initial `auto` | `clip_test.go`: `TestNestedSVGClipCSSInheritAutoAndVarSubstitution` | Authored — unverified | Confirm variable scope and CSS-wide keyword resolution with executed tests; audit revert keywords and cascade-layer support separately |
 
## L1353 — cascade rollback for legacy clip

| ID | CSS/SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-045 | CSS Cascade Level 5 `revert` and `revert-layer` applied to SVG 1.1 legacy `clip` | Author-origin revert returns to initial `auto`; named-layer revert-layer exposes the lower layer's rectangle | `clip_test.go`: `TestNestedSVGClipRevertAndRevertLayerCascade` | Authored — unverified | Verify inline rollback, presentation-hint fallback and important-layer ordering with executed tests |
 
## L1354 — inline rollback and important cascade layers

| ID | CSS/SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-046 | CSS Cascade Level 5 §§6.1, 6.4.3, 7.3.5 applied to SVG `clip` | Inline `revert-layer`, presentation-hint fallback, important inline rollback, and reversed important layer order | `clip_test.go`: `TestNestedSVGClipInlineRevertLayerAndImportantLayerOrder` | Authored — unverified | Verify multiple declarations in a layer and CSS-wide keywords produced by `var()` |
 
## L1355 — same-layer rollback and var() fallback keywords

| ID | CSS/SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-047 | CSS Cascade Level 5 `revert-layer`; CSS Variables Level 1 §3 | Discard all declarations in the winning layer; CSS-wide keyword in a `var()` fallback (stylesheet and inline declarations) behaves as if directly specified | `clip_test.go`: `TestNestedSVGClipRevertLayerSameLayerAndVarFallback` | Authored — unverified; likely var()-fallback cascade gap | Re-run cascade after substitution while preserving the winning declaration's layer and origin context |
## L1356 — computed-value rollback after clip var() substitution

| ID | CSS/SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-048 | CSS Cascade Level 5 revert / revert-layer; CSS Variables Level 1 §3 | Preserve winning stylesheet layer or inline context after var() substitution, then apply clip rollback and retain presentation-hint fallback | engine.go: stylesheetWinningLayer, styleFor; clip_test.go: TestNestedSVGClipRevertLayerSameLayerAndVarFallback | Implemented — runtime unverified | Nested rollback chains, post-rollback inline-vs-stylesheet precedence, and invalid-at-computed-value semantics |

## L1377 — shared post-substitution cascade rollback

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CSS-CASCADE-DB-049 | CSS Cascade Level 5 §§6.1, 6.4.3, 7.3.5; CSS Variables Level 1 §3; SVG 1.1 legacy `clip` | Apply `revert` / `revert-layer` after custom-property substitution using a shared candidate stream; preserve declaration metadata; remove complete layers; honor inline-vs-stylesheet and reversed important-layer order; reach presentation hints only after author rollback; apply property-specific invalid-at-computed-value semantics | `engine.go`: `cssCascadeCandidates`, shared resolver (planned), `styleFor`; `clip_test.go` | Planned — not implemented | Confirm exact computed-value fallback and preserve clip parsing/inheritance; do not imply non-author origins are modeled |
undefined

## L1377 — generic post-substitution candidate rollback foundation

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CSS-CASCADE-DB-050 | CSS Cascade Level 5 `revert-layer`; CSS Variables Level 1 §3 | Generic author-candidate rollback after substitution; preserve source/layer/importance/specificity/order metadata; invalid substitution computes to `unset` without revealing lower declarations | `engine.go`: `resolveCSSCascadeCandidates`; `clip_test.go`: `TestCSSCascadeCandidateResolver*` | Implemented — runtime unverified; not yet wired to a style consumer | Migrate `clip` in L1378; preserve parse-time invalid-declaration filtering and presentation-hint fallback |


## L1386 — stroke style cascade rollback

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-CASCADE-DB-001 | SVG stroke-linecap, stroke-linejoin, stroke-miterlimit; CSS Cascade Level 5 rollback; CSS Variables Level 1 substitution | Invalid raw declarations are discarded before cascade; `var()`-produced `revert-layer` exposes lower author layers; invalid computed values inherit; presentation hints are reached after author-layer exhaustion; initial values remain butt, miter, and 4 | `engine.go`: `resolveSVGStrokeCascade`; `paint_test.go`: `TestSVGStrokeStylePropertiesUsePostSubstitutionCascadeResolver` | Implemented — runtime unverified | Execute focused/full tests and compare miter-limit edge behavior; continue audit for SVG 2-only join keywords versus renderer semantics |


## L1387 — pathLength stroke-distance calibration and nested viewport stroke percentages

The PATH-LENGTH-DB-001 regression inventory also includes `TestSVGPathLengthScalesStrokeDashOffset`.

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-LENGTH-DB-001 | SVG path `pathLength` distance calibration; stroke dasharray / dashoffset | A positive finite `pathLength` calibrates dash distances using actual path length across all subpaths; invalid values do not produce non-finite geometry or dash state | `path.go`: `svgPathLengthScale`; `paint_test.go`: `TestSVGPathLengthScalesStrokeDashDistances`, `TestSVGPathLengthScaleValidationAndMultipleSubpaths` | Implemented — runtime unverified | Compare flattened curve-length estimate with tighter adaptive integration and independent renderer output |
| STROKE-VIEWPORT-DB-001 | SVG stroke length-percentage in nested SVG user-space viewport | Stroke width and dash percentages use the nested viewport normalized diagonal during actual rendering | `paint_test.go`: `TestSVGStrokePercentagesUseNestedViewportAtRenderTime` | Implemented — runtime unverified | Execute pixel regression and verify nested viewBox scaling / non-zero origins |


## L1388 — computed font bases for stroke length units

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-LENGTH-DB-002 | SVG stroke length units; CSS font-relative units `em`, `ex`, and `rem` | Stroke lengths use computed element font size for `em`, half-size for `ex`, and computed root font size for `rem`, including custom-property substitution in the root font-size declaration | `engine.go`: `rootComputedFontSize`; `paint_test.go`: `TestSVGStrokeRelativeFontUnitsUseComputedFontBases` | Implemented — runtime unverified | Execute nested font-size inheritance tests and verify root CSS cascade / custom-property fallback edge cases |


## L1389 — high-precision pathLength curve measurement

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-LENGTH-DB-002 | SVG path distance calculation for cubic Bezier and elliptical-arc segments | When `pathLength` is present, author-distance calibration uses a tighter bounded measurement tessellation than display rendering; budget failure safely falls back to the existing geometry | `path.go`: tight measurement parse in `renderPathElement`; `paint_test.go`: `TestSVGPathLengthCurveMeasurementUsesTightTolerance` | Implemented — runtime unverified | Verify closed/multiple subpath semantics, transformed paths, and non-scaling stroke before independent-renderer acceptance |


## L1390 — pathLength closed/multiple subpaths and transform ordering

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-LENGTH-DB-003 | SVG pathLength total path distance; closepath; multiple subpaths; element transforms | Calibration includes closed-segment distance and all subpaths, and is derived from local user-space path geometry before transformed rasterization | `path.go`: `svgPathLengthScale` and `renderPathElement`; `paint_test.go`: `TestSVGPathLengthIncludesClosedAndMultipleSubpaths`, `TestSVGPathLengthCalibrationUsesLocalUserSpaceGeometry`, `TestSVGPathLengthDashCalibrationPrecedesElementTransform` | Implemented — runtime unverified | Verify dash and offset behavior with `vector-effect="non-scaling-stroke"` and rotated/non-uniform transforms |


## L1391 — pathLength with non-scaling-stroke

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| VECTOR-EFFECT-DB-001 | SVG vector-effect non-scaling-stroke; pathLength; stroke dasharray/dashoffset | Centerline is transformed to host space before dash segmentation; author pathLength ratio calibrates dash distances before host-space segmentation; stroke width remains unscaled | `engine.go`: `affineStrokePaintPolygon`; `path.go`: `renderPathElement`; `paint_test.go`: `TestSVGPathLengthWithNonScalingStrokeUsesHostSpaceDashDistances`, `TestSVGPathLengthDashOffsetWithNonScalingStroke` | Implemented — runtime unverified | Verify rotation and non-uniform transforms; compare dash boundaries and width against independent renderer |


## L1392 — non-scaling-stroke under rotation and non-uniform scaling

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| VECTOR-EFFECT-DB-002 | SVG vector-effect non-scaling-stroke; affine transform; pathLength dash calibration | Exercises vertical centerline under non-uniform scale and translated/rotated centerline; expects dash distances to follow transformed centerline while stroke width remains host-space fixed | `paint_test.go`: `TestSVGNonScalingStrokeWithNonUniformScale`, `TestSVGNonScalingStrokeWithRotationAndTranslation` | Implemented — runtime unverified; pixel expectations pending execution | Confirm transform-list composition, pixel coverage, and dash phase with executable tests and independent renderer |


### L1392 follow-up evidence note

The non-uniform fixture dash period and rotated fixture sample coordinates were corrected by static tracing of the current calibration and dash-phase algorithm. Assertions remain unexecuted. The associated Actions run stops before tests due to the unresolved `github.com/jilieryuyi/svg2image` import in `cmd/svg2image/main.go`; this known CI/module-layout issue is intentionally not addressed in the protocol workstream.


## L1393 — SVG transform-list matrix composition

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| TRANSFORM-DB-004 | SVG transform-list consolidation and affine matrix application | Confirms column-vector convention and `T*R*S` composition for translation, rotation, and scale; includes reversed-order control | `transform.go`: `parseTransformList` and `matrix.mul` in `engine.go`; `transform_test.go`: `TestSVGTransformListCompositionOrderForVectorEffectFixtures` | Implemented — runtime unverified | Execute regression and validate the dependent non-scaling-stroke raster fixtures against independent renderer output |


## L1394 — non-scaling-stroke affine shear dash distances

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| VECTOR-EFFECT-DB-003 | SVG vector-effect non-scaling-stroke; affine transform; stroke-dasharray distance | Verifies that shear-transformed centerline geometry is dashed by host-space Euclidean distance, with exact dash-run endpoints | `paint_test.go`: `TestSVGNonScalingStrokeDashSegmentationUsesAffineHostDistance`; renderer path: `affineStrokePaintPolygon` | Implemented — runtime unverified | Execute geometry regression and audit reflection / closed-path seam behavior; independent renderer comparison remains open |


## L1395 — reflection and closed-path dash seam for non-scaling-stroke

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| VECTOR-EFFECT-DB-004 | SVG vector-effect non-scaling-stroke; affine reflection; stroke-dasharray / stroke-dashoffset | Checks host-space dash run lengths and offset phase after a negative-determinant transform | `paint_test.go`: `TestSVGNonScalingStrokeDashSegmentationUnderReflection` | Implemented — runtime unverified | Execute test and compare reflected output with an independent renderer |
| STROKE-DASH-DB-006 | SVG stroke dash pattern on closed subpaths | Checks first/last dash intervals remain separate at the closure seam and retain their own endpoint caps | `paint_test.go`: `TestSVGNonScalingStrokeClosedDashRunsRemainSeparateAtSeam` | Implemented — runtime unverified | Execute test; audit zero-length edges and odd/zero dash entries |


## L1396 — dash-array edge cases and offset normalization

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-007 | SVG stroke-dasharray odd-length list processing | Confirms odd-length dash arrays repeat the complete list before dash/gap alternation | `paint_test.go`: `TestSVGStrokeDashOddArrayRepeatsPattern` | Implemented — runtime unverified | Compare run geometry with independent renderer |
| STROKE-DASH-DB-008 | SVG stroke-dasharray zero entries | Covers zero-length dash/gap and consecutive zero entries without non-advancing traversal | `paint_test.go`: `TestSVGStrokeDashZeroEntriesAdvanceSafely` | Implemented — runtime unverified | Check whether adjacent runs across zero gaps need coalescing for cap semantics |
| STROKE-DASH-DB-009 | SVG stroke-dashoffset periodic normalization | Verifies offsets differing by complete pattern periods produce equivalent runs, including negative offsets | `paint_test.go`: `TestSVGStrokeDashOffsetNormalizesAcrossPositiveAndNegativePeriods` | Implemented — runtime unverified | Validate sign convention against normative examples and independent renderer |
| STROKE-DASH-DB-010 | SVG path distance through repeated vertices | Verifies zero-length segments do not consume dash distance or break continuous runs | `paint_test.go`: `TestSVGStrokeDashRepeatedVerticesDoNotConsumeDistance` | Implemented — runtime unverified | Execute and test interaction with closed paths / caps |


## L1397 — zero-length dash semantics and all-zero fallback

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-011 | SVG stroke-dasharray all-zero list | An all-zero dash list is treated as an undashed solid stroke | `paint_test.go`: `TestSVGStrokeDashAllZeroPatternFallsBackToSolidPath` | Implemented — runtime unverified | Verify end-to-end rendering for odd/even all-zero lists |
| STROKE-DASH-DB-012 | SVG zero-length dash and stroke-linecap | Zero-length on entries are retained as zero-length subpaths for round/square cap painting | `paint_test.go`: `TestSVGStrokeZeroLengthDashUsesLineCap`; `TestSVGStrokeDashZeroEntriesAdvanceSafely` | Implemented — primitive test authored, runtime unverified | Verify full SVG render, path endpoints, offset, closed seam, and non-scaling stroke |
| STROKE-DASH-DB-013 | SVG dash pattern zero-entry traversal | Zero entries are advanced individually rather than silently skipped; zero gaps keep adjacent dashes as separate capped runs | `paint_test.go`: `TestSVGStrokeDashZeroEntriesAdvanceSafely` | Implemented — runtime unverified | Compare adjacent cap behavior against independent SVG renderers |


## L1398 — zero-length subpaths, initial dash phase, and path-distance boundaries

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-014 | SVG stroke of zero-length subpaths; stroke-linecap | Zero-length subpath paints centered round/square caps and no butt cap, exercised through Render | `paint_test.go`: `TestSVGStrokeDashOnZeroLengthSubpathRespectsLineCap` | Implemented — runtime unverified | Execute full render fixtures and compare output |
| STROKE-DASH-DB-015 | SVG dash positions at initial phase and zero-length geometry | Retains the zero-length dash at distance zero when the initial dash phase is on; omits it when phase is in a gap | `paint_test.go`: `TestSVGStrokeZeroDashAtOriginDependsOnDashOffset`; `TestSVGStrokeDashZeroLengthGeometryUsesInitialPhase` | Implemented — runtime unverified | Validate offset sign/phase and renderer output |
| STROKE-DASH-DB-016 | SVG dash positions at segment boundaries and terminal path distance | Retains an interior zero-length dash at a segment boundary but does not start a new dash at the terminal path distance | `paint_test.go`: `TestSVGStrokeZeroDashAtSegmentBoundaryAndPathEnd` | Implemented — runtime unverified | Execute with curve/close segments and independent renderer |


## L1399 — subpath-local dash phase and zero-length stroke interactions

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-017 | SVG stroke dash pattern across multiple subpaths in one path element | Dash phase restarts at each subpath start; prior subpath length does not shift the next subpath's dash pattern | `path.go`: `parsePathWithTolerance`; `path.go`: `renderPathElement`; `paint_test.go`: `TestSVGStrokeDashPhaseRestartsForEachSubpath` | Implemented — runtime unverified | Execute rendered pixel fixture and compare with an independent SVG renderer |
| STROKE-DASH-DB-018 | SVG path distance across zero-length segments | Repeated vertices/zero-length segments do not consume dash distance or reset phase inside a non-zero subpath | `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGStrokeZeroLengthSegmentPreservesDashPhase` | Implemented — runtime unverified | Execute geometry fixture and cover curve/close segment boundaries |
| STROKE-DASH-DB-019 | SVG zero-length subpath linecap; vector-effect | Round/square caps paint a zero-length subpath while butt does not, in ordinary and non-scaling stroke paths | `paint.go`: `renderStrokePaint`; `engine.go`: `affineStrokePaintPolygon`; `paint_test.go`: `TestSVGZeroLengthSubpathLineCapsAcrossStrokeModes` | Implemented — runtime unverified | Execute all mode/cap combinations and compare with an independent SVG renderer |


## L1400 — shared stroke entry points and closed polygon repeated vertices

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-020 | SVG zero-length line/polyline subpaths; stroke-linecap; vector-effect | Line and polyline entry points delegate to the shared stroke path; round/square paint and butt does not, under ordinary and non-scaling stroke | `engine.go`: line/polyline dispatch; `paint.go`: `renderStrokePaint`; `paint_test.go`: `TestSVGZeroLengthLineAndPolylineCapsAcrossStrokeModes` | Implemented — runtime unverified | Execute element matrix and compare with independent renderer |
| STROKE-DASH-DB-021 | SVG polygon closed-path stroke; repeated vertices; stroke-dasharray | A repeated polygon vertex adds no distance and does not alter the dashed closed-outline raster | `engine.go`: polygon dispatch; `paint_test.go`: `TestSVGPolygonRepeatedVertexPreservesDashedStroke` | Implemented — runtime unverified | Execute pixel equivalence; separately review degenerate closed contours and closepath seam rules |


## L1401 — closed-path seam joins and zero-length closepath

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-022 | SVG stroke-linecap on zero-length closed subpaths; vector-effect | Round/square paint a centered shape and butt paints nothing, including a closed zero-length subpath | `paint_test.go`: `TestSVGClosedZeroLengthSubpathLineCaps` | Implemented — runtime unverified | Execute ordinary/non-scaling matrix and compare with independent renderer |
| STROKE-DASH-DB-023 | SVG closepath; stroke-linejoin versus stroke-linecap | A non-degenerate closed seam is joined and is independent of stroke-linecap; manual closure remains an open-subpath distinction | `path.go`: closepath parsing; `engine.go`: closed stroke handling; `paint_test.go`: `TestSVGClosedPathSeamUsesLineJoinNotLineCap` | Implemented — runtime unverified | Execute pixel equivalence and add explicit manual-closure contrast if needed |
| STROKE-DASH-DB-024 | SVG zero-length closepath segment; closed stroke dash continuity | An explicit zero-length closepath after a manual closing line preserves the same dashed closed-stroke raster as the implicit closepath edge | `path.go`: closepath parsing; `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGZeroLengthClosepathPreservesDashedClosedStroke` | Implemented — runtime unverified | Execute and compare seam dash phase/vertex handling with independent renderer |


| STROKE-DASH-DB-025 | SVG closepath versus manual lineto closure | A path ending at its start coordinate without Z remains open and uses endpoint caps; Z closes and joins the seam | `paint_test.go`: `TestSVGManualClosureRemainsOpenAtStrokeSeam` | Implemented — runtime unverified | Execute raster distinction and compare with SVG 2 reference renderer |


## L1402 — closed-path dash interval boundaries

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| STROKE-DASH-DB-026 | SVG 2 Painting §13.5.7 dash positions on closed subpaths | First and last dash intervals remain separate at a closed seam even when their endpoints coincide; each interval retains its own caps | `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGNonScalingStrokeClosedDashRunsRemainSeparateAtSeam` | Implemented — runtime unverified | Compare seam caps against browser/reference renderer, including zero entries and exact offsets |


| STROKE-DASH-DB-027 | SVG 2 dash positions at exact offset boundaries | An offset equal to the cumulative end of an on-entry retains a zero-length dash at the subpath origin | `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGStrokeDashOffsetAtDashEndRetainsZeroLengthStartDash`, `TestSVGStrokeDashOffsetAtDashEndOnZeroLengthSubpath` | Implemented — runtime unverified | Execute and compare zero-length cap events with independent renderer |


L1402 follow-up note: the all-zero dash-pattern fallback returns a single solid path run; existing regression `TestSVGStrokeDashAllZeroPatternFallsBackToSolidPath` covers the expected contract. Runtime verification remains outstanding.


| STROKE-DASH-DB-028 | SVG 2 dash positions at closed-path start/end with zero entries | Leading/trailing zero-length on entries are retained only at positions inside the finite subpath interval; terminal seam is not duplicated; full-period positive/negative offsets are equivalent | `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGStrokeDashZeroEntriesAtClosedPathSeam`, `TestSVGStrokeDashTrailingZeroEntryDoesNotDuplicateClosedSeam` | Implemented — runtime unverified | Execute and compare cap output at the closed seam with a browser/reference renderer |


| STROKE-DASH-DB-029 | SVG 2 zero-length gap followed by zero-length dash | A zero-length on-entry immediately following a zero-length gap remains a distinct dash interval even when a preceding positive dash ends at the same path distance | `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGStrokeZeroDashAfterZeroGapRetainsIndependentCapEvent` | Implemented — runtime unverified | Execute interval regression and compare round/square cap geometry against browser |


| STROKE-DASH-DB-030 | SVG 2 dash-position state transitions at segment boundaries | Exhausted positive dash entries are advanced immediately and must not be re-emitted as zero-length dash events; genuine zero-length on entries remain separate cap events | `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGStrokeDashZeroEntriesAtClosedPathSeam`, `TestSVGStrokeDashTrailingZeroEntryDoesNotDuplicateClosedSeam`, `TestSVGStrokeZeroDashAfterZeroGapRetainsIndependentCapEvent` | Implemented — isolated logic harness passed; repository tests unverified | Run full package tests and compare round/square cap output against a browser |


L1402 verification note: the existing `TestSVGStrokeDashZeroEntriesAdvanceSafely` case for `[0, 0, 2, 2]` now expects the zero-length on interval at the second pattern period boundary (distance 4), consistent with the SVG 2 position algorithm. The prior test expectation omitted this valid interval.


| PATHLENGTH-DASH-001 | SVG 2 pathLength does not affect percentage distance-along-a-path calculations | Scale absolute dash-array entries and absolute dashoffset only; retain percentage entries and percentage offset as viewport-relative values; duplicate per-entry metadata for odd dash lists | `engine.go`: `svgStyle`, `parseDashArrayWithViewportPathLength`, stroke cascade; `path.go`: `renderPathElement`; `paint_test.go`: `TestSVGPathLengthDoesNotScalePercentageDashComponents` | Implemented — runtime unverified | Verify mixed calc() decomposition, transforms, zero pathLength, and browser output |


L1403 verification note: odd dash-list calibration metadata is duplicated in lockstep with the values; the regression expects the pattern `2 10% 3` to become `2 10% 3 2 10% 3` with only absolute entries flagged for pathLength scaling.


| PATHLENGTH-DASH-002 | pathLength with non-scaling-stroke | Calibrate dash distances against transformed host-space path length when the non-scaling-stroke pipeline computes dash positions in host coordinates; retain local-space measurement for ordinary strokes | `path.go`: `renderPathElement`; `paint_test.go`: `TestSVGPathLengthNonScalingStrokeUsesHostPathDistance` | Implemented — runtime unverified | Compare transformed dash positions against browser rendering, including rotation, shear, and nonuniform scale |


L1403 verification note: `TestSVGPathLengthCalibrationMetadataInheritsWithDashStyle` verifies inherited dash values retain their original percentage-vs-absolute calibration metadata.


| PATHLENGTH-DASH-003 | Zero author path length | Treat zero as an infinite calibration factor: zero dash entries remain zero and positive absolute entries become +Infinity; preserve percentage entries; support infinite pattern entries in finite path splitting | `path.go`: `svgPathLengthScale`, `renderPathElement`; `engine.go`: `splitDashRuns`; `paint_test.go`: `TestSVGPathLengthZeroUsesInfiniteCalibration`, `TestSVGPathLengthZeroScaleAndZeroGeometry` | Implemented — runtime unverified | Verify infinite dashoffset semantics and browser rendering |
| PATHLENGTH-CSS-001 | SVG 2 path-length CSS property and pathLength presentation mapping | Resolve `path-length` through the existing CSS cascade, with XML `pathLength` as the presentation hint | `engine.go`: `styleProperty`, `svgPresentationAttributeApplies`; `path.go`: `svgComputedPathLength`; `paint_test.go`: `TestSVGPathLengthCSSPropertyOverridesPresentationAttribute` | Implemented — runtime unverified | Validate CSS length grammar and all supported geometry hosts |


| PATHLENGTH-DASH-004 | Mixed calc() dash length-percentage components | For linear calc() expressions, isolate the absolute component using a zero percentage basis and preserve the viewport-relative remainder; carry the split through inherited and odd-length dash lists | `engine.go`: `svgStrokeLengthPathLengthParts`, dash cascade; `path.go`: dash and offset calibration; `paint_test.go`: `TestSVGPathLengthCalcScalesOnlyAbsoluteDashContribution` | Implemented — runtime unverified | Model nonlinear min/max/clamp length-percentage component behavior and compare browser output |


L1403 verification note: dashoffset calc() component metadata now has a direct parser/style regression in `TestSVGPathLengthDashOffsetCalcPreservesPercentagePart`.


L1403 applicability note: the `path-length` CSS property and `pathLength` presentation mapping share one explicit applies-to predicate for the seven SVG geometry hosts.


L1403 CSS grammar note: `validSVGPathLengthCSSValue` filters invalid CSS path-length candidates before the normal cascade; the unitless positive XML `pathLength` presentation value remains valid and distinct from CSS grammar.


L1403 CSS variable note: `svgComputedPathLength` now validates `var()` substitution results using the CSS `path-length` length grammar, not merely the numeric used-value parser.


L1403 CSS cascade note: a selected `var()` declaration that becomes invalid at computed-value time does not re-run the cascade or revive the `pathLength` presentation hint; this is covered separately from pre-cascade invalid CSS fallback.


| CSS-LAYER-IDENTITY-001 | CSS Syntax escaped identifier segments versus nested layer separators | Decode escaped dots as part of one layer-name segment and encode path segments unambiguously; escaped `framework\.theme` must remain distinct from nested `framework.theme` | `engine.go`: `parseCSSLayerName`, `appendCSSLayerPath`; `paint_test.go`: `TestSVGPathLengthEscapedLayerNameIdentity` | Implemented / authored regressions — runtime unverified | Execute normal/important ordering fixtures and compare computed custom-property results with a browser |

L1426 verification note: added four render-equivalence cases distinguishing an escaped-dot top-level layer identifier from a nested layer path. The matrix checks both declaration orders for normal declarations and reversed layer precedence for important declarations. Corrected the parser comment to describe escaped-dot decoding and length-prefixed identity encoding. No production cascade behavior was changed.


| CSS-LAYER-ROLLBACK-002 | Reopened nested named layers and revert-layer candidate rollback | Reopening a named nested layer across style elements retains one layer identity; revert-layer removes all candidates in that layer, then resolves the next eligible layer using normal/important ordering and selector specificity | `engine.go`: `collectCSSRules`, `cssCascadeCandidateWins`, `resolveCSSCascadeCandidates`, `cssCustomPropertyValue`; `paint_test.go`: `TestSVGPathLengthReopenedNestedLayerRollback` | Implementation path audited; regression tests authored — runtime unverified | Execute normal, important, and same-layer specificity cases; verify computed custom-property result against a browser |

L1427 verification note: added three render-equivalence subtests to the existing paint_test.go. They cover normal rollback across separate style elements, important rollback in reversed layer order, and a higher-specificity revert-layer candidate removing lower-specificity declarations from the same reopened layer. No new test file or production cascade change was made.


| PATHLENGTH-CSS-002 | Invalid raw path-length declarations are discarded before cascade | Reject invalid stylesheet and inline CSS values before candidate selection so earlier declarations, lower-specificity rules, and lower-priority origins remain eligible; preserve computed-value invalidation semantics for invalid var() substitutions | `engine.go`: `collectCSSRules`, `cssDeclarationValue`, `validSVGPathLengthCSSValue`; `paint_test.go`: `TestSVGPathLengthInvalidCSSDeclarationsAreDiscardedBeforeCascade` | Corrected implementation and authored regressions — runtime unverified | Execute all raw-invalid recovery cases and confirm invalid-at-computed-value var() behavior remains unset without cascade re-entry |

L1428 verification note: found that path-length was validated only after stylesheet/inline winner selection, allowing an invalid raw declaration to suppress an earlier valid candidate. Added pre-cascade filtering in stylesheet rule collection and inline declaration selection. Added five render-equivalence cases for invalid higher-specificity declarations, duplicate declarations, important declarations, inline recovery, and stylesheet fallback. This does not change the separate rule for invalid values produced after var() substitution.


| PATHLENGTH-GRAMMAR-003 | SVG 2 path-length CSS value grammar and CSS-wide keywords | Accept `none`, global keywords, non-negative absolute/font-relative lengths, zero-only unitless numbers, and supported length math; reject percentages, nonzero unitless numbers, negative values, unsupported dimensions, and non-finite values | `engine.go`: `validSVGPathLengthCSSValue`, `svgCSSMathLength`; `paint_test.go`: `TestSVGPathLengthCSSValueGrammarBoundaries`, `TestSVGPathLengthCSSWideKeywordsOverridePresentationAttribute` | Regression matrix authored — runtime unverified | Execute grammar matrix and presentation-hint/global-keyword rendering cases; compare with current SVG 2 Paths specification and browser implementations |

L1429 verification note: added a table-driven grammar matrix for zero spellings, exponent notation, absolute and font-relative units, unsupported units/dimensions, non-finite values, negative lengths, math functions, and deferred `var()` values. Added render-equivalence coverage for `none`, `initial`, `unset`, `revert`, and inline `revert-layer` against the `pathLength` presentation attribute. No production change was made because the current validation and keyword handling paths appear consistent with the normative grammar; runtime confirmation remains outstanding.


| PATHLENGTH-USE-004 | SVG 2 path-length zero-length calibration across geometry renderers | A computed zero author length uses +Infinity scaling: positive non-percentage dash distances become +Infinity, zero distances remain zero, and percentage contributions remain unchanged; CSS property and mapped presentation attribute must agree on every applicable geometry | `path.go`: `svgComputedPathLength`, `svgPathLengthScale`, `svgStrokeStyleWithPathLength`; `engine.go`: rect/circle/ellipse/line/polyline/polygon dispatch; `paint_test.go`: `TestSVGPathLengthCSSZeroCalibrationAcrossGeometry` | Regression matrix authored — runtime unverified | Run focused/full tests and compare browser behavior; separately scope textPath and motion-path consumers |

L1430 audit note: traced computed-value resolution, author/user path-distance ratio, zero-to-infinity handling, mixed percentage/absolute dash components, non-scaling-stroke coordinate selection, and the geometry renderer dispatch. The seven supported geometry types (path, rect, circle, ellipse, line, polygon, polyline) route through `svgStrokeStyleWithPathLength`; no missing stroke-renderer call was found. Added a seven-geometry render-equivalence matrix proving that CSS `path-length: 0px` should match the mapped `pathLength="0"` behavior. TextPath positioning and motion animation remain separate consumer coverage gaps, not silently treated as implemented by stroke calibration.


| PATHLENGTH-DASH-005 | Mixed percentage/absolute dasharray and dashoffset on all path-length geometry hosts | Preserve percentage components while calibrating absolute components, and ensure CSS `path-length` matches the `pathLength` presentation mapping for path, rect, circle, ellipse, line, polygon, and polyline | `path.go`: shared `svgStrokeStyleWithPathLength`; `paint_test.go`: `TestSVGPathLengthMixedDashComponentsAcrossGeometry` | Regression matrix authored — runtime unverified | Execute all seven geometry fixtures; compare mixed length-percentage behavior against browser output |

L1431 capability boundary: the renderer currently returns `ErrUnsupportedElement` for `text`; therefore `textPath` cannot currently be rendered or counted as a path-length consumer. `animateMotion` belongs to the separately planned dynamic/SMIL workstream and is not part of static SVG 1.1 coverage. Do not count either feature toward path-length completion until the relevant text layout or animation subsystem exists and has clause-level tests.


| PATHLENGTH-DASH-006 | Odd dasharray repetition and negative dashoffset phase after calibration | Repeat odd dash lists to an even alternating sequence, calibrate absolute portions, and preserve negative phase equivalence across all seven path-length geometry hosts | `path.go`: `svgStrokeStyleWithPathLength`, `splitDashRuns`; `paint_test.go`: `TestSVGPathLengthOddDashNegativeOffsetAcrossGeometry` | Regression matrix authored — runtime unverified | Execute seven geometry fixtures; add explicit seam-cap visual checks when the raster stroke cap oracle is available |

L1432 verification note: existing helper tests already cover odd-list repetition, zero entries, positive/negative offset modulo equivalence, and closed-path seam interval separation. Added a render-level seven-geometry matrix combining odd-length dash repetition, negative dashoffset, and CSS-vs-presentation path-length equivalence. This avoids duplicating lower-level segmentation tests while checking the full style-to-render path.


| PATHLENGTH-CAP-007 | Zero-length dash cap rendering under zero path-length calibration | A zero on-entry remains a cap event under `pathLength=0`; butt/round/square cap selection and CSS-vs-presentation mapping must remain consistent across geometry hosts | `paint_test.go`: `TestSVGPathLengthZeroDashCapsAcrossGeometry` | 21 render comparisons authored — runtime unverified | Execute all seven geometry hosts × three linecap values and compare against SVG browser references for cap shape |

L1433 audit: zero-length subpath and zero-length dash cap behavior already had lower-level/render tests, but their interaction with zero path-length calibration was not covered across all geometry hosts or all three linecap values. Added a 7×3 integration matrix; no production change is justified until it runs and reveals a concrete mismatch.


| PATHLENGTH-SEAM-008 | Zero-length dash event at a closed-contour origin under zero calibration | Preserve the distinction between a zero-length dash endpoint cap and the closed contour's seam join; butt omits the zero-length cap while round/square render it | `paint_test.go`: `TestSVGPathLengthZeroDashAtClosedSeam` | 6 render cases authored — runtime unverified | Run both closed path and polygon cases against the renderer and browser references |

L1434 adds a targeted seam integration matrix: closed `path` and `polygon` × `butt`/`round`/`square`, with `pathLength=0` and `stroke-dasharray="0 4"`. The test checks CSS-vs-attribute pixel equivalence and verifies the zero-length dash cap distinction at the contour origin.


| PATHLENGTH-MIXED-009 | Zero path-length calibration with mixed absolute/percentage dash values | Scale only the absolute contribution; percentage contribution remains viewport-relative and zero dash entries remain cap events | `paint_test.go`: `TestSVGPathLengthZeroMixedDashComponents` | 3 render cases authored — runtime unverified | Validate mixed calc dasharray and dashoffset in transformed and non-scaling-stroke contexts |

L1435 combines zero calibration with mixed dash entries: percentage-only `0 10%` must remain pixel-identical with and without `pathLength`; `0 calc(10% + 2px)` must retain the round-cap zero event while its positive absolute gap becomes infinite; `calc(10% + 2px) 10%` must keep the finite contour covered by the infinite on-entry.


| PATHLENGTH-TRANSFORM-010 | Mixed dasharray/dashoffset with transformed geometry and vector effects | Ordinary stroke calibrates in local path space; non-scaling stroke calibrates against transformed host-space geometry; percentage contributions remain unscaled | `paint_test.go`: `TestSVGPathLengthMixedDashValuesAcrossTransformModes` | 2 render comparisons authored — runtime unverified | Add non-uniform scale/rotation and nested transform coverage; compare browser raster references |

L1436 adds a mixed `calc()` dasharray and mixed `calc()` dashoffset to a transformed path, and checks CSS `path-length` against the XML `pathLength` presentation mapping for both `vector-effect:none` and `non-scaling-stroke`. Existing L1391 coverage already asserts host-space dash positions and fixed stroke width; this test composes mixed component parsing with that coordinate-space split.


| PATHLENGTH-NESTED-XFORM-011 | Nested transform composition with path-length | Verify CSS/attribute equivalence across non-uniform scale, rotation+translation, shear+non-uniform scale, for ordinary and non-scaling strokes | `paint_test.go`: `TestSVGPathLengthNestedTransformMatrixAcrossStrokeModes` | 6 render comparisons authored — runtime unverified | Add reference-browser comparison and test transformed geometry boundaries/dash phase with independent expected pixels |

L1437 adds six nested-transform integration comparisons. Three transform stacks (non-uniform scale; rotation plus translation; shear plus non-uniform scale) are exercised in both ordinary and non-scaling stroke modes, with mixed percentage/absolute dasharray and dashoffset values. CSS `path-length` is compared with the `pathLength` presentation attribute.


## L1438 — independent nested-transform path-length dash coordinates (2026-12-18)
Add an independent pixel-equivalence oracle for path-length dash calibration under nested non-uniform transforms. The ordinary-stroke reference uses the local path length divided by the author `pathLength`; the non-scaling-stroke reference uses the composed host-space path length divided by the same author value. Keep the regression in `paint_test.go` and avoid relying only on CSS-vs-presentation equivalence.

**Status: authored — runtime-unverified.** Next verify rotated/non-axis-aligned paths, then closed and multiple subpaths. Browser raster parity and normal Go verification remain outstanding.


## L1439 — rotated nested-transform path-length dash coordinates (2026-12-18)

Extended `TestSVGPathLengthNestedTransformDashCoordinates` in `paint_test.go` with a rotation-before-non-uniform-scale transform stack. The matrix now compares ordinary-stroke calibration against local path length and non-scaling-stroke calibration against the length derived from the complete composed transform, using explicit dash-length reference renders.

**Status: authored — runtime-unverified.** A local clone/test run was blocked because the environment could not resolve github.com. Next: close/multiple-subpath path-length accumulation and dash-phase semantics; do not claim conformance until Go and browser verification are available.


## L1440 — closed-subpath perimeter calibration (2026-12-18)

Added `TestSVGPathLengthClosedSubpathIncludesClosingSegment` to `paint_test.go`. A closed square with perimeter 40 and `pathLength="4"` is compared against an explicit `10 10` dash list, proving the expected calibration includes the closing edge at the render-output level. Audited existing `TestSVGPathLengthUsesAggregateSubpathDistance`: it already covers aggregate lengths across multiple subpaths and phase restart at each subpath boundary by comparing two ten-unit subpaths against a solid render when the calibrated on-dash is ten units.

Implementation inspection confirms `svgPathLengthScale` sums all drawable subpath segments and adds the closing edge for closed contours. **Status: authored / runtime-unverified**; no production change or conformance claim pending executable Go and browser validation. Next: nonzero dashoffset across closed-plus-open multiple subpaths.


## L1441 — dash phase after closed-to-open subpath boundary (2026-12-18)

Added `TestSVGPathLengthDashOffsetRestartsAfterClosedSubpath` to `paint_test.go`. The fixture compares one path containing a closed 40-unit square followed by a 10-unit open subpath, calibrated with `pathLength="5"`, `stroke-dasharray="1 1"`, and nonzero offset `0.5`, against two separate path elements with explicitly scaled `10 10` dashes and offset 5. Pixel equality checks aggregate pathLength calibration and phase restart after the closed contour. Existing tests cover general per-subpath phase restart and closed-seam dash segmentation.

**Status: authored / runtime-unverified.** No production change or conformance claim pending executable Go and browser-reference validation. Next: audit all pathLength geometry and stroke consumers.


## L1442 — rounded rectangle pathLength perimeter (2026-12-18)

The pathLength geometry audit identified a missing direct fixture for rounded `<rect>` elements. Added `TestRoundedRectPathLengthDashCalibrationUsesRoundedPerimeter` to `rounded_rect_test.go`. The test computes a rounded-outline perimeter with `roundedRectPath` using the renderer's pathLength sampling tolerance, then compares `pathLength="1"` plus `stroke-dasharray="0.25 0.25"` against explicit dash lengths derived from one quarter of that perimeter. It exercises the rounded corners and the shared closed-outline calibration path.

Source review confirms rounded rectangles pass their flattened closed outline into `svgStrokeStyleWithPathLength`. No production change was justified. **Status: authored / runtime-unverified**; gofmt, Go execution, and browser comparison remain outstanding. Next: audit rounded-rectangle radius semantics and transform modes for pathLength.


## L1443 — rounded rectangle radius semantics with pathLength (2026-12-18)

Added `TestRoundedRectPathLengthRadiusResolutionEquivalence` to `rounded_rect_test.go`. Four render comparisons cover `rx` inheriting `ry`, `ry` inheriting `rx`, percentage radii resolving against viewport width/height, and oversized radii clamping to half the rectangle box. All fixtures include `pathLength="1"` and a dash pattern, checking radius semantics in combination with stroke calibration.

Source review traced geometry cascade resolution, `svgCornerRadii`, `svgRectCornerRadii`, rounded outline construction, and the rect pathLength stroke consumer. No production change was justified. **Status: authored / runtime-unverified**; Go formatting/execution and browser comparison remain outstanding. Next: transformed rounded rectangles in ordinary and non-scaling stroke modes.


## L1444 — transformed rounded rectangle pathLength (2026-12-18)

Added `TestRoundedRectPathLengthTransformedDashCalibration` to `rounded_rect_test.go`. Pixel comparisons cover nested non-uniform scaling and rotation followed by non-uniform scaling, each under ordinary and `non-scaling-stroke`. The explicit dash oracle uses local rounded-outline perimeter for ordinary stroke and the composed transformed perimeter for non-scaling stroke. This complements the existing path transform tests with direct `<rect rx ry>` coverage.

No production change. **Status: authored / runtime-unverified**; the fixture's transform coordinate assumptions still require execution and browser-reference comparison. Next: consolidate pathLength evidence by geometry and style consumer.


## L1445 — pathLength evidence matrix (2026-12-18)

The shared svgStrokeStyleWithPathLength dispatch is source-reviewed for rect (including rounded rect), circle, ellipse, line, polygon, polyline, and path. The property applicability test covers the seven geometry types and rejects containers, resources, and foreign-namespace paths. A render-level smoke test covers line, polyline, polygon, plain rect, circle, and ellipse; dedicated rounded-rect tests cover perimeter, radius semantics, and transform/stroke modes.

Evidence inventory:
- Geometry dispatch and property applicability: source-reviewed; tests authored for all geometry families.
- CSS/presentation cascade, invalid fallback, var() resolution, dasharray/dashoffset, percentage and calc() handling: source-reviewed; tests authored.
- Closed/multiple subpaths, curve measurement, local-space ordinary stroke, transformed non-scaling stroke, zero/invalid calibration: source-reviewed; tests authored.
- use custom-property fallback: source-reviewed; tests authored for host fallback and direct-vs-instance line equivalence.
- Go runtime and independent browser conformance: not verified.

No production change in this audit. All listed test evidence remains authored / runtime-unverified; do not equate test presence with pass status or claim 100% verified SVG 1.1 coverage. Next: add focused reference-instance and transformed non-path geometry comparisons, then run focused and full validation when dependencies are available.


## L1446 — transformed non-path geometry pathLength (2026-12-18)

Added TestSVGPathLengthTransformedNonPathGeometryDashCoordinates in paint_test.go. It covers line, polyline, and polygon under nested rotation/non-uniform scale/translation, comparing pathLength-calibrated dash patterns with explicit dash lengths. Ordinary stroke uses local segment/perimeter length; non-scaling stroke uses the transformed host-space length. This checks three non-path geometry consumers against independent geometric dash oracles.

No production change; shared source dispatch was already present. Evidence status: authored / source-reviewed / runtime-unverified. No Go test or browser-reference result is claimed. Next: transformed circle/ellipse and referenced-instance equivalence.


## PATH-USE-01 — Referenced geometry path-length in use shadow trees

| Atomic behavior | Implementation / regression evidence | Evidence state | Open qualification |
|---|---|---|---|
| Referenced circle, ellipse, rect and path compute `path-length` in the instance context; the host custom property is a fallback and declarations on the referenced geometry retain cascade priority | Shared geometry stroke helper and use-instance custom-property scopes; `paint_test.go`: `TestSVGPathLengthUseReferencedGeometryInstances`, `TestSVGPathLengthUseReferencedGeometryCascadePriority` | Authored — unverified | Execute tests; independently compare transformed circle/ellipse distance and cascade behavior with a reference renderer |


## L1279 — nested SVG child excluded by SVG 1.1 ClipPath content model

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-036 | §14.3.5 ClipPath content model | Nested svg is a container element and is not an allowed SVG 1.1 ClipPath child; reject it instead of treating nested viewport rendering as SVG 1.1 coverage | `clip_test.go`: `TestClipPathNestedSVGChildIsRejectedBySVG11ContentModel` | Authored — unverified; rejected by implementation | If nested svg support is desired, track it as a separately scoped extension and test against SVG 2, not the SVG 1.1 denominator |


## L1281 — switch child rejected by SVG 1.1 ClipPath content model

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-040 | §14.3.5 ClipPath content model | switch is not an allowed ClipPath child; reject the invalid child rather than applying switch selection inside the resource | `clip_test.go`: `TestClipPathSwitchChildIsRejectedBySVG11ContentModel` | Authored — unverified | Confirm error handling and keep switch coverage in its own valid content context |


## L1283 — descriptive and animation children do not define ClipPath geometry

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-041 | §14.3.5 ClipPath content model | title, desc, metadata, and animation elements are accepted as non-geometry children; in this static renderer they do not independently add silhouettes, while sibling shape geometry still defines the clip | `engine.go`; `clip_test.go`: `TestClipPathDescriptiveAndAnimationChildrenDoNotContributeGeometry` | Authored — unverified | Execute and compare with SVG 1.1 static-profile expectations; audit all animation element names supported by the parser |


## L1284 — next ClipPath conformance slice

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-042 | §14.3.5 and Appendix F.2 Error processing | Direct SVG href and legacy XLink fallback resolve to permitted local SVG shape targets; percent-encoded fragments decode; missing, external, foreign-namespace, indirect, and empty-authoritative href cases fail closed as unsupported by this renderer | `clip_test.go`: `TestClipPathUseRequiresDirectGeometryReference`, `TestClipPathUseReferenceHrefVariants` | Authored — unverified | Compare external IRI support and first-error document behavior with the full SVG 1.1 reference processing model; this renderer currently reports an error instead of partial output |


## L1285 — ClipPath child visibility and logical OR

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-043 | §14.3.5 child visibility and multiple-child composition | Visible child silhouettes are logically OR-combined; children with display:none or visibility:hidden do not contribute to the clipping path | `engine.go`; `clip_test.go`: `TestClipPathVisibleChildrenAreUnionedAndInvisibleChildrenSkipped` | Authored — unverified | Execute pixel checks for both visible lobes and both excluded children; audit visibility inheritance and overrides |


## L1286 — clipping references on ClipPath and its children

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-044 | §14.3.5 nested clipping semantics | A clip-path on an individual child intersects that child's silhouette before sibling OR composition; resource-level clip-path is implemented by the later aggregate-silhouette intersection path (CLIP-DB-045 onward) | `engine.go`; `clip_test.go`: `TestClipPathChildClipPathIntersectsBeforeSiblingUnion`, plus resource-level cases CLIP-DB-045–052 | Source implementation and regression cases present — runtime-unverified | Execute child- and resource-level cases together; compare multi-child OR, transforms, objectBoundingBox mapping, cycles, and fractional edge coverage with an independent renderer |


## L1287 — clip-path on the ClipPath resource

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-045 | §14.3.5 resource-level nested clipping | A valid clip-path on a clipPath intersects the aggregate silhouette after child silhouettes are OR-combined; inner userSpaceOnUse and objectBoundingBox coordinate modes are both exercised | `engine.go`; `clip_test.go`: `TestClipPathResourceClipPathIntersectsAggregateSilhouette` | Authored — unverified | Verify resource-level intersection with multi-child resources, transforms, and cycles; compare fractional edge coverage with browser reference output |


## L1288 — resource-level ClipPath multi-child and CSS cases

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-046 | §14.3.5 aggregate silhouette intersection | Resource-level clip-path intersects the OR-combined silhouettes of multiple children; CSS style declaration on clipPath is resolved | `clip_test.go`: `TestClipPathResourceClipPathIntersectsMultiChildUnion` | Authored — unverified | Execute pixel parity test; add transform and nested-cycle coverage after confirming expected reference error behavior |


## L1289 — ClipPath transform ordering with resource-level intersection

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-047 | §7.14 transformable elements; §14.3.5 | The referenced clipPath transform is composed with the target coordinate context before child geometry and the resource-level clip-path intersection are evaluated; translation and non-uniform scaling are covered | `engine.go`; `clip_test.go`: `TestClipPathResourceClipPathTransformOrdering` | Authored — unverified | Add rotation/skew and objectBoundingBox interaction cases; compare matrix composition with reference browser output |

## L1290 — resource-level ClipPath recursion

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-048 | §14.3.5; reference processing | Self-referential and mutually-referential resource-level clip-path references terminate deterministically without unbounded recursion or mask allocation | `engine.go`; `clip_test.go`: `TestClipPathResourceClipPathCyclesTerminate` | Authored — unverified | Confirm empty-result cycle behavior against SVG error processing; test mixed child/resource cycles and depth-limit boundaries |


## L1291 — clipPathUnits defaults and invalid values

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-049 | §14. clipping and clipPathUnits attribute definition | Omitted clipPathUnits behaves as userSpaceOnUse; recognized values are userSpaceOnUse/objectBoundingBox; invalid values are rejected by this renderer instead of silently choosing a coordinate system | `engine.go`; `clip_test.go`: `TestClipPathUnitsDefaultAndInvalidValue` | Authored — unverified | Confirm invalid enumeration recovery against SVG 1.1 error processing; test resource-level intersection with default units |


## L1292 — transformed resource-level objectBoundingBox intersection

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-050 | §7.4, §7.6, §7.11, §14.3.5 | A resource-level clipPath intersection using objectBoundingBox follows the referenced ClipPath's rotation/skew transform and the target's transform without losing the resource-local normalized bounds | `engine.go`; `clip_test.go`: `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew` | Authored — unverified | Execute pixel probes; compare with independent reference renderers and include skewY/combined rotate+skew cases |


## L1293 — mixed child-level and resource-level cycles

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-051 | §14.3.5; reference processing | Child-level clip-path references that recurse to the containing ClipPath, directly or through another resource's resource-level clip-path, terminate without exposing unclipped geometry | `engine.go`; `clip_test.go`: `TestClipPathMixedChildAndResourceCyclesTerminate` | Authored — unverified | Confirm SVG 1.1 error recovery semantics and add depth-budget boundary assertions |


## L1294 — ClipPath reference-depth boundary

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-052 | SVG implementation structural/reference processing limit | A resource-level ClipPath chain of exactly `maxSVGReferenceDepth` references is accepted; one additional active reference returns `ErrDocumentTooComplex` | `engine.go`: `activeSVGReferenceDepth`; `clip_test.go`: `TestClipPathResourceReferenceDepthBoundary` | Authored — unverified | Execute boundary cases; inspect deferred mask/layer release after over-limit failure and mixed-kind reference nesting |


## L1295 — mixed use and ClipPath reference-depth budget

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-053 | SVG implementation structural/reference processing limit | Alternating active `use` instances and ClipPath resources consume one shared reference-depth budget; exact combined limit is accepted and one additional pair is rejected | `engine.go`: `activeSVGReferenceDepth`; `clip_test.go`: `TestClipPathMixedUseReferenceDepthBoundary` | Authored — unverified | Execute boundary cases and extend mixed-kind coverage to mask/filter/pattern scopes |


## L1296 — resource-level intersection allocation unwind

| ID | Implementation safety area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-054 | Temporary surface budget and reference-stack cleanup | Failure in the nested resource-level intersection path releases every intermediate layer/mask reservation, clears ClipPath recursion state, and permits retry with the same budget | `clip_test.go`: `TestClipPathResourceIntersectionBudgetFailureRestoresState`; `engine.go`: deferred release callbacks | Authored — unverified | Execute test; verify failure occurs at the intended nested mask allocation and no additional mutable state escapes |


## L1297 — invalid nested ClipPath IRI and clipPathUnits recovery

| ID | SVG/CSS value-processing area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-055 | `clip-path` URL value parsing and local resource resolution | Malformed, unresolved local, and external resource-level IRIs do not create an empty intersection mask; the valid outer ClipPath geometry remains rendered | `clip_test.go`: `TestClipPathResourceInvalidIRILeavesResourceGeometryUnclipped` | Authored — unverified | Confirm exact SVG 1.1/CSS invalid-value and external-reference behavior before claiming normative conformance |
| CLIP-DB-056 | Renderer handling of unsupported `clipPathUnits` | Invalid units in a nested resource intersection produce the renderer's explicit unsupported-value error, unwind all surfaces/stacks, and allow retry after correction | `clip_test.go`: `TestClipPathNestedInvalidUnitsRestoresBudgetAndStack` | Authored — unverified; implementation policy | Explicit error is this renderer's policy; do not describe it as the only SVG-mandated recovery |


## L1298 — skewY resource transform coverage

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-057 | Coordinate transformations applied to ClipPath resources | Resource-level objectBoundingBox intersection follows a vertical skew together with the target translation; inside/outside pixel probes distinguish the transformed half-clip | `clip_test.go`: `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew/skewY_resource` | Authored — unverified | Execute pixel probes and compare against an independent SVG renderer |


## L1298b — compound resource transform

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-058 | Ordered composition of transform-list operations on a ClipPath resource | Resource transform combines translation and skewY before objectBoundingBox intersection; inside/outside probes validate the composed result relative to a translated target | `clip_test.go`: `TestClipPathResourceObjectBoundingBoxIntersectionFollowsRotationAndSkew/translated_skewY_resource` | Authored — unverified | Confirm transform-list multiplication order and pixel coordinates with execution and an independent renderer |


## L1467 — zero-radius arc after closepath and aggregate point budget (2026-12-18)

SVG 1.1 §8.3 treats an elliptical arc with either radius equal to zero as a straight line. After `closepath`, a drawing command begins a new subpath at the restored subpath start; therefore this zero-radius arc contributes both the implicit start point and its endpoint.

- Implementation path: `tokenizePath`, `parsePathWithTolerance`, and `arcToPoints` in `path.go`.
- Consolidated regression: `path_parser_test.go`, `TestParsePathZeroRadiusArcAfterClosepathRespectsAggregatePointBudget`.
- Exact boundary: the implicit start plus the line endpoint fill the remaining aggregate point budget exactly.
- Failure boundary: one fewer available point returns `ErrDocumentTooComplex` and no partial geometry.
- Evidence state: **Authored — unverified**. The source path already maps zero-radius arcs to a line; this increment adds missing post-closepath budget and geometry evidence. Local execution and independent-renderer comparison remain outstanding.
- Next: repeated `closepath` and `moveto` aggregate-point accounting, followed by the broader SVG 1.1 §8.3 command/separator audit.


## L1468 — repeated closepath and relative moveto accounting (2026-12-18)

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-CLOSE-DB-001 | SVG 1.1 §8.3.3 closepath; §8.3.4 moveto | Repeated closepath commands do not add phantom subpaths or geometry; a following relative moveto is resolved from the restored subpath start and creates exactly one new moveto point | `path_parser_test.go`: `TestParsePathRepeatedClosepathAndMovetoAccounting` | Authored — unverified | Execute focused and full tests; extend exact aggregate budget coverage across repeated moveto groups and inspect marker metadata at closed boundaries |


## L1469 — moveto implicit lineto and comma-wsp grammar

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-MOVE-DB-001 | SVG 1.1 §8.3.4 moveto | Additional coordinate pairs after the first moveto pair are interpreted as lineto pairs; relative pairs are accumulated from the current point, including after closepath | `path_parser_test.go`: `TestParsePathMovetoAdditionalPairsBecomeLineto` | Authored — unverified | Execute tests; verify all parameter-group transitions and point-budget accounting |
| PATH-SEP-DB-001 | SVG 1.1 §8.3.9 grammar, comma-wsp | Legal comma-wsp separators parse equivalently to whitespace; leading, trailing, doubled, and command-adjacent commas are rejected without partial geometry | `path_parser_test.go`: `TestParsePathCommaWSPSeparatorMatrix` | Authored — unverified | Confirm complete grammar across sign adjacency, decimal adjacency, exponents, and arc flags |


## L1470 — SVG path number tokenization and adjacency

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-NUM-ADJ-001 | SVG 1.1 §8.3.9, number grammar | A sign or decimal point may delimit adjacent numbers; exponent signs remain part of the exponent; malformed exponent, sign, and decimal forms are rejected without partial geometry | `path_parser_test.go`: `TestParsePathAdjacentNumberGrammar` | Authored — unverified | Execute matrix; compare token boundaries with a conforming SVG parser and test all command arities |


## L1471 — command parameter arity and moveto aggregate budget

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-ARITY-001 | SVG 1.1 §8.3 path command grammar | M/L/T require pairs, H/V one value, C six, S/Q four, and A seven; incomplete groups or groups interrupted by a command are rejected without partial geometry | `path_parser_test.go`: `TestParsePathRejectsTruncatedCommandParameterGroups` | Authored — unverified | Execute matrix and test excess/repeated complete groups for each command |
| PATH-BUDGET-MOVE-001 | SVG 1.1 §8.3.4 moveto plus implementation resource limit | Each moveto-created subpath contributes its initial point to the aggregate path budget; exact maximum succeeds and one additional moveto fails without partial geometry | `path_parser_test.go`: `TestParsePathMovetoCreatedSubpathsRespectAggregatePointBudget` | Authored — unverified | Execute boundary fixture; verify subpath metadata and marker handling |


## L1472 — repeated parameter groups and smooth-curve state

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-REPEAT-GROUP-001 | SVG 1.1 §8.3 command grammar | Additional complete parameter groups repeat the active command; compact and explicitly repeated forms produce identical geometry for L/H/V/C/S/Q/T/A, including relative coordinates | `path_parser_test.go`: `TestParsePathRepeatedCommandParameterGroups` | Authored — unverified | Execute equivalence matrix; add M implicit-pair and closepath transition checks |
| PATH-SMOOTH-RESET-001 | SVG 1.1 §8.3.6 cubic and §8.3.7 quadratic Bézier commands | A non-compatible intervening drawing command resets smooth-control reflection; S/T use the current point as their first control when no compatible predecessor exists | `path_parser_test.go`: `TestParsePathNonCurveCommandResetsSmoothControlReflection` | Authored — unverified | Expand command-reset matrix to every command family and inspect marker tangents |


## L1473 — compact elliptical-arc flag boundaries

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-ARC-FLAG-001 | SVG 1.1 §8.3.8 elliptical arc grammar | Large-arc and sweep flags are single-character 0/1 tokens; flags may touch each other and the following coordinate, including repeated arc groups; invalid flag spellings fail without partial geometry | `path_parser_test.go`: `TestParsePathCompactArcFlagBoundaries` | Authored — unverified | Execute matrix; validate arc endpoint/tangent and marker behavior against an independent renderer |


## L1474 — marker vertices and subpath tangent boundaries

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-MARKER-VERTEX-001 | SVG 1.1 §11. marker placement and orientation; §8.3 path subpaths | Marker vertex/tangent metadata aligns per subpath; open endpoints and midpoints retain incoming/outgoing directions; closepath records closing direction; explicit moveto isolates subpaths; implicit post-close continuation uses its first direction at the closed boundary | `path_parser_test.go`: `TestParsePathMarkerVertexAndTangentMetadata` | Authored — unverified | Confirm whether closepath's repeated start vertex representation matches marker-start/mid/end placement semantics; run renderer comparison |


### PATH-MARKER-VERTEX-001 — implementation correction

The closepath metadata now copies the first segment's outgoing tangent onto the repeated closing endpoint, in addition to retaining the closing segment's incoming tangent. This models the SVG 1.1 §11.6.3 rule that the final vertex of a closed subpath coincides with its initial vertex. Regression assertion: `TestParsePathMarkerVertexAndTangentMetadata`. Evidence state: source and test authored/committed; runtime-unverified. Normative reference: https://www.w3.org/TR/SVG11/painting.html#MarkerProperties


## L1475 — degenerate curve and arc endpoint tangents

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-MARKER-TANGENT-002 | SVG 1.1 §11.6.3 marker orientation; §8.3.6 cubic, §8.3.7 quadratic, §8.3.8 arc | Cubic/quadratic endpoint tangent selection falls through coincident control points to the next available derivative; zero-radius arcs use their endpoint chord; fully collapsed curves retain zero derivative vectors | `path_parser_test.go`: `TestParsePathDegenerateCurveAndArcEndpointTangents` | Authored — unverified | Determine consumer-level orientation for zero vectors and zero-length line segments, including neighboring non-zero segments |


## L1476 — smooth cubic marker endpoint tangents

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| PATH-MARKER-TANGENT-003 | SVG 1.1 §8.3.5 smooth cubic command; §11.6.3 marker orientation | `S` contributes analytic start/end tangent vectors; coincident controls fall through to the next non-zero derivative vector, matching `C` behavior | `path_parser_test.go`: `TestParsePathSmoothCubicMarkerEndpointTangents` | Source fix + authored regression — unverified | Verify end-to-end marker raster orientation for S after zero-length/control-degenerate curves; compare an independent renderer |


## L1493 — SVG 1.1 clip applicability render-path audit (2026-12-18)

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-DB-059 | SVG 1.1 §14.3.3 clip property applicability and §6.17 viewport-establishing elements | Trace every applicable element from computed-style resolution to the final raster clip, distinguishing directly rendered elements from referenced instances | `engine.go`: `svg11PropertyAppliesTo`, `renderNode`, `renderNodeContent`; `image_element.go`: `drawSVGImage` | Audit completed; the foreignObject gap identified here is implemented in CLIP-DB-060; runtime unverified | `svg` and referenced `symbol` share the nested-SVG clip wrapper; `image` has its own `clip:rect()` raster gate. The positive-size `foreignObject` gap found by this audit is addressed in L1494. CSS cascade integration and runtime conformance checks remain open. |

The applicability audit confirms that `symbol` is instantiated as an `svg` node by `use`, so its computed clip reaches the existing nested-SVG clipping wrapper. `image` resolves the clip property in `drawSVGImage` and gates samples in the transformed image coordinate system. Positive-size `foreignObject` is a reachable rendering path; unlike the other applicable elements, it currently clips its HTML layout to its geometry viewport but does not intersect the SVG 1.1 `clip` property. This is a concrete implementation gap, not merely an unverified test gap.

**Evidence: source-reviewed only.** No Go tests, gofmt, vet, or independent-renderer comparison were run for this audit. Do not count this item as verified conformance.

**Next:** implement the foreignObject legacy clip rectangle as an additional polygon intersection in `foreignObjectViewportDeviceClip`; preserve transformed geometry clipping and surface-bound clipping. Add table-driven regressions to an existing foreignObject/viewport test file rather than creating a new test file. Then update this ledger and the protocol inventory with the exact implementation and validation evidence.


## L1494 — foreignObject legacy clip implementation (2026-12-18)

| ID | SVG 1.1 clause area | Atomic behavior implemented | Regression location | Evidence state | Remaining verification |
|---|---|---|---|---|---|
| CLIP-DB-060 | SVG 1.1 §6.17 and §14.3.3 | Apply the non-inherited `clip:rect()` to the `foreignObject` viewport by resolving against its width/height, offsetting by its x/y viewport origin, transforming to device space, and intersecting with the geometry viewport and destination surface | `engine.go`: `foreignObjectViewportDeviceClip`; `engine_viewport_test.go`: `TestForeignObjectViewportClipIntersectsLegacyClipRect`, `TestForeignObjectViewportClipEmptyAndInvalidValues` | Implementation committed; focused helper tests authored; source-reviewed only | Add end-to-end CSS cascade/render tests (presentation attribute, inline style, stylesheet/custom property), run gofmt and Go tests/vet, and compare against an independent SVG renderer. |

The render path now passes the already-computed `s.clip` value into `foreignObjectViewportDeviceClip`, so the new geometric intersection is downstream of the existing CSS cascade. The helper treats `auto` and invalid values as no additional clip, returns an empty polygon for a valid but empty rectangle, and retains transformed quadrilateral boundaries rather than expanding them to an axis-aligned bounding box.

**Evidence boundary:** commits contain production code and test source only. No local Go execution, gofmt, vet, or browser/reference-renderer comparison was performed. Do not mark CLIP-DB-060 as conformance-verified until those checks pass.


## L1495 — foreignObject clip cascade integration coverage (2026-12-18)

| ID | SVG 1.1 clause area | Atomic behavior under test | Regression location | Evidence state | Remaining verification |
|---|---|---|---|---|---|
| CLIP-DB-061 | SVG 1.1 §14.3.3 and §6.17 | Carry the computed non-inherited `clip:rect()` through presentation attributes, inline style, stylesheet declarations, and stylesheet custom-property substitution into the foreignObject device-space clip; verify XHTML pixels are bounded by the clip | `engine_viewport_test.go`: `TestForeignObjectLegacyClipRectRenderCascade`; legacy helper call sites updated for the new `clipValue` argument | Integration regressions authored/committed; runtime-unverified | Resolve the deferred module-path/CI issue when scheduled, then run focused and full Go tests, gofmt, vet, and independent renderer comparison. Confirm all cascade fixtures pass on an executable runner. |

**Evidence boundary (re-audited 2026-12-22):** test source exists, but no test pass is claimed. The earlier workflow note about a module-path mismatch is stale: current `go.mod` declares `github.com/jilieryuyi/go-svg`, and `cmd/svg2image/main.go` imports that exact module path. The previously recorded mismatch is therefore not a current blocker. No focused test, full test, or vet pass has been established for this ledger item; exact-head CI remains the required execution evidence.


## L1496 — foreignObject clip non-uniform affine scale regression (2026-12-18)

| ID | SVG 1.1 clause area | Atomic behavior under test | Regression location | Evidence state | Remaining verification |
|---|---|---|---|---|---|
| CLIP-DB-062 | SVG 1.1 §14.3.3 and §6.17 | Transform the foreignObject viewport and legacy `clip:rect()` with independent x/y scale factors and translation; assert the resulting device-space polygon remains within the expected transformed clip rectangle | `engine_viewport_test.go`: `TestForeignObjectViewportClipScalesLegacyClipRect` | Test source committed; runtime-unverified | Execute alongside translation, rotation, cascade, empty-rect, and invalid-value tests; run gofmt, full Go tests, vet, and independent renderer comparison after the deferred module-path issue is addressed. |

**Evidence boundary:** the assertion is authored from the affine transform geometry; no runtime pass is claimed. This extends geometric source coverage only.


## L1497 — duplicate SVG 1.1 clip parser test declaration cleanup (2026-12-18)

| ID | Scope | Change | Location | Evidence state | Remaining verification |
|---|---|---|---|---|---|
| TEST-DB-001 | Go test source integrity for SVG 1.1 clip parser | Remove a second identical `TestSVG11ClipValueParser` declaration while preserving the complete parser input table and assertions | `clip_test.go`: duplicate declaration removed; source scan reports 212 test functions and no duplicate names | Source-level duplicate scan complete; runtime-unverified | Run gofmt, focused clip tests, full Go tests, and vet after resolving the deferred module-path issue. |

**Evidence boundary:** a source scan confirms one declaration remains and no duplicate test function names remain in `clip_test.go`; this is not a substitute for Go compilation or test execution.


## L1498 — SVG 1.1 clip length units and applicability cross-check (2026-12-18)

| ID | Clause area | Atomic behavior / source path | Regression evidence | Evidence state | Remaining verification |
|---|---|---|---|---|---|
| CLIP-DB-063 | SVG 1.1 §§7.10, 14.3.3 | Resolve unitless, px, physical, em/ex clip lengths in the active user coordinate system; apply legacy clip in nested SVG, foreignObject, Pattern, and Marker rendering contexts | `engine_viewport_test.go`: `TestForeignObjectViewportClipResolvesLengthUnits`, `TestForeignObjectViewportClipRejectsEmptyAndReversedRectangles`; Pattern tests in `pattern_test.go`; Marker tests in `marker_test.go` | Source cross-check and regression authorship complete; runtime-unverified | Run focused suites, gofmt, full tests, vet, and independent renderer comparisons. Audit remaining cascade and coordinate-system edge cases. |

The SVG 1.1 Recommendation specifies that viewport-establishing elements, Pattern, and Marker are the applicable `clip` targets; unitless values represent current user coordinates, while supported unit identifiers include em, ex, px, pt, pc, cm, mm, and in. Percentages are not part of the `clip` property value grammar. This entry records a bounded source audit, not full SVG 1.1 coverage completion.


## L1499 — SVG `ex` unit selected-font x-height precision gap (2026-12-18)

| ID | Clause area | Source evidence | Current behavior | Status | Required follow-up |
|---|---|---|---|---|---|
| UNITS-DB-001 | SVG 1.1 §7.10; CSS length unit `ex` | `engine.go` resolves `ex` using `fontSize * 0.5`; `font.go` exposes ascent/descent/lineGap but no x-height metric | Deterministic half-em approximation | Partial; not exact conformance | Add optional selected-font x-height capability without breaking existing providers; pass resolved x-height into SVG length conversion and add provider-backed tests with differing x-height ratios. |

The L1498 unit tests validate the current fallback arithmetic only. They must not be interpreted as proving selected-font x-height conformance.


## L1500 — optional selected-font x-height provider capability (2026-12-18)

| ID | Scope | Change | Regression location | Evidence state | Remaining work |
|---|---|---|---|---|---|
| FONT-DB-001 | CSS font-relative `ex` length support | Add optional public `FontFaceXHeightAtSize` and internal adapter lookup; validate finite positive x-height not exceeding requested font size; leave existing interfaces and `FontMetrics` layout unchanged | `font.go`, `engine.go`, `engine_viewport_test.go`: `TestPublicFontProviderBridgeExposesSelectedFontXHeight`, `TestValidateForeignFontXHeight` | Source committed; runtime-unverified | Thread x-height into all relevant SVG length resolvers and CSS math; implement 0.5em fallback where determination is unavailable; add end-to-end SVG tests. |

CSS Values Level 3/4 defines `ex` using the used x-height of the first available font and specifies 0.5em when determining x-height is impossible or impractical. This entry records an optional provider capability only; it does not establish end-to-end `ex` conformance.


## L1501 — selected-font x-height resolver plumbing (2026-12-18)

| ID | Scope | Change | Regression location | Evidence state | Remaining work |
|---|---|---|---|---|---|
| FONT-DB-002 | CSS `ex` unit conversion | Add optional x-height input to CSS math, nested SVG length, viewport length, and SVG 1.1 clip-bound resolvers; centralize validation and 0.5em fallback | `engine.go`, `engine_viewport_test.go`: `TestSVGExLengthUsesSelectedFontXHeightAndFallback`, `TestSVG11ClipBoundsUsesSelectedFontXHeight` | Source committed; runtime-unverified | Thread actual selected/fallback font metrics from rendering context into all relevant resolvers; add Render integration tests. |

Compatibility: all previous resolver call sites remain valid and retain the 0.5em fallback when no x-height is passed. This entry does not claim automatic font discovery or complete `ex` conformance.


## L1504 — SVG 1.1 clip rectangle selected-font x-height propagation

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-EX-DB-001 | SVG 1.1 `clip:rect()`; CSS `ex` unit; selected-font x-height | Nested SVG viewport/clip mapping and foreignObject clip bounds receive the computed x-height; Marker resolves its own selected-font x-height; Pattern tile creation resolves its own font chain before clipping | `engine.go`: nested SVG and foreignObject clip paths; `marker.go`: Marker clip path; `pattern.go`: Pattern clip helper; `engine_viewport_test.go`: `TestForeignObjectClipUsesSelectedFontXHeight`; `pattern_test.go`: `TestPatternSVG11ClipUsesSelectedFontXHeight`; `marker_test.go`: `TestMarkerSVG11ClipBoundsUseSelectedFontXHeight`, `TestMarkerRenderClipUsesSelectedFontXHeight`; `engine_viewport_test.go`: `TestNestedSVGRenderClipUsesSelectedFontXHeight` | Implemented — runtime unverified | Execute Go checks and compare with an independent renderer |


| CLIP-EX-DB-002 | CSS `ex` selected-font metric in nested SVG and Marker Render pipeline | Public `Render()` output must clip at 4 × the registered face x-height (0.62em), not the 0.5em fallback | `engine_viewport_test.go`: `TestNestedSVGRenderClipUsesSelectedFontXHeight`; `marker_test.go`: `TestMarkerRenderClipUsesSelectedFontXHeight` | Test source committed — runtime unverified | Execute focused/full Go tests and compare actual pixels with an independent renderer |


| CSS-EX-USE-001 | CSS `ex` in SVG `<use>` x/y instance placement and clipPath mapping | Geometry bounds and rendered user-space clipPath must use the same selected-font x-height as the rendered use instance | `engine_viewport_test.go`: `TestUseGeometryBoundsUseSelectedFontXHeight`, `TestUseClipPathOffsetUsesSelectedFontXHeight` | Source and regression committed — runtime unverified | Execute focused/root tests and compare pixels with an independent renderer |


| CSS-EX-BOUNDS-001 | Selected-font `ex` in legacy analytical geometry bounds | Bounds traversal must preserve inherited computed font context for foreignObject, basic shapes, and referenced use instances | `engine_viewport_test.go`: `TestLegacyForeignObjectGeometryBoundsUseSelectedFontXHeight`, `TestLegacyGeometryBoundsInheritSelectedFontXHeight` | Source and tests committed — runtime unverified | Execute focused/full tests and compare geometry against rendered pixels |
| CSS-EX-STROKE-001 | Selected-font `ex` in stroke lengths and pathLength dash calibration | Direct stroke lengths and the absolute component of mixed CSS math must use the same selected x-height | `engine_viewport_test.go`: `TestSVGStrokeLengthUsesSelectedFontXHeight` | Source and test committed — runtime unverified | Execute test and compare dash/stroke output with independent SVG renderer |


| CSS-EX-FO-001 | Selected-font `ex` in foreignObject viewport geometry | ForeignObject x/y/width/height and geometry constraints must use the same selected x-height as its clip and content pipeline | `engine_viewport_test.go`: `TestForeignObjectRenderGeometryUsesSelectedFontXHeight` | Source and test committed — runtime unverified | Execute focused/root tests and compare viewport pixels with an independent renderer |


## L1510 — hidden geometry must not resolve font metrics

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GEO-BOUNDS-DB-001 | SVG display property; objectBoundingBox geometry traversal; CSS font metrics | A subtree with computed `display:none` contributes no geometry and must be skipped before selected-font metric lookup | `engine.go`: `nodeGeometryBoundsWithStyle`; `engine_viewport_test.go`: `TestHiddenGeometryDoesNotResolveUnavailableFont` | `engine_viewport_test.go` | Authored — unverified | Execute focused/full tests; verify stylesheet cascade variants and ensure hidden descendants never trigger resource/provider work |


## L1511 — computed display value before geometry/font traversal

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GEO-BOUNDS-DB-002 | CSS Display; CSS Custom Properties; SVG objectBoundingBox geometry | Resolve custom-property substitution in the winning `display` declaration before geometry traversal; `display:none` excludes the subtree and avoids font metric lookup | `engine.go`: `svgNodeDisplayNone`, `nodeGeometryBoundsWithStyle`, `nodeGeometryBoundsWithViewport` | `engine_viewport_test.go`: `TestHiddenGeometryDoesNotResolveUnavailableFont` | Authored — unverified | Verify stylesheet layers, invalid substitution and CSS-wide keywords; execute focused/full tests |


## L1512 — stylesheet cascade in hidden geometry bounds

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GEO-BOUNDS-DB-003 | CSS Cascade; Cascade Layers; CSS Display; SVG geometry bounds | Hidden-node exclusion follows winning stylesheet declaration, including normal layer order and reversed important layer order | `engine.go`: `svgNodeDisplayNone` → `styleProperty` → stylesheet cascade | `engine_viewport_test.go`: `TestHiddenGeometryUsesStylesheetDisplayCascade` | Authored — unverified | Execute test; add selector/specificity and nested-layer cases where supported; compare with independent browser renderer |


## L1513 — display var() fallback and invalid-at-computed-value handling

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GEO-BOUNDS-DB-004 | CSS Custom Properties; CSS Display; computed-value invalidation | Direct/nested `var()` fallbacks resolving to `none` exclude geometry; missing variables without fallback invalidate the declaration; `initial`/`unset` do not become `none` | `engine.go`: `svgNodeDisplayNone` and shared custom-property resolver | `engine_viewport_test.go`: `TestHiddenGeometryUsesStylesheetDisplayCascade` | Authored — unverified | Execute matrix; verify empty custom-property token streams, CSS-wide keywords, and cascade rollback |


## L1514 — computed display for subtree paint-bound eligibility

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GEO-BOUNDS-DB-005 | CSS Cascade; CSS Custom Properties; SVG paint/geometry bounds | Subtree paint-bound eligibility must ignore computed-hidden descendants using the same display resolution as analytical geometry bounds | `engine.go`: `svgSubtreeHasGeometryOnlyPaintBounds` and `svgSubtreeHasSupportedPaintBounds` → `svgNodeDisplayNone` | `engine_viewport_test.go`: `TestHiddenSubtreePaintBoundsUseComputedDisplay` | Implemented/test authored — unverified | Audit objectBoundingBox callers and verify cascade/var behavior under executed tests |


## L1515 — computed display at raster traversal entry

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GEO-BOUNDS-DB-006 | CSS Display; CSS Cascade; CSS Custom Properties; SVG rendering tree | Raster traversal skips computed-hidden nodes before clip-path/resource processing and descendant rendering | `engine.go`: `renderNode` → `svgNodeDisplayNone` | `engine_viewport_test.go`: `TestRenderNodeSkipsComputedHiddenSubtree` | Implemented/test authored — unverified | Audit objectBoundingBox reference geometry and clip resource traversal; execute tests |


## L1516 — display-none clipPath resource

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| CLIP-RESOURCE-DB-007 | SVG 1.1 Clipping Paths; CSS Display; CSS Cascade; CSS Custom Properties | A referenced clipPath with computed display:none is absent and must not suppress its target with an empty clip | `engine.go`: `renderNode` clip resource resolution → `svgNodeDisplayNone` | `engine_viewport_test.go`: `TestDisplayNoneClipPathDoesNotSuppressTarget` | Implemented/test authored — unverified | Audit objectBoundingBox with hidden and nested `use` targets; execute tests |


## L1517 — hidden referenced use geometry

| ID | SVG/CSS clause area | Behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| USE-INSTANCE-DB-008 | SVG 2 Use Element; CSS Display; CSS Cascade | Referenced roots computing to display:none contribute empty geometry and no rendered instance pixels, including nested use references | `engine.go`: `nodeGeometryBoundsForUseInstance` → `nodeGeometryBoundsWithViewport`; `renderNode` use-instance traversal | `engine_viewport_test.go`: `TestUseInstanceGeometrySkipsComputedHiddenReferencedRoots` | Test authored/committed — unverified | Add stylesheet/custom-property variants and validate objectBoundingBox clip mapping; execute tests |


## L1518 — referenced-use display cascade

| ID | SVG/CSS clause area | Behavior under review | Implementation/test path | Evidence state | Open audit question |
|---|---|---|---|---|---|
| USE-INSTANCE-DB-009 | SVG 2 Use Element; CSS Display; CSS Custom Properties | A referenced root computing to display:none is omitted from direct and nested use geometry/raster traversal, whether display comes from inline style, stylesheet, var() fallback, or inherited custom properties | `engine.go`: `nodeGeometryBoundsForUseInstance` → `nodeGeometryBoundsWithViewport`; `engine_viewport_test.go`: `TestUseInstanceGeometrySkipsComputedHiddenReferencedRoots` | Test authored/committed — runtime unverified | Audit objectBoundingBox clip mapping for transformed/nested use instances; execute tests |


## L1519 — objectBoundingBox clipping of use instances

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-008 | SVG 1.1 Clipping Paths; SVG Use Element | A half-width objectBoundingBox clip maps against direct and nested use-instance geometry, including instance x/y offsets | `engine.go`: `renderNode` objectBoundingBox mapping; `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regression authored/committed — runtime unverified | Validate transforms/viewBox and degenerate geometry; execute tests |


## L1520 — transformed use instance clipping

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-009 | SVG 1.1 Clipping Paths; SVG Use Element; SVG coordinate transformations | objectBoundingBox mapping remains correct when referenced group and host use both transform geometry | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regression authored/committed — runtime unverified | Verify runtime, then cover symbol/viewBox and degenerate geometry |


## L1521 — symbol viewBox and degenerate object bounds

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-010 | SVG 1.1 Clipping Paths; SVG Use Element; SVG coordinate systems | objectBoundingBox clipping maps a symbol viewBox through use viewport sizing; zero-width referenced geometry yields no valid object bounding box | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regressions authored/committed — runtime unverified | Verify referenced svg viewport variants and nonzero-height degeneracy |


## L1522 — referenced SVG viewport and degenerate object bounds

**Progress: 3/4 checklist items complete (75%); runtime validation and independent-renderer comparison remain open.**

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-011 | SVG 1.1 Clipping Paths; SVG Use Element; SVG coordinate systems | objectBoundingBox clipping maps referenced nested `svg` viewBox instances through `use` viewport sizing; zero-height referenced geometry, like zero-width geometry, contributes no valid object bounding box | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regressions authored/committed — runtime unverified | Verify nested SVG viewport sizing, both degenerate axes, and transform/viewBox interactions by executing tests and comparing a reference renderer |

## L1523 — preserveAspectRatio meet/slice in use-instance object bounds

**Progress: 3/4 tasks complete (75%); runtime and reference-renderer validation remain pending.**

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-012 | SVG 1.1 Coordinate Systems; Use Element; Clipping Paths | objectBoundingBox clip mapping follows the painted local bounds of symbol viewBox instances using xMidYMid meet and slice, not merely the declared use viewport | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regressions authored/committed — runtime unverified | Confirm meet letterboxing and slice viewport clipping against an independent renderer; add alignment variants if discrepancies are found |

## L1524 — preserveAspectRatio alignment and objectBoundingBox instance bounds

**Progress: 3/4 tasks complete (75%); runtime and reference-renderer validation remain pending.**

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-013 | SVG 1.1 Coordinate Systems; Use Element; Clipping Paths | meet alignment changes the referenced symbol's painted local bounds before objectBoundingBox normalization; xMin and xMax placements must not be treated as xMid | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regressions authored/committed — runtime unverified | Validate aligned meet and cross-axis alignment behavior with an independent renderer |

## L1525 — vertical preserveAspectRatio alignment in use-instance bounds

**Progress: 4/5 tasks complete (80%); runtime and reference-renderer validation remain pending.**

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-014 | SVG 1.1 Coordinate Systems; Use Element; Clipping Paths | yMin/yMid/yMax meet alignment in a portrait use viewport changes the referenced content's local bounds; objectBoundingBox normalization follows the actual aligned geometry | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regressions authored/committed — runtime unverified | Verify vertical alignment and interaction with viewport clipping against an independent renderer |

## L1526 — slice alignment and nested use transform bounds

**Progress: 4/5 tasks complete (80%); runtime and reference-renderer validation remain pending.**

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-OBJECT-BBOX-015 | SVG 1.1 Coordinate Systems; Use Element; Clipping Paths | xMinYMin/xMidYMid/xMaxYMax slice and an outer transform on nested use instances preserve viewport clipping and objectBoundingBox mapping | `engine_viewport_test.go`: `TestObjectBoundingBoxClipPathMapsUseInstanceBounds` | Pixel regressions authored/committed — runtime unverified | Verify slice overflow clipping and nested transform composition against an independent renderer |

## L1527 — preserveAspectRatio inheritance and none-mode fallback

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| VIEWPORT-PAR-016 | SVG 1.1 Coordinate Systems; Viewports | explicit CSS-wide inherit follows the parent computed value; initial/unset use the initial mapping; invalid inherited parent values fall back safely; align=none ignores meet/slice | `engine_viewport_test.go`: `TestComputedPreserveAspectRatioExplicitInheritAndInitial`, `TestPreserveAspectRatioNoneIgnoresMeetOrSlice` | Source regressions authored/committed — runtime unverified | Confirm inheritance and none-mode pixel equivalence at runtime; keep defer semantics scoped to the relevant element context |

## L1528 — root/nested viewport alignment equivalence matrix

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| VIEWPORT-PAR-017 | SVG 1.1 Coordinate Systems; Viewports; preserveAspectRatio | Root SVG and nested SVG viewport mapping produce identical raster output for all nine alignment positions under both meet and slice, including non-zero/fractional viewBox origins | `engine_viewport_test.go`: `TestNestedSVGViewportMappingMatchesRootViewportRaster` | Expanded regression matrix authored/committed — runtime unverified | Validate all 18 alignment/mode combinations against runtime output and an independent renderer |



## L1593 — ClipPath inheritance isolation across use instances

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-INHERIT-016 | SVG 1.1 Clipping Paths; SVG Use Element; CSS Inheritance and Cascade | A referenced descendant with explicit clip-path: inherit resolves against each use instance's inherited style context; clipped and unclipped sibling instances remain isolated | engine_viewport_test.go: TestClipPathUseInstanceInheritanceIsIsolatedAcrossSiblings | Pixel regression authored/committed — runtime unverified | Execute focused/full tests; compare per-instance clip output with an independent renderer; audit nested use chains and inherited CSS custom properties |


## L1594 — ClipPath inheritance through nested use trees

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-INHERIT-017 | SVG 1.1 Clipping Paths; SVG Use Element; CSS Inheritance and Cascade | An inherited clip-path on leaf geometry propagates through an intermediate referenced group/use instance, while sibling outer use instances retain independent inherited values | `engine_viewport_test.go`: `TestClipPathInheritancePropagatesThroughNestedUseInstances` | Pixel regression authored/committed — runtime unverified | Execute focused/full tests; verify nested shadow-tree inheritance and clipping against an independent renderer; test three or more nesting levels and CSS custom-property interaction |


## L1595 — CSS custom properties in nested use ClipPath inheritance

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-INHERIT-018 | SVG 1.1 Clipping Paths; SVG Use Element; CSS Custom Properties and Inheritance | `var()` in a descendant's computed `clip-path` resolves against the active use-instance custom-property context; missing/cyclic values use the `none` fallback/initial behavior without leaking across sibling instances | `engine_viewport_test.go`: `TestClipPathCustomPropertyInheritanceThroughNestedUseInstances` | Production substitution path and pixel regression committed — runtime unverified | Validate nested instance custom-property inheritance, fallback parsing, cycles, and invalid-at-computed-value behavior against an independent renderer |


## L1596 — Three-level use-tree custom-property inheritance and nested fallback

| ID | SVG/CSS clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-INHERIT-019 | SVG Use Element; CSS Custom Properties, Inheritance, and `var()` substitution | A leaf `clip-path` using nested `var()` fallbacks resolves custom properties inherited across three successive use shadow-tree boundaries; primary and fallback values remain scoped to their outer sibling instances | `engine_viewport_test.go`: `TestClipPathCustomPropertyInheritanceAcrossThreeNestedUseInstances` | Pixel regression authored/committed — runtime unverified | Verify nested fallback tokenization, cycle handling, and shadow-tree inheritance against a standards-compliant independent renderer |


## L1597 — objectBoundingBox ClipPath on use instances

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-OBJECT-BOUNDING-020 | SVG 1.1 Clipping Paths (`clipPathUnits`); SVG Use Element | A normalized objectBoundingBox clip is mapped to the referenced geometry bounds independently for each `<use>` instance, including the instance x/y placement | `engine_viewport_test.go`: `TestUseObjectBoundingBoxClipPathUsesInstanceGeometryBounds` | Pixel regression authored/committed — runtime unverified | Validate zero-area bounds, transformed referenced geometry, nested `<use>` references, and renderer interoperability |


## L1598 — transformed geometry bounds for use objectBoundingBox clips

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-OBJECT-BOUNDING-021 | SVG 1.1 Clipping Paths (`clipPathUnits`); SVG Use Element; Transformations | A referenced group's local geometry bounds define the objectBoundingBox frame, which is then composed with the referenced group's transform and the individual `<use>` instance placement | `engine_viewport_test.go`: `TestUseObjectBoundingBoxClipPathComposesReferencedGroupTransform` | Pixel regression authored/committed — runtime unverified | Verify nested `<use>` chains, non-translation transforms, rotated/skewed bounds, and independent-renderer interoperability |


## L1599 — nested use geometry bounds for objectBoundingBox clipping

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-OBJECT-BOUNDING-022 | SVG 1.1 Clipping Paths (`clipPathUnits`); SVG Use Element | An outer `<use>` instance referencing a group with a nested `<use>` derives its objectBoundingBox from the nested referenced geometry and both levels of instance placement | `engine_viewport_test.go`: `TestUseObjectBoundingBoxClipPathUsesNestedUseGeometryBounds` | Pixel regression authored/committed — runtime unverified | Validate deeper chains, nested transforms, symbol/svg viewport instances, and independent-renderer interoperability |


## L1600 — symbol viewport geometry in use objectBoundingBox clips

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-OBJECT-BOUNDING-023 | SVG 1.1 Use Element; SVG Viewports and `viewBox`; Clipping Paths (`clipPathUnits`) | A `<symbol>` referenced by `<use>` establishes its instance viewport; viewBox mapping and use width/height determine the rendered geometry bounds used by objectBoundingBox clipping | `engine_viewport_test.go`: `TestUseObjectBoundingBoxClipPathUsesSymbolViewportGeometryBounds` | Pixel regression authored/committed — runtime unverified | Validate referenced `<svg>` viewport parity, preserveAspectRatio variants, nested viewports, and renderer interoperability |


## L1601 — referenced SVG viewport geometry in use objectBoundingBox clips

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-OBJECT-BOUNDING-024 | SVG 1.1 Use Element; SVG Viewports and `viewBox`; Clipping Paths (`clipPathUnits`) | A nested `<svg>` referenced by `<use>` establishes an instance viewport; use width/height and viewBox mapping determine geometry bounds for objectBoundingBox clipping | `engine_viewport_test.go`: `TestUseObjectBoundingBoxClipPathUsesReferencedSVGViewportGeometryBounds` | Pixel regression authored/committed — runtime unverified | Validate nested SVG x/y semantics, preserveAspectRatio variants, nested viewports, and renderer interoperability |


## L1602 — preserveAspectRatio meet alignment in referenced SVG clipping bounds

| ID | SVG clause area | Behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| CLIP-USE-OBJECT-BOUNDING-025 | SVG Viewports and `viewBox`; `preserveAspectRatio`; Use Element; Clipping Paths (`clipPathUnits`) | `meet` alignment slack (`xMinYMid` / `xMaxYMid`) contributes to the referenced SVG instance transform before objectBoundingBox clipping | `engine_viewport_test.go`: `TestUseObjectBoundingBoxClipPathRespectsReferencedSVGMeetAlignment` | Pixel regression authored/committed — runtime unverified | Add `xMid`, vertical alignment variants, `slice`, and independent renderer comparison |


## L1622 — VP-003 / VP-005: non-uniform preserveAspectRatio mapping

Targeted source audit: `parsePreserveAspectRatio` accepts `none` with the optional meetOrSlice token and leaves the mode irrelevant; both `renderTreeWithBudget` and `nestedSVGViewportMatrix` retain independent x/y scale factors and subtract the non-zero viewBox origin on each axis. Added `TestPreserveAspectRatioNoneUsesNonUniformScaleAndViewBoxOrigin` in `engine_viewport_test.go` to check exact root/nested raster bounds. Evidence state: authored — unverified. This is a focused branch regression, not acceptance of VP-003/VP-005.


## L1623 — VP-004 / VP-005: nested viewport transform composition

Added `TestNestedSVGViewBoxComposesWithAncestorAndDescendantTransforms` to assert exact device-space bounds for (1) an ancestor group applying translation and non-uniform scale to a nested SVG viewport and (2) a descendant translated group inside the nested viewBox. The cases explicitly exercise a non-zero viewBox origin. Evidence state: authored — unverified; no production behavior change is claimed.


## L1624 — VP-006: nested SVG overflow default and explicit values

Source audit: `nestedSVGViewportClipsOverflow` applies the nested SVG default clip when overflow is unspecified, resolves CSS variables, treats `visible`/`initial`/`unset` as non-clipping, and treats `hidden`/`clip`/`scroll` as clipping. Added `TestNestedSVGViewportOverflowDefaultsAndOverrides` to exercise these branches with raster samples. Evidence state: authored — unverified; no production fix is claimed.


## L1625 — VP-007 / VP-008: percentage basis and viewport context restoration

Source audit: `renderTree` pushes a nested SVG viewport context using its viewBox dimensions and origin (or viewport dimensions and zero origin), then restores the prior width, height, and origin with a deferred scope. Added `TestNestedSVGPercentageGeometryUsesCurrentViewportAndRestoresParent` for nested and non-nested viewBox percentage bases. Evidence state: authored — unverified; no production fix is claimed.


## L1626 — VP-009: font-relative lengths and computed-value context

Source audit covered `rootComputedFontSize`, `styleFor` font-size inheritance, `svgComputedFontXHeight` fallback, `nestedSVGViewportProperty`, and `svgGeometryProperty` custom-property substitution. Added `TestNestedSVGFontRelativeAndVariableLengthsUseScopedContext` to check nested `em`/`ex`, root-based `rem`, percentages, custom properties, and sibling isolation. Evidence state: authored — unverified; no production fix is claimed.


## L1627 — VP-010: normalized viewport diagonal and axis references

Source audit: `svgCircleRadius` resolves `r` against `svgViewportNormalizedDiagonal`; `svgEllipseRadii` delegates to `svgCornerRadii`, which uses width for `rx` and height for `ry`; nested SVG rendering recomputes `viewportDiagonal` from viewBox extents and restores the prior viewport scope. Added `TestSVGNormalizedDiagonalAndEllipsePercentageLengthBases`. Evidence state: authored — unverified; no production fix is claimed.


## L1628 — VP-011: stroke length-percentage normalized diagonal

Source audit: `svgStrokeLength` uses `svgStyle.viewportDiagonal`; stroke width, dash array, and dash offset route through that resolver. `parseDashArrayWithViewportPathLength` resolves each dash component through the same basis. `resolveSVGStrokeCascade` / `styleFor` resolve custom properties before parsing. Nested SVG setup recomputes `containerStyle.viewportDiagonal` from the nested user-space viewport and scopes it with the viewport context. Added `TestSVGStrokeLengthPercentagesUseScopedNormalizedDiagonal`. Evidence state: authored — unverified; no production fix claimed.


## L1629 — VP-012: non-scaling stroke and transform separation

Source audit: `resolveSVGVectorEffectCascade` resolves `vector-effect` and custom properties; `styleFor` resets this non-inherited property unless explicitly inherited or set. `svgStrokeLength` still resolves stroke percentages against the active `viewportDiagonal`. `affineStrokePaintPolygon` transforms geometry into host points and paints non-scaling stroke with identity transform, while ordinary stroke follows the element matrix. Added `TestSVGNonScalingStrokeUsesScopedViewportLengthAndTransform`. Evidence state: authored — unverified; no production fix claimed.


## L1630 — VP-013: non-scaling stroke transform and painted bounds

Source audit: `affineStrokePaintPolygon` maps geometry into host coordinates and invokes the stroke rasterizer with identity transform for `non-scaling-stroke`; ordinary stroke follows the affine matrix. `svgStrokeBoundsExpansion` and `svgSubtreeHasSupportedPaintBounds` intentionally reject non-scaling stroke and marker-bearing geometry, including relevant `<use>` bounds. Added `TestSVGNonScalingStrokeTransformAndPaintBoundsScope`. Evidence state: authored — unverified; no production fix claimed. Marker visual interaction remains an explicit follow-up.


## L1631 — VP-014: marker property cascade versus marker rendering

Source audit: `marker.go` contains the Marker resource painter and placement path, including start/mid/end, orientation, markerUnits, viewBox mapping, reference coordinates, overflow, clipping, and context paint. `svgStrokeBoundsExpansion` conservatively declines marker-bearing geometry because resource-aware extents are not modeled; this is a painted-bounds limitation, not absence of Marker rendering. Added `TestSVGMarkerPropertiesResolveThroughPresentationAndCSSCascade` for presentation attributes, CSS custom properties, inheritance, and `none`. Evidence state: renderer exists; new cascade regression authored but runtime verification remains pending.


## L1632 — VP-015: Marker resource availability under display suppression

SVG 2 requires Marker resources to remain available for reference when the Marker element or an ancestor is `display:none` in the source tree. Added `TestReferencedMarkerRendersWhenMarkerOrAncestorIsDisplayNone` to compare normal, Marker-hidden, and ancestor-hidden rendering. Evidence state: authored regression; execution and independent-renderer comparison pending.

## L1634 — VP-016: conservative Marker painted-bounds classification

Source audit: `svgStrokeBoundsExpansion` rejects non-scaling strokes and any non-none marker-start/mid/end value; `svgSubtreeHasSupportedPaintBounds` propagates this restriction through groups and referenced `<use>` instances. Added `TestSVGMarkerPaintBoundsFailClosedAcrossPositionsAndUse` to protect all three marker positions, inherited values, explicit `none`, group inheritance, and referenced marked geometry. This preserves the fail-closed behavior until resource-aware Marker extents are modeled. Evidence state: test authored; runtime execution and independent renderer comparison pending.


## L1635 — VP-017: Marker bounds implementation dependency audit

The renderer's Marker extents depend on flattened path placement vertices, tangent-derived orientation, markerUnits, host-space non-scaling-stroke handling, nested viewport/viewBox mapping, refX/refY translation, Marker child geometry, and viewport clipping/compositing. A viewport rectangle alone is not a valid bound when overflow can be visible; a stroke expansion omits Marker child paint. Resource-aware bounds must share placement/mapping logic with `renderMarkers`. No production bounds expansion is enabled by this audit. Evidence state: source trace and regression authoring complete; runtime execution and independent-renderer comparison pending.


## L1635 — VP-018: shared Marker bounds guard

`svgStyleHasMarkerPaint` now centralizes the computed-style Marker check used by ordinary stroke expansion and referenced `<use>` subtree classification. The consolidated regression covers start/mid/end on direct geometry, inherited child style, group inheritance, and `<use>` nodes. This removes duplicated policy checks without claiming resource-aware extents; Marker-bearing geometry remains conservatively excluded from embedded-SVG paint bounds. Evidence state: source changes and tests authored; runtime test execution pending.


## L1636 — VP-018: shared Marker placement geometry

`renderMarkers` now delegates vertex translation, orientation rotation, markerUnits scaling, and host transform composition to `markerPlacementMatrices`. The same helper exposes the exact placement and viewport-world matrices for future paint-bound measurement. Consolidated Marker tests cover non-uniform transforms, 90-degree orientation, non-scaling-stroke, and invalid numeric inputs. This is renderer refactoring and regression coverage only; Marker resource extents are still excluded from local bounds. Runtime execution pending.


## L1637 — VP-018: shared Marker viewport content mapping

`markerViewportContentMatrix` now routes Marker content through the common nested-SVG viewport/viewBox mapper and applies refX/refY after that mapping. The renderer passes computed Marker and root font sizes. Consolidated tests cover viewBox origin/scale plus reference translation, zero extents, and malformed viewBox input. Marker child paint extents and overflow clipping are still not part of the bounds estimator. Runtime validation pending.


## L1638 — VP-018: Marker child paint bounds mapping primitive

`markerPaintBoundsInHostSpace` maps a child paint AABB through the renderer's shared Marker content matrix and optionally intersects it with a finite host-space viewport clip. The caller selects clipping based on computed Marker overflow behavior; invalid inputs fail closed. Tests cover rotated mapping, overflow-visible versus clipped results, and invalid/empty inputs. This does not yet traverse Marker child styles/resources or implement clip-path extents, so host bounds remain conservative. Runtime validation pending.


## L1639 — VP-019: Marker viewport clip bounds in host space

`markerViewportBoundsInHostSpace` maps the viewport rectangle through the placement matrix only. It intentionally does not apply viewBox/refX/refY, which belong to content mapping. Tests cover rotated/non-uniform placement and invalid dimensions/transforms. This is a reusable clip-bound primitive, not full Marker resource bounds; subtree traversal, overflow/clip-path integration, and raster validation remain pending.


## L1640 — VP-020: composed Marker child and viewport paint bounds

`markerResourcePaintBoundsInHostSpace` now composes child paint bounds through the shared viewBox/ref-adjusted content matrix with the separately mapped placement-only viewport rectangle. Overflow-visible retains the full transformed child AABB; clipping overflow intersects it with the viewport AABB. The helper validates viewport dimensions/transforms even for visible overflow. Consolidated regressions in `marker_test.go` use deliberately distinct content and viewport matrices and cover clipping, visible overflow, and fail-closed invalid input. Evidence state: implementation and regression authoring complete; runtime execution and independent renderer comparison pending. This does not yet traverse Marker child subtrees or enable Marker-aware host bounds.

## L1641 — VP-021: Marker child-subtree geometry traversal

`markerContentGeometryBounds` measures the Marker child tree in Marker content coordinates. It resolves markerWidth/markerHeight, uses viewBox dimensions for child geometry when specified, invokes existing style-aware viewport geometry traversal with ordinary stroke bounds enabled, and applies child transforms before union. Empty viewport dimensions return empty bounds; negative dimensions fail. Evidence state: implementation and focused regression authoring complete; runtime execution pending. Resource effects (clipPath/mask/filter/opacity), host vertex placement and raster comparison remain open; not yet a complete Marker painted-bounds oracle.

## L1642 — VP-021: Marker nested use-instance bounds

Focused regressions exercise Marker child `<use>` geometry with target transform and instance x/y placement, plus a cyclic reference that safely contributes no geometry. The traversal delegates to the shared viewport-aware use-instance resolver and composes the instance once. Evidence state: code and test authoring complete; runtime execution pending. Nested paint resources, clipping, opacity and host placement remain outside this clause's completed scope.

## L1643 — VP-021: Marker content clip-rectangle bounds

Marker child bounds and CSS `clip:rect()` bounds now share the viewBox/ref-adjusted content mapping before host-space intersection; viewport clipping remains placement-only. Tests cover a nonzero mapped clip rectangle and an empty clip. Evidence state: implementation and regression authoring complete; runtime execution pending. SVG clipPath, mask, filter, opacity and actual host-vertex integration remain open.

## L1644 — VP-021: Marker user-space clipPath geometry bounds

Added `markerClipPathBoundsInContentSpace` for `clipPathUnits="userSpaceOnUse"`. It measures supported direct geometry children, composes their transforms and the clipPath transform, and enforces the SVG 1.1 direct-geometry rule for `<use>`. objectBoundingBox and indirect/unsupported forms fail closed. Evidence state: implementation and focused regression authoring complete; runtime execution pending. This produces a conservative AABB, not exact clipping, and is not yet wired to Marker descendant clip-path references.

## L1645 — VP-021: Marker child clip-path bounds integration

Direct Marker child `clip-path:url(#...)` references now intersect the child-local paint bounds with the supported userSpaceOnUse clipPath AABB before child-transform mapping. Unsupported/missing/cyclic resources fail closed. Evidence state: implementation and focused regression authoring complete; runtime execution pending. This AABB is conservative rather than pixel-exact, and nested descendant clip propagation remains open.

## L1646 — VP-021: Nested Marker clip-path safety gate

Added recursive nested clip-path detection across Marker child descendants and referenced `<use>` target trees. Unsupported nested clips and cyclic use references fail closed pending recursive clip composition. Evidence state: implementation and focused test authoring complete; runtime execution pending. This is a safety gate, not protocol support for nested clip rendering.

## L1647 — VP-022: Nested clipping within clipPath resources

Added a fail-closed guard for clip-path declarations on the clipPath resource itself and its child subtree. The existing userSpaceOnUse geometry AABB helper no longer silently ignores resource-level or child-level nested clipping. Recursive clip composition and objectBoundingBox mapping remain open. Evidence state: implementation and focused tests authored; runtime execution pending.

## L1648 — VP-023: Marker objectBoundingBox clipPath mapping

Implemented a constrained `objectBoundingBox` path for Marker child clips. The mapping uses target fill geometry bounds, normalized viewport dimensions, clipPath transform, and target-local bbox mapping. Unsupported node types or non-usable boxes are rejected. Evidence state: implementation and focused tests authored; runtime execution pending. Exact non-rectangular clipping and broader SVG 1.1 resource semantics remain open.

L1648 constraint: absolute-unit scalar lengths and polygon/polyline point-list grammars are rejected in the constrained objectBoundingBox implementation; no unit conversion is guessed.

L1648 follow-up evidence: a focused test now checks clipPath transform composition before object-box mapping; implementation comments state the bounded userSpaceOnUse/objectBoundingBox support.

L1648 follow-up evidence: polygon objectBoundingBox clip bounds are covered by a positive normalized-coordinate test; malformed point lists are explicitly rejected. The parser guard validates finite numeric pairs before geometry measurement.


## L1653 — VP-024: Marker userSpaceOnUse Filter output-region bounds

A direct Marker child Filter with `filterUnits="userSpaceOnUse"` now contributes a conservative output-region bound in Marker content coordinates. Explicit numeric coordinates are interpreted in that user space; percentages are resolved against the active Marker viewport; omitted values use the SVG Filter defaults in Marker user space (-10% offsets and 120% viewport extents). The region replaces (rather than intersects) source geometry bounds because Filter primitives can generate pixels outside their input. The referencing child's transform is applied once after region resolution. Regressions are colocated in `marker_test.go` and cover explicit coordinates with an affine-transformed child, viewport defaults, viewport-relative percentages, and zero-area regions for both coordinate systems. Evidence state: implementation and test authoring complete; runtime execution and independent renderer comparison pending. A local clone/test attempt could not start because this environment could not resolve `github.com`; no test pass is claimed. Filter href inheritance, combined Filter+Mask/clip-path, nested resource effects, and primitive-specific output extents remain unsupported and fail closed.


## L1654 — VP-025: affine projection of filter-kernel input support

Audited `filterPrimitiveRequiredInputBounds` for `feGaussianBlur` and `feMorphology`. Their local kernel radii are projected into device-space conservative bounds using the absolute affine linear coefficients, preserving anisotropic X/Y support under rotation, skew, and nonuniform scaling. A regression colocated in `filter_test.go` covers anisotropic Gaussian blur (three-sigma support) and fractional morphology radii (rounded upward) under a skewed, nonuniform affine transform. This slice adds coverage, not new renderer behavior; runtime execution and independent-renderer comparison remain pending.


## L1655 — VP-026: affine displacement-map input dependency bounds

Corrected `filterPrimitiveRequiredInputBounds` for `feDisplacementMap`. Its maximum primitive-user-space displacement (`abs(scale)/2`) is projected into device-space X/Y support with the absolute affine linear coefficients, then expanded by one device pixel for bilinear source sampling. `filterPrimitiveSecondaryInputBounds` intentionally remains the exact output rectangle: the displacement-map image is sampled at output pixels, not spatially filtered. Regressions in `filter_test.go` cover skew/nonuniform scale, quarter-turn rotation, reflection, and the secondary input's independent footprint. Runtime validation remains pending.


## L1656 — VP-027: multi-input filter dependency fan-in

Audited reverse dependency propagation for `feMerge`, `feBlend`, and `feDisplacementMap`. The implementation accumulates multiple consumer paths with rectangle union and clips produced inputs to their individual primitive subregions. Added `TestSVGFilterRequiredPrimitiveInputRegionsUnionsDisplacementMergeBlendFanIn` to `filter_test.go`: a shared source is consumed by both the displacement primary input and a MergeNode, while the displacement-map source is independently consumed by `in2` and downstream Blend. The regression checks affine expansion of only the primary displacement input and exact output-footprint propagation for the map source. No additional production change was needed for this audited combination. Runtime execution remains pending.


## L1657 — VP-028: Tile and ConvolveMatrix input-domain propagation

Reverse dependency propagation was audited for `feTile` and `feConvolveMatrix`. Tile and convolution `edgeMode=wrap` use the complete resolved producer region; `duplicate`, `mirror`, and `none` use transformed kernel support, subsequently intersected with the producer's resolved subregion. Added `TestSVGFilterRequiredPrimitiveInputRegionsTileAndConvolveEdgeModes` to the existing `filter_test.go` as a consolidated five-case regression. No production change was required. Runtime test execution remains pending.


## L1658 — VP-029: nested Filter lifecycle and reference reuse

Audited nested Filter execution through embedded SVG `feImage`, same-document cycles, shared reference-depth accounting, and temporary-surface cleanup. Existing coverage includes nested failure/retry, named-result and backdrop isolation, mixed reference-kind depth boundaries, and structural validation of over-depth references even for empty `feImage` regions. Added `TestSVGFilterSameReferenceCanBeReusedSequentially` to `filter_test.go`; it invokes one Filter resource repeatedly under a shared budget and checks rendered pixels, recursion-stack unwind, and temporary-pixel release after every invocation. No production change was justified. Runtime execution remains pending.


## L1659 — VP-030: Filter color-interpolation-filters and DropShadow

Audited inherited `color-interpolation-filters` resolution, definition-tree inheritance, premultiplied sRGB/linearRGB conversion, and the color-sensitive primitive implementations. Existing coverage includes inherited SVG ancestors, primitive overrides, conversion/alpha behavior, turbulence, Blend, Composite, Lighting, and nested Filter result isolation. Added `TestSVGFilterDropShadowColorInterpolation` to the existing `filter_test.go`; it verifies the default linearRGB result, a distinct sRGB overlap composite, and primitive-level override of the filter setting. No production change was justified. Runtime validation remains pending.


## L1660 — VP-031: Color Matrix and Component Transfer alpha boundaries

Audited `feColorMatrix` and `feComponentTransfer` input unassociation, channel clamping, transformed alpha, and premultiplied output across linearRGB/sRGB primitive boundaries. Existing tests cover arithmetic-composite zero-alpha RGB flowing through a linear color-matrix chain and multi-stage named-result conversion. Added `TestSVGFilterColorMatrixAndComponentTransferAlphaBoundaries` to the existing `filter_test.go`, covering over-alpha input, hidden RGB under zero alpha, color-matrix output-alpha premultiplication, and component-transfer alpha curves. No production change was justified. Runtime validation remains pending.


## L1661 — VP-032: Arithmetic composite extended components across color spaces

Existing coverage already exercises arithmetic per-channel clamping (including negative and above-one values), large finite coefficients, Porter-Duff alpha boundaries, and arithmetic named-result chains. Added `TestSVGCompositeArithmeticColorSpaceConversionPreservesExtendedComponents` in the existing `filter_test.go`. It verifies that a component greater than alpha and nonzero RGB at zero alpha are preserved by linearRGB conversion and round-tripping without changing alpha. No production change was justified; runtime validation remains pending.


## L1662 — VP-033: Arithmetic named-result reuse through Blend and Merge

Audited cross-primitive conversion boundaries for `feComposite`, `feBlend`, and `feMerge`. Added `TestSVGFilterArithmeticNamedResultFeedsBlendAndMergeAcrossColorSpaces` in the existing `filter_test.go`, exercising an arithmetic named result as a Blend input and then a Merge node. It asserts the omitted interpolation value matches `linearRGB` and that explicit `sRGB` differs. No production change was justified; runtime validation remains pending.


## L1663 — VP-034: affine Marker content clip and viewport intersection

Added `TestMarkerResourcePaintBoundsAffineContentClipAndViewportIntersection` to the existing `marker_test.go`. The regression applies a quarter-turn affine transform to Marker content bounds and a content-space clip rectangle, then compares overflow-visible bounds with the result after the independently mapped placement viewport is intersected. The expected rectangles distinguish content clipping from viewport clipping and ensure the viewport is applied after the content clip has been mapped.

- Scope: Marker resource geometry bounds; no new test file and no production behavior change.
- Status: **Authored / source-reviewed / runtime-unverified**. The test has not been executed in this environment; focused Go tests, full package tests, and independent renderer comparison remain outstanding.
- Plan status: Marker affine clip/viewport intersection regression authored; Marker resource bounds acceptance remains **in progress**, not complete.
- Next: execute the focused Marker tests when Go runtime access is available; then audit Mask and Filter resource bounds separately, including combinations with ClipPath, before expanding support or retaining explicit fail-closed behavior.


## L1664 — VP-035: independent Marker content and viewport transforms

Added `TestMarkerResourcePaintBoundsUseIndependentContentAndViewportTransforms` to the existing `marker_test.go`. The test deliberately uses different scale factors and translations for content mapping and placement mapping. It verifies that the content clip is mapped with the viewBox/ref-adjusted transform, while the optional viewport intersection is mapped with placement only. This closes a gap left by fixtures that used the same transform for both spaces.

- Scope: Marker resource bounds helper; no new test file and no production behavior change.
- Status: **Authored / source-reviewed / runtime-unverified**. Go execution and independent renderer comparison remain pending.

## L1665 — VP-036: Marker root-level resource effects audit

Code-path audit found that `renderMarkers` currently renders each Marker child directly into its isolated layer, then applies Marker opacity and viewport/legacy clip composition. Unlike ordinary graphics/container nodes, the Marker root itself does not pass through `renderNode`. Consequently, root-level `mask`, `filter`, and `clip-path` declarations are not yet proven to be applied to the Marker as a single composited resource; child-level effects do pass through the normal node path.

- Historical status at this checkpoint: **Confirmed implementation gap / not implemented**. This finding was superseded by L1666, which implemented a dedicated composited Marker content group, and by L1667–L1669, which added stylesheet/custom-property and CSS-wide cascade coverage.
- Current classification: **Implementation and regression source present; runtime-unverified**. Do not count this historical gap as currently open, but do not promote it to runtime-verified until the Go tests and independent renderer checks execute.
- The original risk remains relevant to regression review: a naive ordinary-container path can double-apply viewBox transforms/group opacity or resolve percentages against the host viewport. L1666 records the dedicated path and its coordinate-space separation.


## L1666 — VP-037: Marker root paint effects use one composited content group

Implemented a dedicated synthetic content group in `renderMarkers`. It retains the computed Marker root `clip-path`, `mask`, and `filter` declarations, inherits the Marker-computed style/custom-property context, and sends the complete child list through the normal `renderNode` effect pipeline exactly once. Marker opacity remains outside this group and is composited once by the existing Marker layer path; viewBox/ref placement and overflow clipping remain separate.

Added raster regression tests to the existing `marker_test.go`:
- `TestMarkerRootClipPathAppliesToCompositedContent`
- `TestMarkerRootMaskAppliesToCompositedContent`
- `TestMarkerRootFilterAppliesToCompositedContent`
- `TestMarkerRootEffectsComposeTogetherAndApplyOpacityOnce`

- Status: **Implemented / committed / runtime-unverified**. This commit has not yet been compiled or tested in this environment. Pixel expectations and interaction with CSS selectors, nested resource references, background capture, and marker overflow still require execution.
- Follow-up: add combined root ClipPath+Mask+Filter coverage and check marker opacity is applied exactly once; run focused and full Go tests when runtime access is available.


## L1667 — VP-038: Marker root effects honor stylesheet selectors and custom properties

Added `TestMarkerRootClipPathUsesMarkerStylesheetAndCustomProperties` to the consolidated Marker test file. The fixture declares the Marker root ClipPath through a class selector and resolves its URL through a CSS custom property, rather than using a presentation attribute. This guards the synthetic content-group bridge against accidentally losing the original Marker selector/cascade result or its computed custom-property fallback context.

- Status: **Authored / committed / runtime-unverified**. The test has not been executed.
- Follow-up: add equivalent stylesheet-origin coverage for root Mask and Filter, and exercise CSS-wide keywords / invalid custom-property substitution at the Marker root. Confirm root filter region percentages resolve in the Marker content viewport.


Additional VP-038 coverage: `TestMarkerRootMaskAndFilterUseStylesheetCascade` verifies that root-level Mask and Filter declarations selected by a Marker class selector are carried to the complete content group and applied together. The test is authored and committed but remains runtime-unverified.


## L1668 — VP-039: Marker root ClipPath CSS-wide keyword cascade

Added `TestMarkerRootClipPathCSSWideKeywords` with separate raster subtests for `inherit`, `initial`, `unset`, and `revert`. A parent `defs` rule supplies a ClipPath so the test distinguishes explicit inheritance from the non-inherited initial/unset behavior and author-origin rollback. It checks both an interior painted pixel and a pixel outside the inherited clip.

- Status: **Authored / committed / runtime-unverified**. The test has not been compiled or executed.
- Expected semantics: `inherit` reuses the parent ClipPath; `initial`, `unset`, and `revert` leave the Marker root unclipped in this renderer's modeled origins. Additional subtests now cover `revert-layer` and an invalid `var(--missing-clip)` substitution; both are expected to compute to no root ClipPath.
- Follow-up: cover `revert-layer`, invalid custom-property substitution, and the corresponding Mask/Filter CSS-wide values. Validate percentage Filter regions against Marker content viewport dimensions.


## L1669 — VP-040: Marker root Mask and Filter CSS-wide cascade

Added `TestMarkerRootMaskAndFilterCSSWideKeywords` to exercise `inherit`, `initial`, `unset`, `revert`, `revert-layer`, and invalid custom-property substitution for both non-inherited root effects. The inherited cases obtain the resource from the Marker parent; the remaining cases verify that no inherited effect leaks onto the Marker.

- Status: **Authored / committed / runtime-unverified**. The test has not been compiled or executed.
- Follow-up: include named-layer rollback with lower author declarations and presentation-attribute fallback, where applicable; verify effect composition ordering alongside root ClipPath.

## L1670 — VP-041: Marker content viewport for Filter userSpaceOnUse percentages

Updated `renderMarkers` to temporarily expose the Marker content viewport extents through the render-scoped viewport context while rendering the synthetic effect group. When a Marker has a viewBox, its viewBox width/height are used; otherwise the Marker viewport width/height are used. The previous viewport dimensions are restored immediately after the render call, including error returns.

Added `TestMarkerRootFilterUserSpacePercentagesUseMarkerViewBox`: a 50%-wide userSpaceOnUse Filter region must cover half of a 4-unit Marker viewBox, rather than half of the outer SVG viewport.

- Status: **Implementation and regression test committed; runtime-unverified**. No Go build or test execution was performed.
- Scope: this addresses the Marker root Filter region's active viewport percentage basis. It does not establish complete Filter Effects conformance or resolve percentage behavior for every nested resource and primitive.
- Follow-up: test Markers without viewBox, non-zero viewBox origins, transformed Marker content, nested `<svg>` inside Marker, and Filter primitive subregions; verify viewport state is restored after nested errors and references.


## L1671 — VP-042: Marker Filter percentage basis without viewBox

Added `TestMarkerRootFilterUserSpacePercentagesUseMarkerViewportWithoutViewBox`. The Marker viewport is 4×2 while the outer SVG viewport is 10×6; a 50%-wide `userSpaceOnUse` Filter region must therefore cover 2 Marker user units, not 5 outer-SVG units. The test checks an opaque grayscale pixel inside the region and transparency outside it.

- Status: **Authored / committed / runtime-unverified**. The test has not been compiled or executed.
- CI observation (non-blocking per current development priority): the Go workflow for the preceding commit failed before reaching tests because `cmd/svg2image/main.go` imports `github.com/jilieryuyi/svg2image`, which is not provided by the module declared in `go.mod`. This is an existing module/import-path configuration issue, not evidence of a failure in the new Marker tests; CI configuration is intentionally left untouched for now.
- Follow-up: validate non-zero viewBox origins, nested SVG viewport transitions, transformed Marker content, and Filter primitive subregions against the same viewport basis.


## L1672 — VP-043: Marker Filter primitive subregion percentages

Added `TestMarkerRootFilterPrimitivePercentagesUseMarkerViewport`. The root Filter region is fixed to the 4×2 Marker content viewport, while an `feColorMatrix` primitive subregion uses `primitiveUnits="userSpaceOnUse"` and a 50%-wide region. The test verifies that the primitive output is clipped to the first half of the Marker content viewport.

- Status: **Authored / committed / runtime-unverified**. The test has not been compiled or executed.
- Implementation review: `svgFilterPrimitiveRegion` resolves userSpaceOnUse percentages from the supplied `viewportWidth` and `viewportHeight`, so the Marker viewport context introduced for VP-041 is also consumed by primitive subregion resolution.
- Follow-up: exercise transformed content, nested `<svg>` viewport changes, non-zero viewBox origins, and error-path restoration; do not infer full Filter Effects conformance from these targeted cases.


## L1673 — VP-044: Marker Filter percentage coordinates with non-zero viewBox origin

Marker rendering now scopes all four viewport values (width, height, origin X, origin Y) through the existing render-budget `pushViewport` helper while its synthetic effect group is rendered. `svgFilterRegion` and `svgFilterPrimitiveRegion` resolve percentage x/y coordinates from the active userSpaceOnUse viewport origin plus the percentage of its extent; percentage width/height continue to use only the extent. The default userSpaceOnUse Filter region also starts from the active viewport origin.

Added `TestMarkerRootFilterPercentagesRespectNonZeroViewBoxOrigin`, with subtests for Filter region and primitive subregion. The Marker viewBox is `10 20 4 2`; both cases verify the left-half grayscale output and transparent pixels outside the half-width region.

- Status: **Authored / committed / runtime-unverified**. The test has not been compiled or executed locally.
- Scope: this addresses percentage-coordinate origin propagation for Marker root Filters; it does not claim complete SVG Filter Effects or nested viewport conformance.
- Follow-up: inspect viewport origin handling in nested `<svg>` and referenced SVG documents, then test transformed Marker content and viewport restoration on all error paths.


## L1674 — VP-045: Marker geometry viewport origin and effect-bound restoration

`markerContentGeometryBounds` now scopes the Marker content viewport with the parsed viewBox origin instead of forcing `(0, 0)`. This aligns geometry/transform-context evaluation with the rendering path and restores the caller's viewport state through the existing deferred `pushViewport` cleanup. The conservative userSpaceOnUse Mask and Filter bounds helpers now resolve percentage x/y and omitted default origins relative to the Marker viewBox origin; percentage width/height remain extent-based.

Added tests in `marker_test.go`:
- `TestMarkerUserSpaceEffectBoundsRespectViewBoxOrigin`: directly checks userSpaceOnUse Mask and Filter bounds against a `10 20 4 2` viewport.
- `TestMarkerContentGeometryBoundsRestoresViewportOrigin`: verifies geometry measurement restores a pre-existing viewport size and origin.

- Status: **Authored / committed / runtime-unverified**. Go compilation and tests have not been run in this environment.
- Scope: covers Marker geometry measurement and its conservative direct-child effect bounds; nested `<svg>` descendant viewport transitions and transformed Filter/Mask resource bounds remain separate audit items.


## L1675 — VP-046: nested SVG viewport scoping in Marker geometry bounds

Audited the Marker geometry-bounds traversal for nested `<svg>` descendants. The existing implementation:
- resolves nested viewport width/height against the containing Marker content viewport;
- maps descendant geometry through the nested SVG's viewBox and preserveAspectRatio transform;
- resolves descendant percentage geometry against the nested viewBox dimensions;
- intersects overflow clipping in the nested viewport's local coordinate space before the parent Marker mapping; and
- restores nested and Marker viewport contexts on normal and error returns using deferred viewport-scope cleanup.

Added two regressions to the existing `marker_test.go`:
- `TestMarkerNestedSVGViewportPercentagesAndOverflowBounds` checks percentage geometry in a non-zero-origin nested viewBox and verifies the nested overflow clip bounds the transformed result.
- `TestMarkerNestedSVGViewportErrorRestoresViewportContext` checks that malformed nested viewBox input returns an error without leaking the active Marker/nested viewport context.

- Scope: Marker descendant geometry bounds and nested SVG viewport state; no production behavior change and no new test file.
- Status: **Audit and regression source committed; runtime-unverified**. Go compilation, focused tests, full package tests, vet, race checks, and independent-renderer comparison remain outstanding.
- Next: execute the focused tests when Go runtime access is available; then continue with transformed Marker Filter/Mask resource bounds and host-vertex placement parity. Keep unsupported combinations fail-closed until their bounds are modeled.


## L1676 — VP-047: transformed Marker userSpaceOnUse Filter/Mask bounds

Audited direct Marker-child userSpaceOnUse effect-region bounds. The region coordinates are resolved in Marker content user space: percentage x/y add the active viewBox origin after using the viewBox width/height as their bases; percentage width/height use the corresponding extents. The resulting region must then be mapped through the child transform exactly once. The Mask helper performs this mapping internally; the Filter helper returns the local region and its caller maps it with the child transform.

Added two tests to the existing `marker_test.go`:
- `TestMarkerUserSpaceEffectBoundsFollowChildTransform`: checks both Mask and Filter region AABBs through a quarter-turn affine transform with non-uniform axis scale and translation.
- `TestMarkerUserSpaceEffectBoundsFollowTranslateAndNonUniformScale`: checks Mask bounds through translation and non-uniform scaling.

- Scope: direct child `maskUnits="userSpaceOnUse"` and `filterUnits="userSpaceOnUse"` region geometry; no production change and no new test file.
- Status: **Audit and regression source committed; runtime-unverified**. Go compilation, focused tests, full package tests, vet, race checks, and independent-renderer comparison remain outstanding.
- Next: audit host-vertex placement, including closed subpaths and subpath boundaries, and then revisit transformed resource-region combinations that currently fail closed.


## L1677 — VP-048: Marker host-space tangent and placement parity

Reviewed the affine tangent flow used by Marker auto orientation. The direction vectors are transformed with the linear portion of the host matrix, excluding translation; the transformed incoming/outgoing directions are then used for marker-start, marker-mid join bisectors, and marker-end. This is especially important under skew and non-uniform scaling, where transforming only the vertex or using the untransformed tangent changes the angle.

Added two tests to the existing `marker_test.go`:
- `TestMarkerAutoOrientationUsesTransformedHostTangents`: verifies transformed start, mid, and end directions under a skewed, non-uniform affine matrix with non-zero translation.
- `TestMarkerTransformedTangentsPreserveZeroLengthVertices`: verifies zero-length entries remain zero and translation does not introduce a tangent.

- Scope: host-space tangent transformation and auto orientation at the three Marker position roles; no production change and no new test file.
- Status: **Audit and regression source committed; runtime-unverified**. Focused tests, full Go tests, vet, race checks, and independent-renderer comparison remain outstanding.
- Next: compare rendered host-vertex placement across multiple subpaths and closed-path seams, then inspect remaining effect-resource combinations that currently fail closed.


## L1678 — VP-049: Marker child ClipPath/Mask/Filter composition

Audited the direct Marker-child paint-bounds path. The implementation can compose a supported direct Mask region with a direct ClipPath by intersecting their bounds after the relevant coordinate transforms. Filter output regions are different: they may expand beyond source geometry, so applying the source ClipPath/Mask intersection before Filter expansion would incorrectly discard or reintroduce pixels. The estimator currently fails closed for Filter + Mask and Filter + ClipPath rather than returning a potentially incorrect bound.

Added two tests to the existing `marker_test.go`:
- `TestMarkerContentGeometryBoundsComposesMaskAndClipPath`: verifies direct objectBoundingBox Mask ∩ userSpaceOnUse ClipPath bounds.
- `TestMarkerContentGeometryBoundsRejectsFilterCombinedWithMask`: verifies the unsupported Filter + Mask combination continues to return `ErrUnsupportedTransform`.

Existing coverage also includes `TestMarkerContentGeometryBoundsRejectsFilterCombinedWithClipPath`, raster-level child Filter/Mask/ClipPath composition, and root Marker effect composition.

- Scope: direct child effect-region bounds and conservative unsupported-combination behavior; no production change and no new test file.
- Status: **Audit and regression source committed; runtime-unverified**. Focused tests, full Go tests, vet, race checks, and independent-renderer comparison remain outstanding.
- Next: inspect Filter primitive graph and inherited Filter/Mask resource handling, then determine whether the bounds estimator can safely compose post-filter ClipPath/Mask regions.


## L1679 — VP-050: Marker Filter primitive-chain bounds

Audited the relationship between the Filter region and individual Filter primitive subregions in Marker child bounds. The final filtered output is conservatively bounded by the Filter region; a narrower intermediate primitive subregion must not replace that outer output bound. The Marker bounds path still rejects Filter href inheritance because it does not yet resolve inherited region attributes and the effective primitive graph.

Added two tests to the existing `marker_test.go`:
- `TestMarkerContentGeometryBoundsUsesFilterRegionAcrossPrimitiveChain`: covers a named-result GaussianBlur → Offset chain with narrower primitive subregion attributes and asserts the final conservative bound remains the Filter region.
- `TestMarkerContentGeometryBoundsRejectsCyclicFilterHrefInheritance`: covers a cycle spanning `href` and `xlink:href`, requiring fail-closed behavior.

- Scope: Filter output-region accounting and inherited-resource safety; no production change and no new test file.
- Status: **Audit and regression source committed; runtime-unverified**. Focused tests, full Go tests, vet, race checks, and independent-renderer comparison remain outstanding.
- Next: inspect valid Filter inheritance resolution and the primitive graph's effective inherited order before considering implementation changes.


## L1680 — VP-051: Marker Filter href inheritance

Implemented `resolveSVGFilterInheritance` as a shared effective-resource view and integrated it into `applySVGFilter`, `svgFilterRegion`, `markerObjectBoundingBoxFilterBounds`, and `markerUserSpaceFilterBounds`.

The resolver follows same-document fragment references through arbitrary supported depth, applies `href`-over-`xlink:href` presence precedence, rejects malformed/missing/non-Filter/cyclic/over-depth references, merges attributes from base to derived Filter with local values taking precedence, and inherits the first primitive-bearing child list in the chain without merging primitive lists. This matches SVG 1.1's stated rule that unspecified attributes are inherited and filter nodes are inherited only when the referencing Filter defines no filter nodes. <Cite ref="turn278543search25"/> <Cite ref="turn278543search1"/>

Added/updated tests in existing `filter_test.go` and `marker_test.go` for attribute precedence, primitive-list inheritance versus local selection, href precedence (including explicitly empty href), invalid targets, cycles, inherited userSpaceOnUse Marker regions, and end-to-end rendering of a base Filter's inherited `feFlood` primitive.

- Scope: shared resource resolution used by renderer, region calculation, and Marker bounds; no new test files.
- Status: **Implementation committed; runtime-unverified**. Focused Go tests, full test suite, vet, race checks, and independent-renderer comparisons remain outstanding.
- Next: run focused Filter and Marker tests, repair any failures, then expand conformance around inherited primitiveUnits and primitive subregions.


## L1681 — VP-052: inherited primitiveUnits and geometric primitive lengths

SVG 1.1 defines `primitiveUnits` as the coordinate system for lengths in filter primitives and their subregions; absent values behave as `userSpaceOnUse`. The effective Filter resource already merges this inherited attribute. Added tests proving that inherited `objectBoundingBox` is applied to a base Filter's primitive subregion, and that a local derived Filter value overrides the inherited value.

Corrected `feOffset`: execution previously passed raw `dx`/`dy` directly to device-space sampling, ignoring the effective Filter's primitive coordinate system. It now composes the target/filter matrix with the object-bounding-box mapping when required, transforms the offset vector into device space, and uses the same transformed matrix in reverse input-region analysis. This means inherited `primitiveUnits` affects both rendered output and the upstream pixels requested for evaluation.

Tests added to the existing `filter_test.go`:
- `TestSVGFilterHrefInheritanceAppliesPrimitiveUnitsToSubregion`
- `TestSVGFilterHrefInheritanceLocalPrimitiveUnitsOverrideBase`
- `TestSVGFilterHrefInheritanceTransformsOffsetWithObjectBoundingBoxUnits`

- Scope: inherited primitive subregions and feOffset geometry; no new test files.
- Status: **Source committed; runtime-unverified**.
- Remaining: audit geometric length parameters for Gaussian blur, morphology, drop shadow, displacement/convolve and lighting primitives, including affine transforms. Unsupported transforms must not silently produce device-space approximations.


## L1682 — VP-052: primitive-unit scaling for Gaussian blur and morphology

The Filter Effects definition of `primitiveUnits` covers primitive length values as well as primitive subregions. Implemented a shared conversion from the effective Filter's primitive coordinate system to device-axis lengths. `feGaussianBlur.stdDeviation` and `feMorphology.radius` now apply that transform during execution. The reverse input-region analysis applies the same conversion before calculating the upstream dependency footprint.

The current raster kernels are separable/axis-aligned. Exact axis-aligned and axis-swapped transforms are supported; isotropic Gaussian blur additionally supports uniform orthogonal rotation. General sheared kernels and rotated anisotropic kernels are not approximated: they return `ErrUnsupportedTransform` because the current raster operators cannot represent their oriented footprint. This is deliberately fail-closed and remains a conformance limitation to resolve with a general affine kernel implementation.

The previous feOffset reverse-dependency conversion was nested under the feConvolveMatrix-only branch and therefore unreachable for feOffset. It now has a dedicated branch, using the same effective primitive-unit matrix as feOffset execution.

Tests in the existing `filter_test.go`:
- `TestFilterPrimitiveDeviceRadiiCoordinateTransforms`
- `TestInheritedObjectBoundingBoxUnitsScaleBlurAndMorphology`

- Status: **Source committed; runtime-unverified**.
- Remaining: drop-shadow dx/dy/stdDeviation; displacement scale; convolve kernelUnitLength; lighting geometric parameters; reference-depth and rendered-output/input-bounds consistency.


### VP-052 follow-up — feDropShadow geometry

Applied the effective Filter's primitive-unit transform to `feDropShadow`'s `dx`/`dy` vector and `stdDeviation` radii during execution. The reverse dependency-region analysis now converts the same offset vector and blur radii before calculating the shadow footprint, keeping the source-pixel dependency bounds aligned with the rendered shadow. Added a drop-shadow case to `TestInheritedObjectBoundingBoxUnitsScaleBlurAndMorphology`.

The implementation intentionally rejects rotated anisotropic blur/shear cases that the current separable kernel cannot represent; uniform isotropic blur remains supported under orthogonal uniform transforms. Remaining primitive-unit work includes displacement/convolution and lighting geometry.


## L1683 — VP-053: feDisplacementMap primitiveUnits affine geometry

SVG 1.1 defines feDisplacementMap scale in the coordinate system established by the effective Filter primitiveUnits. The previous execution path applied the parsed scalar directly to device-space X and Y sampling, losing objectBoundingBox dimensions and affine axis coupling.

Updated displacement sampling to calculate the selected channel offsets in primitive user space, then map the complete displacement vector through the effective primitive-unit/target affine matrix. The execution path validates the matrix and projected displacement support against the existing viewport-relative resource bound. The clipped reverse-input analyzer applies the same matrix to primary-input dependency bounds; the secondary displacement-map input remains pointwise at the requested output rectangle.

Added tests to the existing filter_test.go:
- TestDisplacementMapPrimitiveUnitsTransform — non-uniform X/Y scaling.
- TestDisplacementMapPrimitiveUnitsTransformSupportsAxisCoupling — combined affine contributions from both channel offsets.

- Status: **Implementation and regression source committed; runtime-unverified**.
- Progress: **3/5 tasks complete (60%)** — execution transform, projected resource bounds, and clipped primary-input dependency mapping implemented; inherited/local override integration and runtime/reference acceptance remain.
- Remaining: end-to-end href inheritance and local primitiveUnits override fixtures; transformed non-square target rendering; extreme finite matrix and resource-budget behavior; focused Filter tests, go test ./..., go vet ./..., and independent-renderer comparison.
- No new test file created; related cases remain grouped in filter_test.go.


### VP-053 follow-up — inherited and overridden primitiveUnits fixtures

Added end-to-end Render regressions in the existing filter_test.go for an href-derived Filter inheriting objectBoundingBox primitiveUnits on a non-square target, and for a derived Filter locally overriding the base value with userSpaceOnUse. The flood map fixture explicitly covers an expanded primitive region to avoid making the map's default subregion a confounding variable.

- Status: **Regression source committed; runtime-unverified**.
- Progress: **4/5 tasks complete (80%)**; the remaining task is executed Go validation plus independent-renderer pixel/clipping comparison.


## L1684 — VP-054: feConvolveMatrix reverse dependency primitiveUnits parity

Forward feConvolveMatrix execution already transforms kernelUnitLength through the effective primitiveUnits/target matrix. The clipped reverse-input analyzer previously passed the raw target transform directly to filterPrimitiveRequiredInputBounds, so objectBoundingBox filters could request an undersized source tile even though the forward sampler used a scaled kernel.

Updated the reverse dependency path to obtain convolvePrimitiveUnitMatrix(target, filter, transform, ids, budget) and use that exact affine matrix when projecting the kernel footprint. Added TestSVGFilterConvolveRequiredInputRegionsUseObjectBoundingBoxPrimitiveUnits in the existing filter_test.go, covering a non-square 10×6 target and independent X/Y expansion. Added TestSVGFilterConvolveRequiredInputRegionsRespectHrefPrimitiveUnits to cover inherited objectBoundingBox and a derived userSpaceOnUse override in the dependency planner.

- Status: **Code and regression source committed; runtime-unverified**.
- Progress: **4/4 implementation and regression-source tasks complete**; focused/full Go execution and independent-renderer comparison remain.
- No new test file; convolution dependency tests remain grouped in filter_test.go.


## L1685 — VP-055: Lighting geometry primitiveUnits mapping

The feDiffuseLighting and feSpecularLighting execution paths parsed light coordinates and kernelUnitLength but passed the raw filter transform to the lighting renderer. Unlike other filter primitives, they did not compose the target bounding-box mapping when Filter primitiveUnits was objectBoundingBox. Consequently point/spot light x/y, pointsAtX/pointsAtY, and kernelUnitLength sampling could disagree with the effective primitive coordinate system.

Both lighting paths now obtain convolvePrimitiveUnitMatrix(target, filter, filterMatrix, ids, budget) and pass the effective affine transform into the lighting renderer. The 2D transform maps light XY coordinates and the kernel sampling axes; z coordinates and surfaceScale remain in the lighting model's independent depth axis, consistent with the SVG light-source coordinate definition that one Z unit equals one X/Y unit in the initial coordinate system.

Added TestSVGFilterLightingUsesPrimitiveUnitsForLightGeometry in the existing filter_test.go. It compares diffuse/specular point and spot lighting under a non-square objectBoundingBox target against equivalent userSpaceOnUse light coordinates and kernelUnitLength values. Added TestSVGFilterLightingDistantDirectionUsesPrimitiveUnitsAffineTransform for distant-light vector mapping through a non-uniform affine matrix.

- Status: **Implementation and regression source committed; runtime-unverified**.
- Progress: **4/4 implementation and regression-source tasks complete**; executed validation and independent-renderer comparison remain.
- No new test file.


## L1686 — VP-056: Lighting reverse input dependency parity

The clipped reverse dependency planner previously had no dedicated feDiffuseLighting/feSpecularLighting branch. These primitives therefore used the raw filter transform in filterPrimitiveRequiredInputBounds, even though forward execution had been corrected to use convolvePrimitiveUnitMatrix. A cropped SourceGraphic tile could consequently omit samples used by the Lighting Sobel normal estimator when primitiveUnits was objectBoundingBox.

The required-input analyzer now parses Lighting kernelUnitLength and expands the requested device-space output rectangle by the transformed one-unit Sobel support along each kernel axis, plus one device pixel for bilinear sampling. The reverse planner supplies the same effective target/primitiveUnits affine transform as forward Lighting rendering. The bound is conservative for all edge-specific Sobel kernels and affine rotations/shears.

Added TestSVGFilterLightingRequiredInputRegionsUsePrimitiveUnits for diffuse and specular Lighting on a non-square target, and TestSVGFilterLightingRequiredInputRegionsRespectHrefPrimitiveUnits for inherited objectBoundingBox plus a local userSpaceOnUse override. Both remain grouped in filter_test.go.

- Status: **Implementation and regression source committed; runtime-unverified**.
- Progress: **4/4 implementation and regression-source tasks complete**; Go execution and independent-renderer comparison remain outstanding.
- No new test file.


## L1445 — rounded-rectangle pathLength under shear (2026-12-19)

Extended `TestRoundedRectPathLengthTransformedDashCalibration` in `rounded_rect_test.go` with a nested affine shear fixture. The test derives the host-space rounded-outline perimeter by applying the same shear matrix to the reference path points, then compares the rendered `pathLength="4"` dash pattern against an explicit host- or local-distance dash oracle in both ordinary and `non-scaling-stroke` modes. This keeps the regression in the existing rounded-rectangle module test file.

**Status: authored / runtime-unverified.** No production change was justified by this audit. Run gofmt, focused/full Go tests, and an independent renderer comparison before acceptance. Next: continue the transformed pathLength audit with nested viewport/viewBox transforms and percentage dash components; keep SVG 1.1 and SVG 2-specific behavior separately classified.


## L1446 — rounded-rectangle pathLength with percentage dash components (2026-12-19)

Added `TestRoundedRectPathLengthPercentageDashComponents` to the existing `rounded_rect_test.go`. It checks that a percentage-only dash list is unchanged by `pathLength`, and that a mixed list keeps its viewport-relative percentage component unchanged while calibrating its absolute-length component. The fixture uses a 20×20 viewport (normalized diagonal 20 user units) and compares rendered pixels against explicit numeric dash oracles derived from the rounded-outline perimeter.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — percentage-only invariant, mixed percentage/absolute oracle, and documentation are committed; focused/full Go execution and independent-renderer comparison remain.
- No new test file; related rounded-rectangle pathLength cases remain in `rounded_rect_test.go`.
- Next: audit percentage `stroke-dashoffset` with `pathLength`, including mixed `calc()` length-percentage expressions and viewport changes.


## L1447 — stroke-dashoffset length-percentage decomposition (2026-12-19)

Added `TestStrokeDashOffsetPathLengthComponents` to the existing `stroke_test.go`. The focused helper-level regression verifies percentage-only offsets, absolute lengths, and mixed `calc()` expressions (addition and subtraction) are decomposed into the full used value and the viewport-relative contribution that must remain unscaled by `pathLength`. The fixture uses a normalized viewport diagonal of 20 user units.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — percentage/absolute decomposition cases, mixed calc arithmetic, and ledger/roadmap tracking; executed focused/full Go validation and rendered end-to-end comparison remain.
- No new test file; dash parsing and offset regressions remain grouped in `stroke_test.go`.
- Next: add end-to-end Render comparisons for percentage-only and mixed `calc()` dash offsets on rounded geometry, including nested viewport/viewBox inheritance.


## L1448 — rendered stroke-dashoffset with pathLength (2026-12-19)

Added `TestRoundedRectPathLengthDashOffsetRendering` to the existing `rounded_rect_test.go`. The end-to-end Render regression compares a rounded rectangle using `pathLength="4"` against explicit numeric dash oracles. It covers a percentage-only `stroke-dashoffset="10%"` and mixed `calc(10% + 2px)`, verifying that the percentage contribution remains viewport-relative while only the absolute contribution is calibrated. The expected dash scale is independently derived from the flattened rounded-outline perimeter.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — percentage-offset raster oracle, mixed calc raster oracle, and ledger/roadmap tracking; focused/full Go execution and independent-renderer comparison remain.
- No new test file; rendered rounded-rectangle pathLength cases remain in `rounded_rect_test.go`.
- Next: extend to nested SVG viewBox transforms and inherited dash-offset declarations, then run runtime validation.


## L1449 — nested viewBox inherited pathLength dash offset (2026-12-19)

Added `TestRoundedRectNestedViewBoxInheritedPathLengthDashOffset` to the existing `rounded_rect_test.go`. The fixture places a rounded rectangle inside a nested SVG with a distinct viewBox and non-uniform viewport mapping. It compares inherited dash-array/dash-offset declarations under `pathLength="4"` against explicit numeric calibrated oracles, then verifies a child-level dash-offset declaration overrides the inherited value while retaining pathLength calibration. The oracle derives its scale from the rounded-outline perimeter in the nested user coordinate system.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — nested-viewBox inherited offset oracle, child override oracle, and ledger/roadmap tracking; focused/full Go execution and independent-renderer comparison remain.
- No new test file; nested rounded-rectangle pathLength cases remain in `rounded_rect_test.go`.
- Next: audit percentage-valued inherited offsets across nested viewport boundaries and the `non-scaling-stroke` variant; then run runtime validation.


## L1450 — nested viewport percentage dash-offset pathLength (2026-12-19)

Added `TestRoundedRectNestedViewBoxPercentageDashOffsetPathLength` to the existing `rounded_rect_test.go`. The test inherits `stroke-dashoffset="10%"` from a group into a rounded rectangle inside a nested 20×20 viewBox, where the normalized diagonal resolves the offset to 2 user units. It compares `pathLength="4"` rendering with an explicit numeric oracle for both ordinary stroke and `non-scaling-stroke`; the latter derives its pathLength scale from the transformed host-space rounded outline. The percentage-derived offset remains unchanged while absolute dash-array entries are calibrated.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — nested viewport percentage basis, ordinary/non-scaling stroke oracles, and ledger/roadmap tracking; focused/full Go execution and independent-renderer comparison remain.
- No new test file; nested rounded-rectangle dash-offset cases remain in `rounded_rect_test.go`.
- Next: verify percentage inheritance across a second nested viewport with a different normalized diagonal and add a child-level percentage override; then run runtime validation.


## L1451 — two nested viewBoxes and child percentage dash-offset override (2026-12-19)

Added `TestRoundedRectTwoNestedViewBoxesPercentageDashOffsetOverride` to the existing `rounded_rect_test.go`. The fixture nests a 10×30 user-space viewport inside a 40×40 viewBox and a 60×60 root viewport. A child rectangle overrides its inherited absolute dash-offset with `10%`; the numeric oracle resolves that percentage against the deepest viewport's normalized diagonal, not either ancestor. The Render comparison covers ordinary stroke and `non-scaling-stroke`, deriving separate pathLength scales from local and transformed host-space rounded outlines respectively.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — two-level nested viewport percentage basis, child override, and ordinary/non-scaling stroke oracles plus documentation; focused/full Go execution and independent-renderer comparison remain.
- No new test file; all rounded-rectangle pathLength dash-offset regressions remain grouped in `rounded_rect_test.go`.
- Next: verify percentage declarations inherited across the nested SVG boundary preserve percentage semantics (rather than a parent-resolved numeric value), audit/fix cascade representation if needed, then run runtime validation.


## L1452 — inherited percentage dash-offset across nested SVG viewports (2026-12-19)

Source audit found that `styleFor` converted a percentage dash-offset to a numeric value before a nested `<svg>` established its descendant viewport. Inheritance then copied the parent-resolved number, losing the percentage semantics. Added `svgStyle.dashOffsetRaw` and `svgReResolveInheritedDashOffset`: percentage-bearing values are retained through inheritance and re-resolved after each nested SVG updates its normalized viewport diagonal; the pathLength absolute/unscaled split is refreshed at the same time. Added `TestRoundedRectInheritedPercentageDashOffsetAcrossNestedViewBoxes` to the existing `rounded_rect_test.go`, comparing a percentage inherited across two nested viewBoxes with a numeric deepest-viewport oracle for ordinary and `non-scaling-stroke` rendering.

- **Status: production fix and regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — cascade raw-value preservation, nested viewport re-resolution, and ordinary/non-scaling Render regression plus documentation; focused/full Go execution and independent-renderer comparison remain.
- Scope note: this change addresses `stroke-dashoffset`; inherited percentage `stroke-dasharray` needs a separate audit because its list components are stored independently.
- Next: audit percentage-bearing dasharray inheritance across nested SVG viewports, then run focused/full Go validation and independent-renderer comparison.


## L1453 — inherited percentage stroke-dasharray across nested SVG viewports (2026-12-19)

Source audit found that computed style retained resolved dash-array numbers and pathLength metadata, but not the original percentage-bearing list. A list inherited through nested `<svg>` viewports could therefore keep values resolved against an ancestor diagonal. Added `svgStyle.dashArrayRaw` and `svgReResolveInheritedDashArray`; each nested SVG now reparses the retained list after establishing its descendant user-space viewport, refreshing per-entry pathLength metadata and preserving odd-list duplication. Added `TestRoundedRectInheritedPercentageDashArrayAcrossNestedViewBoxes` to `rounded_rect_test.go`; an inherited odd list (`10% 5% 2%`) is compared with its explicit numeric deepest-viewport equivalent for ordinary and `non-scaling-stroke` rendering, including a `pathLength` attribute to verify percentage entries remain uncalibrated.

- **Status: production fix and regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — raw-list retention, nested viewport re-resolution, and odd-list Render oracle plus documentation; focused/full Go execution and independent-renderer comparison remain.
- No new test file; related rounded-rectangle viewport/pathLength regressions remain grouped in `rounded_rect_test.go`.
- Next: audit mixed `calc()` percentage/absolute dash-list entries and their pathLength metadata after nested viewport re-resolution; then run runtime validation.


## L1454 — mixed calc() dasharray inheritance and pathLength across nested viewports (2026-12-19)

Added `TestRoundedRectInheritedMixedCalcDashArrayAcrossNestedViewBoxes` to `rounded_rect_test.go`. The inherited odd-length list combines `calc(10% + 2px)`, a percentage-only component, and `calc(5% + 2px)`; the test resolves percentages against the deepest 10×30 viewBox, calibrates only the absolute 2px contributions using the rounded outline's independently measured pathLength scale, duplicates the odd list, and compares pixels against the explicit numeric oracle. Both ordinary stroke and `non-scaling-stroke` use their corresponding local/host-space outline geometry. This is a regression-source addition; the existing parser's decomposition behavior was source-reviewed, not changed in this entry.

- **Status: regression source committed; runtime-unverified.**
- **Progress: 3/4 tasks complete (75%)** — mixed calc list, odd-list expansion, and absolute-only pathLength calibration have explicit nested-viewport render oracles; focused/full Go execution and independent-renderer comparison remain.
- No new test file; related rounded-rectangle dash/pathLength tests remain grouped in `rounded_rect_test.go`.
- Next: review percentage terms inside nested math functions (for example `min()`, `max()`, and `clamp()`) in dash-list components, including the absolute-only decomposition; then execute runtime validation when repository access permits.


## L1455 — min()/max()/clamp() length-percentage dash decomposition (2026-12-19)

Source audit found `svgStrokeLengthPathLengthParts` isolated the absolute-only contribution only for `calc()`, even though the shared CSS math parser also accepts `min()`, `max()`, and `clamp()`. Such dash components therefore treated the complete computed value as percentage-derived and failed to calibrate an absolute branch/contribution under `pathLength`. Updated the helper to evaluate every supported CSS math length-percentage expression at a zero percentage basis, matching the existing calc decomposition strategy. Extended `TestStrokeDashOffsetPathLengthComponents` in the existing `stroke_test.go` with min/max/clamp cases.

- **Status: production fix and focused helper regression committed; runtime-unverified.**
- The fixtures deliberately exercise distinct active branches: `min(10%, 2px)`, `max(20%, 2px)`, and `clamp(1px, 20%, 3px)` at a normalized viewport diagonal of 20.
- This entry covers decomposition semantics; nested viewport end-to-end dasharray rendering and Go/reference-renderer validation remain outstanding.
- Next: add nested SVG inherited dasharray render comparisons for min/max/clamp and nested math expressions, then run focused tests and inspect negative/zero edge cases.


### L1455 — inherited CSS math dasharray across nested viewports

Added nested-SVG Render equivalence cases for inherited `min()`, `max()`, `clamp()`, and nested `calc()` dash components under `pathLength`. The regression declares the raw dasharray outside the nested viewport and compares against explicit numeric values resolved at the nested viewport's normalized diagonal. Percentage-derived portions remain uncalibrated while absolute portions receive pathLength calibration.

- **Status: regression source added; runtime and independent-renderer validation pending.**
- Tests are grouped in the existing `rounded_rect_test.go`; no additional test file was created.


## L1456 — piecewise CSS math dasharray pathLength decomposition

The L1455 implementation exposed a branch-selection flaw: evaluating min()/max()/clamp() with a zero percentage basis can choose a different branch than the one active at the actual viewport. Replaced that inference with a local percentage-basis sensitivity calculation around the used viewport diagonal, which captures the active branch for piecewise-linear CSS length-percentage expressions away from transition points. Expanded helper and nested Render regressions to cover percentage and absolute branches, clamp bounds, and nested calc(min/max()).

- **Status: production change and regression source committed; runtime-unverified.**
- Exact function transition points and independent-renderer parity remain open validation items.


## L1457 — exact CSS math branch decomposition

The L1456 finite-difference approach could average two branches when the viewport basis sat exactly at a min()/max()/clamp() transition. The parser already preserves the selected branch's absolute and percentage coefficients; this change extracts the percentage contribution directly from that selected value, eliminating numerical sampling ambiguity. Added exact-transition helper and nested viewport Render regressions.

- **Status: production change and regression source committed; runtime-unverified.**
- Independent-renderer parity remains an open validation item.


## L1458 — shared CSS math parse result

Both used-length resolution and pathLength percentage decomposition now consume one validated typed CSS math parse result. This guarantees shared comment handling, syntax validation, and selected min()/max()/clamp() branch. Added consistency tests in the existing stroke_test.go.

- **Status: source and regression tests committed; runtime-unverified.**


## L1458 — shared CSS math parse result (2026-12-19)

Both used-length resolution and pathLength percentage decomposition now consume one validated typed CSS math parse result. This guarantees shared comment handling, syntax validation, and selected min()/max()/clamp() branch. Added consistency tests in the existing stroke_test.go.

- **Status: source and regression tests committed; runtime-unverified.**


## L1459 — inherited dasharray CSS math branch refresh (2026-12-19)

Added focused coverage proving that re-resolving a percentage-bearing inherited dasharray at a nested viewport recalculates both the used value and the selected percentage contribution when min()/max()/clamp() change active branches. Cases cover min() absolute-to-percentage tie, max() percentage branch, and clamp() upper-bound-to-percentage transition. Tests remain grouped in stroke_test.go.

- **Status: regression source committed; runtime-unverified.**


## Critical re-audit — pathLength and stroke-dash calibration (2026-12-19)

**Disposition: SUPERSEDED by the audit correction below; do not use this historical finding as current status.** Existing helpers split dash lengths into absolute and percentage-derived components, and style state retains flags/unscaled values. However, those fields have no consumer in the actual stroke rendering path, and no pathLength attribute calibration factor is computed. Prior L1456–L1459 entries are groundwork for this clause only and must not be treated as a completed SVG 1.1 conformance item.

Outstanding normative behavior: element pathLength must calibrate distance-along-path computations, including stroke dasharray and dashoffset. Implement geometric length and scale application in the same coordinate model as path measurement; preserve percentage-derived viewport contributions; validate transforms, subpaths, curves/arcs, and vector-effect interactions. Add end-to-end Render tests and independent renderer comparison.


### Audit correction: pathLength dash calibration is implemented (2026-12-19)

A full-source audit corrected the previous engine.go-only false negative. The implementation is in path.go: svgComputedPathLength() resolves the non-inherited property, svgPathLengthScale() measures flattened path geometry, and svgStrokeStyleWithPathLength() applies the ratio to eligible dasharray/dashoffset components. For vector-effect: non-scaling-stroke it transforms measurement geometry into host coordinates first. renderPathElement() also performs a tighter bounded measurement pass. Existing rounded-rectangle Render oracles cover mixed percentage/absolute components and transformed geometry. Added an actual <path> Render oracle in stroke_test.go for ordinary versus non-scaling transformed calibration.

- **Status: implementation and regression coverage present; Go runtime tests and independent renderer comparison remain unverified.**


### L1685 — SVG 1.1 pathLength must be strictly positive (2026-12-19)

The path-length resolver previously accepted zero, although SVG 1.1 requires a positive pathLength value. Zero reached the calibration helper, whose infinite scale could turn finite dash values into infinite intervals. The resolver now rejects zero as well as negative and non-finite values, leaving the stroke's uncalibrated dash pattern intact. Added a Render-level pixel-equivalence matrix in the existing stroke_test.go for zero, negative, NaN, and Infinity against the no-pathLength baseline.

- **Status: production fix and regression source committed; Go runtime and independent-renderer validation pending.**


## L1686 — Defensive pathLength scale validation (2026-12-19)

The computed-style resolver rejects non-positive pathLength values, and the lower-level svgPathLengthScale helper now independently rejects zero, negative, non-finite, and positive-but-unrepresentable author lengths. This prevents helper callers from producing infinite dash intervals. A focused helper regression was added to the existing stroke_test.go.

Evidence state: **Authored — unverified**. Source and regression are committed, but local Go execution and independent renderer comparison remain pending. Related pathLength/dash behavior is not Accepted until the multi-subpath, closed-path, transformed/non-scaling, mixed percentage/absolute, and CSS invalid-value matrix is reviewed and executed.


## L1687 — pathLength multi-subpath and closed-path accounting (2026-12-19)

Added helper-level cases for summed open subpaths, implicit closure, explicit closure without double counting, and mixed open/closed subpaths. These cases exercise the geometric-length aggregator used by pathLength dash calibration. They do not establish curve/arc measurement accuracy or end-to-end renderer conformance.

Evidence state: **Authored — unverified**. Regression source is committed in stroke_test.go; Go execution and independent renderer comparison remain pending.


## L1688 — pathLength curve and arc measurement tolerance (2026-12-19)

Added analytic-length regression cases for quadratic and cubic Bézier curves and a quarter-circle elliptical arc. The test compares coarse and fine flattening tolerances and bounds fine-measurement error. This is helper-level geometric evidence, not complete rendering conformance.

Evidence state: **Authored — unverified**. Source is committed in stroke_test.go; Go execution and independent renderer comparison remain pending.


## L1689 — Render-level pathLength dash calibration for curves and arcs (2026-12-19)

Added pixel-equivalence checks through Render for cubic Bézier and elliptical-arc strokes using proportionally equivalent pathLength/dasharray pairs. Evidence covers integration of geometry measurement with dash rendering, not full external-renderer conformance.

Evidence state: **Authored — unverified**. Source is committed in svg2image_test.go; Go execution and independent renderer comparison remain pending.


## L1690 — Transformed pathLength calibration (2026-12-19)

Extended Render pixel-equivalence coverage to a translated/non-uniformly scaled cubic curve and a transformed elliptical arc with vector-effect="non-scaling-stroke". The cases check consistency of equivalent author-distance/dasharray ratios through the transformed rendering path.

Evidence state: **Authored — unverified**. Source is committed in svg2image_test.go; Go execution and independent renderer comparison remain pending.


## L1691 — Concrete pathLength dash interval positions (2026-12-19)

Added a Render test asserting actual dash and gap sample positions for a 30-unit path with pathLength=10 and stroke-dasharray="2 2". This checks the expected author-distance scaling and phase against concrete coordinates rather than only comparing two proportionally equivalent parameter sets.

Evidence state: **Authored — unverified**. Source is committed in svg2image_test.go; Go execution and independent renderer comparison remain pending.


## L1692 — Path measurement tolerance and dashoffset calibration (2026-12-19)

The high-precision path-length measurement pass now obtains its tolerance from `svgGeometrySamplingTolerance`, so the helper is part of the active rendering path. Added paired Render tests for positive and negative dashoffset values to verify that offset scaling remains consistent with pathLength and dasharray scaling.

Evidence state: **Authored — unverified**. Source committed in path.go and svg2image_test.go; Go execution and independent renderer comparison remain pending. Measurement-budget fallback behavior is not yet independently verified.


## L1693 — Odd dasharray repetition with pathLength (2026-12-19)

Render-level coverage now compares an odd-length dash sequence with its explicitly repeated even-length sequence while `pathLength` calibration and `stroke-dashoffset` are active. Exact pixel equality verifies that repetition is preserved through the integrated rendering pipeline.

Evidence state: **Authored — unverified**. Parser-level repetition/limit tests already exist in `stroke_test.go`; this entry adds integrated rendering evidence, not a new protocol implementation claim.


## L1694 — Mixed percentage/absolute dash calibration (2026-12-19)

Added an integration test for mixed percentage and absolute dash array/offset values expressed with CSS `calc()`. It compares calibrated rendering with the equivalent explicitly resolved absolute values, verifying that viewport-relative percentage portions are not multiplied by the pathLength scale.

Evidence state: **Authored — unverified**. This validates renderer behavior for the supported CSS length-percentage extension; it is not counted as a separate SVG 1.1 core feature.


## L1695 — Best-effort pathLength measurement fallback (2026-12-19)

The renderer now isolates the high-precision path-length parse from its ordinary display geometry. If the measurement parse fails, including due to the bounded path point budget, it falls back to the successfully parsed render geometry instead of failing the render. Tests in `stroke_test.go` cover both the precise path and the fallback branch.

Evidence state: **Authored — unverified**. This is an implementation robustness checkpoint supporting pathLength measurement, not a standalone SVG syntax clause. The failure branch is tested through an injected parser error; no full-scale budget stress test is claimed.


## L1696 — Nested SVG clip:rect() and overflow intersection (2026-12-19)

Added Render-level regression cases for the interaction between nested SVG `clip: rect()`, `overflow: visible/hidden`, and `preserveAspectRatio: none/meet/slice`. The intended invariant is that the CSS clip is resolved in the nested SVG's mapped user coordinate system and, when overflow is hidden, intersects the physical viewport clip. Visible overflow must not be clipped to the viewport unless the CSS clip itself excludes the region.

Evidence state: **Authored — unverified**. Regression source is committed in `engine_viewport_test.go`; Go execution and independent renderer comparison remain pending.


## L1697 — Nested SVG overflow value computation and viewport clipping (2026-12-19)

Corrected the L1696 clip rectangle fixture to ensure the outside-viewport sample remains within the CSS clip for none, meet, and slice mappings.

Added regression cases for nested SVG overflow values: visible, hidden, auto, scroll, clip, default, invalid computed value, and inherit from visible/hidden ancestors. The test distinguishes the nested viewport boundary from the root output canvas and checks both outside and inside samples.

Evidence state: **Authored — unverified**. Source committed in the existing engine_viewport_test.go; runtime execution and renderer comparison remain pending.


## L1698 — Fractional nested SVG viewport edges and translation (2026-12-19)

Added regression cases for fractional viewport origin/extent and fractional translation. The tests target partial edge coverage on both sides and transparency outside the clipped region, exercising the 4×4 supersampled viewport compositor.

Evidence state: **Authored — unverified**. The exact expected edge alpha values require Go test execution; renderer comparison remains pending.



## L1699 — Nested SVG viewport clipping under affine transforms (2026-12-19)

Added compositor regression cases for non-uniform scale and quarter-turn rotation. The scale case targets fractional coverage at a transformed boundary; the rotation case checks the transformed viewport's interior and exterior.

Evidence state: **Authored — unverified**. Exact pixel expectations require Go test execution; independent renderer comparison remains pending.


## L1700 — Root SVG overflow and output raster boundary (2026-12-19)

Added Render-level cases for omitted/default, visible, hidden, auto, scroll, and CSS root overflow declarations. Oversized geometry verifies that the requested raster dimensions remain the absolute device-space boundary.

Evidence state: **Authored — unverified**. This is evidence for output-surface clipping only; it is not evidence for overflow outside an embedding host viewport, which is not separately represented by the current Render API.


## L1701 — Oblique affine nested SVG viewport clipping (2026-12-19)

Added `TestNestedSVGViewportClippingUnderObliqueAffineTransforms` in the existing `engine_viewport_test.go`. It covers a 30-degree rotation and a two-axis skew, asserting an opaque transformed interior, transparent exterior samples, and fractional edge coverage on non-axis-aligned boundaries.

Evidence state: **Authored — unverified**. This extends the compositor's affine geometry matrix; it does not by itself establish full SVG transform conformance.


## L1702 — SVG 1.1 ledger reconciliation: Marker root paint effects (2026-12-19)

Reconciled the historical L1665 gap against current `marker.go` and the follow-up entries L1666–L1669. The current `renderMarkers` path constructs a synthetic composited content group carrying the Marker root's computed ClipPath, Mask, and Filter, renders the full child list through the ordinary node effect pipeline once, keeps Marker opacity at the outer compositing boundary, and retains separate content/placement viewport transforms. The existing `marker_test.go` includes root ClipPath, Mask, Filter, combined-effect/opacity, stylesheet/custom-property, CSS-wide keyword, and Marker viewport percentage cases.

- **Audit correction:** L1665 is historical and superseded; it is not an active implementation gap.
- **Evidence classification:** source and regression cases present; Go runtime execution and independent renderer parity remain unverified. The existence of test functions is not proof that their assertions pass.
- **Remaining validation:** execute focused Marker tests, full package tests, and compare root effects/opacity/percentage behavior with an independent SVG renderer. Keep any unsupported Marker *paint-bounds estimator* combinations tracked separately; renderer paint support does not imply bounds-estimator support.


## L1703 — SVG 1.1 ledger reconciliation: ClipPath resource-level clipping (2026-12-19)

Reconciled the stale resource-level gap in CLIP-DB-044 (L1286) against the later implementation and tests. Current `engine.go` first renders the ClipPath child silhouettes into an aggregate mask, then, when the ClipPath resource itself has a computed `clip-path`, renders the same resource children through a synthetic group carrying that resource-level clip. The resulting mask is used for the final intersection. The existing `clip_test.go` includes resource-level intersection, multi-child union, CSS style declaration, transform ordering, cycle handling, objectBoundingBox behavior under rotation/skew, mixed child/resource cycles, reference-depth boundaries, budget restoration, and invalid-IRI behavior (L1287–L1297).

- **Audit correction:** the resource-level unsupported-gap wording in CLIP-DB-044 is superseded by CLIP-DB-045–052; it is not an active renderer implementation gap.
- **Current classification:** implementation and regression source present; runtime-unverified. Test names and source inspection do not establish passing pixel assertions.
- **Remaining validation:** execute the consolidated ClipPath tests and compare fractional edge coverage and error/recovery behavior with an independent SVG renderer. Keep any geometry-bounds estimator limitations separate from raster ClipPath support.
- No production code change and no new test file.


## L1704 — SVG 1.1 legacy clip property coverage reconciliation (2026-12-19)

Reconciled the apparently active legacy `clip` property gaps recorded at the earlier viewport checkpoints (L943–L944) against the later parser and renderer integrations. Current source contains `parseSVG11ClipValue` / `svg11ClipBounds`, computed non-inherited cascade handling in `resolveSVGClipCascade`, and per-context composition paths. Later ledger entries record rendering coverage for nested `svg` (`clip:rect()` and independent `clip:auto`, L946–L947), Marker (L948), Pattern tiles (L949), Image viewports (L950), and Symbol instances (L951). The current `engine.go` routes the computed clip through nested SVG viewport compositing; dedicated paths cover Marker, Pattern, and Image, while Symbol is promoted through the nested-SVG instance compositor.

- **Audit correction:** statements in L943 that the legacy clip property remained unimplemented at render time, and in L944 that its parser was absent, are historical checkpoint descriptions superseded by L945–L951. They are not current active gaps for the five contexts listed above.
- **Current classification:** source implementation and regression cases present for nested svg, Marker, Pattern, Image, and Symbol; all remain runtime-unverified because Go tests have not been executed in this workflow.
- **ForeignObject correction:** the statement that positive-sized `foreignObject` remains wholly unsupported is stale. L984–L990 and the current `renderNode` branch connect positive-size traversal to bounded XHTML tree construction, inline/block layout, staged background/text painting, transformed viewport clipping, nested SVG delegation, shared resource references, and transactional commit/rollback. L1494 / CLIP-DB-060–061 adds its legacy viewport clip path. Existing Render regressions cover basic XHTML pixels, explicit-font-provider failure, clipPath, mask, opacity, `<use>`, nested SVG viewBox mapping, local/outer gradients, cycles, and rollback.
- **Actual scope boundary:** this is a restricted, fail-closed foreign-content renderer, not browser-equivalent HTML/CSS. The source accepts only XHTML namespace nodes plus nested SVG, filters styles through `foreignAllowedStyleProperties`, supports a bounded block/inline model and limited lengths/whitespace, and requires an explicitly registered font provider for text painting. Active/embedding elements, unsupported namespaces/elements/styles, percentage/intrinsic nested-SVG viewport sizing, and full CSS cascade/layout/shaping remain unsupported or partial. The zero-sized non-rendering rule is separate from positive-size rendering.
- **Current classification:** positive-size foreignObject is **partially implemented in source / runtime-unverified**, not wholly unsupported and not fully conformant. Do not claim full six-context viewport/legacy-clip coverage; the foreignObject path exists but its bounded HTML/CSS semantics and parser/rendering parity remain open.
- No production change and no new test file.


## L1705 — foreignObject positive-size renderer status reconciliation (2026-12-19)

Corrected the over-broad remaining-gap statement in L1704 by tracing the current `renderNode` foreignObject branch and the later L984–L990 implementation entries. Positive-size foreignObject is no longer wholly rejected: it resolves SVG viewport geometry, builds a bounded XHTML layout tree, computes supported inherited text metrics, lays out a restricted block/inline subset, paints supported box backgrounds and text into a budget-owned staging surface, applies transformed viewport/overflow clips, and commits the completed surface with group opacity once. Nested SVG items are delegated through ordinary `renderNode` using shared document references/resources and temporary-surface budget; the staging transaction preserves the destination on failure. L1494 / CLIP-DB-060–061 also wires legacy `clip:rect()` into the foreignObject viewport clip.

Existing Render regressions in `engine_viewport_test.go` cover basic XHTML painting, missing-font-provider fail-closed behavior, ClipPath, Mask, opacity, `<use>`, nested SVG delegation/viewBox mapping, local/outer gradients, cyclic references, namespace filtering, and rollback/resource cleanup. The earlier L952–L968 entries correctly describe their historical incremental checkpoints, but their statements that positive-size rendering remains disabled are superseded by L984–L990.

**Do not overstate support:** this is not a browser HTML engine. `buildForeignLayoutTree` accepts a restricted XHTML namespace/tag subset and nested SVG; inline styles are filtered through `foreignAllowedStyleProperties`; layout, units, whitespace, text shaping/fallback, CSS cascade, and nested SVG sizing remain limited. Unsupported elements/namespaces/styles and unsupported font configurations fail closed. No claim of full HTML/CSS or SVG 1.1 foreignObject conformance is made.

- **Current classification:** positive-size foreignObject renderer — **partial / source-implemented / runtime-unverified**.
- **No production change and no new test file.** Existing module tests remain grouped in `engine_viewport_test.go`.
- **Next:** audit the allowlisted XHTML element/style semantics against SVG 1.1 foreign-content requirements, then prioritize a narrow, normative behavior gap with an end-to-end Render regression. Preserve explicit rejection for unsupported HTML/CSS rather than silently dropping content.


## L1706 — foreignObject text-align in bounded XHTML layout (2026-12-19)

The foreign XHTML style allowlist already accepted `text-align`, but the layout pass did not use it when positioning completed text lines. This silently produced left-aligned lines for `center` and `right`. Implemented the supported `left`, `center`, and `right` values in the existing line-flush stage using the bounded line advance and containing block content width. Negative offsets are clamped to zero so overlong lines do not shift outside the content origin. Unsupported values such as `justify`, `start`, and `end` now fail explicitly rather than being accepted with no effect. Added grouped layout regressions to the existing `engine_viewport_test.go` for default/left/center/right positioning and unsupported-value rejection.

**Scope note:** line advance is still the foreignObject layout engine's provisional character-width estimate; this change does not claim browser-equivalent glyph shaping or justification. Tests are authored but runtime-unverified; no Go execution or independent browser comparison is claimed. No new test file.


## L1377 — Clip presentation-hint rollback follow-up

The legacy XML `clip` attribute is now included in the shared cascade candidate resolution as a lowest-priority presentation hint. Regression cases cover stylesheet `revert-layer` and `var()` fallback to `revert-layer` exposing that hint. Evidence: **Authored — unverified**. Local execution and independent renderer comparison remain required.


## L1378 — inherited fill/stroke presentation-hint rollback

The existing shared paint cascade resolver already appends valid XML `fill` and `stroke` attributes as lowest-priority candidates. Added grouped Render regressions for stylesheet `revert-layer` and computed `var()` fallback to `revert-layer`, comparing each output with the presentation-hint baseline. Evidence: **test source authored — runtime unverified**. No production code change was necessary for this checkpoint.


## L1379 — stroke subproperty rollback evidence

The shared stroke cascade resolver filters declarations using each property's grammar and adds the valid XML presentation attribute as a lowest-priority candidate. Added grouped raster regressions for six stroke subproperties, covering direct stylesheet `revert-layer` and `var()` fallback. Evidence: **test source authored — runtime unverified**. No browser-equivalence claim is made.


## L1380 — color/currentColor inheritance evidence

The color cascade resolver retains the XML `color` attribute as a lowest-priority presentation-hint candidate. `styleFor` maps `currentColor` on the color property to the inherited computed color, and paint resolution receives that computed value for fill/stroke. Added a grouped Render regression covering layer rollback, var() fallback, and currentColor inheritance/consumption. Evidence: **test source authored — runtime unverified**; no browser parity claim.


## L1381 — currentColor resource-context rollback evidence

Added Render regressions for Marker child content, Pattern tile content, and Gradient stop colors consuming `currentColor` from the resource definition tree. Both author-layer `revert-layer` and `var()` fallback expose the root XML color presentation hint and must preserve baseline pixels. Existing tests continue to cover definition-ancestor inheritance and Gradient href stop binding. Evidence: **test source authored — runtime unverified**. No independent browser parity claim.


## L1382 — use shadow-tree currentColor inheritance evidence

The use renderer seeds each referenced instance with the computed use-host style, and nested use instances seed their own context from the enclosing instance style. Added a Render regression with two instances of one referenced group using different host colors and a nested use instance. Pixel output must equal directly authored geometry, evidencing per-instance inheritance rather than cross-instance color reuse. Evidence: **test source authored — runtime unverified**; no browser parity claim.


## L1383 — currentColor-backed use context paint evidence

Existing coverage includes solid context paints, sibling instance isolation, nested-use frame retention, and Gradient/Pattern paint-server preservation. Added exact Render pixel assertions for two sibling use instances whose computed fill and stroke both derive from distinct host `currentColor` values; referenced descendants consume `context-fill` and `context-stroke`. Evidence: **test source authored — runtime unverified**; no browser parity claim.


## L1384 — custom-property use context paint evidence

Added exact Render pixel assertions for two sibling use instances whose host fill/stroke are resolved from distinct custom properties. One instance uses direct values; the other exercises nested `var()` fallback. Referenced geometry consumes context-fill and context-stroke, verifying computed paints remain isolated per instance. Evidence: **test source authored — runtime unverified**; no browser parity claim.


## L1385 — invalid computed use-host paint values

Added a Render regression for a referenced use subtree whose context-fill and context-stroke derive from host declarations using a successfully substituted but invalid paint token. Expected behavior is inherited parent paint; the `var()` fallback must not be used. Evidence: **test source authored — runtime unverified**. No browser parity claim.


## L1386 — Pattern/Gradient cache audit evidence

Pattern contextual cache keys retain definition identity, exact geometry, transform, viewport, scale and Background-scope identity/generation; the fast path checks the corresponding per-Pattern render context. Existing tests cover definition-ID separation and target-context input isolation. Gradient sampling uses resolved immutable definitions rather than an equivalent shared raster tile cache. No cache defect was established and no production change was justified. Evidence: code/test-source review only; runtime unverified.


## L1707 — foreignObject display semantics

The XHTML style allowlist already accepted `display`, but layout classification was previously determined only by the element tag. This made `display:none` ineffective and allowed hidden content to consume flow space. The builder now prunes `display:none` nodes before constructing their descendants, while `display:block` and `display:inline` override the tag default. Unsupported values fail explicitly. The grouped Render regression verifies no hidden pixels/flow contribution and checks the following visible sibling at the origin.

- **Classification:** source implementation and regression source present; runtime-unverified.
- **Validation:** Go tests, gofmt, vet, and independent browser parity remain pending.
- **No new test file.**


## L1708 — foreignObject line-height value semantics

The bounded XHTML parser now treats unitless numbers as multipliers, percentages as values computed against element font size, and lengths as absolute computed values. Unitless multipliers remain multipliers through descendant font-size changes; percentages and lengths inherit their computed absolute value. `normal` uses a documented 1.2em approximation. Regression coverage is grouped in `engine_viewport_test.go`.

- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Classification:** implementation and regression source authored; runtime-unverified.
- **Validation:** Go tests, gofmt, vet, and independent browser parity pending.
- **No new test file.**


## L1709 — foreignObject white-space: pre-line

The bounded XHTML layout now accepts `white-space: pre-line`, collapsing horizontal whitespace while retaining explicit LF segment breaks and empty lines. The value is accepted in inline and inherited style paths; descendants can override inherited behavior. Grouped regression tests cover collapse, repeated/trailing breaks, inheritance, and a descendant `pre` override.

- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Classification:** implementation and regression source committed; runtime-unverified.
- **No new test file.**


## L1710 — foreignObject segment-break normalization

ForeignObject text processing now normalizes CRLF, CR, and form-feed to a single segment-break representation before applying white-space modes. Normal mode collapses the breaks; pre, pre-wrap, and pre-line preserve them. Grouped regression coverage is in `engine_viewport_test.go`.

- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Classification:** implementation and regression source committed; runtime-unverified.
- **No new test file.**

 
## L1711 — foreignObject collapsed whitespace style ownership

Collapsed whitespace now carries the computed style of its originating text node across inline boundaries. The following inline run no longer determines the separator's font metrics. A grouped regression covers a 20px preceding inline, its separator, and a 10px following inline.

- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Classification:** implementation and regression source committed; runtime-unverified.
- **No new test file.**

- Wrap-boundary follow-up: trimming uses the originating separator run's font metrics, with a regression for a 20px separator before a 10px following glyph.


## L1712 — XHTML line-break elements in foreignObject (2026-12-19)

- Implemented XHTML `<br>` as a forced line-break node in the bounded foreignObject layout tree.
- Breaks are processed in source order through nested inline wrappers; leading, consecutive, and trailing breaks preserve empty line boxes.
- The break element's computed line-height contributes to the line it terminates.
- `display:none` suppresses the break with the hidden subtree; non-empty `br` nodes and non-inline display modes fail explicitly.
- Added grouped coverage to the existing `engine_viewport_test.go`; no new test file was created.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and regression changes committed directly to `main`; Go tests, vet, and browser/reference-renderer validation have not been run.
- **Next:** audit inline formatting around nested wrappers and mixed white-space modes, then move to the next SVG 1.1 static-clause gap. Keep foreignObject's bounded XHTML subset clearly distinguished from full browser HTML/CSS conformance.


### L1712 regression expansion — leading/consecutive breaks and own metrics

- Added grouped cases for leading and consecutive `<br>` elements, verifying each forced break produces its own empty line box.
- Added a case where `<br>` has its own `font-size` and unitless `line-height`, verifying its computed metrics affect the line it terminates.
- Tests remain in `engine_viewport_test.go`; no additional test file.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.


## L1713 — foreignObject white-space keyword normalization

CSS keyword values are ASCII case-insensitive and surrounding whitespace is insignificant. The foreignObject computed-style path now trims and ASCII-lowercases supported white-space values both for XHTML inline declarations and inherited SVG host values, and stores the normalized computed value for layout dispatch.

- Added grouped coverage in engine_viewport_test.go for normal, nowrap, pre, pre-wrap, and pre-line using mixed-case and padded authored values.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Classification:** source and tests committed to main; runtime-unverified.
- **Next:** audit white-space mode transitions and line-breaking opportunities; do not claim full CSS Text conformance for the bounded foreignObject formatter.


## L1714 — foreignObject white-space CSS-wide keywords

- The XHTML computed-style path now recognizes `inherit`, `unset`, and `initial` for the inherited `white-space` property.
- `inherit` and `unset` retain the parent computed mode; `initial` resets to `normal`.
- CSS-wide keyword matching trims surrounding whitespace and ignores ASCII case. The SVG-host inherited-property walk also trims before recognizing CSS-wide keywords.
- Added grouped regression cases in `engine_viewport_test.go` for padded/mixed-case `inherit`, `unset`, and `initial`, including all five supported white-space values across L1713/L1714 coverage.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and tests committed directly to `main`; runtime-unverified.
- **Next:** inspect how the host inheritance chain resolves `inherit` at intermediate ancestors, then audit actual line-breaking behavior and mixed-mode transitions.


### L1714 follow-up — SVG host inheritance chain

- Added grouped tests for `inherit`, `unset`, and `initial` across root SVG, intermediate group, and foreignObject host nodes.
- Verifies that an intermediate `initial` resets the inherited value and that descendant `inherit`/`unset` use the accumulated computed value.
- Tests remain in `engine_viewport_test.go`; no new test file.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.


## L1715 — foreignObject nowrap soft-wrapping behavior

- Added a grouped behavioral comparison proving `normal` and `nowrap` both collapse horizontal whitespace to one space while differing in soft wrapping.
- At a constrained width, `normal` wraps at the collapsed whitespace opportunity; `nowrap` keeps the text on one line.
- Regression remains in `engine_viewport_test.go`; no new test file.
- **Progress:** behavior implementation 100% (existing formatter path); regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** test committed to `main`; runtime-unverified.


## L1716 — foreignObject pre-wrap soft wrap opportunities

- Corrected bounded `pre-wrap` layout so it no longer splits an unbreakable word at arbitrary character boundaries merely to fit the containing width.
- A preserved space or tab creates the soft-wrap opportunity; when following content exceeds the width, the line is flushed after that preserved whitespace, retaining the trailing whitespace as required by this bounded model.
- Added grouped regressions in `engine_viewport_test.go`: an unbreakable word remains on one overflowing line, while `ab cd` wraps after and preserves the separator space.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and regression committed directly to `main`; runtime-unverified.
- **Next:** verify whitespace opportunities across adjacent inline nodes and mixed `pre-wrap`/`normal` modes; check tabs and multiple preserved spaces at constrained widths.


## L1717 — preserve pre-wrap whitespace across inline mode boundaries

- Fixed a cross-inline regression where a following `normal` run could cause the line breaker to trim a trailing space emitted by a preceding `pre-wrap` run.
- Trailing-space trimming now checks the owning final text run's computed `white-space` mode rather than assuming the current character's mode owns that separator.
- Added a focused grouped test with adjacent `pre-wrap` and `normal` inline spans at a constrained width; it asserts the preserved separator, line width, following text, and run ownership.
- **Progress:** implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and test committed to `main`; runtime-unverified.
- **Next:** verify whitespace opportunities split across adjacent inline elements, including nested inheritance, multiple spaces, and tabs; then audit mixed `pre-wrap`/`normal` line ownership in the opposite direction.


## L1718 — pre-wrap break opportunities across inline nodes

- Added adjacent-inline regression coverage proving that a preserved separator emitted by its own inline span still forms the wrapping opportunity for following content.
- Covers both a regular space and a tab; checks the retained separator, resulting two-line content, and tab-expanded line width.
- Tests remain grouped in `engine_viewport_test.go`.
- **Progress:** implementation path 100% for these cases; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** regression committed to `main`; runtime-unverified.
- **Next:** audit multiple consecutive preserved spaces and mode changes in the opposite direction (`normal` to `pre-wrap`), including whitespace at the start/end of inline boundaries.


## L1719 — consecutive preserved whitespace in pre-wrap

- Added grouped regressions for consecutive spaces and consecutive tabs under constrained `pre-wrap` layout.
- The cases assert that whitespace is preserved on both sides of the soft wrap and that the deterministic advance widths remain 16px for the space case and 40px for the tab case.
- **Progress:** existing implementation path 100% for covered cases; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** test-only checkpoint committed to `main`; runtime-unverified.

## L1720 — normal to pre-wrap inline transition

- Added a regression for a collapsed trailing separator produced by a `normal` inline span followed by text in a `pre-wrap` span.
- Confirms that the collapsed separator remains the line-break boundary when the following pre-wrap text exceeds the containing width.
- **Progress:** existing implementation path 100% for this case; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** test-only checkpoint committed to `main`; runtime-unverified.
- **Next:** inspect font-size changes at whitespace boundaries, then test line-height aggregation and width accounting independently; do not infer full CSS Text conformance from this focused subset.


## L1721 — pre-wrap whitespace across font-size boundaries

- Added a focused adjacent-inline regression with a preserved separator authored at 16px and following text authored at 24px.
- Asserts two-line content, per-line deterministic advances (16px and 12px), and run font-size ownership on each line.
- This validates the current approximate layout advance model only; it does not establish glyph-accurate font shaping or general CSS Text conformance.
- **Progress:** existing implementation path 100% for the focused case; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** test committed to `main`; runtime-unverified.
- **Next:** audit the width model against actual selected-font glyph advances and kerning, then determine which SVG/CSS requirements are implementable without breaking deterministic fallback behavior.


## L1722 — selected-font glyph advances in foreignObject layout

- Replaced the unconditional half-em width estimate for ordinary text and collapsed/preserved spaces with a bounded lookup through the same render-scoped font-family fallback chain used by text painting.
- Layout now uses the selected glyph's explicit-size advance; when no glyph is supplied by the configured fallback sequence, it contributes zero advance, consistent with the painter's missing-glyph omission behavior. The half-em estimate remains only when no explicit font provider/family is configured.
- Tab handling remains a separate deterministic approximation (2em in the current model); this checkpoint does not claim CSS `tab-size` conformance or full shaping/kerning integration.
- Added a grouped regression with deliberately non-half-em advances for `a`, space, and `b`, checking that layout wraps at the measured width.
- **Progress:** implementation 100% for the scoped glyph-advance path; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and regression committed to `main`; runtime-unverified.
- **Next:** inspect kerning across adjacent glyphs and fallback-face transitions; then reconcile line-break candidate widths with shaped run advances without introducing unbounded repeated font lookups.


## L1723 — same-face kerning in foreignObject line width

- Follow-up boundary hardening: collapsed whitespace and explicit line breaks reset the previous-glyph pair; spaces and tabs cannot carry kerning context into the next visible character. Added a regression with deliberately large `A ` and ` V` kerning values to prove no cross-space adjustment is applied.

- Added layout-time pair kerning for adjacent characters in the same text node when the configured fallback chain resolves both characters to the same font face.
- Kerning is included in the candidate width used for soft-wrap decisions and in the accumulated line width. Tab breaks the pair sequence; the first glyph on an empty line receives no preceding-pair adjustment.
- Added a custom-font regression where `A` and `V` each advance 10px and the face supplies -4px kerning; the pair must fit a 16px line.
- Scope is same-text-node, same-face pair kerning. Cross-inline shaping, ligatures, script shaping, and cluster-level positioning remain open.
- **Progress:** implementation 100% for scoped pair path; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and test committed directly to `main`; runtime-unverified.
- **Next:** verify fallback-face transitions break kerning pairs and then examine kerning continuity across adjacent inline text runs without crossing style boundaries.


## L1724 — fallback-face kerning boundary and advance validation

- Added validation that a kerning-adjusted current line advance remains finite and non-negative before appending the glyph, matching the invariant used by sized text-run measurement.
- Added a fallback-chain regression: `A` resolves from the primary face and `V` from the fallback face; even when both test faces advertise a deliberately large negative `AV` pair adjustment, layout must not apply cross-face kerning.
- **Progress:** implementation 100% for the scoped invariant; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** source and regression committed to `main`; runtime-unverified.
- **Next:** audit text-node and inline-run boundaries, then consider reducing repeated font resolution/glyph lookup in per-character layout.


## L1762 — CSS declaration curly-brace component values (2026-12-19)

- Extended declaration component-value tracking to balanced curly-brace blocks, in addition to parentheses and square brackets.
- Colons and semicolons inside a custom-property curly block no longer terminate the outer declaration or become its property/value separator.
- The trailing `!important` scanner uses the same block matching rules, so priority-like text nested inside a block is not treated as declaration priority.
- Mismatched curly delimiters invalidate the current declaration while preserving recovery at the next top-level semicolon.
- Added three grouped regressions to `gradient_test.go`; no new test file.
- **Progress:** source audit 100%; implementation 100%; regression authoring 100%; runtime execution 0%; independent-renderer comparison 0%; acceptance 0%.
- **Status:** committed directly to `main`; runtime-unverified. CI remains non-blocking as requested.
- **Next:** audit escaped delimiters and EOF handling across declaration/component-value tokenization; run focused and full Go validation when a local Go runtime is available.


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


## L1809 — CSS cascade-layer order-list atomicity

The SVG stylesheet layer-order parser validates all comma-separated names before registration, then relies on the enclosing style-element transaction to roll back rules and layer maps if a later registration exceeds the global layer cap. Added a regression where the first list member reaches the last available layer slot and the second member exceeds the cap; a subsequent stylesheet must receive the unconsumed order. The L1807/L1808 count fixtures were also changed to span multiple style elements, isolating the global layer-count cap from the per-style parsing budget.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1810 — CSS layer-order list syntax atomicity

Layer-order list parsing validates all names before creating any layer path. A malformed later member therefore invalidates the entire statement rather than publishing a valid prefix. Added a regression that follows the invalid list with a valid layer block and checks that the recovered layer receives order zero.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1811 — CSS cascade-layer escaped-dot identity

CSS layer names are sequences of identifiers separated by unescaped nesting dots. An escaped dot belongs to its identifier and must not alias a nested path. Equivalent dotted and nested declarations share the same canonical layer identity, while the same child name beneath different parents is distinct. The existing length-prefixed segment encoding supports this distinction; a regression test now records the contract.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1812 — CSS layer escaped-token boundaries

A CSS escape is part of its identifier token, including hexadecimal escapes and their optional whitespace terminator. Escaped commas do not split a comma-separated layer-name list. The full raw token spelling is charged to the stylesheet budget, and incomplete trailing escapes are rejected. Added focused regression coverage for these rules.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1813 — CSS cascade-layer registry budget

The global layer limit counts distinct registered layer nodes, including intermediate parent nodes created by dotted nested names. Repeated declarations of an existing path reuse its identity and do not increase the count. If a stylesheet exceeds the global limit, that stylesheet's rules and all layer registrations introduced by it are rolled back.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1814 — document-wide CSS cascade-layer identity

Layer names share a document-wide registry across style elements. Repeated named paths retain identity and first-registration order; nested paths are parent-sensitive; anonymous layer blocks are independently identified and do not merge across stylesheet boundaries.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1815 — CSS cascade-layer tree flattening

The flattened order groups each parent's nested layers before the parent's own implicit declaration layer. Child order follows first registration within that parent, including children first encountered in later stylesheets; later top-level siblings follow the complete parent group.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.

 
## L1816 — important declaration ordering

Important declarations reverse author cascade-layer order: an earlier nested named layer outranks its parent implicit layer, later named layers, and unlayered author declarations. Within one identical layer, ordinary specificity and source-order tie-breaking continue to apply, including across style elements.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1817 — revert-layer identity across stylesheets

A named layer has document-wide identity. A winning revert-layer declaration therefore rolls back matching declarations contributed by every stylesheet that references that same layer identity.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1818 — custom-property computed-value boundaries

When layer rollback exhausts local declarations, the inherited custom property's already-computed value must retain its defining element's substitution scope. An invalid winning var() value becomes invalid at computed-value time; it must not expose a lower-priority layer declaration.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.


## L1819 — important layer rollback and presentation hints

Successive important revert-layer declarations remove their respective named-layer candidates. After named layers are exhausted, an unlayered important author declaration remains ahead of the lower-priority SVG presentation attribute hint.

**Evidence status:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified.

 
## L1839 — Marker viewport clipping after descendant filter expansion

Added a grouped render regression in `marker_test.go`. A Marker descendant applies `feOffset` so its filtered output extends beyond the Marker viewport; the test requires the in-viewport portion to remain painted and the expanded portion outside the viewport to remain transparent. This closes a composition boundary not isolated by the earlier descendant-filter and viewBox-clipping tests.

**Progress:** source-path audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** audit Marker resource overflow and viewport clipping under transformed hosts and nested `<use>` instances; then return to the remaining unaudited SVG 1.1 feature families. Keep SVG 1.1 requirements distinct from SVG 2/CSS extensions.


## L1840 — Marker placement through transformed Use hosts

Added a grouped render regression in `marker_test.go`. It compares the raster produced by a path referenced through a transformed `<use>` with the raster produced by explicitly expanding the same path under an equivalent transformed group. The path carries an auto-oriented Marker, so the comparison covers both the Marker anchor and its transformed tangent/placement rather than only ordinary geometry.

**Progress:** source-path audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1841 — cover a Marker-bearing path referenced through nested `<use>` instances, comparing the nested shadow-tree result with an equivalent explicitly expanded tree. Then continue the remaining SVG 1.1 feature-family audit.


## L1841 — Marker placement through nested Use shadow trees

Added a grouped raster-equivalence regression in `marker_test.go`. The referenced group contains a nested `<use>` that instantiates a Marker-bearing path; the outer `<use>` adds translation and rotation. The rendered nested shadow-tree instance is compared pixel-for-pixel with the equivalent explicitly expanded nested groups, covering Marker anchor and auto-orientation propagation across both Use levels.

**Progress:** source-path audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1842 — isolate Marker viewport clipping through nested Use instances, including pixels that cross the viewport edge after the nested transforms. Then continue the remaining SVG 1.1 feature-family audit.


## L1842 — Marker viewport clipping through nested Use transforms

Added a regression in `marker_test.go` for an oversized Marker child rendered through two nested Use levels. The inner and outer Use instances translate the Marker-bearing path; the test compares the nested shadow-tree raster against equivalent explicit group expansion, checks a pixel inside the transformed Marker viewport, and checks pixels beyond each viewport edge for transparency.

**Progress:** source-path audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1843 — test Marker viewport clipping when the outer Use transform includes non-uniform scaling, and compare against explicit expansion while checking transformed viewport boundaries. Then continue the remaining SVG 1.1 feature-family audit.


## L1843 — non-uniform scaling of nested Use Marker viewports

Added a regression in `marker_test.go` for a Marker-bearing path referenced through nested `<use>` elements where the outer Use applies translation plus non-uniform scaling and the inner Use applies a further translation. The Marker child deliberately overflows its viewBox viewport. The test compares the complete raster against equivalent explicit nested groups, then checks an interior painted pixel and transparent pixels beyond the transformed left, right, top, and bottom boundaries.

**Progress:** source-path audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1844 — exercise Marker viewport clipping when non-uniform scaling is combined with rotation across nested Use levels; then broaden the audit beyond Marker/Use interactions to the next SVG 1.1 clause family.


## L1844 — rotated non-uniform nested Use Marker viewport

Added a regression combining nested `<use>` references, an inner translation, and an outer `translate + rotate(25) + non-uniform scale(1.5, 1.25)`. The Marker child overflows its declared viewBox viewport. The test compares every output pixel with an equivalent explicitly expanded group tree, verifies that the instance paints, and checks a distant outside pixel remains transparent.

**Progress:** source-path audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1845 — inspect the remaining SVG 1.1 static clause inventory and select the next uncovered feature family beyond Marker/Use composition; avoid treating a growing cluster of interaction tests as proof of whole-protocol coverage.


## L1845 — strict SVG 1.1 polygon/polyline points grammar

The feature-family audit moved from Marker/Use interactions to basic-shape point-list syntax. Source review found that `parseFloatPoints` split on commas/whitespace, parsed coordinate tokens in pairs, silently skipped malformed values, and ignored an unmatched trailing coordinate. This could retain partial geometry from malformed `polygon`/`polyline` `points` attributes.

Replaced that permissive behavior with a bounded lexical parser for SVG number tokens and the points-list comma-wsp grammar. Each x/y pair now requires a real comma-wsp separator; adjacent signs do not substitute for a separator as they may in path-data tokenization. Malformed numbers, duplicate/leading/trailing commas, non-finite values, unexpected suffixes, and odd coordinate counts reject the entire list. Empty/whitespace-only lists remain empty. The existing `parseFloatPoints` call sites therefore receive either a complete point list or nil, never a silently truncated prefix.

Added `TestSVGPointListGrammarAndMalformedInput` to the existing `svg2image_test.go`; no new test file was created.

**Progress:** source audit 100%; parser change 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1846 — exercise malformed and valid point lists end-to-end through both polygon and polyline rendering, including fill/stroke/marker suppression for invalid lists; then continue the basic-shape geometry clause audit.


## L1846 — end-to-end polygon/polyline point-list rendering

Added render-level coverage in the existing `svg2image_test.go`. Valid polygon coordinates are checked for filled interior paint; valid polyline coordinates are checked for stroke paint. Malformed odd-length and malformed middle/trailing coordinate pairs are rendered for both element types with fill, stroke, and all three Marker positions enabled. The full output must remain transparent, proving the malformed point list does not leave partial geometry or Marker paint.

This task exercises the strict parser through the renderer; it does not establish all basic-shape or Marker conformance. **Progress:** regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%.

- **Next:** L1847 — inspect basic-shape coordinate attribute parsing (rect/circle/ellipse/line) for malformed, negative, non-finite, and percentage values; add a consolidated attribute grammar matrix in the existing basic rendering tests.


## L1847 — basic-shape geometry length and dimension matrix

Audited the shared geometry-length resolver and used-value helpers for `rect`, `circle`, `ellipse`, and `line`. Added a consolidated regression to the existing `svg2image_test.go` covering viewport-percentage resolution, non-finite/overflow fallback, circle negative-radius suppression, normalized-diagonal circle percentages, axis-based ellipse percentages, rect corner-radius auto-copy and clamping, and percentage line endpoints. Render-level cases assert that negative rectangle dimensions, negative circle radius, and non-finite rectangle width produce no paint, including stroke where applicable.

No production change was made in this step: the reviewed cases are encoded as executable regressions first. This is a focused geometry-value audit, not complete basic-shape grammar or conformance acceptance.

**Progress:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%.

- **Next:** L1848 — audit rectangle `rx/ry` invalid/negative/percentage interactions and the SVG 1.1 treatment of zero/negative dimensions; then add cross-shape valid percentage render comparisons.


## L1848 — rectangle rx/ry used-value and degenerate geometry audit

Added a single regression group to the existing test file for the rectangle radius rules implemented by the shared helper: omitted-axis copying, SVG 2 `auto` copying, both-auto zero radii, negative/invalid radius fallback, percentage resolution, and per-axis half-box clamping. Render assertions exercise the one-radius shorthand behavior, negative radius fallback to square corners, and non-rendering zero-width/zero-height rectangles even when stroke is present. Later SVG 2 computed-value updates (`L1026`/`L1028`) refine negative CSS `rx`/`ry` to compute as initial `auto` and copy the other axis; the helper cases expect `(-3,5) -> (5,5)` and `(4,-2) -> (4,4)` accordingly.

**Specification boundary:** the `auto` geometry-property behavior is an SVG 2/CSS geometry extension, not an SVG 1.1 feature. The ledger records it as a compatibility extension rather than claiming it as SVG 1.1 conformance. Negative `rx/ry` values are invalid and resolve through the existing geometry-value validation/cascade path; this test directly verifies the used-value helper and rendering outcome.

No production code changed. Runtime test execution and browser comparison remain pending.

## L1889 — pathLength calibration across multiple subpaths

Added a render-level pixel-equivalence regression to the existing `stroke_test.go`. A single path contains two open subpaths with a combined length of 20 user units and declares `pathLength="10"`. The calibrated dash array/offset (`2 2` / `1`) is compared against the equivalent uncalibrated values (`4 4` / `2`), checking that the author-to-user-unit scale applies path-wide rather than independently or inconsistently at the raster boundary. No production code or new test file was needed.

**Progress:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1890 — audit pathLength calibration across mixed open/closed subpaths and closed-path seam dash continuity, including implicit closing-segment measurement; retain related cases in `stroke_test.go`.

## L1890 — pathLength calibration for closed and mixed subpaths

Added `TestPathLengthCalibrationIncludesClosedAndMixedSubpaths` in the existing `stroke_test.go`. The closed rectangle case verifies that the implicit closing edge participates in path length. The mixed case combines a closed rectangle perimeter (24 units) and an open segment (10 units), then checks that `pathLength="17"` applies a path-wide scale of 2 to dash intervals and offset. Both are compared with equivalent uncalibrated renderings.

**Progress:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1891 — audit dash phase behavior across closed-path seams and separate subpaths, including negative and multi-period dash offsets, with render-level comparisons in `stroke_test.go`.

## L1891 — pathLength dash-offset sign and multi-period phase

Added `TestPathLengthCalibrationPreservesNegativeAndMultiPeriodDashOffset` in `stroke_test.go`. On a mixed closed/open path, calibrated offset `-5` is compared with uncalibrated `-10`, and calibrated offset `9` is compared with uncalibrated `18`. The test checks rendered-pixel equivalence so both negative sign and phase beyond multiple pattern periods remain consistent under pathLength scaling.

**Progress:** regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1892 — validate dash phase restart semantics at independent subpath boundaries and dash continuity/merging at a closed subpath seam, using concise render comparisons in `stroke_test.go`.

## L1892 — stroke dash phase restart at each subpath

Added `TestStrokeDashPatternRestartsAtEachSubpath` in `stroke_test.go`. It compares a single path containing two open subpaths against two separate path elements with identical stroke, dash array, and nonzero dash offset. Pixel equivalence asserts that a new subpath restarts at the authored dash phase rather than inheriting the previous subpath's residual phase.

**Progress:** regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1893 — verify dashed rendering across a closed subpath seam, including the distinction between a dash that joins across the seam and one interrupted by a real gap.

## L1893 — rendered dash continuity across a closed-path seam

Added `TestRenderedClosedDashSpanningSeamMatchesSolidStroke` in `stroke_test.go`. It renders a closed 16-by-16 rectangle (64-unit perimeter) with an 80-unit dash interval, so the on-run covers the complete path and crosses the closing seam. The result is compared with a solid closed stroke to detect incorrect end caps or loss of the join at the seam.

**Progress:** regression authoring 100%; fixture semantics source-reviewed 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1894 — verify pathLength calibration under affine/non-uniform transforms against equivalent explicit dash values, reusing `stroke_test.go`.

## L1894 — pathLength calibration on a non-uniform vertical transform

Added `TestPathLengthCalibrationOnNonUniformlyTransformedVerticalPath` in `stroke_test.go`, complementing the existing horizontal `scale(2 1)` test with a vertical segment under `scale(2 3)`. It compares ordinary stroke calibration against equivalent local dash values and non-scaling-stroke calibration against equivalent host-space dash values (30-unit transformed length, author pathLength 5, scale factor 6).

**Progress:** regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Direct main update; runtime-unverified.

- **Next:** L1895 — consolidate the pathLength/stroke dash clause matrix, identify any remaining untested SVG 1.1 semantics, and avoid duplicating existing seam, subpath, and transformed-path regressions.

## L1895 — pathLength / stroke-dash clause matrix audit

A source-level audit of `stroke_test.go` was completed to prevent redundant tests. The current evidence map is:

| Clause / behavior | Evidence |
|---|---|
| Positive finite `pathLength`; invalid/non-positive author lengths do not calibrate | `TestSVGPathLengthRejectsNonPositiveValues`, `TestSVGPathLengthScaleRejectsInvalidAuthorLengths` |
| Path-wide total length, multiple subpaths, implicit close edge | `TestSVGPathLengthScaleSumsSubpathsAndClosedGeometry`, L1889–L1890 |
| Curve/arc measurement and measurement-pass fallback | `TestSVGPathLengthCurveAndArcMeasurementTolerance`, `TestSVGPathLengthMeasurementPathsFallback` |
| Dash list parsing, odd-list repetition, limits and splitter boundaries | Existing dash parser/splitter tests in `stroke_test.go` |
| Calibration of dasharray and dashoffset; percentages/CSS math | L1692–L1694, `TestStrokeDashOffsetPathLengthComponents` |
| Negative and multi-period dash phase | L1891 |
| Independent subpath phase restart | L1892 |
| Closed seam run merge versus a true gap | Existing splitter seam/near-gap tests; L1893 render fixture |
| Non-uniform transform and non-scaling stroke | Existing horizontal transform test; L1894 vertical transform test |

**Audit finding:** most core pathLength/dash branches already have source-level regressions; the current limiting factor is that these tests have not been executed or compared with an independent browser. Do not add duplicate cases merely to increase test count.

**Targeted open questions:** (1) percentage-only versus mixed percentage/absolute dash-list interoperability; (2) exact semantics of all-zero effective dash patterns; (3) ordering of pathLength calibration, non-uniform transforms, and `vector-effect="non-scaling-stroke"`. These are marked as unresolved pending normative and browser comparison, not assumed implementation defects.

**Progress:** source inventory 100%; clause matrix 100%; gap triage 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Documentation-only update; no production or test source changed.

### L1895 normative gap closure — all-zero dasharray

SVG 1.1 Second Edition defines a zero-sum `stroke-dasharray` as equivalent to `none`, i.e. a solid stroke. Added `TestStrokeDashArrayAllZeroRendersSolid` in `stroke_test.go`, covering one zero, two zeros, and an odd three-zero list with a nonzero dash offset. Each rendered result is compared against an undashed stroke.

**Evidence state:** normative source checked; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. See the [SVG 1.1 Recommendation, stroke-dasharray](https://www.w3.org/TR/SVG11/painting.html#StrokeDasharrayProperty).

## L1896 — all-zero dasharray overrides inherited pattern

SVG 1.1 defines an all-zero `stroke-dasharray` as equivalent to `none`. Source tracing identified that `parseDashArrayWithViewportPathLength` returned nil for a zero sum; `resolveSVGStrokeCascade` interpreted that as invalid and discarded the child declaration. When the parent had a nonzero dash pattern, the inherited pattern incorrectly remained active.

Updated the viewport-aware parser to preserve valid zero entries through cascade validation, including odd-list repetition. The existing `splitDashRuns` implementation already renders a zero-total pattern as a solid path. Added `TestSVGStrokeAllZeroDashArrayOverridesInheritedPattern` in `paint_test.go`, covering single, even, and odd zero lists plus a CSS style-attribute declaration, each compared against explicit `none` under an inherited dashed parent.

**Evidence state:** source defect traced 100%; production fix committed; Render regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. No new test file.

## L1897 — stroke-dasharray var() computed-value semantics

CSS Custom Properties §3.1 specifies that a declaration invalid after variable substitution computes as if `unset` had been specified. Since `stroke-dasharray` is inherited, the child uses its inherited dash pattern; the lower-priority declaration is not revived after the winning declaration becomes invalid at computed-value time.

Added `TestSVGStrokeDashArrayVarComputedValueAndFallback` in the existing `paint_test.go`. It covers a winning variable declaration substituting a negative dash value (including a lower-priority valid declaration that must not be revived), a valid `var()` fallback, and an invalid fallback. No production change was made because the current cascade-resolution and inherited-style fallback path appears to implement this behavior.

**Evidence state:** normative source reviewed; source path audited; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Reference: [CSS Custom Properties §3.1 — Invalid Variables](https://www.w3.org/TR/css-variables-1/#invalid-variables).

## L1898 — stroke-dasharray custom-property dependency cycles

Audited the CSS custom-property dependency graph and substitution paths. The dependency-cycle walker visits references inside fallback branches as well as primary references; the resolver recursively evaluates nested fallback expressions and rejects unresolved/cyclic custom properties. Added `TestSVGStrokeDashArrayCustomPropertyCyclesAndNestedFallbacks` in the existing `paint_test.go`, covering mutual cycles, fallback-branch self-cycles, and nested missing-variable fallbacks. No production change was needed based on source inspection.

**Evidence state:** source audit 100%; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%.

## L1899 — CSS-wide revert for stroke line geometry

Fixed computed-value handling for `stroke-linecap`, `stroke-linejoin`, and `stroke-miterlimit`: author-origin `revert` now resolves to the lower-origin initial values represented by this renderer (`butt`, `miter`, and `4`) rather than incorrectly retaining inherited parent values. Added `TestSVGStrokeRevertUsesInitialValues` in `paint_test.go`, covering both direct `revert` and `var()` fallback-generated `revert`. `revert-layer` remains handled separately by the metadata-preserving candidate rollback.

**Evidence state:** implementation committed; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Note: the renderer's cascade model does not currently model user-origin or UA-origin declarations.

## L1900 — revert-layer rollback respects importance tiers

Corrected `resolveCSSCascadeCandidates` so `revert-layer` removes only declarations in the reverted layer/inline cascade step that share the winning declaration's importance. Candidates from the other importance tier remain available. This preserves normal declarations when an important declaration is rolled back and preserves the important-before-normal ordering for remaining candidates. Added `TestCSSRevertLayerPreservesOtherImportanceTier` in the existing `paint_test.go`, covering stylesheet and inline cases.

**Evidence state:** implementation committed; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%.


| CSS-1901 | CSS Cascade Level 5 § revert-layer | Custom-property rollback removes declarations only from the winning importance tier; opposite-tier declarations remain eligible | `cssCustomPropertyValueWithNode` in `engine.go` | `paint_test.go`: `TestSVGCustomPropertyRevertLayerPreservesOtherImportanceTier` | Authored — unverified | Execute regression and compare with an independent browser; author/UA origins remain outside the current model |


## L1902 — custom-property CSS-wide keyword matrix

Audited `cssCustomPropertyValueWithNode` against the CSS Custom Properties computed-value rules. The resolver explicitly handles `inherit`/`unset` by inheriting the parent's computed custom property, `initial` as the guaranteed-invalid value, author-origin `revert` as the inherited parent computed value when no lower origin is modeled (the L511 semantic correction), and `revert-layer` by rolling back the current cascade layer. Added `TestSVGCustomPropertyCSSWideKeywordMatrix` to the existing `paint_test.go`, comparing rendered dash patterns for inherited values, `initial`/`revert` var() fallback behavior, ASCII case-insensitivity, and a two-layer `revert-layer` case.

No production change was justified by this source audit. **Evidence state:** source audit 100%; regression authoring 100%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. The `revert` assertion is intentionally scoped to the renderer's author-only origin model.


## L1903 — CSS-wide keywords produced by var() fallbacks

Reviewed CSS Variables Level 1 §3: after valid `var()` substitution, a declaration whose resulting value consists solely of a CSS-wide keyword is processed as if that keyword had been specified directly. The existing stroke cascade resolves the fallback before applying the `stroke-linecap` computed-value switch. Added `TestSVGStrokeLinecapCSSWideKeywordVarFallbacks` to the existing `paint_test.go`, covering fallback `initial`, `inherit`, `unset`, `revert`, case folding, and the distinct case where a custom property's own `initial` value is guaranteed-invalid and therefore activates the `var()` fallback.

No production change was justified by source inspection. **Evidence state:** normative source reviewed; source audit complete; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Reference: [CSS Custom Properties Level 1 §3](https://www.w3.org/TR/css-variables-1/#using-variables).


## L1904 — mask-type CSS-wide keywords after var() substitution

The mask-type computed-value path previously called styleProperty before custom-property substitution. This lost cascade-layer metadata and caused fallback-generated revert-layer to be treated as an invalid inherited value instead of rolling back the declaration's layer. It also failed to distinguish author-origin revert from ordinary inherited fallback in the current author-only origin model.

Added resolveSVGMaskTypeCascade to preserve candidate metadata through substitution and delegate revert-layer rollback to resolveCSSCascadeCandidates. Initial and author-only revert resolve to the initial luminance; inherit and unset use the parent computed value; invalid-at-computed-value values behave as unset. styleFor now uses this resolver.

Added TestSVGMaskTypeVarCSSWideKeywordsPreserveCascade in existing mask_test.go, covering direct/fallback revert, fallback-generated stylesheet-layer revert-layer, and the inline rollback case with no remaining author declaration.

**Evidence state:** source defect traced 100%; production fix committed; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified. The author-only revert behavior is explicitly scoped to the renderer's current cascade-origin model.


## L1905 — color-interpolation-filters CSS-wide keywords after var() substitution

The inherited color-interpolation-filters computed-value path previously used styleProperty before resolving custom properties. That discarded declaration-layer metadata and made fallback-generated revert-layer unable to expose the preceding layer or the lower-priority SVG presentation hint. Author-origin revert also incorrectly behaved like inheritance instead of the initial value in the current author-only origin model.

Added resolveSVGColorInterpolationFiltersCascade, preserving the author candidate stream through var() substitution and using resolveCSSCascadeCandidates for rollback. Raw invalid values are filtered before cascade; invalid substituted values compute as unset. The SVG presentation attribute remains a lower-priority candidate. Initial/revert resolve to linearRGB; inherit/unset resolve to the parent computed value.

Added TestSVGFilterColorInterpolationFiltersVarCSSWideCascade to existing filter_test.go, covering preceding-layer rollback, presentation-hint restoration, direct/fallback revert, and invalid substitution.

**Evidence state:** source defect traced 100%; production fix committed; regression authored; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Runtime-unverified; SVG 1.1 filter-primitive applicability remains enforced.

 
## L1906 — filter and gradient color-property applicability inventory

| Property | SVG 1.1 applicability gate | Consumer area | Audit state |
|---|---|---|---|
| lighting-color | feDiffuseLighting / feSpecularLighting | Filter lighting computation | Applicability verified; consumer trace pending |
| flood-color | feFlood | Filter flood / drop-shadow processing | Applicability verified; consumer trace pending |
| flood-opacity | feFlood | Filter flood / drop-shadow processing | Applicability verified; consumer trace pending |
| stop-color | stop | Gradient stop computation | Applicability verified; href/currentColor/cascade trace pending |
| stop-opacity | stop | Gradient stop computation | Applicability verified; href/cascade trace pending |

The five properties do not share one computed-value contract: stop properties are non-inherited by default with explicit inheritance, while filter primitive properties have their own inherited/default semantics and currentColor dependencies. Do not apply the L1905 color-interpolation-filters resolver mechanically. The follow-up must trace the full declaration-to-render path and establish a concrete mismatch before changing implementation.

**Evidence state:** applies-to inventory 100%; first-pass consumer mapping 100%; complete source trace partial; regression 0%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. No implementation change in L1906.


## L1907 — gradient stop computed-value cascade trace

| Consumer | Existing resolution order | Identified gap |
|---|---|---|
| computedGradientStopRGBA | styleProperty → custom-property substitution → keyword/value parsing | Declaration/layer metadata is unavailable after styleProperty; revert/revert-layer are not explicitly resolved |
| computedGradientStopColor | styleProperty → custom-property substitution → keyword/value parsing | Same metadata loss; explicit revert/revert-layer branches absent |
| computedGradientStopOpacity | styleProperty → custom-property substitution → opacity parsing | Same metadata loss; CSS-wide rollback keywords fall through to parseOpacity fallback |

The stop properties are non-inherited by default. Their initial computed values must remain opaque black and 1 respectively; explicit inherit follows the gradient-stop/template inheritance chain, including currentColor context. A future fix must retain custom-property fallback scopes and template-host redirection rather than using a generic filter-property resolver.

**Evidence state:** consumer source trace 100%; cascade gap identified at source level; regression 0%; production fix 0%; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. Pixel-level impact is not yet independently verified.


### L1908 — Gradient stop cascade rollback

- Implemented a stop-specific candidate resolver for stop-color and stop-opacity, preserving cascade metadata through var() substitution and layer rollback. Presentation hints remain lower-priority candidates; author revert and exhausted cascades use non-inherited initial values.
- Added focused inline rollback, presentation hint, revert, invalid substitution and ordinary override cases in paint_test.go. No new test file.
- Source-level implementation and test cases added; Go tests, browser comparison and CI verification have not been run. Layered stylesheet, currentColor and href-template regression coverage remain to be expanded before claiming full coverage.


## L1909 — Gradient stop layer/currentColor/template regressions

Added a stylesheet-layer regression for both stop-color and stop-opacity: the upper layer's var()-generated revert-layer must expose the lower layer's values. Added currentColor fallback coverage to ensure the resource color context survives substitution, plus an explicit-inherit test for the template boundary that redirects to the derived gradient host style.

Evidence state: regression authoring complete; runtime execution 0%; independent browser comparison 0%; formal acceptance 0%. These tests are not yet evidence of full SVG protocol coverage.


## L1910 — Filter flood and lighting computed-value trace

| Property | Applies-to gate | Consumer evidence | Audit state |
|---|---|---|---|
| lighting-color | feDiffuseLighting / feSpecularLighting | Final computed-color consumer not located in this pass | End-to-end trace incomplete |
| flood-color | feFlood | Validation/execution call computedSVGFilterFloodColor | Resolver implementation still to inspect |
| flood-opacity | feFlood | nodeProperty → parseFilterAlphaValue; feFlood clamps alpha at execution | Source-level metadata-loss risk; rendered mismatch not proven |

engine.go shows nodeProperty delegates to styleProperty. styleProperty selects stylesheet, inline, and presentation candidates into one value before later consumers can perform custom-property substitution; its CSS-wide handling is not a general post-substitution cascade resolver. This is a reason to continue tracing, not sufficient evidence by itself to change the renderer.

**Evidence state:** applies-to gates reconfirmed; feFlood/feDropShadow call sites traced; complete flood-color resolver and lighting consumer trace incomplete; regression 0%; production fix 0%; runtime execution 0%; browser comparison 0%; formal acceptance 0%. No production or test change in L1910.


### L1911 — Filter color properties after custom-property substitution
- Confirmed consumers: `computedSVGFilterFloodColor` is shared by `feFlood` and `feDropShadow`; `computedSVGFilterLightingColor` feeds both diffuse and specular lighting.
- Replaced their premature `styleProperty` winner lookup with a property-specific candidate resolver. It filters invalid raw colors, preserves cascade metadata through `var()`, supports post-substitution `revert` / `revert-layer`, and applies non-inherited initial values for `unset` / invalid computed values.
- Regression coverage is consolidated in `filter_test.go`. Tests have not been executed in this session. Follow-up: audit and repair `flood-opacity` separately; its parser still receives `nodeProperty` output.


### L1912 — flood-opacity computed-value path
- The three filter consumers (feFlood preflight, feDropShadow preflight/execution, feFlood execution) no longer parse `nodeProperty("flood-opacity")` directly.
- They share `computedSVGFilterFloodOpacity`, which delegates declaration selection and var()-time rollback to `resolveSVGOpacityCascade`, then applies non-inherited CSS-wide keyword defaults / inheritance and the existing number-or-percentage parser.
- Render-level layered var() fallback test added to `filter_test.go`; not executed in this session.


### L1913 — Lighting-color renderer-path evidence
- Added actual SVG render comparisons for `feDiffuseLighting` and `feSpecularLighting` so `lighting-color` is validated across preflight and raster execution, not only through direct helper calls.
- Cases: `var(--light)` inherited from the root custom-property environment, and a fallback-generated `revert-layer` that must expose the lower stylesheet layer.
- Regression code is committed; test execution and browser comparison remain pending.

### L1914 — Filter color-interpolation-filters consumer alignment

Source trace found that the renderer consumer still called `nodeProperty` even though L1905 had introduced a metadata-preserving resolver used by `styleFor`. This bypass could reject a valid `var(--missing, revert-layer)` computed value at filter or primitive scope. `filterColorInterpolation` now resolves the filter style from its inherited parent style, then resolves the primitive style against that result. Regression coverage compares render output for filter-level and primitive-level rollback with explicit lower-layer sRGB.

**Evidence state:** source consumer gap identified and implementation updated; render-level regression authored — unverified; local Go execution 0%; independent browser comparison 0%; formal acceptance 0%. This modern CSS cascade-layer behavior is an extension and must not inflate the SVG 1.1 baseline denominator.

L1914 follow-up: `filter` is handled as a renderer inheritance host for the filter-level setting, not counted as a new SVG 1.1 applies-to expansion. The SVG 1.1 baseline applicability inventory remains unchanged.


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


## L1924 — Filter input graph and primitive subregion audit

- SVG 1.1 Filter Effects input semantics were cross-checked against the implementation for `in`, `in2`, `feMergeNode` input ordering/defaults, named-result lookup, and the region union used to infer primitive subregions.
- Existing regressions in `filter_test.go` cover explicit/omitted inputs, forward and unresolved references, defined-empty named results, merge unions, and clipping. No new normative gap was confirmed in this pass.
- Evidence state remains **Authored — unverified**; this source audit does not promote the clauses to Executed or Accepted. Next audit: non-local primitive sampling bounds and edge behavior.


## L1925 — Filter primitive sampling support and reverse bounds

- Reviewed the static filter profile's required-input domains for local-kernel and non-local primitives: Gaussian Blur, Morphology, Convolve Matrix, Displacement Map, Drop Shadow, and Tile. The source computes conservative transformed support and falls back to full-domain analysis for wrap/tile cases.
- Existing regressions map to the relevant implementation paths, but none have been executed in this work session. Evidence remains **Authored — unverified**; no clause is promoted to Accepted.
- Next: L1926 audits the edge-index and sampling algorithms themselves, including boundary inclusion and degenerate source extents.


## L1926 — Filter edge modes and sampling boundaries

- Reviewed edge extension and sampling behavior for Gaussian Blur and Convolve Matrix, including transparent `none`, clamped `duplicate`, modulo `wrap`, edge-inclusive `mirror`, fractional bilinear samples, negative/non-zero origins, and degenerate one-pixel extents.
- Existing consolidated tests exercise these cases and cross-check mirror mapping between primitives. Displacement bilinear sampling uses transparent extension as a separate sampling contract. No new conformance gap was confirmed in this source-only pass.
- Evidence remains **Authored — unverified**; no clauses promoted to Executed or Accepted. Next: L1927 color/alpha/compositing semantics.


## L1927 — Filter color interpolation, alpha, and compositing

- Reviewed SVG filter blend modes, premultiplied storage conversions, Porter-Duff and arithmetic composite operators, `preserveAlpha`, color-interpolation-filters conversion, and output clamping/rounding.
- Existing tests cover the principal mode/operator and alpha/color-space cases. Source review did not establish a normative mismatch. Evidence remains **Authored — unverified**; no clause promoted to Executed or Accepted.
- Next: L1928 lighting primitive normal, light-source, and coordinate-space behavior.


## L1928 — Filter lighting and light-source geometry

- Reviewed `feDiffuseLighting`/`feSpecularLighting`, `feDistantLight`/`fePointLight`/`feSpotLight`, alpha-height sampling, Sobel normal estimation at interior/edge/corner pixels, singleton dimensions, affine transforms, and output color/alpha rules.
- Existing tests cover the major geometry and parameter paths. No new normative mismatch was demonstrated by source inspection. Evidence remains **Authored — unverified**; no clauses promoted to Executed or Accepted.
- Next: L1929 color-space transitions, primitive styling/opacity and cascade inheritance.


## L1929 — Filter color interpolation and primitive presentation

- Reviewed inherited `color-interpolation-filters`, linearRGB/sRGB conversion, premultiplied alpha and zero-alpha arithmetic values, `feFlood` color/opacity, lighting-color, CSS `currentColor`/custom properties/cascade rollback, DropShadow flood styling, and feImage opacity.
- Existing consolidated tests cover the principal behaviors. No additional normative mismatch was established by source inspection. Evidence remains **Authored — unverified**; no clause promoted to Executed or Accepted.
- Next: L1930 filter resource inheritance, primitive subregion geometry, coordinate units, and filterRes.


## L1930 — Filter inheritance and intermediate resolution

- Reviewed SVG 1.1 filter href inheritance, attribute override order, primitive-list inheritance, cycle/depth handling, filter primitive subregion defaults, and unit transforms.
- **Uncovered clause recorded:** SVG 1.1 Second Edition §15.5 `filterRes` (one/two intermediate raster dimensions; negative error; zero disables rendering; fractional values truncate toward zero) is absent from the implementation. It requires full raster-space integration and cannot be considered covered by attribute parsing alone.
- Evidence for inheritance/geometry remains **Authored — unverified**; `filterRes` is **Not implemented**. Next: L1931 bounded raster mapping, resampling, and pixel-level regressions.


## L1931 — SVG 1.1 §15.5 `filterRes` (partial implementation)

- Added parser for one or two values, one-value axis expansion, SVG number syntax, non-negative finite checks, truncation toward zero, and integer-overflow rejection. Validation runs after href inheritance; zero in either dimension disables the referencing element. Parser cases added to consolidated `filter_test.go`.
- **Clause status: Partially implemented — not covered.** Positive non-zero dimensions are explicitly rejected until the intermediate raster pipeline can honor them. No claim of full §15.5 conformance. Tests authored but not executed.
- Next: implement bounded intermediate surfaces, primitive coordinate/sample scaling, and final output resampling.


## L1932 — SVG 1.1 §15.5 filterRes raster-space groundwork

- Added bounded user-region ↔ intermediate-raster affine mapping with non-square scale, origin normalization, inverse mapping, and preflight against the render-scoped 16 Mi-pixel budget. Added consolidated mapping and rejection tests.
- **Clause remains Partially implemented — not covered:** mapping helper is not yet connected to SourceGraphic, primitive intermediate surfaces, per-primitive geometry/kernel sampling, or final resampling. No full positive filterRes conformance claim. Tests authored, not executed.
- Next: refactor shared filter-surface coordinate contract and wire the mapping through all primitive paths.


## L1933 — SVG 1.1 §15.5 subregion mapping groundwork

- Added bounded user-space rectangle → intermediate raster mapping with clipping, independent X/Y scaling, outward rounding, and raster-bound clipping. Consolidated tests cover non-square and partial-region cases.
- **Clause remains Partially implemented — not covered:** mapping is not yet called by `applySVGFilter`; all inputs, primitive surfaces, kernel coordinates, and final compositing remain device-space. Positive filterRes rendering is still unsupported. Tests authored, not executed.


## L1997 — Negative viewBox origin with independent viewport scaling

- Clause focus: nested SVG viewport mapping for a negative nonzero viewBox origin when `preserveAspectRatio="none"` applies independent X/Y scaling; verify downstream Pattern objectBoundingBox target mapping through positive filterRes FillPaint.
- Planned regression: compare nested viewport output with an explicitly flattened target using the mathematically equivalent signed-origin translation and independent scale factors; assert complete pixel equality and transparent exterior samples in the existing `filter_test.go`.
- **Evidence state:** Authored — source committed, runtime evidence pending. Do not promote this clause to Executed or Accepted.
- Next: add the consolidated regression, then continue with nested viewport transform composition.


### L1997 evidence update

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportNegativeViewBoxOriginNone` to the consolidated `filter_test.go` suite.
- The paired nested/flattened fixture exercises signed negative viewBox origin translation and independent X/Y scaling (`preserveAspectRatio="none"`), then verifies Pattern objectBoundingBox content through positive `filterRes` FillPaint. It checks complete pixel equality, at least one visible lime-dominant pixel, and transparent exterior samples.
- **Evidence state:** Authored — unverified. Formatting, compilation, execution, and independent renderer comparison remain outstanding; this clause is not Accepted.


## L1998 — Nested viewport transform-list composition

- Clause focus: composition of ancestor SVG transform lists with nested viewport placement and viewBox mapping; ensure the resulting target matrix is applied exactly once when contextual Pattern FillPaint is materialized through positive `filterRes`.
- Planned regression: wrap the L1997 negative-origin independently scaled viewport in `translate(2 3) scale(1.5 0.5)` and compare against its equivalent flattened target in the consolidated `filter_test.go` suite.
- **Evidence state:** Planned — no implementation or runtime evidence yet. Do not promote this clause to Executed or Accepted.


### L1998 evidence update

- Added `TestSVGFilterPositiveFilterResPatternNestedViewportTransformListComposition` to the consolidated `filter_test.go` suite.
- The fixture composes the nested viewport viewBox mapping with ancestor `translate(2 3) scale(1.5 0.5)` and compares against the equivalent flattened target. It checks full pixel equality, visible lime-dominant Pattern paint, and transparent exterior samples through positive `filterRes` FillPaint.
- **Evidence state:** Authored — source committed, runtime evidence pending. Formatting, compilation, execution, and independent-renderer comparison remain outstanding; this clause is not Accepted.


## L1999 — Two-level nested viewport transform composition

- Clause focus: cumulative transform composition across two nested SVG viewport boundaries, including viewport placement and viewBox mapping at each level, with contextual Pattern FillPaint through positive `filterRes`.
- Planned evidence: paired nested and mathematically equivalent flattened renderings in `filter_test.go`, checking full pixel equality and transparent exterior samples.
- **Evidence state:** Planned — no implementation or runtime evidence yet.


### L1999 evidence update

- Added `TestSVGFilterPositiveFilterResPatternTwoLevelNestedViewportComposition` to the consolidated `filter_test.go` suite.
- The paired fixture covers an inner negative-origin viewBox, an outer independently scaled viewport, and ancestor `translate(2 1) scale(1.5 1)`. The equivalent flattened target is positioned at (62,32) with size 18x8. Full pixel equality, visible Pattern paint, and transparent exterior samples are asserted through positive `filterRes` FillPaint.
- **Evidence state:** Authored — source committed, runtime evidence pending. Formatting, compilation, execution, and independent-renderer comparison remain outstanding; this clause is not Accepted.


### L1999 matrix audit correction

- Recomputed the actual two-viewport transform chain from the fixture attributes and corrected the flattened target to (38,20), size 18x8, including the associated pixel sample coordinates.
- **Evidence state:** Authored — source corrected and committed; runtime evidence remains pending. Do not treat the coordinate correction as execution or acceptance.


## L2000 — Three-level nested viewport transform composition

- Clause focus: cumulative mapping through three nested SVG viewport boundaries and an ancestor transform-list, preserving contextual Pattern FillPaint under positive `filterRes`.
- The regression compares nested and flattened renderings. Its audited mapping is inner (10,8), 6x4 → middle (24,19), 12x8 → outer (50,40), 24x16 → ancestor-transformed (77,41), 36x16.
- Full pixel equality, visible Pattern paint, and transparent exterior samples are asserted in the consolidated `filter_test.go` suite.
- **Evidence state:** Authored — source committed, runtime evidence pending. Formatting, compilation, execution, and independent-renderer comparison remain outstanding; this clause is not Accepted.


## L2001 — Four-level nested viewport transform composition

- Clause focus: cumulative transform mapping across four nested SVG viewport boundaries, including the signed inner viewBox origin, independent X/Y scaling, and ancestor transform-list composition, with contextual Pattern FillPaint under positive `filterRes`.
- The consolidated regression compares nested and flattened renderings. Its audited mapping is inner (10,8), 6x4 → second (24,19), 12x8 → third (50,40), 24x16 → fourth (104,82), 48x32 → ancestor-transformed (158,83), 72x32.
- Full pixel equality, visible Pattern paint, and transparent exterior samples are asserted in `filter_test.go`.
- **Evidence state:** Authored — source committed, runtime evidence pending. Formatting, compilation, execution, and independent-renderer comparison remain outstanding; this clause is not Accepted.


## L2002 — Five-level nested viewport composition with mixed viewBox origins

- Clause focus: cumulative viewport mapping across five nested SVG viewport boundaries, including a negative innermost viewBox origin, a positive nonzero outermost nested viewBox origin, independent scaling, and ancestor transform-list composition with contextual Pattern FillPaint under positive `filterRes`.
- The consolidated regression compares nested and flattened renderings. The first four viewport levels map to (104,82), 48x32; the fifth maps through viewBox origin (2,1) to (208,164), 96x64; the ancestor transform produces (314,165), 144x64.
- Full pixel equality, visible Pattern paint, and transparent exterior samples are asserted in `filter_test.go`.
- **Evidence state:** Authored — source committed, runtime evidence pending. Formatting, compilation, execution, and independent-renderer comparison remain outstanding; this clause is not Accepted.


## L2003 — Six-level nested viewport composition

- Clause focus: cumulative mapping across six nested SVG viewport boundaries, including a negative innermost viewBox origin, mixed positive nonzero outer origins, independent scaling, and ancestor transform-list composition while contextual Pattern FillPaint is materialized through positive `filterRes`.
- The consolidated `filter_test.go` regression compares nested and flattened renderings. The first five viewport levels map to (208,164), 96x64; the sixth maps through viewBox origin (192,128) to (12,20), 48x32; the ancestor transform produces (20,21), 72x32.
- Full pixel equality, visible Pattern paint, and transparent exterior samples are asserted.
- **Evidence state:** Authored — source committed, runtime validation pending. Formatting, compilation, execution, and independent-renderer comparison remain outstanding; this clause is not Accepted.


## L2004 — Nested SVG viewport overflow and cascade

- Clause focus: overflow clipping on a nested SVG viewport and the cascade relationship between the SVG presentation attribute and CSS `overflow` declarations.
- Added a consolidated viewport regression for explicit visible/hidden values, CSS visible/hidden values, and conflicting presentation-attribute/CSS declarations. It checks descendant paint outside and inside the nested viewport.
- **Evidence state:** Authored — test source committed. The latest push workflow did not reach package tests: both test and vet steps stopped because `cmd/svg2image/main.go` imports unresolved module `github.com/jilieryuyi/svg2image`. Formatting, dedicated execution, independent-renderer comparison, and acceptance remain pending. The known CI/module issue is not treated as a feature-development blocker. This entry is not Accepted.


## L2005 — Nested viewport overflow under ancestor rotation

- Clause focus: coordinate-space interaction between nested SVG viewport overflow clipping and an ancestor rotation transform.
- Added a paired visible/hidden regression. It checks a transformed descendant sample outside the viewport and a transformed sample inside it, ensuring hidden clips only the exterior while visible preserves it.
- **Evidence state:** Authored — test source committed; pixel-center sample coordinates were subsequently corrected during L2006 review. Formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. Scale/skew combinations and interactions with clipPath/mask are not covered by this entry.


## L2006 — Nested viewport overflow under non-uniform scale and skew

- Clause focus: affine transform-space correctness for nested SVG viewport overflow clipping under non-uniform scaling and horizontal skew.
- Added paired visible/hidden cases for `scale(2 1)` and `skewX(30)`, checking transformed exterior paint and retained interior paint.
- **Evidence state:** Authored — test source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2007 — Nested viewport overflow and child clipPath intersection

- Clause focus: independent composition of nested SVG viewport overflow clipping and a child geometry's clipPath.
- Added equivalent crossing-strip clipPath cases for `userSpaceOnUse` and `objectBoundingBox`. Assertions distinguish the clipPath-only exterior, the intersection of both clips, and the area outside the clipPath.
- **Evidence state:** Authored — test source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2008 — ClipPath resource and child-level clip composition

- Clause focus: SVG 1.1 §14.3.5 composition of a clipPath resource's own clip-path with clip-path references on its geometry children.
- Added pixel checks for the intersection of resource-level clipping, child-geometry clipping, and the aggregate child silhouette. Added a recursive resource-reference case that must not paint the target.
- **Evidence state:** Authored — test source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2009 — ClipPath child use reference validation and recursion

- Clause focus: SVG 1.1 §14.3.5 restriction that a `use` child of `clipPath` directly reference path, text, or a basic shape; indirect references through groups or another use are invalid.
- Added negative reference cases and a recursive direct-reference rendering case to verify fail-closed cycle handling.
- **Evidence state:** Authored — test source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2010 — ClipPath child use geometry kinds and href compatibility

- Clause focus: SVG 1.1 §14.3.5 direct `use` references from a clipPath child to path, text, and basic shape elements; legacy `xlink:href` compatibility is included.
- Added table-driven acceptance cases for all eight direct geometry kinds and both href spellings.
- **Evidence state:** Authored — test source committed; formatting, compilation, execution, pixel equivalence, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2011 — ClipPath child use placement and transform composition

- Clause focus: SVG 1.1 §14.3.5 permits a `use` child that directly references a basic shape; the referenced geometry must contribute its silhouette in the instance's transformed coordinate system.
- Added a pixel-equivalence regression for `use` x/y placement, a non-uniform `use` transform, and the referenced geometry's transform, compared against the equivalent flattened rectangle.
- **Evidence state:** Authored — source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2012 — ClipPath use instance inheritance and display applicability

- Clause focus: SVG 1.1 §14.3.5 states that `display` does not apply to `clipPath`; a clipPath remains referenceable even if it or an ancestor has `display:none`. SVG 1.1 §5.6 defines use instances as cloned subtrees whose property inheritance is rooted at the use element, not the referenced element's original ancestors.
- Removed the renderer's early bypass for display:none clipPath resources. Added regression coverage for display applicability and inherited `clip-rule` through a direct use child.
- **Evidence state:** Authored — implementation and test sources committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2013 — ClipPath child visibility and display contribution

- Clause focus: SVG 1.1 §14.3.5 states that a child made invisible by `display` or `visibility` does not contribute to the clipping path. `visibility` is inherited and can be overridden by descendants; the instance's computed value governs the instantiated geometry.
- Added regressions for `display:none`, `visibility:hidden`, `visibility:collapse`, and visibility on a direct `use` instance.
- **Evidence state:** Authored — test source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2014 — ClipPath resource-ancestor inheritance boundary

- Clause focus: SVG 1.1 §14.3.5 states that properties inherit into a clipPath from its ancestors, not from the element referencing it. SVG 1.1 §5.6 separately roots a referenced use instance's inheritance at the use element and its ancestors.
- Added conflicting resource/target ancestor cases for `clip-rule`, CSS custom properties, and `visibility`.
- **Evidence state:** Authored — regression source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2015 — ClipPath resource/child clip-path composition

- Clause focus: SVG 1.1 §14.3.5 explicitly states that clipPath and its children do not inherit clipping paths from the clipPath's ancestors; a clip-path on the clipPath intersects its contents; a clip-path on a child is applied before OR'ing that child's silhouette with sibling silhouettes.
- Added focused regressions for all three composition boundaries.
- **Evidence state:** Authored — regression source committed; formatting, compilation, execution, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2037 — Nested SVG viewport overflow at all four edges

- Clause focus: nested SVG viewport overflow clipping after viewBox coordinate mapping, including a non-zero viewBox origin and geometry extending beyond every viewport edge.
- Added a full-raster comparison between nested `overflow:hidden` and the equivalent flattened viewport intersection, plus a visible-overflow comparison against the flattened un-clipped geometry. Explicit samples cover all four viewport boundaries.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2038 — Nested SVG viewport clip composed with ancestor transform and child ClipPath

- Clause focus: nested SVG viewport clipping must remain in the nested viewport coordinate system while ancestor transforms and descendant clip resources are composed.
- Added a full-raster equivalence regression comparing transformed nested SVG content plus a child userSpaceOnUse ClipPath with the equivalent flattened rectangle.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2039 — ClipPath applied to nested SVG viewport target

- Clause focus: clipping paths applied to a nested SVG element intersect with that element's viewport overflow clipping rather than replacing or widening the viewport clip.
- Added a full-raster equivalence regression comparing a nested SVG with an element-level userSpaceOnUse ClipPath against its flattened viewport-sized rectangle, with explicit intersection-edge samples.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2040 — Mask applied to nested SVG viewport target

- Clause focus: a Mask applied to a nested SVG element must composite with the nested viewport's overflow clip; the Mask region and content remain in their specified user-space coordinate systems.
- Added a full-raster equivalence regression comparing the masked nested SVG against its flattened viewport-sized target, with explicit mask-region edge samples.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2041 — Nested SVG Mask coordinate composition with ancestor transform

- Clause focus: userSpaceOnUse Mask region and content coordinates on a nested SVG target must follow the nested element's coordinate transform and compose with ancestor transforms without being transformed twice or omitted.
- Added a full-raster equivalence regression against a flattened target with corresponding containing-user-space Mask coordinates.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2042 — objectBoundingBox Mask region and content on nested SVG

- Clause focus: objectBoundingBox Mask region and content units are resolved against the target element's geometric bounding box, while the nested SVG physical viewport remains an independent overflow clip.
- Added a full-raster equivalence regression using identical oversized target geometry and an explicit viewport ClipPath in the flattened reference.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2043 — objectBoundingBox Mask composition with ancestor transform

- Clause focus: objectBoundingBox Mask region and content mappings remain attached to the target geometric bounding box when the nested SVG is transformed by its ancestors; the physical viewport clip is transformed consistently but does not redefine the target bounds.
- Added a full-raster equivalence regression with fractional bbox coordinates, asymmetric target geometry, ancestor translation/rotation, and an explicit viewport clip in the flattened reference.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2044 — independent Mask region and content coordinate systems

- Clause focus: `maskUnits` and `maskContentUnits` independently select the Mask region and Mask content coordinate systems; an objectBoundingBox mapping in one must not implicitly change the other. Nested viewBox mapping must be applied consistently.
- Added separate full-raster equivalence subtests for objectBoundingBox region/userSpaceOnUse content and userSpaceOnUse region/objectBoundingBox content.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2045 — objectBoundingBox Mask region defaults and extent validation

- Clause focus: omitted objectBoundingBox Mask region values default to x/y = -10% and width/height = 120%; percentage coordinates resolve as normalized fractions of the target bounding box. Non-positive width or height produces an empty Mask region.
- Added equivalence cases for omitted/default and percentage/fraction spellings, plus zero and negative extent cases.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2046 — fractional objectBoundingBox Mask region under target transforms

- Clause focus: objectBoundingBox region coordinates map through the target geometry bounds and must compose consistently with the target's affine transform; equivalent userSpaceOnUse coordinates should produce the same raster.
- Added a full-raster equivalence regression using fractional target bounds, translation, rotation, and non-uniform scale.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2047 — nested viewBox and transformed objectBoundingBox Mask mapping

- Clause focus: objectBoundingBox Mask region and content coordinate systems must remain attached to the target geometry through nested SVG viewBox mapping and ancestor affine transforms.
- Added a full-raster comparison between nested non-zero-origin viewBox geometry and equivalent flattened outer-space geometry under translation and rotation.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2048 — fractional Mask mapping with nested viewBox meet/slice

- Clause focus: objectBoundingBox Mask region/content mapping remains tied to fractional target geometry across nested viewBox preserveAspectRatio alignment; meet letterboxing and slice cropping must compose with the nested viewport clip and ancestor transform.
- Added meet and slice full-raster equivalence cases against flattened outer-space geometry with an explicit viewport clip.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2049 — Mask and ClipPath intersection on transformed nested SVG

- Clause focus: Mask and ClipPath constrain the same target independently; applying both to a nested SVG target must preserve objectBoundingBox Mask mapping, userSpaceOnUse ClipPath mapping, and ancestor transform composition.
- Added a full-raster equivalence regression against flattened outer-space geometry with the corresponding transformed clip region.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2050 — Mask and Filter region composition on nested SVG

- Clause focus: objectBoundingBox Filter region and Mask region/content remain associated with the same fractional target geometry through nested viewport mapping and ancestor transforms; filter output is constrained by the nested viewport before final raster output.
- Added a full-raster nested-versus-flattened equivalence regression using Gaussian blur and explicit viewport clipping.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2051 — Filter, ClipPath, and Mask composition

- Clause focus: filter output, geometric clipping, and masking must compose on a common target without losing their independent coordinate systems; nested viewport clipping must constrain the final visible result, including blur overflow at clip boundaries.
- Added a full-raster nested-versus-flattened regression with fractional target bounds, Gaussian blur, child ClipPath, objectBoundingBox Mask, and ancestor transform.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2052 — Alpha and luminance Mask semantics with Filter

- Clause focus: `mask-type="alpha"` derives coverage from mask alpha, whereas `mask-type="luminance"` derives coverage from mask color and alpha; opaque black mask content therefore distinguishes the two semantics even when the target is translucent and filtered.
- Added nested-versus-flattened full-raster checks for both mask types, plus an aggregate-alpha distinction assertion under nested viewport and ancestor transform.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2053 — Filter/Mask region overflow at nested viewport boundaries

- Clause focus: Filter and Mask regions are independently defined relative to target bounds and may extend beyond the target; the nested SVG viewport still clips the resulting rendered output. Fractional edges and partial alpha must not collapse into binary clipping.
- Added full-raster nested-versus-flattened comparison with expanded objectBoundingBox regions, Gaussian blur, translucent alpha-mask content, child ClipPath, and ancestor transform.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2054 — Filter region expansion independent of Mask region

- Clause focus: Filter and Mask region geometry are independent. Expanding an objectBoundingBox Filter region must not implicitly expand, translate, or otherwise alter the fixed objectBoundingBox Mask region; nested viewport clipping remains a separate final constraint.
- Added nested-versus-flattened full-raster comparisons for tight and expanded Filter regions while keeping Mask geometry unchanged, plus an observable-output-difference assertion.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.



## L2055 — Mask region expansion independent of Filter region

- Clause focus: Filter and Mask region geometry are independent. Expanding an objectBoundingBox Mask region must not implicitly expand, translate, or otherwise alter the fixed objectBoundingBox Filter region; nested viewport clipping remains a separate final constraint.
- Added nested-versus-flattened full-raster comparisons for tight and expanded Mask regions while keeping Filter geometry and GaussianBlur parameters unchanged, plus an observable-output-difference assertion.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.



## L2056 — GaussianBlur primitive subregion hard clipping

- Clause focus: each filter primitive's `x`, `y`, `width`, and `height` define a subregion that restricts calculation and rendering as a hard clip. Intermediate offscreens must remain within the intersection of that primitive subregion and the enclosing Filter region.
- Added a regression that varies the GaussianBlur primitive subregion and `stdDeviation` independently while holding the enclosing Filter region fixed; verifies no pixels escape either boundary.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2057 — Filter primitive result references and implicit chain input

- Clause focus: filter primitives execute in document order; when `in` is omitted, the primitive consumes the immediately preceding primitive's result (or SourceGraphic for the first primitive). A named `result` can be referenced explicitly by later primitives.
- Added a full-raster equivalence regression comparing implicit previous-result input with the corresponding explicit `in` reference in a multi-step chain, including a later named-result reference.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2058 — Named intermediate results preserve primitive subregion clipping

- Clause focus: each primitive's subregion clips its output before that output becomes CURRENT or a named `result`. A later primitive consuming that result must receive the already-clipped intermediate surface; a wider downstream subregion must not resurrect pixels discarded upstream.
- Added an invocation-level regression that commits a full-raster surface through a smaller primitive region, resolves the named result, and propagates it into a downstream primitive with a wider output region.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2059 — All-omitted primitive subregion defaults

- Clause focus: when all primitive subregion components are omitted, the primitive's default subregion is derived from its input subregion(s); built-in inputs such as SourceGraphic use the enclosing Filter region. The resolved region is clipped to the Filter region.
- Added a regression covering narrowed prior-result input, built-in input, boundary intersection, and empty input. Existing L573-L575 coverage addresses independently omitted components.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2060 — Multi-input primitive default-region unions

- Clause focus: for two-input primitives, omitted `in` resolves to CURRENT and omitted `in2` resolves to SourceGraphic; the default primitive subregion is the union of both input subregions, clipped to the enclosing Filter region. Explicit named inputs contribute their own producer regions, including defined-empty regions.
- Added a regression for both omitted slots, mixed defaults, disjoint named operands, Filter-boundary clipping, and empty operand combinations.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2061 — Multi-input partial dependency propagation

- Clause focus: when a partial output of a two-input filter primitive is requested, dependency analysis must propagate the required region to both input producers and intersect each propagated region with that producer's primitive subregion.
- Added a reverse-dependency regression using two disjoint named-result producer regions and a partially requested `feComposite` output.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2062 — End-to-end multi-input named-result union

- Clause focus: a two-input primitive's default subregion must cover the union of its input subregions; the committed named result must remain consumable by a downstream primitive without filling the gap or escaping the Filter region.
- Added a real SVG rendering regression with disjoint named `feFlood` inputs, `feBlend`, and a downstream `feOffset`.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2063 — Composite and DisplacementMap named-input rendering

- Clause focus: two-input primitives must resolve both explicit named inputs; Composite's over operator preserves non-overlapping operand pixels, while zero-scale DisplacementMap preserves the primary input and respects its primitive output region.
- Added public `Render` regressions using disjoint named flood results, checking visible pixels and transparent gaps.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2064 — DisplacementMap viewport-crop equivalence

- Clause focus: non-zero displacement sampling must remain consistent when the SVG viewport is cropped; named primary and displacement-map inputs retain their own subregion semantics.
- Added a pixel-for-pixel comparison between a cropped public render and the corresponding full-render crop, with a downstream named-result consumer.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2065 — DisplacementMap producer-subregion sampling boundaries

- Clause focus: the secondary input to `feDisplacementMap` is sampled at each output coordinate. Where the named map input has no committed pixels, the map sample is transparent black; samples immediately inside and outside the producer subregion must therefore select the corresponding channel-derived displacement values without bleeding across the subregion boundary.
- Added a grouped pixel-level regression in the existing `filter_test.go`, covering left/right/top/bottom edges, both channel selectors, non-zero scale, and the transparent exterior of the map producer region.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2066 — Fractional DisplacementMap producer-region crop equivalence

- Clause focus: a partial viewport must not change the result of a displacement map whose named secondary input has a fractional primitive subregion. Region propagation and map sampling must agree with the corresponding pixels of a full rendering.
- Added a public-render pixel-for-pixel crop regression using a fractional `feFlood` map producer, non-zero scale, and explicit channel selectors.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2067 — DisplacementMap premultiplied RGB and alpha selectors

- Clause focus: RGB channel selectors use unpremultiplied color values, while the alpha selector uses alpha coverage. Fully transparent pixels contribute zero RGB channel values.
- Added a grouped low-level pixel regression with explicit premultiplied byte values for partial alpha and fully transparent map pixels.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2068 — Fractional displacement sampling with partial alpha

- Clause focus: displacement-map channel selection and source sampling are distinct stages. The selected map RGB channel is unpremultiplied, while fractional source-image interpolation retains premultiplied component/alpha values.
- Added a low-level pixel regression crossing a partially transparent source pixel and transparent neighbor at a fractional displacement.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2069 — Public partial-alpha displacement, color space, and crop parity

- Clause focus: `feDisplacementMap` consumes the second input in the primitive's `color-interpolation-filters` space; the resulting channel values control displacement. Partial-alpha map RGB is evaluated as unassociated color.
- Added a public-render regression comparing full and cropped viewports for both sRGB and linearRGB, with a fractional half-opacity map producer and a source color boundary.
- **CI note:** current Go workflow fails before test execution on the unrelated CLI import/module-path mismatch (`github.com/jilieryuyi/svg2image` vs module `github.com/jilieryuyi/go-svg`). This clause remains unverified and is not Accepted.


## L2070 — Displacement channel selection and default

- Added low-level coverage for independent R/G/B/A channel selection using a partially transparent map. RGB selectors use unassociated color; Alpha uses coverage.
- Added public-render assertion that omitted `xChannelSelector` is equivalent to `A`.
- CI remains blocked before package tests by the CLI import/module-path mismatch (`github.com/jilieryuyi/svg2image` vs `github.com/jilieryuyi/go-svg`). This clause is not Accepted until runtime and independent renderer verification.



## L2094 — SourceGraphic clipping at Filter region boundary

- Clause focus: the Filter region is a hard clipping rectangle on each filter primitive's input image(s), independently of the final output clip.
- Added a public-render DisplacementMap regression that samples SourceGraphic just outside the left Filter boundary and verifies that the sample is transparent, while an adjacent in-region sample remains visible.
- Test is grouped in the existing `filter_test.go`; no new test file.
- Specification basis: Filter Effects Level 1 §9.4, Filter primitive subregion.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2095 — SourceAlpha Filter-region input clipping

- Clause focus: SourceAlpha has the same source-image rules as SourceGraphic except that only the alpha channel is used; the Filter region hard-clips primitive input images.
- Added a public-render DisplacementMap regression sampling SourceAlpha immediately beyond and inside the Filter region boundary.
- Verifies transparent exterior sampling, alpha-only RGB=0 behavior, preservation of partial alpha, and final output clipping.
- Specification basis: Filter Effects Level 1 §§9.2 and 9.4.
- **Evidence state:** Authored — test source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2096 — DisplacementMap primary input producer-subregion clipping

- Clause focus: a named primitive result is clipped to its producer's primitive subregion before downstream primitives consume it; this applies independently to each input image.
- Added a public-render regression with a named, narrow `feOffset` primary result and a separate full-region displacement map. Sampling outside the primary producer region must yield transparent black; an adjacent in-region sample remains visible.
- Test is grouped in the existing `filter_test.go`; no new test file.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2097 — DisplacementMap secondary input producer-subregion clipping

- Clause focus: each named primitive result carries its producer's primitive-subregion clip when consumed as a filter input, including the secondary `in2` slot.
- Added a public-render regression with full-region SourceGraphic as primary input and a white, narrowly clipped named Flood as the displacement map.
- The test distinguishes transparent-black map pixels outside the producer subregion from white map pixels inside it through their opposite displacement directions.
- Test is grouped in the existing `filter_test.go`; no new test file.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2098 — DisplacementMap channel selectors at map-subregion edges

- Clause focus: the `xChannelSelector` and `yChannelSelector` attributes select the corresponding R/G/B/A component of the displacement input; pixels outside the producer's primitive subregion are transparent black.
- Added public-render subtests for all four selectors using a pure selected channel inside a narrow named Flood result and transparent black outside.
- Test is grouped in the existing `filter_test.go`; no new test file.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2099 — Fractional DisplacementMap sampling at map-subregion edge

- Clause focus: displacement offsets may be fractional, and the primary input is sampled with interpolation; a map result is transparent black beyond its producer primitive subregion.
- Added a public-render regression using a fractional red channel value inside the named map result and transparent black outside, with expected bilinear source-ramp samples on both sides of the producer boundary.
- Test is grouped in the existing `filter_test.go`; no new test file.
- **Evidence state:** Authored — source committed; formatting, compilation, runtime, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2100 — DisplacementMap partial-alpha channel values at fractional scale

- Clause focus: DisplacementMap channel selection uses the selected component of the displacement input; RGB components represent unassociated color while A represents alpha coverage. Fractional scale produces fractional source coordinates.
- Added a grouped public-Render regression in the existing `filter_test.go` for R/G/B/A selectors over a half-opacity `#bf8040` map producer. The source ramp distinguishes the resulting fractional samples, and the transparent producer-subregion exterior supplies a zero-channel control.
- Specification basis: Filter Effects Level 1, DisplacementMap primitive and filter input image semantics.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2101 — DisplacementMap primitive color-interpolation-filters cascade

- Clause focus: a filter primitive's `color-interpolation-filters` value overrides the inherited filter-level value for that primitive; both sRGB and linearRGB must be honored.
- Added grouped public-Render regressions in the existing `filter_test.go` for both cascade directions. Mixed-cascade output is compared pixel-for-pixel with a uniform-space reference render, avoiding assumptions about intermediate encoded channel values.
- Specification basis: Filter Effects Level 1, `color-interpolation-filters` property and DisplacementMap primitive.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2102 — DisplacementMap interpolation cascade with partial alpha and producer clipping

- Clause focus: primitive-level `color-interpolation-filters` precedence remains effective when the displacement input contains partial alpha and is bounded by its producer primitive subregion.
- Added grouped public-Render regressions in the existing `filter_test.go` for both sRGB/linearRGB cascade directions. Each mixed result is compared pixel-for-pixel with a same-space reference render, including the producer-subregion exterior.
- Specification basis: Filter Effects Level 1, filter primitive input image/subregion semantics and `color-interpolation-filters`.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2103 — DisplacementMap channel selection after interpolation-space conversion

- Clause focus: `color-interpolation-filters` applies to the DisplacementMap secondary input image used for channel selection; the primary displaced image is not converted merely because the primitive uses linearRGB.
- Added a grouped public-Render regression in the existing `filter_test.go` with an opaque mid-gray map and a grayscale SourceGraphic ramp. Explicit sample expectations distinguish near-zero sRGB displacement from the larger displacement produced by converting the map channel to linear light.
- Specification basis: Filter Effects Level 1, DisplacementMap input image processing and `color-interpolation-filters`.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. Pixel expectations are provisional; this entry is not Accepted.


## L2104 — Partial-alpha RGB selector conversion versus invariant alpha selector

- Clause focus: DisplacementMap channel selectors read RGB from the linearRGB-converted secondary input when applicable, while the alpha component is not transformed by RGB color-space conversion. RGB selector interpretation must account for unassociated channel values in a partially transparent map.
- Added grouped public-Render regressions in the existing `filter_test.go` for R, G, B, and A selectors using a 50%-opaque colored map and explicit output sample expectations.
- Specification basis: Filter Effects Level 1, DisplacementMap channel selection and `color-interpolation-filters`.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. Pixel expectations are provisional; this entry is not Accepted.


## L2105 — Zero-alpha DisplacementMap input is transparent black

- Clause focus: fully transparent filter pixels are transparent black; authored source RGB under zero alpha must not leak into DisplacementMap channel selection.
- Added grouped public-Render coverage in the existing `filter_test.go` for R/G/B/A selectors using a zero-opacity colored flood input. Selector outputs are expected to agree because all four channels are zero.
- Specification basis: Filter Effects Level 1, filter intermediate image representation and DisplacementMap channel selection.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2106 — DisplacementMap channel semantics across a sharp alpha boundary

- Clause focus: channel selection at adjacent zero-alpha and partially transparent pixels; RGB channel values are unassociated while alpha remains the coverage channel.
- Added grouped public-Render cases for R and A selectors over a merged transparent/half-opacity map, asserting distinct samples on the partially transparent side and matching zero-channel behavior on the transparent side.
- Specification basis: Filter Effects Level 1, DisplacementMap channel selection and intermediate image alpha representation.
- **Evidence state:** Authored — test source committed; formatting, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance remain pending. This entry is not Accepted.


## L2147 — feImage fragment URL reserved-character handling

- Clause focus: fragment-only URI references must decode percent-encoded fragment data before matching the document's element identifier; an external-document URL must not be mistaken for a same-document fragment.
- Added a rendered `%3A` identifier case and rejection cases for relative, root-relative, scheme-relative, and absolute external-document references in the existing `filter_test.go`.
- **Evidence state:** source committed at `cafbdd6`; formatting, compilation, focused runtime, full suite, and independent-renderer comparison pending. Not Accepted.
- Scope note: external-document rejection is the renderer's declared supported-resource boundary; this test does not claim SVG requires all external resources to be rejected.


## L2148 — feImage fragment delimiter parsing

- Clause focus: URI fragment parsing is distinct from query parsing; query delimiters appearing after `#` remain fragment data. Percent-decoding applies to fragment data, while only surrounding attribute whitespace is normalized by the current href accessor.
- Existing coverage was audited for empty fragments, malformed percent escapes, href/XLink precedence, explicit empty href, and XLink fallback; no redundant tests were added.
- Added helper-level regressions for literal `?`/`=`, their percent-encoded forms, and interior whitespace preservation.
- **Evidence state:** source committed at `e98f26c`; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance pending. Not Accepted.


## L2149 — cross-consumer UTF-8 fragment consistency

- Clause focus: same-document URI fragment decoding must be consistent across SVG local-reference consumers.
- Added a public rendering regression where both `use` and `feImage` reference the same non-ASCII ID using the percent-encoded UTF-8 fragment `#caf%C3%A9`; each output is checked for the expected opaque green pixels.
- Source audit confirms feImage preflight, execution, and cycle detection use the shared decoded fragment ID.
- **Evidence state:** source committed at `59d7be2`; gofmt, compilation, focused runtime, full suite, independent-renderer comparison, and acceptance pending. Not Accepted.


## L2150 — XML ID attribute and final document index

- Source audit: unqualified `id` attribute values are preserved by `parseSVG`; namespaced `id` attributes remain distinct. The root ID collector skips empty values and resolves duplicate values by last document-order occurrence.
- The index does not trim or percent-decode IDs and does not validate their lexical form. URI fragment percent-decoding occurs separately when resolving references.
- Existing XML parser tests cover preservation of whitespace in attribute values and namespaced/unqualified `id` separation. No duplicate test was added.
- **Open normative question:** establish the precise SVG 1.1/XML ID lexical constraints and the renderer's intended error/recovery behavior before introducing rejection. Audit is not equivalent to conformance acceptance.


## L2151 — document-wide duplicate-ID winner consistency

- Reviewed the shared root ID map and its consumers: clipPath, mask, filter, marker, `use`, and feImage use the final map for reference lookup. Gradient and Pattern registries additionally verify that a candidate definition is the final node selected for its ID.
- Existing tests cover duplicate-ID paint-server shadowing for Gradient and Pattern, including nested Pattern dependency paths.
- No concrete implementation defect was identified in the reviewed source. Missing integration tests for clipPath, mask, filter, marker, and feImage remain explicit coverage gaps; this audit is not protocol acceptance.


## L2152 — duplicate-ID shadowing across resource consumers

- Added integration regressions for clipPath, Mask, Filter, Marker, and feImage to ensure references honor the final document ID target.
- Four consumers assert that a later non-resource element prevents an earlier resource from remaining reachable; feImage asserts that the later duplicate target is actually sampled.
- The tests are in existing module test files. Runtime and normative acceptance remain pending.


## L2153 — same-type duplicate resource replacement

- Added tests proving the final same-type duplicate target is used for clipPath geometry, Mask content, Filter primitives, and Marker content.
- Existing Gradient and Pattern coverage already checks final duplicate target selection and derived-resource inheritance.
- Runtime verification and normative acceptance remain pending.


## L2154 — use reference and final duplicate ID

- Audited the shared ID map in `use` and selected resource consumers. Added a public-render regression proving that a `use` reference resolves to the final duplicate graphics target.
- The source audit is not a complete SVG 1.1 URL-reference audit; textPath and other consumers remain to be inspected. Runtime acceptance is pending.


## L2155 — textPath coverage boundary

- The renderer explicitly rejects `text` with `ErrUnsupportedElement`; there is no `textPath` href rendering consumer. SVG text, tspan, tref, and textPath must therefore remain visible protocol coverage gaps until implemented and tested.
- Added a symbol-target duplicate-ID test through `use`; runtime verification remains pending.



## L2157 — SVG text, tspan, tref, and textPath support boundary

- The main renderer explicitly returns `ErrUnsupportedElement` for SVG `text`. There is no independently reachable text rendering path for `tspan`, `tref`, or `textPath`; all remain unsupported.
- The parser's ordinary SVG character-data path does not preserve text nodes in `svgNode.text` or ordered `content`; only style text and bounded foreignObject mixed content are captured. Therefore parser dispatch or renderer dispatch changes alone cannot establish text support.
- Required prerequisites: ordered mixed-content capture, expanded-name `xml:space` handling and inherited whitespace mode, a source-character-aware span model, deterministic font metrics, bounded layout, and transactional paint integration.
- The existing Text Layout Plan's Pattern acceptance entry gate remains mandatory. This audit is not implementation or conformance acceptance.
- **Evidence state:** source audit complete; text-family implementation 0%; runtime verification pending; Not Accepted.


## L2167 — empty feMerge default primitive subregion

- Audited filter primitive default-subregion resolution against Filter Effects Level 1 §9.4 and the feMerge content model (§9.16).
- Found a concrete edge case: feMerge allows any number of feMergeNode children, including zero. With zero referenced inputs, §9.4 makes the default primitive subregion the full filter region. The existing helper instead fell back to the previous primitive's current region.
- Corrected `filterPrimitiveInputRegion` so an empty feMerge uses the complete filter region; non-empty feMerge continues to union its referenced input subregions.
- Added `TestFilterPrimitiveInputRegionEmptyFeMergeUsesFilterRegion` to the existing `filter_test.go`; no new test file.
- **Evidence state:** source and regression authored; gofmt, focused/full Go tests, vet, and independent renderer comparison remain pending. Not Accepted.


## L2168 — feMerge zero-node content-model regression

- Rechecked the SVG Filter Effects Level 1 feMerge content model: it permits any number of feMergeNode children, so zero nodes is valid. Section 9.4 also specifies the full filter region when there are no referenced input nodes.
- Found an existing negative empty-geometry validation table incorrectly classified "merge without nodes" as malformed. Removed that invalid case and added `TestSVGFilterAllowsEmptyMergeForEmptyRegion`, which asserts that a zero-node feMerge is accepted even when target geometry is empty (preflight must still validate structure).
- Kept the regression in the existing `filter_test.go`; no test file added.
- **Evidence state:** source audit and regression authored; runtime tests, gofmt, vet, and independent renderer comparison pending. Not Accepted.


## L2169 — empty feMerge input-region regression alignment

- Continued the L2167/L2168 audit through the existing grouped region tests and found a stale assertion: `TestFilterPrimitiveInputRegionFeMergeWithoutNodesFallsBackToCurrent` still expected the preceding primitive's region, contradicting §9.4 and the already-updated helper behavior.
- Replaced it with `TestFilterPrimitiveInputRegionFeMergeWithoutReferencedNodesUsesFilterRegion`. The grouped test covers both no children and descriptive-only children (`title`, `desc`, `metadata`), all of which provide no referenced input images.
- This is a test expectation correction; no production behavior changed in L2169.
- **Evidence state:** test authored; runtime execution and renderer parity pending. Not Accepted.


## L2170 — empty feMerge named-result propagation

- Audited `svgFilterRasterInvocation.commitPrimitive`: it clips the completed surface to the primitive region, commits it as CURRENT, and records both the surface and region for a non-empty `result` name. The empty `feMerge` path allocates a cleared output surface and executes zero merge operations, so its output remains transparent black while its named result is still committed.
- Extended the existing `TestSVGFilterMergeAllowsNoMergeNodes` table with a case where all merge nodes are excluded by conditional processing, the empty merge is stored as `result="empty"`, and a following `feOffset` consumes that result. The expected rendered pixel remains transparent.
- This is authored regression coverage, not a runtime pass. Independent renderer comparison remains pending.
- **Evidence state:** source-path audit and test authored; execution pending. Not Accepted.


## L2171 — empty feMerge explicit primitive-subregion cases

- Audited `svgFilterPrimitiveRegion` against Filter Effects Level 1 §9.4. When any primitive subregion component is explicit, omitted components inherit the input subregion; for an empty `feMerge`, the input default is the full filter region established in L2167.
- Added `TestSVGFilterEmptyMergeExplicitPrimitiveSubregion` to the existing `filter_test.go`. It covers width-only override (remaining components inherit full filter bounds), a fully explicit region outside the filter (clipped empty), zero width, and zero height.
- No production change: source inspection shows the existing region resolver already applies these rules. Tests are authored but not executed; independent renderer parity remains pending. Not Accepted.


## L2172 — empty explicit feMerge result through downstream consumers

- Audited `svgFilterRasterInvocation.commitPrimitive`: the primitive result is clipped to its resolved region before CURRENT and named-result state advance. An empty subregion therefore commits a transparent raster together with an empty region.
- Added `TestSVGFilterEmptyMergeExplicitEmptyResultStaysTransparentDownstream` to the consolidated `filter_test.go` suite. A zero-width explicit `feMerge` named result is consumed independently by `feOffset`, `feComposite` (both operands empty), and `feBlend` (both operands empty); the final raster must remain transparent.
- No production change. Tests are authored but not executed; CI and independent renderer comparison remain pending. Not Accepted.


## L2173 — multi-input empty named-result region union

- Audited `filterPrimitiveInputRegion` for `feBlend`, `feComposite`, and `feDisplacementMap`. Defined empty named results remain empty; multi-input primitive bounds are the union of the referenced operand regions, clipped to the filter region.
- Added grouped table-driven coverage in the existing `filter_test.go`: all-empty operands for all three primitive families, mixed empty/non-empty operands, and omitted `in2` defaulting to `SourceGraphic` (full filter region).
- No production change. Tests are authored but not executed; independent renderer parity and CI acceptance remain pending.

## L2174 — skewed objectBoundingBox partial defaults

- Added one grouped regression in `filter_test.go` for an explicit normalized x with y/width/height inherited under an outer x-skew.
- Kept existing transform tests in the same test file; no additional test file created.
- Pending execution/CI. L2175 will target transformed defaults plus filter-region clipping and non-zero origins.


## L2175 — transformed defaults and filter clipping

- Added a regression combining skewed objectBoundingBox mapping, input-subregion clipping before inverse mapping, and final filter-region clipping after forward mapping.
- Corrected L2174's independently calculated inverse bounds and expected rectangle; prior values were authored but never executed.
- Next L2176: fractional edge rounding at negative/non-zero viewport origins, preserving half-open rectangle semantics.


## Geometry review corrections

- Corrected L2173 quarter-turn expected bounds to `(72,34)-(79,46)` after tracking the swapped normalized axes through rotation.
- Corrected L2174 skew expected bounds to `(55,25)-(70,30)` using all inverse-mapped corners.
- Corrected L2175 explanatory pre-clip maximum x to 72; final clipped expectation remains `(56,26)-(70,29)`.
- Treat these tests as authored only until a runnable local/CI test result and independent renderer comparison are available.


## L2174–L2175 matrix-origin correction

- Include the target object bounding-box origin in the skew transform composition. Correct mapping: `x=10+40u+20v`, `y=20+20v`.
- Corrected L2174 and L2175 expected rectangles to `(35,25)-(60,30)` and `(50,26)-(52,29)` respectively.
- Do not add more hand-derived transform regressions until the queued CI can run or an executable local test environment is available; prioritize validating the existing cases first.


## Authoritative L2174–L2175 mapping correction

- The outer x-skew adds y to x. The correct composed map is `x=30+40u+20v`, `y=20+20v`; previous notes that used x-origin 10 omitted the skew contribution from the target bbox y-origin.
- Restored L2174 expected bounds to `(55,25)-(80,30)` and L2175 final clipped bounds to `(56,26)-(70,29)`.
- Do not mark either as verified until tests execute successfully.


## L2176 — validation gate before more geometry cases

- Audited the current implementation and existing tests instead of adding another overlapping case.
- Confirmed the intended order in code: clip input to filter/viewport, inverse-map all four corners, fill omitted x/y/width/height independently, forward-map all four output corners, outward-round and clip.
- Existing tests cover the affine inverse helper's axis-aligned/rotation/skew/singular paths and related negative/fractional transformed filter bounds.
- L2173–L2175 are still unexecuted. Next milestone is test execution, not further speculative expected rectangles.

### L2177 — CI compile-blocker remediation and validation gate

- Inspected a completed GitHub Actions run and recovered the actual compiler/test diagnostics rather than treating the failure as a runner-only issue.
- Fixed malformed declaration separation and CSS parser character literals in `engine.go`; fixed a joined assertion in the existing `background_test.go`; corrected `cmd/pngdiff` to report undecodable input as “not PNG”, matching its CLI contract and regression test.
- All fixes were committed directly to `main`; no new test files were created. The repository still has only the `main` branch.
- **Progress:** failure diagnosis 100%; source corrections committed 100%; local gofmt/test/vet 0% (not available in this execution); GitHub Actions for the three repair commits queued; protocol acceptance 0%.
- **Next L2178:** inspect the newest Actions run and fix any remaining compile/test/vet failures. Once CI executes, run the consolidated Filter subregion cases L2172–L2175, then full tests/vet/race and independent renderer comparisons. Do not advance to more speculative geometry cases until these gates are evidenced.


### L2179 — reject explicitly empty SVG lighting numeric attributes

- Found a parser conformance gap: the shared lighting-number parser treated a present-but-empty/whitespace numeric attribute as if the attribute were omitted, incorrectly applying the default value.
- Corrected presence handling for lighting numeric attributes, kernelUnitLength, and limitingConeAngle: defaults now apply only when the attribute is absent; explicitly empty values are rejected.
- Added grouped negative regressions to the existing filter_test.go; no new test file was created.
- **Progress:** source correction 100%; regression cases authored 100%; local execution 0% (Go test execution unavailable in this environment); CI execution pending; protocol acceptance pending successful test and independent conformance validation.
- **Next:** verify the new commit's CI, then continue the Filter Effects attribute/value audit without duplicating existing cases.


### L2180 — distinguish omitted and explicitly empty deviation attributes

- Extended the Lighting presence/empty-value audit to the shared SVG filter deviation attributes used by Gaussian Blur, Drop Shadow, and Morphology.
- Added an attribute-aware parser: omitted attributes retain their zero defaults, while explicitly empty or whitespace-only attributes are rejected. The low-level number-pair parser remains unchanged for compatibility with its direct contract/tests.
- Applied the same presence distinction to feConvolveMatrix kernelUnitLength: omission defaults to (1,1), explicit empty is rejected.
- Added focused cases to the existing filter_test.go; no new test file created.
- **Progress:** source changes committed once merged to main; regression cases authored; local execution pending; CI and conformance acceptance pending.
- **Next:** inspect latest CI queue and continue attribute-specific presence/default audits for remaining Filter Effects primitives.


### L2181 — reject explicitly empty feConvolveMatrix scalar and enum attributes

- Continued the presence/default audit in the existing feConvolveMatrix parser.
- Omitted order/divisor/bias/targetX/targetY/edgeMode/preserveAlpha continue to use their defaults; explicitly empty or whitespace-only values are now rejected instead of silently falling back.
- Added seven malformed-attribute integration regressions to the existing filter_test.go; no new test file created.
- **Progress:** parser correction and regression cases committed; execution pending; CI pending; normative acceptance pending.
- **Next:** audit feTurbulence and displacement-map numeric/enum attributes for the same omitted-versus-empty distinction.


### L2181 follow-up — restore parser source after commit assembly

- Post-commit source inspection caught an accidental comment opener before parseConvolveMatrix. Removed it immediately in a follow-up commit; the prior commit must be treated as a transient broken revision, not accepted.
- CI for the transient revision is queued and cannot validate the corrected head; validate the follow-up head instead.


### L2182 — reject explicitly empty turbulence and displacement-map attributes

- Made feTurbulence presence-aware for baseFrequency, numOctaves, seed, type, and stitchTiles. Defaults apply only when omitted; explicit empty/whitespace values are rejected.
- Made feDisplacementMap presence-aware for scale and both channel selectors. Omitted selectors still default to A; explicitly empty selectors are rejected.
- Added eight malformed-value integration regressions to the existing filter_test.go; no test files added.
- **Progress:** source and regression updates committed; test execution pending; CI pending; normative conformance acceptance pending.
- **Next:** continue the same audit across remaining Filter Effects primitives, then perform a whole-pipeline consistency review and full validation when Actions runners execute.


### L2183 — presence-aware numeric and enum validation across filter primitives

- Added an attribute-aware numeric parser for filter primitives; omitted dx/dy retain their defaults while explicit empty values fail consistently in validation, rendering, and region analysis callsites.
- Applied it to feOffset, feDropShadow, displacement scale, and feComponentTransfer numeric parameters.
- feComponentTransfer function type now defaults to identity only when omitted; explicit empty type is rejected.
- Arithmetic feComposite coefficients now distinguish omitted (zero) from explicitly empty (invalid), retaining the lower-level parser contract.
- Added regression cases to existing filter_test.go; no test file added.
- **Progress:** parser and regression changes committed; execution pending; CI pending; conformance acceptance pending.
- **Next:** verify all changed callsites and audit blend/composite/color-matrix enum defaults, then run full tests when CI becomes available.


### L2183 follow-up — correct enum validation receiver and extend regression coverage

- Corrected the feColorMatrix preflight check to read attributes from its primitive node (the first source review caught an incorrect receiver before validation could be accepted).
- Added explicit-empty regressions for feColorMatrix type, feComposite operator, and arithmetic k1.
- This follow-up supersedes the intermediate L2183 source revision; tests remain unexecuted pending available runners.

- **Additional pipeline consistency:** Drop-shadow transform normalization now uses the same presence-aware dx/dy parser before rewriting transformed attributes, preventing explicit empty source values from being normalized into valid defaults ahead of preflight.


### L2184 — reject explicitly empty Filter Effects enumerated modes

- Added a shared presence-aware enum parser: defaults apply only when an attribute is omitted; explicit empty/whitespace values fail.
- Applied it to feMorphology operator (default erode) and feBlend mode (default normal) in both preflight and rendering paths.
- Added explicit-empty and whitespace-only regression coverage to existing filter_test.go; no new test file.
- **Progress:** implementation and static source review committed; test execution pending; CI pending; normative conformance acceptance pending.
- **Next:** continue attribute-presence audit for flood-color/flood-opacity and remaining filter primitive attributes; then validate parser/render consistency across all filter paths.

### L2185 — Filter Effects verification-first gate (2026-12-19)

- Reconciled the latest `main` commits through `74b7950b`: L2181–L2184 cover omitted-versus-explicitly-empty parsing for `feConvolveMatrix`, `feTurbulence`, `feDisplacementMap`, shared filter numeric parameters, `feComponentTransfer`, `feColorMatrix`, `feComposite`, `feMorphology`, and `feBlend`.
- No test result is inferred from authored regressions. GitHub Actions Go run #17301 (`50508034523`) for `74b7950b` is `queued`; its `test` job has no steps or diagnostics yet. Combined commit status currently reports no completed checks.
- **Gate:** do not extend the same parser matrix with speculative cases until this head executes. Once a runner starts, inspect both `go test ./...` and `go vet ./...`; fix compiler/test/vet diagnostics on `main`, then re-run the corrected head.
- **Next implementation audit:** inspect remaining Filter Effects presentation/computed-value attributes (`flood-color`, `flood-opacity`, color-interpolation, and primitive-specific enumerations) for consistent omitted/empty/invalid handling across preflight, render, and region analysis. Add only distinct normative gaps to the existing `filter_test.go`.
- **Status:** source commits L2181–L2184 present; runtime verification pending; SVG protocol acceptance remains open.

### L2186 — empty Filter Effects flood presentation attributes

- Audited `computedSVGFilterFloodColor` and `computedSVGFilterFloodOpacity` against the shared CSS cascade resolvers. Explicit empty/whitespace presentation hints are rejected as invalid declarations and resolve to the properties' initial values; valid percentages remain supported for flood opacity.
- Added four grouped public-`Render` cases to existing `filter_test.go`: empty and whitespace `flood-color` resolve to opaque black; empty and whitespace `flood-opacity` resolve to full opacity for red.
- No new test file. **Status:** test authored; runtime execution and independent renderer comparison pending. CI runs #17301/#17304 were queued with no steps; re-check after this commit.
- **Next:** audit primitive-specific enumerated attributes and compare preflight/render/region handling; do not mark protocol coverage accepted until CI and independent renderer evidence exist.
### L2187 — Filter Effects enum/presence consistency audit

- Re-audited `feTurbulence` (`baseFrequency`, `numOctaves`, `seed`, `type`, `stitchTiles`), `feConvolveMatrix` (`order`, numeric parameters, `edgeMode`, `preserveAlpha`), and shared enum parsing. Explicitly empty values are rejected where required; omitted values retain their documented defaults. `feBlend` and `feMorphology` use the shared presence-aware enum parser in both preflight and raster execution.
- No new source change was justified by this inspection; avoid duplicating existing regressions. Existing `filter_test.go` already groups empty/invalid parameter coverage for these primitives.
- CI run #17308 (`50508536821`) targets the current documentation head `30418fe9`, but its `test` job remains `queued` with no steps. This run includes the L2186 source test commit in its ancestry; no test result is available.
- **Status:** audit completed at source-inspection level; runtime/vet and independent renderer verification remain pending. No conformance acceptance.
### L2188 — Component transfer empty-table semantics

- Corrected `feComponentTransfer`: an omitted/empty `tableValues` list for `type="table"` is an identity function, as specified by Filter Effects; an omitted/empty list for `type="discrete"` is rejected because a discrete step function requires at least one entry.
- Added the missing parser guard and grouped tests in `filter_test.go`. Removed stale public-render invalid cases that treated `type="table"` with omitted `tableValues` as invalid. Added parser regressions for omitted, empty, and whitespace-only discrete tables and the valid empty table identity case.
- Normative reference: W3C Filter Effects Module Level 1, transfer-function definitions: https://www.w3.org/TR/filter-effects/#element-attrdef-fecomponenttransfer-tablevalues
- **Status:** implementation and regression cases committed; execution and independent renderer comparison pending. CI has not produced a run for the latest source/test commits, and earlier run #17308 remained queued.
### L2189 — Duplicate feComponentTransfer channel conformance

- Cross-checked the duplicate-channel rule against Filter Effects §9.7: when multiple transfer-function elements of the same channel occur, the last occurrence is used. `parseComponentTransfer` already implements document-order overwrite and a dedicated render regression verifies the last function wins.
- Removed a contradictory case from `TestSVGFilterComponentTransferRejectsInvalidFunctions` that incorrectly expected two valid `feFuncR` elements to make rendering fail. The accepted duplicate behavior remains covered by `TestRenderComponentTransferDefaultsAndLastDuplicateWin` in the same `filter_test.go`.
- This is a test-suite consistency correction; no production-code behavior changed. Runtime execution remains pending because GitHub Actions has not yielded an executable run for recent commits.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fecomponenttransfer-type
- **Status:** contradictory test removed; duplicate-last-wins regression retained; execution pending.
### L2190 — Lighting kernelUnitLength non-positive fallback

- Corrected `feDiffuseLighting` and `feSpecularLighting` parsing: each zero or negative `kernelUnitLength` component now falls back to the implementation default sampling interval (`1`) instead of rejecting the primitive. Positive values on the other axis are preserved.
- Added `parseSVGFilterLightingKernelUnitLength` so lighting follows Filter Effects §9.10 semantics without changing the shared `parseFilterDeviation` behavior used by other primitives.
- Added consolidated parser regressions for zero/negative scalar and mixed-axis values across both lighting primitives in `filter_test.go`; removed the obsolete expectation that zero is invalid. Empty/malformed values remain invalid.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fediffuselighting-kernelunitlength
- **Status:** implementation and regression tests committed; Go execution and independent renderer comparison pending.
### L2191 — Signed lighting surfaceScale support

- W3C Filter Effects defines `surfaceScale` as an unrestricted `<number>` (height scale), unlike `diffuseConstant` and `specularConstant`, which are explicitly constrained to non-negative values. Removed the unsupported non-negative restriction from both lighting parsers and sampling/height-map validation paths.
- Signed values now flow into the surface height and normal calculations for both `feDiffuseLighting` and `feSpecularLighting`; non-finite values remain rejected. Added parser and render-path regression tests for negative values, and changed invalid-sampling tests to use NaN.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fediffuselighting-surfacescale and https://www.w3.org/TR/filter-effects/#element-attrdef-fespecularlighting-surfacescale
- **Status:** implementation and regression tests committed; Go execution and independent renderer comparison pending.
### L2192 — Spot-light focus exponent follows SVG `<number>` semantics

- W3C Filter Effects distinguishes `feSpotLight.specularExponent` (spot-beam focus) from `feSpecularLighting.specularExponent` (surface highlight exponent). The former is defined as `<number>` and is not constrained to the latter's 1–128 interval.
- Removed the inappropriate 1–128 restriction from spot-light parsing and runtime validation; finite numeric values now feed the normative `pow((-L·S), exponent)` attenuation. The separate `feSpecularLighting` 1–128 constraint remains unchanged.
- Added parser cases for 0, fractional, greater-than-128, and negative finite values, plus direct attenuation formula checks.
- **Status:** implementation and regression tests committed; runtime and browser parity checks pending.

## L2193 — Negative SpotLight focus exponent overflow saturation

- SVG Filter Effects defines `feSpotLight.specularExponent` as an unrestricted `<number>`; negative finite exponents are valid and control focus through the power function.
- Static review found that a valid negative exponent could make `math.Pow` overflow to positive infinity. The specular-lighting renderer treated non-finite highlight as invalid and skipped the pixel, incorrectly producing transparency instead of saturated light.
- Clamped focus factors at a finite headroom bound derived from the implementation's maximum lighting coefficient and the 16-sample cone integration budget. This prevents overflow in later multiplication and cone accumulation; final channel conversion saturates values beyond the output range.
- Added a grouped helper regression for exponent `-1e6` and end-to-end diffuse/specular lighting regressions that require the off-axis highlight to saturate to opaque white. Extended the existing `filter_test.go`; no new test file.
- **Evidence state:** implementation committed in `2ed2167`; regression tests committed in `aa7148d`. Formatting, compilation, focused/full tests, vet, and independent renderer comparison remain unexecuted; Not Accepted.

## L2194 — SpotLight perpendicular boundary follows the focus power

- Filter Effects defines the spot-light direction through `pow((-L·S), specularExponent)` and suppresses light when `L·S` is positive. The exact perpendicular case (`L·S == 0`) is therefore not the same as the strictly outside-axis case.
- The renderer stores `-L·S` as `cosine`; its previous `cosine <= 0` guard discarded the equality case before applying the exponent. Changed the guard to `cosine < 0`, allowing the power function to determine the zero-base result for negative, zero, and positive exponents.
- Added grouped regressions for `0^(-1)` overflow saturation, `0^0`, and `0^2` through the existing `filter_test.go`; no new test file.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fespotlight-limitingconeangle
- **Evidence state:** source commit `b586b9f`; regression commit `f77c725`. Formatting, compilation, focused/full tests, vet, and independent renderer comparison remain pending; Not Accepted.

## L2195 — Exact 90-degree SpotLight cone threshold

- Filter Effects §9.10 excludes light when `-L·S < cos(limitingConeAngle)`; the cone boundary itself is inclusive.
- Binary floating-point `cos(π/2)` is a small positive residue, while the exact mathematical threshold at 90° is zero. Comparing a perpendicular sample against the raw result incorrectly rejects the inclusive boundary.
- Normalize only the exact `limitingConeAngle == 90` case to a zero threshold. Avoid a broad epsilon: it can admit genuinely outside samples for narrow cones.
- The existing `filter_test.go` regression checks the perpendicular 90° boundary and confirms a slightly off-axis sample remains excluded by a zero-degree cone. No new test file.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fespotlight-specularexponent
- **Evidence state:** initial implementation `f5395f8` and regression `0b4c472` were refined by `b50ab4b` (exact right-angle normalization) and `849ea11` (narrow-cone regression). Formatting, compilation, focused/full tests, vet, and independent renderer comparison remain pending; Not Accepted.

## L2196 — Inclusive zero-degree SpotLight axis under normalization rounding

- A zero-degree limiting cone includes the exact spotlight axis. The renderer independently normalizes the light-to-target and light-to-surface vectors before comparing their dot product with the cone threshold of 1.
- Independently normalized but exactly collinear vectors can produce a dot product a few ULPs below 1, causing the exact axis to be rejected. For the exact zero-degree case only, lower the threshold by four representable steps toward zero; nonzero narrow cones retain their strict cosine threshold.
- Added a grouped regression using collinear vectors with different magnitudes whose normalized dot product rounds below 1. Increased the outside-axis sample from an angular offset below reliable double precision to a clearly distinguishable small offset, so the regression tests actual outside-cone rejection rather than rounding noise.
- Existing test file `filter_test.go` only; no new file.
- Normative reference: https://www.w3.org/TR/filter-effects/#element-attrdef-fespotlight-limitingconeangle
- **Evidence state:** implementation commit `28c7ef6`; regression commit `33063fa`, with test declaration correction `6da3078`. Formatting, compilation, focused/full tests, vet, and independent renderer comparison remain pending; Not Accepted.

## L2197 — Unrestricted finite `feDistantLight.elevation` and safe angle reduction

- SVG 1.1 §15.8.2 defines `elevation` as `<number>` and describes its direction meaning without imposing a `[-90°, 90°]` validity range. The distant-light vector formula uses `cos(elevation)` and `sin(elevation)`, so finite values outside that interval still define directions.
- Removed the parser's non-normative `[-90, 90]` rejection and the duplicate range check in `svgFilterDistantLightDirection`.
- Reduce finite azimuth and elevation degrees modulo 360 before conversion to radians. The parser exempts these two periodic angles from the generic 1e6 spatial-lighting numeric safety cap; non-finite SVG number syntax remains rejected. This preserves the trigonometric direction while preventing multiplication of very large finite values by π from overflowing before division by 180.
- Grouped regressions now accept parser values `-120`, `120`, `450`, and `1e308`; direction tests compare values outside the canonical hemisphere with their periodic equivalents and verify that huge finite angles produce a finite unit vector. The invalid-content test still rejects a non-finite `NaN` elevation.
- Existing files only: `filter_lighting_parse.go`, `filter_lighting_geometry.go`, and `filter_test.go`.
- Normative reference: https://www.w3.org/TR/SVG11/single-page.html (section 15.8.2); direction formula: https://www.w3.org/TR/filter-effects/#element-attrdef-fedistantlight-elevation
- **Evidence state:** implementation commits `7b8eda`, `46a2697`, `f5638c2`, `6fd29f9`; grouped test commits `d7d3acb`, `9760b5b`, `146fc60`, `b60df75`. Standalone Go 1.23.2 math smoke-check confirmed the trigonometric directions and large-angle finite unit vector. Full package formatting, compilation, focused/full tests, vet, and independent renderer comparison remain pending; Not Accepted.

## L2198 — Unrestricted finite SpotLight focus exponent parsing

- SVG 1.1 §15.8.4 defines `feSpotLight.specularExponent` as `<number>` with initial value 1 and no 1e6 spatial-coordinate range. It is distinct from `feSpecularLighting.specularExponent`, whose separate 1–128 restriction remains enforced.
- The shared lighting-number parser previously applied `maxSVGFilterLightCoordinate = 1e6` to every light attribute, unintentionally rejecting finite Spotlight focus exponents above that cap even though the attenuation helper already handles extreme negative exponents by saturating to a finite safe factor.
- Exempt only `feSpotLight.specularExponent` from the coordinate cap; continue rejecting non-finite SVG numbers and keep coordinate/position limits unchanged.
- Grouped tests accept positive and negative `1e308` exponents, check the finite saturated attenuation result for `-1e308`, and exercise both diffuse and specular render paths with that exponent. Existing `feSpecularLighting` 1–128 validation remains covered.
- Existing files only: `filter_lighting_parse.go` and `filter_test.go`; no new test file.
- Normative reference: https://www.w3.org/TR/SVG11/single-page.html (section 15.8.4).
- **Evidence state:** implementation commit `483e362`; grouped regression commit `42610e4`. Standalone Go 1.23.2 math smoke-check confirms `math.Pow(0.707..., -1e308)` overflows to +Inf and is clamped to the finite safety factor. Full package formatting, compilation, focused/full tests, vet, and independent renderer comparison remain pending; Not Accepted.


## L2199 — Unrestricted finite diffuse/specular lighting constants

- SVG 1.1 defines `diffuseConstant` and `specularConstant` as non-negative numbers without a 1e6 upper bound. The generic lighting-number parser incorrectly applied the spatial light-coordinate cap to both.
- Exempt only `feDiffuseLighting.diffuseConstant` and `feSpecularLighting.specularConstant` from that coordinate cap. Existing non-negative validation and finite-number parsing remain in force.
- The specular renderer previously discarded any non-finite highlight intermediate. A large finite coefficient can legitimately overflow the intermediate to positive infinity, which should saturate the output rather than turn it transparent. Keep NaN and non-positive values invalid, but allow positive infinity to flow through the existing `min(1, ...)` color saturation.
- Added grouped parser regressions for both constants at `1e308` in existing `filter_test.go`. A grouped pixel-level regression now drives the extreme finite specular coefficient through the existing negative-SpotLight-exponent render path and asserts saturated opaque white. gofmt, compile, focused/full tests, vet, and independent renderer comparison remain pending.
- Normative references: https://www.w3.org/TR/SVG11/filters.html#FilterPrimitiveAttributes and https://www.w3.org/TR/SVG11/filters.html#feSpecularLightingElement.
- **Evidence state:** implementation and parser regression commit `5092bb9`; Not Accepted pending runtime validation.


## L2200 — Unrestricted finite lighting surfaceScale

- SVG 1.1 defines `surfaceScale` as a `<number>` without a non-negative restriction or an upper bound. The shared lighting-number parser incorrectly imposed the generic 1e6 spatial safety cap.
- Exempt `surfaceScale` on both `feDiffuseLighting` and `feSpecularLighting` from that cap; finite-number validation remains in force and negative values remain accepted.
- Surface-normal gradients previously multiplied by `surfaceScale` before normalization, which can overflow for large finite values. Added a scale-aware normal path that divides the complete candidate normal by `max(1, |surfaceScale|)` before normalization, preserving direction for positive, zero, negative, and extreme finite scales.
- Added grouped parser cases for `-1e308`, `0`, and `1e308`, plus normal-vector regressions for both signs of the extreme value. Tests remain in `filter_test.go`.
- **Evidence state:** implementation and regressions committed as `2353b10`, `f00026a`, `998573e`; gofmt, compile, focused/full tests, vet, and independent renderer comparison remain pending.
- Normative reference: https://www.w3.org/TR/SVG11/filters.html#FilterPrimitiveAttributes and https://www.w3.org/TR/SVG11/filters.html#feDiffuseLightingElement.


## L2201 — Unrestricted finite PointLight and SpotLight coordinates

- SVG 1.1 defines PointLight `x/y/z` and SpotLight `x/y/z/pointsAtX/pointsAtY/pointsAtZ` as `<number>` coordinates with no 1e6 upper/lower bound.
- Removed the generic coordinate safety cap for those exact light-source attributes. Finite-number parsing remains; non-finite lexical values are still rejected.
- Existing vector-direction math scales coordinates before subtraction and normalizes the delta, so large finite coordinates can produce a finite direction even when the true distance exceeds float64 and is represented as +Inf. That distance is not used as a rejection condition in the lighting direction path.
- Added grouped parser regressions for all PointLight/SpotLight coordinate attributes at ±1e308, plus point/spot direction regressions. Tests remain in `filter_test.go`.
- Runtime transform overflow remains a separate representability boundary: an affine transform whose mathematically transformed coordinate exceeds float64 cannot be represented and is rejected by existing finite-position validation.
- **Evidence state:** parser and regression implementation committed as `9d5fe60`, `8b1e95a`; gofmt, compile, focused/full tests, vet, and independent renderer comparison remain pending.
- Normative reference: https://www.w3.org/TR/SVG11/filters.html#fePointLightElement and https://www.w3.org/TR/SVG11/filters.html#feSpotLightElement.


## L2213 — Sheared anisotropic Sobel boundary regression

- Added TestSVGFilterLightingShearedAnisotropicSobelAtAllImageEdges in the existing filter_test.go. The fixture uses a non-zero-origin planar alpha field, a non-orthogonal affine shear, and unequal fractional kernelUnitX/kernelUnitY; every pixel, including edges and corners, must recover the independently derived plane normal.
- The alpha ramp stays within the 8-bit range, avoiding wraparound as a false source of edge error.
- This is a regression probe, not a confirmed production defect. Device-edge coefficient selection versus transformed sample support must be judged by execution and independent reference comparison before changing the normative axis-aligned tables.
- **Evidence state:** authored/committed; gofmt, focused execution, full go test ./..., go vet ./..., CI, and independent renderer comparison remain pending. Not Accepted.


## L2214 — Affine Sobel edge-support audit finding (diagnostic only)

- A standalone numerical model of the current Go algorithm's documented sampling and coefficient selection was evaluated against the L2212 quarter-turn planar alpha fixture. It predicts a boundary-normal mismatch because device-space edge classification does not rotate with the transformed user-space kernel axes.
- This is a diagnostic reproduction, not a Go test run, CI result, or independent browser-renderer comparison. L2212/L2213 remain unaccepted until actual execution.
- The candidate correction must derive boundary support from transformed sample positions while preserving normative SVG 1.1 coefficient tables for identity/axis-aligned cases. Validate rotation, shear, reflection, corners, and anisotropic kernel units before changing production code.
- **Evidence state:** static numerical audit only; implementation 0%; Go execution, vet, CI, independent renderer comparison pending. Not Accepted.


## L2227 — Lighting implicit kernel-grid resampling requirement

- SVG 1.1 Second Edition §15.14 states that `kernelUnitLength` establishes an implicit pixel grid in filter-effects coordinates. If that grid does not match the filter image grid, the input is temporarily rescaled to the kernel grid, Sobel is applied there, and the result is resampled back; bilinear or bicubic interpolation is recommended for high-quality viewers.
- The current implementation directly samples transformed offsets in the device raster and chooses Sobel support tables from device-space edge flags. This does not establish equivalence to the normative resampling pipeline for arbitrary affine transforms.
- A static numerical mirror of the current algorithm on the L2218 quarter-turn constant-alpha fixture yields a non-zero derivative at the top-left device corner. This is diagnostic evidence only; no Go test or CI result is claimed.
- A table-index rotation is insufficient for shear and fractional anisotropic support. Track the full resample → kernel-grid Sobel → resample-back path as L8 in `FILTER_LIGHTING_PLAN.md`.
- **Evidence state:** normative requirement audited; diagnostic model completed; production correction, Go execution, and independent renderer comparison remain open.
- Normative reference: https://www.w3.org/TR/SVG11/filters.html#feDiffuseLighting


## L2228 — Lighting L8 coordinate-space design checkpoint

- Existing lighting dispatch already composes primitive-unit-to-device mapping with the active device-to-filterRes mapping using `svgFilterRasterMatrix`. The future kernel-grid implementation should reuse this mapping rather than create an unrelated transform path.
- Keep `kernelUnitLength` spacing in primitive units distinct from `filterRes` intermediate raster density.
- Required algorithm: resample input alpha from active filter raster to a separate primitive-unit kernel lattice; classify Sobel edge/corner support in that lattice; apply the normative tables; resample the lighting field back to the active raster before existing clipping/composition.
- The lattice origin and pixel-center alignment for fractional filter-region origins, affine parallelogram support, and the exact boundary used for Sobel edge classification remain open questions. These require targeted fixtures and independent renderer observations; do not guess.
- **Evidence state:** transform plumbing audited; coordinate contract documented; no production implementation or runtime acceptance claimed.
- Normative reference: SVG 1.1 Second Edition §15.14, which specifies implicit pixel grid, temporary input resampling, Sobel execution on the resampled image, and resampling back.


## L2229 — Lighting omitted kernelUnitLength and filterRes interaction

- The current lighting parser defaults omitted `kernelUnitLength` to scalar values `1,1` and does not preserve whether the attribute was supplied.
- SVG 1.1 §15.13 states that omitted `kernelUnitLength` defaults to one pixel in the offscreen bitmap (pixel-based coordinate system). §15.14 describes Lighting's implicit pixel grid and Sobel deltas as determined by explicit or implicit `kernelUnitLength`.
- When explicit `filterRes` changes the offscreen pixel density, one offscreen pixel is not necessarily one primitive unit. Resolve the omitted default at filter invocation time from the active raster mapping.
- General affine transforms require separate modeling of the raster-aligned default sampling lattice and the coordinate transform used for surface normals; two scalar spacings alone are insufficient.
- **Evidence state:** source discrepancy identified; correction and runtime acceptance remain open. Preserve the explicit/implicit attribute distinction in the next implementation step.
- Normative reference: https://www.w3.org/TR/SVG11/filters.html#feDiffuseLighting and https://www.w3.org/TR/SVG11/filters.html#feConvolveMatrix


## L2230 — Correct Lighting default interpretation and preserve explicit-axis state

- Correction to L2229: SVG 1.1 §15.13's exact one-pixel offscreen default statement concerns feConvolveMatrix. Lighting §15.14 instead describes omitted dx/dy as very small deltas and notes that implementations may use one intermediate offscreen pixel. This is not a mandatory fixed primitive-unit spacing.
- Production parser now preserves kernelUnitXSpecified and kernelUnitYSpecified independently. Only positive explicit axis values set the corresponding flag; omitted/non-positive axes remain implicit while retaining the existing numeric placeholder until invocation-time resolution is implemented.
- Grouped parser regressions were added to filter_test.go; no test file proliferation.
- Runtime sampling behavior is unchanged; implicit spacing resolution, resampling, Go execution, and independent-renderer acceptance remain open.
- Normative references: SVG 1.1 Second Edition §§15.13–15.14.


## L2231 — Lighting kernelUnitLength rejects zero and negative values

- SVG 1.1 Second Edition §15.14 explicitly defines a negative or zero kernelUnitLength value as an error for Lighting.
- The previous parser fallback to 1 for non-positive components was non-conforming. Parser now rejects zero/negative x or y values for both diffuse and specular lighting.
- Omitted attribute remains distinct from supplied values and retains implicit sampling state. Positive explicit values retain independent X/Y specified flags.
- Existing grouped tests in filter_test.go cover zero/negative scalar and per-axis values for both lighting primitives.
- Runtime implicit-grid mapping/resampling remains unimplemented.


### L2202 — feColorMatrix linearRGB extended-input path review

The current implementation evaluates the 4x5 matrix in float64 in the selected interpolation space, with clamping only after each output row. This preserves valid extended RGB values from arithmetic composite inputs until matrix evaluation. The helper and its regression were formatting-normalized in existing files; this is not new normative coverage. Source review is complete, but formatting execution, Go tests, vet/race, and independent-renderer evidence remain pending. Commits: b84344703f66bbd95d6f802ebc04d842bc304e70, f330b2ef8c145a783fe8e6b012832fba074573f8.


### L2202 — linearRGB matrix regression expected-value correction

The authored extended-input fixture represents unassociated sRGB red 2. Applying the sRGB transfer curve, the 0.2 matrix coefficient, the inverse transfer curve, and alpha premultiplication yields a red byte of 64, not 43. The expected value was corrected in filter_test.go (commit 567dc2502b16ee7dcfe419db3622364ee43cc789). This is arithmetic review only; execution and independent renderer verification remain pending.


## L2232 — Supersede stale Lighting lattice implementation status

- This entry corrects the earlier L2228 and L2231 statements that the production implicit-grid resampling pipeline was not implemented. Those statements were accurate at their historical checkpoint but are no longer current.
- Current production dispatch in `filter.go` routes both `feDiffuseLighting` and `feSpecularLighting` through `newSVGFilterLightingSamplingLattice` and `renderSVGFilterLightingLatticeInternal`.
- The shared path in `filter_lighting_geometry.go` and `filter_lighting_render.go` includes input alpha resampling, affine lattice coordinate mapping, Sobel evaluation on lattice neighbors, inverse-transpose normal mapping, device-space light/surface coordinates, SpotLight lattice sub-sampling, and output resampling to the active raster.
- Omitted `kernelUnitLength` axes currently resolve to one active raster-pixel step along each transformed primitive-unit basis vector. The effective transform includes the filterRes raster mapping. Explicit positive axis values remain primitive-unit distances; parser state distinguishes explicit from omitted axes.
- SVG 1.1 §15.14 allows implementations to use one intermediate offscreen pixel for the implicit sampling interval. The exact pixel-center/origin convention, affine edge/corner behavior, and output interpolation parity still require independent-renderer comparison. Implementation presence is not equivalent to conformance acceptance.
- Existing consolidated `filter_test.go` cases cover implicit/equivalent-explicit spacing under affine transforms and anisotropic filterRes, explicit-unit preservation, lattice pixel centers, Sobel edge/corner support, negative/fractional origins, SpotLight subpixel sampling, and transactional resampling failures. These cases are authored but not runtime-verified.
- **Evidence state:** production integration confirmed by source inspection; regression inventory confirmed; Go test/vet/race execution and independent-renderer comparison unverified; Lighting acceptance open.


## L2233 — SVG 1.1 omitted Lighting kernelUnitLength and offscreen grid

- SVG 1.1 Second Edition §15.14 says that when `kernelUnitLength` is omitted, `dx` and `dy` should be very small relative to the sample position; it says this might in some cases be implemented as one pixel in the intermediate offscreen bitmap. It does not mandate one universal affine lattice origin or phase for all transforms.
- The same section describes the implicit pixel grid established by `kernelUnitLength` in filter-effects coordinates and says the input is rescaled if that grid is not scaled to match `filterRes`; the 3×3 filters operate on the resampled image and the result is resampled back. High-quality interpolation is recommended, with bilinear and bicubic as examples.
- Current code resolves each omitted primitive-axis interval so its transformed basis vector has one active raster-pixel magnitude, then uses an affine lattice anchored at the first input-raster pixel center. This is a concrete implementation choice that requires independent renderer comparison under nontrivial transforms; it is not a uniquely mandated SVG 1.1 origin rule. Explicit positive `kernelUnitLength` values remain in primitive units.
- Existing tests cover resolver values, anisotropic `filterRes`, affine lattice round trips, center anchoring, Sobel edge/corner cases, and transparent-black output interpolation. They are authored but not runtime-verified.
- The exact phase/origin under fractional translations and parity under rotation/shear are not established by source inspection. Independent renderer fixtures are required before acceptance.
- **Evidence state:** normative wording cross-checked and qualified; production path present; test execution and independent-renderer comparison pending.


## L2234 — SVG 1.1 feComposite arithmetic coefficient range

- Reconciled the existing validation test against SVG 1.1 Second Edition §15.12. The `k1`–`k4` attributes are `<number>` values; the Recommendation does not impose an absolute-value limit of 16. It clamps each computed result channel to [0,1], not each coefficient.
- Removed the false-negative test case that treated `k1="17"` as invalid and extended the grouped coefficient parser grammar test to assert that a finite value of 17 is accepted.
- Kept rejection for malformed and non-finite SVG numbers. No production code limit was added.
- **Evidence state:** source/spec and test expectation reconciled; test execution and renderer comparison remain pending.


## L2235 — SVG 1.1 feComposite arithmetic channel clamp (2026-12-20)

- SVG 1.1 Second Edition §15.12 defines arithmetic per corresponding pixel channel and says the result is clamped to [0,1]. The per-primitive arithmetic formula therefore must not be replaced by a Porter–Duff RGB≤alpha clamp.
- Corrected a contradictory grouped regression that generated RGB above alpha but asserted that RGB must be clamped to alpha. The direct operator test now checks `{191,255,255,127}` for its chosen input.
- **Important scope boundary:** this establishes the component-wise output of the arithmetic primitive. It does not settle how invalid premultiplied intermediates (RGB>alpha, including nonzero RGB with zero alpha) are normalized by subsequent primitives or final output.
- A 2012 www-svg discussion records competing implementation strategies, including preserving invalid intermediate values and normalizing before further operations. It is discussion evidence, not a normative amendment. The current renderer retains extended channels between primitives; its final device compositor discards zero-alpha samples and clamps unassociated color to [0,1] when writing ordinary premultiplied output. These are implementation-stage policies pending independent browser comparisons, not a settled SVG 1.1 cross-renderer requirement.
- **Evidence state:** immediate arithmetic result contract corrected; final-device normalization and the canonical five-step arithmetic chain now have focused regressions. Intermediate behavior across all primitive classes and independent-renderer comparison remain open. Go execution pending.


## L2236 — Current execution evidence checkpoint (2026-12-20)

- Latest observed code commit on main is `310cf97d9b8cdab7532854c862eec8ece23f8919`; only `main` is present in the branch search.
- Push Actions run #17717 (ID `50533020832`) completed as `cancelled` and its jobs endpoint returned an empty list. No Go test or vet step started; no failure log exists to diagnose. This is an infrastructure execution gap, not a pass and not a reproduced code defect.
- The arithmetic coefficient parser regression, L2204 zero-alpha color-matrix preservation, L2206–L2210 intermediate propagation cases, and L46 canonical five-step chain are present in source/history but remain unexecuted according to the progress records.
- Keep normative arithmetic primitive output semantics distinct from implementation policy for invalid-premultiplied intermediate values. The latter still needs independent browser/reference-renderer observations.
- **Evidence state:** source/spec audit and authored regressions exist; gofmt execution, compilation, focused/full Go tests, vet/race, and independent-renderer parity remain unverified. No coverage percentage or acceptance status is upgraded.
- **Next:** extend the public Render arithmetic chain through feColorMatrix and feComponentTransfer in the existing `filter_test.go`, then obtain real execution and independent-renderer evidence before accepting the slice.


## L2237 — Arithmetic zero-alpha RGB revealed by ColorMatrix (2026-12-20)

- Added a public Render fixture covering `feComposite operator="arithmetic"` → `feColorMatrix` alpha replacement → `feComponentTransfer` identity. The arithmetic result has non-zero RGB and zero alpha; the matrix makes alpha opaque so preservation is observable at final output.
- Regression is grouped in `filter_test.go` as `TestSVGCompositeArithmeticColorMatrixThenComponentTransferRevealsZeroAlphaRGB` (commit `591fa881d18a19b1aa14f5a87067876884a7b410`).
- The expected opaque-red result is authored but unexecuted. No claim is made about runtime correctness or independent SVG renderer interoperability.
- **Evidence state:** implementation source review and regression authoring only; gofmt, focused/full Go tests, vet/race, and independent-renderer comparison remain pending. No acceptance percentage is increased.
- **Next:** execute this fixture and the existing arithmetic/ColorMatrix/ComponentTransfer group, then compare output in an independent renderer.


## L2238 — CI workflow and execution gate audit (2026-12-20)

- Inspected active `.github/workflows/go.yml`: main push/PR triggers and manual dispatch are declared; job runs on `ubuntu-latest`, with `go test ./...` and `go vet ./...` plus diagnostics artifact upload. Workflow concurrency explicitly sets `cancel-in-progress: false`.
- L48 code-test push run #17725 was cancelled with zero jobs. The following documentation push run #17728 was still pending with zero jobs at recheck. No Test/Vet logs exist, so there is no source-level failure to fix and no passing evidence.
- The workflow configuration inspection did not establish a repository-side cause for the runner cancellations. This session has no workflow-dispatch write action; do not imply a manual retry occurred.
- **Status:** CI execution gate blocked; arithmetic ColorMatrix/ComponentTransfer public Render fixture remains unexecuted; SVG 1.1 clause acceptance and coverage percentage unchanged.
- **Next:** obtain a real runner/job, review exact logs, and only then fix code or update acceptance. Avoid adding further unexecuted assertions until the current fixture is run.


## L2239 — Corrected arithmetic fixture and CI gate recheck (2026-12-20)

- L48 arithmetic → ColorMatrix → ComponentTransfer fixture inputs were corrected to opaque red/blue floods in commit ac4515ce05036f9b5640a81ad91f22a503118627. Final commit diff confirms unrelated fixtures were restored; the net change is confined to the intended test fixture.
- Corrected-head push run #17732 was cancelled with zero jobs; docs push #17733 was also cancelled. Recent #17725–#17733 runs show the same no-job cancellation pattern. There are no Test/Vet logs to inspect.
- **Evidence state:** source-level fixture correction only; not executed. No production-code change, no test pass, no independent-renderer parity, and no coverage percentage change.
- **Next:** unblock Actions job creation/runner execution before adding more tests; once a job exists, inspect exact Test/Vet output and repair only demonstrated failures.


## L2240 — Lighting source/test inventory (2026-12-20)

- Source dispatch and validation recognize `feDiffuseLighting` and `feSpecularLighting`, and light sources `feDistantLight`, `fePointLight`, and `feSpotLight`.
- `filter_test.go` currently contains 223 test declarations whose names identify lighting/diffuse/specular/light-source coverage. The existing single grouped test file covers parsing/defaults, alpha-derived height, color-space handling, affine transforms, surface normals, kernel units, filter/primitive regions, clip/mask composition, spotlight angular behavior, extreme finite inputs, and pipeline integration.
- **Evidence level:** implementation/source plus authored test inventory. None of the 223 declarations is counted as passing solely from its presence. Latest Actions run #17739 remains pending with zero jobs; no execution output exists. No protocol coverage percentage or acceptance state changes.
- **Next:** obtain a real Test job; execute focused lighting group and full `go test ./...`/`go vet ./...`; compare representative diffuse/specular cases with an independent SVG renderer before closing the normative clauses.


## L2241 — SVG Text chapter status and dependency boundary (2026-12-20)

- **Target-profile classification:** SVG 1.1 Chapter 10 Text is in-scope for the intended static-rendering target, but currently **unsupported**. The main renderer rejects ordinary SVG `<text>`; no accepted text-layout/rendering pipeline exists.
- Do not conflate the font-provider interfaces, the optional x/image glyph rasterizer, or XHTML text inside `foreignObject` with SVG Text chapter support. Those components do not implement SVG `<text>`, `<tspan>`, `<tref>`, or `<textPath>` semantics.
- Generic SVG character data is not retained as an ordered mixed sequence around child elements. `xml:space` declarations are retained by expanded XML name, but inherited effective whitespace processing is not yet built. The parser baseline regression in `xml_test.go` is authored but unexecuted.
- **Dependency gate:** `docs/TEXT_LAYOUT_PLAN.md` requires Pattern Phase 1 acceptance before production SVG text capture/layout/rendering. Pattern acceptance remains open pending Go execution, vet, and independent-renderer evidence. Keep all text constructs fail-closed until that gate closes.
- **Evidence status:** implementation absence/source audit confirmed; no text conformance acceptance. Do not increase the protocol coverage percentage.


## L2242 — Current-main CI runner allocation checkpoint (2026-12-20)

- Current main HEAD at inspection: `33870b08349ec1f5bb53b086302a512972ff95b6`; branch inventory contains only `main`.
- Exact-head push Actions run #17744 (ID `50534725090`) is pending. Its Jobs endpoint returns an empty list; combined commit status is pending with zero reported status checks.
- Recent runs #17735–#17743 repeatedly cancelled without exposing jobs. No Test/Vet step started and no failure log exists. This is not a source failure and not a passing result.
- The active workflow still contains Test and Vet steps and `cancel-in-progress: false`; inspection has not established a repository-side cause for runner allocation failure. No manual dispatch/retry was performed.
- **Evidence state:** branch/HEAD/workflow and run metadata inspected; Go execution, vet/race, and renderer comparison remain unverified. No protocol coverage percentage or acceptance status changes.
- **Next:** monitor exact-head Actions job allocation; when a job exists, inspect actual step logs and fix only reproduced code defects. Avoid adding unexecuted regression cases while this execution gate remains blocked.


## L2243 — Exact-main execution checkpoint and evidence reconciliation (2026-12-20)

- Current main HEAD at inspection: `ed6a0f41c14432087e4da5956e3be0940cefb5be`; branch inventory contains only `main`.
- Exact-head push Actions run #17754 (ID `50537760327`) remains `pending`; its Jobs endpoint returns an empty list and combined commit status is pending with zero reported checks.
- Recent runs #17747–#17753 completed as cancelled without exposed jobs. No Test/Vet step began and no failure log is available. This establishes neither source failure nor passing validation.
- The active workflow still declares `go test ./...` and `go vet ./...`, with `cancel-in-progress: false`. It declares `workflow_dispatch`, but the available GitHub action surface has no workflow-dispatch operation; no dispatch or retry is claimed.
- This checkpoint supersedes the earlier L2236/L2238/L2239/L2242 current-run references. Those entries remain historical evidence only.
- **Evidence state:** branch, exact-head run, jobs, commit status, and workflow configuration inspected. Go execution, vet/race, and independent-renderer comparison remain unverified. No SVG 1.1 coverage percentage or acceptance state changes.
- **Next:** wait for a real Actions job or a working Go checkout. Do not add more unexecuted regression assertions while execution is blocked; inspect exact Test/Vet logs if a job appears.


## L2244 — XML Base and external IRI reference audit (2026-12-20)

- Re-read the XML namespace/parser regressions and reference consumers at the current main HEAD. `xml:base` is retained per element (including alternate XML namespace prefixes), but the parser does not compute inherited effective base URIs; `TestParseSVGPreservesXMLBasePerElement` explicitly asserts that inheritance is not synthesized into descendants.
- Paint-server `url(...)` parsing preserves external/relative IRIs as unresolved references so SVG 2 fallback paint can apply. Local fragment resolution is separate. `<use>` bounds/rendering paths and other local-reference consumers resolve IDs from the in-document ID map; no document-base-aware URI resolver or external SVG document loader was found in the audited paths.
- This is a confirmed capability gap, not a claim that all external IRI behavior is required by the SVG 1.1 static profile. SVG 1.1 feature clauses, SVG 2 extensions, XML Base, and external-resource loading must be classified separately before assigning coverage.
- Safe implementation boundary: preserve current no-network-by-default behavior. Before adding external resolution, define an explicit base-URI input, effective `xml:base` inheritance, URI normalization/fragment handling, opt-in resource-loader contract, scheme/origin policy, byte/pixel budgets, recursion/cycle limits, and deterministic error/fallback behavior. Do not silently fetch arbitrary URLs.
- **Evidence:** source/parser/test audit only. No Go test, vet, race, or external-renderer comparison executed. No clause accepted and no coverage percentage changed.
- **Next:** design and document the URI/base-resolution contract; implement only the in-scope local/effective-base semantics first, then add opt-in external loading only if explicitly included in the target profile.


## L2245 — Exact-main CI and Pattern gate checkpoint (2026-12-20)

- Current HEAD at inspection: `abea51bb9450ec932dacf9c5122e06744b08e1c8`; only branch is `main`.
- Exact-head push Actions run #17758 (ID `50537993273`) remains pending with zero jobs; combined commit status reports zero checks. Runs #17747–#17757 are cancelled without exposed jobs. The active workflow still contains `go test ./...` and `go vet ./...`; no job log exists to diagnose.
- Pattern Phase 1 remains OPEN; Filter Effects acceptance remains pending; SVG Text remains gated. No tests/vet/race or independent renderer were executed and no SVG 1.1 100% claim is made.
- This entry supersedes earlier exact-head run references as current status; historical checkpoints remain historical.


## L2246 — URI/XML Base design checkpoint (2026-12-20)

- Current main source audit: xml:base is preserved per element, but effective base-URI inheritance is absent. Existing href and CSS url(...) consumers independently resolve local IDs; relative/external references are not loaded.
- docs/ENGINE_DESIGN.md now defines a staged, resolution-only design: optional absolute document BaseURI, inherited effective base per node, one URI-reference classifier for all consumers, exactly-once fragment decoding, and preservation of legacy standalone #id behavior when no base is supplied.
- No I/O is permitted in URI-1. External resource loading is a separate opt-in scope requiring scheme/origin, redirect, resource-count, byte/pixel, recursion, and cancellation limits. External IRI coverage must be classified by the chosen SVG profile, not automatically counted against SVG 1.1 static rendering.
- This entry records design only; no production API/resolver was implemented and no tests/vet/race/renderer comparison ran. Pattern Phase 1 remains OPEN; Filter Effects acceptance pending; SVG Text remains gated; no coverage percentage changes.
- Next: validate the design against target clauses, then implement URI-1 with regression cases grouped in existing xml_test.go and reference_test.go.


## L2247 — Exact-main Actions queue recheck (2026-12-20)

- Current inspected HEAD: `3214e58c2f628c006f619df9740d8bd8c672811b`; branch inventory contains only `main`.
- Exact-head push Actions run #17760 (ID `50538535850`) is pending. The workflow-run endpoint currently exposes zero jobs, so no Test/Vet step has started and there is no failure log to diagnose or repository error to fix from this run.
- The prior CLI module-path issue is already recorded as corrected; do not repeat that diagnosis without a new failing log.
- URI-1 remains design-only per L2246. Do not add another unexecuted source/test batch while the runner has not allocated jobs. Next: wait for an actual job result; if a job fails, inspect its step/log and fix the reproduced issue. Once Test/Vet execution is available, resume URI-1 in the existing `engine.go`, `svg2image.go`, `xml_test.go`, and `reference_test.go` files; do not create per-feature test files.
- No protocol acceptance or coverage percentage changes in this checkpoint.


## L2248 — Latest main Actions run #17761 (2026-12-20)

- Current inspected main HEAD: `0c1abbdb123cc1e6bd5347836ca21efa44ebc488`; only `main` is present.
- Exact-head push Actions run #17761 (ID `50539229919`) exists and is `pending`. A follow-up jobs query returned an empty job list; no Test/Vet step has started and no failure log is available.
- No workflow dispatch or local Go execution capability is available in this pass. Do not treat the pending run as success, failure, or a reproduced source defect.
- URI-1 remains design-only. Keep implementation/test scope unchanged until execution can be performed; then add the optional absolute `Options.BaseURI`, inherited effective `xml:base`, and shared resolution-only URI classification with tests grouped in existing XML/reference test files. Preserve no-I/O behavior and standalone fragment compatibility.
- No implementation, test execution, renderer comparison, clause acceptance, or protocol coverage percentage changes are claimed.

## L2249 — URI-1 source implementation reconciliation and exact-main CI (2026-12-20)

- Source audit supersedes the earlier L2246/L2248 design-only wording: Options.BaseURI and ErrInvalidBaseURI exist; uri.go implements document-base validation, effective xml:base inheritance, URI identity classification, and one-time fragment decoding without network or filesystem I/O.
- Grouped XML/reference regressions exist in xml_test.go and reference_test.go. Resource consumers inspected in engine.go, gradient.go, pattern.go, filter.go, and marker.go use the shared node-aware helpers; recent source fixes cover Gradient dependency discovery through use-host CSS variables and nested Pattern paint fallbacks.
- Source implementation/review: complete for the current URI-1 slice. Runtime validation, gofmt/compiler, focused/full tests, vet, race/resource-budget checks, independent browser/WPT comparison, and clause acceptance: unverified / 0%. No clause status or protocol coverage percentage is advanced.
- Exact source HEAD inspected before this ledger update: f7b312b152d2af46d1fcfd9d215c1796f4987092. Push Actions #17827 (ID 50541911973) was pending with no jobs and zero reported checks. This is an execution-capacity gap, not a passing result or a reproduced source defect.
- Next: finish the remaining repository-wide reference-consumer bypass audit; when a runner is available, execute grouped URI/Gradient/Pattern tests and full Go validation. Keep tests consolidated in existing module files; external resource loading remains disabled.


## L2250 — URI reserved-escape boundary regression and exact-main CI (2026-12-20)

- Current main HEAD at source checkpoint: `b5f4d17ae6ee60a7de7468d836351a11425a69f9`; branch inventory contains only `main`.
- Existing `reference_test.go` now additionally tests reserved escape hex-case equivalence, ensures an escaped slash is not decoded into a path separator, and preserves the distinction between an absent query and an empty query marker.
- A standalone Go 1.23.2 micro-check of the URI identity helper passed the expected equivalence matrix. This is not execution of the repository package; repository compilation, gofmt, focused/full tests, vet, race/resource checks, and independent browser/WPT comparison remain unverified.
- Exact-head Actions run #17842 (ID `50549559203`) is pending with zero jobs exposed. #17841 and #17839 were cancelled before jobs appeared. Workflow still runs `go test ./...` and `go vet ./...` (Vet with `if: always()`) and uploads diagnostics. No failure log exists; do not label this a source failure or a pass.
- No SVG 1.1 clause status or protocol coverage percentage changes. Next work returns to Filter Effects clause/primitive/attribute acceptance and concrete implementation gaps, with related tests grouped in existing module test files.


## L2251 — feColorMatrix values attribute presence semantics (2026-12-20)

- Normative basis: SVG 1.1 Second Edition §15.10 specifies defaults when `values` is not specified: identity matrix for `matrix`, 1 for `saturate`, and 0 for `hueRotate`. The implementation must preserve attribute presence rather than treating an explicit empty string as omission.
- `filter.go` now routes both validation and execution through `parseColorMatrixValuesWithPresence`; explicit empty values are rejected, while omitted values retain their type-specific defaults.
- Existing `filter_test.go` now tests helper-level presence semantics and public-Render defaults / explicit-empty rejection across all four feColorMatrix operation types. No test file was added.
- The Filter Effects gap matrix now records the already-authored grammar, numeric-domain, type, interpolation, alpha, and region coverage for feColorMatrix as Authored; unverified. This is a documentation status correction, not acceptance.
- Latest source/test HEAD before this ledger note: `c70833f3f974dc8449835dc21c47036d8d3643b1`. Exact-head Go Actions status at inspection: #17848 queued with zero jobs exposed; #17847 pending. No Test/Vet logs exist.
- Repository compilation, gofmt, focused/full tests, vet, race/resource checks, independent renderer comparison, and clause acceptance remain unverified. No protocol coverage percentage changes.


## L2252 — feComponentTransfer empty tableValues distinction (2026-12-20)

- SVG 1.1 Second Edition §15.11 defines an empty `tableValues` list for `type="table"` as identity. A `discrete` transfer uses n listed values to define n steps; an empty list cannot define a discrete step function.
- Existing parser behavior was already correct: `table` empty => identity; `discrete` empty => validation error. Three test groups in `filter_test.go` incorrectly expected both types to be identity, contradicting both the parser and another existing discrete-rejection test.
- Corrected the grouped tests only; implementation remains unchanged. No new test file.
- feComponentTransfer gap matrix now records authored coverage as Authored; unverified. Runtime test execution and independent renderer comparison remain outstanding.
- Test commit: `7b6687a453ac51f393fbea95b4d954cca8e85ddf`. Exact-head Actions #17853 was pending at initial inspection; latest exact-head status must be rechecked after documentation commits. No protocol percentage or clause acceptance changes.


## L2253 — feMorphology zero-radius result (2026-12-20)

- SVG 1.1 Second Edition §15.20 `radius`: a zero value disables the filter primitive and produces transparent black; omission is equivalent to zero.
- The renderer previously treated `radius="0"` as identity and `radius="1 0"` / `"0 1"` as one-axis morphology. This was inconsistent with the selected SVG 1.1 edition.
- `filter.go` now clears the output whenever either transformed radius is zero. Positive radii continue through the two-dimensional component-wise min/max implementation.
- Public Render regressions in the existing `filter_test.go` cover both-zero, zero-X, zero-Y and omitted radius. Related SourceAlpha, color-space and gap tests now use positive two-axis radii. No new test file.
- Status: Authored; unverified. Exact-head Actions #17860 pending with zero jobs exposed at inspection; no Test/Vet logs or independent renderer comparison. No clause accepted and no coverage percentage changes.
- Open: rotated/sheared morphology kernel transforms, infinite constant/tile input semantics, full region interactions, and executed renderer comparison.


## L2254 — Current-main Filter Effects test inventory and CI checkpoint (2026-12-20)

- Source HEAD inspected: `2e23bbdb529e0e1c2f77f6171ec21da162b8e721`; branch inventory contains only `main`.
- Existing `filter_test.go` now groups regressions for finite-surface morphology corners, morphology output under translated non-origin bounds, periodic `feTile` phase across negative destination bounds, clipping of requested tile source regions before phase calculation, morphology named-result tiling, non-square periods, output-subregion phase, and partial alpha through `SourceAlpha`.
- Morphology rectangular-kernel transforms are only supported for axis-aligned scale/reflection; quarter-turn, arbitrary rotation, and shear fail closed with `ErrUnsupportedTransform`. This explicit limitation is not full SVG 1.1 conformance. Infinite constant/tile input behavior and remaining primitive-region interactions remain open.
- Exact-source-head push Actions run #17940 (ID `50556274487`) is pending with zero jobs exposed; combined commit status reports zero checks. No Test/Vet log exists. Do not classify this as a code failure or a pass.
- Regression authoring is present, but repository formatting, compilation, focused/full tests, vet, race/resource checks, independent-renderer comparison, and clause acceptance remain unverified. No SVG protocol coverage percentage changes.
- **Next:** obtain runner-backed Test/Vet execution, inspect and fix reproduced failures, then validate the consolidated Filter module and full repository before expanding the source-only regression inventory.


## L2255 — Morphology path source audit and queued CI job (2026-12-20)

- Audited the current Morphology path across filter preflight, primitive execution, transform conversion, and the shared RGBA morphology kernel. Preflight validates radius syntax, operator, filter color-interpolation, and the restricted affine kernel contract. Execution converts primitive radii into raster-space radii, applies the selected SVG 1.1 zero-radius transparent-black behavior, and uses the consolidated separable RGBA helper.
- No new conformance claim follows from this source inspection. Rotated/sheared rectangular kernels remain explicitly rejected; infinite input semantics and complete primitive-region behavior remain open. Existing filter_test.go regressions remain authored but unexecuted.
- Latest docs-head push run #17945 (ID `50556419971`) exposes one `test` job in `queued` state, with no assigned runner, steps, or logs. Source-head run #17940 (ID `50556274487`) remains pending with zero jobs. Neither provides Test/Vet evidence.
- Repository gofmt/compiler, focused/full tests, Vet, race/resource checks, independent renderer comparison, and acceptance remain unverified. No clause is accepted and no global coverage percentage is claimed.
- **Next:** inspect the first actual Test/Vet logs from an executing runner, fix only reproduced failures, and use the resulting execution evidence before expanding the unverified regression inventory.


## L2256 — Current Filter inventory and exact-main CI reconciliation (2026-12-20)

- Reconciled the current grouped `filter_test.go` inventory across DisplacementMap, feImage, affine Lighting, Morphology, and feTile. This is a source/test inventory only; none of these additions are promoted to executed or accepted status.
- Morphology includes finite-surface corner behavior, deque and direct rectangular-window oracles, named-result chaining into feTile, and explicit rejection of rotated/sheared rectangular kernels. Infinite constant/tile input semantics and complete primitive-region interactions remain open.
- feTile includes negative destination-origin phase, clipping the requested source region before tiling, named-result and non-square periods, output-subregion phase, and partial-alpha SourceAlpha coverage. Execution and independent renderer comparison remain outstanding.
- Exact latest inspected main HEAD before this note: `cc44ddc1570bdce0e3c3ba873a9f854ac0456ce5`. Push run #17948 (`50556588718`) is pending with zero jobs exposed; run #17945 (`50556419971`) is queued without a runner. No Test/Vet logs exist.
- CI remains a release gate. Do not classify queued/pending as passing or waive validation; no SVG clause is accepted and no global coverage percentage is claimed.
- **Next:** secure actual runner execution, inspect Test/Vet diagnostics, fix reproduced failures, then run focused Filter groups, full tests, vet, race/resource checks, and independent renderer comparisons.

## L2257 — feImage allocation restoration and exact-main CI checkpoint (2026-12-20)

- Current inspected main HEAD: `6e59fc5547bb6e504a7dc93e69b9122063df8b9b`; branch inventory contains only `main`.
- The latest source change restores `allocatePrimitiveSurface()` for same-document `feImage` fragment rendering after the preceding syntax-repair commit had removed that allocation while splitting a compact conditional. The allocation is now established before rendering the referenced subtree; `renderFeImageFragment` retains the surface only on success and releases it on render error or panic. The enclosing primitive scope also releases pending allocations on earlier transform/error returns.
- Existing grouped `filter_test.go` coverage already includes internal fragment rendering, symbol viewport establishment, nested `use`, symbol cycles, primitive-region clipping, surface release after errors/panics, and retry/cleanup behavior. No extra test file or redundant assertion was added in this checkpoint.
- CI regression evidence and repair: run #17954 (ID `50558066407`) on `7fa79564e24533e4dc880cf637325841ffe3b76a` failed both Test and Vet. Logs identified an illegal backslash in `filter_test.go:38610` and Go syntax errors in `filter.go:1771` and `filter.go:2684`. The grouped test literal and raster-loop syntax were corrected in `787b46b`; the feImage depth-guard formatting was repaired in `03d32bc`; then `6e59fc5` restored the primitive-surface allocation that the syntax repair had inadvertently dropped. These are concrete CI defects and source repairs, not passing validation.
- Follow-up run #17956 (ID `50558332531`) is queued without a runner or steps; run #17957 (ID `50558387543`) was cancelled before exposing jobs. The documentation-only current HEAD `631da20881e957d584e298af3f379e949b143e33` has no reported status checks yet. No successful Test/Vet result or failure log for the repaired source is available.
- **Evidence state:** source diff reviewed; repository formatting, compilation, focused/full tests, Vet, race/resource-budget checks, and independent renderer comparison remain unverified. This is not a passing CI result, no clause is accepted, and no protocol coverage percentage changes.
- **Next:** inspect the exact-head Test/Vet job when a runner is assigned. Fix only failures reproduced by actual logs; then run the consolidated Filter/feImage tests and full repository checks. Keep related tests in existing module test files and continue the clause-by-clause Filter Effects audit.


## L2258 — Exact-main CI diagnostics and source repair (2026-12-20)

- Run #17958 on `0e89b725` failed `go test ./...` and `go vet ./...` before test execution. Diagnostics identified a malformed `t.Run` closure in `filter_test.go`, CSS selector parser return-count/helper-name errors, CSS math enum/function collision and duplicate parser, an invalid struct field, an unused viewport variable, and duplicate helpers across engine/filter/gradient files.
- Fixed the concrete source blockers directly on `main`: corrected CSS selector destructuring and helper spelling; separated the CSS length dimension enum from the resolver function; removed the duplicate parser and invalid field; removed the unused local; renamed Filter's byte whitespace helper; reused shared color-conversion and CSS cascade functions in Gradient; corrected the test closure and gave the distinct data-URI test a unique name.
- Latest exact-head Actions run is pending without exposed jobs. The source repair is not yet test-verified; no conformance clause or coverage percentage is promoted.
- **Next:** inspect the latest Test/Vet logs once a runner is assigned, fix only reproduced issues, and then run focused CSS/Filter tests plus full tests, vet, race/resource checks and independent renderer comparisons.


## L2259 — Mask and reverse-filter dependency repair (2026-12-20)

- Run #17962 was an intermediate engine-only snapshot; its diagnostics additionally exposed a Mask raster-bound name collision, missing `containerStyle` in `renderNode`, and a malformed reverse-filter helper with out-of-scope filter-region variables.
- Repaired the Mask raster-bound variable, resolved group style/x-height within `renderNode`, and replaced the helper with conservative local-bound propagation. Full-region `feTile` and wrapped-blur inputs correctly request fallback when the simplified helper lacks the resolved producer/filter region.
- Existing regression tests remain grouped in `filter_test.go`; no new test file. Latest source head `92988f6` has run #17968 queued with one `test` job and no runner assigned yet. No green CI result is claimed.
- **Next:** validate exact-head Test/Vet, then continue Filter Effects conformance work with executed evidence.


## L2261 — XML secure-profile and exact-main CI checkpoint (2026-12-20)

- Current inspected main HEAD: 7d8cfdbf5396ef8c8e1259fbd7c50417a73dd02e; only main is in the active branch inventory.
- Exact-head Actions run #17967 (ID 50572194283) is pending and currently exposes zero jobs. Intermediate runs are cancelled or have no executable jobs; there is no Test/Vet result to classify as pass or failure.
- Source audit confirms the parser explicitly bounds document depth, element count, per-element attributes, style text, and foreignObject text; validates XML 1.0 characters and expanded names; rejects duplicate expanded attributes, undeclared prefixes, invalid reserved namespace bindings, malformed declarations, unsupported encodings, and all DTD/directive tokens. UTF-16BE/LE BOM and Appendix F signature paths are present. These are source-level findings, not executed conformance evidence.
- DTDs, declared general entities, non-UTF-8/UTF-16 encodings, and external entity/resource loading remain deliberate secure-profile exclusions. Do not count excluded XML capabilities as supported SVG protocol coverage.
- Latest source increments also cover SVG 2 image href presence during intrinsic sizing, including the empty-present case; related tests remain grouped in image_element_test.go.
- Status: audited source paths; authored tests; runtime execution, Vet, race/resource checks, independent-renderer comparison, and clause acceptance remain unverified. No coverage percentage changes.
- Next: obtain exact-head Test/Vet evidence before expanding the XML/image matrix. Once executable, validate UTF-16 malformed-input cases, namespace-reserved binding boundaries, image intrinsic sizing and image-rendering sampling, then record L2262 against the precise normative clause and test evidence.


## L2262 — CI queue diagnosis and validation gate (2026-12-20)

- Latest exact-main push run #17978 (ID 50572306462; head d24a709) remains pending and has no jobs according to the Jobs endpoint.
- `.github/workflows/go.yml` defines one `ubuntu-latest` job named `test`; it runs `go test ./...` and then `go vet ./...`. There are no job IDs or logs to inspect, and no failed job eligible for a targeted rerun. This is an Actions scheduling/queue blocker, not evidence of a code failure or success.
- Current test inventory already groups related coverage in feature-level files such as `image_element_test.go`, `xml_test.go`, and `filter_test.go`; do not proliferate test files while execution is unavailable.
- Status remains: source audits and authored tests exist, but compilation, test execution, Vet, race/resource checks, independent-renderer comparison, and clause acceptance are unverified. Coverage percentage unchanged.
- Next: wait for the existing run to receive its test job; inspect Test/Vet output; repair only reproduced defects; then establish a green full-suite baseline before continuing Filter Effects and image-rendering clause acceptance. 

## L2263 — feComposite default operator regression (2026-12-20)

- Added one regression to the existing grouped `filter_test.go`: render the same translucent SourceGraphic/backdrop composition with the `operator` attribute omitted and explicitly set to `over`, then compare every output pixel.
- The code audit found both preflight and execution default an absent operator to `over`; an explicitly empty operator remains invalid. Existing tests already cover arithmetic coefficients omitted as zero, first-primitive omitted `in2`, and malformed arithmetic coefficients being ignored for non-arithmetic operators.
- This is a focused regression addition, not a claim that all feComposite semantics are accepted. Runtime, full-suite, Vet, and independent-renderer evidence are still pending.
- Latest known exact-main Actions run #17980 remains pending with no job IDs; inspect it before attempting any CI repair.
- **Status:** authored — unverified. Coverage percentage unchanged.
- **Next:** verify this test on CI; then audit all Porter–Duff operators, arithmetic channel/alpha semantics, input ordering, color interpolation, and primitive subregions.

## L2264 — feComposite operator matrix source audit (2026-12-20)

- Re-audited `filter.go`'s `feComposite` dispatch and `compositeFilterSurfaces`: absent `operator` defaults to `over`; accepted values are SVG 1.1 Porter–Duff operators plus `arithmetic`, with SVG 2 `lighter` also accepted. Arithmetic coefficients are parsed only for `arithmetic`; Porter–Duff channels use premultiplied factors and are clamped to alpha, while arithmetic channels are clamped independently.
- Existing grouped `filter_test.go` already contains direct Porter–Duff pixel matrices, overlap/disjoint alpha cases, public-render operator matrix, omitted-input/default behavior, linearRGB vs sRGB cases, arithmetic coefficient/default/constant/intermediate cases, and resource-allocation cleanup tests. Avoid duplicating these matrices or creating another test file.
- The new omitted-operator equivalence regression remains authored but unexecuted. This source audit does not establish browser interoperability or clause acceptance.
- Latest visible Actions run #17983 (ID 50572532472; head feaa034) is pending; Jobs endpoint for the preceding run #17982 returned no jobs. No Test/Vet logs are available.
- **Status:** implementation/test inventory audited; runtime and independent-renderer verification pending. Coverage percentage unchanged.
- **Next:** restore a runnable CI baseline, then compare the existing public-render matrix against an independent SVG implementation and resolve any observed pixel differences. After that, continue clause-by-clause checks of primitive subregions, input defaults, and color-space inheritance rather than adding duplicate tests.

## L2265 — SVG filter primitive implementation inventory (2026-12-20)

- Audited the filter execution dispatch in `filter.go`. It contains handlers for all 16 SVG 1.1 filter primitives: `feBlend`, `feColorMatrix`, `feComponentTransfer`, `feComposite`, `feConvolveMatrix`, `feDiffuseLighting`, `feDisplacementMap`, `feFlood`, `feGaussianBlur`, `feImage`, `feMerge`, `feMorphology`, `feOffset`, `feSpecularLighting`, `feTile`, and `feTurbulence`. The dispatch additionally includes SVG 2 `feDropShadow`.
- The unsupported-element default is explicit (`ErrUnsupportedElement`); no missing SVG 1.1 primitive was identified by this dispatch inventory. This is an implementation inventory, not proof that every attribute/value/edge case of every primitive conforms.
- Reviewed the existing grouped test inventory for primitive input regions and output subregions. It already includes extensive cases for defaults, partial attributes, named/empty results, transforms, clipping, raster-space mapping, and multi-input dependencies. Avoided adding duplicate tests in this pass.
- Latest visible Actions run #17985 (ID 50572637293; head 3ca24ca) is pending and the Jobs endpoint for #17984 returned no jobs. Test and Vet remain unexecuted on the latest main head.
- **Status:** primitive-name inventory complete at source level; per-primitive clause acceptance remains open. Coverage percentage unchanged.
- **Next:** establish executable CI, then take each of the 16 primitives through its normative attribute/value/processing model and compare representative outputs with an independent renderer. Prioritize `feConvolveMatrix`, lighting, `feDisplacementMap`, and `feTurbulence` edge semantics rather than treating handler presence as 100% coverage.
## L2266 — feConvolveMatrix kernel orientation correction (2026-12-20)

- Normative review against W3C Filter Effects feConvolveMatrix formula found that the kernel is applied rotated 180 degrees relative to the source/destination image. The renderer previously passed parsed row-major kernel values directly to the sampling loops, so asymmetric kernels could sample in the opposite direction. Symmetric kernels did not expose this defect.
- Corrected the execution path to reverse the parsed kernel for sampling, preserving the parser's source-attribute order. The correction is shared by ordinary and kernelUnitLength sampling paths.
- Added a grouped public-render regression using an asymmetric 2×1 kernel and distinct red/green/blue source pixels. Updated existing public-render expectations and kernel-unit-length fixtures to reflect normative orientation.
- Source commit: de5f40f7492ac5215d4e2a68acf8c7c2e83673bf; regression commit: 74188ae495a79784278a67ff5b0fde0105aa0b7a; expectation-alignment commit: ca8a528326d563928d05e9795cade247c3d2f64d.
- Latest observed Actions run #17990 (ID 50572882146; head ca8a528) was pending; no Go test or Vet logs were available. The new and adjusted tests are authored but not executed in this environment.
- **Status:** source-level normative discrepancy corrected; runtime verification pending. No coverage percentage claim.
- **Next:** verify the exact main head with CI, then continue the remaining feConvolveMatrix semantics: alpha unpremultiplication/re-premultiplication under preserveAlpha, bias application to alpha, kernelUnitLength interpolation and edge behavior against a second renderer.
## L2267 — feConvolveMatrix preserveAlpha and bias channel formulas (2026-12-20)

- W3C Filter Effects defines preserveAlpha=true as temporarily unpremultiplying color components, applying the convolution to those components, and re-premultiplying with the original center-pixel alpha. The renderer previously retained the alpha byte but convolved premultiplied RGB, which was not equivalent for samples with differing alpha.
- Corrected both pixel-grid and kernelUnitLength sampling paths to unpremultiply each sampled color before accumulation when preserveAlpha is true; bilinear samples are unpremultiplied before interpolation. The result is re-premultiplied with the center pixel's unchanged alpha.
- Corrected bias handling: RGB bias is scaled by the center source alpha; when preserveAlpha is false, alpha output receives its own bias term. This replaces the prior unconditional bias*255 applied to every channel.
- Added grouped low-level regressions for mixed-alpha samples in both sampling paths and for color/alpha bias behavior. Existing public render coverage remains in filter_test.go.
- Source commits: 9fd24627243e8a8726e4ce595d4b74771b24efb6 and 6811c9ac49b31f4eac293e76d82a654cd567b5c0; tests: 534ec8752e4974d05f320c0b2783509519843f96 and 518ba70e6708d456286630de7217b464341d51ae.
- Latest observed Actions executions for earlier commits were cancelled or pending without job logs; the current main head must still be verified by CI. Tests are authored, not claimed executed.
- **Status:** source-level preserveAlpha and bias corrections committed; runtime verification pending.
- **Next:** inspect edgeMode=none fractional sampling and the SVG 1.1 order/kernelMatrix/divisor invalid-value rules, then continue remaining feConvolveMatrix clauses.
## L2268 — feConvolveMatrix SVG 1.1 divisor and alpha-bias semantics (2026-12-20)

- Rechecked the SVG 1.1 Second Edition attribute definition and convolution formula. An explicitly specified divisor of zero is an error; only an omitted divisor whose kernel sum is zero defaults to 1. The parser previously collapsed both cases to divisor=1.
- Corrected the parser to reject explicit divisor=0 while retaining the zero-sum omitted-divisor fallback. Added a focused parser regression and included explicit zero in the public invalid-parameter cases.
- The SVG 1.1 convolution formula adds bias multiplied by the center pixel alpha. Corrected the convolved alpha output to use centerAlpha rather than a constant 255, and updated the translucent-pixel regression expectation.
- Source commit: 92595a124c861a48c67d125cb6045f9f05b25b90; tests commit: 984be85b674e079999527db4e5bd237f97a62879.
- Actions run #17999 for the source commit completed as cancelled; the current main test commit has no executable job logs. Tests are authored but not executed.
- **Status:** SVG 1.1 divisor distinction and alpha-scaled bias corrected at source level; runtime verification pending.
- **Compatibility note:** current parser accepts the SVG 2 mirror edgeMode extension as well as SVG 1.1 values. Keep the SVG 1.1 baseline and SVG 2 extensions explicitly distinguished in future clause audits.
- **Next:** inspect order/kernelMatrix error handling and the SVG 1.1 versus Filter Effects invalid-value behavior; audit alpha/color-space edge cases with independent fixtures.
## L2269 — feConvolveMatrix numeric whitespace grammar (2026-12-20)

- SVG 1.1 defines `order` as number-optional-number and `kernelMatrix` as a list of numbers separated by SVG whitespace and/or commas. Numeric tokens use the SVG whitespace set (space, tab, CR, LF), not Go's broader Unicode whitespace classification.
- Source audit found `strings.TrimSpace` at the convolution parser boundary, which could silently strip non-ASCII whitespace from `order` and `kernelMatrix`; the shared number and target parsing paths also needed the same constraint.
- Added `trimConvolveSVGWhitespace` and applied it to order, kernelMatrix, scalar numeric attributes and targetX/targetY. Added grouped parser tests for NBSP rejection and XML whitespace acceptance.
- Source commits: 926eba5234bf2809fe3cd708820740549378cdf2 and a17e5ae026deff274df08f717738f7c590c8496c; test commits: be808765de162e32c68f3d0426c6b9b1e88f6ecb and 828bddf71b98ac85ef420c9ce86437e703879f42.
- Actions runs #18003–#18005 were cancelled; no job logs are available. Tests are authored but not executed.
- **Status:** parser whitespace handling corrected at source level; runtime verification pending.
- **Next:** continue testing number-optional-number token boundaries and kernelMatrix list separators; retain explicit security limits for kernel dimensions and coefficient magnitude as implementation limits, not normative SVG constraints.


## L2270 — feConvolveMatrix enum whitespace grammar (2026-12-20)

- Extended the SVG XML whitespace rule from numeric fields to the `edgeMode` and `preserveAlpha` enumerated/boolean attributes. These tokens now trim only XML whitespace (space, tab, CR, LF), not broader Unicode whitespace.
- Added grouped parser cases proving NBSP is rejected for both attributes while XML whitespace remains accepted. Kept the cases in the existing `filter_test.go` module suite.
- Source commit: `61f4a9f780e3431239b14059608a616ab742f610`; regression commit: `f642209f123eb5ec8dee85540219ec4eb144c11e`.
- CI has not yet supplied a runnable job; formatting, compile, focused tests, full suite, Vet, and independent renderer comparison remain unverified.
- **Status:** source/test authored and committed; acceptance 0% pending executable evidence. No global SVG coverage percentage change.
- **Next:** continue `feConvolveMatrix` number-optional-number order boundaries and comma-wsp/kernelMatrix separator grammar; audit kernelUnitLength and invalid-value behavior separately.


## L2271 — feConvolveMatrix comma-wsp token boundaries (2026-12-20)

- W3C SVG 1.1 defines `number-optional-number` as one number or two numbers separated by `comma-wsp`; the kernel matrix is a list of numbers with the same comma/whitespace separator family. An adjacent sign is part of a number token, not a substitute separator.
- Corrected `order` and `kernelMatrix` parsing to reject sign-adjacent values such as `3+2` and `1-1` without comma-wsp. Added grouped negative and positive cases for comma and whitespace separators in the existing `filter_test.go`.
- Source commit: `f1fef048f81907f4cdc4c97602624ce5d9be1361`; regression commit: `5bcb0726f11f15ed0f3523354b1c7101db124f22`.
- Actions runs for recent source/test commits are cancelled before job assignment; no Go test/Vet result is available. Runtime and independent-renderer verification remain pending.
- **Status:** parser correction and regression authored; acceptance 0%. No global SVG coverage percentage change.
- **Next:** audit `kernelUnitLength` grammar, fractional sampling/edgeMode behavior and SVG 1.1 versus current Filter Effects invalid-value semantics.


## Chapter 13 — Gradient paint-server clauses (L2321)

| ID | SVG 1.1 Second Edition area | Atomic behavior under review | Implementation path | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|---|
| GRA-001 | §13.2.2 | Linear-gradient defaults, vector endpoints, zero-length solid-color behavior | `parseGradientsWithViewportAndFallbackAndIDsAndStyle`, `linearGradientParameter`, `svgGradient.sampleWithBounds` in `gradient.go` | `gradient_test.go`: linear render, defaults, viewport percentages, zero-length and extreme-scale cases | Authored — unverified | Audit coordinate grammar and objectBoundingBox/userSpaceOnUse bases against all invalid-value cases |
| GRA-002 | §13.2.2–§13.2.3 | gradientUnits selects the referencing user space or target object bounding box | Gradient parsing and `svgGradient.sampleWithBounds` in `gradient.go` | `gradient_test.go`: percentage axes, normalized bbox, non-zero bounds, nested viewport cases | Authored — unverified | Verify transform and non-square target interactions with independent renderer |
| GRA-003 | §13.2.2–§13.2.3 | gradientTransform is post-multiplied to the implicit coordinate conversion | `computedGradientTransform`, `svgGradient.sampleWithBounds` | `gradient_test.go`: transform cascade, matrix, and href inheritance cases | Authored — unverified | Complete mixed-unit and singular-transform interoperability matrix |
| GRA-004 | §13.2.2–§13.2.3 | spreadMethod pad/reflect/repeat and exact/negative parameter boundaries | `svgGradient.sampleWithBounds` in `gradient.go` | `gradient_test.go`: spread boundary matrix | Authored — unverified | Independent renderer comparison for negative parameters and radial degenerate cases |
| GRA-005 | §13.2.2–§13.2.3 | href/XLink template inheritance, local override, cross-type shared attributes, cycles and depth | `parseGradientsWithViewportAndFallbackAndIDsAndStyle` | `gradient_test.go`: href, duplicate ID, cross-type and depth cases | Authored — unverified | Confirm all specified-vs-unspecified attributes and invalid target behavior against SVG 1.1/SVG 2 |
| GRA-006 | §13.2.3 | Radial center/focus/radius defaults, percentage bases and zero/negative radius | `parseGradientLength`, radial sampling helpers | `gradient_test.go`: radial coordinates, viewport percentages, radius and focal-circle cases | Authored — unverified | SVG 1.1 focal-point clipping and SVG 2 outside-cone behavior must remain separate; verify font-relative r/fr |
| GRA-007 | §13.2.4 | Stop offset monotonicity, duplicate offsets, stop-color and stop-opacity | Gradient stop parsing and `interpolateGradientStops` | `gradient_test.go`: offset, hard-transition, opacity and cascade cases | Authored — unverified | Finish normative stop-color/currentColor/cascade boundary audit |
| GRA-008 | §13.2.4; §11.7.1 | Color interpolation in sRGB/linearRGB and alpha handling | `computedSVGColorInterpolation`, `interpolateGradientStops` | `gradient_test.go`: sRGB/linearRGB and alpha precision cases | Authored — unverified | Compare precision and premultiplication behavior with browser output |
| EXT-GRA-001 | SVG 2 §14.2.3 | Focal-circle radius fr and SVG 2 focal-circle geometry | `parseGradientLength`, `radialGradientFocalCircleParameter` | `gradient_test.go`: fr inheritance, containment, transparent cone and repeat boundary | Authored — unverified; SVG 2 extension | Keep outside SVG 1.1 denominator; complete SVG 2 interoperability review |

**Edition boundary:** SVG 1.1 §13.2.3 defines radial `r` as a length and requires the focal point outside the end circle to be moved onto the circle. SVG 2 adds `fr` and changes the outside-focus behavior to permit a focal circle/cone, with untouched regions remaining transparent. These behaviors are tracked separately; no single result is counted as satisfying both editions.


| GRA-009 | §13.2.2–§13.2.3 | Coordinate value grammar by gradientUnits: userSpaceOnUse lengths versus objectBoundingBox numbers/percentages; malformed units and font-metric fallback | `parseGradientLength` | `gradient_test.go`: physical units, normalized values, invalid dimensions, em/ex fallback | Authored — unverified | Confirm percentage bases and absolute-unit conversion against SVG 1.1/SVG 2 text and independent renderers |


## Radial radius sign and edition boundary addendum (2026-12-20)

- SVG 1.1 Second Edition §13.2.3: radial `r` is a length; negative values are errors. Zero `r` paints the final stop color (including stop opacity).
- SVG 2 §14.2.3 adds `fr` as the focal-circle radius; negative `r` and negative `fr` are errors. SVG 2's focal-circle containment/cone rules are tracked under `EXT-GRA-001`, not counted as SVG 1.1 coverage.
- Grouped regression: `gradient_test.go::TestParsedZeroRadiusRadialGradientBoundary` now exercises parsed `r=0/fr=0`, `r=0/fr>0`, equal positive concentric radii, negative `r`, and negative `fr`.
- Evidence: SVG 1.1 Second Edition §13.2.3 and SVG 2 §14.2.3; implementation/test commit `9aebc322`. Execution remains unverified until CI jobs run.


## Open implementation gap — radial focal-point edition dispatch (2026-12-20)

- `GRA-006` is not complete for SVG 1.1: the current shared radial sampler solves the SVG 2 focal-circle geometry without applying the SVG 1.1 rule that relocates an out-of-circle focal point to the end-circle perimeter.
- SVG 2 §14.2.3.2 instead permits the focal circle/cone and leaves regions outside it untouched. SVG 2 also says fully overlapping start/end circles produce no gradient; SVG 1.1 §13.2.3 says a zero-radius radial gradient paints the last stop.
- This is an edition-dispatch gap, not a missing isolated test. Do not count the shared implementation as full coverage for both editions until an explicit compatibility profile is defined and paired tests are added.
- Status: **open / authored implementation not yet verified**. See ROADMAP L2329.


## Edition compatibility policy — radial-gradient focal point (2026-12-20)

- SVG 1.1 Second Edition §13.2.3 mandates relocating `(fx, fy)` to the intersection of the center-to-focus ray and the outer circle whenever the focus lies outside that circle.
- SVG 2 §14.2.3.2 intentionally changes this behavior: an external start circle may form a cone; outside-cone areas remain transparent black. This is not an accidental implementation variation.
- The public `svg2image.Options` API currently exposes no edition/profile selector, while README documents SVG 2 `fr`. Therefore the renderer cannot currently offer a caller-selectable SVG 1.1 contract for this changed rule.
- Coverage status: **SVG 1.1 focal relocation remains open**. Do not mark complete based on SVG 2 behavior or by changing default behavior without an explicit compatibility policy.
- Planned acceptance: add a backward-compatible edition selector (current default preserved), route the selected profile through radial paint sampling, and assert paired SVG 1.1/SVG 2 output using public Render tests in `gradient_test.go`. See ROADMAP L2330.
- Normative references: https://www.w3.org/TR/SVG11/painting.html#RadialGradients and https://www.w3.org/TR/SVG2/pservers.html#RadialGradients.


## GRA-006 implementation checkpoint — selectable SVG 1.1 focal-point relocation (2026-12-20)

- Added `Options.SVGVersion`: zero/default `SVGVersion2` preserves existing behavior; `SVGVersion11` enables the SVG 1.1 focal-point relocation rule.
- SVG 1.1 sampling projects an authored focal point outside the end circle onto the center-to-focus ray's circle intersection. The SVG 2-only `fr` attribute is ignored in this profile.
- Version selection is propagated to document-root, nested SVG, `<use>` shadow-tree, and embedded-document gradient maps through the render-scoped budget.
- Grouped tests were added to `gradient_test.go`, including a public Render comparison. Tests have not been executed in this environment.
- **Status: Implemented — unverified (partial clause only).** The focal-point relocation sub-rule has source implementation and regression coverage authored. Do not close GRA-006: SVG 1.1 zero-radius behavior, repeat edge conditions, independent-renderer comparison, and runtime CI evidence remain open.


## GRA-009 addendum — SVG whitespace token boundaries (2026-12-20)

- Audited the gradient coordinate and stop-offset parsing boundary against SVG number/percentage grammar. Several entry points used Go's Unicode-aware `strings.TrimSpace`, which incorrectly strips NBSP and other Unicode whitespace that is not in XML's four-character whitespace set.
- Added `trimGradientSVGWhitespace` and applied it to gradient percentages, coordinate lengths, stop offsets, `gradientUnits`, and `spreadMethod` tokens. XML whitespace remains accepted; NBSP is retained and causes the relevant token to fall back as invalid.
- Added one grouped regression test to the existing `gradient_test.go`; no new test file.
- **Status:** source and regression authored; exact-HEAD CI, gofmt, full tests, Vet and independent renderer checks remain pending. No protocol coverage percentage is advanced until the test executes.


## GRA-009 addendum — user-space Gradient numeric-token whitespace (2026-12-20)

- `parseGradientLength` previously routed `userSpaceOnUse` coordinates through the generic `number` helper, whose Unicode-aware trimming accepted NBSP at token boundaries. This conflicts with SVG/XML numeric token whitespace.
- Parsing now requires the full SVG number token and an explicit supported unit suffix; percentage parsing follows the same full-token rule. Finite checks are applied after unit conversion.
- Grouped regression cases were added to `gradient_test.go` for NBSP prefix/suffix, NBSP before a unit, inter-token whitespace, valid XML whitespace, percentages, and absolute units.
- **Evidence state:** implementation and tests authored; execution, Vet, exact-HEAD CI, normative clause review, and independent renderer comparison remain outstanding. GRA-009 is not accepted and no coverage percentage is advanced.


## XML character-reference lexical addendum (2026-12-21; L2460)

- XML 1.0 Fifth Edition §4.1 production [66] permits the hexadecimal prefix `&#x` with lowercase literal x; the hexadecimal digits themselves remain case-insensitive.
- The streaming XML pre-validator now rejects `&#X...` rather than accepting an extension outside the XML grammar. Grouped regression coverage is in the existing `xml_test.go`.
- Evidence state: **Authored — unverified** until exact-HEAD CI executes; this single lexical sub-rule does not close DOC-001/DOC-005 or advance global SVG coverage.


## XML UTF-16 autodetection evidence addendum (2026-12-21; L2461)

- Added no-BOM UTF-16BE and UTF-16LE XML-declaration signature fixtures with non-ASCII and supplementary-plane attribute content.
- Existing parser signature detection is exercised through the public parser path; acceptance awaits focused and exact-HEAD CI execution. This is XML parser conformance evidence, not SVG rendering feature coverage.

## L2653 — SVG elliptical-arc negative-radius normalization and analytic bounds

| ID | SVG 1.1 clause area | Atomic behavior under review | Regression location | Evidence state | Open audit question |
|---|---|---|---|---|---|
| GEO-004a | §8.3.8 elliptical arc command | Negative `rx` and/or `ry` are interpreted by magnitude consistently in path geometry, raster output, and analytic path bounds; zero-radius behavior remains the separate straight-line rule | `path.go`: `arcToPoints`, `exactArcBounds`, `exactPathBounds`; `path_parser_test.go`: `TestSVGArcNegativeRadiiUseAbsoluteValues` | Implemented + regression authored — runtime unverified | Execute exact-head focused/full tests and compare rendered output/bounds with an independent SVG implementation; then reconcile with the complete GEO-004 flag/radii-correction matrix |

The bounds walker previously rejected negative radii before calling `exactArcBounds`, despite both path flattening and `exactArcBounds` already normalizing by absolute value. The contradictory guard was removed. The grouped test now compares exact bounds for negative-rx, negative-ry, and both-negative paths against their positive-radius equivalents, in addition to existing parsed-geometry and pixel equivalence checks.

Commits: test `6d8b1b653b4778cbde7f7aac40f822a68ff7ff60`; implementation `39546cdb529c175f6e264cb174053c35954a6d59`. CI #19045 remains Pending with no jobs; do not promote this row to verified or count it as completed coverage until execution and independent comparison.


## L2842 — feTurbulence coordinate mapping under affine filterRes

| ID | SVG 1.1 reference | Requirement under audit | Source evidence | Current status | Remaining work |
|---|---|---|---|---|---|
| FE-TURB-AFFINE-001 | §15.21, with coordinate-system and filterRes rules in §15.7 | The feTurbulence noise field must be evaluated in its primitive coordinate system and mapped consistently through the active affine transform and filterRes raster; stitch periodicity must remain tied to the primitive tile domain. | `filter.go`: `mapSVGFilterTurbulenceToRaster`, `parseTurbulence`, `renderTurbulence`, `feTurbulence` dispatch. Existing `filter_test.go` covers axis-aligned anisotropic/fractional filterRes and stitch/noStitch references. | **Open source-audit gap; not accepted** | Trace full primitive-to-device matrix and inverse raster sample mapping; implement transformed sample coordinates and primitive-space stitch wrapping; add rotation, shear, reflection and fractional-origin Render cases in `filter_test.go`; execute exact-head CI and compare against an independent renderer. |

The mapper receives only the intentionally axis-aligned device-bounds/filterRes mapping; it does not inspect the referencing element's actual SVG transform. The missing input is the effective primitive-coordinate-to-device matrix (including target/nested-SVG and primitiveUnits semantics). Stitch mode additionally requires the exact declared primitive subregion in primitive coordinates; the rounded device AABB is insufficient for transformed cases. The source audit did not find a transformed filterRes render oracle. This row is intentionally an open gap, not a claim that every affine case has already been proven to fail.


## L2844 — FE-TURB-AFFINE-001 implementation design refinement

The existing `convolvePrimitiveUnitMatrix` is the source of truth for primitive-to-device composition: `filterMatrix` for userSpaceOnUse and `filterMatrix * targetBBox` for objectBoundingBox. Nested SVG viewport mapping is already composed into `filterMatrix`; the target transform must not be applied a second time. Candidate non-stitch sample mapping: `inverse(primitiveToDevice) * rasterToDevice`, with raster-to-device identity when filterRes is absent. Stitch remains blocked on exposing exact unrounded primitive subregion geometry. Source audit/design only; implementation and validation remain open.


## L2845 — FE-TURB-AFFINE-001 sample-map helper

A reusable helper now computes `inverse(primitiveToDevice) * rasterToDevice` using the renderer's normalized affine inverse and finite matrix composition. Grouped tests were added to `filter_test.go` for anisotropic scale/translation, rotation/shear, reflection, fractional raster points and singular transforms. The helper is not yet wired into turbulence execution; stitch subregion geometry, render parity and exact-head validation remain open.


## L2846 — FE-TURB-AFFINE-001 transform guard tests

Added grouped tests for non-finite primitive/raster transforms and composed viewport × target × objectBoundingBox matrices. This validates matrix inversion/composition only; SVG turbulence rendering and stitch conformance remain open. Exact-head CI pending.


## L2847 — FE-TURB-AFFINE-002 primitiveUnits transform adapter

A named feTurbulence adapter now delegates to the shared primitiveUnits matrix implementation; tests cover userSpaceOnUse and objectBoundingBox. Renderer sampling integration and exact stitch subregion mapping remain open. CI is queued.


## L2848 — FE-TURB-AFFINE-003 non-stitch sample transform

Non-stitch feTurbulence now maps raster pixel coordinates into primitive coordinates using inverse(primitiveToDevice) × rasterToDevice. Four-corner range validation and renderer tests were added. Stitch mode remains on the legacy mapping pending exact primitive-space tile geometry. CI pending.


## FE-TURB-AFFINE-001 — Stitch affine sampling acceptance update (2026-12-22)

- Source audit confirms the renderer now samples in primitive coordinates under the effective affine map and derives stitch periods from fractional primitive-space tile bounds.
- The implementation includes overflow guards for period widths, wrap origins, and octave recurrence before float-to-int conversion.
- Existing `filter_test.go` already has affine tile geometry tests for anisotropic scale/translation, rotation/shear/reflection, overflow rejection, direct noise periodicity, and public non-origin Render coverage.
- Remaining conformance evidence: independent oracle for equivalent primitive-space periodic points after affine mapping, plus filterRes density invariance. The reference must not call production stitch-period helpers.
- Status remains **open / not accepted** until oracle tests, exact-head full tests/Vet/CI, and independent comparison complete.


## FE-TURB-AFFINE-001 — affine rendered seam evidence (2026-12-22)

- Added grouped test `TestRenderTurbulenceStitchAffineRasterPreservesBothPrimitiveTileSeams` in `filter_test.go` (commit `6ef4ada6086c0724adbd0296a0c94065f015ad36`).
- The regression exercises a non-zero translated, anisotropic raster-to-primitive map, fractional primitive-space tile bounds, five octaves, and exact rendered RGBA equality along both horizontal and vertical tile edges.
- This adds pixel-level evidence beyond transform validity/non-empty output checks. It does not by itself establish full Filter Effects conformance; exact-head focused/full tests, vet, CI, and broader oracle comparisons remain open.


## FE-TURB-AFFINE-001 — raster density invariance evidence (2026-12-22)

- Added `TestRenderTurbulenceStitchAffineSamplesAreRasterDensityInvariant` in `filter_test.go`, commit `cc370f4bb2b613aee7716dcb7f003c89bf12e71c`.
- The test renders equivalent primitive-space sample coordinates through two different affine raster scales (0.5 and 0.25) and compares final RGBA values with fractional primitive tile bounds and four Stitch octaves.
- Together with the affine raster seam test, this covers two distinct observable invariants: periodic tile-edge continuity and raster-density-independent sampling at equivalent primitive coordinates.
- Both tests remain unexecuted pending CI capacity; no production change or conformance-complete claim is made.


## SVG 2 use geometry CSS applicability correction (2026-12-22)

- Supersedes the earlier, incorrect “CSS math integration” entry below: the current SVG 2 Candidate Recommendation explicitly states that `use` has width/height attributes but does **not** accept width/height as CSS properties; CSS declarations with those names are ignored. The Geometry Properties chapter limits CSS `x`/`y` applicability to `svg`, `rect`, `image`, and `foreignObject`, not `use`.
- Source: W3C SVG 2 CR, §7.6–7.8 and Document Structure / `use`: https://www.w3.org/TR/2026/CR-SVG2-20261006/single-page.html
- Reverted the unsupported `use` inclusion in `svgGeometryCSSPropertyApplies`; XML `x`, `y`, `width`, and `height` attributes remain supported and continue to drive the instance geometry.
- Reworked existing `use_test.go` cases to assert stylesheet/inline CSS geometry is ignored on `use`, while XML dimensions, percentage dimensions, absolute units, negative-dimension handling, nested viewports, bounds, and transforms remain covered. Tests stay in the existing module file.
- This is a standards correction, not a claim of full SVG 2 conformance. Exact-head CI and full test/vet execution remain pending.


## SVG 1.1 enable-background — rotated nested viewport test probe correction

- Corrected `TestRotatedNestedSVGBackgroundRegionUsesHalfOpenPixelCenters` to sample `(3,3)`, which is inside the rotated nested viewport but outside the capture region.
- The previous `(4,0)` sample was outside the nested viewport itself, so expecting the unfiltered red backdrop there was invalid.
- Commit `2fc303c099bb676b641fa893b607837af2b80757`; no production code change. This improves the test's isolation of the enable-background region semantics, pending CI execution.


## SVG nested viewport clipping — rotated 3×1 probe classification

- The 3×1 nested viewport transformed by 90° around (2.5,1.5) occupies device bounds [2,3)×[0,3).
- Pixel center (2.5,0.5), corresponding to pixel (2,0), lies inside. Two existing Background tests had incorrectly classified it as outside.
- Corrected the assertions in `background_test.go`, commits `bf7f60e6e4b5fb836db54a99cc675c5bab05cc4f` and `bd57e9f8412d3cbb285e7fe9b4e6642e23ae72a2`.
- This isolates viewport contribution from outside-viewport leakage; test execution pending.


## BackgroundImage snapshot non-mutation — alpha composition probe

- The nested feImage regression fixture composites a half-alpha (128) filtered result over a half-alpha (128) backdrop. Correct source-over alpha is 192, not 160.
- Corrected the expected alpha interval to 191–193 while preserving comparison with a control render that does not perform the nested BackgroundImage read.
- Commit: `fde7c3cfd196c116e26e9e8febfdad759bdc2022`. Test execution pending.


## Pattern cache / Background scope lifecycle review

- Reviewed cache key scope identity and Background generation, stale entry invalidation, failed-build rollback, nested scope cleanup, and render teardown.
- Existing focused tests exercise failure/retry, ancestor retention, child invalidation, generation transitions, and idempotent close.
- No SVG protocol clause status changed: this is implementation lifecycle validation, not evidence of 100% SVG 1.1 conformance.

## L2392 — XML character-reference lexical context

- XML 1.0 Fifth Edition §§2.5–2.7 and §4.1: comments, CDATA sections, and processing instructions contain literal character data; a character-reference-looking sequence in those constructs is not expanded/validated as a CharRef. References are recognized in element content and attribute values.
- Fixed `xmlNumericReferenceReader` to track text, quoted attribute values, comments, CDATA, and PI lexical contexts before validating numeric references. The stream remains incremental; no whole-document buffering was added.
- Grouped public-parser regression in `xml_test.go`: `TestParseSVGDoesNotExpandNumericReferencesInMarkupLiterals` checks invalid-looking `&#X41;` in PI/comment/CDATA alongside valid `&#65;` attribute expansion.
- Commits: implementation `1c5dcda5d7a775fad9a1e131b6c9dca2800d9d72`; test `72034e96ab671a5774e64a2052be841e6e4228a4`.
- Evidence status: source review complete; runtime, UTF-16 and chunk-boundary tests, full suite, Vet and exact-head CI remain open. Run #19236 is pending with no jobs; no coverage percentage is advanced.
- Normative source: https://www.w3.org/TR/xml/

### L2392 verification addendum — chunked streaming input

- Extended the same grouped public-parser regression to feed identical markup using 1-, 2-, 3-, 7-, and 64-byte underlying reader chunks, exercising delimiter state across arbitrary read boundaries.
- Test commit: `23b6b3a1a655a90a86d50b327f992a9729c3cdac`. Exact-head Actions Run #19237 (ID `50912358444`) is pending with no jobs; runtime and full-suite evidence remain open.

### L2392 implementation review addendum — bounded lexical terminator state

- Changed comment/CDATA/PI terminator tracking to reuse a bounded byte slice (maximum three bytes) instead of creating a temporary string for each byte in long literal sections.
- Follow-up commits: `f9138f2c100bcd2090c4d48002626c71ef75cba1`, `5c7cb115a2329c2a39e149b3f86164a1a3308cdc`.
- Exact source SHA `5c7cb115a2329c2a39e149b3f86164a1a3308cdc`, Run #19239 (ID `50912509294`) is pending with no jobs. Prior runs #19235–#19238 were cancelled by subsequent pushes. No runtime or CI acceptance evidence yet.

### L2392 verification addendum — UTF-16 with chunked lexical contexts

- Generalized the test-only chunk reader to accept any `io.Reader` without adding a new test file.
- Added `TestParseSVGDoesNotExpandNumericReferencesInUTF16MarkupLiterals`: BOM-marked UTF-16 XML is read in 1/2/3/7/64-byte chunks; PI, comment and CDATA reference-looking literals stay literal while the attribute numeric reference is decoded.
- Test commit: `717189d5419f3103f470b5cb791e22afca600fe0`. No local Go test execution is claimed; exact-head CI must provide runtime evidence.

### L2392 verification addendum — single-quoted attributes

- Extended both UTF-8 and UTF-16 chunked lexical-context fixtures with a single-quoted attribute numeric reference and assert it decodes to the expected character.
- Existing `xml_test.go` only; no new test file. Test commits: `d58b1e608a66799b35f6580060af82f04ab0cb79`, `fc378f5f148a255cb6275c39bc2442a09bbceae3`.
- Runtime execution remains unverified pending exact-head CI.

### L2392 verification addendum — character data references

- Added a style-element character-data numeric reference to both UTF-8 and UTF-16 chunked fixtures and assert that it is decoded to the expected text.
- The combined regression now checks both quoted attribute forms and element character data (references decoded), versus PI/comment/CDATA literals (references not expanded).
- Test commit: `aad464bad6e5ee8f6ca5488ab72e6ba9c0c20bdb`. Runtime result pending exact-head CI.

### L2392 verification addendum — predefined and malformed references

- Added predefined `&amp;` adjacent to numeric references in an attribute and style character data in both UTF-8 and UTF-16 chunked fixtures.
- Added negative chunked cases for malformed uppercase-`X` numeric references in element character data and both single- and double-quoted attributes (chunk sizes 1/2/3/7/64).
- Test commits: `bda08a834284f5c52486095044997e40dab321d1`, `d549bebdd560d5a2f399d8a8071b6c0963f42137`. Runtime execution is pending exact-head CI.

- Fixture review follow-up: the UTF-8 fixture was corrected to include the predefined-entity attribute/text corresponding to its assertions (1b8e853de5dbab5b66be2b340552bbd8707fe908). The UTF-16 fixture already contained those inputs. CI execution remains required.

- Added a quoted-attribute boundary case containing a literal `>` before a numeric reference (`data-gt='a>b&#68;'`) to both UTF-8 and UTF-16 chunked fixtures; expected value is `a>D`. This checks that `>` inside a quoted value does not end tag lexical state. Commit `c8e3a34ebc4da06caf199006008b121e2e71a661`; runtime verification pending.


## L2392 — XML entity replacement must not recursively expand character references

- Extended the existing UTF-8 and UTF-16 chunked parser regressions in `xml_test.go` to cover `&amp;#65;` in an attribute and `&amp;#70;` in style character data.
- Expected values preserve the ampersand produced by predefined-entity replacement as literal text (`&#65;` / `&#70;`); the XML input preprocessor must not rescan bytes produced later by the XML decoder.
- The same grouped cases run through 1/2/3/7/64-byte chunk readers. No new test file and no production-code change.
- Test commit: `e38181cc0b22d9c778c84068621efc6b355e0fb3`. Exact-SHA Actions Run #19261 (ID `50917446381`) is pending with no jobs at the time of this update. An older run #19250 (ID `50915362561`) is still executing the Test step on an earlier SHA and does not validate this change.
- Evidence state: source-level regression authored; focused/full Go execution, Vet and exact-head CI remain open. No coverage percentage is advanced.


## SVG 1.1 §14.3.5 — clipPath child use reference validity (regression follow-up)

- Historical evidence: Run #19247 (source SHA `c8e3a34ebc4da06caf199006008b121e2e71a661`) failed `TestUseClipPathRejectsIndirectUseReferences`; Go Vet passed. The failure was caused by aborting the entire render when a clipPath child `<use>` referenced a group instead of a permitted direct geometry target.
- Implementation update: commit `4802476067cf12a919925e2309e684bcb8a198e4` preflights visible direct use children. An invalid indirect reference makes that clipPath unusable, so the clipping effect is ignored and target painting proceeds. A display:none use child does not invalidate the resource. Direct references remain limited to path, text, and basic shapes.
- Existing regression: `use_test.go::TestUseClipPathRejectsIndirectUseReferences`; no new test file.
- Acceptance: source change committed; exact-HEAD focused/full Go tests and CI still pending. Historical failure is not considered closed until the new SHA's test run passes. Other failures from the same old run remain open.


## SVG 1.1 / CSS Masking — userSpaceOnUse clip coordinates on a <use> host

- Historical regression evidence: Run #19247 (`50913791047`) failed sibling use host-clip isolation, transformed sibling isolation, and child-local/host intersection pixel comparisons. The observed mismatch placed the host clip at the instance's translated x/y rather than the host user coordinate system.
- Rule applied: `clipPathUnits="userSpaceOnUse"` uses the user coordinate system in effect at the referencing element. The `<use>` x/y placement positions the referenced instance; it is not an additional translation of the host clip coordinate system. The use element's own transform remains part of the host transform. For `objectBoundingBox`, instance placement remains reflected by the measured target bounds.
- Implementation: `183fe049c5cf9e1822faed1792fbb5c8f4cdce08` removes the extra use x/y matrix from the userSpaceOnUse clip branch.
- Existing regression coverage: `use_test.go::TestUseSiblingInstancesKeepHostClipStateIsolated`, `TestUseTransformedSiblingInstancesKeepClipStateIsolated`, `TestUseChildLocalAndHostClipPathsComposeByIntersection`, and mixed-unit sibling clip tests.
- Acceptance: source change committed; exact-HEAD Go Test/Vet and CI pending. Do not close the historical failures until current SHA results pass.


## SVG 1.1 §7.8 — preserveAspectRatio alignment and meet letterboxing

- Regression review: historical Run #19247 failed the additional edge probes in `TestNestedUseViewportPreserveAspectRatioAlignmentOffsets`, while the combined-use render was already compared pixel-for-pixel against explicit nested SVG viewport expansion.
- Correct geometry: for a 30×30 viewport and 12×8 viewBox under `meet`, the painted content is 30×20. `xMinYMin` aligns the painted area to the top (top edge paints, bottom is letterbox); `xMidYMid` leaves both top and bottom letterbox; `xMaxYMax` aligns to the bottom (top is letterbox, bottom edge paints).
- Test correction: commit `0cfa358c56efca7573fea51d5d0df61962f0e2c8` updates the existing test's probes to match the selected alignment. No production behavior was changed and no test file was added.
- Acceptance: exact-HEAD CI pending; historical failure is classified as an incorrect test expectation, not a production rendering defect. Confirm against the current SHA before closing.


## SVG 1.1 §6.17 — overflow presentation attribute applicability and explicit inheritance

- The historical regression test used `overflow` on a `g` wrapper, but SVG 1.1 §6.17 restricts the presentation attribute to viewport-establishing elements; `g` is not in that applicability set. The child `svg overflow="inherit"` therefore had no valid parent presentation value to inherit.
- Commit `f50f30d40099d8c388496ee79ed60a9749f49927` changes the existing test wrappers to nested `svg` viewport elements with 100% width/height and explicit visible/hidden overflow. This tests inheritance from a valid parent viewport without changing production behavior or adding a new test file.
- Acceptance: source applicability audit complete; exact-HEAD Go test and CI execution pending.


## SVG use placement vs. nested SVG viewport creation — fractional edge reference

- A `<use x/y>` placement is not itself an additional SVG viewport. An explicit expansion that models only the use placement must use a transformed group; wrapping it in another `<svg x/y>` adds a viewport and its overflow clip.
- Commit `447d85f7d3b0b170988bf451ba1aaccafa21beed` corrects the existing fractional viewport pixel-reference fixture by replacing those outer `svg` wrappers with `g transform="translate(...)"`, while retaining the actual referenced nested SVG viewports. This removes an unintended second fractional edge clip from the reference.
- This is a test-reference semantic correction, not production implementation evidence. Exact-HEAD CI and focused/full tests remain pending.


## SVG `use` width/height applicability — referenced basic shapes

- SVG `use` width and height establish/override the viewport when the referenced target is `svg` or `symbol`; they do not resize an ordinary referenced basic shape such as `rect`.
- Commit `334e20592ca5f20df265bf594d2c8197dbaa14af` corrects the second branch of the three-level explicit-expansion test: its target is a basic `rect`, so the reference geometry remains 100×50 rather than being changed to 50×25. This is a test-oracle correction, not a production implementation change.
- Exact-HEAD focused/full test and CI acceptance remain pending.


## SVG 2 §5.5.2 — use x/y affects host userSpaceOnUse graphical effects

- The `use` x/y properties define a supplemental translation applied to the `use` element itself after its transform list. SVG 2 explicitly states that this affects coordinate systems for masks, clipping paths, and filters applied to the `use` element in `userSpaceOnUse` units.
- Commit `19aca4c0ee97a62ae40bc8405426c175013130a5` restores the supplemental x/y translation to the host `clipPathUnits="userSpaceOnUse"` matrix. It is not appended to the `objectBoundingBox` path, where instance placement is represented by the measured object bounds.
- This corrects the previous implementation assumption recorded with commit `183fe049`; that earlier assumption excluded use x/y from the host clip coordinate system and is superseded by the normative SVG 2 rule.
- Acceptance: production change committed; exact-HEAD tests and Actions pending. Audit and update any legacy reference fixtures that modeled the pre-SVG-2 coordinate behavior.


## SVG 2 use host mask supplemental transform

- `svgUseSupplementalTransform` is the shared resolver for the SVG 2 supplemental `use` x/y translation.
- For `maskUnits="userSpaceOnUse"`, the host mask region matrix includes the supplemental placement after the host transform.
- For `maskContentUnits="userSpaceOnUse"` (including the initial value), the mask content matrix includes the same placement. `objectBoundingBox` region/content paths intentionally do not append it separately.
- Production: `ac7de98d954d8e9172924b62fd6c8a7a73bc24dd`; regression: `12afc72676e16c863c57fc1022b131696fb04a1d`. Added pixel-equivalence coverage against a translated group reference in `use_test.go`.
- Acceptance: exact-commit Go test and Actions status pending. Filter coordinate mapping remains an open audit item.


## SVG 2 use host userSpaceOnUse filter region

- `svgFilterRegionWithClip` now appends the shared `svgUseSupplementalTransform` for a `use` target when `filterUnits="userSpaceOnUse"`. Object-bounding-box filter regions continue to use the measured instance bounds and do not append x/y again.
- Regression `TestUseUserSpaceOnUseFilterRegionIncludesHostXYTranslation` compares a positioned use host against an explicitly translated group using a userSpaceOnUse feFlood filter.
- Production: `3841b78b47130d39e31329added6a5255863b192`; tests: `bc22f2b4f70a6f629b003c8b42e1a040ab2384ff`.
- Acceptance: exact-SHA CI pending. Remaining audit: filter primitive user-space sampling (especially feTurbulence), objectBoundingBox non-duplication, and percentage/font-relative x/y.


## SVG 2 use host transform in filter primitive coordinate systems

- `svgFilterUserSpaceTargetMatrix` centralizes the user-space mapping for a filter target: parent matrix × host transform × (for `use`) supplemental x/y translation. It is used for userSpaceOnUse filter region mapping, explicit primitive subregions, and primitive sampling/vector transforms.
- `convolvePrimitiveUnitMatrix` now also composes the host transform for objectBoundingBox primitiveUnits before the object-box mapping. For a `use` target, `nodeGeometryBounds` already includes the supplemental x/y placement in the instance bounds; x/y must not be appended again in this branch.
- Production commits: `e480a549acfcb9cbec9cc928e067f2901b8527c6`, `37b6bc779868c75bf7f62f14d4c37ce38ea00090`.
- Added pixel-equivalence regressions in `use_test.go`: `TestUseUserSpaceOnUseFilterPrimitiveRegionIncludesHostTransform`, `TestUseUserSpaceOnUseFilterTurbulenceSamplingIncludesHostTransform`, and `TestUseObjectBoundingBoxFilterTurbulenceIncludesPlacementExactlyOnce`.
- Test commits: `a8a3acfde6c0acd2bcca2fc82c3a6f5495cb9a69`, `348fa6bb49d224b243262a05d9b4af4dcbcb3ae4`.
- Acceptance remains pending until Go Test and Go Vet logs are available for the exact test commit.


### CI evidence update (2026-12-22)

- Historical Run #19266 for `334e20592ca5f20df265bf594d2c8197dbaa14af` completed with Go Test failure and Go Vet success. The test log spans background/filter, clipPath, nested use, and XML modules; this is recorded as a repository validation failure, not attributed to the new filter-primitive commits without exact-SHA evidence.
- Current test commit `348fa6bb49d224b243262a05d9b4af4dcbcb3ae4` is Run #19275, still pending with no jobs available. No current-SHA pass is claimed.


## SVG 2 use filter coordinate-unit and transform-order regressions

- Normative basis: Filter Effects 1 §8 defines filterUnits=userSpaceOnUse in the referencing element's current user coordinate system; §9.4 defines primitive subregions in the coordinate system selected by primitiveUnits. SVG 2 §5.5.2 places the supplemental use x/y translation after the use transform and applies it to host userSpaceOnUse filters.
- Added three pixel-equivalence tests to the existing `use_test.go` (no new test file and no production-code changes in this batch):
  - `TestUseUserSpaceOnUseFilterPercentagePlacementMatchesExplicitGroup` (25% x/y).
  - `TestUseUserSpaceOnUseFilterEmPlacementMatchesExplicitGroup` (2em/1em with font-size 10).
  - `TestUseUserSpaceOnUseFilterTransformPrecedesSupplementalXY` (rotate(90 10 8) followed by supplemental translate(3 4)).
- Test commits: `e90744b6afe58744edf67f6d61b4b1ea44a85307`, `578cf992b49f3c392ffd7711fa65fe7ccb8d7f96`.
- Latest test SHA is `578cf992b49f3c392ffd7711fa65fe7ccb8d7f96`; no exact-SHA CI result yet. Earlier #19273 remains in progress; #19275 and #19276 were cancelled by subsequent pushes. Batch further work before allowing the next full test run to execute.


## userSpaceOnUse mask percentage coordinates and non-zero viewBox origin

- Audit found that the host mask path resolved percentage x/y using viewport extents but omitted the active viewport origin; its default x/y likewise assumed an origin of zero. This disagreed with the filter userSpaceOnUse region resolver.
- Production commit `74273053ccb1486d04bfa95e51090f047f774478`: percentage x/y now add `budget.viewportOriginX/Y`; default region origin is `viewportOrigin - 10% × viewport extent`. Percentage width/height remain extents only.
- Regression commit `adeca75062faa1c262af2cf90230c5aa2b2d35f5`: `TestUseUserSpaceOnUseMaskPercentageRegionIncludesViewBoxOrigin` compares a positioned use with non-zero viewBox origin against an explicit translated group.
- Latest test SHA: `adeca75062faa1c262af2cf90230c5aa2b2d35f5`; exact-SHA CI is not yet available. Run #19273 remains in progress at the test step; #19275–#19278 were cancelled by later pushes. Pause code pushes until a consolidated test run completes.


## Masking — userSpaceOnUse region length units

- Mask region geometry uses the user coordinate system selected by maskUnits=userSpaceOnUse. Non-percentage lengths must be resolved in the referencing element's font context rather than parsed as bare floating-point numbers.
- DEV-032 routes userSpaceOnUse mask region x/y/width/height through nestedSVGLengthWithFont with target font-size, root font-size, and x-height. Supported units are CSS absolute units plus em/ex/rem. Percentages remain separate because x/y add the active viewBox origin while width/height use viewport extents only.
- objectBoundingBox behavior remains unchanged. Regression: mask_test.go::TestUserSpaceMaskFontRelativeAndAbsoluteLengths. Exact-HEAD runtime validation pending.


## CI checkpoint — DEV-032 (2026-12-22)

- Code/test commit: fad2653be5fb507d4aef7de3f2b9c8b47df6308d.
- Exact-HEAD workflow: Run #19280 (ID 50922237369), status Pending; no jobs available at this check. No focused/full Go Test or Vet pass is claimed.
- Previous validation Run #19279 (test SHA adeca75062faa1c262af2cf90230c5aa2b2d35f5) is still In Progress at its Test step; it does not validate DEV-032.
- Historical Run #19273 completed with Test failure and Vet success. Its failures span Background/Filter, ClipPath, nested SVG/use, and other areas; treat them as historical open triage, not as failures caused by DEV-032.
- Documentation-only checkpoint commits are excluded by workflow paths-ignore; the exact code SHA above remains the CI acceptance target.


## DEV-032 follow-up — absolute CSS unit regression coverage

- Expanded the existing `mask_test.go` coverage with `TestUserSpaceMaskCSSAbsoluteLengths`; grouped subtests cover px/in/cm and mm/q/pt/pc in userSpaceOnUse mask geometry.
- Checks one interior sample and four exterior boundaries per unit combination. No new test file and no production-code change.
- Runtime verification remains pending; this test is not yet counted as passing.


## CI checkpoint — 2026-12-22 (after DEV-032 absolute-unit test)

- Current code/test SHA: `a72a719c9a836b17dade1659fab0306243513528`; Actions Run #19281 (ID `50922715739`) is `queued`, no jobs/steps have started. It is the first run containing `TestUserSpaceMaskFontRelativeAndAbsoluteLengths` and `TestUserSpaceMaskCSSAbsoluteLengths`; neither has executed yet.
- Run #19280 (SHA `fad2653be5fb507d4aef7de3f2b9c8b47df6308d`) remains queued and has no jobs. It is superseded by #19281 for latest code acceptance.
- Run #19279 (SHA `adeca75062faa1c262af2cf90230c5aa2b2d35f5`) completed: Go Test **failure**, Go Vet **success**. It predates DEV-032 code/test and cannot validate the new mask-length change.
- Failure log includes broad existing clusters across Background/feImage, Filter, ClipPath, use/nested SVG, Pattern, Gradient, XML, and Mask. Selected Mask failures: `TestMaskRegionDoesNotWidenUnderRotatedOrShearedTarget` (outside sample alpha 0x8b), `TestNestedSVGMaskCoordinatesComposeWithAncestorTransform`, `TestNestedSVGObjectBoundingBoxMaskComposesWithAncestorTransform`, `TestObjectBoundingBoxMaskDefaultPercentageAndNonPositiveRegions`, `TestNestedSVGObjectBoundingBoxMaskMeetSliceAndViewportClip`, and `TestUserSpaceMaskPercentagesUseNestedViewBoxExtent`. These are recorded for targeted reproduction; because the run predates DEV-032, they are not attributed to the new CSS length resolver.
- DEV-032 source/test coverage is authored; runtime verification remains pending. Overall SVG protocol coverage percentage is unchanged.
- Next: wait for #19281 to start/finish; independently triage Mask geometry/ancestor-transform failures using the existing `engine_viewport_test.go` and `mask_test.go` suites, without fragmenting test files.


## 2026-12-22 规范纠正：Mask userSpaceOnUse 百分比不叠加 viewBox 原点

- 复核 SVG 2 §8.9（Units）：x-coordinate / width 百分比取 viewBox width 参数的百分比用户单位；y-coordinate / height 百分比取 viewBox height 参数的百分比用户单位。规范没有要求再加 viewBox min-x/min-y。viewBox 的平移由 viewport transform 独立处理。
- 因此撤销先前 `74273053` 引入的 mask x/y 百分比及默认区域叠加 `viewportOriginX/Y` 的逻辑。保留按 viewport/viewBox width/height 求百分比长度的逻辑；`em/ex/rem` 及绝对单位解析不受影响。
- 修订 `use_test.go` 原 `TestUseUserSpaceOnUseMaskPercentageRegionIncludesViewBoxOrigin`：改为非零 viewBox 下 50%/50%/50%/50% 区域，与显式 translate group 对照，验证不重复叠加原点。
- 旧 CI #19279 的 `TestUserSpaceMaskPercentagesUseNestedViewBoxExtent` 在本修复提交之前失败，而 #19273（撤销前）未失败，符合此处回归判断。新提交需由最新 CI 验证。
- 依据：W3C SVG 2 §8.9 Units；实现与回归测试的验收仍待 CI。


## CI checkpoint — corrected Mask percentage coordinates (2026-12-22)

- Corrective code/test commit: `143f3de904209489dd89170cfaa4895eac47c6e3` on `main`.
- Actions Run #19282 (ID `50923203063`) targets this exact SHA and is `pending` with no jobs yet. It contains the correction plus the absolute-unit regression coverage from DEV-032.
- Run #19281 (ID `50922715739`, SHA `a72a719c9a836b17dade1659fab0306243513528`) was cancelled after the corrective push; it is not an acceptance result. Run #19280 remains queued/superseded.
- SVG 2 §8.9 Units: x/width percentages resolve from the viewBox width parameter; y/height percentages resolve from its height parameter. They are not offset by viewBox min-x/min-y. The viewBox mapping applies that translation independently. The production path now follows this; default userSpaceOnUse region is likewise -10%/-10% with 120%/120% extents, without an origin offset.
- Regression test `TestUserSpaceMaskPercentagesUseNestedViewBoxExtent` failed on #19279 after the previous origin-offset patch and passed on pre-patch #19273; the use-host comparison test was rewritten as `TestUseUserSpaceOnUseMaskPercentageRegionUsesViewBoxExtentWithoutOrigin` to assert the spec-correct behavior.
- DEV-032 remains source/test authored, runtime verification pending. No overall SVG protocol coverage percentage is advanced until Run #19282 completes and all relevant tests pass.


## DEV-033a — rotated mask boundary regression sample correction

- CI #19279 reported alpha 0x8b at pixel (8,11) in `TestMaskRegionDoesNotWidenUnderRotatedOrShearedTarget/rotated_target`.
- Inverse-transforming that pixel center through `rotate(30 15 10)` maps it to approximately (10.12, 14.55), which is inside the specified mask region x=5..25/y=5..15. The sample was not a valid fully-outside assertion; partial pixel coverage at the antialiased boundary is expected.
- Replaced the rotated case's outside samples with (6,11) and (27,11), whose pixel centers inverse-map outside the region. The shear case samples remain valid. Production matrix code is unchanged in this correction.
- This corrects the regression test oracle; execution on the current SHA is pending. It does not mark the rotation/transform implementation as passed.


## CI checkpoint — rotated Mask boundary sample correction (2026-12-22)

- Test correction commit: `1de1c7aa7ee02a73b0d2850d0905b4849ae37e01` on `main`; only the rotated case's two outside sample coordinates changed in the existing `engine_viewport_test.go`.
- Actions Run #19283 (ID `50923800487`) targets that exact SHA and is `pending`; no jobs have started. Run #19282 for SHA `143f3de...` was cancelled by this subsequent push and is not a validation result.
- The rotated test's former sample (8,11) maps through the inverse 30-degree rotation to about (10.12,14.55), inside the x=5..25/y=5..15 mask region. New samples (6,11) and (27,11) map outside. The shear samples remain unchanged.
- This is a test-oracle correction only. Production mask transform logic is not changed and rotation/clip correctness is not yet accepted. Full test/Vet status is pending; no SVG protocol coverage percentage is advanced.
- Next: obtain Run #19283 test and vet results, then add a use host transform-order parity test for `transform` followed by supplemental x/y translation, using the existing `use_test.go` suite.


## DEV-033b — `<use>` supplemental translation and paint-server frame

- Added `TestUseSupplementalXYTranslationAppendsAfterHostTransform` to the existing `use_test.go` module suite.
- The test compares a `<use x="20" y="10" transform="…">` instance with its explicit transform-list expansion (`host transform` followed by `translate(20 10)`). Cases cover rotation, non-uniform scaling, and skew; each referenced graphic uses a bounded `userSpaceOnUse` mask to exercise the dependent paint-server coordinate frame, and the raster comparison is pixel-exact.
- Production code is unchanged in this step: render path composes the host matrix with the supplemental translation before rendering the referenced target. The new parity test will determine whether that composition is correct for all covered transforms.
- Status: test authored; runtime/CI verification pending. Do not advance SVG protocol coverage until CI executes and passes.


## CI checkpoint — DEV-033b transform-order parity test (2026-12-22)

- Test commit: `651890792cc8a7ebd1f17bf4cebf44442cbb3cfc` on `main`.
- Actions Run #19284 (ID `50924341544`) targets that exact SHA and is `pending`; no runner job has started yet.
- Run #19283 (ID `50923800487`, SHA `1de1c7a...`) was cancelled before job creation. Run #19280 (ID `50922237369`, SHA `fad2653...`) has entered its Go Test step, but validates an earlier SHA that does not contain the rotated-boundary sample correction or DEV-033b test; it cannot validate the latest changes.
- Latest code change is test-only in `use_test.go`: rotation, non-uniform scale, and skew cases compare `<use>` x/y plus host transform against an explicit transform list with the translation appended; each instance applies a `userSpaceOnUse` mask and compares every output pixel.
- No current-SHA Go Test or Vet result is available. DEV-033b is authored / CI pending; DEV-032 and DEV-033a remain runtime-unverified. Protocol coverage percentage remains unchanged.
- CI queue policy: allow the active earlier run to finish rather than creating additional pushes that supersede pending runs. Recheck #19280 and #19284 before further code commits.


## CI result review — Run #19280 (2026-12-22)

- Run #19280 (ID `50922237369`) finished with `failure` for SHA `fad2653be5fb507d4aef7de3f2b9c8b47df6308d`. Its `go test ./...` step failed; `go vet ./...` completed successfully.
- The run log contains a broad historical failure set (1,502 top-level failing test entries), including 25 top-level Mask tests, 186 Clip-related tests, 336 Filter-related tests, 231 Use-related tests, and 44 Nested-SVG tests. This is not a focused regression attributable to one current change.
- The failed SHA predates the later correction that removed the erroneous nested-viewBox origin offset for `userSpaceOnUse` Mask percentages, predates the rotated-mask sample correction, and predates DEV-033b. Therefore this run cannot accept or reject those later changes. In particular, its `TestUserSpaceMaskPercentagesUseNestedViewBoxExtent` failure is stale against the corrected current source.
- Run #19284 (ID `50924341544`) targets DEV-033b code SHA `651890792cc8a7ebd1f17bf4cebf44442cbb3cfc`; it is `queued` with a job assigned but no steps started. It is the current code validation run. Do not treat queued as passed.
- Current main HEAD remains `fba64c3c616df761b1b09f4089c68ff4c0c695bc` (docs-only checkpoint on top of code SHA `6518907...`). No new source push in this checkpoint; allow #19284 to execute.
- Next diagnostic priority after #19284: separate any current-SHA failures from the historical broad suite, then fix the earliest reproducible root-cause cluster in existing module test files. Protocol coverage percentages remain unchanged.


## DEV-033b review refinement — attach Mask to the `<use>` host (2026-12-22)

- Code review found the first parity test attached the Mask to the referenced child rectangle. That exercises inherited instance placement but does not directly exercise a `userSpaceOnUse` Mask attached to the `<use>` host itself.
- Refined `TestUseSupplementalXYTranslationAppendsAfterHostTransform` so the Mask is attached to `<use>`; the explicit equivalent attaches the same Mask to the expanded `<g>` with `host transform` followed by `translate(x y)`. Rotation, non-uniform scale, and skew cases still compare the full raster pixel-for-pixel.
- This is a test-strengthening correction only; production source remains unchanged. Verification is pending. Current CI #19284 remains queued for the previous test SHA and will not validate this refinement.


## DEV-033b test markup verification correction (2026-12-22)

- Follow-up source inspection caught that the prior edit had moved the Mask onto the `<use>` host but left it on the referenced rectangle in the explicit comparison. Corrected the expanded markup too: `<use ... mask="url(#use-transform-mask)">` is now compared with `<g ... mask="url(#use-transform-mask)">`, and the child rectangle has no Mask. This makes the two host-level effect placements equivalent.
- The test directly compares host-level `userSpaceOnUse` Mask coordinate composition under rotation, non-uniform scaling, and skew. This is test-only; verification must target the latest pushed SHA, not Run #19284's earlier code SHA.


## CI checkpoint — DEV-033b host-level Mask parity test (2026-12-22)

- Latest test code commit: `748ed6421e960d4a9f9970e6d78d5dc04f15f12e` on `main`.
- Final test markup has the same `userSpaceOnUse` Mask attached to the `<use>` host and to the explicit expanded `<g>` host; the referenced rectangle itself has no Mask. It compares rotation, non-uniform scale, and skew pixel-for-pixel.
- Run #19284 (ID `50924341544`, older code SHA `6518907...`) is still `in_progress` in the Go Test step; Go Vet has not started. Its job logs are not yet retrievable.
- Run #19285 (ID `50925408083`, intermediate test SHA `b1b1615...`) was cancelled as a newer pending run replaced it. Run #19286 (ID `50925656595`) is `pending` for the latest code SHA `748ed642...`; no runner job has started.
- Current code verification is therefore pending on #19286. No test/Vet pass is claimed, and protocol coverage percentages remain unchanged.
- Avoid further source pushes until #19284 completes and #19286 starts; workflow concurrency keeps one active run and one latest pending run.

## DEV-061 — Line endpoint geometry-property edition boundary (2026-12-22)

- SVG 1.1: line endpoint coordinates x1/y1/x2/y2 remain XML geometry attributes and must not be sourced from SVG 2 CSS Geometry Properties.
- SVG 2: x1/y1/x2/y2 are CSS geometry properties applicable to `line` only.
- Implementation now routes all four keys through the common geometry resolver and applies the edition-specific CSS/XML applicability split. Grouped regression cases live in the existing `svg2image_test.go`.
- Commits: `e4c1640aca47c60f1792c785d39448558e3712cb` (implementation), `3f08d8eca41791b2407de50eb6ba4e404a30a79c` (tests).
- Status: implementation and regression authoring complete for this narrow item; runtime and reference-renderer acceptance not assessed. Do not infer full Geometry Properties or SVG protocol conformance from this entry.
