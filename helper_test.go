package dom

import (
	_ "embed"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

//go:embed test/index.html
var idxHTML string

func Test_RenderNode(t *testing.T) {
	r := strings.NewReader(idxHTML)
	n, err := html.Parse(r)
	if err != nil {
		t.Error(err)
	}

	o, err := RenderNode(n)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(o)
}

// parseBody parses s as an HTML document and returns its body element.
func parseBody(t *testing.T, s string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return doc.FirstChild.LastChild
}

func assertRender(t *testing.T, n *html.Node, want string) {
	t.Helper()
	got, err := RenderNode(n)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func Test_getChildNodes(t *testing.T) {
	body := parseBody(t, "<p>a</p> <p>b</p>")
	if got := len(getChildNodes(body, false)); got != 3 {
		t.Errorf("skipEmpty=false: got %d nodes, want 3", got)
	}
	if got := len(getChildNodes(body, true)); got != 2 {
		t.Errorf("skipEmpty=true: got %d nodes, want 2", got)
	}
}

func Test_replaceNode(t *testing.T) {
	t.Run("detached new node", func(t *testing.T) {
		body := parseBody(t, "<div><p>a</p><p>b</p></div>")
		n := &html.Node{Type: html.ElementNode, Data: "span"}
		old := body.FirstChild.FirstChild
		replaceNode(n, old)
		assertRender(t, body, "<body><div><span></span><p>b</p></div></body>")
		if old.Parent != nil {
			t.Error("old node is still attached")
		}
	})

	t.Run("attached new node is moved", func(t *testing.T) {
		body := parseBody(t, "<p>a</p><p>b</p><p>c</p>")
		replaceNode(body.LastChild, body.FirstChild)
		assertRender(t, body, "<body><p>c</p><p>b</p></body>")
	})

	t.Run("no-ops", func(t *testing.T) {
		body := parseBody(t, "<p>a</p>")
		p := body.FirstChild
		orphan := &html.Node{Type: html.ElementNode, Data: "span"}
		replaceNode(p, p)
		replaceNode(nil, p)
		replaceNode(p, nil)
		replaceNode(p, orphan)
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

func Test_Copy_namespace(t *testing.T) {
	// Without the namespace, the escaped text would be rendered as raw markup.
	const svg = "<svg><style>&lt;img src=x&gt;</style></svg>"
	body := parseBody(t, svg)
	assertRender(t, Copy(body.FirstChild), svg)
}
