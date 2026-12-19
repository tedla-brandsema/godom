package main

import (
	"strings"
	"testing"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"github.com/tedla-brandsema/godom/webdom"
)

func Example() {
	main()
	// Output:
	// <nav><a>Home</a><a href="/docs" class="active">Docs &amp; API</a><span><a href="/help">Help</a></span></nav>
}

func TestSelectorDiagram(t *testing.T) {
	doc, err := webdom.Parse(strings.NewReader(menu))
	if err != nil {
		t.Fatal(err)
	}
	for selector, want := range map[string]string{"nav > a[href]": "Docs", "nav a[href]": "Docs,Help", "nav > a": "Home,Docs"} {
		var names []string
		for _, n := range dom.FindNodes(doc.HTMLNode(), css.MustCompile(selector)) {
			names = append(names, dom.Text(n))
		}
		if got := strings.Join(names, ","); got != want {
			t.Errorf("%s matched %q, want %q", selector, got, want)
		}
	}
}
