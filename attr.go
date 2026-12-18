package dom

import (
	"slices"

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
// if it is missing.
func SetAttr(n *html.Node, name, val string) {
	if n == nil {
		return
	}
	for i, a := range n.Attr {
		if attrName(a) == name {
			n.Attr[i].Val = val
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: name, Val: val})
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
