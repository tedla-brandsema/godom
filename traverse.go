package dom

import (
	"strings"

	"golang.org/x/net/html"
)

// Matcher reports whether a node is one to look for.
type Matcher func(n *html.Node) bool

// FindNode returns the first descendant of root that matches, in document
// order, or nil if there is none. The root itself is not considered.
func FindNode(root *html.Node, match Matcher) *html.Node {
	if root == nil {
		return nil
	}
	for n := range root.Descendants() {
		if match(n) {
			return n
		}
	}
	return nil
}

// FindNodes returns all descendants of root that match, in document order. The
// root itself is not considered. The tree can safely be changed while ranging
// over the result.
func FindNodes(root *html.Node, match Matcher) []*html.Node {
	if root == nil {
		return nil
	}
	var nodes []*html.Node
	for n := range root.Descendants() {
		if match(n) {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// Closest returns the nearest match going up the tree, starting with n itself,
// or nil if there is none.
func Closest(n *html.Node, match Matcher) *html.Node {
	for ; n != nil; n = n.Parent {
		if match(n) {
			return n
		}
	}
	return nil
}

// Walk calls visit for n and its descendants, in document order. If visit
// returns false, the node's children are skipped.
//
// To visit every node, or to stop early, range over n.Descendants() instead.
// The visit function must not move or remove the node it is given; use
// [FindNodes] to collect the nodes first.
func Walk(n *html.Node, visit func(n *html.Node) bool) {
	if n == nil || !visit(n) {
		return
	}
	for c := range n.ChildNodes() {
		Walk(c, visit)
	}
}

// ChildElements returns the children of n that are elements, leaving out text
// and comments.
func ChildElements(n *html.Node) []*html.Node {
	var elems []*html.Node
	for c := FirstElement(n); c != nil; c = NextElement(c) {
		elems = append(elems, c)
	}
	return elems
}

// FirstElement returns the first child of n that is an element, or nil if there
// is none.
func FirstElement(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
	return elementFrom(n.FirstChild)
}

// LastElement returns the last child of n that is an element, or nil if there
// is none.
func LastElement(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
	return elementBackFrom(n.LastChild)
}

// NextElement returns the nearest sibling after n that is an element, or nil if
// there is none.
func NextElement(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
	return elementFrom(n.NextSibling)
}

// PrevElement returns the nearest sibling before n that is an element, or nil
// if there is none.
func PrevElement(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
	return elementBackFrom(n.PrevSibling)
}

// ByTag matches elements with the given tag name, ignoring case.
func ByTag(tag string) Matcher {
	return func(n *html.Node) bool {
		return isElement(n) && strings.EqualFold(n.Data, tag)
	}
}

// ByID matches elements with the given id.
func ByID(id string) Matcher {
	return ByAttrVal("id", id)
}

// ByClass matches elements that have the given class, possibly among others.
func ByClass(class string) Matcher {
	return func(n *html.Node) bool {
		return isElement(n) && HasClass(n, class)
	}
}

// ByAttr matches elements that have the named attribute, whatever its value.
func ByAttr(name string) Matcher {
	return func(n *html.Node) bool {
		_, ok := GetAttr(n, name)
		return ok && isElement(n)
	}
}

// ByAttrVal matches elements whose named attribute is exactly val. An empty val
// matches attributes that are present but empty, not missing ones.
func ByAttrVal(name, val string) Matcher {
	return func(n *html.Node) bool {
		got, ok := GetAttr(n, name)
		return ok && got == val && isElement(n)
	}
}

// MatchAll matches nodes that all of the given matchers match. Without any, it
// matches every node.
func MatchAll(matchers ...Matcher) Matcher {
	return func(n *html.Node) bool {
		for _, match := range matchers {
			if !match(n) {
				return false
			}
		}
		return true
	}
}

// elementFrom returns the first element among n and the siblings after it.
func elementFrom(n *html.Node) *html.Node {
	for n != nil && !isElement(n) {
		n = n.NextSibling
	}
	return n
}

// elementBackFrom returns the first element among n and the siblings before it,
// going backwards.
func elementBackFrom(n *html.Node) *html.Node {
	for n != nil && !isElement(n) {
		n = n.PrevSibling
	}
	return n
}

// isElement reports whether n is an element, which rules out a doctype: that
// has attributes too.
func isElement(n *html.Node) bool {
	return n != nil && n.Type == html.ElementNode
}
