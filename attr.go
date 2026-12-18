package dom

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// attrName returns the attribute's name as written in HTML, including any
// namespace prefix, such as "xlink:href".
func attrName(a html.Attribute) string {
	if a.Namespace != "" {
		return a.Namespace + ":" + a.Key
	}
	return a.Key
}

// isValidAttrName reports whether name can be rendered as an attribute name.
// Names are rendered without escaping, so others would break the markup.
func isValidAttrName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return r <= ' ' || r == 0x7f || strings.ContainsRune(`"'<>/=`, r)
	})
}

// GetAttr returns the value of n's attribute with the given name, and whether
// the attribute is present. Names are case-sensitive; the parser lowercases
// those of HTML elements.
func GetAttr(n *html.Node, name string) (string, bool) {
	if n == nil {
		return "", false
	}
	for _, a := range n.Attr {
		if attrName(a) == name {
			return a.Val, true
		}
	}
	return "", false
}

// SetAttr sets n's attribute with the given name to val, adding the attribute
// if it is missing. The value is escaped when rendered, but not sanitized: it
// can still be a javascript: URL, for example.
//
// It reports whether the attribute was set, which fails if n is not an element
// or name is not a valid attribute name.
func SetAttr(n *html.Node, name, val string) bool {
	if n == nil || n.Type != html.ElementNode || !isValidAttrName(name) {
		return false
	}
	for i, a := range n.Attr {
		if attrName(a) == name {
			n.Attr[i].Val = val
			return true
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: name, Val: val})
	return true
}

// RemoveAttr removes n's attribute with the given name, if present.
func RemoveAttr(n *html.Node, name string) {
	if n == nil {
		return
	}
	n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool {
		return attrName(a) == name
	})
}

func matchAttrs(src, find *html.Node) bool {
	attrCount := len(find.Attr)
	findCount := 0
	for _, s := range src.Attr {
		for _, f := range find.Attr {
			// find Key and Val
			if f.Val != "" {
				if s.Val == f.Val && s.Key == f.Key && s.Key != "" {
					findCount++
				}
				continue
			}

			// find key only
			if s.Key == f.Key && s.Key != "" {
				findCount++
			}
		}
	}

	return attrCount == findCount
}
