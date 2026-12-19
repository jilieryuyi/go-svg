package svg2image

import (
	"fmt"
	"net/url"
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
				current = current.ResolveReference(parsed)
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

func cloneURL(u *url.URL) *url.URL {
	if u == nil {
		return nil
	}
	copy := *u
	return &copy
}

// classifyURIReference resolves a URI-reference against the referring node's
// effective base. Only references to the current document may address its ID
// map; external resources are classified but never loaded.
func classifyURIReference(raw, effectiveBase, documentBase string) resolvedURIReference {
	raw = strings.TrimSpace(raw)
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
	resolvedResource := cloneURL(resolved)
	documentResource := cloneURL(doc)
	resolvedResource.Fragment, resolvedResource.RawFragment = "", ""
	documentResource.Fragment, documentResource.RawFragment = "", ""
	if resolvedResource.String() == documentResource.String() {
		result.kind = uriReferenceLocalFragment
	} else {
		result.kind = uriReferenceExternal
	}
	return result
}


// svgNodeLocalFragmentReference resolves an element reference in the context
// of its XML Base and the identity of the containing SVG document. It returns
// an ID only when the URI identifies this document; external resources are
// never accidentally looked up in the local ID table.
func svgNodeLocalFragmentReference(node *svgNode, raw string) string {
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
	return svgNodeLocalFragmentReference(node, strings.TrimSpace(target))
}

// svgNodeCSSURLReference accepts a URL-only CSS value. Callers that support
// SVG2 paint fallbacks use svgNodeCSSURLPaintReference instead.
func svgNodeCSSURLReference(node *svgNode, raw string) string {
	if _, rest, ok := parseCSSURLFunction(raw); !ok || strings.TrimSpace(rest) != "" {
		return ""
	}
	return svgNodeCSSURLPaintReference(node, raw)
}
