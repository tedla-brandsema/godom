package dom

import (
	"bytes"
	"fmt"

	"golang.org/x/net/html"
)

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
