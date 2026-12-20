# SVG Conformance Phase L45 — CSS cascade and computed paint values

Date: 2026-12-16

## Development constraints

- Work directly on `main`; do not create branches or pull requests.
- Keep the renderer dependency-free beyond the Go standard library and preserve the public API.
- Keep gradient stop, computed-color, and CSS cascade regressions in the existing `gradient_test.go` and the owning existing module test files. Do not create one-file-per-case tests.
- Treat unexecuted tests and unavailable GitHub Actions runs as unverified, never as passing.
- Keep SVG 1.1 and SVG 2 differences explicit. Do not publish a global conformance percentage until the normative denominator and exclusions are fixed.

## Why this phase

The recent L369–L377 work improved gradient stop precision, CSS Color 4 conversion, `currentColor`, and inline custom-property lookup. However, `styleProperty` currently resolves only presentation attributes and declarations in an element's inline `style` attribute. A document-level `style` element and selector-based cascade are not yet integrated into computed SVG style. Consequently, an inline-only test inventory must not be mistaken for CSS cascade conformance.

## Work order

1. Establish a clause-linked CSS/SVG presentation-property matrix for the static renderer: presentation attributes, inline declarations, style elements, selector matching, specificity, source order, and `!important`.
2. Implement a bounded stylesheet parser for the explicitly selected static subset. Initial selector scope: type, universal, class, ID, simple attribute-presence/value selectors, and descendant/child combinators only where the node model can represent them safely.
3. Apply declarations using deterministic origin/importance/specificity/source-order precedence. Preserve presentation attributes as the lowest-priority author declarations and inline style precedence as specified.
4. Integrate inherited computed values and CSS custom properties into one shared style-resolution path rather than adding gradient-only special cases.
5. Resolve `var()` after custom-property inheritance/cascade, including nested functions, fallback values, case-sensitive custom-property names, cycle invalidation, and CSS-wide keywords.
6. Add grouped parser and public-render regressions to existing module test files. Cover overlapping selectors, specificity ties, source order, `!important`, inherited custom properties, `currentColor`, invalid-at-computed-value declarations, and interaction with gradient href templates.
7. Keep unsupported selectors and dynamic CSS behavior explicitly out of scope; never silently fetch external stylesheets or resources.
8. Run gofmt, focused tests, `go test ./...`, and `go vet ./...` in a compatible Go environment. Compare canonical cascade fixtures with an independent browser renderer and record version/tolerances.

## Acceptance criteria

- Stylesheet declarations affect rendered pixels and computed inherited values.
- Specificity, source order, importance, and presentation-attribute precedence have independent regressions.
- Custom-property resolution uses the cascaded inherited value and preserves float channels through gradient sampling.
- Invalid declarations fail according to computed-value processing without corrupting unrelated style properties.
- Parsing and selector matching remain bounded for untrusted SVG input.
- Tests remain grouped in existing module test files; no per-case test files.
- Authored, executed, and independent-renderer evidence are reported separately.

## L377 — ancestor custom-property and currentColor regression baseline

Added grouped cases to the existing `gradient_test.go` to establish the currently implemented inline/presentation-attribute behavior before stylesheet cascade work:
- custom properties inherited from the root and intermediate ancestors;
- nearest ancestor and stop-local custom-property precedence;
- inherited root `currentColor` with fractional RGBA channels.

This is regression inventory only. It does not implement or claim stylesheet selector/cascade support. The tests have not been executed in this environment.

## Next increment

Implement the stylesheet declaration collection and selector/specificity model in the shared style-resolution layer, then add the first style-element-to-gradient pixel test without creating a new test file.


## L378 implementation progress — 2026-12-16

Implemented initial stylesheet declaration collection and shared computed-property lookup:
- SVG `style` element character data is retained with a per-element 1 MiB limit.
- Type, universal, class, ID, and compound type/class/ID selectors are matched.
- Competing declarations are resolved by importance, specificity, and source order.
- Presentation attributes, stylesheet declarations, and inline declarations participate in the initial precedence path; stylesheet `!important` beats inline normal declarations.
- `styleFor` now delegates property lookup to the shared cascade path.
- Grouped tests in `color_test.go` cover selector specificity, inline precedence, source order, and important declarations.

Limitations are explicit: no combinators, attribute selectors, pseudo-classes, escaped identifiers, at-rules, media queries, external stylesheets, or complete CSS tokenizer. The implementation is not full CSS cascade conformance.

Status: source and tests committed, but unverified. The Go test/vet toolchain was not run in this environment. Next increment: add public-render pixel assertions and cascade interaction cases, then extend selector support with safe descendant/child matching.


## L379 implementation progress — 2026-12-16

Extended selector parsing/matching with descendant and child combinators and attribute selectors: presence, exact value, whitespace-token, language-prefix, prefix, suffix, and substring operators. Attribute selector specificity is counted at the class level. Grouped tests were added to the existing `color_test.go`.

Not implemented: adjacent/general sibling combinators, pseudo-classes/elements, namespace-qualified selectors, CSS escapes, attribute case-sensitivity flags, and full CSS tokenization. Tests remain authored but unexecuted; formatting, Go tests, vet, and independent browser comparison are still pending.


## L380 implementation progress — 2026-12-16

Integrated stylesheet cascade into gradient custom-property lookup. The existing ancestor walk now checks each ancestor's matching stylesheet declaration as well as inline declarations, retaining custom-property case sensitivity and the intended inline/stylesheet important precedence. Added a grouped regression in `gradient_test.go` for a class-selected ancestor custom property and inherited `var()` resolution.

Status: source and test committed; not executed. gofmt, focused/full Go tests, vet, and independent browser comparison remain outstanding.


## L381 implementation progress — 2026-12-16

Implemented adjacent (`+`) and general (`~`) sibling combinators, plus `:root`, `:first-child`, `:last-child`, and `:only-child`. Pseudo-class specificity is counted at the class level. Added grouped tests in `color_test.go`; also normalized raw-string fixture delimiters that had been escaped in the preceding selector test additions.

Not covered: functional pseudo-classes such as `:nth-child()`, pseudo-elements, namespace selectors, CSS escapes, attribute case flags, and full CSS tokenization. Source/tests are committed but remain unexecuted; gofmt, focused/full Go tests, and vet are outstanding.


## L382 implementation progress — 2026-12-16

Added four nth structural pseudo-classes: `:nth-child()`, `:nth-last-child()`, `:nth-of-type()`, and `:nth-last-of-type()`. The formula parser handles integers, odd/even, signed coefficients, offsets, and whitespace normalization; malformed formulas are rejected. Of-type position calculation filters siblings by element name. Added grouped regressions to the existing `color_test.go`.

Not implemented: Selectors Level 4 `of S` clause, nested functional selector lists (`:not()`, `:is()`, `:where()`), pseudo-elements, namespaces, CSS escapes, and complete tokenization. Source and tests are committed but not run; gofmt, focused/full tests, vet, and browser comparison remain outstanding.


## L383 implementation progress — 2026-12-16

Implemented :not(), :is(), and :where() with selector-list matching. :not() and :is() take the maximum specificity of their arguments; :where() contributes zero. Added :empty, :first-of-type, and :last-of-type. Selector-list splitting tracks parentheses, brackets, and quoted strings so commas within function arguments are preserved. Added grouped regressions to color_test.go.

Not implemented: complete nested functional-selector grammar validation, pseudo-elements, namespace selectors, CSS escapes, attribute case flags, at-rules/media queries, and full CSS tokenization. No Go tests, gofmt, vet, or browser comparison have been executed.


## L384 implementation progress — 2026-12-16

Added `of S` selector-list filtering for `:nth-child()` and `:nth-last-child()`. Matching computes the position only among siblings matching at least one filter selector. Specificity is the pseudo-class contribution plus the maximum filter-list specificity. `nth-of-type(... of S)` is rejected. Added grouped tests in `color_test.go`.

Next stage: implement CSS attribute selector `i`/`s` flags, escaped identifiers, pseudo-elements where applicable to SVG styling, and harden malformed selector/combinator rejection. Go formatting, tests, vet, and browser comparisons have not been run.


L384 follow-up: added the missing attribute-selector matching routine for the supported attribute operators and added consolidated operator tests. Added whitespace regression coverage for the nth `of` clause. No runtime test execution has been performed.


## L385 implementation progress — 2026-12-16

Added CSS attribute selector case flags (`i`/`s`) with ASCII case-insensitive matching for `i` and explicit sensitive matching for `s`. Tightened malformed selector combinator rejection. Added consolidated tests for case flags, flag parsing, and invalid/valid combinator sequences in `color_test.go`.

Not yet implemented: CSS escapes in identifiers and strings, pseudo-elements, namespace selectors, at-rules/media queries, and full tokenization. Go formatting, focused/full tests, vet, and browser comparison remain outstanding.


## L386 implementation progress — 2026-12-16

Added escaped CSS identifier decoding and matching for IDs, classes, and type selectors. Hex escapes accept up to six digits and an optional whitespace terminator. Added grouped tests for escaped punctuation, escaped whitespace, Unicode escapes, type selectors, and specificity. Attribute-name escapes and string escape parsing are not yet covered. No Go tests or formatting checks have been run.


## L387 implementation progress — 2026-12-16

Added escaped attribute-name and attribute-value support, including CSS quoted-string escapes and escaped line continuations. Updated attribute-selector scanning to preserve escaped delimiters. Added grouped tests to `color_test.go`; no new test file was created. Go formatting and test commands have not been run.


L387 follow-up: malformed attribute identifier tokens with unescaped whitespace are rejected and covered in `color_test.go`.


## L388 — CSS language pseudo-class (2026-12-16)

Implemented a bounded :lang() selector for SVG stylesheet matching. Language is resolved from the nearest explicit xml:lang (XML namespace) or unqualified lang attribute on the element/ancestor chain; an explicitly empty value stops inheritance. Matching is ASCII case-insensitive and supports comma-separated language ranges, quoted strings, wildcard *, and a terminal -* subtag range. :lang() contributes class-level specificity and malformed/empty selector-list items are rejected.

Grouped regressions were added to the existing color_test.go for inherited xml:lang, nearest lang override, empty-language reset, case-insensitive prefix matching, list/wildcard ranges, specificity, and malformed syntax. No new test file was created.

Status: implementation and test source committed on main; no Go toolchain execution or independent browser comparison is available in this run. This is a focused selector increment, not complete CSS Selectors Level 4 conformance.

### Next increment L389

Audit and implement the CSS :dir() pseudo-class only if the renderer can derive direction from SVG/CSS computed values without inventing bidi layout. In parallel, harden selector-list tokenization around escaped delimiters and quoted functional arguments, and add malformed nested-function/depth-budget regressions. Keep tests in color_test.go; do not add per-feature files.

## L389 — CSS selector-list tokenization hardening (2026-12-16)

Hardened selector-list splitting and functional pseudo-class argument scanning so escaped delimiters do not split selector lists, quoted commas remain inside strings, and nested function delimiters are counted correctly. Functional pseudo-class scanning now honors CSS string/identifier escapes and enforces the existing maxCSSNestingDepth budget. Added grouped regressions to color_test.go for escaped commas in identifiers, quoted commas in attribute selectors, nested :not()/:is() matching, and nesting-limit rejection. No new test file was created.

Status: source and tests committed on main; Go formatting/tests/vet and independent browser comparison remain unexecuted. This closes a parser robustness slice, not complete CSS tokenizer conformance.

### Next increment L390

Audit namespace-aware selectors against the parsed XML namespace model. Define an explicit supported subset for type and attribute namespace selectors, handle default/prefixed namespace bindings and wildcard/empty namespace forms without losing namespace identity, and reject unsupported/undeclared prefixes deterministically. Keep selector tests in color_test.go and preserve the renderer's existing rule that foreign-namespace elements do not masquerade as SVG elements.

## L390 — CSS namespace-aware selectors (2026-12-16)

Retained each parsed element's resolved XML namespace URI and added CSS @namespace prelude parsing. Stylesheet selectors now resolve declared prefixes and support prefixed type/attribute selectors, wildcard namespace selectors (*|name and *|*), explicit empty-namespace selectors (|name), and default namespace application to unprefixed type/universal selectors. Unprefixed attribute selectors remain in no namespace, as required by CSS Namespaces semantics. Undeclared prefixes and malformed namespace declarations do not produce matching rules. Namespaced SVG/foreign element identity remains distinct.

Grouped regressions were added to color_test.go for SVG/custom namespaces, prefixed attributes, wildcard attributes, default namespace, empty namespace, wildcard matching, and undeclared prefixes. No new test file was created.

## L391 — balanced stylesheet rule-block scanning (2026-12-16)

Replaced first-brace/first-close scanning with a quote- and escape-aware balanced CSS block scanner. Nested brace blocks and braces inside quoted declaration values no longer truncate subsequent rules. Unsupported block at-rules such as @media are skipped as a complete block rather than leaking nested declarations into the outer rule stream. A nesting budget is enforced.

Grouped regressions remain in color_test.go. Source and tests are committed on main; Go tests, gofmt, vet, and independent browser comparison remain unexecuted.

### Next increment L392

Audit @namespace grammar and stylesheet at-rule boundaries: validate namespace URI/prefix forms and declaration ordering; explicitly handle or safely reject @import, @media, @supports, @layer, and unknown at-rules without accidentally applying nested declarations. Keep tests grouped in color_test.go.

## L392 — CSS at-rule isolation and import skipping (2026-12-16)

Added a bounded at-rule skipper for statement and block forms. Leading @import/@charset statements are skipped before @namespace parsing, allowing following namespace declarations to remain effective. Unsupported at-rules such as @media, @supports, @layer, and unknown statement/block forms are skipped as complete units; subsequent ordinary style rules continue to be parsed. This avoids accidentally applying nested conditional declarations or dropping the first rule after @import. Escaped delimiters, quoted strings, parentheses, and balanced blocks are considered while locating at-rule boundaries.

Grouped regressions were added to color_test.go for @import followed by @namespace, unsupported nested @media blocks, and subsequent style rules. No new test file was created.

Status: source and tests committed on main. Go tests, gofmt, vet, and independent browser comparison remain unexecuted.

### Next increment L393

Audit CSS declaration tokenization: ensure semicolons and colons inside strings/functions/custom-property values do not split declarations; handle escaped property identifiers and `!important` only at top level; reject malformed trailing tokens without poisoning neighboring declarations. Keep all regressions in color_test.go.

## L393 — CSS declaration tokenization hardening (2026-12-16)

Hardened declaration-list recovery so unmatched closing parentheses/brackets invalidate only the malformed declaration and do not silently reset parser state. Existing quote/escape/nesting-aware scanners are now covered for semicolons and colons inside quoted values and nested functions, CSS-escaped property identifiers, custom properties containing !important text, and malformed declarations followed by valid declarations. The declaration scanner continues to enforce the configured nesting budget.

