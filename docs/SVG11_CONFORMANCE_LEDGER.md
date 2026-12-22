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


## Appendix G clause audit — G.7/G.8 static viewer classification (2026-12-20)

### Applicable conformance class

This library exposes SVG-to-raster conversion through `Render`, `RenderReader`, `Convert`, and related helpers. SVG 1.1 G.7 explicitly says an SVG-to-raster transcoder represents a viewer, so viewer criteria apply. Because the product does not provide the dynamic DOM/event/animation runtime, the relevant viewer target class is **Conforming Static SVG Viewer** under G.8, not a Dynamic SVG Viewer.

Important limitation: G.8 static viewer conformance is not synonymous with "renders some static SVG". It requires support for the static language features identified by the SVG-static feature string, plus the common viewer criteria. The repository currently declares a bounded supported subset and explicitly rejects/omits some static features. Therefore it must **not** claim full Conforming Static SVG Viewer status or 100% SVG 1.1 protocol coverage at this point. The bounded subset may be described as a static SVG renderer/transcoder, but that product description is not a conformance claim.

### G.7 interpreter requirements

| Clause | Requirement (concise) | Repository evidence | Classification / gap |
|---|---|---|---|
| G.7 first paragraph | An interpreter parses and processes SVG document fragments; an SVG viewer also meets the interpreter role. | `svg2image.go: Render/RenderReader/Convert`; `engine.go: parseSVG`, `renderTreeWithBudget`. | Implemented-unverified for the declared input subset; not evidence of complete interpreter conformance. |
| G.7 XML parser paragraph | XML parser must parse/process all XML 1.0 and Namespaces in XML constructs. | `engine.go: parseSVG`, `resolveRawXMLName`, `validateXMLAttributes`; `xml_test.go`. | **Unsupported / open critical gap** until XML 1.0 and Namespaces coverage is systematically audited. Go's token parser usage alone is not proof of complete conformance. |
| G.7 static interpreter | Static interpreter processes SVG-static feature set. | Feature inventory `docs/SVG_FEATURE_COVERAGE.md`; protocol inventory `docs/SVG_PROTOCOL_COVERAGE.md`. | **Unsupported as a complete claim**: inventory is incomplete and known static features remain absent or partial. |
| G.7 note | SVG-to-raster transcoder is a viewer; viewer criteria apply. | Public raster conversion API in `svg2image.go`. | Applicable; do not use interpreter-only requirements to avoid G.8. |

### G.8 viewer criteria

| Clause | Requirement (concise) | Evidence pointer | Current classification / next work |
|---|---|---|---|
| G.8 common: interpreter | Must also be a conforming SVG Interpreter. | G.7 rows above. | Unsupported as full conformance until XML and SVG-static scope is complete. |
| G.8 interactive environment | Zoom/pan and hyperlink activation where environment provides interaction. | No interactive viewer host in this library. | Out-of-profile for the library API; do not claim Dynamic Viewer status. |
| G.8 printing | Printer output, if supported, must preserve required graphics features. | Raster output APIs; no printer integration identified. | Not applicable to current library interface; reassess if print backend is added. |
| G.8 device resolution | Parent environment should provide physical resolution when available. | `Options` supplies output dimensions; no device-resolution host contract identified. | Out-of-profile for current API; consider explicit DPI option only if product requirements call for physical-size rendering. |
| G.8 JPEG/PNG | Viewer must support JPEG and PNG image formats. | `image_element.go`; tests include embedded JPEG/PNG decoding and MIME checks. | Implemented-unverified for embedded data URI paths; external resource loading is separately restricted. Need test full required URI-reference contexts and decoders. |
| G.8 image-rendering | Raster resampling must follow the `image-rendering` property. | `image_element.go: svgImageRenderingOptimizeSpeed`, `nearestNeighborImageColor`, `bilinearImageColor`, `drawSVGImage`; `image_element_test.go`: `TestSVGImageRenderingOptimizeSpeedUsesNearestNeighbor`, `TestNearestNeighborImageColorUsesAbsoluteBoundsAndClampsCoordinates`. | **Partially implemented-unverified**: inherited `optimizeSpeed` now selects nearest-neighbor sampling; `auto` and `optimizeQuality` use the current bilinear path. Execute tests and compare against independent SVG viewers; do not treat this as measured one-device-pixel visual acceptance. |
| G.8 alpha blending | SVG output alpha must blend onto target canvas. | `engine.go: compositeSurfaceOver`, `compositeOpacity`; `surface_compositing_test.go`, `svg2image_test.go`. | Implemented-unverified; verify straight/premultiplied handling and final transparent output against oracle. |
| G.8 gzip/deflate streams | SVG implementations must correctly support gzip/deflate data streams; HTTP clients have additional header rules. | `svg2image.go: decodeSVGInput`, `Render`, `RenderReader`, `ConvertReader`; `svg2image_test.go`: `TestRenderCompressedSVGStreams`, `TestRenderCompressedSVGEnforcesExpandedInputLimit`, `TestRenderRejectsTruncatedCompressedSVG`. | Gzip and zlib-wrapped DEFLATE input are implemented with both compressed and expanded byte limits. **Implemented-unverified** until focused/full tests and independent viewer evidence execute. HTTP header behavior remains out-of-profile (no HTTP client). |
| G.8 data URLs | Base64 data URL scheme supported wherever whole-document URI references are permitted. | `image_element.go: parseSVGDataURIHeader`, embedded SVG/raster decoding; `image_element_test.go`. | Implemented-unverified only for currently implemented contexts. Audit fonts, profiles and every permitted whole-document URI context; external resources remain a known subset boundary. |
| G.8 XML 1.0 | Complete XML 1.0 support, including required UTF-8 and UTF-16 encodings. | `engine.go: parseSVG`, `utf16XMLReader`, `validateXMLInputEncoding`; `xml_test.go`: `TestParseSVGSupportsUTF16ByteOrderMarks`, `TestParseSVGRejectsMalformedUTF16AndEncodingMismatch`. | UTF-8 plus BOM-selected UTF-16BE/LE decoding implemented-unverified. DTD/general entity processing remains deliberately excluded by secure input profile; optional legacy encodings are unsupported. This is not complete XML 1.0 support. |
| G.8 non-SVG namespaces | Complete namespace inclusion; non-SVG namespace data otherwise ignored. | `engine.go: parseSVG`, namespace resolution helpers; `xlink_href_namespace_test.go`, `xml_test.go`. | Implemented-unverified / partial until arbitrary namespace declaration, prefix, shadowing and foreign-content behavior is exhaustively checked. |
| G.8 visual accuracy | All visual rendering within one device pixel at initial 1:1 zoom. | Many pixel regression suites across renderer modules. | Implemented-unverified; no independent reference suite / global 1-device-pixel acceptance evidence. |
| G.8 sRGB accuracy | On accurate sRGB systems, computations/results within one component value (0–255). | `color_test.go`, `svg_wide_gamut_color_mapping_render_test.go`, `paint_test.go`. | Implemented-unverified; requires reference color fixtures and measured max-channel error. |
| G.8 anti-aliasing | Recommended, not strict. | Rasterizer and geometry tests. | Recommendation, not denominator requirement; quality gap should still be tracked. |
| G.8 presentation attributes | Viewer must apply styling properties through presentation attributes. | `paint.go` cascade and `engine.go` style resolution; presentation attribute tests in `paint_test.go`. | Implemented-unverified; audit property applicability and CSS-wide values against full SVG 1.1 tables. |
| G.8 CSS2 (conditional) | If host supports CSS2, implement SVG-applicable CSS2 features consistently with CSS2 conformance. | CSS parser/cascade tests in `paint_test.go`. | Applicability needs product/API statement: library includes CSS styling, so relevant SVG-applicable CSS2 subset is in-scope; full grammar/property coverage not yet accepted. |
| G.8 external SVG resources | If host has HTML/XHTML viewing or CSS/XSL resource capability, SVG MIME resources must work wherever raster resources work. | No HTML/XHTML host or CSS/XSL external resource loader identified. | Out-of-profile for this standalone library; embedded SVG data URI is a separate supported path. |

