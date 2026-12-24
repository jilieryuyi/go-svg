package svg2image

import (
	"fmt"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

const xmlBaseAttribute = "{http://www.w3.org/XML/1998/namespace}base"

type uriReferenceKind uint8

const (
	uriReferenceInvalid uriReferenceKind = iota
	uriReferenceEmpty
	uriReferenceLocalFragment
	uriReferenceExternal
	uriReferenceUnresolved
)

type resolvedURIReference struct {
	kind uriReferenceKind
	uri *url.URL
	fragment string
}

// parseDocumentBaseURI validates the caller-supplied identity of the SVG
// document. It intentionally performs no I/O.
func parseDocumentBaseURI(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, nil
	}
	if raw != strings.TrimSpace(raw) {
		return nil, ErrInvalidBaseURI
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || strings.ContainsAny(raw, " \t\r\n") {
		return nil, ErrInvalidBaseURI
	}
	return u, nil
}

// assignEffectiveBaseURIs computes XML Base inheritance without mutating the
// authored attribute maps. Relative xml:base values remain relative when no
// absolute document BaseURI was supplied.
func assignEffectiveBaseURIs(root *svgNode, documentBase *url.URL) error {
	if root == nil {
		return fmt.Errorf("nil SVG root")
	}
	var walk func(*svgNode, *url.URL) error
	walk = func(node *svgNode, inherited *url.URL) error {
		current := cloneURL(inherited)
		if authored, ok := node.attrs[xmlBaseAttribute]; ok {
			parsed, err := url.Parse(authored)
			if err != nil || strings.ContainsAny(authored, " \t\r\n") {
				return fmt.Errorf("invalid xml:base %q", authored)
			}
			if current == nil {
				current = parsed
			} else {
				current = resolveXMLBaseReference(current, parsed)
			}
		}
		node.effectiveBaseURI = ""
		if current != nil {
			node.effectiveBaseURI = current.String()
		}
		for _, child := range node.children {
			if err := walk(child, current); err != nil {
				return err
			}
		}
		return nil
	}
	if documentBase != nil { root.documentBaseURI = documentBase.String() } else { root.documentBaseURI = "" }
	return walk(root, documentBase)
}


// resolveXMLBaseReference follows RFC 3986 reference resolution while
// preserving a relative path when the document has no absolute base URI.
// net/url.ResolveReference treats a relative base path as rooted after dot
// segment removal; XML Base inheritance must keep it relative instead.
func resolveXMLBaseReference(base, ref *url.URL) *url.URL {
	if base == nil {
		return cloneURL(ref)
	}
	if base.Scheme != "" || base.Host != "" || strings.HasPrefix(base.Path, "/") ||
		ref.Scheme != "" || ref.Host != "" || strings.HasPrefix(ref.Path, "/") {
		return base.ResolveReference(ref)
	}
	if ref.Path == "" {
		resolved := cloneURL(base)
		if ref.RawQuery != "" || ref.ForceQuery {
			resolved.RawQuery = ref.RawQuery
			resolved.ForceQuery = ref.ForceQuery
		}
		resolved.Fragment = ref.Fragment
		resolved.RawFragment = ref.RawFragment
		return resolved
	}
	basePath := base.EscapedPath()
	dir := basePath
	if !strings.HasSuffix(dir, "/") {
		dir = path.Dir(dir)
		if dir == "." {
			dir = ""
		}
	}
	merged := path.Clean(path.Join(dir, ref.EscapedPath()))
	if strings.HasSuffix(ref.EscapedPath(), "/") && !strings.HasSuffix(merged, "/") {
		merged += "/"
	}
	resolved := cloneURL(ref)
	decoded, err := url.PathUnescape(merged)
	if err != nil {
		return base.ResolveReference(ref)
	}
	resolved.Path = decoded
	resolved.RawPath = ""
	if strings.Contains(merged, "%") {
		resolved.RawPath = merged
	}
	return resolved
}

func cloneURL(u *url.URL) *url.URL {
	if u == nil {
		return nil
	}
	copy := *u
	return &copy
}

// normalizeURIIdentityEscapes applies RFC 3986 percent-encoding
// normalization to a URI component: unreserved octets are decoded and
// hexadecimal digits in all remaining escapes are upper-cased.
func normalizeURIIdentityEscapes(value string) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	out.Grow(len(value))
	for i := 0; i < len(value); {
		if value[i] != '%' || i+2 >= len(value) {
			out.WriteByte(value[i])
			i++
			continue
		}
		hi, okHi := uriHexValue(value[i+1])
		lo, okLo := uriHexValue(value[i+2])
		if !okHi || !okLo {
			out.WriteByte(value[i])
			i++
			continue
		}
		decoded := hi<<4 | lo
		if isURIUnreserved(decoded) {
			out.WriteByte(decoded)
		} else {
			out.WriteByte('%')
			out.WriteByte(hex[hi])
			out.WriteByte(hex[lo])
		}
		i += 3
	}
	return out.String()
}

