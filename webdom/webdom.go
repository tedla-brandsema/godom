// Package webdom offers the DOM as JavaScript knows it, with types and methods
// named after those in the browser:
//
//	doc, err := webdom.Parse(r)
//	if err != nil {
//		return err
//	}
//	el, err := doc.QuerySelector("nav a")
//	if err != nil {
//		return err // invalid selector
//	}
//	if el != nil {
//		el.ClassList().Add("active")
//		el.After(doc.CreateTextNode("!"))
//	}
//
// It is meant for those who know the DOM from JavaScript. Package dom, which it
// builds on, offers more and fits in better with other Go code.
//
// # Nodes
//
// [Document], [Element] and [Text] are [html.Node] under another name, so the
// same node is always the same pointer, and can be compared with ==. Use their
// HTMLNode method to pass them to package dom, and [AsDocument], [AsElement] and
// [AsText] to go the other way.
//
// Being an html.Node also means that they have its fields. Some of those have
// the name of a property in the browser, such as FirstChild and NextSibling, and
// hold an html.Node.
//
// # Differences from the browser
//
// The methods that differ from their counterpart say so in their documentation.
// In general:
//
//   - Methods return an error where the browser throws an exception, and then
//     leave the tree unchanged. Only CreateElement panics, so that its result can
//     be used directly.
//   - Methods that find nothing return nil. Calling a method on nil panics.
//   - Methods that insert or remove a node don't return it.
//   - Slices of elements don't update themselves when the tree changes.
//
// Elements:
//
//   - Void elements such as br can't be given children.
//   - Names of elements and attributes that would result in broken HTML, such as
//     those with quotes, are invalid.
//   - There is no content property for template elements. Their contents are
//     their children instead. Searches, TextContent, Contains and IsConnected
//     do treat them as separate from the document, but Closest, Matches,
//     ParentElement, IsEqualNode and the selectors :empty and :has() don't.
//
// HTML and selectors:
//
//   - HTML is written slightly differently, such as <br/> for <br>.
//   - The contents of noscript elements are parsed as text, as on a page with
//     scripting enabled.
//   - Selectors are limited to what package css supports, and have to be
//     complete: browsers add a missing closing bracket at the end. See that
//     package for how :is(), :where() and :checked differ.
//
// Like package dom, this package does not sanitize.
package webdom

import (
	"slices"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"golang.org/x/net/html"
)

// Node is a [Document], [Element] or [Text].
type Node interface {
	// HTMLNode returns the node for use with other packages.
	HTMLNode() *html.Node
}

func querySelector(root *html.Node, selector string) (*Element, error) {
	match, err := css.CompileScoped(selector, root)
	if err != nil {
		return nil, err
	}
	return first(root, match), nil
}

func querySelectorAll(root *html.Node, selector string) ([]*Element, error) {
	match, err := css.CompileScoped(selector, root)
	if err != nil {
		return nil, err
	}
	var elems []*Element
	search(root, match, func(e *Element) bool {
		elems = append(elems, e)
		return true
	})
	return elems, nil
}

func first(root *html.Node, match dom.Matcher) *Element {
	var found *Element
	search(root, match, func(e *Element) bool {
		found = e
		return false
	})
	return found
}

// search calls yield for the descendants of n that match, until it returns
// false. Unlike those of package dom, it skips the contents of templates, which
// in the browser are not part of the document.
func search(n *html.Node, match dom.Matcher, yield func(*Element) bool) bool {
	if isTemplate(n) {
		return true
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if match(c) && !yield(AsElement(c)) {
			return false
		}
		if !search(c, match, yield) {
			return false
		}
	}
	return true
}

func isTemplate(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "template" && n.Namespace == ""
}

// htmlNode returns n as an [html.Node], or nil if n is nil, where the browser
// accepts null.
func htmlNode(n Node) *html.Node {
	switch n := n.(type) {
	case nil:
		return nil
	case *Element:
		return (*html.Node)(n)
	case *Text:
		return (*html.Node)(n)
	case *Document:
		return (*html.Node)(n)
	}
	return n.HTMLNode()
}

// root returns the topmost ancestor of n, which can be n itself, and calls visit
// for every node on the way. The contents of a template have no ancestors
// outside it.
func root(n *html.Node, visit func(*html.Node)) *html.Node {
	for {
		visit(n)
		if n.Parent == nil || isTemplate(n.Parent) {
			return n
		}
		n = n.Parent
	}
}

func contains(ancestor, n *html.Node) bool {
	found := false
	if n != nil {
		root(n, func(p *html.Node) { found = found || p == ancestor })
	}
	return found
}

func isConnected(n *html.Node) bool {
	return root(n, func(*html.Node) {}).Type == html.DocumentNode
}

// isEqual reports whether a and b have the same content. The order of attributes
// doesn't matter.
func isEqual(a, b *html.Node) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Type != b.Type || a.Data != b.Data || a.Namespace != b.Namespace || len(a.Attr) != len(b.Attr) {
		return false
	}
	for _, attr := range a.Attr {
		if !slices.Contains(b.Attr, attr) {
			return false
		}
	}
	ca, cb := a.FirstChild, b.FirstChild
	for ca != nil && cb != nil && isEqual(ca, cb) {
		ca, cb = ca.NextSibling, cb.NextSibling
	}
	return ca == nil && cb == nil
}
