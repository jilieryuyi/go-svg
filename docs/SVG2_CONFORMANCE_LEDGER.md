# SVG 2 Conformance Ledger

> Status: initial inventory; no feature is marked conformant by this ledger yet.
> Primary source: [W3C SVG 2 Candidate Recommendation Snapshot, 06 October 2026](https://www.w3.org/TR/2026/CR-SVG2-20261006/single-page.html).
> Latest-version entry point: https://www.w3.org/TR/SVG2/
> Related test corpus: https://github.com/web-platform-tests/wpt/tree/master/svg
> Working branch: `main`.
> Scope: track the SVG 2 language and the normative external specifications it incorporates. SVG 1.1 compatibility is tracked separately in `SVG11_CONFORMANCE_LEDGER.md`.

## Status vocabulary

- `NOT_ASSESSED`: no complete clause-by-clause source and implementation audit has been performed.
- `IMPLEMENTED_UNVERIFIED`: implementation or tests exist, but the required validation evidence is incomplete.
- `PARTIAL`: a documented subset is implemented; missing clauses are listed.
- `BLOCKED`: verification or implementation is blocked by a named dependency or environment issue.
- `VERIFIED`: source audit, focused tests, full relevant suite, and required interoperability evidence are recorded for the row.
- `NOT_APPLICABLE`: only permitted with a written scope rationale; it must not hide a normative requirement.

A test existing, a test passing in isolation, or a source-code symbol being present is not by itself conformance evidence. Each VERIFIED row must link to exact normative sections, implementation locations, grouped tests, actual command output, and any required cross-renderer/WPT evidence.

## Processing model and conformance

| ID | Normative area | Coverage obligations to audit | Status | Evidence / gaps |
|---|---|---|---|---|
| SVG2-CF-01 | §2.1 Overview | SVG document, fragment, DOM subtree and processing model conformance | NOT_ASSESSED | |
| SVG2-CF-02 | §2.2 Processing modes | Features, dynamic interactive, animated, secure animated, static and secure static modes | NOT_ASSESSED | |
| SVG2-CF-03 | §2.3 Sub-resource processing | Processing modes and restrictions for referenced SVG documents | NOT_ASSESSED | |
| SVG2-CF-04 | §2.4 Document conformance classes | DOM subtrees, markup fragments, XML-compatible fragments, standalone files and error processing | NOT_ASSESSED | |
| SVG2-CF-05 | §2.5 Software conformance | Generator, authoring tool, server, interpreter, viewer and high-quality viewer requirements | NOT_ASSESSED | |

## Core specification chapters

| ID | Normative area | Coverage obligations to audit | Status | Evidence / gaps |
|---|---|---|---|---|
| SVG2-01 | §1 Introduction | SVG syntax, terminology, standards integration and version relationships | NOT_ASSESSED | |
| SVG2-03 | §3 Rendering Model | Rendering tree; non-rendered/reused content; visibility; painter's model; stacking contexts; element/group rendering; opacity; image resampling; filtering; clipping/masking; parent compositing; overflow | NOT_ASSESSED | |
| SVG2-04 | §4 Basic Data Types and Interfaces | Number/length/angle/rect/list syntax; precision and clamping; DOM reflection; invalid values; SVG DOM interfaces and animated values | NOT_ASSESSED | |
| SVG2-05 | §5 Document Structure | svg/viewports; namespaces; g/defs/symbol/use and shadow tree; conditional processing; title/desc/metadata; foreign namespaces; common attributes; ARIA; document and element DOM interfaces | NOT_ASSESSED | |
| SVG2-06 | §6 Styling | CSS integration; style/link; HTML embedding; class/style; presentation attributes; required properties; user-agent style; required CSS features; style DOM | NOT_ASSESSED | |
| SVG2-07 | §7 Geometry Properties | Geometry properties cx/cy/r/rx/ry/x/y/width/height; percentage and CSS property behavior; geometry-property applicability | NOT_ASSESSED | |
| SVG2-08 | §8 Coordinate Systems, Transformations and Units | Initial and nested viewports; transform property; viewBox; preserveAspectRatio; units; bounding boxes; objectBoundingBox; intrinsic sizing; vector effects and nested viewport behavior; DOM transform interfaces | NOT_ASSESSED | |
| SVG2-09 | §9 Paths | path d property and grammar; all path commands; closepath; path directionality; arc parameter edge cases; reflected controls; zero-length segments; error handling; pathLength/path-length; DOM interfaces | NOT_ASSESSED | |
| SVG2-10 | §10 Basic Shapes | rect/circle/ellipse/line/polyline/polygon geometry, invalid values, rendering and DOM interfaces | NOT_ASSESSED | |
| SVG2-11 | §11 Text | character/glyph model; font metrics; text/tspan positioning; CSS text layout; inline-size; wrapping; preformatted text; textPath; text rendering order; text properties, white-space, selection/clipboard and DOM interfaces | NOT_ASSESSED | |
| SVG2-12 | §12 Embedded Content | embedded content placement; image loading and sizing; foreignObject integration; referenced-resource processing; image/foreignObject DOM interfaces | NOT_ASSESSED | |
| SVG2-13 | §13 Painting | paint values; color; fill/fill-rule/fill-opacity; stroke geometry, caps, joins, dashes and opacity; vector effects; marker layout/orientation/rendering; paint-order; color interpolation; rendering hints; will-change; marker DOM | NOT_ASSESSED | |
| SVG2-14 | §14 Paint Servers | paint-server template inheritance; linear/radial gradients; gradient stops; patterns; coordinate units, transforms, content, href inheritance and DOM interfaces | NOT_ASSESSED | |
| SVG2-15 | §15 Scripting and Interactivity | supported events; UI/pointer events; hit testing and event ordering; pointer-events; focus; event attributes; script element; script DOM integration and processing-mode restrictions | NOT_ASSESSED | |
| SVG2-16 | §16 Linking | URL/IRI references; URL syntax; href and legacy XLink; fetching and subresource processing; target resolution; a element; fragment identifiers; SVG views; link/view DOM interfaces | NOT_ASSESSED | |

## Appendices and cross-cutting requirements

| ID | Normative area | Coverage obligations to audit | Status | Evidence / gaps |
|---|---|---|---|---|
| SVG2-A | Appendix A IDL Definitions | IDL completeness, interface inheritance, attributes, operations and Web IDL compatibility | NOT_ASSESSED | |
| SVG2-B | Appendix B Implementation Notes | Treat informative notes as implementation guidance, not as independent normative coverage rows; capture any normative cross-references | NOT_ASSESSED | |
| SVG2-C | Appendix C Accessibility Support | SVG accessibility features and referenced accessibility specifications | NOT_ASSESSED | |
| SVG2-D | Appendix D Animating SVG Documents | Animation integration, supported animation elements/attributes, timing and animated-value behavior | NOT_ASSESSED | |
| SVG2-E | Appendix E References | Verify every normative dependency against its own current specification and version | NOT_ASSESSED | |
| SVG2-FGHI | Appendices F–I indexes | Element, attribute, property and IDL index cross-checks; indexes are audit aids, not substitutes for normative sections | NOT_ASSESSED | |
| SVG2-J | Appendix J Media Type Registration | image/svg+xml media type registration and processing expectations | NOT_ASSESSED | |
| SVG2-K | Appendix K Changes from SVG 1.1 | Use change inventory to seed delta audit; do not treat the appendix as a substitute for chapter-level verification | NOT_ASSESSED | |

## Normative external specifications and integrated modules

SVG 2 delegates important behavior to other specifications. These dependencies are part of end-to-end SVG 2 conformance even when they are not standalone chapters in the SVG 2 snapshot.

| ID | Dependency | Required audit scope | Status | Evidence / gaps |
|---|---|---|---|---|
| SVG2-EXT-XML | XML 1.0 / Namespaces in XML / HTML parsing integration | XML and HTML parsing modes, namespace handling, character handling, well-formedness and integration points | NOT_ASSESSED | |
| SVG2-EXT-CSS | CSS specifications referenced by SVG 2 | Selectors, cascade, inheritance, computed values, custom properties, values, layout and required SVG CSS properties | NOT_ASSESSED | |
| SVG2-EXT-TRANSFORMS | CSS Transforms | SVG transform property, transform-box/origin interactions and coordinate-space composition | NOT_ASSESSED | |
| SVG2-EXT-FILTERS | Filter Effects | filter property, filter graph, primitive subregions, inputs, color spaces, feImage, resource limits and error recovery | NOT_ASSESSED | |
| SVG2-EXT-MASKING | CSS Masking | clipPath, clip rules, mask region/content units, mask-type, clipping and mask compositing | NOT_ASSESSED | |
| SVG2-EXT-COMPOSITING | Compositing and Blending | opacity, blend modes, isolation, compositing operators and group/backdrop behavior | NOT_ASSESSED | |
| SVG2-EXT-PAINT | CSS Color / CSS Images / CSS Values as referenced | color syntax, currentColor, paint fallback, URL image values, gradients and value parsing | NOT_ASSESSED | |
| SVG2-EXT-EVENTS | DOM / UI Events / Pointer Events / Focus | event dispatch, hit testing, focus navigation, pointer capture and event target semantics | NOT_ASSESSED | |
| SVG2-EXT-ANIMATION | Web Animations / SMIL integration as referenced | timing, interpolation, additive/accumulate behavior, event synchronization and animated property values | NOT_ASSESSED | |
| SVG2-EXT-SECURITY | Fetch / URL security and SVG secure processing modes | external-resource policy, origin boundaries, scripts, nested documents, data URLs and resource exhaustion limits | NOT_ASSESSED | |

## Snapshot-specific review notes

The 06 October 2026 Candidate Recommendation Snapshot explicitly lists these features as at risk. Track them separately and do not silently treat them as stable mandatory support without checking the latest W3C publication:

- Multiple `title` or `desc` elements for localization.
- Nested links.
- `vector-effect` values other than `non-scaling-stroke`.

The specification's status and at-risk list must be rechecked whenever the ledger baseline is advanced. A Candidate Recommendation Snapshot is not itself a W3C Recommendation.

## Evidence protocol

For each row, maintain a traceable chain:

1. Exact normative section and applicable conformance mode.
2. Required element/attribute/property/value/algorithm behavior, including invalid and boundary inputs.
3. Implementation package, source files and relevant call paths.
4. Regression tests in existing module test files wherever practical.
5. Exact Bash commands and actual local Go 1.26 output.
6. Full relevant test suite, build and vet evidence.
7. WPT and/or independent renderer comparisons where observable interoperability is relevant.
8. Known gaps, security/resource constraints and SVG 1.1 compatibility differences.

Do not infer a pass from CI. Do not increase coverage percentages until the denominator is enumerated and the row's evidence is complete.

## Initial baseline

- Ledger created from the W3C SVG 2 Candidate Recommendation Snapshot dated 06 October 2026.
- All rows intentionally start at NOT_ASSESSED. This is an inventory, not a claim that the project has zero implementation.
- Existing implementation and historical tests must be audited against each row before statuses are assigned.
