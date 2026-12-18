package dom

import (
	"testing"

	"golang.org/x/net/html"
)

func Test_InsertBefore(t *testing.T) {
	body := parseBody(t, "<p>a</p><p>b</p><p>c</p>")
	a, c := body.FirstChild, body.LastChild
	assertOK(t, InsertBefore(c, a), true)
	want := "<body><p>c</p><p>a</p><p>b</p></body>"
	assertRender(t, body, want)

	assertOK(t, InsertBefore(c, a), true) // already in place
	assertOK(t, InsertBefore(a, a), false)
	assertOK(t, InsertBefore(nil, a), false)
	assertOK(t, InsertBefore(a, nil), false)
	assertOK(t, InsertBefore(a, elem("i")), false) // ref has no parent
	assertOK(t, InsertBefore(body, a), false)      // ancestor
	assertRender(t, body, want)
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

func Test_PrependNodes(t *testing.T) {
	const doc = "<i></i><b></b><u></u>"
	tests := []struct {
		name string
		args func(i, b, u *html.Node) []*html.Node
		ok   bool
		want string
	}{
		{"new", func(i, b, u *html.Node) []*html.Node { return []*html.Node{elem("p"), elem("s")} }, true, "<p></p><s></s><i></i><b></b><u></u>"},
		{"last child", func(i, b, u *html.Node) []*html.Node { return []*html.Node{u} }, true, "<u></u><i></i><b></b>"},
		{"first child", func(i, b, u *html.Node) []*html.Node { return []*html.Node{i} }, true, doc},
		{"first child later", func(i, b, u *html.Node) []*html.Node { return []*html.Node{u, i, elem("p")} }, true, "<u></u><i></i><p></p><b></b>"},
		{"all reversed", func(i, b, u *html.Node) []*html.Node { return []*html.Node{u, b, i} }, true, "<u></u><b></b><i></i>"},
		{"all in order", func(i, b, u *html.Node) []*html.Node { return []*html.Node{i, b, u} }, true, doc},
		{"invalid skipped", func(i, b, u *html.Node) []*html.Node { return []*html.Node{nil, i.Parent, u} }, false, "<u></u><i></i><b></b>"},
		{"none", func(i, b, u *html.Node) []*html.Node { return nil }, true, doc},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := parseBody(t, doc)
			i := body.FirstChild
			assertOK(t, PrependNodes(body, tt.args(i, i.NextSibling, body.LastChild)...), tt.ok)
			assertRender(t, body, "<body>"+tt.want+"</body>")
		})
	}
	empty := elem("div")
	assertOK(t, PrependNodes(empty, nil, elem("i")), false)
	assertRender(t, empty, "<div><i></i></div>")
	assertOK(t, PrependNodes(nil, elem("i")), false)
	assertOK(t, PrependNodes(elem("br"), elem("i")), false)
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

func Test_MoveChildren(t *testing.T) {
	body := parseBody(t, "<div><p>a</p><p>b</p></div><section></section>")
	div, section := body.FirstChild, body.LastChild
	assertOK(t, MoveChildren(section, div), true)
	want := "<body><div></div><section><p>a</p><p>b</p></section></body>"
	assertRender(t, body, want)

	assertOK(t, MoveChildren(section, section), false)
	assertOK(t, MoveChildren(section.FirstChild, section), false) // descendant
	assertOK(t, MoveChildren(section.FirstChild, body), false)    // deeper descendant
	assertOK(t, MoveChildren(elem("br"), section), false)
	assertOK(t, MoveChildren(nil, section), false)
	assertOK(t, MoveChildren(section, nil), false)
	assertRender(t, body, want)
}

func Test_ReplaceNode(t *testing.T) {
	t.Run("detached new node", func(t *testing.T) {
		body := parseBody(t, "<div><p>a</p><p>b</p></div>")
		n := &html.Node{Type: html.ElementNode, Data: "span"}
		old := body.FirstChild.FirstChild
		ReplaceNode(old, n)
		assertRender(t, body, "<body><div><span></span><p>b</p></div></body>")
		if old.Parent != nil {
			t.Error("old node is still attached")
		}
	})

	t.Run("attached new node is moved", func(t *testing.T) {
		body := parseBody(t, "<p>a</p><p>b</p><p>c</p>")
		ReplaceNode(body.FirstChild, body.LastChild)
		assertRender(t, body, "<body><p>c</p><p>b</p></body>")
	})

	t.Run("no-ops", func(t *testing.T) {
		body := parseBody(t, "<p>a</p>")
		p := body.FirstChild
		orphan := &html.Node{Type: html.ElementNode, Data: "span"}
		ReplaceNode(p, p)
		ReplaceNode(p, nil)
		ReplaceNode(nil, p)
		ReplaceNode(orphan, p)
		ReplaceNode(p, body) // ancestor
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

func Test_classes(t *testing.T) {
	n := parseBody(t, "<p class=' a\n b\u00a0c '></p>").FirstChild
	for class, want := range map[string]bool{"a": true, "b\u00a0c": true, "b": false, "A": false, "": false, "a b": false} {
		if got := HasClass(n, class); got != want {
			t.Errorf("HasClass(%q) = %v", class, got)
		}
	}

	// Nothing to change, so the attribute is left exactly as it was.
	before, _ := Attr(n, "class")
	AddClass(n, "a")
	RemoveClass(n, "x", "")
	if got, _ := Attr(n, "class"); got != before {
		t.Errorf("class changed from %q to %q", before, got)
	}

	n = elem("p")
	AddClass(n)
	assertRender(t, n, "<p></p>")
	AddClass(n, "a", "b c", "a")
	assertRender(t, n, `<p class="a b c"></p>`)
	RemoveClass(n, "c a")
	assertRender(t, n, `<p class="b"></p>`)
	RemoveClass(n, "b")
	assertRender(t, n, "<p></p>")

	assertOK(t, AddClass(n, "a"), true)
	assertOK(t, AddClass(n, "a"), true) // already there
	assertOK(t, AddClass(nil, "a"), false)
	assertOK(t, AddClass(NewText("x"), "a"), false)
	RemoveClass(nil, "a")
	assertOK(t, HasClass(nil, "a"), false)
}
