package dom

import (
	_ "embed"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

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

func elem(tag string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: tag}
}

func assertOK(t *testing.T, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("returned %v, want %v", got, want)
	}
}
