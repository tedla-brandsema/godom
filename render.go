package dom

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// RenderNode renders n and its descendants to a string. It returns an empty
// string if n is nil, and an error if the tree can't be rendered, such as when a
// void element like br has children.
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
	if context.DataAtom == atom.Head && context.Namespace == "" {
		// The parser drops whatever doesn't belong in a head. Browsers keep it, as
		// the HTML standard has them parse this like the content of a body.
		context.DataAtom, context.Data = atom.Body, "body"
	}
	nodes, err := html.ParseFragment(strings.NewReader(s), context)
	if err != nil {
		return fmt.Errorf("unable to set inner HTML: %w", err)
	}
	RemoveChildren(n)
	for _, c := range nodes {
		n.AppendChild(c)
	}
	return nil
}
