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
