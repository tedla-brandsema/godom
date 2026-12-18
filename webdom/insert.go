package webdom

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// Append moves nodes to the end of the element. It returns an error if one of
// them can't be moved there, for example because it contains the element.
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, and nothing has changed then. Text has to be passed as a [Text]
// instead of a string. Void elements such as br can't be given children, and
// nodes added to a template become part of its contents.
func (e *Element) Append(nodes ...Node) error {
	return insert(e.HTMLNode(), htmlNodes(nodes), nil, nil)
}

// Prepend moves nodes to the start of the element. It returns an error if one
// of them can't be moved there, for example because it contains the element.
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, and nothing has changed then. Text has to be passed as a [Text]
// instead of a string. Void elements such as br can't be given children, and
// nodes added to a template become part of its contents.
func (e *Element) Prepend(nodes ...Node) error {
	n, list := e.HTMLNode(), htmlNodes(nodes)
	return insert(n, list, skip(n.FirstChild, list), nil)
}

// Before moves nodes to directly before the element. It does nothing if the
// element has no parent, and returns an error if one of the nodes can't be moved
// there.
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, and nothing has changed then. Text has to be passed as a [Text]
// instead of a string. Placing the root element next to itself does nothing
// instead of failing.
func (e *Element) Before(nodes ...Node) error {
	return before(e.HTMLNode(), htmlNodes(nodes))
}

// After moves nodes to directly after the element. It does nothing if the
// element has no parent, and returns an error if one of the nodes can't be moved
// there.
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, and nothing has changed then. Text has to be passed as a [Text]
// instead of a string. Placing the root element next to itself does nothing
// instead of failing.
func (e *Element) After(nodes ...Node) error {
	return after(e.HTMLNode(), htmlNodes(nodes))
}

// ReplaceWith puts nodes in the place of the element. It does nothing if the
// element has no parent, and returns an error if one of the nodes can't be moved
// there.
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, and nothing has changed then. Text has to be passed as a [Text]
// instead of a string.
func (e *Element) ReplaceWith(nodes ...Node) error {
	return replaceWith(e.HTMLNode(), htmlNodes(nodes))
}

// Remove detaches the element from its parent, if it has one.
func (e *Element) Remove() { dom.RemoveNode(e.HTMLNode()) }

// AppendChild moves child to the end of the element. It returns an error if it
// can't be moved there, for example because it contains the element.
//
// Unlike in the browser, it returns an error instead of throwing an exception,
// and doesn't return the child. That goes for void elements such as br too, and
// a node added to a template becomes part of its contents.
func (e *Element) AppendChild(child Node) error { return e.Append(child) }

// InsertBefore moves child to directly before ref, or to the end of the element
// if ref is nil. It returns an error if ref is not a child of the element, or if
// child can't be moved there.
//
// Unlike in the browser, it returns an error instead of throwing an exception,
// and doesn't return the child. That goes for void elements such as br too, and
// a node added to a template becomes part of its contents.
func (e *Element) InsertBefore(child, ref Node) error {
	n, list, r := e.HTMLNode(), htmlNodes([]Node{child}), htmlNode(ref)
	if r != nil && r.Parent != n {
		return errNotChild
	}
	return insert(n, list, skip(r, list), nil)
}

// RemoveChild detaches child from the element. It returns an error if it is not a
// child of the element.
//
// Unlike in the browser, it returns an error instead of throwing an exception,
// and doesn't return the child.
func (e *Element) RemoveChild(child Node) error {
	n, c := e.HTMLNode(), child.HTMLNode()
	if c.Parent != n {
		return errNotChild
	}
	dom.RemoveNode(c)
	return nil
}

// ReplaceChild puts child in the place of old. The order of the arguments is that
// of the browser: the new node comes first. It returns an error if old is not a
// child of the element, or if child can't be moved there.
//
// Unlike in the browser, it returns an error instead of throwing an exception,
// and doesn't return the old child.
func (e *Element) ReplaceChild(child, old Node) error {
	n, list, o := e.HTMLNode(), htmlNodes([]Node{child}), old.HTMLNode()
	if o.Parent != n {
		return errNotChild
	}
	return replaceWith(o, list)
}

// ReplaceChildren replaces all children of the element with nodes. It returns an
// error if one of them can't be moved there, for example because it contains the
// element.
//
// Unlike in the browser, nodes that can't be moved are an error instead of an
// exception, and nothing has changed then. Text has to be passed as a [Text]
// instead of a string. Void elements such as br can't be given children, and
// nodes added to a template become part of its contents.
func (e *Element) ReplaceChildren(nodes ...Node) error {
	n, list := e.HTMLNode(), htmlNodes(nodes)
	if err := insert(n, list, nil, nil); err != nil {
		return err
	}
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if !slices.Contains(list, c) {
			n.RemoveChild(c)
		}
		c = next
	}
	return nil
}

