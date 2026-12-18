package webdom

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"golang.org/x/net/html"
)

// Element is an element, such as a paragraph or a link.
type Element html.Node

// AsElement returns n as an Element, or nil if it isn't one.
func AsElement(n *html.Node) *Element {
	if n == nil || n.Type != html.ElementNode {
		return nil
	}
	return (*Element)(n)
}

// HTMLNode returns e as an [html.Node].
func (e *Element) HTMLNode() *html.Node {
	if e == nil {
		panic("webdom: method called on nil Element")
	}
	return (*html.Node)(e)
}

// TagName returns the name of the tag, in uppercase for HTML elements.
func (e *Element) TagName() string {
	n := e.HTMLNode()
	if n.Namespace != "" {
		return n.Data
	}
	return strings.ToUpper(n.Data)
}

// ID returns the id attribute, or an empty string if there is none.
func (e *Element) ID() string {
	id, _ := dom.Attr(e.HTMLNode(), "id")
	return id
}

// GetAttribute returns the value of the named attribute, and whether the
// element has it.
func (e *Element) GetAttribute(name string) (string, bool) {
	return dom.Attr(e.HTMLNode(), e.attrName(name))
}

// HasAttribute reports whether the element has the named attribute.
func (e *Element) HasAttribute(name string) bool {
	_, ok := e.GetAttribute(name)
	return ok
}

// SetAttribute sets the named attribute. It returns an error if the name is
// invalid.
func (e *Element) SetAttribute(name, value string) error {
	if !dom.SetAttr(e.HTMLNode(), e.attrName(name), value) {
		return fmt.Errorf("webdom: invalid attribute name %q", name)
	}
	return nil
}

// RemoveAttribute removes the named attribute, if present.
func (e *Element) RemoveAttribute(name string) {
	dom.RemoveAttr(e.HTMLNode(), e.attrName(name))
}

// attrName lowercases name for HTML elements, as the browser does.
func (e *Element) attrName(name string) string {
	if e.HTMLNode().Namespace != "" {
		return name
	}
	return strings.ToLower(name)
}

// ClassList returns the classes of the element, for reading and changing them.
func (e *Element) ClassList() ClassList {
	e.HTMLNode() // panics on nil
	return ClassList{e}
}

// TextContent returns the text of the element and its descendants.
func (e *Element) TextContent() string {
	var b strings.Builder
	dom.Walk(e.HTMLNode(), func(n *html.Node) bool {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		return !isTemplate(n)
	})
	return b.String()
}

// SetTextContent replaces the children of the element with text. It returns an
// error if the element can't have children.
func (e *Element) SetTextContent(text string) error {
	if !dom.SetText(e.HTMLNode(), text) {
		return e.errNoChildren()
	}
	return nil
}

// InnerHTML returns the HTML of the children of the element.
func (e *Element) InnerHTML() (string, error) { return dom.InnerHTML(e.HTMLNode()) }

// SetInnerHTML parses s and replaces the children of the element with the
// result. The HTML is not sanitized.
func (e *Element) SetInnerHTML(s string) error { return dom.SetInnerHTML(e.HTMLNode(), s) }

// OuterHTML returns the HTML of the element, including its children.
func (e *Element) OuterHTML() (string, error) { return dom.RenderNode(e.HTMLNode()) }

// QuerySelector returns the first descendant that matches the selector, or nil
// if there is none. It returns an error if the selector is invalid.
func (e *Element) QuerySelector(selector string) (*Element, error) {
	return querySelector(e.HTMLNode(), selector)
}

// QuerySelectorAll returns all descendants that match the selector, in document
// order. It returns an error if the selector is invalid.
func (e *Element) QuerySelectorAll(selector string) ([]*Element, error) {
	return querySelectorAll(e.HTMLNode(), selector)
}

// Matches reports whether the element matches the selector. It returns an error
// if the selector is invalid.
func (e *Element) Matches(selector string) (bool, error) {
	n := e.HTMLNode()
	match, err := css.Compile(selector)
	if err != nil {
		return false, err
	}
	return match(n), nil
}

// Closest returns the nearest match going up the tree, starting with the element
// itself, or nil if there is none. It returns an error if the selector is
// invalid.
func (e *Element) Closest(selector string) (*Element, error) {
	n := e.HTMLNode()
	match, err := css.Compile(selector)
	if err != nil {
		return nil, err
	}
	return AsElement(dom.Closest(n, match)), nil
}

// ParentElement returns the parent, or nil if that is not an element.
func (e *Element) ParentElement() *Element { return AsElement(e.HTMLNode().Parent) }

// Children returns the children that are elements.
func (e *Element) Children() []*Element {
	var elems []*Element
	for c := e.FirstElementChild(); c != nil; c = c.NextElementSibling() {
		elems = append(elems, c)
	}
	return elems
}