func uriHexValue(value byte) (byte, bool) {
	switch {
	case value >= '0' && value <= '9':
		return value - '0', true
	case value >= 'a' && value <= 'f':
		return value - 'a' + 10, true
	case value >= 'A' && value <= 'F':
		return value - 'A' + 10, true
	default:
		return 0, false
	}
}

func isURIUnreserved(value byte) bool {
	return value >= 'a' && value <= 'z' ||
		value >= 'A' && value <= 'Z' ||
		value >= '0' && value <= '9' ||
		value == '-' || value == '.' || value == '_' || value == '~'
}

// uriDocumentIdentityKey compares the resource part of an absolute URI,
// excluding its fragment. Scheme and host are case-insensitive; percent
// escapes are normalized without decoding reserved delimiters. Query and
// explicit port information remain part of resource identity.
func uriDocumentIdentityKey(u *url.URL) string {
	if u == nil {
		return ""
	}
	userInfo := ""
	if u.User != nil {
		userInfo = u.User.String()
	}
	forceQuery := ""
	if u.ForceQuery {
		forceQuery = "?"
	}
	return strings.Join([]string{
		strings.ToLower(u.Scheme),
		normalizeURIIdentityEscapes(u.Opaque),
		userInfo,
		strings.ToLower(u.Host),
		normalizeURIIdentityEscapes(u.EscapedPath()),
		normalizeURIIdentityEscapes(u.RawQuery),
		forceQuery,
	}, "\x00")
}

// classifyURIReference resolves a URI-reference against the referring node's
// effective base. Only references to the current document may address its ID
// map; external resources are classified but never loaded.
func classifyURIReference(raw, effectiveBase, documentBase string) resolvedURIReference {
	if raw == "" {
		return resolvedURIReference{kind: uriReferenceEmpty}
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return resolvedURIReference{kind: uriReferenceInvalid}
	}
	var base *url.URL
	if effectiveBase != "" {
		base, err = url.Parse(effectiveBase)
		if err != nil {
			return resolvedURIReference{kind: uriReferenceInvalid}
		}
	}
	resolved := ref
	if base != nil {
		resolved = base.ResolveReference(ref)
	}
	fragmentRaw := ref.Fragment
	if hash := strings.IndexByte(raw, '#'); hash >= 0 {
		fragmentRaw = raw[hash+1:]
	}
	fragment, err := url.PathUnescape(fragmentRaw)
	if err != nil || !utf8.ValidString(fragment) {
		return resolvedURIReference{kind: uriReferenceInvalid}
	}
	result := resolvedURIReference{uri: resolved, fragment: fragment}
	if fragment == "" {
		result.kind = uriReferenceUnresolved
		return result
	}
	if documentBase == "" {
		if effectiveBase == "" && ref.Scheme == "" && ref.Host == "" && ref.Path == "" && ref.RawQuery == "" && strings.HasPrefix(raw, "#") {
			result.kind = uriReferenceLocalFragment
		} else {
			result.kind = uriReferenceExternal
		}
		return result
	}
	doc, docErr := url.Parse(documentBase)
	if docErr != nil {
		result.kind = uriReferenceInvalid
		return result
	}
	// A fragment-only reference addresses the effective base resource itself.
	// Compare that resource directly with the document identity instead of
	// relying on ResolveReference's reconstructed URL: the fragment does not
	// change resource identity and must not turn a same-document reference
	// into an external one.
	if ref.Scheme == "" && ref.Host == "" && ref.Path == "" &&
		ref.RawQuery == "" && !ref.ForceQuery && strings.HasPrefix(raw, "#") {
		// With no explicit effective base, a fragment-only reference is
		// relative to the containing document itself. The document identity
		// supplies that base; treating nil as an external resource incorrectly
		// rejects ordinary local fragment references from standalone callers.
		effectiveResource := base
		if effectiveResource == nil {
			effectiveResource = doc
		}
		if uriDocumentIdentityKey(effectiveResource) == uriDocumentIdentityKey(doc) {
			result.kind = uriReferenceLocalFragment
		} else {
			result.kind = uriReferenceExternal
		}
		return result
	}
	resolvedResource := cloneURL(resolved)
	documentResource := cloneURL(doc)
	resolvedResource.Fragment, resolvedResource.RawFragment = "", ""
	documentResource.Fragment, documentResource.RawFragment = "", ""
	if uriDocumentIdentityKey(resolvedResource) == uriDocumentIdentityKey(documentResource) {
		result.kind = uriReferenceLocalFragment
	} else {
		result.kind = uriReferenceExternal
	}
	return result
}


