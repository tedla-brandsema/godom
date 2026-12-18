package dom

// This file holds the base functions. Those that are built from them are in
// convenience.go.

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// MoveNode detaches n from its current parent, if any, and inserts it into
// parent directly before the given child. If before is nil, n is appended.
//
// It reports whether n was moved. The tree is left unchanged if parent or n is
// nil, parent can't have children, such as a text node or a void element like
// br, parent is n or one of its descendants, or before is n itself or not a
// child of parent.
func MoveNode(parent, n, before *html.Node) bool {
	if n == nil || before == n || !canHaveChildren(parent) {
		return false
	}
	if before != nil && before.Parent != parent {
		return false
	}
	// Moving n into itself or its own subtree would create a cycle. A node that is
	// already a child of parent can't contain it, nor can one without children.
	if n == parent || n.Parent != parent && n.FirstChild != nil && Contains(n, parent) {
		return false
	}

	if n.Parent != nil {
		n.Parent.RemoveChild(n)
	}
	parent.InsertBefore(n, before)
	return true
}

// Contains reports whether n is ancestor itself or one of its descendants.
func Contains(ancestor, n *html.Node) bool {
	if ancestor == nil {
		return false
	}
	for ; n != nil; n = n.Parent {
		if n == ancestor {
			return true
		}
	}
	return false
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

// Text returns the text of n and its descendants, like textContent in the
// browser. That includes the contents of script and style elements, but not
// comments. If n is itself a text or comment node, its data is returned.
func Text(n *html.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == html.TextNode || n.Type == html.CommentNode {
		return n.Data
	}
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data)
		}
	}
	return b.String()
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
			n.AppendChild(NewText(text))
		}
		return true
	}
	return false
}

// NewElement returns a new HTML element without attributes or children. The tag
// is lowercased, but not otherwise checked, so it should not come from
// untrusted input.
func NewElement(tag string) *html.Node {
	tag = strings.ToLower(tag)
	return &html.Node{
		Type:     html.ElementNode,
		DataAtom: atom.Lookup([]byte(tag)),
		Data:     tag,
	}
}

// NewText returns a new text node. The text is escaped when rendered, except
// inside elements whose content is raw text, such as script and style.
func NewText(text string) *html.Node {
	return &html.Node{Type: html.TextNode, Data: text}
}

// CloneShallow returns a new node with the same type, data, namespace and attributes.
// The clone has no parent, no siblings and no children. The clone of nil is nil.
func CloneShallow(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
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
// The clone has no parent and no siblings. The clone of nil is nil.
func CloneDeep(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
	clone := CloneShallow(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		child := CloneDeep(c)
		clone.AppendChild(child)
	}
	return clone
}

// canHaveChildren reports whether n is a document or a non-void element.
func canHaveChildren(n *html.Node) bool {
	if n == nil {
		return false
	}
	return n.Type == html.DocumentNode || n.Type == html.ElementNode && !isVoid(n)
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
