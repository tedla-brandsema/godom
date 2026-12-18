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
// HTMLNode method to pass them to package dom, and [AsDocument] and [AsElement]
// to go the other way.
//
// # Differences from the browser
//
//   - Methods return an error where the browser throws an exception. The tree is
//     then left unchanged.
//   - Methods that find nothing return nil. Calling a method on nil panics.
//   - Slices of elements don't update themselves when the tree changes.
//   - Void elements such as br can't be given children.
//   - There is no content property for template elements. Their contents are
//     their children instead, but searches and TextContent do skip them.
//   - HTML is written slightly differently, such as <br/> for <br>.
//   - Selectors are limited to what package css supports.
//
// Like package dom, this package does not sanitize.
package webdom

import (
	"fmt"
	"io"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"golang.org/x/net/html"
)

// Node is a [Document], [Element] or [Text].
type Node interface {
	// HTMLNode returns the node for use with other packages.
	HTMLNode() *html.Node
}

// Text is a text node.
type Text html.Node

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

// Document is an HTML document.
type Document html.Node

// Parse parses an HTML document.
func Parse(r io.Reader) (*Document, error) {
	n, err := html.Parse(r)
	if err != nil {
		return nil, fmt.Errorf("webdom: unable to parse document: %w", err)
	}
	return (*Document)(n), nil
}

// AsDocument returns n as a Document, or nil if it isn't one.
func AsDocument(n *html.Node) *Document {
	if n == nil || n.Type != html.DocumentNode {
		return nil
	}
	return (*Document)(n)
}

// HTMLNode returns d as an [html.Node].
func (d *Document) HTMLNode() *html.Node {
	if d == nil {
		panic("webdom: method called on nil Document")
	}
	return (*html.Node)(d)
}

// DocumentElement returns the html element, or nil if there is none.
func (d *Document) DocumentElement() *Element {
	return AsElement(dom.FirstElement(d.HTMLNode()))
}

// Head returns the head element, or nil if there is none.
func (d *Document) Head() *Element { return d.section("head") }

// Body returns the body element, or nil if there is none.
func (d *Document) Body() *Element { return d.section("body") }

func (d *Document) section(tag string) *Element {
	root := dom.FirstElement(d.HTMLNode())
	for c := dom.FirstElement(root); c != nil; c = dom.NextElement(c) {
		if c.Data == tag {
			return AsElement(c)
		}
	}
	return nil
}

// GetElementByID returns the first element with the given id, or nil if there
// is none.
func (d *Document) GetElementByID(id string) *Element {
	root := d.HTMLNode()
	if id == "" {
		return nil
	}
	return first(root, dom.ByID(id))
}

// QuerySelector returns the first element that matches the selector, or nil if
// there is none. It returns an error if the selector is invalid.
func (d *Document) QuerySelector(selector string) (*Element, error) {
	return querySelector(d.HTMLNode(), selector)
}

// QuerySelectorAll returns all elements that match the selector, in document
// order. It returns an error if the selector is invalid.
func (d *Document) QuerySelectorAll(selector string) ([]*Element, error) {
	return querySelectorAll(d.HTMLNode(), selector)
}

// CreateElement returns a new element that is not in the document yet. The tag
// is lowercased. It panics if the tag is not a valid name.
func (d *Document) CreateElement(tag string) *Element {
	d.HTMLNode() // panics on nil
	if !isValidTag(tag) {
		panic(fmt.Sprintf("webdom: invalid tag name %q", tag))
	}
	return AsElement(dom.NewElement(tag))
}

// CreateTextNode returns a new text node that is not in the document yet.
func (d *Document) CreateTextNode(text string) *Text {
	d.HTMLNode() // panics on nil
	return (*Text)(dom.NewText(text))
}

func isValidTag(tag string) bool {
	if tag == "" {
		return false
	}
	if c := tag[0] | 0x20; c < 'a' || c > 'z' { // 0x20 lowercases letters
		return false
	}
	return !strings.ContainsAny(tag, "\x00\t\n\f\r /<>\"'=")
}

func querySelector(root *html.Node, selector string) (*Element, error) {
	match, err := css.Compile(selector)
	if err != nil {
		return nil, err
	}
	return first(root, match), nil
}

func querySelectorAll(root *html.Node, selector string) ([]*Element, error) {
	match, err := css.Compile(selector)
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
