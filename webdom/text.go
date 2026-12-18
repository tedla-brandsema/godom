package webdom

import (
	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// Text is a text node.
type Text html.Node

// AsText returns n as a Text, or nil if it isn't one.
func AsText(n *html.Node) *Text {
	if n == nil || n.Type != html.TextNode {
		return nil
	}
	return (*Text)(n)
}

// HTMLNode returns t as an [html.Node].
func (t *Text) HTMLNode() *html.Node {
	if t == nil {
		panic("webdom: method called on nil Text")
	}
	return (*html.Node)(t)
}

// TextContent returns the text.
func (t *Text) TextContent() string { return t.HTMLNode().Data }

// SetTextContent replaces the text.
func (t *Text) SetTextContent(text string) { t.HTMLNode().Data = text }

// Remove detaches t from its parent, if it has one.
func (t *Text) Remove() { dom.RemoveNode(t.HTMLNode()) }

// CloneNode returns a copy of t without a parent.
func (t *Text) CloneNode() *Text { return AsText(dom.CloneShallow(t.HTMLNode())) }

// IsConnected reports whether t is in a document.
func (t *Text) IsConnected() bool { return isConnected(t.HTMLNode()) }

// IsEqualNode reports whether other is a text node with the same text.
func (t *Text) IsEqualNode(other Node) bool { return isEqual(t.HTMLNode(), htmlNode(other)) }

// ParentElement returns the parent, or nil if that is not an element.
//
// Unlike in the browser, the parent of text directly inside a template is that
// template instead of null.
func (t *Text) ParentElement() *Element { return AsElement(t.HTMLNode().Parent) }

// NextElementSibling returns the nearest element after t, or nil if there is
// none.
func (t *Text) NextElementSibling() *Element {
	return AsElement(dom.NextElement(t.HTMLNode()))
}

// PreviousElementSibling returns the nearest element before t, or nil if there
// is none.
func (t *Text) PreviousElementSibling() *Element {
	return AsElement(dom.PrevElement(t.HTMLNode()))
}

// Before is like [Element.Before].
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, see [Element.Before].
func (t *Text) Before(nodes ...Node) error { return before(t.HTMLNode(), htmlNodes(nodes)) }

// After is like [Element.After].
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, see [Element.After].
func (t *Text) After(nodes ...Node) error { return after(t.HTMLNode(), htmlNodes(nodes)) }

// ReplaceWith is like [Element.ReplaceWith].
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, see [Element.ReplaceWith].
func (t *Text) ReplaceWith(nodes ...Node) error {
	return replaceWith(t.HTMLNode(), htmlNodes(nodes))
}
