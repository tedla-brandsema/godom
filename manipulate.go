package dom

import (
	"errors"
	"fmt"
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
	if Contains(n, parent) {
		return false // would create a cycle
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

// ReparentChildren moves all of src's child nodes to the end of dst.
//
// It reports whether the children could be moved. Both nodes are left unchanged
// if either is nil, dst can't have children, or dst is src or one of its
// descendants.
func ReparentChildren(dst, src *html.Node) bool {
	if src == nil || !canHaveChildren(dst) || Contains(src, dst) {
		return false
	}
	for src.FirstChild != nil {
		// Can't fail, given the checks above.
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

// GetText returns the text of n and its descendants, like textContent in the
// browser. That includes the contents of script and style elements, but not
// comments. If n is itself a text or comment node, its data is returned.
func GetText(n *html.Node) string {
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

// InnerHTML renders n's child nodes, without n itself. It returns an empty
// string if n is nil or can't have children.
func InnerHTML(n *html.Node) (string, error) {
	if !canHaveChildren(n) {
		return "", nil
	}
	outer, err := RenderNode(n)
	if err != nil || n.Type == html.DocumentNode {
		return outer, err
	}

	// Children can't be rendered one by one, as whether their text is escaped
	// depends on n. Render n as a whole and cut off its own tags instead.
	empty, err := RenderNode(CloneShallow(n))
	if err != nil {
		return "", err
	}
	end := "</" + n.Data + ">"
	inner := strings.TrimPrefix(outer, strings.TrimSuffix(empty, end))
	inner = strings.TrimSuffix(inner, end)

	// The renderer doubles a leading newline in these elements, because parsers
	// drop the first one after the start tag. That isn't part of the content.
	switch n.Data {
	case "pre", "listing", "textarea":
		if c := n.FirstChild; c != nil && c.Type == html.TextNode && strings.HasPrefix(c.Data, "\n") {
			inner = inner[1:]
		}
	}
	return inner, nil
}

// SetInnerHTML parses s and replaces n's child nodes with the result. As in the
// browser, n affects how s is parsed: a tr is dropped in a div, for example.
// The HTML is not sanitized, so don't use it with untrusted input.
//
// If it returns an error, n is left unchanged.
func SetInnerHTML(n *html.Node, s string) error {
	if !canHaveChildren(n) || n.Type != html.ElementNode {
		return errors.New("unable to set inner HTML: node is not an element that can have children")
	}
	// The parser rejects nodes without a matching DataAtom, which is easily
	// forgotten when creating them by hand, so don't pass n itself.
	context := &html.Node{
		Parent:    n.Parent,
		Type:      html.ElementNode,
		DataAtom:  atom.Lookup([]byte(n.Data)),
		Data:      n.Data,
		Namespace: n.Namespace,
		Attr:      n.Attr,
	}
	nodes, err := html.ParseFragment(strings.NewReader(s), context)
	if err != nil {
		return fmt.Errorf("unable to set inner HTML: %w", err)
	}
	RemoveChildren(n)
	AppendNodes(n, nodes...)
	return nil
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