Grouped regressions were added to color_test.go; no new test file was created. Source and tests are committed on main. Go tests, gofmt, vet, and independent browser comparison remain unexecuted.

### Next increment L394

Add bounded :dir(ltr) and :dir(rtl) matching from explicit inherited dir attributes only. Do not guess direction for dir=auto or infer bidi direction from text; add inheritance, nearest override, invalid-value, and specificity tests in color_test.go.

## L394 — CSS :dir() pseudo-class (2026-12-16)

Added bounded :dir(ltr) and :dir(rtl) support using the nearest explicit inherited dir attribute. Direction values are ASCII case-insensitive. An explicit dir=auto or invalid value is treated as unresolved and stops inheritance; the renderer does not guess from text or attempt bidi analysis. :dir() contributes class-level specificity and rejects empty, quoted, and unsupported arguments.

Grouped regressions were added to color_test.go for inherited RTL, nearest LTR override, auto/invalid values, specificity, and malformed arguments. No new test file was created. Runtime validation remains outstanding: Go tests, gofmt, vet, and independent browser comparison have not been executed.

### Next increment L395

Audit functional pseudo-class argument validation for :not(), :is(), :where(), and nth-child(... of ...). Reject malformed selector-list members instead of silently ignoring them; preserve forgiving-list behavior only where the relevant pseudo-class requires it. Ensure nested functions share the configured depth budget and specificity follows the correct pseudo-class rules. Keep tests in color_test.go.

## L395 — functional pseudo-class selector-list validation (2026-12-16)

Separated forgiving and strict selector-list validation for functional pseudo-classes. :is() and :where() use forgiving-list behavior; invalid members are ignored when at least one valid selector remains. :not() and nth-child(... of ...) use strict validation and reject the complete selector when any member is invalid. :where() arguments are validated but do not contribute specificity; :is() and :not() retain maximum argument specificity. Existing nested-function parsing remains bounded by maxCSSNestingDepth.

Grouped regressions were added to color_test.go for mixed valid/invalid lists, all-invalid forgiving lists, strict-list rejection, and :where() specificity. No new test file was created. Source/tests are committed on main; Go tests, gofmt, vet, and independent browser comparison remain unexecuted.

### Next increment L396

Audit CSS attribute selector parsing for namespace-aware wildcard local names, escaped identifiers, empty values, and case-sensitivity flags. Verify `i` and `s` flags, operator edge cases, and namespace matching against XML-resolved attribute names. Keep all tests in color_test.go.

## L396 — CSS attribute selector semantics (2026-12-16)

Completed an attribute-selector edge-case increment: empty quoted values are accepted for presence/equality and `|=` semantics; empty needles remain non-matching for `~=`, `^=`, `$=`, and `*=`. Wildcard namespace matching now evaluates every candidate attribute instead of relying on nondeterministic map iteration order. Added wildcard local-name support for namespace-qualified attribute selectors, no-namespace `|*`, and universal namespace `*|*`. The `i` flag performs ASCII-insensitive comparison while `s` retains case-sensitive matching.

Grouped regressions were added to color_test.go for empty/missing values, all six operators, `i`/`s` flags, namespace-specific wildcards, wildcard namespace candidates, and universal attribute matching. No new test file was created. Source and tests are committed on main; Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L397

Audit CSS selector matching semantics beyond attributes: XML element local-name/namespace handling, universal and namespace wildcard type selectors, `:nth-child(... of ...)` filtering, and sibling-position behavior when non-element nodes are present. Verify selector specificity and malformed-selector rejection. Continue grouped tests in color_test.go.

## L397 — CSS structural pseudo-class and An+B parsing (2026-12-16)

Hardened `An+B` formula whitespace handling: whitespace is accepted around the sign in the B term, but not inside integer tokens or between the coefficient and `n`. This prevents malformed forms such as `2 n` and `1 2` from being normalized into valid formulas. Hardened `nth-child(... of ...)` clause scanning to honor escaped identifiers/strings, balanced brackets and nested parentheses, and reject unmatched delimiters. Existing filtered sibling-position logic is now covered for selector lists and reverse positions. Added namespace-separated `:nth-of-type()` regressions for SVG and foreign elements.

Grouped regressions were added to color_test.go. No new test file was created. Source and tests are committed on main; Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L398

Audit selector-list parsing and compound matching for namespace-qualified universal selectors (`prefix|*`, `*|*`, `|*`), escaped namespace prefixes/local names, and default namespace application. Check that malformed selectors are rejected without matching a partial compound. Continue grouped tests in color_test.go.

## L398 — CSS namespace universal selectors and escaped delimiters (2026-12-16)

Hardened namespace-selector preprocessing so escaped pipe characters inside identifiers are preserved rather than mistaken for namespace separators. Added coverage for escaped namespaced local identifiers and for namespace-qualified universal element selectors: prefix|*, *|*, and |*. Regression cases verify namespace URI filtering and wildcard local-name behavior across SVG, foreign, and no-namespace elements.

Grouped regressions remain in color_test.go; no new test file was created. Source/tests are committed on main. Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L399

Audit escaped namespace prefixes (including escaped punctuation and hexadecimal escapes) and namespace resolution across nested functional pseudo-classes. Confirm default namespace application is limited to type/universal selectors and never leaks into attribute selectors. Add malformed escape and nested :is/:not/:where/:nth-child cases in color_test.go.

## L399 — nested CSS namespace resolution (2026-12-16)

Extended default namespace application into selector-list arguments of `:is()`, `:not()`, and `:where()`, and into the selector filter of `:nth-child(... of ...)` / `:nth-last-child(... of ...)`. The transformation is scoped to type and universal selectors; class, ID, and attribute selectors are not rewritten. Added regression cases for nested selector lists, compound selectors, filtered nth-child selectors, escaped hexadecimal namespace prefixes/local names, and malformed/unresolved escapes.

Implementation and grouped tests are committed on main. Tests remain in color_test.go; no test file was added. Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L400

Audit CSS namespace declarations and selector preprocessing end-to-end: escaped prefix decoding, duplicate/redeclared prefixes, malformed URI tokens, default namespace reset, and nested pseudo selector-list forgiving/strict behavior after namespace resolution. Check invalid prefixed selectors are discarded without affecting sibling selector-list entries. Keep regressions in color_test.go.

L399 follow-up: namespace resolution now retains the selector-list error policy of functional pseudo-classes. Invalid members are discarded for forgiving `:is()` / `:where()` lists, while an invalid member invalidates strict `:not()` lists. Added grouped regression coverage in color_test.go.

## L400 — CSS namespace declaration tokenization (2026-12-16)

Replaced whitespace-based `@namespace` parsing with token-aware scanning for quoted URI strings and `url(...)` values, including escaped content and nested parentheses. Prefix identifiers are decoded before insertion. Repeated prefix declarations update the binding; the reserved `xml` prefix cannot be rebound to a different URI, and `xmlns` declarations are rejected. Invalid declarations are skipped without discarding subsequent valid namespace declarations or following style rules. Added grouped regressions for quoted URI whitespace, URL forms, escaped prefixes, duplicate declarations, reserved prefixes, default namespace declarations, and invalid declaration isolation.

Tests remain grouped in color_test.go; no new test file was created. Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L401

Audit namespace scope and ordering: declarations after qualified style rules, `@import`/`@charset` ordering, multiple style elements, and whether namespace maps leak between style elements. Validate default namespace reset (`@namespace ""`) and escaped/unquoted URL parsing. Ensure malformed `@namespace` statements do not consume later rules and test namespace resolution through full stylesheet collection.

## L401 — CSS namespace scope and ordering (2026-12-16)

Extended unquoted `url(...)` namespace URI decoding to accept escaped whitespace while rejecting raw whitespace and invalid URL characters. Added integration regressions confirming namespace declarations are isolated per `<style>` element, late `@namespace` declarations do not retroactively bind subsequent qualified selectors, and an empty default namespace maps type/universal selectors to no namespace. Tests remain grouped in color_test.go; no new test file was created. Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L402

Audit namespace-aware selector matching end-to-end against XML expanded names: ensure element and attribute namespace matching uses namespace URI plus local name consistently, test default namespace exclusion from attributes, and verify `xml`/`xmlns` reserved namespace edge cases. Include escaped identifiers and wildcard namespace cases through actual stylesheet matching, not only helper-level tests.

## L402 — wildcard namespace selector matching audit (2026-12-16)

Fixed two end-to-end selector matching defects. Universal namespace type selectors no longer return early from compound matching, so subsequent class/ID/attribute/pseudo constraints are still evaluated. Universal namespace attribute selectors now evaluate candidate values for equality and other operators rather than treating any existing attribute as a match. Added grouped regressions for compound continuation, positive/negative attribute values, and presence matching.

Tests remain in color_test.go; no new test file was created. Go tests, gofmt, vet, and browser differential validation remain unexecuted.

### Next increment L403

Audit expanded-name consistency for XML-parsed nodes: local-name normalization, namespace URI matching, no-namespace attributes, XML namespace attributes (`xml:lang`, `xml:space`), and the reserved `xmlns` namespace. Add full stylesheet-level matching tests for exact, wildcard, and empty namespaces.
## L403 — XML expanded-name selector consistency (2026-12-16)

Audited the stylesheet selector path against the XML parser's expanded-name representation. Parsed element names retain their namespace URI and local name; namespaced attributes are keyed by expanded name, while unqualified attributes remain in the no-namespace key space. The reserved `xml` prefix is available to CSS namespace resolution, and the `xmlns` prefix is deliberately not bindable.

Added grouped end-to-end regressions to the existing `color_test.go` (no new test file):
- exact SVG element namespace plus `xml|lang` attribute matching;
- an alternate CSS prefix bound to the reserved XML namespace, matching `xml:space`;
- wildcard element namespace matching against XML-namespaced attributes;
- empty-namespace element and attribute selectors, including proof that the default XML namespace does not apply to unqualified attributes;
- proof that unqualified `[lang]` does not match `xml:lang`, and that an `xmlns` CSS namespace prefix cannot be bound;
- public `Render` pixel assertion confirming a namespace-selected declaration reaches raster output.

Status: regression-authored and committed; execution, gofmt, `go test ./...`, `go vet ./...`, and independent browser comparison remain outstanding. This increment does not claim complete XML Namespaces or CSS Selectors conformance.

### Next increment L404

Audit namespace-aware selector behavior inside nested functional pseudo-classes and selector-list error handling. Cover exact, wildcard, and empty namespaces within `:is()`, `:where()`, `:not()`, and `:nth-child(... of ...)`; verify forgiving versus strict invalid-member behavior remains unchanged after namespace resolution. Keep all cases grouped in `color_test.go`.

## L404 — Nested functional selector namespace resolution (2026-12-16)

Extended namespace resolution recursively through `:is()`, `:where()`, `:not()`, and the selector filter in `:nth-child()` / `:nth-last-child()`. The resolver now preserves forgiving selector-list behavior for `:is()` and `:where()` by discarding only members with unresolved prefixes, while `:not()` and `nth-child(... of ...)` remain strict. Explicit empty-prefix selectors such as `|rect` now resolve to the no-namespace URI without requiring an `@namespace ""` declaration.

Added grouped end-to-end coverage to `color_test.go` for exact SVG/custom namespace members, wildcard and empty namespace members, a nested `:is()` inside an `nth-child(... of ...)` filter, and rejection of a strict `:not()` list containing an undeclared prefix. The L403 raster assertion remains in the same module test file.

Status: source and regression tests committed. Go formatting, focused/full test execution, vet, and independent browser comparison have not been run; treat this increment as unverified.

### Next increment L405

Audit XML language and whitespace metadata as CSS selector inputs: `:lang()` inheritance from `xml:lang`, unqualified `lang` precedence, empty-value inheritance stops, case-insensitive language ranges, and namespace-qualified `[xml|lang]` selectors across nested SVG and foreign-namespace nodes. Keep tests in `color_test.go` and `xml_test.go` according to module ownership.

## L405 — XML language inheritance and namespace boundaries (2026-12-16)

Audited the existing `:lang()` path: language lookup walks the element-parent chain, checks the XML namespace `xml:lang` before the unqualified `lang` attribute on each element, and treats an explicitly empty value as an inheritance stop. Matching is ASCII case-insensitive and requires either an exact language tag or a hyphen-delimited subtag boundary. The parser retains per-element XML attributes in expanded-name form; no synthetic inherited attributes are written into child nodes.

Added a grouped end-to-end regression to the existing `color_test.go` for language inheritance from SVG into a foreign-namespace wrapper and back into SVG descendants; same-element `xml:lang` precedence over `lang`; inherited language on a foreign-namespace element; empty `xml:lang` stopping both ancestor inheritance and fallback to same-element `lang`; and the `en` versus `eng` subtag-boundary distinction. It also checks a namespace-qualified `[xml|lang]` selector.

Status: regression test committed. Formatting, focused/full Go tests, vet, and independent browser comparison remain unexecuted; behavior is not yet runtime-verified.

### Next increment L406

Audit effective `xml:space` processing rather than only XML attribute retention. Trace inherited `preserve` / `default` values through nested SVG and foreign-namespace containers, verify the scope reset behavior, and test text-node whitespace handling at rendering boundaries. Keep XML parsing assertions in `xml_test.go` and rendering/style assertions in the existing text-focused test module; do not create one-file-per-case tests.

## L406 — `xml:space` support boundary audit (2026-12-16)

Confirmed that XML parsing preserves `xml:space` as a per-element expanded-name attribute (existing `TestParseSVGPreservesXMLSpaceAndLangPerElement` in `xml_test.go` covers `preserve` / `default` and verifies that inherited values are not synthesized onto descendants). However, the rendering engine does not currently read the XML namespace `space` attribute, and the repository's text-layout plan explicitly states that SVG `text` / `tspan` rendering is not yet implemented. Therefore effective whitespace preservation cannot be truthfully marked as implemented at this stage; adding an unused inheritance helper would create dead code without changing observable SVG behavior.

Updated `docs/TEXT_LAYOUT_PLAN.md` Phase 2A to require `xml:space` in the text compatibility contract: retain its expanded-name value, compute effective inherited `default` / `preserve` when constructing the text tree, and define handling for unsupported values. No production code or redundant parser test was added in this audit increment.

Status: support boundary documented; SVG text whitespace behavior remains unsupported and must not be counted as complete protocol coverage. Pattern acceptance gates and the text plan's Phase 1 entry gate remain outstanding; no runtime test result is claimed.

### Next increment L407

Continue the SVG protocol audit on implemented non-text behavior while keeping the text plan's Pattern acceptance gate explicit. Prioritize a concrete SVG 1.1 / SVG 2 clause inventory with supported / partial / unsupported / unverified states and avoid claiming `xml:space` rendering conformance until the text pipeline is enabled.


## L481 — Marker percentage reference coordinates with nontrivial viewBox (2026-12-16)

