package dom

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func elem(tag string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: tag}
}

func assertOK(t *testing.T, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("returned %v, want %v", got, want)
	}
}

func Test_MoveNode(t *testing.T) {
	const doc = "<div><p>a</p><p>b</p></div><section><i></i></section>"

	// Each case picks its arguments from the div and section in doc.
	tests := []struct {
		name  string
		args  func(div, section *html.Node) (parent, n, before *html.Node)
		moved bool
		want  string
	}{
		{"append to other parent", func(d, s *html.Node) (_, _, _ *html.Node) { return s, d.FirstChild, nil },
			true, "<div><p>b</p></div><section><i></i><p>a</p></section>"},
		{"insert before child", func(d, s *html.Node) (_, _, _ *html.Node) { return s, d.FirstChild, s.FirstChild },
			true, "<div><p>b</p></div><section><p>a</p><i></i></section>"},
		{"reorder siblings", func(d, s *html.Node) (_, _, _ *html.Node) { return d, d.LastChild, d.FirstChild },
			true, "<div><p>b</p><p>a</p></div><section><i></i></section>"},
		{"detached node", func(d, s *html.Node) (_, _, _ *html.Node) {
			return s, &html.Node{Type: html.ElementNode, Data: "b"}, nil
		}, true, "<div><p>a</p><p>b</p></div><section><i></i><b></b></section>"},
		{"nil parent", func(d, s *html.Node) (_, _, _ *html.Node) { return nil, d, nil }, false, doc},
		{"nil node", func(d, s *html.Node) (_, _, _ *html.Node) { return s, nil, nil }, false, doc},
		{"before itself", func(d, s *html.Node) (_, _, _ *html.Node) { return d, d.FirstChild, d.FirstChild }, false, doc},
		{"before not in parent", func(d, s *html.Node) (_, _, _ *html.Node) { return s, d.FirstChild, d.LastChild }, false, doc},
		{"into itself", func(d, s *html.Node) (_, _, _ *html.Node) { return d, d, nil }, false, doc},
		{"into text node", func(d, s *html.Node) (_, _, _ *html.Node) { return d.FirstChild.FirstChild, s, nil }, false, doc},
		{"into void element", func(d, s *html.Node) (_, _, _ *html.Node) { return elem("br"), s, nil }, false, doc},
		{"into descendant", func(d, s *html.Node) (_, _, _ *html.Node) { return d.FirstChild, d, nil }, false, doc},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := parseBody(t, doc)
			if got := MoveNode(tt.args(body.FirstChild, body.LastChild)); got != tt.moved {
				t.Errorf("moved = %v, want %v", got, tt.moved)
			}
			assertRender(t, body, "<body>"+tt.want+"</body>")
		})
	}
}

func Test_Contains(t *testing.T) {
	body := parseBody(t, "<div><p>a</p></div><i></i>")
	div, i := body.FirstChild, body.LastChild
	assertOK(t, Contains(body, div.FirstChild), true)
	assertOK(t, Contains(div, div), true)
	assertOK(t, Contains(div, body), false)
	assertOK(t, Contains(div, i), false)
	assertOK(t, Contains(nil, div), false)
	assertOK(t, Contains(nil, nil), false)
	assertOK(t, Contains(div, nil), false)
}

func Test_InsertAfter(t *testing.T) {
	body := parseBody(t, "<p>a</p><p>b</p><p>c</p>")
	a, c := body.FirstChild, body.LastChild
	assertOK(t, InsertAfter(a, c), true) // ref is the last child
	assertRender(t, body, "<body><p>b</p><p>c</p><p>a</p></body>")
	assertOK(t, InsertAfter(a, body.FirstChild), true)
	want := "<body><p>b</p><p>a</p><p>c</p></body>"
	assertRender(t, body, want)

	assertOK(t, InsertAfter(a, body.FirstChild), true) // already in place
	assertOK(t, InsertAfter(a, a), false)
	assertOK(t, InsertAfter(nil, a), false)
	assertOK(t, InsertAfter(a, nil), false)
	assertOK(t, InsertAfter(a, elem("i")), false) // ref has no parent
	assertOK(t, InsertAfter(body, a), false)      // ancestor
	assertRender(t, body, want)
}

func Test_AppendNodes(t *testing.T) {
	body := parseBody(t, "<p>a</p><div></div>")
	p, div := body.FirstChild, body.LastChild
	assertOK(t, AppendNodes(div, p, elem("i")), true)
	assertRender(t, body, "<body><div><p>a</p><i></i></div></body>")

	// Invalid nodes are skipped, the rest are still appended.
	assertOK(t, AppendNodes(div, nil, div, body, elem("b")), false)
	assertRender(t, body, "<body><div><p>a</p><i></i><b></b></div></body>")
}

