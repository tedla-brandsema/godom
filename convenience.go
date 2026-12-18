package dom

// This file holds functions that are built from the base functions in
// manipulate.go and attr.go.

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// InsertBefore moves n to directly before ref, under the same parent.
//
// It reports whether n is now directly before ref. The tree is left unchanged
// if either node is nil, both are the same node, ref has no parent, or n is an
// ancestor of ref.
func InsertBefore(n, ref *html.Node) bool {
	return ref != nil && MoveNode(ref.Parent, n, ref)
}

// InsertAfter moves n to directly after ref, under the same parent.
//
// It reports whether n is now directly after ref. The tree is left unchanged if
// either node is nil, both are the same node, ref has no parent, or n is an
// ancestor of ref.
func InsertAfter(n, ref *html.Node) bool {
	if n == nil || ref == nil || n == ref {
		return false
	}
	if ref.NextSibling == n {
		return true // already in place
	}
	return MoveNode(ref.Parent, n, ref.NextSibling)
}

// PrependNodes moves nodes to the start of dst, in order.
//
// It reports whether all nodes were prepended. Nodes that can't be moved to dst,
// because they are nil, dst itself or an ancestor of dst, are skipped. If dst
// can't have children, all of them are.
func PrependNodes(dst *html.Node, nodes ...*html.Node) bool {
	if !canHaveChildren(dst) {
		return len(nodes) == 0
	}
	ok := true
	before := dst.FirstChild
	for _, n := range nodes {
		if n != nil && n == before {
			before = n.NextSibling // already in place
			continue
		}
		if !MoveNode(dst, n, before) {
			ok = false
		}
	}
	return ok
}

// AppendNodes moves nodes to the end of dst, in order.
//
// It reports whether all nodes were appended. Nodes that can't be moved to dst,
// because they are nil, dst itself or an ancestor of dst, are skipped. If dst
// can't have children, all of them are.
func AppendNodes(dst *html.Node, nodes ...*html.Node) bool {
	ok := true
	for _, n := range nodes {
		if !MoveNode(dst, n, nil) {
			ok = false
		}
	}
	return ok
}

// MoveChildren moves all of src's child nodes to the end of dst.
//
// It reports whether the children could be moved. Both nodes are left unchanged
// if either is nil, dst can't have children, or dst is src or one of its
// descendants.
func MoveChildren(dst, src *html.Node) bool {
	if src == nil || !canHaveChildren(dst) || Contains(src, dst) {
		return false
	}
	for src.FirstChild != nil {
		// The checks above hold for every child, so MoveNode isn't needed.
		c := src.FirstChild
		src.RemoveChild(c)
		dst.AppendChild(c)
	}
	return true
}

// ReplaceNode puts newNode in oldNode's place in the tree and detaches oldNode.
// If newNode is already attached somewhere, it is moved.
//
// It reports whether oldNode was replaced. The tree is left unchanged if either
// node is nil, both are the same node, oldNode has no parent, or newNode is an
// ancestor of oldNode.
func ReplaceNode(oldNode, newNode *html.Node) bool {
	if oldNode == nil || !MoveNode(oldNode.Parent, newNode, oldNode) {
		return false
	}
	RemoveNode(oldNode)
	return true
}

// WrapNode puts wrapper in n's place in the tree and makes n its last child.
//
// It reports whether n was wrapped. The tree is left unchanged if either node
// is nil, both are the same node, n has no parent, or wrapper can't have
// children or is an ancestor of n.
func WrapNode(n, wrapper *html.Node) bool {
	if n == nil || !canHaveChildren(wrapper) || !MoveNode(n.Parent, wrapper, n) {
		return false
	}
	return MoveNode(wrapper, n, nil)
}

// UnwrapNode replaces n with its child nodes. A node without children is simply
// removed. It reports whether n was unwrapped, which fails if n is nil or has
// no parent that can have children.
func UnwrapNode(n *html.Node) bool {
	if n == nil || !canHaveChildren(n.Parent) {
		return false
	}
	for n.FirstChild != nil {
		MoveNode(n.Parent, n.FirstChild, n)
	}
	RemoveNode(n)
	return true
}

// HasClass reports whether n has the given class.
func HasClass(n *html.Node, class string) bool {
	val, _ := Attr(n, "class")
	for c := range strings.FieldsFuncSeq(val, isClassSpace) {
		if c == class {
			return true
		}
	}
	return false
}

// AddClass adds the classes n doesn't have yet. Like in the class attribute
// itself, a name can hold several classes separated by spaces.
//
// It reports whether n now has the classes, which fails if n is not an element.
func AddClass(n *html.Node, names ...string) bool {
	if !isElement(n) {
		return false
	}
	old := classes(n)
	all := old
	for _, class := range splitClasses(strings.Join(names, " ")) {
		if !slices.Contains(all, class) {
			all = append(all, class)
		}
	}
	if len(all) == len(old) {
		return true // leave the attribute as it is
	}
	return SetAttr(n, "class", strings.Join(all, " "))
}

// RemoveClass removes the given classes from n. A name can hold several classes
// separated by spaces. If no classes are left, the class attribute is removed.
func RemoveClass(n *html.Node, names ...string) {
	old := classes(n)
	remove := splitClasses(strings.Join(names, " "))
	var keep []string
	for _, class := range old {
		if !slices.Contains(remove, class) {
			keep = append(keep, class)
		}
	}
	switch len(keep) {
	case len(old):
		// nothing to remove
	case 0:
		RemoveAttr(n, "class")
	default:
		SetAttr(n, "class", strings.Join(keep, " "))
	}
}

// classes returns the classes of n, in order.
func classes(n *html.Node) []string {
	val, _ := Attr(n, "class")
	return splitClasses(val)
}

// splitClasses splits s around the characters HTML counts as whitespace. That
// excludes others strings.Fields splits on, such as the non-breaking space.
func splitClasses(s string) []string {
	return strings.FieldsFunc(s, isClassSpace)
}

// isClassSpace reports whether r separates classes.
func isClassSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\f' || r == '\r'
}