### G.8 conclusion

- Applicable class: static SVG viewer (SVG-to-raster transcoder), not dynamic viewer.
- Full static-viewer conformance: **not met / not claimed**. Known static feature omissions and incomplete XML/namespace/resampling/accuracy evidence prevent the claim.
- Product's current defensible claim: bounded static SVG renderer with a documented supported subset.
- A future "SVG 1.1 Static Viewer conformant" claim requires complete SVG-static feature coverage, all applicable G.8 common criteria, normative dependency compliance, and executed reference tests. This is a larger target than completing individual renderer modules.

## Chapter 3 — Rendering Model clause ledger (2026-12-20)

The SVG 1.1 Chapter 3 model is normative. The renderer's internal implementation may differ from the described temporary-canvas model only if its visible result matches. The following rows classify the code/test evidence currently identified; none is accepted as verified until the required commands and reference comparisons have actually run.

| Clause | Normative behavior to prove | Source evidence | Focused test evidence | Classification / remaining gap |
|---|---|---|---|---|
| 3.1 | Observable output matches the Chapter 3 rendering model within applicable G.8 tolerances. | Whole pipeline: `Render`, `renderTreeWithBudget`, `renderNode`. | Cross-module pixel tests; no complete reference corpus. | Implemented-unverified; G.8 one-device-pixel and color oracle not met/evidenced. |
| 3.2 | Painter's model: later paint obscures earlier paint; partial alpha uses defined alpha compositing. | `engine.go: renderNode`, `compositeSurfaceOver`, `compositeOpacity`; `paint.go: rasterizeFloatPaint`. | `surface_compositing_test.go: TestCompositeSurfaceOverUsesCompletedForegroundAndClipsBounds`; group opacity tests. | Implemented-unverified; need independent overlap/alpha oracle and full premultiplication audit. |
| 3.3 | Document order determines paint order. | `engine.go: renderNodeContent` tree traversal. | Existing render order tests to be mapped; no dedicated normative coverage record yet. | Implemented-unverified; add/identify sibling overlap order and nested resource order oracle tests. |
| 3.4 | Groups render to transparent-black intermediate surface; apply group filter, then group mask/opacity and composite once. | `engine.go: renderNode`, `renderNodeWithBackgroundCapture`, `compositeSurfaceOver`, `compositeMasked`. | `group_opacity_test.go: TestGroupOpacityCompositesOverlappingChildrenOnce`, `TestNestedGroupOpacityMultiplies`; `clip_test.go: TestClipPathAndGroupOpacityComposeAsSingleLayer`. | Implemented-unverified; verify exact ordering of filter/mask/opacity and allocation/error rollback for all combinations. |
| 3.5 | Each graphics element behaves as its own group; paint, then filter, then clip/mask/object opacity before background composite. | `engine.go: renderNode`, `renderNodeContent`; `filter.go: applySVGFilter`. | `filter_test.go`, `clip_test.go`, `mask_test.go`, `image_element_test.go`. | Implemented-unverified; build cross-product acceptance fixtures for element filter + clip + mask + opacity and compare independent renderer. |
| 3.6 | Shapes, text and raster images are the three graphics element classes. | Shape/path rendering in `engine.go`/ `path.go`; text provider in `font.go` and foreign text helpers; raster in `image_element.go`. | `paint_test.go`, `image_element_test.go`, font adapter tests. | Implemented-unverified; SVG text feature coverage is separately tracked in `TEXT_LAYOUT_PLAN.md`. |
| 3.6.1 | Fill then stroke then markers; stroke centered on outline; fill/stroke have independent opacity; paint types include solid, gradients and patterns. | `paint.go: resolveSVGPaint`, `renderStrokePaint`; `marker.go: renderMarkers`; `engine.go: renderNode`. | `paint_test.go`, `stroke_test.go`, `marker_test.go`, `group_opacity_test.go`. | Implemented-unverified; need direct fill/stroke/marker ordering pixel fixtures and external comparison. |
| 3.6.2 | Raster images resampled according to `image-rendering` and G.8 requirements. | `image_element.go: bilinearImageColor`, `drawSVGImage`. | `image_element_test.go` interpolation and preserveAspectRatio cases. | Implemented-unverified; `image-rendering` value matrix and G.8 resampling oracle remain open. |
| 3.7 | Any painting may be filtered as if performed on a transparent-black intermediate canvas of filter-defined size, then processed by Filter Effects. | `filter.go: applySVGFilter`, filter raster context/invocation; `engine.go: renderNode`. | `filter_test.go`, `filter_chain_region_test.go`. | Implemented-unverified; cross-module ordering and every primitive still require executed tests and renderer comparison. |
| 3.8 | Clipping limits affected device region; masking uses luminance × alpha; global opacity multiplies intermediate alpha; clip/mask/opacity are applied to completed intermediate result before alpha blend. | `engine.go: compositeMasked`, `compositeOpacity`; clip/mask implementation and filter pipeline. | `clip_test.go`, `mask_test.go`, `group_opacity_test.go`. | Implemented-unverified; audit mask luminance/color-space math, clip antialiasing, operation order and all combined nested cases. |
| 3.9 | SVG fragment with alpha is composited into parent/background at final stage. | `svg2image.go: Render`; `engine.go: renderTreeWithBudget`, `compositeSurfaceOver`. | `surface_compositing_test.go`, `svg2image_test.go`. | Implemented-unverified; API returns RGBA surface, host-background blend is caller-side; verify output alpha and no implicit matte. |