func Test_ReparentChildren(t *testing.T) {
	body := parseBody(t, "<div><p>a</p><p>b</p></div><section></section>")
	div, section := body.FirstChild, body.LastChild
	assertOK(t, ReparentChildren(section, div), true)
	want := "<body><div></div><section><p>a</p><p>b</p></section></body>"
	assertRender(t, body, want)

	assertOK(t, ReparentChildren(section, section), false)
	assertOK(t, ReparentChildren(section.FirstChild, section), false) // descendant
	assertOK(t, ReparentChildren(section.FirstChild, body), false)    // deeper descendant
	assertOK(t, ReparentChildren(elem("br"), section), false)
	assertOK(t, ReparentChildren(nil, section), false)
	assertOK(t, ReparentChildren(section, nil), false)
	assertRender(t, body, want)
}

func Test_RemoveNode(t *testing.T) {
	body := parseBody(t, "<p>a</p><p>b</p>")
	p := body.FirstChild
	RemoveNode(p)
	RemoveNode(p) // already detached
	RemoveNode(nil)
	assertRender(t, body, "<body><p>b</p></body>")
}

func Test_RemoveChildren(t *testing.T) {
	body := parseBody(t, "<p>a</p>text<p>b</p>")
	RemoveChildren(body)
	RemoveChildren(nil)
	assertRender(t, body, "<body></body>")
}

func Test_ReplaceNode(t *testing.T) {
	t.Run("detached new node", func(t *testing.T) {
		body := parseBody(t, "<div><p>a</p><p>b</p></div>")
		n := &html.Node{Type: html.ElementNode, Data: "span"}
		old := body.FirstChild.FirstChild
		ReplaceNode(n, old)
		assertRender(t, body, "<body><div><span></span><p>b</p></div></body>")
		if old.Parent != nil {
			t.Error("old node is still attached")
		}
	})

	t.Run("attached new node is moved", func(t *testing.T) {
		body := parseBody(t, "<p>a</p><p>b</p><p>c</p>")
		ReplaceNode(body.LastChild, body.FirstChild)
		assertRender(t, body, "<body><p>c</p><p>b</p></body>")
	})

	t.Run("no-ops", func(t *testing.T) {
		body := parseBody(t, "<p>a</p>")
		p := body.FirstChild
		orphan := &html.Node{Type: html.ElementNode, Data: "span"}
		ReplaceNode(p, p)
		ReplaceNode(nil, p)
		ReplaceNode(p, nil)
		ReplaceNode(p, orphan)
		ReplaceNode(body, p) // ancestor
		assertRender(t, body, "<body><p>a</p></body>")
	})
}

func Test_WrapNode(t *testing.T) {
	body := parseBody(t, "<p>a</p><i>b</i><p>c</p>")
	i := body.FirstChild.NextSibling
	assertOK(t, WrapNode(i, elem("div")), true)
	want := "<body><p>a</p><div><i>b</i></div><p>c</p></body>"
	assertRender(t, body, want)

	assertOK(t, WrapNode(i, i), false)
	assertOK(t, WrapNode(i, elem("br")), false) // can't have children
	assertOK(t, WrapNode(i, nil), false)
	assertOK(t, WrapNode(nil, elem("div")), false)
	assertOK(t, WrapNode(elem("b"), elem("div")), false) // no parent
	assertOK(t, WrapNode(i, body), false)                // ancestor
	assertRender(t, body, want)
}

func Test_UnwrapNode(t *testing.T) {
	body := parseBody(t, "<p>a</p><div>x<i>y</i></div><p>b</p>")
	assertOK(t, UnwrapNode(body.FirstChild.NextSibling), true)
	assertRender(t, body, "<body><p>a</p>x<i>y</i><p>b</p></body>")
	assertOK(t, UnwrapNode(nil), false)
	assertOK(t, UnwrapNode(elem("div")), false)
}

func Test_GetText(t *testing.T) {
	body := parseBody(t, "<p>a &lt; <b>b</b></p><!--c--><script>d</script>")
	if got := GetText(body); got != "a < bd" {
		t.Errorf("got %q", got)
	}
	if got := GetText(body.FirstChild.NextSibling); got != "c" {
		t.Errorf("comment: got %q", got)
	}
	if got := GetText(body.FirstChild.FirstChild); got != "a < " {
		t.Errorf("text node: got %q", got)
	}
	if got := GetText(nil); got != "" {
		t.Errorf("nil: got %q", got)
	}
}

