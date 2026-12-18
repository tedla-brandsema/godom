package webdom

import (
	"slices"
	"strings"
	"testing"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

func parse(t *testing.T, s string) *Document {
	t.Helper()
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// find returns the first match, which has to exist.
func find(t *testing.T, doc *Document, selector string) *Element {
	t.Helper()
	e, err := doc.QuerySelector(selector)
	if err != nil || e == nil {
		t.Fatalf("%s: got %v, %v", selector, e, err)
	}
	return e
}

func assertBody(t *testing.T, doc *Document, want string) {
	t.Helper()
	if got, err := doc.Body().InnerHTML(); err != nil || got != want {
		t.Errorf("got  %s, %v\nwant %s", got, err, want)
	}
}

func assertErr(t *testing.T, err error, want bool) {
	t.Helper()
	if (err != nil) != want {
		t.Errorf("got error %v, want one: %v", err, want)
	}
}

func Test_Document(t *testing.T) {
	doc := parse(t, `<!DOCTYPE html><title>t</title><p id="a">1</p><p>2</p>`)
	if got := doc.DocumentElement().TagName() + doc.Head().TagName() + doc.Body().TagName(); got != "HTMLHEADBODY" {
		t.Errorf("got %s", got)
	}
	a := doc.GetElementByID("a")
	if a == nil || a != find(t, doc, "p") || a != AsElement(a.HTMLNode()) {
		t.Error("the same element is not the same pointer")
	}
	if doc.GetElementByID("b") != nil || doc.GetElementByID("") != nil {
		t.Error("found an element that doesn't exist")
	}
	if all, err := doc.QuerySelectorAll("p"); err != nil || len(all) != 2 || all[0] != a {
		t.Errorf("got %v, %v", all, err)
	}
	if e, err := doc.QuerySelector("i"); e != nil || err != nil {
		t.Errorf("no match: got %v, %v", e, err)
	}

	empty := AsDocument(&html.Node{Type: html.DocumentNode})
	if empty.DocumentElement() != nil || empty.Head() != nil || empty.Body() != nil {
		t.Error("found elements in an empty document")
	}
	if AsDocument(nil) != nil || AsDocument(a.HTMLNode()) != nil || AsElement(nil) != nil || AsElement(doc.HTMLNode()) != nil {
		t.Error("converted a node of another type")
	}
}

func Test_CreateElement(t *testing.T) {
	doc := parse(t, "")
	if err := doc.Body().Append(doc.CreateElement("DIV"), doc.CreateElement("my-el"), doc.CreateTextNode("<")); err != nil {
		t.Fatal(err)
	}
	assertBody(t, doc, "<div></div><my-el></my-el>&lt;")
	for _, tag := range []string{"", "1", "a b", "a>", "-a", "é"} {
		assertPanic(t, "CreateElement "+tag, func() { doc.CreateElement(tag) })
	}
}

func Test_selectors(t *testing.T) {
	doc := parse(t, `<nav><a class="x">1</a></nav><a>2</a>`)
	a := find(t, doc, ".x")
	if ok, err := a.Matches("nav > a"); !ok || err != nil {
		t.Errorf("Matches: got %v, %v", ok, err)
	}
	if nav, err := a.Closest("nav"); err != nil || nav != a.ParentElement() {
		t.Errorf("Closest: got %v, %v", nav, err)
	}
	if e, err := a.Closest("p"); e != nil || err != nil {
		t.Errorf("Closest without a match: got %v, %v", e, err)
	}
	if e, err := a.ParentElement().QuerySelector("a"); e != a || err != nil {
		t.Errorf("QuerySelector: got %v, %v", e, err)
	}
	if all, err := doc.Body().QuerySelectorAll("a"); len(all) != 2 || err != nil {
		t.Errorf("QuerySelectorAll: got %v, %v", all, err)
	}

	_, err := doc.QuerySelector("a[")
	assertErr(t, err, true)
	_, err = doc.QuerySelectorAll("a[")
	assertErr(t, err, true)
	_, err = a.Matches("a[")
	assertErr(t, err, true)
	_, err = a.Closest("a[")
	assertErr(t, err, true)
}

func Test_template(t *testing.T) {
	doc := parse(t, `<p>a</p><template><p id="x">b</p></template>`)
	if all, _ := doc.QuerySelectorAll("p"); len(all) != 1 || doc.GetElementByID("x") != nil {
		t.Error("searched inside a template")
	}
	tmpl := find(t, doc, "template")
	if got := doc.Body().TextContent() + tmpl.TextContent(); got != "a" {
		t.Errorf("TextContent: got %q", got)
	}
	if c := tmpl.Children(); len(c) != 1 || c[0].TextContent() != "b" {
		t.Errorf("Children: got %v", c)
	}
}

func Test_attributes(t *testing.T) {
	doc := parse(t, `<p id="a" title=""></p><svg viewBox="0"></svg>`)
	p, svg := find(t, doc, "p"), find(t, doc, "svg")
	if v, ok := p.GetAttribute("TITLE"); v != "" || !ok || p.HasAttribute("x") || p.ID() != "a" || svg.ID() != "" {
		t.Error("wrong attributes")
	}
	if svg.HasAttribute("viewbox") || !svg.HasAttribute("viewBox") || svg.TagName() != "svg" {
		t.Error("case of SVG names is ignored")
	}
	assertErr(t, p.SetAttribute("Data-X", "1"), false)
	assertErr(t, p.SetAttribute("a b", "1"), true)
	p.RemoveAttribute("TITLE")
	if got, err := p.OuterHTML(); got != `<p id="a" data-x="1"></p>` || err != nil {
		t.Errorf("got %s, %v", got, err)
	}
}

func Test_ClassList(t *testing.T) {
	doc := parse(t, `<p class=" a  b a "></p><i></i>`)
	l := find(t, doc, "p").ClassList()
	if !slices.Equal(l.Values(), []string{"a", "b"}) || !l.Contains("b") || l.Contains("") {
		t.Errorf("got %q", l.Values())
	}
	assertErr(t, l.Add("c", "a"), false)
	assertErr(t, l.Remove("b"), false)
	assertErr(t, l.Add("d", ""), true)
	assertErr(t, l.Remove("a", "b c"), true)
	assertBody(t, doc, `<p class="a c"></p><i></i>`)

	for _, want := range []bool{true, false} {
		if on, err := l.Toggle("x"); on != want || err != nil || l.Contains("x") != want {
			t.Errorf("Toggle: got %v, %v", on, err)
		}
	}
	_, err := l.Toggle("")
	assertErr(t, err, true)

	assertErr(t, l.Remove("a", "c"), false)
	assertErr(t, find(t, doc, "i").ClassList().Remove("a"), false)
	assertBody(t, doc, `<p class=""></p><i></i>`)
}

func Test_content(t *testing.T) {
	doc := parse(t, "<p>a<b>c</b></p><br>")
	p, br := find(t, doc, "p"), find(t, doc, "br")
	assertErr(t, p.SetTextContent("<"), false)
	assertErr(t, br.SetTextContent("x"), true)
	assertErr(t, br.SetInnerHTML("x"), true)
	assertBody(t, doc, "<p>&lt;</p><br/>")
	assertErr(t, p.SetInnerHTML("a<i>b</i>"), false)
	assertBody(t, doc, "<p>a<i>b</i></p><br/>")
	if p.TextContent() != "ab" {
		t.Errorf("got %q", p.TextContent())
	}

	text := doc.CreateTextNode("a")
	assertErr(t, br.Before(text), false)
	text.SetTextContent(text.TextContent() + "&")
	assertBody(t, doc, "<p>a<i>b</i></p>a&amp;<br/>")
	text.Remove()
	assertBody(t, doc, "<p>a<i>b</i></p><br/>")
}

func Test_siblings(t *testing.T) {
	doc := parse(t, "<ul> <li>1</li> <li>2</li> </ul>")
	ul := find(t, doc, "ul")
	c := ul.Children()
	if len(c) != 2 || c[0] != ul.FirstElementChild() || c[1] != ul.LastElementChild() ||
		c[0].NextElementSibling() != c[1] || c[1].PreviousElementSibling() != c[0] ||
		c[1].NextElementSibling() != nil || c[0].PreviousElementSibling() != nil || c[0].FirstElementChild() != nil {
		t.Error("wrong elements")
	}
	if doc.DocumentElement().ParentElement() != nil {
		t.Error("the html element has a parent element")
	}
}

func Test_insert(t *testing.T) {
	tests := []struct {
		name string
		do   func(a, b, c *Element, text *Text) error
		err  bool
		want string
	}{
		{"append", func(a, b, c *Element, x *Text) error { return a.Append(x, c) }, false, "<a>1x<c></c></a><b></b>"},
		{"prepend", func(a, b, c *Element, x *Text) error { return a.Prepend(x, c) }, false, "<a>x<c></c>1</a><b></b>"},
		{"before", func(a, b, c *Element, x *Text) error { return b.Before(x, c) }, false, "<a>1</a>x<c></c><b></b>"},
		{"after", func(a, b, c *Element, x *Text) error { return a.After(x, c) }, false, "<a>1</a>x<c></c><b></b>"},
		{"replace", func(a, b, c *Element, x *Text) error { return a.ReplaceWith(x, c) }, false, "x<c></c><b></b>"},
		{"replace with nothing", func(a, b, c *Element, x *Text) error { return a.ReplaceWith() }, false, "<b></b><c></c>"},
		{"nothing", func(a, b, c *Element, x *Text) error { return a.Append() }, false, "<a>1</a><b></b><c></c>"},
		{"before itself", func(a, b, c *Element, x *Text) error { return b.Before(b, x) }, false, "<a>1</a><b></b>x<c></c>"},
		{"after with next", func(a, b, c *Element, x *Text) error { return a.After(c, b) }, false, "<a>1</a><c></c><b></b>"},
		{"replace with itself", func(a, b, c *Element, x *Text) error { return a.ReplaceWith(b, a) }, false, "<b></b><a>1</a><c></c>"},
		{"twice the same", func(a, b, c *Element, x *Text) error { return a.Append(b, c, b) }, false, "<a>1<c></c><b></b></a>"},
		{"into itself", func(a, b, c *Element, x *Text) error { return a.Append(x, a) }, true, "<a>1</a><b></b><c></c>"},
		{"ancestor", func(a, b, c *Element, x *Text) error { return a.Append(b, a.ParentElement()) }, true, "<a>1</a><b></b><c></c>"},
		{"document", func(a, b, c *Element, x *Text) error {
			return a.Append(b, AsDocument(a.HTMLNode().Parent.Parent.Parent))
		}, true, "<a>1</a><b></b><c></c>"},
		{"into void", func(a, b, c *Element, x *Text) error { return AsElement(dom.NewElement("br")).Append(a, b) }, true, "<a>1</a><b></b><c></c>"},
		{"text in document", func(a, b, c *Element, x *Text) error { return a.ParentElement().ParentElement().Before(x) }, true, "<a>1</a><b></b><c></c>"},
		{"second root", func(a, b, c *Element, x *Text) error { return a.ParentElement().ParentElement().After(b) }, true, "<a>1</a><b></b><c></c>"},
		{"no parent", func(a, b, c *Element, x *Text) error {
			c.Remove()
			return c.After(b)
		}, false, "<a>1</a><b></b>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := parse(t, "")
			a, b, c := doc.CreateElement("a"), doc.CreateElement("b"), doc.CreateElement("c")
			assertErr(t, a.SetTextContent("1"), false)
			assertErr(t, doc.Body().Append(a, b, c), false)
			assertErr(t, tt.do(a, b, c, doc.CreateTextNode("x")), tt.err)
			assertBody(t, doc, tt.want)
		})
	}

	t.Run("replace root", func(t *testing.T) {
		doc := parse(t, "")
		root := doc.CreateElement("html")
		assertErr(t, doc.DocumentElement().ReplaceWith(root), false)
		if doc.DocumentElement() != root {
			t.Error("root not replaced")
		}
	})
}

func assertPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if msg, ok := recover().(string); !ok || !strings.HasPrefix(msg, "webdom: ") {
			t.Errorf("%s: got panic %q", name, msg)
		}
	}()
	f()
}

