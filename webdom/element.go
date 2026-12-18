package webdom

import (
	"errors"
	"fmt"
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

// SetID sets the id attribute.
func (e *Element) SetID(id string) { dom.SetAttr(e.HTMLNode(), "id", id) }

// ClassName returns the class attribute, or an empty string if there is none.
func (e *Element) ClassName() string {
	class, _ := dom.Attr(e.HTMLNode(), "class")
	return class
}

// SetClassName sets the class attribute, and so replaces all classes.
func (e *Element) SetClassName(class string) { dom.SetAttr(e.HTMLNode(), "class", class) }

// GetAttributeNames returns the names of all attributes, in order.
func (e *Element) GetAttributeNames() []string {
	var names []string
	for _, a := range e.HTMLNode().Attr {
		if a.Namespace != "" {
			names = append(names, a.Namespace+":"+a.Key)
		} else {
			names = append(names, a.Key)
		}
	}
	return names
}

// GetAttribute returns the value of the named attribute, and whether the
// element has it.
//
// Unlike in the browser, a missing attribute is reported by the second result
// instead of by null.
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
//
// Unlike in the browser, an invalid name is an error instead of an exception,
// and names with quotes, < or control characters are invalid too.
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

// ToggleAttribute removes the named attribute if the element has it, and adds it
// with an empty value otherwise. With force, it only adds it if that is true, and
// only removes it if that is false. It reports whether the element has it now,
// and returns an error if the name is invalid.
//
// Unlike in the browser, an invalid name is an error instead of an exception,
// and names with quotes, < or control characters are invalid too.
func (e *Element) ToggleAttribute(name string, force ...bool) (bool, error) {
	has := e.HasAttribute(name)
	if !dom.SetAttr(dom.NewElement("a"), name, "") { // also if nothing has to change
		return has, fmt.Errorf("webdom: invalid attribute name %q", name)
	}
	want := !has
	if len(force) > 0 {
		want = force[0]
	}
	switch {
	case want && !has:
		return true, e.SetAttribute(name, "")
	case !want:
		e.RemoveAttribute(name)
	}
	return want, nil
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

// Dataset returns the data- attributes of the element, for reading and changing
// them.
func (e *Element) Dataset() Dataset {
	e.HTMLNode() // panics on nil
	return Dataset{e}
}

// TextContent returns the text of the element and its descendants.
//
// Unlike in the browser, text set on a template with SetTextContent is not
// returned, as it becomes part of its contents.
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
//
// Unlike in the browser, void elements such as br can't be given text, and text
// set on a template becomes part of its contents.
func (e *Element) SetTextContent(text string) error {
	if !dom.SetText(e.HTMLNode(), text) {
		return e.errNoChildren()
	}
	return nil
}

// InnerHTML returns the HTML of the children of the element.
//
// Unlike in the browser, void elements are written as <br/> instead of <br>,
// and some characters are escaped differently, such as quotes in text. A tree
// that can't be written as HTML is an error.
func (e *Element) InnerHTML() (string, error) { return dom.InnerHTML(e.HTMLNode()) }

// SetInnerHTML parses s and replaces the children of the element with the
// result. The HTML is not sanitized.
//
// Unlike in the browser, void elements such as br can't be given children, and
// the contents of noscript elements are always parsed as text.
func (e *Element) SetInnerHTML(s string) error { return dom.SetInnerHTML(e.HTMLNode(), s) }

// OuterHTML returns the HTML of the element, including its children.
//
// Unlike in the browser, void elements are written as <br/> instead of <br>,
// and some characters are escaped differently, such as quotes in text. A tree
// that can't be written as HTML is an error.
func (e *Element) OuterHTML() (string, error) { return dom.RenderNode(e.HTMLNode()) }

// SetOuterHTML parses s and replaces the element with the result. It does nothing
// if the element has no parent, and returns an error if that is the document. The
// HTML is not sanitized.
//
// Unlike in the browser, replacing the root element is an error instead of an
// exception, and the contents of noscript elements are always parsed as text.
func (e *Element) SetOuterHTML(s string) error {
	n := e.HTMLNode()
	switch {
	case n.Parent == nil:
		return nil
	case n.Parent.Type == html.DocumentNode:
		return errors.New("webdom: the root element can't be replaced with HTML")
	}
	nodes, err := parseFragment(n.Parent, s)
	if err != nil {
		return err
	}
	return replaceWith(n, nodes)
}

// QuerySelector returns the first descendant that matches the selector, or nil
// if there is none. It returns an error if the selector is invalid.
//
// Unlike in the browser, only the selectors that package css supports are
// valid, and an invalid one is an error instead of an exception. Being in a
// template makes no difference: elements around the template count too.
func (e *Element) QuerySelector(selector string) (*Element, error) {
	return querySelector(e.HTMLNode(), selector)
}

// QuerySelectorAll returns all descendants that match the selector, in document
// order. It returns an error if the selector is invalid.
//
// Unlike in the browser, only the selectors that package css supports are
// valid, and an invalid one is an error instead of an exception. Being in a
// template makes no difference: elements around the template count too.
func (e *Element) QuerySelectorAll(selector string) ([]*Element, error) {
	return querySelectorAll(e.HTMLNode(), selector)
}

// Matches reports whether the element matches the selector. It returns an error
// if the selector is invalid.
//
// Unlike in the browser, only the selectors that package css supports are
// valid, and an invalid one is an error instead of an exception. Being in a
// template makes no difference: elements around the template count too.
func (e *Element) Matches(selector string) (bool, error) {
	n := e.HTMLNode()
	match, err := css.CompileScoped(selector, n)
	if err != nil {
		return false, err
	}
	return match(n), nil
}

// Closest returns the nearest match going up the tree, starting with the element
// itself, or nil if there is none. It returns an error if the selector is
// invalid.
//
// Unlike in the browser, only the selectors that package css supports are
// valid, and an invalid one is an error instead of an exception. The search
// doesn't stop at a template, but continues with the elements around it.
func (e *Element) Closest(selector string) (*Element, error) {
	n := e.HTMLNode()
	match, err := css.CompileScoped(selector, n)
	if err != nil {
		return nil, err
	}
	return AsElement(dom.Closest(n, match)), nil
}

// ParentElement returns the parent, or nil if that is not an element.
//
// Unlike in the browser, the parent of an element directly inside a template is
// that template instead of null.
func (e *Element) ParentElement() *Element { return AsElement(e.HTMLNode().Parent) }

// Children returns the children that are elements.
//
// Unlike in the browser, the slice doesn't update itself when the tree changes,
// and the children of a template are its contents.
func (e *Element) Children() []*Element {
	var elems []*Element
	for c := e.FirstElementChild(); c != nil; c = c.NextElementSibling() {
		elems = append(elems, c)
	}
	return elems
}

// FirstElementChild returns the first child that is an element, or nil if there
// is none.
//
// Unlike in the browser, the children of a template are its contents.
func (e *Element) FirstElementChild() *Element {
	return AsElement(dom.FirstElement(e.HTMLNode()))
}

// LastElementChild returns the last child that is an element, or nil if there
// is none.
//
// Unlike in the browser, the children of a template are its contents.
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

// Contains reports whether other is the element itself or one of its
// descendants. It is false if other is nil.
func (e *Element) Contains(other Node) bool { return contains(e.HTMLNode(), htmlNode(other)) }

// IsConnected reports whether the element is in a document.
func (e *Element) IsConnected() bool { return isConnected(e.HTMLNode()) }

// IsEqualNode reports whether other is an element with the same tag, attributes
// and children. The order of attributes doesn't matter.
//
// Unlike in the browser, the contents of templates are compared too.
func (e *Element) IsEqualNode(other Node) bool { return isEqual(e.HTMLNode(), htmlNode(other)) }

// CloneNode returns a copy of the element without a parent. If deep is true, its
// descendants are copied too.
func (e *Element) CloneNode(deep bool) *Element {
	if deep {
		return AsElement(dom.CloneDeep(e.HTMLNode()))
	}
	return AsElement(dom.CloneShallow(e.HTMLNode()))
}