// classifySVGNodeURIReference resolves a URI-reference using the same XML
// Base/document identity rules as svgNodeLocalFragmentReference, while
// preserving the invalid-vs-external distinction needed for diagnostics.
func classifySVGNodeURIReference(node *svgNode, raw string) resolvedURIReference {
	if node == nil {
		return resolvedURIReference{kind: uriReferenceInvalid}
	}
	root := node
	for root.parent != nil {
		root = root.parent
	}
	return classifyURIReference(trimXMLURIWhitespace(raw), node.effectiveBaseURI, root.documentBaseURI)
}

// svgNodeLocalFragmentReference resolves an element reference in the context
// of its XML Base and the identity of the containing SVG document. It returns
// an ID only when the URI identifies this document; external resources are
// never accidentally looked up in the local ID table.
func svgNodeLocalFragmentReference(node *svgNode, raw string) string {
	if node == nil {
		return ""
	}
	return svgNodeLocalFragmentReferenceExact(node, trimXMLURIWhitespace(raw))
}

func trimXMLURIWhitespace(raw string) string {
	return strings.Trim(raw, " \t\r\n")
}

// svgNodeLocalFragmentReferenceExact resolves a URI without changing the
// authored URI-reference token. CSS quoted url() values use this path because
// whitespace inside the quoted string is part of its URL token.
func svgNodeLocalFragmentReferenceExact(node *svgNode, raw string) string {
	if node == nil {
		return ""
	}
	root := node
	for root.parent != nil {
		root = root.parent
	}
	resolved := classifyURIReference(raw, node.effectiveBaseURI, root.documentBaseURI)
	if resolved.kind != uriReferenceLocalFragment {
		return ""
	}
	return resolved.fragment
}


// svgNodeGradientReference applies the shared URI identity check to a CSS
// url() paint-server reference. The CSS tokenizer remains responsible for
// extracting the URL token; this helper decides whether its fragment belongs
// to the current SVG document.
func svgNodeCSSURLPaintReference(node *svgNode, raw string) string {
	if node == nil {
		return ""
	}
	target, _, ok := parseCSSURLFunction(raw)
	if !ok {
		return ""
	}
	return svgNodeLocalFragmentReferenceExact(node, target)
}

// svgNodeCSSURLReference accepts a URL-only CSS value. Callers that support
// SVG2 paint fallbacks use svgNodeCSSURLPaintReference instead.
func svgNodeCSSURLReference(node *svgNode, raw string) string {
	if _, rest, ok := parseCSSURLFunction(raw); !ok || strings.Trim(rest, " \t\n\r\f") != "" {
		return ""
	}
	return svgNodeCSSURLPaintReference(node, raw)
}
