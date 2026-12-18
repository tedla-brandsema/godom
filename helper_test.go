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
	return doc.LastChild.LastChild // doc.FirstChild can be a doctype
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

func elem(tag string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: tag}
}

func assertOK(t *testing.T, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("returned %v, want %v", got, want)
	}
}