### Chapter 3 immediate gaps (ordered)

1. Build one compact cross-module fixture group for painter order, group isolation, element isolation, filter-before-clip/mask/opacity order, and nested group opacity; keep cases in existing relevant test files.
2. Add an independent renderer corpus and pixel-diff report; record the maximum geometric deviation in device pixels and max sRGB channel error.
3. Audit `image-rendering` end-to-end and implement missing resampling modes before claiming 3.6.2 / G.8 resampling.
4. Verify mask luminance × alpha and clip coverage at transformed/fractional edges; preserve the existing clip/mask test files.
5. Map every Chapter 3 row to actual test function names and a passing CI run SHA. Source presence is not execution evidence.

### Normative source references

- SVG 1.1 Second Edition, Chapter 3: https://www.w3.org/TR/SVG11/render.html
- SVG 1.1 Second Edition, Appendix G: https://www.w3.org/TR/SVG11/conform.html
- Appendix G explicitly states that an SVG-to-raster transcoder is a viewer and that static viewers must support the SVG-static feature set. This is why this library cannot claim full static-viewer conformance merely by excluding scripting and animation.


## Appendix O — SVG-static feature-string denominator (2026-12-20)

SVG 1.1 Appendix O.2 is normative. The `SVG-static` feature string expands to the following **22 named feature strings**. A Static SVG Viewer must successfully process and render all language features corresponding to this list. This list is the first finite denominator for the language-feature portion of the target profile; it is not the entire G.8 viewer acceptance denominator (which also includes common viewer criteria).

| # | Feature string suffix | SVG 1.1 scope (summary) | Repository inventory evidence | Initial audit status |
|---:|---|---|---|---|
| 1 | `CoreAttribute` | Core attributes and their semantics | XML/parser and common attribute handling | Not clause-audited |
| 2 | `Structure` | SVG document structure and structural elements | XML document model; `engine.go` | Partial; full element/attribute matrix absent |
| 3 | `ContainerAttribute` | Container element attributes | Feature inventory has broad container/viewport work | Not clause-audited |
| 4 | `ConditionalProcessing` | `switch`, `requiredFeatures`, `requiredExtensions`, `systemLanguage` | No complete normative matrix identified | Not inventoried; likely major gap |
| 5 | `Image` | Embedded image element and image processing | `image_element.go`, `image_element_test.go` | Partial; image-rendering and URI contexts open |
| 6 | `Style` | Styling properties, CSS and presentation attributes | `paint.go`, CSS parser/cascade; extensive `paint_test.go` and CSS tests | Partial; full property/value/applicability matrix absent |
| 7 | `ViewportAttribute` | Viewport and viewBox attributes | `engine.go`, viewport/viewBox tests | Partial; full nested viewport and invalid-value matrix absent |
| 8 | `Shape` | Basic shapes and path geometry | `engine.go`, `path.go`, shape/path tests | Partial; complete geometry grammar and edge matrix absent |
| 9 | `Text` | SVG text content, layout and positioning | `font.go`, text layout plan and text tests | Partial; complete SVG text and font semantics not established |
| 10 | `PaintAttribute` | Fill, stroke and paint-server semantics | `paint.go`, `stroke_test.go`, paint tests | Partial; all paint syntax and paint-order semantics not accepted |
| 11 | `OpacityAttribute` | Opacity and related alpha semantics | `engine.go` compositing; group opacity tests | Implemented-unverified for targeted cases; full property matrix open |
| 12 | `GraphicsAttribute` | Graphics-related presentation attributes | Paint, transform, clipping and compositing code | Not clause-audited |
| 13 | `Marker` | Marker element and placement | `marker.go`, `marker_test.go` | Partial; complete markerUnits/viewBox/overflow/context paint matrix open |
| 14 | `ColorProfile` | Color profiles and ICC-related behavior | Color code and color tests | Not established; ICC/color-profile conformance requires dedicated audit |
| 15 | `Gradient` | Linear/radial gradients and inheritance | Paint server implementation and gradient tests | Partial; complete spread/transform/href/color interpolation matrix open |
| 16 | `Pattern` | Pattern paint servers and tiling | Pattern implementation and pattern tests | Partial; tile geometry/units/transform/host parity acceptance open |
| 17 | `Clip` | Clip paths and clip geometry | Clip implementation and `clip_test.go` | Partial; complete units, transforms, text and edge coverage open |
| 18 | `Mask` | Mask region/content and compositing | Mask implementation and `mask_test.go` | Partial; luminance, alpha, units and color-space oracle open |
| 19 | `Filter` | Filter effects and primitive semantics | `filter.go`, `filter_test.go`, filter plans | Partial; known feature and primitive gaps; execution/oracle pending |
| 20 | `XlinkAttribute` | XLink attributes and reference semantics | Namespace/XLink parser and href matrix tests | Partial; every URI consumer and precedence rule not yet audited |
| 21 | `Font` | SVG font resources and font semantics | `font.go`, font adapter/tests | Not established; SVG Fonts feature set needs full clause audit |
| 22 | `Extensibility` | Foreign namespaces and extensibility points | Namespace-aware XML model and namespace tests | Partial; complete XML Namespaces conformance not proven |

