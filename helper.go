package dom

import (
	"bytes"
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

func getChildNodes(n *html.Node, skipEmpty bool) []*html.Node {
	nodes := make([]*html.Node, 0)
	if n == nil {
		return nodes
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		// skip empty data nodes
		if skipEmpty {
			data := strings.TrimSpace(c.Data)
			if len(data) <= 0 {
				continue
			}

			nodes = append(nodes, c)
		}
	}

	return nodes
}

func replaceNode(context, new, old *html.Node) {
	context.InsertBefore(new, old)
	if old.Parent != nil {
		old.Parent.RemoveChild(old)
	}
}

func appendNodes(dst *html.Node, nodes ...*html.Node) {
	for _, n := range nodes {
		dst.AppendChild(n)
	}
}

func RenderNode(n *html.Node) (string, error) {
	if n == nil {
		return "", nil
	}

	var buff bytes.Buffer
	err := html.Render(&buff, n)
	if err != nil {
		return "", fmt.Errorf("unable to render node: %w", err)
	}

	return buff.String(), nil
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

func setAttrValForNode(key, val string, node *html.Node) {
	if node == nil {
		return
	}
	for i, attr := range node.Attr {
		if attr.Key == key {
			node.Attr[i].Val = val
			return
		}
	}
}

func getAttrValFromNode(key string, node *html.Node) string {
	if node == nil {
		return ""
	}
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

// ReparentChildren reparents all of src's child nodes to dst.
func ReparentChildren(dst, src *html.Node) {
	for {
		child := src.FirstChild
		if child == nil {
			break
		}
		src.RemoveChild(child)
		dst.AppendChild(child)
	}
}

// Clone returns a new node with the same type, data and attributes.
// The clone has no parent, no siblings and no children.
func Clone(n *html.Node) *html.Node {
	m := &html.Node{
		Type:     n.Type,
		DataAtom: n.DataAtom,
		Data:     n.Data,
		Attr:     make([]html.Attribute, len(n.Attr)),
	}
	copy(m.Attr, n.Attr)
	return m
}

// Copy returns a new node with the same type, data and attributes and children
// The copy has no parent and no siblings.
func Copy(n *html.Node) *html.Node {
	clone := Clone(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		cp := Copy(c)
		clone.AppendChild(cp)
	}
	return clone
}
