# SVG 1.1 Second Edition — Normative Conformance Ledger

## Purpose

This ledger fixes the standards edition and separates the renderer's intended static-rendering profile from the complete SVG language. It is the index for the clause-by-clause audit; it is **not** a conformance percentage and does not imply that any row is accepted.

Normative baseline: [W3C SVG 1.1 Second Edition Recommendation, 16 August 2011](https://www.w3.org/TR/2011/REC-SVG11-20110816/). The English Recommendation is normative. Consult the W3C errata linked from the Recommendation before closing a clause.

## Target profile

The project target is a deterministic, bounded, static SVG renderer. It aims to render supported static document content, not to implement a browser, SVG DOM, scripting host, event loop, or animation timeline.

Every normative requirement must be classified at the clause level as one of:

- **implemented-and-verified** — implementation identified, focused regression executed, full relevant checks passed, and independent oracle used where visual semantics require it;
- **implemented-unverified** — implementation/test source exists but execution or required oracle evidence is missing;
- **unsupported** — requirement is in the target profile but implementation is absent or deliberately rejected;
- **out-of-profile** — excluded by the declared static-renderer profile, with a deterministic documented behavior where input can encounter it;
- **not-applicable** — requirement genuinely does not apply to this implementation class, with rationale.

A parser accepting syntax, a test existing, or a source-code path being present is not acceptance. Do not count tests as requirements or infer a percentage from test volume.

## Chapter-level scope index

The chapter rows below are navigation buckets, not the final denominator. The next audit pass must split each in-scope chapter into its normative numbered sections and independently classify every applicable requirement. Sections with mixed behavior must be split further; do not assign one optimistic status to an entire chapter.

| SVG 1.1 chapter | Normative subject | Target-profile treatment | Initial evidence / next audit |
|---|---|---|---|
| 1. Introduction | Version, terminology, definitions | In-scope foundation | Record supported document/version assumptions and terminology that constrain the renderer. |
| 2. Concepts | SVG concepts and usage models | In-scope where it defines rendering semantics | Audit relevant concepts; non-rendering deployment guidance may be out-of-profile. |
| 3. Rendering Model | Painter's model, ordering, groups, filtering, clipping, compositing | Core in-scope | Audit every rendering section against the actual tree/render pipeline and pixel oracles. |
| 4. Basic Data Types and Interfaces | Syntax, data types, colors, DOM interfaces | Split scope | Syntax/types/colors used by static rendering are in-scope; DOM interfaces are out-of-profile. |
| 5. Document Structure | svg, g, defs, title/desc, symbol/use, image, conditional processing, common attrs | Core in-scope, split per element/attribute | Audit structure, reuse, image, conditional processing and external-resource behavior individually. |
| 6. Styling | CSS styling, properties, cascade and inheritance | Core in-scope for supported static style subset | Audit selectors, cascade order, inheritance, presentation attributes, stylesheet integration and unsupported CSS features. |
| 7. Coordinate Systems, Transformations and Units | Viewports, viewBox, transforms, units | Core in-scope | Audit transform order, nested viewport scopes, percentage bases, transform origins and numeric edge behavior. |
| 8. Paths | Path data grammar and geometry | Core in-scope | Audit grammar, implicit commands, arc conversion, malformed data, precision and stroke/fill geometry. |
| 9. Basic Shapes | Basic geometric elements | Core in-scope | Audit each shape's attributes, defaults, invalid values and equivalence to path geometry. |
| 10. Text | Text layout, positioning and painting | In-scope only if text support is explicitly enabled; otherwise unsupported | Track separately in TEXT_LAYOUT_PLAN.md; do not mark covered from foreignObject helpers or disconnected font code. |
| 11. Painting: Filling, Stroking and Marker Symbols | Fill/stroke, paint servers, stroke geometry, markers | Core in-scope | Audit paint order, dashes, joins/caps, vector effects, marker placement and context paint. |
| 12. Color | Color syntax, interpolation and opacity-related color behavior | Core in-scope | Audit color grammar, ICC/profile-related exclusions, currentColor and interpolation semantics. |
| 13. Gradients and Patterns | Linear/radial gradients and patterns | Core in-scope | Audit every attribute, href inheritance, units, transforms, spread, opacity and nested content. |
| 14. Clipping, Masking and Compositing | Clip paths, masks, opacity and compositing | Core in-scope | Audit coordinate units, resource inheritance, clipping, mask luminance/alpha semantics and group compositing. |
| 15. Filter Effects | Filter regions, primitive graph and all filter primitives | Core in-scope for declared static filter subset | Use FILTER_LIGHTING_PLAN.md and filter gap matrix; inventory every primitive, attribute, input and region rule. |
| 16. Interactivity | Pointer/keyboard interaction and event behavior | Out-of-profile | Static renderer does not provide a live interaction environment; document deterministic handling. |
| 17. Linking | Links and navigation | Split scope | Local fragment references used by rendering are in-scope; user navigation and external browsing are out-of-profile. |
| 18. Scripting | Script execution and DOM mutation | Out-of-profile | Never execute untrusted script; reject/ignore only as explicitly documented. |
| 19. Animation | Animation elements and timing model | Out-of-profile for dynamic playback | Static snapshot semantics require a separately approved profile; do not imply animation support. |
| 20. Fonts | SVG fonts and font resources | Split scope | Static text glyph rendering only; SVG font/remote font loading must be separately classified. |
| 21. Metadata | Metadata and descriptive elements | In-scope for safe parse/ignore/preservation semantics | Verify descriptive content does not accidentally enter paint/filter primitive execution. |
| 22. Backwards Compatibility | Legacy compatibility rules | In-scope only where the target profile claims support | Audit explicit legacy behavior; do not silently mix SVG 1.0/1.1 and SVG 2 rules. |
| 23. Extensibility | Foreign namespaces and extension content | Split scope | Define namespace handling and fail-closed behavior; extension execution is out-of-profile. |

## Normative appendices

| Appendix | Subject | Treatment |
|---|---|---|
| A | Document Type Definition | Audit parser/document validation implications; distinguish DTD validation from the bounded parser's declared input contract. |
| B | SVG DOM | Out-of-profile (no DOM API). |
| C–E | IDL and language bindings | Out-of-profile (no SVG DOM binding). |
| F | Implementation Requirements | In-scope where it constrains static rendering, parsing, errors, and implementation behavior; clause audit required. |
| G | Conformance Criteria | **Mandatory audit input.** Determine the applicable conformance class for this renderer and map its referenced normative requirements. |
| H | Accessibility Support | Split scope; document metadata/semantics handling, but do not claim assistive-technology integration. |
| I | Internationalization Support | In-scope for supported text, language/direction and character processing; audit with text scope. |
| J | Minimizing SVG File Sizes | Informative optimization guidance; not a rendering-conformance denominator. |
| K | References | Normative dependency inventory; record versions of XML, Namespaces, CSS and other referenced specifications actually relied upon. |
| L–N | Element, attribute and property indexes | Navigation aids, not independent requirements or denominator rows. |
| O | Feature Strings | Audit only if feature detection is implemented/exposed; otherwise out-of-profile. |
| P | Media Type Registration | Deployment/hosting behavior; out-of-profile for the core rendering library unless explicitly claimed. |
| Q | Changes | Informative history; use to identify Second Edition corrections, not as independent requirements. |

## Acceptance record

No chapter or appendix is accepted by this index alone. For each numbered normative section, the detailed ledger must record:

1. exact section identifier and normative requirement in concise paraphrase;
2. applicability to the target profile and rationale;
3. affected element, attribute, property, parser, renderer or resource path;
4. source file/function evidence;
5. focused test name(s), grouped with same-module tests where practical;
6. execution evidence: commit SHA, Go version, command and result;
7. independent renderer / oracle, fixture and tolerance where visual output is involved;
8. known differences, unsupported inputs and security/resource bounds;
9. final classification and reviewer/date.

A clause with no source evidence cannot be marked implemented. A clause with source and test names but no executed result remains implemented-unverified. A visual clause without the required reference comparison remains unaccepted.

## Audit order

1. Chapter 3 Rendering Model and Appendix G Conformance Criteria — establish the applicable rendering contract first.
2. Chapters 5–7 — document structure, style/cascade, coordinate systems.
3. Chapters 8–9 and 11–14 — geometry, painting, gradients/patterns, clipping/masking/compositing.
4. Chapter 15 — every Filter Effects primitive and shared filter processing rule.
5. Chapters 4, 10, 12, 17, 20–23 — split shared data/color/text/linking/metadata/extension requirements by profile.
6. Chapters 1–2, 16, 18–19 and appendices — close applicability decisions and explicit out-of-profile behavior.

## Current audit status (2026-12-20)

- Edition fixed: SVG 1.1 Second Edition Recommendation, 2011-08-16.
- Target profile fixed at a high level: bounded deterministic static renderer; not a browser or dynamic SVG runtime.
- Chapter index and appendix applicability map created.
- Clause-level denominator: **not yet enumerated**.
- Accepted clauses: **not yet counted in this ledger**.
- Overall protocol coverage percentage: **not calculated**.
- Existing source-level inventories in SVG_PROTOCOL_COVERAGE.md and SVG_FEATURE_COVERAGE.md are evidence pointers only and must be reconciled against this normative index; their presence does not imply verified conformance.