func Test_SetText(t *testing.T) {
	body := parseBody(t, "<p>a<b>c</b></p><br><!--c-->")
	p := body.FirstChild
	assertOK(t, SetText(p, "<script>1</script>"), true)
	assertOK(t, SetText(body.LastChild, "--><script>"), true)
	assertRender(t, body, "<body><p>&lt;script&gt;1&lt;/script&gt;</p><br/><!----&gt;<script>--></body>")
	assertOK(t, SetText(p.FirstChild, "text node"), true)
	assertRender(t, p, "<p>text node</p>")
	assertOK(t, SetText(p, ""), true)
	assertRender(t, p, "<p></p>")

	assertOK(t, SetText(nil, "x"), false)
	assertOK(t, SetText(p.NextSibling, "x"), false) // void
	assertOK(t, SetText(&html.Node{Type: html.DocumentNode}, "x"), false)
	assertOK(t, SetText(&html.Node{Type: html.RawNode}, "x"), false)
}

func Test_InnerHTML(t *testing.T) {
	tests := []struct{ doc, want string }{
		{"<div a=b>x &amp; <i>y</i></div>", "x &amp; <i>y</i>"},
		{"<div></div>", ""},
		{"<script a=b>1 < 2</script>", "1 < 2"},
		{"<pre>\n\na</pre>", "\na"},
		{"<plaintext>a<b>", "a<b>"},
		{"<br>", ""},
	}
	for _, tt := range tests {
		n := parseBody(t, "<p></p>"+tt.doc).LastChild
		got, err := InnerHTML(n)
		if err != nil || got != tt.want {
			t.Errorf("%s: got %q, %v, want %q", tt.doc, got, err, tt.want)
		}
	}

	doc, _ := html.Parse(strings.NewReader("a"))
	if got, err := InnerHTML(doc); err != nil || got != "<html><head></head><body>a</body></html>" {
		t.Errorf("document: got %q, %v", got, err)
	}
	if got, err := InnerHTML(nil); err != nil || got != "" {
		t.Errorf("nil: got %q, %v", got, err)
	}
}

func Test_SetInnerHTML(t *testing.T) {
	// Hand-built nodes have no DataAtom, which html.ParseFragment rejects.
	for _, n := range []*html.Node{elem("div"), NewElement("div")} {
		n.AppendChild(NewText("old"))
		if err := SetInnerHTML(n, "a<i>b</i><tr>"); err != nil {
			t.Fatal(err)
		}
		assertRender(t, n, "<div>a<i>b</i></div>")
	}

	tr := NewElement("tr")
	if err := SetInnerHTML(tr, "<td>a"); err != nil {
		t.Fatal(err)
	}
	assertRender(t, tr, "<tr><td>a</td></tr>")

	for _, n := range []*html.Node{nil, elem("br"), NewText("a"), {Type: html.DocumentNode}} {
		if err := SetInnerHTML(n, "a"); err == nil {
			t.Errorf("no error for %+v", n)
		}
	}
}

// Setting an element's inner HTML to what it already is must change nothing.
func Test_InnerHTML_roundTrip(t *testing.T) {
	for _, doc := range []string{
		idxHTML,
		"<table><tr><td>a</table><select><option>a</select><pre>\n\na</pre>",
		"<p></p><script>1 < 2</script><style>a > b</style><textarea>\n\n&lt;</textarea>",
		"<svg><style>&lt;a&gt;</style><linearGradient/><foreignObject><p>a</p></foreignObject></svg>",
	} {
		body := parseBody(t, doc)
		want, err := RenderNode(body)
		if err != nil {
			t.Fatal(err)
		}
		var elems []*html.Node
		for n := range body.Descendants() {
			if n.Type == html.ElementNode && canHaveChildren(n) {
				elems = append(elems, n)
			}
		}
		slices.Reverse(elems) // inner ones first, as setting replaces descendants
		for _, n := range elems {
			inner, err := InnerHTML(n)
			if err != nil {
				t.Fatal(err)
			}
			if err := SetInnerHTML(n, inner); err != nil {
				t.Fatal(err)
			}
			if got, _ := RenderNode(body); got != want {
				t.Fatalf("<%s> with inner %q:\ngot  %s\nwant %s", n.Data, inner, got, want)
			}
		}
	}
}

func Test_NewElement(t *testing.T) {
	n := NewElement("DIV")
	if n.DataAtom != atom.Div {
		t.Errorf("DataAtom = %v", n.DataAtom)
	}
	AppendNodes(n, NewText("a < b"))
	assertRender(t, n, "<div>a &lt; b</div>")
}

func Test_CloneDeep_namespace(t *testing.T) {
	// Without the namespace, the escaped text would be rendered as raw markup.
	const svg = "<svg><style>&lt;img src=x&gt;</style></svg>"
	body := parseBody(t, svg)
	assertRender(t, CloneDeep(body.FirstChild), svg)
}
