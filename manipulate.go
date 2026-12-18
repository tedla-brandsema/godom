package dom

import (
	"strings"

	"golang.org/x/net/html"
)

// MoveNode detaches n from its current parent, if any, and inserts it into
// parent directly before the given child. If before is nil, n is appended.
//
// It reports whether n was moved. The tree is left unchanged if parent or n is
// nil, before is n itself or not a child of parent, or parent is n or one of
// its descendants.
func MoveNode(parent, n, before *html.Node) bool {
	if parent == nil || n == nil || before == n {
		return false
	}
	if before != nil && before.Parent != parent {
		return false
	}
	// n can't be moved into itself or its own subtree
	for p := parent; p != nil; p = p.Parent {
		if p == n {
			return false
		}
	}

	if n.Parent != nil {
		n.Parent.RemoveChild(n)
	}
	parent.InsertBefore(n, before)
	return true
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

// AppendNodes moves nodes to the end of dst, in order.
//
// It reports whether all nodes were appended. Nodes that can't be moved to dst,
// because they are nil, dst itself or an ancestor of dst, are skipped.
func AppendNodes(dst *html.Node, nodes ...*html.Node) bool {
	ok := true
	for _, n := range nodes {
		if !MoveNode(dst, n, nil) {
			ok = false
		}
	}
	return ok
}

// ReparentChildren moves all of src's child nodes to the end of dst.
//
// It reports whether the children could be moved. Both nodes are left unchanged
// if either is nil, or dst is src or one of its descendants.
func ReparentChildren(dst, src *html.Node) bool {
	if dst == nil || src == nil {
		return false
	}
	for p := dst; p != nil; p = p.Parent {
		if p == src {
			return false
		}
	}
	for src.FirstChild != nil {
		// Can't fail: dst is outside src, so no child of src contains it.
		MoveNode(dst, src.FirstChild, nil)
	}
	return true
}

// RemoveNode detaches n, along with its descendants, from its parent.
// It does nothing if n is nil or has no parent.
func RemoveNode(n *html.Node) {
	if n == nil || n.Parent == nil {
		return
	}
	n.Parent.RemoveChild(n)
}

// RemoveChildren detaches all of n's child nodes.
func RemoveChildren(n *html.Node) {
	if n == nil {
		return
	}
	for n.FirstChild != nil {
		n.RemoveChild(n.FirstChild)
	}
}

// ReplaceNode puts newNode in oldNode's place in the tree and detaches oldNode.
// If newNode is already attached somewhere, it is moved.
//
// It reports whether oldNode was replaced. The tree is left unchanged if either
// node is nil, both are the same node, oldNode has no parent, or newNode is an
// ancestor of oldNode.
func ReplaceNode(newNode, oldNode *html.Node) bool {
	if oldNode == nil || !MoveNode(oldNode.Parent, newNode, oldNode) {
		return false
	}
	RemoveNode(oldNode)
	return true
}

// WrapNode puts wrapper in n's place in the tree and makes n its last child.
//
// It reports whether n was wrapped. The tree is left unchanged if either node
// is nil, both are the same node, n has no parent, or wrapper is an ancestor
// of n.
func WrapNode(n, wrapper *html.Node) bool {
	if n == nil || !MoveNode(n.Parent, wrapper, n) {
		return false
	}
	return MoveNode(wrapper, n, nil)
}

// UnwrapNode replaces n with its child nodes. A node without children is simply
// removed. It reports whether n was unwrapped, which fails if n is nil or has
// no parent.
func UnwrapNode(n *html.Node) bool {
	if n == nil || n.Parent == nil {
		return false
	}
	for n.FirstChild != nil {
		MoveNode(n.Parent, n.FirstChild, n)
	}
	RemoveNode(n)
	return true
}

// SetText replaces n's child nodes with a single text node, or with nothing if
// text is empty. If n is itself a text or comment node, its data is set instead.
//
// Text is escaped when rendered, except inside elements whose content is raw
// text, such as script and style. Don't use untrusted text there.
//
// It reports whether the text was set. The node is left unchanged if it can't
// hold text, such as a void element like br.
func SetText(n *html.Node, text string) bool {
	if n == nil || isVoid(n) {
		return false
	}
	switch n.Type {
	case html.TextNode, html.CommentNode:
		n.Data = text
		return true
	case html.ElementNode:
		RemoveChildren(n)
		if text != "" {
			n.AppendChild(&html.Node{Type: html.TextNode, Data: text})
		}
		return true
	}
	return false
}

// isVoid reports whether n is an element that can't have children.
func isVoid(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch strings.ToLower(n.Data) {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "keygen",
		"link", "meta", "param", "source", "track", "wbr":
		return true
	}
	return false
}

// CloneShallow returns a new node with the same type, data, namespace and attributes.
// The clone has no parent, no siblings and no children.
func CloneShallow(n *html.Node) *html.Node {
	m := &html.Node{
		Type:      n.Type,
		DataAtom:  n.DataAtom,
		Data:      n.Data,
		Namespace: n.Namespace,
		Attr:      make([]html.Attribute, len(n.Attr)),
	}
	copy(m.Attr, n.Attr)
	return m
}

// CloneDeep returns a new node with the same type, data, namespace, attributes and children.
// The clone has no parent and no siblings.
func CloneDeep(n *html.Node) *html.Node {
	clone := CloneShallow(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		child := CloneDeep(c)
		clone.AppendChild(child)
	}
	return clone
}