**Correction to denominator:** the normative list contains **22** feature strings, not 23. The numbering above is 1–22; use 22 as the count. (The earlier sentence's “23” is superseded by this explicit correction.)

### Denominator and status policy

- Language feature denominator: 22 SVG-static feature strings, with each feature expanded into normative clauses in a later pass. A feature can only be accepted when all applicable clauses are mapped to implementation, tests, executed evidence and independent rendering oracle where observable output is involved.
- Viewer common-criteria denominator: Appendix G.8 criteria are tracked separately; do not merge them into the 22 language feature count.
- The current inventory is not complete enough to calculate a meaningful pass percentage: rows marked partial or not inventoried are not passes, and a single feature string can contain many independent requirements.
- SVG 1.1 feature strings are not interchangeable with SVG 2 feature inventories. SVG 2 additions remain a separate compatibility target and must not inflate or silently alter the SVG 1.1 denominator.

### Immediate feature-string audit order

1. `ConditionalProcessing`, `CoreAttribute`, `Structure`, `ContainerAttribute`: identify every applicable element/attribute and the behavior for unsupported required features.
2. `Image`, `Style`, `ViewportAttribute`, `Shape`: derive clause-level matrices and missing rendered fixtures.
3. `Text`, `Font`: reconcile SVG 1.1 text/font semantics with the project's chosen font provider and explicitly bounded profile.
4. `PaintAttribute`, `GraphicsAttribute`, `OpacityAttribute`, `Marker`: audit property applicability, inherited values and paint/compositing order.
5. `ColorProfile`, `Gradient`, `Pattern`, `Clip`, `Mask`, `Filter`: complete rendering semantics and reference-oracle acceptance.
6. `XlinkAttribute`, `Extensibility`: complete URI consumer and XML Namespaces processing matrix.

### XML 1.0 conformance blocker

The current XML regression inventory explicitly includes `TestParseSVGRejectsDocumentTypeDeclarations`. XML 1.0 defines document type declarations and associated grammar. Rejecting every DOCTYPE may be a deliberate safe-input policy, but it cannot be represented as complete XML 1.0 parser support without a documented profile exception or a standards-compatible secure processing strategy. This is a conformance blocker, not merely a missing test. The next implementation decision must preserve XXE/resource safety while distinguishing syntactic XML parsing from external subset/entity resolution; no unsafe entity expansion should be introduced just to increase a conformance score.

### Normative reference

- SVG 1.1 Second Edition, Appendix O.2 Feature Strings: https://www.w3.org/TR/SVG11/feature
- SVG 1.1 Second Edition, Appendix G.7/G.8 Conformance Criteria: https://www.w3.org/TR/SVG11/conform.html


### ConditionalProcessing — implementation-to-test trace (2026-12-20)

| SVG 1.1 behavior | Implementation path | Consolidated regression tests | Status / caveat |
|---|---|---|---|
| `switch` evaluates direct children in document order and renders only the first eligible child | `engine.go: renderNodeContent` switch-child selection; `renderNode` conditional gate | `svg2image_test.go: TestSVG11ConditionalProcessingSwitchUsesFirstEligibleChild` | Implemented-unverified; first-match path now has an explicit pixel regression. |
| Missing conditional attributes default to true | `conditionalProcessingMatches` | Covered indirectly by final unconditional fallback in `TestSVG11ConditionalProcessingSwitchUsesFirstEligibleChild` and `...SkipsUnsupportedRequirements` | Implemented-unverified. |
| `systemLanguage` accepts comma-separated BCP 47 tags and the SVG 1.1 hyphen-delimited prefix direction | `systemLanguageMatches`, `validLanguageTag`, `Options.Languages` | `TestSVG11SystemLanguageUsesHyphenDelimitedPrefixOnly`; `TestSVG11ConditionalProcessingHonorsLanguageOnIndividualElement` | Implemented-unverified; no default OS language detection: caller must pass `Options.Languages`; empty list rejects language-gated elements. |
| `requiredFeatures` is an all-of whitespace-separated feature list; empty or unsupported requirements evaluate false | `requiredFeaturesSupported` | `TestSVG11ConditionalProcessingSwitchSkipsUnsupportedRequirements` | Conservative fail-closed behavior. No SVG feature groups are currently advertised as fully supported, so even known suffixes such as `#Shape` are rejected. |
| `requiredExtensions` is an all-of extension-IRI list; empty or unregistered requirements evaluate false | `requiredExtensionsSupported` | `TestSVG11ConditionalProcessingSwitchSkipsUnsupportedRequirements` | Conservative fail-closed behavior; there is no registered extension capability set. |
| Conditional attributes on a non-`switch` renderable element gate that element | `renderNode` calls `conditionalProcessingMatches` before painting | `TestSVG11ConditionalProcessingHonorsLanguageOnIndividualElement` | Implemented-unverified for the tested shape case. |

**Normative applicability caveat:** SVG 1.1 §5.8.1 does not apply these attributes uniformly to every SVG element: it identifies affected text/link/foreignObject and animation elements, says they have no effect on mask/clipPath/pattern, and excludes non-render-tree elements such as defs/cursor. The current renderer's early `renderNode` gate is broad. A subsequent pass must compare that broad gate with the §5.8.1 applicability table, especially resource elements rendered through references; do not mark this feature accepted until this discrepancy is resolved.

**API language contract:** `Options.Languages` is the explicit deterministic source of preferred BCP 47 tags. An empty slice means no preferred languages are configured; this is not equivalent to querying the host operating system. Document this as API behavior and keep it stable for reproducible rendering.

Normative reference: SVG 1.1 §5.8, https://www.w3.org/TR/SVG11/struct.html. The `switch` algorithm selects the first direct child whose conditional tests all pass; `requiredFeatures` empty string evaluates false; language matching is a hyphen-delimited prefix test in the direction specified by the Recommendation. <Cite refs={["turn722652search5","turn722652search8"]}/>


### ConditionalProcessing — referenced-element correction (2026-12-20)

A deeper trace of the SVG 1.1 §5.8.1 rule that conditional tests affect direct rendering but must not make an element unavailable to a reference (for example, `use`) found a concrete defect in the original early gate in `renderNode`: a target with a failing `systemLanguage` was also suppressed when instantiated by `use`.

**Fix:** `renderNode` now detects the active referenced target ID in the existing `useStack` and bypasses only that target's own conditional test during its `use` instance render. Descendants still pass through the normal conditional-processing check. This keeps the direct-rendering condition local to the target and does not disable conditions throughout the shadow subtree.

Added to the existing `svg2image_test.go`:
- `TestSVG11ConditionalProcessingDoesNotBlockUseReference`: a French-gated referenced rectangle remains available to an English-configured `use`.
- `TestSVG11ConditionalProcessingStillAppliesInsideUseShadowTree`: a conditionally excluded descendant remains excluded after its parent group is instantiated.

This replaces the earlier broad statement that the early gate was uniformly wrong for every resource element. The verified defect is specifically the referenced-target/direct-rendering distinction. Resource-element applicability (including mask, clipPath, pattern, gradients, defs, cursor) remains a separate clause audit; do not infer it is complete from this fix.

Normative source: SVG 1.1 §5.8.1 explicitly says conditional-processing attributes affect direct rendering but do not prevent successful references. <Cite refs={["turn736530search0","turn736530search2"]}/>


### ConditionalProcessing — SVG 1.1 element applicability correction (2026-12-20)

A clause-level re-check against the SVG 1.1 Second Edition Recommendation exposed a second conformance defect: the previous `renderNode` gate applied `systemLanguage`, `requiredFeatures`, and `requiredExtensions` to ordinary shapes and containers, although SVG 1.1 §5.8.1 does not make those attributes general-purpose display switches.

**Normative applicability implemented:**
- Direct-rendering checks apply to `a`, `altGlyph`, `foreignObject`, `textPath`, `tref`, and `tspan`.
- The attributes have no effect on `mask`, `clipPath`, and `pattern`; they do not apply to non-render-tree `defs` and `cursor`.
- `switch` remains special: it evaluates all three tests on each direct child in document order, irrespective of the child's element name, and selects the first passing child.
- Referenced targets remain available through `use`; the target's own direct-rendering test is bypassed for the reference instance, while applicable descendants still evaluate their own tests.

**Code change:** added `conditionalProcessingAppliesToDirectRendering` and restricted the ordinary `renderNode` gate to the SVG 1.1 applicable element set. Kept `conditionalProcessingMatches` general-purpose for `switch` child selection.

**Regression test corrections/additions in existing `svg2image_test.go`:**
- Updated individual-element language gating to use `a` rather than `rect`.
- Added `TestSVG11ConditionalProcessingHasNoEffectOnOrdinaryShapeOutsideSwitch` to ensure a language attribute on a shape does not gate its direct rendering.
- Updated the `use` reference regression to reference a conditionally gated `a` target.
- Updated the shadow-tree test so a nested `a` is gated while the referenced group remains available.
- Existing `switch` tests continue to place conditions on `rect` children, verifying that `switch` evaluates its direct children regardless of their normal direct-rendering applicability.

This corrects the earlier test's invalid assumption that `systemLanguage` on an ordinary `rect` gates direct rendering. The element applicability rule is now explicit in both code and tests. Animation element timing/activation is outside the current static renderer and remains unsupported; it is not counted as implemented.

Normative source: SVG 1.1 Second Edition §5.8.1. <Cite refs={["turn924546search25","turn924546search0"]}/>


### ConditionalProcessing — switch candidate selection versus display/visibility

SVG 1.1 §5.8.2 specifies that `switch` evaluates conditional attributes on direct children in document order; presentation properties `display` and `visibility` do not participate in that eligibility test. The current code selects a child using `conditionalProcessingMatches` before the selected child enters normal rendering, where `display:none` can suppress its paint. Thus a hidden first eligible child must not cause fallback to a later child.

Added `TestSVG11SwitchEligibilityIgnoresDisplayAndVisibility` to the existing `svg2image_test.go`, covering both `display="none"` and `visibility="hidden"` on the first eligible child. Expected result is no painted pixel, not the later blue fallback. This preserves the distinction between candidate selection and subsequent painting.

Normative source: SVG 1.1 §5.8.2. <Cite refs={["turn924546search25","turn924546search0"]}/>


### ConditionalProcessing — correction: simple-switch semantics outside <switch>

A subsequent cross-check of §§5.8.3–5.8.5 corrects the previous applicability interpretation. Each of `requiredFeatures`, `requiredExtensions`, and `systemLanguage` explicitly acts as a simple switch on the element when used outside a `switch`; a failing test suppresses that element and its children. The §5.8.1 overview's list of common elements must not be read as prohibiting these per-element semantics elsewhere.

The actual resource exception is the never-directly-rendered resource root: §5.8.1 and §5.8.6 state that test attributes have no effect on `mask`, `clipPath`, `linearGradient`, `radialGradient`, and `pattern`; `defs` and `cursor` are outside the rendering tree. These resource roots remain referenceable regardless of their own test attributes. Their rendered content is processed as content: for example, existing Pattern and Mask regressions verify that an unsupported `requiredFeatures` on a child shape suppresses that child while the resource itself remains usable.

Implementation correction: `conditionalProcessingAppliesToDirectRendering` now excludes only the non-rendered resource roots (`defs`, `cursor`, `mask`, `clipPath`, `pattern`, `linearGradient`, `radialGradient`) and permits test evaluation on ordinary rendered content. The <switch> candidate-selection path remains independently unconditional over direct children. The use-target reference exception remains in place.

Regression correction: renamed/reworked the ordinary-shape test to `TestSVG11ConditionalProcessingOutsideSwitchGatesElementRendering`, asserting that an unsupported `requiredFeatures` suppresses the shape outside <switch>. Existing `TestPatternConditionalAttributesDoNotDisableReference` and `TestMaskConditionalAttributesDoNotDisableReference` preserve the distinction between an ignored resource-root test and an effective child-content test.

Normative sources: SVG 1.1 §§5.8.1–5.8.6. <Cite refs={["turn147861search0","turn147861search1"]}/>


### ConditionalProcessing — referenced paint-resource root regression matrix

Source inspection of the three existing resource paths confirms that the resource root is not passed through ordinary direct rendering, while its content is rendered through `renderNode`:
- `pattern.go`: Pattern tile builders render each content child with `renderNode`.
- ClipPath path in `engine.go`: the resource root is resolved as a clip resource; its geometry children are normalized and rendered independently.
- Mask path: the Mask root is resolved as a resource and its content is rendered into a bounded surface.

Existing consolidated regression coverage:
| Resource root | Root test attributes must not disable reference | Child test attributes must affect content |
|---|---|---|
| Pattern | `TestPatternConditionalAttributesDoNotDisableReference` | same test: unsupported child `requiredFeatures` contributes no paint |
| Mask | `TestMaskConditionalAttributesDoNotDisableReference` | same test: unsupported child `requiredFeatures` contributes no mask coverage |
| ClipPath | `TestClipPathConditionalAttributesDoNotDisableReference` | geometry child semantics are exercised through the shared `renderNode` path; SVG 1.1 clipPath content model disallows the conditional text/link containers used for the direct-rendering tests |

The three resource-root tests were present before this audit and were rechecked against the updated helper. They cover ignored root attributes for all three resources and effective child-shape `requiredFeatures` behavior for Pattern and Mask. This is source-level traceability, not executed test evidence.


## CoreAttribute / Structure — initial source-and-test audit (2026-12-20)

This is a traceability audit, not a claim of complete SVG 1.1 conformance.

| Clause area | Current source/test evidence | Audit result / remaining gap |
|---|---|---|
| XML namespace identity and prefix scope | `parseSVG` resolves raw QNames against scoped namespace maps; `xml_test.go` covers prefix shadowing/restoration, default namespace behavior, reserved XML namespace bindings, expanded-name duplicate attributes, and foreign namespace identity | Strong parser-level coverage; full XML 1.0/Namespaces conformance is still not established |
| XLink and SVG2 `href` separation | Parser maps only the XLink namespace's `href` to `xlink:href`; separate tests cover namespace aliasing and precedence | Source/test evidence exists; external IRI fetching remains outside the current local-fragment model |
| `xml:lang` | Parser preserves the expanded XML namespace key; CSS `:lang()` walks ancestors and observes the nearest explicit XML language declaration | Grouped `svg2image_test.go` coverage now pins inheritance, nearest-declaration override, empty reset, case-insensitive matching, quoted/wildcard/comma ranges, and hyphen-delimited subtag boundaries (L2224); full language-sensitive SVG text remains unsupported |
| `xml:space` | Parser preserves the XML namespace-qualified attribute and has `TestParseSVGPreservesXMLSpaceAndLangPerElement` | Runtime whitespace semantics are not demonstrated for SVG text; text rendering is not currently a complete supported feature |
| `xml:base` | `uri.go` computes inherited effective bases from optional absolute `Options.BaseURI`, classifies same-document references, normalizes resource identity, and decodes fragments once; node-aware consumers use the shared resolver | Implemented source path with grouped `xml_test.go` / `reference_test.go` coverage; no resource I/O occurs. External document/resource loading remains deliberately unsupported and requires a separate opt-in security design |
| IDs and local fragments | `renderTreeWithBudget` builds a document ID map; reference tests cover percent-encoded fragments, duplicate-ID final-target behavior, invalid references and recursion/depth limits | Local-fragment behavior has extensive tests; duplicate-ID recovery is deterministic but is not proof of validity checking against all SVG/XML ID constraints |
| `defs`, `symbol`, `use` | `defs` and `symbol` are excluded from ordinary descendant rendering; `use` expands references; `use_test.go` covers symbol viewports, dimensions, transforms, nested references, href precedence and depth | Broad source/test evidence; external references, full shadow-tree DOM semantics and all style inheritance edge cases remain separate audit items |
| Root SVG / viewBox | `Render` resolves root intrinsic sizing and viewBox; `svg2image_test.go`, `viewbox_parser_test.go`, and `engine_viewport_test.go` contain related regression coverage | Many sizing cases are tested; G.8 viewer-level accuracy and independent renderer comparisons remain unverified |

**Immediate CoreAttribute/Structure gaps to resolve before marking complete:**
1. Record DOCTYPE/DTD processing as an explicit secure-profile exclusion: the parser rejects all XML directives, performs no external-subset fetch, and does not expand declared general entities. Do not weaken this boundary without a bounded, standards-reviewed entity policy and XXE/resource-exhaustion tests; this exclusion means full XML 1.0 DTD processing is not claimed.
2. Define observable `xml:space` behavior when SVG text rendering is brought into scope; preserving the attribute in the node map alone is not semantic support.
3. Expand clause-level traceability for core attributes, structural elements, and all `use` instance inheritance rules.
4. Keep local-fragment duplicate-ID behavior separate from XML ID validity/conformance.
5. Execute the grouped XML, URI, CSS selector, and reference tests and obtain independent renderer evidence before changing any acceptance state.

Validation status: source inspection and test-authoring evidence only. The L2224 regression has not been executed; no Go test/vet pass or independent renderer comparison is claimed.


### G.8 compressed SVG streams — bounded input support (2026-12-20)

- `Render` now recognizes gzip and zlib-wrapped DEFLATE streams and decodes them before XML parsing. `RenderReader` and `ConvertReader` share this path through `Render` / `Convert`.
- `MaxInputBytes` bounds both the supplied compressed bytes and the expanded SVG document. Expansion reads at most limit+1 bytes, so a highly compressible payload cannot bypass the existing input budget.
- Regression authoring is grouped in the existing `svg2image_test.go`: valid gzip/zlib streams, Render/RenderReader parity, expanded-size rejection, and truncated-stream rejection. No new test file or runtime dependency.
- Classification: **implemented-unverified**. Tests have not executed because the exact-head Actions runner is still unavailable; no G.8 acceptance is claimed. HTTP Content-Encoding header negotiation remains out-of-profile because this library does not implement an HTTP client.


### G.8 image-rendering sampling hint (2026-12-20)

- `image-rendering` was already accepted by the SVG 1.1 property/presentation-attribute machinery but was not consulted by `<image>` sampling. The prior implementation therefore always used bilinear interpolation.
- Added inherited property resolution for the image element, including presentation attributes, inline styles, ancestor inheritance, and CSS variable substitution. `optimizeSpeed` selects nearest-neighbor sampling; `auto` and `optimizeQuality` retain bilinear sampling as the current higher-quality path.
- Added grouped rendered-output coverage to `image_element_test.go` for presentation attributes, inline style, inherited group value, auto/quality behavior, absolute non-zero source bounds, and coordinate clamping.
- Classification: **partially implemented-unverified**. The property hint now affects rendering, but full visual-accuracy acceptance requires execution and independent viewer comparison; bilinear is the current quality ceiling, not proof of all implementation-dependent optimizeQuality behavior.


### XML 1.0 — required UTF-16 encodings (2026-12-20)

- `parseSVG` now detects UTF-16BE/UTF-16LE byte-order marks and decodes incrementally to UTF-8 before tokenization. The decoder validates odd byte counts and surrogate pairing; it does not buffer the entire document.
- XML declaration encoding is checked against the detected byte encoding. UTF-16 BOM input requires `encoding="UTF-16"`; UTF-8 input continues to accept UTF-8 declarations only. Optional encodings such as ISO-8859-1 remain unsupported without a registered decoder.
- Added grouped `xml_test.go` coverage for both byte orders, non-ASCII BMP and supplementary-plane characters, malformed byte lengths, unpaired surrogates and declaration mismatch.
- Classification: **implemented-unverified** for mandatory UTF-16 encoding paths. Full XML 1.0 conformance remains unsupported as a claim because DTD/general entity processing is deliberately excluded and the complete XML grammar/encoding matrix is not closed.


- XML Appendix F autodetection follow-up (2026-12-20): UTF-16BE/LE are now also detected from the initial byte signatures without a BOM (`00 3C 00 3F` / `3C 00 3F 00`). Existing grouped XML tests cover both BOM and no-BOM forms. Status remains implemented-unverified pending CI execution.


## Filter Effects extension classification note (2026-12-20)

- Normative `feConvolveMatrix edgeMode` values: `duplicate`, `wrap`, `none` (SVG 1.1 Second Edition §15.13; Filter Effects Module Level 1 §9.9).
- `mirror` is currently accepted by go-svg as an implementation extension. It is **not** part of the normative value set and must not be counted toward SVG 1.1 / Filter Effects Level 1 conformance.
- The optional mirror branch in the Gaussian blur helper is also an implementation extension, not a normative `feGaussianBlur edgeMode` attribute.
- Preserve extension behavior for compatibility, but keep it separate from the protocol coverage denominator and add invalid-value/default-processing cases to the normative audit.


### ConditionalProcessing — advertise only the implemented SVG 1.1 Shape feature string (2026-12-21)

SVG 1.1 Second Edition Appendix O defines the `Shape` feature string as support for `rect`, `circle`, `line`, `polyline`, `polygon`, `ellipse`, and `path`. The renderer has implementations for all seven elements, so `http://www.w3.org/TR/SVG11/feature#Shape` is now the first explicitly advertised feature capability. Other feature strings, including aggregate `SVG-static`, remain unsupported and fail closed; the change does not imply complete SVG 1.1 static-viewer support.

Grouped regressions in `svg2image_test.go` now verify all seven shape elements under the supported feature string and verify that `<switch>` selects that first eligible child ahead of unsupported/empty requirement fallbacks. The existing empty-list and unknown-extension behavior remains fail-closed.

Normative source: [SVG 1.1 Second Edition, Appendix O (Feature Strings)](https://www.w3.org/TR/SVG11/REC-SVG11-20110816.pdf#page=814); see also [§5.8.3 requiredFeatures](https://www.w3.org/TR/SVG11/struct.html#RequiredFeaturesAttribute).

**Classification:** implementation and tests authored; exact-HEAD execution pending. This is one feature-string capability, not completion of the ConditionalProcessing chapter or a global coverage increase.


### ConditionalProcessing — verify requiredFeatures list semantics (2026-12-21)

Added table-driven regression coverage for SVG 1.1 requiredFeatures tokenization and all-of matching: supported singleton and repeated tokens, tab/CR/LF/space separators, unsupported tokens in either position, comma non-separator behavior, case sensitivity, empty and whitespace-only lists. Tests are grouped in the existing `svg2image_test.go`.

**Classification:** regression cases authored; exact-HEAD execution pending. This validates list semantics for the one currently advertised Shape URI and does not expand the advertised feature set.


### ConditionalProcessing — restrict feature/extension separators to SVG list-of-strings whitespace (2026-12-21)

A targeted conformance audit found that the shared whitespace predicate also treated form-feed as a separator. SVG 1.1 `list-of-strings` defines separators as space, tab, line feed, and carriage return only. Updated the conditional-processing list tokenizer accordingly; form-feed can no longer split `requiredFeatures` or `requiredExtensions` tokens. Added regressions to the existing `svg2image_test.go`.

Normative references: [SVG 1.1 §5.8.3](https://www.w3.org/TR/SVG11/struct.html#RequiredFeaturesAttribute), [SVG 1.1 Basic Data Types — list-of-strings](https://www.w3.org/TR/SVG11/types.html).

**Classification:** implementation and regression tests committed; exact-HEAD CI pending.


### L2504 correction — enforce the four-character separator in code and runtime tests (2026-12-21)

A source review caught that the first L2504 patch updated the ledger and introduced intended regression cases but its escaped source replacement did not actually remove form-feed from the predicate, and the test literals initially represented backslash-plus-f rather than a form-feed. This corrective commit changes the predicate to the exact four XML list-of-strings separators and makes both tests construct an actual U+000C form-feed at runtime. L2504 remains unverified until CI completes.


### L2505 — exact-HEAD conditional-processing and Filter evidence (2026-12-21)

Run #18672 on `f23a7a59d700d2e2c6ccc4c00eb124b52e2c1697` completed Test FAIL / Vet PASS. Five ConditionalProcessing integration tests failed, including systemLanguage selection and Shape Feature rendering through public `Render`; the direct `requiredFeatures` token-list helper test passed. Therefore the Shape feature string is implemented in the capability map but is **not verified end-to-end** and must not count as accepted protocol coverage. The Filter/Background test failures remain a separate, dominant cluster; L2505 records triage only, not a claimed fix.


### L2506 — Conditional-processing fixture namespace correction (2026-12-21)

The failed public-Render regression fixtures from L2502/L2503 omitted `xmlns="http://www.w3.org/2000/svg"`. They therefore did not represent SVG-namespace elements, and SVG presentation attributes such as `fill` were not applicable. Corrected the existing grouped test fixtures. This changes test validity only; no protocol coverage is credited until the corrected exact-HEAD CI passes.


### L2507 — Legacy unnamespaced document compatibility (2026-12-21)

This is a renderer compatibility extension, not a normative SVG 1.1 namespace rule. An unqualified root SVG element activates legacy mode for its unqualified subtree so existing input documents continue to receive SVG element/property semantics. Explicit namespace-qualified documents preserve XML namespace semantics: a child with an empty default namespace remains foreign/unqualified and is not reclassified as SVG. Added paired parser and public-render regression coverage; CI verification is pending.


L2507 refinement: legacy recognition now supplies a synthetic SVG default namespace only when the root `<svg>` has no explicit default namespace declaration. XML namespace scope resolution then naturally preserves descendant `xmlns=""` resets. This avoids treating an explicit no-namespace descendant as SVG merely because the document uses the legacy unqualified root form.


### Filter Effects / Lighting — SVG 1.1 §15.8.4 limitingConeAngle number grammar (DEV-225)

The `feSpotLight` `limitingConeAngle` attribute is specified as `<number>`; SVG 1.1 does not prescribe a 0–180 numeric range. The prior parser and runtime checks rejected finite values outside that interval and therefore imposed a non-normative restriction. Both checks now accept any finite SVG number. Runtime trigonometry reduces degrees modulo 360 before converting to radians, preserving periodic angle semantics without overflowing on large finite values. Non-finite values remain invalid.

Grouped regressions are in the existing `filter_test.go`: negative and >180 values, periodic-equivalent angles, very large finite values, and NaN rejection. Source and test changes are committed; local execution and independent-renderer comparison have not been performed. **Classification: implemented-unverified; no accepted coverage credit yet.**

Normative source: [SVG 1.1 Second Edition §15.8.4–15.8.5](https://www.w3.org/TR/SVG11/single-page.html#LightSourceElement).