Added `TestRenderMarkerPercentageReferenceCoordinatesMatchViewBoxUnits` to the consolidated `marker_test.go`. The fixture uses a non-zero-origin, non-square marker viewBox and `xMidYMid meet` letterboxing. It compares full RGBA output for percentage reference coordinates (50% / 25%) against their numeric viewBox-unit equivalents (4 / 1), checking that percentage resolution composes consistently with the marker content mapping. No production change is made in this regression-only increment.

Status: authored and committed; Go execution, gofmt, vet, and independent-renderer comparison have not been run. This is not a passing conformance result.

### Next increment L482

Audit marker placement across compound path subpaths for `marker-start`, `marker-mid`, and `marker-end` under a composed rotation, non-uniform scale, and skew. Compare rendered output against equivalent world-space geometry and keep all cases in `marker_test.go`. Change production code only if a concrete mismatch is established.


## L482 — Compound-subpath marker positions under affine transforms (2026-12-16)

Added `TestRenderCompoundSubpathMarkersUnderAffineTransformMatchWorldGeometry` to the existing `marker_test.go`. A two-subpath path exercises `marker-start`, `marker-mid`, and `marker-end` together with `orient="auto-start-reverse"` and `vector-effect="non-scaling-stroke"`. The fixture compares the complete raster against the same vertices transformed into world coordinates by a matrix combining non-uniform scale, shear, and translation. No production change is made because this increment adds an end-to-end equivalence regression rather than assuming a defect.

Status: authored and committed; Go execution, gofmt, vet, and independent-renderer comparison have not been run. Pixel equality remains unverified.

### Next increment L483

Audit closed and open subpath marker semantics in the same compound path: ensure start/end markers attach to the first and last vertices of the path data, while mid markers cover internal vertices and subpath boundaries according to SVG marker rules. Add focused raster assertions for each position and do not duplicate the affine-equivalence fixture.


## L483 — Marker endpoint semantics across compound and closed subpaths (2026-12-16)

The SVG 2 marker rules specify that `marker-start` and `marker-end` refer to the first and last vertices of the complete path data, while `marker-mid` applies to every other vertex. Added three focused render-level tests to the existing `marker_test.go`:

- `TestRenderMarkerStartAndEndUseWholeCompoundPathEndpoints` checks that start/end markers are not repeated at the endpoints of later/earlier open subpaths.
- `TestRenderMarkerMidCoversInteriorVerticesAcrossSubpathBoundary` checks both interior vertices adjacent to a subpath boundary and excludes the complete-path endpoints.
- `TestRenderClosedCompoundPathMarkersKeepGlobalEndpoints` checks global start/end placement for a path containing two closed subpaths.

The current index-selection logic agrees with the cited SVG 2 rule, so no production change is made in this test-only increment. Tests are authored but not executed; pixel assertions remain unverified.

### Next increment L484

Audit marker painting order and overlapping markers at closed-subpath vertices, especially the interaction between marker-mid and the global marker-start/marker-end positions. Add a raster fixture with distinguishable marker artwork/colors so ordering and coincident placement are observable.


## L484 — Closed-subpath marker overlap and paint order (2026-12-16)

Added two focused raster tests to the consolidated `marker_test.go`:

- `TestRenderClosedSubpathStartAndEndMarkersPaintInDefinedOrder` uses red start, lime mid, and blue end marker artwork. At the coincident start/end vertex of a closed subpath, the expected topmost paint is blue; internal vertices must show lime.
- `TestRenderMarkerMidPaintsAtClosedSubpathInteriorVerticesOnly` verifies mid markers at the closed subpath's interior vertices and excludes the global path endpoint.

These tests make overlap and paint order observable through distinct colors. They are authored but not executed; expected pixels are unverified. No production change is made until the behavior can be confirmed against runtime output and SVG 2.
  
### Next increment L485

Audit marker orientation at a closed path's coincident start/end vertex and at a sharp join, including `auto`, `auto-start-reverse`, and explicit angle behavior. Use asymmetric marker artwork so orientation differences are detectable.


## L485 — Marker orientation at starts and sharp joins (2026-12-16)

Added two orientation equivalence tests to the existing `marker_test.go`. The helper uses an asymmetric arrow so a half-turn or bisector rotation changes the raster visibly.

- `TestRenderMarkerAutoStartReverseMatchesExplicitHalfTurn` compares `auto-start-reverse` at a horizontal marker-start with explicit `180deg`.
- `TestRenderMarkerAutoSharpJoinMatchesExplicitBisectorAngle` compares `auto` at an east-to-north corner with explicit `-45deg`.

These are authored regression fixtures; no Go test, formatting, or independent renderer has been run. No production change is made in this increment.

### Next increment L486

Cover marker orientation angle units (`deg`, `grad`, `rad`, `turn`) and verify equivalent numeric orientations render identically. Also add a closed-path seam case for auto orientation where incoming/outgoing tangents wrap around the subpath.


## L486 — Explicit angle units and closed-path seam orientation (2026-12-16)

Added two grouped orientation checks to `marker_test.go`:

- `TestRenderMarkerExplicitAngleUnitsAreEquivalent` compares `100grad`, `1.5707963267948966rad`, and `0.25turn` against `90deg` using asymmetric marker artwork.
- `TestRenderMarkerAutoAtClosedSubpathSeamMatchesBisector` checks that the start vertex of a closed path combines the closing-segment incoming tangent with the first-segment outgoing tangent, matching the explicit bisector angle.

The fixtures are authored but not executed. Pixel equivalence and the seam tangent behavior remain unverified; no production code is changed.

### Next increment L487

Audit degenerate marker tangents: repeated consecutive vertices, entirely zero-length paths, and 180-degree reversals. Verify SVG-defined fallback behavior before changing implementation, with focused cases kept in `marker_test.go`.


## L487 — Degenerate marker tangent fixtures (2026-12-16)

Added two focused cases to `marker_test.go`:

- `TestRenderMarkerAutoRepeatedVertexInheritsNonZeroTangent` checks that an auto-oriented mid marker at a repeated vertex uses the adjacent non-zero eastward tangent.
- `TestRenderMarkerAutoAllZeroLengthPathMatchesZeroAngle` checks deterministic fallback for a path with no non-zero segment, compared with explicit zero degrees.

The 180-degree reversal case is deliberately not asserted yet: its exact SVG 2 fallback must be established before locking behavior into a pixel test. Both new fixtures are authored but not executed; no production change is made.

### Next increment L488

Resolve the specification-defined orientation at exact 180-degree reversals and confirm the handling of repeated zero-length segments at closed-path seams. Add tests only after the expected tangent rule is grounded.


## L488 — Reversal fallback and repeated zero-length vertices (2026-12-16)

SVG 2's marker orientation rule specifies that the direction at a vertex is the normalized sum of incoming and outgoing unit directions; when that sum is zero, the incoming direction is used. The path directionality rules also move past zero-length segments at segment boundaries. See [SVG 2 Painting — Rendering Markers](https://www.w3.org/TR/SVG2/painting/#RenderingMarkers) and [SVG 2 Paths — Path directionality](https://www.w3.org/TR/SVG2/paths.html#PathDirectionality).

Added two cases to the existing `marker_test.go`:

- `TestRenderMarkerAutoReversalUsesIncomingDirection` compares an exact east-to-west reversal with explicit `0deg`, the incoming eastward direction.
- `TestRenderMarkerAutoMultipleRepeatedVerticesKeepDirection` compares two consecutive zero-length vertices with a single repeated vertex, checking stable inherited direction.

The implementation's existing zero-sum fallback already selects the incoming vector, so this increment adds regression coverage without changing production code. Tests are authored but not executed.

### Next increment L489

Cover direction inheritance at the first and last vertices of open subpaths containing leading/trailing zero-length segments, and verify that a fully degenerate subpath uses the SVG-defined positive X-axis fallback.


## L489 — Open-subpath endpoint directionality (2026-12-16)