// FirstElementChild returns the first child that is an element, or nil if there
// is none.
func (e *Element) FirstElementChild() *Element {
	return AsElement(dom.FirstElement(e.HTMLNode()))
}

// LastElementChild returns the last child that is an element, or nil if there
// is none.
func (e *Element) LastElementChild() *Element {
	return AsElement(dom.LastElement(e.HTMLNode()))
}

// NextElementSibling returns the nearest element after this one, or nil if there
// is none.
func (e *Element) NextElementSibling() *Element {
	return AsElement(dom.NextElement(e.HTMLNode()))
}

// PreviousElementSibling returns the nearest element before this one, or nil if
// there is none.
func (e *Element) PreviousElementSibling() *Element {
	return AsElement(dom.PrevElement(e.HTMLNode()))
}

// Append moves nodes to the end of the element. It returns an error if one of
// them can't be moved there, for example because it contains the element.
func (e *Element) Append(nodes ...Node) error {
	return insert(e.HTMLNode(), htmlNodes(nodes), nil, nil)
}

// Prepend moves nodes to the start of the element. It returns an error if one
// of them can't be moved there, for example because it contains the element.
func (e *Element) Prepend(nodes ...Node) error {
	n, list := e.HTMLNode(), htmlNodes(nodes)
	return insert(n, list, skip(n.FirstChild, list), nil)
}

// Before moves nodes to directly before the element. It does nothing if the
// element has no parent, and returns an error if one of the nodes can't be moved
// there.
func (e *Element) Before(nodes ...Node) error {
	n, list := e.HTMLNode(), htmlNodes(nodes)
	if n.Parent == nil {
		return nil
	}
	return insert(n.Parent, list, skip(n, list), nil)
}

// After moves nodes to directly after the element. It does nothing if the
// element has no parent, and returns an error if one of the nodes can't be moved
// there.
func (e *Element) After(nodes ...Node) error {
	n, list := e.HTMLNode(), htmlNodes(nodes)
	if n.Parent == nil {
		return nil
	}
	return insert(n.Parent, list, skip(n.NextSibling, list), nil)
}

// ReplaceWith puts nodes in the place of the element. It does nothing if the
// element has no parent, and returns an error if one of the nodes can't be moved
// there.
func (e *Element) ReplaceWith(nodes ...Node) error {
	n, list := e.HTMLNode(), htmlNodes(nodes)
	if n.Parent == nil {
		return nil
	}
	old := n
	if slices.Contains(list, n) {
		old = nil // it replaces itself, so it has to stay
	}
	return insert(n.Parent, list, skip(n.NextSibling, list), old)
}

// Remove detaches the element from its parent, if it has one.
func (e *Element) Remove() { dom.RemoveNode(e.HTMLNode()) }

func (e *Element) errNoChildren() error {
	return fmt.Errorf("webdom: element <%s> can't have children", e.Data)
}

func htmlNodes(nodes []Node) []*html.Node {
	list := make([]*html.Node, len(nodes))
	for i, n := range nodes {
		list[i] = n.HTMLNode()
	}
	return list
}

// skip returns the first node among n and the siblings after it that is not in
// list. Nodes in list are about to move, so nothing can be inserted before them.
func skip(n *html.Node, list []*html.Node) *html.Node {
	for n != nil && slices.Contains(list, n) {
		n = n.NextSibling
	}
	return n
}

// insert moves nodes into parent, before the given child or to the end if that
// is nil, and then removes old, if any. If it returns an error, nothing changed.
func insert(parent *html.Node, nodes []*html.Node, before, old *html.Node) error {
	for _, n := range nodes {
		if n.Type == html.DocumentNode {
			return errors.New("webdom: a document can't be inserted")
		}
		if dom.Contains(n, parent) {
			return errors.New("webdom: a node can't be inserted into itself or its descendants")
		}
	}
	if parent.Type == html.DocumentNode {
		if err := checkDocument(parent, nodes, old); err != nil {
			return err
		}
	}
	for _, n := range nodes {
		// Given the checks above, this can only fail because of parent, and so
		// only for the first node.
		if !dom.MoveNode(parent, n, before) {
			return (*Element)(parent).errNoChildren()
		}
	}
	dom.RemoveNode(old)
	return nil
}

// checkDocument returns an error if inserting nodes and removing old would give
// the document text or a second element as a child.
func checkDocument(doc *html.Node, nodes []*html.Node, old *html.Node) error {
	elems := make(map[*html.Node]bool)
	for _, c := range dom.ChildElements(doc) {
		elems[c] = c != old
	}
	for _, n := range nodes {
		switch n.Type {
		case html.TextNode:
			return errors.New("webdom: text can't be inserted directly into a document")
		case html.ElementNode:
			elems[n] = true
		}
	}
	count := 0
	for _, present := range elems {
		if present {
			count++
		}
	}
	if count > 1 {
		return errors.New("webdom: a document can have only one root element")
	}
	return nil
}
