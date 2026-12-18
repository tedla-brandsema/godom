package webdom

import (
	"fmt"
	"io"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// Document is an HTML document.
type Document html.Node

// Parse parses an HTML document.
//
// Unlike in the browser, the contents of noscript elements are always parsed as
// text, as on a page with scripting enabled. DOMParser parses them as elements.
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
//
// Unlike in the browser, a frameset element is not returned as the body.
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

// Title returns the title of the document, with whitespace collapsed, or an empty
// string if there is none.
func (d *Document) Title() string {
	title := first(d.HTMLNode(), isTitle)
	if title == nil {
		return ""
	}
	var b strings.Builder
	for c := title.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return strings.Join(strings.FieldsFunc(b.String(), isSpace), " ")
}

// SetTitle sets the title of the document. If there is no title element it adds
// one to the head, and if there is no head either it does nothing.
func (d *Document) SetTitle(title string) {
	e := first(d.HTMLNode(), isTitle)
	if e == nil {
		head := d.Head()
		if head == nil {
			return
		}
		e = d.CreateElement("title")
		dom.AppendNodes(head.HTMLNode(), e.HTMLNode())
	}
	dom.SetText(e.HTMLNode(), title)
}

func isTitle(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "title" && n.Namespace == ""
}

// HTML returns the HTML of the whole document, including its doctype. It has no
// counterpart in the browser.
func (d *Document) HTML() (string, error) { return dom.RenderNode(d.HTMLNode()) }

// Contains reports whether other is in the document. It is false if other is
// nil.
func (d *Document) Contains(other Node) bool { return contains(d.HTMLNode(), htmlNode(other)) }

// IsEqualNode reports whether other is a document with the same content.
//
// Unlike in the browser, the contents of templates are compared too.
func (d *Document) IsEqualNode(other Node) bool { return isEqual(d.HTMLNode(), htmlNode(other)) }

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
//
// Unlike in the browser, only the selectors that package css supports are
// valid, and an invalid one is an error instead of an exception.
func (d *Document) QuerySelector(selector string) (*Element, error) {
	return querySelector(d.HTMLNode(), selector)
}

// QuerySelectorAll returns all elements that match the selector, in document
// order. It returns an error if the selector is invalid.
//
// Unlike in the browser, only the selectors that package css supports are
// valid, and an invalid one is an error instead of an exception.
func (d *Document) QuerySelectorAll(selector string) ([]*Element, error) {
	return querySelectorAll(d.HTMLNode(), selector)
}

// CreateElement returns a new element that is not in the document yet. The tag
// is lowercased. It panics if the tag is not a valid name.
//
// Unlike in the browser, an invalid name is a panic instead of an exception,
// and only names that start with an ASCII letter and have no quotes, < or = are
// valid.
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
