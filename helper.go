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
		}

		nodes = append(nodes, c)
	}

	return nodes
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