SVG 2 path directionality specifies that zero-length segments inherit direction from the nearest eligible non-zero segment within the same subpath. If the entire subpath has zero length, both endpoint directions align with the positive X axis. At an open-subpath start/end, automatic marker orientation follows the path direction. See [SVG 2 Paths — Path directionality](https://www.w3.org/TR/SVG/upcoming/paths.html#PathDirectionality) and [SVG 2 Painting — Rendering Markers](https://www.w3.org/TR/SVG/latest/painting.html#RenderingMarkers).

Added three tests to the existing `marker_test.go`:

- `TestRenderMarkerAutoStartSkipsLeadingZeroLengthSegments`
- `TestRenderMarkerAutoEndSkipsTrailingZeroLengthSegments`
- `TestRenderMarkerAutoAllZeroLengthEndUsesPositiveXAxis`

These compare automatic orientation against explicit `0deg`. No production change was made in this increment. Tests are authored but not executed.

### Next increment L490

Audit multi-subpath boundaries and closed-subpath seam behavior when zero-length segments occur immediately before or after the closepath vertex. Verify that tangent lookup never leaks across a moveto boundary, while closed-subpath lookup wraps only within the closed subpath.


## L490 — Zero-length directions at moveto boundaries and closed seams (2026-12-17)

Audited marker tangent lookup against SVG 2 Path directionality. Zero-length segments inherit directions only from eligible segments in the same subpath; a wholly degenerate open subpath falls back to the positive X axis. A closed subpath may wrap direction lookup across its own closepath seam, including repeated zero-length segments at the seam. A following moveto starts an independent subpath and must not supply a tangent to the preceding one. See [SVG 2 Paths, §9.4 Path directionality](https://www.w3.org/TR/SVG/paths.html#PathDirectionality) and [§9.5.3 Zero-length path segments](https://www.w3.org/TR/SVG/paths.html#ZeroLengthPathSegments).

Added one grouped table-driven regression to the existing `marker_test.go`: `TestMarkerOrientationZeroLengthDirectionsStayWithinSubpathAndWrapClosedSeams`. It checks a fully degenerate open subpath, the independent direction of the following open subpath, and both start/end marker orientations at a closed seam with repeated leading/trailing zero-length segments. No new test file or production change was needed.

Status: regression authored; gofmt, focused/full Go tests, vet, and independent renderer comparison have not been run. Treat expected angles as unverified until runtime execution.

### Next increment L491

Audit the actual path-geometry tangent arrays produced for cubic and quadratic curves at zero-length boundaries, including coincident control points and a zero-length segment adjacent to a non-zero curve. Verify that parser-generated incoming/outgoing vectors agree with the SVG 2 segment-direction rules, not merely the markerOrientation fallback logic. Keep all cases in `marker_test.go` and change production code only when a concrete mismatch is demonstrated.


## L491 — Parser-generated curve tangents around zero-length segments (2026-12-17)

Extended the marker directionality audit from the orientation resolver to the actual tangent metadata emitted by parsePath. Added TestMarkerOrientationUsesParserCurveTangentsAcrossZeroLengthSegments to the existing marker_test.go. Its grouped cases cover zero-length cubic and quadratic segments at an open-subpath start, an interior zero-length cubic between non-zero line segments, and a non-zero cubic whose coincident control points require endpoint-direction fallback. The assertions pass the parser-produced vertices/incoming/outgoing arrays directly into markerOrientation, so they exercise the parser-to-marker contract rather than hand-built tangent vectors.

No production change was made: the audit has only established the intended expectations in source tests. Status: authored but unverified; gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding.

### Next increment L492

Audit zero-length elliptical arc commands and degenerate arc parameters at marker vertices. Confirm the parser preserves the required zero-length vertex while leaving tangent metadata undefined for inheritance, and that SVG arc fallback cases (rx=0, ry=0, coincident endpoints) produce the correct line or omitted-segment behavior. Keep all cases in marker_test.go and existing path tests; do not add a new test file.


## L492 — Degenerate elliptical arcs and marker vertices (2026-12-17)

Audited SVG 2 arc endpoint behavior. An elliptical arc with either radius equal to zero is rendered as a straight line, so its marker tangent must be the line direction. An arc whose endpoint equals its current point is omitted entirely; it must not introduce an extra coincident vertex or marker. See [SVG 2 Paths, elliptical arc implementation notes](https://www.w3.org/TR/SVG/paths.html#ArcOutOfRangeParameters).

Fixed the parser in path.go so a same-endpoint arc does not append a synthetic vertex or tangent entry. Zero-radius arcs continue through the existing line fallback and retain their endpoint tangent. Added TestMarkerOrientationArcDegeneraciesFollowSVGPathRules to the existing marker_test.go, covering vertical and horizontal zero-radius arcs plus omission of a same-endpoint arc between ordinary line segments.

Status: production change and grouped regression authored; gofmt, focused/full Go tests, vet, and independent renderer comparison have not been run. Runtime behavior remains unverified.

### Next increment L493

Audit arc endpoint tangent calculations for radii correction, sweep direction, and rotated ellipses. Compare analytic incoming/outgoing vectors with numerically sampled points near both endpoints, and verify marker orientation for each sweep/large-arc combination. Keep arc parser and marker assertions grouped in existing path/marker test files.


## L493 — Elliptical arc tangent oracle: all sweep/large-arc combinations (2026-12-17)

Reviewed the existing analytic endpoint-derivative oracle in marker_test.go against SVG 2's arc selection rules. The four-case matrix already checks positive small/large sweeps and reverse small/large sweeps, but its reverse traversal from the alternate endpoint incorrectly left largeArc=false. For the 20° to 100° endpoint pair traversed in the negative direction, the selected sweep is 280° and therefore requires large-arc-flag=1. Corrected the fixture to set largeArc=true; without this, the independent ellipse derivative oracle described a different arc from the one requested by the SVG flags.

No production change was justified by this audit. Existing tests also cover rotated ellipses, radii correction, and analytic endpoint derivatives. Runtime execution remains unavailable in this environment; gofmt, focused/full Go tests, and vet are still unverified.

### Next increment L494

Inspect arc tangent stability near semicircle boundaries and extreme but finite ellipse eccentricities. Add scale-aware derivative assertions for values close to 180° and for very small/large radii, ensuring finite nonzero endpoint directions and agreement with independent parameterized derivatives. Keep tests in marker_test.go and path_parser_test.go.


## L494 — Semicircle-boundary and scale-stability arc tangents (2026-12-17)

Added TestArcMarkerTangentsRemainStableNearSemicircleAcrossScales to the existing marker_test.go. The table probes arcs immediately below and above 180 degrees for both sweep directions, with the corresponding large-arc flags. Each case compares analytic endpoint tangents with independently computed rotated-ellipse derivatives using normalized cross/dot checks. The same geometry is tested at radii scaled by 1e-150, 1, and 1e150 to expose underflow/overflow or scale-dependent direction errors while keeping coordinates finite.

No production change was made because this source-level audit has not demonstrated a concrete mismatch. Test execution, gofmt, full Go tests, vet, and independent renderer comparison remain outstanding.

### Next increment L495

Extend the numerical oracle to highly eccentric ellipses (very small minor radius relative to major radius), including endpoint angles near extrema where one derivative component approaches zero. Verify finite, nonzero, correctly oriented endpoint tangents and test the radii-correction boundary when the endpoint chord is just above, equal to, and just below the nominal ellipse diameter. Keep tests in marker_test.go and path_parser_test.go.


## L495 — High-eccentricity ellipse endpoint tangents (2026-12-17)

Added TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses to the existing marker_test.go. It exercises 1e12 major/minor radius ratios in both orientations (wide and tall ellipses), rotated in the plane, with endpoints close to the ellipse's x/y extrema. The test compares returned endpoint directions with independently evaluated parametric ellipse derivatives and rejects zero, NaN, or infinite vectors.

This increment is test-only: no production mismatch has been established. The test is authored but unverified; gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding.

### Next increment L496

Audit automatic SVG arc radii correction around the feasibility boundary. Add table-driven cases for endpoint chords just below, exactly at, and just above the diameter implied by the supplied radii, with rotated and eccentric ellipses. Verify corrected geometry remains finite and endpoint tangents agree with the selected sweep. Keep assertions in marker_test.go and path_parser_test.go.


## L496 — Automatic arc radii-correction feasibility boundary (2026-12-17)

Added TestArcMarkerTangentsRemainFiniteAcrossRadiiCorrectionBoundary to marker_test.go and TestCorrectArcRadiiAtChordFeasibilityBoundary to path_parser_test.go. Cases place the endpoint half-chord just below, exactly at, and just above the supplied x-radius. The parser-level test verifies radii remain unchanged at/below the boundary and both radii scale together above it; the marker-level test checks finite, nonzero endpoint directions for both sweep directions on a rotated eccentric ellipse.

These are authored regression tests only. No production change is claimed. gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding.

### Next increment L497

Extend radii-correction tests to rotated chords with both local x and y components, including eccentric radii where only one normalized component dominates. Check the hypot-based feasibility calculation against an independent scaled reference and verify marker tangents remain finite after correction. Keep tests in existing marker_test.go and path_parser_test.go.


## L497 — Rotated two-component radii correction and eccentricity (2026-12-17)

Added TestCorrectArcRadiiForTwoComponentRotatedChords to path_parser_test.go and TestArcMarkerTangentsRemainFiniteForRotatedCorrectionComponents to marker_test.go. The parser test covers balanced normalized components and cases where either normalized axis dominates, including radius ratios up to 1e240. Its expected correction factor is computed from the fixture's normalized coordinates with an independent hypot oracle. The marker test rotates endpoint chords with both local components nonzero and checks finite, nonzero endpoint tangents for both sweep directions.

The expected-factor oracle was deliberately expressed from normalized fixture coordinates to avoid underflow in the test itself at extreme eccentricity. Tests are authored but unverified; gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding. No production change is claimed.

### Next increment L498

Review the arc correction and tangent pipeline for representable extreme eccentricities where scaling a minor radius may underflow to zero. Add focused tests that distinguish valid finite geometry from geometry whose required intermediate cannot be represented. Then assess whether a production fallback or a clearly defined invalid-geometry result is required.


## L498 — Extreme eccentricity tangent representability (2026-12-17)

Inspection found a concrete marker-tangent failure: when one corrected radius divided by the common normalization scale underflows to zero, the generic arc-center path returned zero tangents. For exact diameter chords aligned with the major axis, the endpoint directions remain mathematically well-defined. Added a narrow analytic fallback in arcEndpointTangents for both major-axis orientations, and TestArcMarkerTangentsSurviveExtremeEccentricScaling in marker_test.go checks both sweep directions and unit/opposite endpoint directions at radius ratios of 1e600.

This is a targeted representability fallback, not a general solution for all extreme eccentric arcs. Tests are authored but unverified; gofmt, focused/full Go tests, vet, and renderer comparison remain outstanding.

### Next increment L499

Exercise near-diameter, non-exact chords at extreme eccentricity, where the normalized minor radius underflows but the center offset is nonzero. Determine whether a stable analytic formulation can preserve useful tangent directions; otherwise explicitly characterize the unsupported numerical boundary without returning misleading finite directions.


## L499 — Near-diameter extreme-eccentricity marker tangents (2026-12-17)

A second representability failure was found beyond the exact-diameter case: the common normalization can underflow the minor radius and the corresponding normalized chord component even when their ratio in ellipse coordinates remains representable. The generic center calculation then loses the endpoint parameter coordinates.

Added an ellipse-space fallback in arcEndpointTangents for this underflow path. It computes endpoint ellipse coordinates from xp/rxCorrected and yp/ryCorrected, derives the center offset in dimensionless ellipse space, and scales each derivative before rotating it. Added TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity in marker_test.go for both minor-axis orientations, both large-arc choices, and both sweep directions.

This fallback is limited to cases where common-scale normalization loses a radius; ordinary arcs continue through the existing path. Tests remain unverified; formatting, Go tests, vet, and renderer comparison are outstanding.

### Next increment L500

Add an independent high-precision or analytically derived tangent-direction oracle for the new fallback, including rotated cases. Check that large-arc and sweep combinations produce the expected direction, not merely nonzero finite vectors. Review correction-boundary rounding and reject any fallback case whose ellipse-space coordinates are not finite or geometrically consistent.


## L500 — Independent ellipse-derivative tangent oracle (2026-12-17)

Added TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle to marker_test.go. It independently constructs the unit-circle center from the normalized half-chord, derives start/end ellipse parameter coordinates, evaluates the analytic ellipse derivative, normalizes it, and compares tangent direction for all large-arc/sweep combinations and both minor-axis orientations at extreme eccentricity.

A non-axis-aligned rotation was not used for the extreme-ratio fixture: at ratios beyond float64's dynamic range, rotating the tiny-axis component into coordinates dominated by the major axis destroys that component before the function under test receives it. This is an input-representation limit, not a reason to weaken the oracle. Existing moderate-eccentricity rotated tests continue to cover rotation separately.

The test and oracle are authored but unverified; gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding. No production change is claimed for L500.

### Next increment L501

Audit correction-boundary rounding and the ellipse-space fallback's preconditions. Add tests for just-inside/just-outside feasibility, non-finite ellipse-space coordinates, and endpoint geometry consistency. Confirm that invalid or unrepresentable cases return zero tangents rather than fabricated directions; make a production change only if a reproducible defect is found.


## L502 — SVG 2 CSS path geometry property

- Added a shared `svgPathData` resolver so path geometry is resolved through the existing CSS property cascade rather than reading only the XML `d` attribute.
- Supports the SVG 2 CSS Geometry Properties `d: path("...")` form, including CSS string escape decoding, and `d: none`.
- Routed path rendering, exact geometry bounds, and marker path extraction through the same resolved path data so CSS geometry cannot disagree between painting and geometry-dependent features.
- Added grouped regressions to the existing `path_parser_test.go`: CSS path() overrides the presentation attribute, exact path bounds follow the computed value, rendered pixels use the CSS geometry, `d:none` disables geometry, and malformed path() values fail explicitly. No new test file was created.

**Status: source and regression tests committed — not executed.** Focused/full Go tests, gofmt, vet, and independent browser comparison remain outstanding.

### Next increment L503

1. Audit the CSS `d` property's initial, inherited, and invalid-at-computed-value behavior against the current SVG 2 Geometry Properties draft.
2. Extend the shared resolver to stylesheet declarations and selector precedence with an end-to-end style-element pixel regression.
3. Cover escaped CSS path strings, whitespace, commas, and function-token boundaries without accepting malformed CSS tokens.
4. Verify CSS `d` participates consistently in clipPath geometry, marker placement, and objectBoundingBox calculations.
5. Run focused path/clip/marker tests, full `go test ./...`, and `go vet ./...` when a compatible Go environment is available; keep reference-renderer evidence separate.


## L503 — CSS stylesheet cascade and escaped path strings

- Added an end-to-end stylesheet regression for SVG 2 CSS geometry property `d`: a class selector's `d: path(...)` overrides the presentation attribute.
- Covered author stylesheet `!important` over a normal presentation attribute and inline `!important` over stylesheet `!important`, verifying the computed geometry with rendered-pixel assertions.
- Added CSS hexadecimal string escape coverage (`\\4D` decodes to the path command `M`) and a direct non-inheritance regression for `d`.
- Kept all new cases in the existing `path_parser_test.go`; no new test file was created.

**Status: regression tests authored and committed; not executed.** The existing cascade implementation is exercised, but full CSS grammar validation, invalid-at-computed-value handling, and integration with clipPath/objectBoundingBox remain open.

### Next increment L504

1. Audit the CSS `d` property grammar and invalid declaration handling: malformed CSS values must not silently become path data or override a valid lower-priority declaration.
2. Verify stylesheet and inline custom-property / CSS-wide keyword interactions for `d`, distinguishing CSS declaration invalidity from malformed SVG path data.
3. Add an end-to-end clipPath regression using stylesheet-provided `d: path(...)`; verify the target's clipped pixels follow the computed path geometry.
4. Verify computed CSS path geometry is used by objectBoundingBox calculations and Marker placement.
5. Continue in existing path/clip/marker test files, and run focused/full Go tests, gofmt, and vet when an executable Go workspace is available.


## L504 — CSS path geometry in clipPath and objectBoundingBox

- Added a clipPath userSpaceOnUse regression where a stylesheet selector supplies `d: path(...)`; rendered clip pixels confirm the computed CSS geometry replaces the presentation-attribute path.
- Added an objectBoundingBox regression where the target path's CSS `d` moves its geometry and therefore changes the target bounding box used to map the clipPath. Pixel assertions distinguish the computed bounds from the legacy attribute bounds.
- Grouped both cases in the existing `clip_test.go`; no new test file or production code change was needed because L502 routed clip rendering and exact target bounds through the shared `svgPathData` resolver.

**Status: regression tests authored and committed, not executed.** Marker placement integration and CSS declaration grammar/invalid-value handling remain open.

### Next increment L505

1. Add a stylesheet-driven CSS `d` path with `marker-start`, `marker-mid`, and `marker-end`; verify marker locations and tangents follow computed rather than presentation-attribute geometry.
2. Audit CSS custom properties and CSS-wide keywords used by `d`, including invalid/unresolved values and fallback behavior.
3. Separate CSS declaration grammar validation (`none | path(<string>)`) from SVG path-data parsing so malformed CSS values do not get misinterpreted as legacy path data.
4. Keep path/marker/clip tests in existing module files and run focused/full Go tests, gofmt, and vet when possible.


## L505 — CSS path geometry and marker placement

- Added an end-to-end stylesheet-driven `d: path(...)` regression with distinct `marker-start`, `marker-mid`, and `marker-end` paints.
- Pixel assertions verify all three markers are placed at vertices from the computed CSS path rather than the legacy presentation-attribute path.
- Grouped the regression in the existing `marker_test.go`; no new test file or production change was needed because L502 routes marker path extraction through `svgPathData`.

**Status: regression authored and committed, not executed.** CSS custom-property expansion, CSS-wide keyword behavior, and invalid CSS declaration handling remain open.

### Next increment L506

1. Audit `d` with `var()`, custom properties, `inherit`, `initial`, `unset`, and `revert`; confirm `d` remains non-inherited unless explicitly requested by a CSS-wide keyword.
2. Validate the CSS Geometry Properties grammar before path parsing: accept only `none` or a syntactically valid `path(<string>)` CSS value; do not reinterpret invalid CSS values as legacy path-data.
3. Define how invalid SVG path data inside a syntactically valid CSS path() is surfaced, separately from invalid CSS declarations.
4. Add focused tests in existing path_parser_test.go and marker_test.go; retain the clipPath integration coverage in clip_test.go.
5. Run focused/full Go tests, gofmt, and vet when a local Go workspace is available.


## L506 — CSS-wide keywords for SVG d geometry

- Extended the shared path geometry resolver for CSS-wide keywords: `initial`, `unset`, and `revert` resolve to the initial `none` value because `d` is non-inherited. `revert-layer` is explicitly rejected until the cascade can resolve its layer context.
- Explicit `inherit` now resolves the parent's computed `d` recursively; ordinary absence of a child declaration still does not inherit.
- Added grouped tests in the existing `path_parser_test.go` for initial/unset/revert behavior and explicit inheritance from a parent style or presentation value.
- Unresolved `var()` now resolves to the initial `none` value for CSS `d` at computed-value time; `revert-layer` still returns an explicit error until layer-aware cascade resolution is implemented.

**Status: source and regression tests committed — not executed.** The current CSS engine does not yet implement custom-property substitution for `d`; CSS invalid-declaration rollback and exact `revert-layer` cascade-origin behavior require further integration with the declaration cascade.

### Next increment L507

1. Implement or reuse a shared CSS custom-property resolver before `svgPathData` consumes computed `d`; support nested `var()`, fallback arguments, and cycle detection.
2. Ensure unresolved/cyclic variable substitutions invalidate the declaration and allow the cascade to select the next valid declaration rather than abort rendering.
3. Correct `revert` and `revert-layer` using origin/layer-aware cascade candidates instead of treating both as unconditional initial values.
4. Validate CSS `d` grammar before it enters SVG path parsing, preserving presentation-attribute fallback for invalid CSS declarations.
5. Keep tests grouped in existing path/clip/marker files; execute focused and full tests when a local Go workspace is available.


## L507 — CSS custom properties in SVG path geometry

- Added custom-property lookup with CSS case-sensitive names, stylesheet/inline cascade selection, and inherited lookup through ancestor nodes.
- Added nested `var()` substitution, fallback arguments, recursive expansion, cycle detection, and a bounded nesting depth.
- Routed the SVG `d` geometry resolver through variable substitution before interpreting `none` or `path(...)`.
- Added grouped path parser tests for inline variables, nested fallback, inherited variables, cyclic references, and stylesheet-driven rendering in the existing `path_parser_test.go`.

**Status: source and regression tests committed — not executed.** Invalid-at-computed-value cascade rollback, layer-aware `revert-layer`, and full CSS tokenization remain open; the current implementation reports unresolved/cyclic variables when no fallback is provided.

### Next increment L508

1. Validate CSS `d` declaration grammar at cascade time and distinguish invalid CSS values from invalid SVG path-data.
2. Make invalid variable substitution invalidate only the winning declaration, allowing a lower-priority valid `d` declaration to win where the cascade model supports it.
3. Add CSS custom property case-sensitivity, escaped-name, whitespace, and nested-function regressions.
4. Implement layer-aware `revert-layer` and origin-aware `revert` without treating them as unconditional initial values.
5. Keep regressions grouped in existing path/clip/marker tests; execute focused/full tests and format checks when a local Go workspace is available.


## L508 — CSS d declaration grammar and computed-value invalidation

- Added a dedicated CSS d declaration grammar gate: only none, CSS-wide keywords, and path(<quoted string>) (or deferred var() substitution) are admitted as CSS declarations.
- Invalid authored CSS d declarations are discarded by the shared declaration parser, allowing earlier valid declarations or the SVG presentation attribute to remain effective.
- Distinguished CSS-sourced d values from legacy presentation attributes. After variable substitution, malformed CSS values and unresolved/cyclic variables resolve to none for this non-inherited property instead of being passed to the SVG path-data parser.
- Added grouped tests in the existing path_parser_test.go for invalid CSS fallback, variable invalidation, valid expansion, and grammar acceptance/rejection.

Status: source and regression tests committed — not executed. Full CSS tokenizer conformance, layer-aware revert-layer, and origin-aware revert remain follow-up work.

### Next increment L509

1. Correct custom-property cascade ordering across inline declarations, stylesheet specificity, and !important; preserve custom-property case sensitivity.
2. Add escaped custom-property names and CSS whitespace/escape regressions.
3. Implement layer-aware revert-layer using existing parsed layer metadata where possible.
4. Verify stylesheet declaration parsing also uses the strict d grammar gate and add stylesheet invalid-declaration fallback tests.
5. Keep tests in existing module files and run gofmt/focused/full Go tests when a local checkout is available.


## L509 — Custom-property cascade and escaped var() names

- Reworked custom-property lookup to compare matching stylesheet declarations and inline declarations as cascade candidates rather than selecting stylesheet and inline values in separate ad-hoc steps.
- Added cascade ordering for important declarations, inline style precedence, selector specificity, declaration/source order, and reversed layer priority for important declarations.
- Decoded CSS escapes in custom-property names referenced by var(), preserving case-sensitive custom-property identity.
- Added grouped regressions for inline-vs-stylesheet priority, important stylesheet declarations, important layer reversal, escaped names, and case sensitivity in the existing path_parser_test.go.

Status: source and regression tests committed — not executed. The cascade model remains limited to author stylesheet and inline style data represented by this renderer; user-agent and user origins, scopes, and complete CSS tokenizer behavior remain outside this increment.

### Next increment L510

1. Audit nested layer ordering and unlayered-vs-layered normal/important declarations for custom properties.
2. Support escaped custom-property declaration names consistently with escaped references.
3. Resolve CSS-wide keywords on custom properties, including guaranteed-invalid initial values and inherited unset.
4. Add stylesheet-level invalid d declaration regressions and ensure CSS declaration parsing is shared consistently.
5. Run gofmt and focused/full tests when a local Go checkout is available.


L509 test-fixture correction: CSS escaped custom-property references and declaration names use a single CSS backslash in the Go test string, so the regression exercises identifier escape decoding rather than an escaped literal backslash.


## L510 — CSS-wide keywords on custom properties

- Implemented the inherited computed-value behavior of custom-property inherit and unset.
- Implemented the guaranteed-invalid initial value for custom properties; a var() reference now activates its fallback when the winning custom-property declaration is initial.
- Added grouped tests for explicit inheritance, unset inheritance, initial with fallback, and initial without fallback in the existing path parser test file.

Status: source and regression tests committed — not executed. Exact revert and revert-layer rollback for custom properties still require origin/layer candidate filtering; nested layer ordering and complete CSS tokenization remain under audit.

### Next increment L511

1. Implement layer-aware revert-layer for custom-property declarations by excluding the current layer's candidate and resolving the next eligible candidate.
2. Define the supported author-origin behavior of revert without pretending user-agent/user-origin declarations exist in this renderer.
3. Add nested-layer and unlayered-vs-layered normal/important regressions.
4. Ensure stylesheet and inline style parsing share consistent declaration validation for CSS d.
5. Run gofmt and focused/full Go tests when a local Go checkout is available.


## L511 — Custom-property revert and revert-layer

- Changed custom-property resolution to retain the complete set of matching author-origin candidates and recalculate the winner after CSS-wide rollback keywords.
- Implemented revert-layer by excluding all declarations in the winning cascade layer (the inline style attribute is modeled as a separate candidate layer) and resolving the next candidate.
- Implemented author-only revert: since this renderer currently has no user or user-agent custom-property origin candidates, revert exposes the inherited computed custom-property value; var() fallback applies when that value is guaranteed-invalid.
- Added grouped tests for reverting a named layer, reverting an unlayered declaration to a layered declaration, and author-origin revert fallback.

Status: committed, not executed. The implementation is scoped to the renderer's represented author styles; it does not claim full cross-origin cascade support. Nested-layer grouping and the exact CSS cascade ordering around inline important declarations remain audit items.

### Next increment L512

1. Verify nested layer rollback and anonymous layer behavior.
2. Reconcile inline important ordering with layered author-important declarations.
3. Add stylesheet d: revert-layer / d: revert behavior tests, not only custom-property tests.
4. Audit CSS-wide keyword behavior for the d property and presentation attributes.
5. Run gofmt and focused/full Go tests when a local Go checkout is available.


L511 semantic correction: author-origin revert on an inherited custom property now falls back to the parent's computed custom property value when no lower-origin declaration is represented. Added a regression for inherited parent value; no longer describes revert as unconditionally guaranteed-invalid.


## L512 — Layer rollback regression expansion

- Added nested named-layer rollback and anonymous-layer rollback regressions.
- Added a regression for layered important custom-property declarations versus inline important declarations, documenting the current cascade-layer priority model.
- Cleaned up L511 revert documentation: custom properties inherit, so author-origin revert exposes the parent's computed value when no lower-origin declaration is represented; it is not unconditionally the guaranteed-invalid value.

**Status: tests and documentation committed — not executed.** These cases require execution against the renderer before claiming full CSS Cascade conformance.

## L656 — Correct inline-important cascade precedence (2026-12-17)

- Corrected custom-property candidate ranking so an inline style declaration wins over every stylesheet declaration at the same importance, including declarations in an early cascade layer marked !important.
- Retained reversed layer ordering for stylesheet-important declarations: an earlier layer wins over a later layer, and layered important declarations win over unlayered important declarations.
- Updated the grouped path_parser_test.go rollback/cascade matrix with inline-important, layer-order, and layered-vs-unlayered important cases. No per-case test file was added.

**Status: source and regression tests committed — not executed.** Run focused go test, go test ./..., go vet ./..., and independent browser comparisons when a local Go checkout is available. This correction does not claim full CSS Cascade conformance; origin, animation, transition, scoping, and unsupported stylesheet syntax remain outside the renderer's current profile.

## L657 — Cascade layers for ordinary stylesheet properties (2026-12-17)

- Extended stylesheetProperty so CSS cascade layer priority is resolved before selector specificity for ordinary properties, not only custom properties.
- Normal declarations prefer later layers and unlayered declarations; important declarations reverse layer order, with earlier layered declarations ahead of later layers and unlayered important declarations.
- Added a grouped stylesheetProperty regression matrix to the existing path_parser_test.go, including a case proving layer order outranks selector specificity. No new test file was created.

**Status: source and tests committed — not executed.** The next audit should cover CSS-wide rollback keywords on ordinary properties and the interaction of presentation attributes, stylesheet rules, and inline declarations. Local gofmt, focused/full Go tests, vet, and browser comparison remain outstanding.

## L658 — CSS-wide rollback for ordinary stylesheet properties (2026-12-17)

- Extended stylesheetProperty to resolve revert-layer by removing the winning cascade layer and re-running the candidate comparison, including unlayered declarations as their own rollback layer.
- Ordinary-property revert now suppresses the stylesheet author declaration in styleProperty instead of accidentally exposing a lower-priority presentation attribute. The caller receives an absent declaration and can apply its property-specific inherited/initial behavior; complete origin rollback across user/UA origins remains unsupported.
- Added grouped regression tests to path_parser_test.go for prior-layer reveal, removal of all declarations in a layer, revert suppression, and unlayered revert-layer.

**Status: source and tests committed — not executed.** This is scoped author-stylesheet rollback support, not full CSS origin rollback. Local gofmt, focused/full Go tests, vet, and browser comparison remain outstanding.

## L659 — Correct non-inherited opacity computation (2026-12-17)

- Corrected styleFor initialization so `opacity` starts at its initial value (1) instead of being copied from the parent computed style. Group opacity remains a compositing operation; descendants must not inherit the group's opacity as a property value.
- Preserved inherited behavior for `fill-opacity`; explicit `opacity: inherit` copies the parent's computed opacity, while `initial` and `unset` use 1.
- Added a grouped styleFor regression matrix to path_parser_test.go for absent, inherit, initial, unset, and a neighboring inherited property control.

**Status: source and tests committed — not executed.** This is a targeted computed-value correction; continue auditing remaining SVG properties and verify group compositing with rendered output.

## L660 — SVG stroke and visibility CSS-wide keywords (2026-12-17)

- Added explicit `initial`, `inherit`, and `unset` computation for stroke-linecap (butt), stroke-linejoin (miter), stroke-miterlimit (4), stroke-dasharray (none), stroke-dashoffset (0), fill-rule/clip-rule (nonzero), and visibility (visible).
- `vector-effect` is treated as non-inherited: initial/unset resolve to none; explicit inherit copies the parent value.
- Added grouped regression coverage in path_parser_test.go, including inherited-property and non-inherited-property contrasts.

**Status: source and tests committed — not executed.** Rendering-level checks and complete property-wide keyword auditing remain outstanding.

## L661 — Paint, currentColor and marker CSS-wide keywords (2026-12-17)

- Added consolidated regression coverage for `fill`, `stroke`, `color` and marker-start/mid/end across `initial`, `inherit` and `unset`.
- Verified paint references are preserved on inheritance, cleared by initial paint values, and currentColor follows inherited/initial black behavior.
- Verified marker properties use `none` as initial value and inherit the parent marker for `inherit`/`unset`.

**Status: tests committed — not executed.** The marker-specific cascade helper still needs layer and rollback integration; this increment establishes CSS-wide keyword behavior only.

## L662 — Marker cascade layers and rollback (2026-12-17)

- Reworked marker shorthand/longhand candidate selection to honor normal and important cascade-layer ordering before specificity.
- Marker declarations now exclude the entire winning layer for `revert-layer`, including declarations contributed by the `marker` shorthand. An unlayered rollback reveals the strongest remaining named-layer declaration.
- Added grouped regression tests for normal/important layers, unlayered important precedence, shorthand rollback, inline important declarations and presentation hints.
- `revert` currently falls back to inherited marker state because lower-origin marker values are not modeled separately.

**Status: implementation and tests committed; tests not executed.**

## L663 — Marker custom-property values and unlayered rollback (2026-12-17)

- Fixed `revert-layer` candidate exclusion to normalize unnamed rules to the unlayered bucket and to exclude inline declarations from that same bucket on retry.
- Presentation attributes participate as low-order, zero-specificity unlayered author hints, so unlayered rollback removes them together with other declarations in that layer.
- Marker computed values now resolve `var()` after cascade selection, using inherited `<use>` custom-property fallback scopes; invalid/cyclic substitutions fall back to the inherited marker value.
- Added grouped tests for inline and stylesheet custom properties, `var()` fallback and cyclic-value recovery.

**Status: source and tests committed; not executed.**


## L664 — Preserve computed opacity for explicit inheritance (2026-12-17)

- Fixed isolated g/svg rendering contexts to pass the container's computed opacity value as the inherited style context for descendants. Descendant properties still resolve opacity to its initial value when absent or unset; only an explicit opacity: inherit consumes the parent's computed value.
- Added grouped render-level regressions to the existing group_opacity_test.go: explicit inheritance on a leaf shape, explicit inheritance on a nested group, and a control proving ordinary children still receive only one group-opacity composite.
- This preserves the distinction between the non-inherited CSS property and the separate group compositing operation.

**Status: source and regression tests committed on main; not locally executed.** Run the focused opacity tests, go test ./..., and go vet ./... when a Go execution environment is available. Independent SVG renderer comparison remains outstanding.


## L665 — Apply opacity to use-element shadow groups (2026-12-17)

- Extended the isolated group-opacity render path to SVG use elements. When a use element has opacity below 1, its referenced shadow subtree is rendered to a temporary surface and composited once with the use element's computed opacity.
- The inherited style context passed into the referenced subtree retains the use element's computed opacity, allowing explicit opacity: inherit in the instance to resolve against its host.
- Added TestUseOpacityCompositesReferencedSubtreeOnce to the existing group_opacity_test.go. The fixture uses overlapping referenced children and checks both overlap and single-child alpha to distinguish group opacity from per-child opacity.
- SVG 2 Rendering Model identifies use as a compositing group for its shadow content and lists use among elements to which opacity applies.

**Status: source and regression test committed on main; test execution and browser/renderer differential validation remain pending.**


## L666 — Verify marker-level opacity isolation (2026-12-17)

- Audited renderMarkers: marker opacity is computed from the marker definition tree, reset in the marker content style context, and applied once after rendering the complete marker viewport. This is intentionally separate from the referencing shape's opacity.
- Added TestMarkerOpacityCompositesOverlappingChildrenOnce to marker_test.go. Two overlapping opaque marker children distinguish a single marker composite from repeated per-child opacity.
- No production change was needed in this increment; the existing marker isolation path is now covered by a focused render regression.

**Status: regression test and documentation committed on main; execution and independent renderer comparison pending.**


## L667 — Apply group opacity to anchor containers and verify symbol instances (2026-12-17)

- Added SVG `a` to the shared container opacity isolation path. Its children render into one temporary surface when the anchor's computed opacity is below 1, then the completed surface is composited once.
- Updated the background-container isolation predicate and the ordinary child style context so anchor opacity is treated consistently with other container groups.
- Added `TestAnchorOpacityCompositesOverlappingChildrenOnce` in the existing `group_opacity_test.go`.
- Audited `symbol` instantiation: the referenced symbol is cloned as an SVG viewport root, retaining its opacity declaration; the surrounding use element has its own independent group-opacity step. Added `TestSymbolAndUseOpacityComposeAsNestedGroups` to cover both effects.
- `switch` remains an explicit follow-up: correct support requires SVG conditional-processing selection, not merely treating every child as a normal group.

**Status: source, regression tests, and documentation committed on main; Go test execution and independent renderer comparison remain pending.**

## L668 — Add switch group opacity and conservative conditional fallback (2026-12-17)

- Added `switch` to the shared isolated-container opacity path, including background scope handling and the child opacity reset.
- `switch` now renders only its first child eligible under the renderer's currently configured capability model. Children declaring `requiredExtensions` are skipped because no extension registry is exposed; children declaring `systemLanguage` are skipped because no preferred-language profile is configured. The first unconditional child is the deterministic fallback.
- Added `TestSwitchOpacityCompositesSelectedChildOnce` and `TestSwitchSkipsChildWithUnsupportedRequiredExtensions` to the existing group opacity test file.
- This is deliberately not claimed as complete SVG conditional-processing support: language negotiation and a supported-extension registry remain open.

**Status: source, tests, and documentation committed on main; Go test execution pending.**

## L669 — Implement preferred-language matching for switch (2026-12-17)

- Added `Options.Languages`, an ordered list of preferred BCP 47 tags, and propagated it through the render-scoped resource budget so referenced/nested render paths share the same user language profile.
- Implemented SVG `systemLanguage` matching: ASCII case-insensitive exact match, or preferred language as a hyphen-delimited prefix of a candidate tag. Empty candidate tokens do not match.
- `switch` now selects the first child whose supported conditional tests pass; `requiredExtensions` remains false when present because the renderer does not advertise extension URI support.
- Added tests for language-prefix direction, case folding, multiple tags, first matching child, and unconditional fallback.
- This increment does not claim full BCP 47 validation or `requiredExtensions` support; language tags are matched as supplied.

**Status: source, API, tests, and documentation committed on main; Go test execution pending.**

## L670 — Apply conditional processing across rendered element contexts (2026-12-17)

- Moved conditional eligibility into the common `renderNode` entry so `systemLanguage` and `requiredExtensions` are no longer switch-only; direct children, nested containers, and referenced targets now pass through the same gate.
- Applied the same gate to the document root SVG element before painting its subtree.
- Corrected language matching to follow SVG 2 exactly: each valid preferred language tag is compared case-insensitively for equality or as a hyphen-delimited prefix of a candidate `systemLanguage` tag. No implicit truncation of the user's preferred tag is performed; `en-US` does not match candidate `en`.
- Added tests for non-switch elements, conditional containers, root SVG, and preferred-language matching. Referenced-element behavior was subsequently corrected in L672.
- `requiredExtensions` remains false for every present value because this renderer currently advertises no extension URIs. Full BCP 47 syntax validation was completed in L671.

**Status: implementation, tests, and documentation committed on main; Go test execution pending.**

## L671 — Validate BCP 47 tags and align systemLanguage matching with SVG 2 (2026-12-17)

- Added syntax validation for BCP 47 language tags, including primary language, extlang, script, region, variant, extension, private-use, and grandfathered forms.
- Malformed tags are ignored during matching; duplicate variants and extension singletons are rejected.
- Corrected the previous increment's over-broad fallback: SVG 2 compares each user's preferred tag directly against each candidate tag, allowing equality or a preferred-tag prefix followed by `-`. It does not truncate a more-specific user preference to match a less-specific candidate.
- Added tests for valid/invalid BCP 47 forms, malformed attributes, reverse-prefix rejection, and the normative match direction.
- Validation is syntactic, not registry-aware canonicalization: deprecated subtags and unregistered-but-well-formed subtags are not rejected solely for registry status.

**Status: implementation, tests, and documentation committed on main; Go test execution pending.**

## L672 — Preserve conditional targets through `<use>` and model extension URI lists (2026-12-17)

- Corrected the referenced-target behavior: the root of a target instantiated by `<use>` is cloned without its own `systemLanguage` and `requiredExtensions` tests, because SVG 2 says conditional processing does not prevent successful referencing.
- Descendant elements in the referenced subtree still undergo conditional processing independently.
- Added an all-of `requiredExtensions` URI token evaluator using SVG whitespace rules. An empty value is false; every URI token must be present in the capability set.
- The renderer currently registers no extension URI capabilities, so production rendering correctly rejects all present `requiredExtensions` values without falsely advertising support.
- Added tests for referenced-target eligibility, preservation of descendant conditions, URI list conjunction, whitespace tokenization, empty values, unknown URIs, and the empty renderer capability registry.

**Status: implementation, tests, and documentation committed on main; Go test execution pending.**

## L673 — Conditional processing in never-rendered resource subtrees (2026-12-17)

- Verified SVG 2's distinction between never-rendered resource roots and their rendered child content.
- `mask`, `clipPath`, `pattern`, and `marker` definitions are consumed as resources; their own conditional-processing attributes do not suppress the referenced graphical effect.
- Child graphics inside those resources still pass through the shared conditional-processing gate, so language/extension tests determine whether they contribute to the mask, clip, pattern tile, or marker instance.
- Added paired language-selection tests for child content in mask, clipPath, pattern, and marker resources.
- Added regression coverage proving conditional attributes on mask, clipPath, pattern, and marker resource roots do not suppress the effect.

**Status: tests and documentation committed on main; Go test execution pending.**


## L759 — Gradient transform composition in nested Use viewports (2026-12-17)

Added a grouped Render regression to the existing `use_test.go`. It compares an external `userSpaceOnUse` Gradient with `gradientTransform="translate(4 0)"` against the mathematically equivalent Gradient whose endpoints are translated directly. The comparison runs through a nested SVG viewBox inside a referenced symbol for `xMidYMid meet`, `xMidYMid slice`, and `none` mappings, checking the complete output pixel buffer rather than selected samples.

The current renderer composes the Gradient transform before the accumulated element/viewport matrix in `svgGradient.sampleWithBounds`; this increment locks that ordering down across nested viewport mappings and Use-scoped external-resource rebuilding.

**Status: regression committed, not executed.** No Go test, vet, or independent browser comparison is claimed. Next: add transformed href-template coverage and multi-level nested SVG viewport chains, then run the focused Use/Gradient tests when a compatible Go environment is available. Keep cases in `use_test.go` and `gradient_test.go`; no new test file.


## L760 — External Gradient href chains in nested SVG viewports (2026-12-17)

Added a grouped Render equivalence regression to the existing `use_test.go`. It compares an external three-level linearGradient href chain (base → middle → derived), with `gradientUnits="userSpaceOnUse"` and an inherited `gradientTransform`, against the equivalent chain declared inside the innermost nested SVG viewport. The fixture passes through a referenced symbol and two nested SVG viewBox mappings with distinct `preserveAspectRatio` settings.

The full RGBA buffers are compared, exercising external resource discovery, multi-level href inheritance, inherited transform retention, and innermost viewport percentage resolution in one bounded scenario.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. Next: add a complementary case where a nearer href template overrides the inherited transform, and audit viewport scope restoration between sibling nested SVG elements. Keep tests in `use_test.go` and `gradient_test.go`; do not add a one-off test file.


## L761 — Derived Gradient transform override inside nested Use viewports (2026-12-17)

Extended the L760 grouped Render regression in the existing `use_test.go` to cover both inherited and locally overridden `gradientTransform` values on the final href-derived Gradient. The override replaces the base template transform while the complete three-level href chain remains scoped to the innermost nested SVG viewport. Each case compares the external-resource rendering against the equivalent local-definition rendering using complete RGBA buffers.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. Next: add sibling nested SVG viewport isolation coverage, especially ensuring that rebuilding one nested viewport's external Gradient scope does not affect a sibling using different viewBox dimensions. Keep tests grouped in `use_test.go` and `gradient_test.go`.


## L762 — External Gradient scope isolation across sibling viewports (2026-12-17)

Added a grouped Render equivalence regression to the existing `use_test.go`. A single external `userSpaceOnUse` Gradient is referenced from two sibling nested SVG elements with different viewBox dimensions. The test compares this external-resource case with equivalent, uniquely identified local Gradient definitions in each sibling viewport. Full RGBA buffer equality checks that each sibling resolves percentage coordinates against its own viewport and that rebuilding one nested scope does not leak into the other.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. Next: audit nested SVG viewport restoration after malformed/unsupported dimensions and add a failure-path sibling regression without introducing another test file. Keep related cases in `use_test.go` and `gradient_test.go`.


## L763 — Nested SVG viewport restoration after transform failure (2026-12-17)

Added a focused regression in the existing `engine_viewport_test.go`. It initializes a non-default viewport size and origin, enters a nested SVG with a valid viewBox, and forces transform parsing to fail after the nested viewport scope has been pushed. The test asserts the returned error remains `ErrUnsupportedTransform` and that width, height, and both origin coordinates are restored exactly. This targets the deferred scope-unwind path that sibling viewport rendering depends on.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L764: exercise a valid sibling after a failed nested SVG using the same render budget and compare its result with a fresh-budget baseline; then cover malformed viewBox failures, which occur before viewport entry. Keep viewport cases grouped in `engine_viewport_test.go` and Gradient/Use cases in their existing files.


## L764 — Sibling viewport rendering after a failed nested SVG (2026-12-17)

Extended the existing `engine_viewport_test.go` group with a recovery regression. The test first renders a nested SVG whose transform is malformed and expects `ErrUnsupportedTransform`; it then renders a valid sibling nested SVG using the same destination and resource budget. The sibling's complete pixel buffer is compared with an otherwise identical render using a fresh budget. This verifies not only restoration of viewport width/height/origin but also that the restored context is usable by subsequent sibling traversal.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L765: cover malformed viewBox parsing before viewport entry and assert that it leaves the active viewport untouched; then audit zero-sized viewBox sibling behavior. Keep these cases in `engine_viewport_test.go`.


## L765 — Malformed nested viewBox preserves the caller viewport (2026-12-17)

Added a focused case to `engine_viewport_test.go` for a nested SVG whose viewBox has an invalid component count. The renderer returns the parse error before pushing the nested viewport frame; the regression asserts that the caller's viewport width, height, and origin remain unchanged. Together with L763–L764 this covers both early parse failure and failure after viewport entry, plus successful sibling recovery.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L766: verify that a zero-extent viewBox suppresses only its own nested SVG and that a following sibling still renders using the original viewport context. Keep the cases grouped in `engine_viewport_test.go`.


## L766 — Zero-extent nested viewBox and following sibling (2026-12-17)

Added a Render-level regression in `engine_viewport_test.go`. The first nested SVG has a zero-width viewBox and contains a red rectangle; it must produce no pixels. A second sibling nested SVG with a valid viewBox follows it and must still paint an opaque blue region. This verifies the zero-extent non-rendering rule and guards against accidental viewport/context contamination across siblings.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L767: add the negative-extent viewBox case (which is treated as absent rather than as zero extent) and verify the nested SVG's content uses the expected unviewBoxed viewport mapping. Keep cases grouped in `engine_viewport_test.go`.

## L767 — Negative-extent nested viewBox falls back to the physical viewport (2026-12-17)

Audited `parseViewBox` and `nestedSVGViewportMatrix`: this renderer already treats a negative width or height as an absent viewBox (without a parse error), while zero extents remain present and suppress rendering. Added `TestParseViewBoxNegativeExtentIsAbsent` to the existing `viewbox_parser_test.go` for both negative-width and negative-height forms. Added `TestNegativeExtentNestedSVGViewBoxUsesViewportCoordinates` to `engine_viewport_test.go`, comparing each negative-extent nested SVG against the same SVG with no viewBox and checking that its content still paints in the physical nested viewport.

This is a regression-coverage addition; no production code change was needed. It explicitly distinguishes negative extents from zero extents and guards against accidentally treating both as non-rendering.

Status: tests authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L768: cover nested SVG viewport scope across three or more levels, including non-zero viewBox origins, and verify that each child percentage basis is restored correctly when traversal returns to its parent and then enters a sibling. Keep all related cases grouped in `engine_viewport_test.go`.

## L768 — Three-level nested SVG viewport percentage scopes (2026-12-17)

Added `TestThreeLevelNestedSVGViewBoxPercentageScopesRestoreForSiblings` to the existing `engine_viewport_test.go`. The fixture exercises three nested SVG viewport levels, non-zero viewBox origins, percentage-based nested viewport dimensions, and a later sibling whose percentage geometry must resolve using the enclosing SVG's restored viewport rather than a descendant's viewport.

The test checks representative pixels inside and outside the deepest nested viewport and the outer-scope sibling. No production code change was made in this increment.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L769: strengthen three-level scope coverage with sibling transitions at both the middle and outer levels, and compare the resulting render against isolated reference fixtures to catch viewport leakage across multiple return boundaries. Keep related cases grouped in `engine_viewport_test.go`.

## L769 — Nested viewport restoration at middle and outer sibling boundaries (2026-12-17)

Added `TestNestedSVGViewportScopesRestoreAtMiddleAndOuterSiblingBoundaries` to `engine_viewport_test.go`. The test creates a three-level nested SVG hierarchy with non-zero viewBox origins and percentage geometry. It checks a middle-level sibling after the deepest SVG returns, then an outer-level sibling after the middle SVG returns. Each sibling is compared at representative pixels against an isolated render with the preceding nested branch removed, guarding against viewport-basis leakage across both return boundaries.

No production code change was made in this increment.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L770: add integration regressions combining nested SVG viewport scopes with `use` references and gradient coordinate systems, ensuring referenced content resolves percentages and gradient units against the correct active viewport. Keep related regression cases grouped in existing test files.


## L770 — Nested viewport, use-instance, and gradient percentage integration (2026-12-17)

Added `TestNestedSVGUseGradientPercentageViewportScopeAndSiblingRestoration` to the existing `engine_viewport_test.go`. A root-defined `userSpaceOnUse` linear gradient with percentage coordinates is consumed by a referenced rectangle through `<use>` inside a nested SVG viewport. A second root-level `<use>` follows the nested viewport. The combined render is compared at representative pixels against isolated nested-viewport and root-viewport reference renders, checking both active viewport selection and restoration at the sibling boundary.

No production code change was made in this increment. The test also checks the expected red-to-blue progression within the nested viewport and the distinct root-level gradient basis.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L771: extend the same integration slice to nested viewport references whose target is a symbol or nested SVG, and verify that the referenced viewport's own viewBox mapping composes with the caller's percentage gradient basis without leaking across later siblings. Keep related cases in existing viewport/use test files.

## L771 — Nested viewport, symbol-use, and Gradient scope integration (2026-12-17)

Added `TestNestedSVGSymbolUseGradientViewportScopesRestoreForSibling` to the existing `engine_viewport_test.go`. A root-defined percentage `userSpaceOnUse` Gradient is consumed through a symbol instantiated inside a nested SVG viewport; the symbol itself contains another SVG viewport and a nested `<use>`. A later root-level symbol instance is compared with an isolated render to detect leaked viewport percentage bases.

The regression compares representative pixels for both instances and checks the nested Gradient's red-to-blue progression. No production-code change was needed for this coverage increment.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L772: add the complementary case where the symbol's own viewBox is absent and its nested SVG has percentage width/height, then compare explicit symbol width/height overrides with the containing viewport basis. Keep related cases in `engine_viewport_test.go` and `use_test.go`; do not create a per-case test file.

## L772 — Symbol without viewBox and nested percentage viewport sizing (2026-12-17)

Added `TestUseSymbolWithoutViewBoxResolvesNestedSVGPercentagesFromInstanceViewport` to the existing `use_test.go`. The referenced symbol has no `viewBox`; its child nested SVG uses 50% width and height and contains a 100%-sized rectangle. Three `<use>` instances exercise two-axis, width-only, and height-only viewport overrides. Pixel assertions check the expected percentage-derived painted extents and their transparent boundaries.

This increment targets the SVG 2 `use` width/height viewport override behavior and nested SVG percentage sizing. It is a focused regression test; no production-code change was made.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L773: compare no-override symbol sizing against explicit 100% width/height and add a nested sibling after the three instances to verify the host viewport is restored. Keep related cases in `use_test.go` and `engine_viewport_test.go`; do not add per-case files.

## L773 — Default symbol viewport equivalence and sibling restoration (2026-12-17)

Added `TestUseSymbolDefaultViewportMatchesExplicitPercentAndRestoresSibling` to the existing `use_test.go`. It compares a symbol instantiated with omitted `<use>` width/height against an otherwise identical instance with explicit `100%` dimensions. The symbol contains a nested SVG sized at 50% in each axis. A subsequent sibling nested SVG uses 25% width and 20% height; pixel checks ensure its dimensions still resolve against the root viewport after the symbol instance exits.

The regression checks full-image equivalence between implicit and explicit viewport sizing, expected symbol paint bounds, and the later sibling's root-relative paint bounds.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L774: cover explicit zero and negative use width/height handling for symbol references (non-rendering viewport dimensions), including one-axis zero cases and following-sibling recovery. Keep cases in `use_test.go`; no per-case test file.

## L774 — Zero-sized symbol instance viewports (2026-12-17)

Added `TestUseSymbolZeroViewportDimensionDoesNotPaintAndRestoresSibling` to the existing `use_test.go`. Table-driven cases cover zero width with nonzero height, zero height with nonzero width, and both dimensions zero. Each output is compared pixel-for-pixel with a baseline that omits the `use` instance. A later root-level nested SVG sibling is checked to ensure its output remains unchanged.

The test treats zero-sized symbol instance viewports as empty paint regions and checks that rendering continues normally for subsequent siblings. Negative dimensions are intentionally deferred: their invalid-value handling needs separate confirmation against the SVG geometry-property parsing and error model before encoding an expectation.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L775: investigate and test negative `use` width/height values according to the engine's SVG length validation semantics; then cover CSS geometry-property overrides versus XML presentation attributes for `use` sizing. Keep related cases in `use_test.go`.

## L775 — Negative use dimensions and CSS geometry cascade (2026-12-17)

Added `TestUseSymbolNegativeDimensionsAndCSSGeometryCascade` to the existing `use_test.go`. Negative XML width/height values and negative inline CSS width/height values are compared against the omitted-dimension baseline, checking that invalid dimensions do not produce flipped or negative instance viewports. A separate full-image comparison checks that valid inline CSS width/height override lower-priority XML presentation attributes.

This increment records the current engine contract as regression expectations. The CSS cases exercise the existing computed-style lookup used by `svgUseGeometryAttribute`; no production-code change was made.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L776: extend CSS geometry cascade coverage to stylesheet selectors, specificity, and custom-property substitution on `use` width/height; verify the same computed dimensions are used by both rendering and geometry bounds.

## L776 — Stylesheet specificity and custom-property dimensions (2026-12-17)

Added `TestUseSymbolStylesheetSpecificityAndCustomPropertyDimensions` to the existing `use_test.go`. It checks stylesheet class geometry declarations overriding XML presentation attributes, ID specificity overriding a class selector for width, and stylesheet `var()` width/height declarations resolving custom properties set on the `use` element. Each case compares the complete raster against an equivalent instance with the expected concrete dimensions.

The test exercises the same computed-style resolution path consumed by `svgUseGeometryAttribute` for symbol viewport overrides. This is regression coverage, not a claim of full browser conformance or a completed geometry-bounds audit.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L777: add stylesheet cascade and custom-property cases for referenced SVG (not only symbol) instances, then test rendering/geometry-bounds consistency using clipping and viewport edge cases.

## L777 — Referenced SVG stylesheet dimensions and clipping (2026-12-17)

Added `TestUseReferencedSVGStylesheetDimensionsAndViewportClipping` to the existing `use_test.go`. The test instantiates an ordinary referenced `svg` element through `use`, resolves stylesheet width/height declarations using custom properties, compares the complete raster against explicit 40×30 dimensions, and checks the computed viewport's right and bottom clipping boundaries.

This extends the CSS sizing regression coverage from symbol targets to ordinary SVG targets. Geometry-bounds consistency is not yet asserted directly in this increment; that remains a focused follow-up rather than being inferred from raster equality.

Status: test authored / unverified. No Go test, vet, or browser comparison is claimed. No global SVG coverage percentage is claimed. Next L778: inspect and exercise the geometry-bounds path for referenced SVG instances with CSS-computed dimensions, including clipped overflow and zero-sized viewport cases.
 
## L778 — Referenced SVG geometry bounds follow computed use dimensions (2026-12-17)

Added `TestUseReferencedSVGStylesheetDimensionsMatchGeometryBounds` to the existing `use_test.go`. The test parses a stylesheet-driven `use` instance with `var()` dimensions and directly checks `nodeGeometryBoundsForUseInstance` against the expected translated 40×30 viewport bounds. The referenced SVG content deliberately overflows its viewBox while `overflow="hidden"`; raster assertions check that painting is clipped to the same viewport edges. A zero-width CSS override is also required to produce empty geometry bounds.

This is a focused consistency regression between the geometry-bounds and rendering paths. It does not claim that the internal geometry-bounds helper represents every paint effect or full painted bounds.

Status: test authored / unverified. No Go test, vet, or browser comparison is claimed. No global SVG coverage percentage is claimed. Next L779: verify computed-dimension bounds for percentage and font-relative units, and compare nested `<use>` instances where the parent viewport changes.

## L779 — Percentage dimensions use the parent viewport (2026-12-17)

Fixed `validUseViewportDimensionOverride` to resolve percentage dimensions against the actual parent viewport reference instead of a NaN reference. Updated both the geometry-bounds instance path and the rendering instance path to pass their corresponding parent viewport width/height.

Added `TestUseReferencedSVGPercentageDimensionsMatchGeometryBounds` to the existing `use_test.go`. It verifies a 50% × 50% referenced-SVG instance against a 100 × 60 parent viewport, checks the expected translated 50 × 30 geometry bounds, and compares the complete raster with an equivalent explicit-dimension instance.

This is a targeted implementation correction plus regression coverage. Font-relative units remain accepted by the same length resolver but receive separate explicit regression coverage in a later increment.

Status: implementation and test authored / unverified. No Go test, vet, or browser comparison is claimed. Next L780: cover em/rem dimensions, then nested use instances with percentage dimensions under a changed parent viewport.

## L780 — Font-relative referenced SVG dimensions (2026-12-17)

Added `TestUseReferencedSVGFontRelativeDimensionsMatchGeometryBounds` to the existing `use_test.go`. The table-driven cases exercise mixed `em` and `rem` width/height overrides with deliberately distinct computed font size (20px) and root font size (10px), verifying that both unit bases produce the expected 40 × 30 instance viewport and translated geometry bounds.

The tests call the geometry-bounds helper with explicit computed font metrics. They do not claim end-to-end CSS font-size cascade coverage or full rendering equivalence for these units.

Status: test authored / unverified. No Go test, vet, or browser comparison is claimed. Next L781: exercise nested `<use>` percentage dimensions as the containing instance viewport changes, comparing computed bounds and raster output where supported.


## L781 — Nested Use percentage dimensions follow the containing viewport (2026-12-17)

Added `TestNestedUsePercentageDimensionsFollowContainingViewport` to the existing `use_test.go`. One referenced SVG is instantiated twice: once below a nested SVG whose viewBox is 80 × 40, and once directly below the 200 × 100 root viewport. Both Use instances specify 50% width and height. The regression checks geometry bounds against the respective 40 × 20 and 100 × 50 instance viewports, then compares the complete raster against an equivalent fixture with explicit dimensions.

This isolates the percentage reference basis at two nesting depths and checks that resolving one instance does not contaminate the other. The test is authored but unverified; focused/full Go tests, vet, and independent browser/reference-renderer comparison remain outstanding. No global SVG coverage percentage is claimed.

Next L782: cover nested Use chains where a referenced SVG contains another Use with percentage dimensions, ensuring the inner percentage basis follows the referenced SVG's viewBox viewport and remains isolated from the outer/root viewport. Keep the regression in `use_test.go`.


## L782 — Nested Use chains resolve percentages in the referenced SVG viewport (2026-12-17)

Added `TestNestedUseChainPercentageDimensionsUseReferencedSVGViewport` to the existing `use_test.go`. An outer referenced SVG contains an inner Use with 50% × 50% dimensions. The outer SVG is instantiated at two different physical sizes (40 × 20 and 100 × 50), while its viewBox remains 100 × 50. The nested Use is compared against an explicit 50 × 25 instance in both outer instances.

This checks that the nested percentage basis comes from the referenced SVG's active viewBox user-space viewport rather than being incorrectly recomputed from each outer instance's physical raster size. Status: authored / unverified; Go tests, vet, and independent browser/reference-renderer comparison remain outstanding.

Next L783: add a three-level Use chain with an intervening nested SVG viewport and verify percentage dimensions and sibling restoration across both reference and viewport boundaries. Keep related cases grouped in `use_test.go` and `engine_viewport_test.go`.


## L783 — Three-level Use chains across nested percentage viewports (2026-12-17)

Added `TestThreeLevelUseChainNestedViewportPercentagesAndSiblingRestoration` to the existing `use_test.go`. The fixture exercises an outer referenced SVG, an intervening nested SVG viewport with percentage dimensions, a second referenced SVG with its own viewBox, and a leaf shape instantiated by a third-level `<use>`. The two outer instances use different physical dimensions while retaining the same user-space viewBox, so the test checks percentage resolution at each active viewport rather than against the final raster dimensions.

The combined reference-chain render is compared pixel-for-pixel with an explicitly expanded SVG tree. A later root-level sibling is checked after both instances to guard against viewport-scope leakage. Related cases remain grouped in `use_test.go`; no new test file was created.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed.

The explicit expansion fixture was corrected to retain the full geometry of its referenced basic-shape target: `width` and `height` on `<use>` do not create a viewport when the referenced target is a basic shape. This keeps the reference raster equivalent to the actual SVG instance semantics.

Next L784: extend the three-level chain with non-zero nested viewBox origins and mixed `preserveAspectRatio` modes, then verify that a percentage-sized sibling after the referenced subtree resolves against the original parent viewport. Keep the cases in `use_test.go` and `engine_viewport_test.go`.


## L784 — Non-zero viewBox origins and preserveAspectRatio across three-level Use chains (2026-12-17)

Added `TestThreeLevelUseChainNonZeroOriginsPreserveAspectRatioAndSiblingBasis` to the existing `use_test.go`. The fixture crosses an outer referenced SVG, a nested SVG viewport with a non-zero viewBox origin, a second referenced SVG with its own non-zero viewBox origin, and a leaf shape instantiated through a third-level `<use>`. Two independent chains exercise `xMinYMin meet` and `xMaxYMax slice` mappings.

The combined reference-chain raster is compared pixel-for-pixel with an explicitly expanded SVG tree. A root-level sibling positioned and sized with percentages is checked after both chains to detect leakage of nested viewport dimensions or origins into the parent percentage basis. Related coverage remains in `use_test.go`; no new test file or production behavior change was introduced.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L785:
1. Audit `nodeGeometryBoundsForUseInstance` against the same three-level nested viewport chain, including non-zero viewBox origins and both `meet` and `slice` alignment.
2. Add focused bounds assertions and verify that geometry bounds use the same computed viewport transforms as rendering, without including pixels outside nested viewport clips.
3. Keep the related cases in `use_test.go`; do not create another test file.
4. Preserve the explicit unverified status until local Go execution and independent renderer comparison are available.


## L785 — Geometry bounds follow nested Use viewport transforms and clipping (2026-12-17)

Added `TestUseGeometryBoundsRespectNestedNonZeroViewBoxAndViewportClip` to the existing `use_test.go`. The fixture resolves a referenced SVG instance containing a nested SVG with percentage dimensions, a non-zero viewBox origin, `preserveAspectRatio="none"`, and explicit overflow clipping. The bounds assertion checks the exact translated intersection of the transformed child geometry and the nested viewport; raster probes independently check the visible interior and all four clipped exterior edges.

The source audit traced the path through `nodeGeometryBoundsForUseInstance` and `nodeGeometryBoundsWithViewport`: referenced viewport dimensions are resolved from the Use host, nested SVG percentage dimensions use the active containing viewport, viewBox dimensions become the descendant percentage basis, and the nested viewport clip is intersected before its bounds are transformed into the parent coordinate space. No production change was justified by this focused audit.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L786:
1. Extend geometry-bounds coverage to the two non-zero-origin three-level chains from L784, checking both `meet` and `slice` alignment and comparing bounds with independently derived explicit viewport geometry.
2. Verify that a root-level percentage sibling after the referenced subtree retains the original root viewport basis in both geometry-bound traversal and raster rendering.
3. Keep all related cases in `use_test.go`; avoid additional test files.
4. Make production changes only if the bounds/raster comparison or normative SVG behavior exposes a concrete mismatch.


## L786 — Geometry bounds match explicit non-zero-origin viewport expansion (2026-12-17)

Added `TestUseGeometryBoundsMatchExpandedNonZeroOriginMeetAndSlice` to the existing `use_test.go`. The table-driven regression runs both `xMinYMin meet` and `xMaxYMax slice` on a referenced SVG whose viewBox has a non-zero origin. For each mode, it compares the full-tree geometry bounds of the `<use>` document with an explicitly expanded nested-`<svg>` equivalent, then compares every output pixel. A root-level percentage-sized sibling after the referenced instance is checked to guard against viewport-basis leakage.

The test deliberately puts `preserveAspectRatio` on the referenced SVG viewport, not on the `<use>` element, matching the viewport mapping semantics being exercised. All related tests remain in `use_test.go`; no new test file was added.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L787:
1. Audit nested SVG viewport clipping in geometry-bounds traversal when `overflow` is omitted, explicitly `visible`, `hidden`, or `auto`, and compare it with raster behavior.
2. Cover referenced SVG viewports nested under a transformed parent, ensuring the clip is transformed with the viewport rather than applied in the wrong coordinate space.
3. Keep the cases grouped in `use_test.go` and existing viewport tests; do not add a test file unless a genuinely separate module requires it.
4. Change production code only when a reproducible discrepancy with SVG viewport/overflow semantics is identified.


## L787 — Nested SVG viewport overflow clipping values (2026-12-17)

Added `TestNestedSVGViewportOverflowClippingValues` to the existing `engine_viewport_test.go`. The table covers the nested SVG viewport default, non-viewport default, explicit `visible`, `initial`, `unset`, `hidden`, `scroll`, `clip`, and `auto`, invalid-value fallback, and `inherit` with both clipping and non-clipping parents. This locks down the shared overflow decision used by viewport clipping in rendering and geometry traversal without adding another test file.

No production change was made: the existing `nestedSVGViewportClipsOverflow` implementation already encodes these branches. The test is a focused behavior guard, not a claim of full raster/geometry equivalence for every overflow mode.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L788:
1. Add raster and geometry-bounds comparisons for a child extending beyond a nested SVG viewport under omitted, `visible`, `hidden`, and `auto` overflow.
2. Repeat the viewport under a transformed parent and verify that clipping occurs in the nested viewport coordinate space before the parent transform.
3. Keep the focused overflow cases in `engine_viewport_test.go` and the related Use cases in `use_test.go`.
4. Only change production clipping code if the new raster/bounds comparisons demonstrate a concrete mismatch with SVG viewport semantics.


## L788 — Nested viewport overflow clipping under transformed ancestors (2026-12-17)

Added `TestNestedSVGViewportOverflowRasterAndBoundsUnderTransformedParent` to the existing `engine_viewport_test.go`. The table compares omitted/default, `visible`, `hidden`, and `auto` overflow on a nested SVG viewport whose parent group applies a translation. Each case asserts exact geometry bounds and probes both an interior pixel and a pixel outside the transformed viewport but inside the unclipped child geometry. The test checks that viewport clipping and descendant geometry are transformed together, while visible overflow remains outside the viewport.

All related viewport cases remain in `engine_viewport_test.go`; no new test file was added. No production change was made because this increment adds a regression guard around the existing shared viewport clip path.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L789:
1. Extend the transformed-parent viewport cases to rotation and non-uniform scale, including fractional viewport origins and dimensions.
2. Compare geometry bounds with raster extents while accounting for pixel coverage/antialiasing at clip edges.
3. Add a CSS `overflow` declaration case to confirm stylesheet cascade and presentation-attribute precedence feed the same clipping behavior.
4. Keep these tests in `engine_viewport_test.go`; make implementation changes only for a reproducible SVG semantics mismatch.


## L789 — Rotated/scaled nested viewport clipping and CSS overflow cascade (2026-12-17)

Added two focused regressions to the existing `engine_viewport_test.go`:

- `TestNestedSVGViewportOverflowUnderRotationAndNonUniformScale` checks fractional viewport origins and dimensions under an ancestor rotation and a non-uniform scale. It derives the expected clipped geometry bounds by transforming the four corners of the nested viewport, then probes a point inside the viewport and a point in the child's otherwise-painted overflow region.
- `TestNestedSVGViewportOverflowUsesCSSCascade` verifies that stylesheet `overflow` declarations override conflicting presentation attributes for both the clipping and non-clipping cases.

The cases remain in the existing viewport test file. No production code change was made; this increment adds coverage around the existing viewport clip and computed-style paths.

Status: regressions authored and committed to `main`; they have not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L790:
1. Add a geometry-bounds assertion for the CSS-cascaded overflow cases, so computed overflow is checked by both geometry and raster traversal.
2. Exercise nested viewport clipping with `preserveAspectRatio` letterboxing and non-zero viewBox origins under the same ancestor transforms.
3. Verify clip-edge pixel behavior with probes safely inside/outside the edge, keeping antialiasing expectations separate from exact geometric bounds.
4. Keep these cases in `engine_viewport_test.go`; change production behavior only when a concrete discrepancy is established.


## L790 — CSS overflow cascade in geometry bounds (2026-12-17)

Added `TestNestedSVGViewportCSSOverflowCascadeGeometryBounds` to the existing `engine_viewport_test.go`. It reuses conflicting stylesheet and presentation-attribute values and now asserts the exact geometry bounds as well as representative raster pixels. A stylesheet `hidden` declaration must constrain bounds to the nested viewport even when the presentation attribute says `visible`; stylesheet `visible` must retain the child's overflow even when the attribute says `hidden`.

The regression remains in the existing viewport test file. No production code change was made; the test checks that the geometry-bounds traversal observes the same computed overflow cascade as rendering.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L791:
1. Compare nested viewport rendering and geometry bounds against an explicit viewport expansion using non-zero viewBox origins and `preserveAspectRatio` `meet`/`slice`.
2. Put the viewport under a rotated or non-uniformly scaled ancestor and verify the transformed clip remains consistent.
3. Probe pixels safely inside and outside the clip, avoiding exact antialiased edge assumptions.
4. Keep the related tests in `engine_viewport_test.go`; change production code only for a reproducible standards mismatch.


## L791 — Non-zero viewBox meet/slice through transformed Use instances (2026-12-17)

Added `TestUseNonZeroViewBoxMeetSliceUnderTransformedAncestor` to the existing `engine_viewport_test.go`. The table covers centered `meet` letterboxing and `slice` cropping on a referenced SVG with a non-zero viewBox origin. The `<use>` instance is nested under a rotated and translated ancestor and contains geometry extending beyond the referenced viewBox. The test compares geometry bounds and every raster pixel against an explicitly expanded nested-`<svg>` equivalent.

This is a differential regression test: it checks that the reference-instance path agrees with the equivalent viewport tree without assuming a particular rasterizer's edge antialiasing. All cases remain grouped in the existing viewport test file.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L792:
1. Add a root-level percentage-sized sibling after the transformed `<use>` instance and compare its geometry and pixels to the explicit expansion, guarding viewport-basis restoration.
2. Add `overflow="visible"` to the referenced SVG target and compare it with the default clipping behavior for both `meet` and `slice`.
3. Keep the differential tests in `engine_viewport_test.go` and `use_test.go`; only adjust production behavior when an actual mismatch is isolated.


## L792 — Referenced viewport overflow and root percentage-basis restoration (2026-12-17)

Added `TestUseViewportOverflowAndRootPercentageSibling` to the existing `engine_viewport_test.go`. The test covers `meet` and `slice` with both default overflow and explicit `overflow="visible"`. Each referenced SVG is instantiated under a translated/rotated ancestor, followed by a root-level rectangle whose x/y/width/height are percentages. The `<use>` tree is compared against an equivalent explicit nested-`<svg>` tree for geometry bounds and every output pixel; a dedicated probe also confirms that the root percentage sibling paints at the root viewport's lower-right coordinates.

The test keeps the reference-instance and explicit-viewport paths under identical content and transforms, so it can detect viewport-basis leakage without relying on hard-coded transformed bounds.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L793:
1. Extend the differential matrix to percentage-valued `<use>` x/y/width/height and compare it with explicitly resolved nested viewport dimensions.
2. Exercise `preserveAspectRatio="none"` alongside `meet`/`slice` for non-zero viewBox origins.
3. Keep the cases grouped in `engine_viewport_test.go` or the existing `use_test.go`; change production code only for a reproducible discrepancy.


## L793 — Percentage-sized Use viewports and preserveAspectRatio none (2026-12-17)

Added `TestUsePercentageViewportPreserveAspectRatioNone` to the existing `engine_viewport_test.go`. The test resolves percentage-valued `<use>` x/y/width/height against the root viewport and compares the referenced SVG instance with an explicit nested-`<svg>` equivalent. Its table covers `preserveAspectRatio="none"`, `xMidYMid meet`, and `xMaxYMin slice` with a non-zero viewBox origin and a non-uniformly scaled ancestor. Both geometry bounds and every raster pixel are compared.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L794:
1. Add percentage-valued `<use>` dimensions inside a nested SVG viewport, where the percentage basis differs from the root viewport.
2. Compare the nested-instance result with an explicit expansion, including a root-level percentage sibling after the nested viewport.
3. Keep related coverage in the existing viewport/reference-instance test files; change production behavior only when a reproducible mismatch is established.


## L794 — Percentage-sized Use instances inside nested SVG viewports (2026-12-17)

Added `TestUsePercentageViewportInsideNestedSVGRestoresRootBasis` to the existing `engine_viewport_test.go`. A referenced SVG instance uses percentage-valued `x`, `y`, `width`, and `height` inside a nested SVG viewport whose dimensions differ from the root viewport. The table covers `meet`, `slice`, and `none` with a non-zero referenced viewBox origin and a transformed parent group. Each case compares geometry bounds and every raster pixel against an explicit nested-`svg` expansion. A root-level percentage sibling after the nested viewport is also checked to ensure the root viewport basis is restored.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L795:
1. Exercise percentage-valued nested viewport dimensions and viewBox dimensions together, so percentage resolution is tested across multiple nested coordinate systems.
2. Add a nested percentage-sized sibling before and after the referenced instance to detect traversal-order-dependent viewport state leakage.
3. Compare each reference-instance tree with an explicit expansion for both geometry bounds and raster output; only change production code for a reproducible mismatch.


## L795 — Nested percentage viewport traversal order around Use (2026-12-17)

Added `TestNestedPercentageViewportTraversalOrderAroundUse` to the existing `engine_viewport_test.go`. The test combines percentage-valued nested SVG position and dimensions, a non-default nested viewBox, percentage-sized siblings before and after a referenced SVG instance, and root-level percentage siblings on both sides of the nested viewport. It compares geometry bounds and every raster pixel against an explicit nested-`svg` expansion, then probes both root-level percentage siblings.

This guards against viewport-basis state leaking across nested traversal or depending on whether percentage siblings are visited before or after a `<use>` instance.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L796:
1. Cover nested viewport percentage dimensions with a non-zero-origin viewBox and an outer transform, using an independently expanded reference tree.
2. Add viewBox aspect-ratio changes between outer and inner viewports and check percentage geometry against the correct user coordinate system.
3. Continue differential geometry/raster assertions in the existing viewport test file; do not alter production behavior without a reproducible discrepancy.


## L796 — Nested percentage geometry with non-zero viewBox and outer transforms (2026-12-17)

Added `TestNestedViewportPercentageGeometryNonZeroViewBoxUnderTransform` to the existing `engine_viewport_test.go`. It places percentage-valued rectangle geometry inside a nested SVG with a non-zero-origin viewBox, `preserveAspectRatio="xMidYMid meet"`, and an outer translation. A transformed child group adds fractional translation and rotation. The nested viewport is compared with an explicitly expanded equivalent tree for geometry bounds and every raster pixel.

The case focuses on percentage geometry resolving in the nested SVG's user coordinate system before the ancestor transforms are applied. The explicit expansion provides a differential reference without hard-coding raster edge pixels.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L797:
1. Combine distinct outer and inner viewBox aspect ratios, including non-zero origins and `meet`/`slice` alignment.
2. Place percentage geometry at multiple positions in the inner coordinate system and compare against an equivalent expanded tree.
3. Keep the tests grouped in `engine_viewport_test.go`; modify production code only after isolating a reproducible mismatch.


## L797 — Percentage geometry across nested viewBox aspect ratios (2026-12-17)

Added `TestNestedViewportPercentageGeometryAcrossAspectRatios` to the existing `engine_viewport_test.go`. The two cases reverse the outer and inner viewport alignment combinations: outer `meet` with inner `slice`, and outer `slice` with inner `meet`. Both viewBoxes have non-zero origins and different aspect ratios. Percentage-valued rectangle coordinates and dimensions plus a percentage-valued circle center and radius are evaluated in the inner viewport. The nested tree is compared with an equivalent explicitly expanded tree for geometry bounds and every raster pixel.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L798:
1. Extend nested percentage geometry cases to include `preserveAspectRatio="none"` at either viewport level.
2. Exercise nested viewport overflow clipping while the inner and outer viewBox aspect ratios differ.
3. Retain exact geometry comparisons and full-image differential checks; do not assume antialiased edge pixels independently.


## L798 — Nested percentage geometry with non-uniform viewBox scaling and clipping (2026-12-17)

Added `TestNestedViewportPercentageGeometryNoneAndOverflowClipping` to `engine_viewport_test.go`. The table covers `preserveAspectRatio="none"` at the outer viewport and at the inner viewport, combined with `meet` and `slice` at the other level. The inner viewBox has a non-zero origin and a different aspect ratio. Percentage geometry deliberately extends beyond the inner viewBox; cases exercise hidden and visible overflow. Each nested tree is compared with an equivalent explicit nested-SVG expansion using geometry bounds and a full pixel-by-pixel raster comparison.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L799:
1. Cover percentage geometry and overflow when both nested viewport levels use `preserveAspectRatio="none"`.
2. Add outer transforms and non-zero fractional viewport positions to the clipping cases.
3. Continue using explicit nested-SVG differential references before changing production behavior.


## L799 — Nested `none` viewports under fractional ancestor transforms (2026-12-17)

Added `TestNestedViewportPercentageGeometryBothNoneUnderTransform` to `engine_viewport_test.go`. Both nested viewport levels use `preserveAspectRatio="none"`, with distinct non-zero-origin viewBoxes and percentage-valued inner geometry. The cases exercise both hidden and visible inner overflow. A fractional translation, rotation, and non-uniform ancestor scale are applied outside the nested viewports. Each case compares geometry bounds and every rendered pixel against an equivalent explicit nested-SVG expansion.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L800:
1. Exercise nested viewport clipping under non-commuting transform lists and transformed overflow edges.
2. Add percentage siblings before and after the nested viewport to verify root viewport basis restoration.
3. Continue differential bounds and raster checks; change production code only when a reproducible discrepancy is isolated.


## L800 — Transformed nested clipping and root percentage basis restoration (2026-12-17)

Added `TestNestedViewportOverflowTransformOrderPreservesRootPercentageBasis` to `engine_viewport_test.go`. It combines a nested non-zero-origin viewBox, `meet` alignment, hidden overflow, and percentage geometry extending beyond the viewport. A non-commuting ancestor transform list applies translation, rotation, and non-uniform scaling. Percentage-valued root siblings precede and follow the nested viewport. The test compares geometry bounds and every raster pixel against an explicitly expanded nested-SVG tree, then probes both root sibling paint locations.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L801:
1. Cover nested viewport overflow with CSS transform properties and transform-origin, not only SVG transform attributes.
2. Exercise CSS transform cascade and ancestor filter interaction around nested viewport clips.
3. Preserve root percentage sibling checks and explicit expansion comparisons.


## L801 — CSS transforms, transform-origin, nested clipping, and ancestor filters (2026-12-17)

Added `TestNestedSVGViewportCSSTransformCascadeOriginClipsBeforeAncestorFilter` to `engine_viewport_test.go`. A CSS class applies `transform-box: view-box`, percentage `transform-origin`, and a compound rotate/translate transform to a nested SVG viewport. The element also carries an SVG transform presentation attribute so the CSS cascade path is exercised. The viewport uses a negative fractional viewBox origin and hidden overflow; an ancestor group applies translation, rotation, and a filter. The test compares rendering with deliberately overflowing child paint against equivalent paint contained by the viewport, then checks root-level percentage siblings before and after the filtered viewport.

Status: regression authored and committed to `main`; it has not been executed in this environment. No Go test, vet, or independent browser/reference-renderer comparison is claimed. No global SVG coverage percentage is claimed.

Next L802:
1. Add CSS selector specificity and inheritance variations for transform properties on nested SVG viewports.
2. Exercise nested viewport clipping with ancestor filters and CSS transform lists containing non-commuting operations.
3. Compare against a reference structure with CSS transform declarations isolated from presentation attributes.
