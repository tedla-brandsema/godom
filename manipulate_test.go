package dom

import (
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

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
		{"childless into itself", func(d, s *html.Node) (_, _, _ *html.Node) { return s.FirstChild, s.FirstChild, nil }, false, doc},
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

func Test_Text(t *testing.T) {
	body := parseBody(t, "<p>a &lt; <b>b</b></p><!--c--><script>d</script>")
	if got := Text(body); got != "a < bd" {
		t.Errorf("got %q", got)
	}
	if got := Text(body.FirstChild.NextSibling); got != "c" {
		t.Errorf("comment: got %q", got)
	}
	if got := Text(body.FirstChild.FirstChild); got != "a < " {
		t.Errorf("text node: got %q", got)
	}
	if got := Text(nil); got != "" {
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

func Test_Clone_nil(t *testing.T) {
	if CloneShallow(nil) != nil || CloneDeep(nil) != nil {
		t.Error("clone of nil is not nil")
	}
}
