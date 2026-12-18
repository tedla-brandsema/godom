package dom

import (
	"testing"

	"golang.org/x/net/html"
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

func Test_ReparentChildren(t *testing.T) {
	body := parseBody(t, "<div><p>a</p><p>b</p></div><section></section>")
	ReparentChildren(body.LastChild, body.FirstChild)
	want := "<body><div></div><section><p>a</p><p>b</p></section></body>"
	assertRender(t, body, want)

	// Same node must return rather than loop forever.
	ReparentChildren(body.LastChild, body.LastChild)
	assertRender(t, body, want)
}

func Test_CloneDeep_namespace(t *testing.T) {
	// Without the namespace, the escaped text would be rendered as raw markup.
	const svg = "<svg><style>&lt;img src=x&gt;</style></svg>"
	body := parseBody(t, svg)
	assertRender(t, CloneDeep(body.FirstChild), svg)
}
