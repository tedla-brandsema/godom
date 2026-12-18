package dom

import "golang.org/x/net/html"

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

// ReplaceNode puts newNode in oldNode's place in the tree and detaches oldNode.
// If newNode is already attached somewhere, it is moved. It does nothing if
// either node is nil, both are the same node, oldNode has no parent, or newNode
// is an ancestor of oldNode.
func ReplaceNode(newNode, oldNode *html.Node) {
	if oldNode == nil {
		return
	}
	if MoveNode(oldNode.Parent, newNode, oldNode) {
		oldNode.Parent.RemoveChild(oldNode)
	}
}

// AppendNodes appends nodes to dst in order. Like html.Node.AppendChild, it
// panics if a node already has a parent or siblings; use MoveNode for those.
func AppendNodes(dst *html.Node, nodes ...*html.Node) {
	for _, n := range nodes {
		dst.AppendChild(n)
	}
}

// ReparentChildren reparents all of src's child nodes to dst.
// It does nothing if dst and src are the same node.
func ReparentChildren(dst, src *html.Node) {
	if dst == src {
		return
	}
	for {
		child := src.FirstChild
		if child == nil {
			break
		}
		src.RemoveChild(child)
		dst.AppendChild(child)
	}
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
