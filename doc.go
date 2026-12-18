// Package dom provides helpers for working with HTML node trees from
// [golang.org/x/net/html].
//
// Use [RenderNode] to render a node and its descendants to a string:
//
//	doc, err := html.Parse(strings.NewReader("<p>Hello</p>"))
//	if err != nil {
//		return err
//	}
//	s, err := dom.RenderNode(doc)
//	// s == "<html><head></head><body><p>Hello</p></body></html>"
package dom