func Test_nil(t *testing.T) {
	var e *Element
	var d *Document
	var x *Text
	real := parse(t, "").Body()
	for name, f := range map[string]func(){
		"Document.HTMLNode":         func() { d.HTMLNode() },
		"Document.DocumentElement":  func() { d.DocumentElement() },
		"Document.Head":             func() { d.Head() },
		"Document.Body":             func() { d.Body() },
		"Document.GetElementByID":   func() { d.GetElementByID("") },
		"Document.QuerySelector":    func() { _, _ = d.QuerySelector("a") },
		"Document.QuerySelectorAll": func() { _, _ = d.QuerySelectorAll("a") },
		"Document.CreateElement":    func() { d.CreateElement("a") },
		"Document.CreateTextNode":   func() { d.CreateTextNode("a") },
		"Text.TextContent":          func() { x.TextContent() },
		"Text.SetTextContent":       func() { x.SetTextContent("") },
		"Text.Remove":               func() { x.Remove() },
		"TagName":                   func() { e.TagName() },
		"ID":                        func() { e.ID() },
		"GetAttribute":              func() { e.GetAttribute("a") },
		"HasAttribute":              func() { e.HasAttribute("a") },
		"SetAttribute":              func() { _ = e.SetAttribute("a", "") },
		"RemoveAttribute":           func() { e.RemoveAttribute("a") },
		"ClassList":                 func() { e.ClassList() },
		"TextContent":               func() { e.TextContent() },
		"SetTextContent":            func() { _ = e.SetTextContent("") },
		"InnerHTML":                 func() { _, _ = e.InnerHTML() },
		"SetInnerHTML":              func() { _ = e.SetInnerHTML("") },
		"OuterHTML":                 func() { _, _ = e.OuterHTML() },
		"QuerySelector":             func() { _, _ = e.QuerySelector("a") },
		"QuerySelectorAll":          func() { _, _ = e.QuerySelectorAll("a") },
		"Matches":                   func() { _, _ = e.Matches("a") },
		"Closest":                   func() { _, _ = e.Closest("a") },
		"ParentElement":             func() { e.ParentElement() },
		"Children":                  func() { e.Children() },
		"FirstElementChild":         func() { e.FirstElementChild() },
		"LastElementChild":          func() { e.LastElementChild() },
		"NextElementSibling":        func() { e.NextElementSibling() },
		"PreviousElementSibling":    func() { e.PreviousElementSibling() },
		"Append":                    func() { _ = e.Append() },
		"Prepend":                   func() { _ = e.Prepend() },
		"Before":                    func() { _ = e.Before() },
		"After":                     func() { _ = e.After() },
		"ReplaceWith":               func() { _ = e.ReplaceWith() },
		"Remove":                    func() { e.Remove() },
		"nil argument":              func() { _ = real.Append(e) },
	} {
		assertPanic(t, name, f)
	}
}