// InsertAdjacentHTML parses s and inserts the result. The position is one of:
//   - "beforebegin": before the element
//   - "afterbegin": before its first child
//   - "beforeend": after its last child
//   - "afterend": after the element
//
// It returns an error if the position is invalid, or if it is outside the element
// and that has no parent element. The HTML is not sanitized.
//
// Unlike in the browser, it returns an error instead of throwing an exception.
// Void elements such as br can't be given children, and the contents of
// noscript elements are always parsed as text.
func (e *Element) InsertAdjacentHTML(position, s string) error {
	parent, ref, err := e.adjacent(position)
	if err != nil {
		return err
	}
	if parent == nil || parent.Type == html.DocumentNode {
		return errors.New("webdom: HTML can't be inserted next to an element without a parent element")
	}
	context := parent
	if context.Data == "html" && context.Namespace == "" {
		context = dom.NewElement("body")
	}
	nodes, err := parseFragment(context, s)
	if err != nil {
		return err
	}
	return insert(parent, nodes, ref, nil)
}

// InsertAdjacentElement moves other to a position relative to the element, see
// [Element.InsertAdjacentHTML]. It does nothing if that is outside the element and
// that has no parent. It returns an error if the position is invalid, or if other
// can't be moved there.
//
// Unlike in the browser, it returns an error instead of throwing an exception,
// and doesn't return the element. Void elements such as br can't be given
// children. Placing the root element next to itself does nothing instead of
// failing.
func (e *Element) InsertAdjacentElement(position string, other *Element) error {
	return e.insertAdjacent(position, other.HTMLNode())
}

// InsertAdjacentText inserts text at a position relative to the element, see
// [Element.InsertAdjacentHTML]. It does nothing if that is outside the element and
// that has no parent. It returns an error if the position is invalid, or if there
// can't be text there.
//
// Unlike in the browser, it returns an error instead of throwing an exception.
// Void elements such as br can't be given children.
func (e *Element) InsertAdjacentText(position, text string) error {
	return e.insertAdjacent(position, dom.NewText(text))
}

func (e *Element) insertAdjacent(position string, n *html.Node) error {
	parent, ref, err := e.adjacent(position)
	if err != nil || parent == nil {
		return err
	}
	list := []*html.Node{n}
	return insert(parent, list, skip(ref, list), nil)
}

// adjacent returns the parent that a position refers to, which can be nil, and
// the child to insert before.
func (e *Element) adjacent(position string) (parent, ref *html.Node, err error) {
	n := e.HTMLNode()
	switch strings.ToLower(position) {
	case "beforebegin":
		return n.Parent, n, nil
	case "afterbegin":
		return n, n.FirstChild, nil
	case "beforeend":
		return n, nil, nil
	case "afterend":
		return n.Parent, n.NextSibling, nil
	}
	return nil, nil, fmt.Errorf("webdom: invalid position %q", position)
}

var errNotChild = errors.New("webdom: the node is not a child of the element")

func (e *Element) errNoChildren() error {
	return fmt.Errorf("webdom: element <%s> can't have children", e.Data)
}

// parseFragment parses s as the content of context.
func parseFragment(context *html.Node, s string) ([]*html.Node, error) {
	// Parsing depends on the ancestors as well, so make the copy look like it is in
	// the same place. It is not actually added to the parent.
	c := dom.CloneShallow(context)
	c.Parent = context.Parent
	if err := dom.SetInnerHTML(c, s); err != nil {
		return nil, err
	}
	var nodes []*html.Node
	for n := c.FirstChild; n != nil; n = n.NextSibling {
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func before(n *html.Node, nodes []*html.Node) error {
	if n.Parent == nil {
		return nil
	}
	return insert(n.Parent, nodes, skip(n, nodes), nil)
}

func after(n *html.Node, nodes []*html.Node) error {
	if n.Parent == nil {
		return nil
	}
	return insert(n.Parent, nodes, skip(n.NextSibling, nodes), nil)
}

func replaceWith(n *html.Node, nodes []*html.Node) error {
	if n.Parent == nil {
		return nil
	}
	old := n
	if slices.Contains(nodes, n) {
		old = nil // it replaces itself, so it has to stay
	}
	return insert(n.Parent, nodes, skip(n.NextSibling, nodes), old)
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
