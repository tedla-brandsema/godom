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
